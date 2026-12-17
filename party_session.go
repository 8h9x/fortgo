package fortgo

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/eos"
	"github.com/8h9x/fortgo/events"
	"github.com/8h9x/fortgo/party"
	"github.com/8h9x/fortgo/request"
	"github.com/8h9x/fortgo/stomp"
	"github.com/8h9x/fortgo/xmpp"
)

const (
	// Members expire if they are not kept alive.
	partyKeepAliveInterval = time.Minute
	// Limits work that is not done on behalf of a caller.
	partyBackgroundTimeout = 30 * time.Second

	defaultPartySize = 16
)

var errPartyLost = errors.New("account is not in the party anymore")

// PartyConfig configures a party that is created by the client.
type PartyConfig struct {
	Privacy party.Privacy // default: party.PrivacyPublic
	MaxSize int           // default: 16
}

// partyState tracks the party the client has created or joined. Friends can
// only join while the client keeps it alive and advertises it in its presence.
type partyState struct {
	mu      sync.RWMutex       // held while joining, leaving and refreshing
	lobbyID string             // empty if there is no party
	keep    bool               // whether to create another party if there is none
	stop    context.CancelFunc // ends maintainParty, nil if it is not running

	member memberState
	// chatReportable is what the chat most likely expects of messages. It is
	// corrected if a message is rejected.
	chatReportable atomic.Bool

	// updateMu coalesces event-driven refreshes so bursts do not spawn
	// unbounded goroutines.
	updateMu        sync.Mutex
	updateRunning   bool
	updatePending   bool
	updateReconnect bool
	updatePartyID   string
	updateCtx       context.Context
}

// memberState holds the metadata that is kept when entering another party.
type memberState struct {
	mu             sync.Mutex
	outfitSet      bool
	outfitID       string
	outfitVariants []int
	levelSet       bool
	level          int
}

func (s *memberState) rememberOutfit(id string, variants []int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.outfitSet = true
	s.outfitID = id
	s.outfitVariants = slices.Clone(variants)
}

func (s *memberState) rememberLevel(level int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.levelSet = true
	s.level = level
}

// apply adds the remembered settings to meta.
func (s *memberState) apply(meta party.Meta) error {
	s.mu.Lock()
	outfitSet, outfitID, outfitVariants := s.outfitSet, s.outfitID, slices.Clone(s.outfitVariants)
	levelSet, level := s.levelSet, s.level
	s.mu.Unlock()

	if outfitSet {
		if err := meta.SetOutfit(outfitID, outfitVariants...); err != nil {
			return err
		}
	}
	if levelSet {
		if err := meta.SetLevel(level); err != nil {
			return err
		}
	}
	return nil
}

func (s *memberState) clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.outfitSet = false
	s.outfitID = ""
	s.outfitVariants = nil
	s.levelSet = false
	s.level = 0
}

// CreateParty creates a party and leaves the current one, if any. This requires
// both the XMPP and STOMP connections, which also have to stay open to remain a
// member. Until then the client keeps the party alive and tells friends how to
// join it.
func (c *Client) CreateParty(ctx context.Context, config PartyConfig) (*ClientParty, error) {
	c.party.mu.Lock()
	defer c.party.mu.Unlock()

	p, err := c.createParty(ctx, config)
	if err != nil {
		c.ensurePartyBackground() // may have left the previous one
	}
	return p, err
}

// JoinParty joins a party and leaves the current one, if any. partyID is the ID
// of an EOS party, as contained in invites, or of its lobby. It has the same
// requirements as [Client.CreateParty].
func (c *Client) JoinParty(ctx context.Context, partyID string) (*ClientParty, error) {
	if party.EOSPartyID(partyID) == "" {
		return nil, errors.New("join party: no party ID")
	}
	c.party.mu.Lock()
	defer c.party.mu.Unlock()

	p, err := c.enterParty(ctx, partyID, PartyConfig{Privacy: party.PrivacyPublic, MaxSize: defaultPartySize})
	if err != nil {
		c.ensurePartyBackground() // may have left the previous one
		return nil, fmt.Errorf("join party: %w", err)
	}
	return p, nil
}

// The methods below must be called with c.party.mu held, unless stated
// otherwise.

func (c *Client) createParty(ctx context.Context, config PartyConfig) (*ClientParty, error) {
	config.Privacy = cmp.Or(config.Privacy, party.PrivacyPublic)
	if config.MaxSize <= 0 {
		config.MaxSize = defaultPartySize
	}
	p, err := c.enterParty(ctx, "", config)
	if err != nil {
		return nil, fmt.Errorf("create party: %w", err)
	}
	return p, nil
}

// enterParty joins a party, or creates one if partyID is empty.
func (c *Client) enterParty(ctx context.Context, partyID string, config PartyConfig) (_ *ClientParty, err error) {
	ids, err := c.EOSConnectionIDs()
	if err != nil {
		return nil, fmt.Errorf("STOMP: %w", err)
	}
	jid, err := c.JID()
	if err != nil {
		return nil, fmt.Errorf("XMPP: %w", err)
	}
	me, err := c.Me(ctx)
	if err != nil {
		return nil, err
	}
	lobbyConfig, lobbyMeta, err := config.Privacy.Settings()
	if err != nil {
		return nil, err
	}
	lobbyConfig.MaxSize = config.MaxSize
	lobbyConfig.JoinConfirmation = new(false)

	netCL := ""
	if party.BuildID(partyID) == "" {
		if netCL, err = c.Services.Fortnite.GetNetCL(ctx); err != nil {
			return nil, fmt.Errorf("get game version: %w", err)
		}
	}

	if err := c.leaveParties(ctx, me.ID); err != nil {
		return nil, fmt.Errorf("leave current party: %w", err)
	}
	defer func() {
		if err == nil {
			return
		}
		// Do not remain in a party that only works in part.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), partyBackgroundTimeout)
		defer cancel()
		c.logPartyError("clean up party", c.leaveParties(ctx, me.ID))
	}()

	eosPartyID := party.EOSPartyID(partyID)
	connection := eos.NewPartyConnection(ids.Private, c.config.deploymentID, c.config.platform)
	if partyID == "" {
		created, err := c.Services.EOS.CreateParty(ctx, connection, eos.PartyConfig{
			Joinability: eosJoinability(lobbyConfig),
			MaxSize:     config.MaxSize,
		})
		if err != nil {
			return nil, err
		}
		eosPartyID = created.ID
		c.party.chatReportable.Store(created.Reportable)
	} else if err := c.Services.EOS.JoinParty(ctx, eosPartyID, me.ID, connection); err != nil {
		return nil, err
	}
	if err := c.Services.EOS.ConnectParty(ctx, c.config.deploymentID, eosPartyID, me.ID, ids.Public); err != nil {
		return nil, fmt.Errorf("connect to party: %w", err)
	}

	lobbyID := partyID
	if netCL != "" {
		lobbyID = party.LobbyID(eosPartyID, netCL)
	}
	lobby, err := c.Services.Party.JoinLobby(ctx, lobbyID, me.ID, party.JoinLobbyPayload{
		Config: lobbyConfig,
		JoinInfo: party.JoinPayload{
			Connection: party.Connection{
				ID:   jid,
				Meta: party.Meta{party.MetaConnectionPlatform: string(c.config.platform)},
			},
			Meta: party.Meta{
				"CrossplayPreference_i": "1",
				"SubGame_u":             "1",
				party.MetaDisplayName:   me.DisplayName,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("join lobby: %w", err)
	}

	p := &ClientParty{c, me.ID, lobby}
	if partyID == "" {
		if err := p.initialize(ctx, lobbyConfig, lobbyMeta); err != nil {
			return nil, fmt.Errorf("set party metadata: %w", err)
		}
	}
	if _, err := p.editMemberMeta(ctx, c.party.member.apply); err != nil {
		return nil, fmt.Errorf("set member metadata: %w", err)
	}

	c.party.lobbyID = p.ID
	if c.party.stop == nil {
		ctx, cancel := context.WithCancel(c.backgroundContext())
		c.party.stop = cancel
		go c.maintainParty(ctx)
	}
	// The account is in the party even if friends are not told about it.
	c.logPartyError("publish party", c.publishParty(ctx))
	return p, nil
}

// initialize sets the metadata of a lobby that was just created. Games send much
// more, but that changes with their updates. Hence this is limited to what
// determines who can join and where members are displayed.
func (p *ClientParty) initialize(ctx context.Context, config party.Config, privacy party.MetaUpdate) error {
	meta := party.Meta{party.MetaPartyState: "BattleRoyaleView"}
	maps.Copy(meta, privacy.Update)
	if err := meta.SetSquadAssignments([]string{p.accountID}); err != nil {
		return err
	}
	if err := meta.SetJSON(party.MetaLeaderData, map[string]any{
		"LeaderData": map[string]string{"epicPartyId": party.EOSPartyID(p.ID)},
	}); err != nil {
		return err
	}

	update := party.MetaUpdate{Update: meta, Delete: privacy.Delete}
	if err := p.update(ctx, &config, update); err != nil {
		return err
	}
	p.Meta = applyMeta(p.Meta, update)
	p.Revision++
	return nil
}

// leaveParties leaves all parties of the account, including those this client
// does not know about.
func (c *Client) leaveParties(ctx context.Context, accountID string) error {
	lobbies, err := c.Services.Party.GetUser(ctx, accountID)
	if err != nil {
		return err
	}
	for _, lobby := range lobbies.Current {
		if err := c.Services.Party.Remove(ctx, lobby.ID, accountID); err != nil && !isPartyGone(err) {
			return err
		}
		if c.party.lobbyID == lobby.ID {
			c.party.lobbyID = ""
		}
	}
	c.party.lobbyID = ""

	// Leaving the lobby may have disbanded the party already.
	current, err := c.currentEOSParty(ctx, accountID)
	if err != nil || current == nil {
		return err
	}
	if err := c.Services.EOS.RemovePartyMember(ctx, current.ID, accountID); err != nil && !isPartyGone(err) {
		return err
	}
	return nil
}

// currentEOSParty returns the party of the account, or nil if there is none.
func (c *Client) currentEOSParty(ctx context.Context, accountID string) (*eos.Party, error) {
	state, err := c.Services.EOS.GetPartyUser(ctx, accountID)
	if err != nil && !isPartyGone(err) {
		return nil, err
	}
	return state.Current, nil
}

// leaveParty leaves a single party.
func (c *Client) leaveParty(ctx context.Context, lobbyID, accountID string) error {
	if err := c.Services.Party.Remove(ctx, lobbyID, accountID); err != nil && !isPartyGone(err) {
		return err
	}
	err := c.Services.EOS.RemovePartyMember(ctx, party.EOSPartyID(lobbyID), accountID)
	if err != nil && !isPartyGone(err) {
		return err
	}
	if c.party.lobbyID == lobbyID {
		c.party.lobbyID = ""
	}
	return nil
}

// isPartyGone reports whether a request failed because the party does not exist
// or the account is not a member of it.
func isPartyGone(err error) bool {
	apiErr, ok := errors.AsType[*request.EpicGamesRestError](err)
	if !ok {
		return false
	}
	switch apiErr.ErrorCode {
	case consts.ErrorSocialPartyPartyNotFound, consts.ErrorSocialPartyMemberNotFound,
		consts.ErrorSocialPartyUserHasNoParty, consts.ErrorSocialPartyPartyQueryForbidden:
		return true
	}
	return apiErr.StatusCode == http.StatusNotFound
}

func (c *Client) stopMaintainParty() {
	if c.party.stop != nil {
		c.party.stop()
		c.party.stop = nil
	}
}

func (c *Client) ensurePartyAction() string {
	if c.party.keep {
		return "create party"
	}
	return "clear party presence"
}

// ensurePartyBackground calls ensureParty even if the caller's context is done,
// as the previous party may have been left already.
func (c *Client) ensurePartyBackground() {
	ctx, cancel := context.WithTimeout(c.backgroundContext(), partyBackgroundTimeout)
	defer cancel()
	c.logPartyError(c.ensurePartyAction(), c.ensureParty(ctx))
}

// ensureParty creates a party if there is none but the account is supposed to
// always have one.
func (c *Client) ensureParty(ctx context.Context) error {
	if c.party.lobbyID != "" {
		return nil
	}
	if c.party.keep {
		_, err := c.createParty(ctx, *c.config.party)
		if err == nil {
			return nil
		}
		return errors.Join(err, c.setPresenceParty(ctx, nil))
	}
	// maintainParty ends by itself. ctx may be its own, so it must not be stopped
	// before the presence was updated.
	return c.setPresenceParty(ctx, nil)
}

// refreshParty calls publishParty and replaces the party if it was lost.
func (c *Client) refreshParty(ctx context.Context) error {
	err := c.publishParty(ctx)
	if errors.Is(err, errPartyLost) || isPartyGone(err) {
		c.party.lobbyID = ""
		return c.ensureParty(ctx)
	}
	return err
}

// publishParty updates what depends on the members and settings of the party.
// It returns errPartyLost if the account is not a member anymore.
func (c *Client) publishParty(ctx context.Context) error {
	accountID, err := c.accountID(ctx)
	if err != nil {
		return err
	}
	current, err := c.currentEOSParty(ctx, accountID)
	if err != nil {
		return err
	}
	if current == nil || current.ID != party.EOSPartyID(c.party.lobbyID) {
		return errPartyLost
	}
	c.party.chatReportable.Store(current.Reportable)
	me, err := c.Me(ctx)
	if err != nil {
		return err
	}
	lobby, err := c.Services.Party.Get(ctx, c.party.lobbyID)
	if err != nil {
		return err
	}
	p := &ClientParty{c, accountID, lobby}

	// New members are part of the EOS party before they are in the lobby.
	var members []string
	for _, m := range current.Members {
		members = append(members, m.AccountID)
	}
	if len(members) == 0 {
		for _, m := range lobby.Members {
			members = append(members, m.AccountID)
		}
	}

	isLeader := current.LeaderID == accountID
	if isLeader {
		if err := p.assignSquad(ctx, members); err != nil {
			return fmt.Errorf("assign squad: %w", err)
		}
	}
	presenceParty, err := newPresenceParty(me.DisplayName, c.config.platform, p.Party, current, len(members), isLeader)
	if err != nil {
		return err
	}
	return c.setPresenceParty(ctx, presenceParty)
}

// assignSquad gives all members a position, which only the captain can do.
func (p *ClientParty) assignSquad(ctx context.Context, members []string) error {
	// The account itself always comes first.
	members = slices.DeleteFunc(slices.Clone(members), func(id string) bool { return id == p.accountID })
	update := party.Meta{}
	if err := update.SetSquadAssignments(slices.Insert(members, 0, p.accountID)); err != nil {
		return err
	}
	if p.Meta[party.MetaSquadInformation] == update[party.MetaSquadInformation] {
		return nil
	}
	return p.UpdateMeta(ctx, party.MetaUpdate{Update: update})
}

func eosJoinability(config party.Config) eos.Joinability {
	if config.Joinability == party.JoinabilityOpen {
		return eos.JoinabilityOpen
	}
	return eos.JoinabilityInviteOnly
}

// presenceParty is how a party is represented in the presence of a member.
type presenceParty struct {
	activity string
	props    map[string]string
	eos      eos.PresenceParty
}

func newPresenceParty(displayName string, platform consts.Platform, lobby party.Party, social *eos.Party, size int, isLeader bool) (*presenceParty, error) {
	open := lobby.Config.Joinability == party.JoinabilityOpen
	switch party.PresencePermission(lobby.Meta[party.MetaPresencePermission]) {
	case party.PresencePermissionLeader:
		open = open && isLeader
	case party.PresencePermissionNoone:
		open = false
	}

	joinInfo := map[string]any{"bIsPrivate": true}
	if open {
		joinInfo = map[string]any{
			"sDN": displayName,
			"sP":  platform,
			"p":   lobby.ID,
			"d":   "Fortnite",
			"b":   party.BuildID(lobby.ID),
			"f":   6,
			"nAR": 0,
			"pc":  size,
		}
	}
	data, err := json.Marshal(joinInfo)
	if err != nil {
		return nil, err
	}

	return &presenceParty{
		activity: fmt.Sprintf("Lobby - %d / %d", size, social.Config.MaxSize),
		// The first letter of a value is its type.
		props: map[string]string{
			"party.joininfodata.286331153": "m" + string(data),
			"FortPartySize":                "i" + strconv.Itoa(size),
			"FortBasicInfo":                `m{"homeBaseRating":0}`,
			"FortLFG":                      "i0",
			"FortSubGame":                  "i1",
			"FortGameplayStats":            `m{"state":"","playlist":"None","numKills":0,"bFellToDeath":false}`,
			"SocialStatus":                 `m{"attendingSocialEventIds":[]}`,
			"IslandCode":                   "s",
			"IsInZone":                     "bfalse",
			"InUnjoinableMatch":            "bfalse",
		},
		eos: eos.PresenceParty{
			ID:             social.ID,
			Joinability:    social.Config.Joinability,
			ClientJoinable: social.Config.Joinability == eos.JoinabilityOpen,
			MemberCount:    size,
		},
	}, nil
}

// maintainParty keeps the party alive until ctx is done, or there is none and
// none is supposed to be created. It must be called without holding the lock.
func (c *Client) maintainParty(ctx context.Context) {
	ticker := time.NewTicker(partyKeepAliveInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}

		c.party.mu.Lock()
		if ctx.Err() != nil {
			c.party.mu.Unlock()
			return
		}
		if c.party.lobbyID == "" && !c.party.keep {
			c.stopMaintainParty()
			c.party.mu.Unlock()
			return
		}
		c.keepPartyAlive(ctx)
		if ctx.Err() != nil {
			c.party.mu.Unlock()
			return
		}
		done := c.party.lobbyID == "" && !c.party.keep
		if done {
			c.stopMaintainParty()
		}
		c.party.mu.Unlock()
		if done {
			return
		}
	}
}

func (c *Client) keepPartyAlive(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, partyBackgroundTimeout)
	defer cancel()

	if c.party.lobbyID != "" {
		accountID, err := c.accountID(ctx)
		if err == nil {
			err = c.Services.EOS.KeepPartyAlive(ctx, party.EOSPartyID(c.party.lobbyID), accountID)
		}
		if err == nil {
			return
		}
		if !isPartyGone(err) {
			c.logPartyError("keep party alive", err)
			return
		}
		c.party.lobbyID = ""
	}
	c.logPartyError(c.ensurePartyAction(), c.ensureParty(ctx))
}

// handlePartyEvent reacts to events that affect the party. It does not block
// and is called without holding the lock.
func (c *Client) handlePartyEvent(event events.Event) {
	switch e := event.(type) {
	case *stomp.Connected, *xmpp.Connected:
		c.schedulePartyUpdate("", true)
	case *stomp.ConversationMembersJoined:
		if e.Type == eos.ConversationTypeParty {
			c.party.chatReportable.Store(e.Reportable)
		}
	case *stomp.PartyUpdated:
		c.party.chatReportable.Store(e.Reportable)
		c.schedulePartyUpdate(e.PartyID, false)
	case *stomp.PartyMemberJoined:
		c.schedulePartyUpdate(e.PartyID, false)
	case *stomp.PartyMemberLeft:
		c.schedulePartyUpdate(e.PartyID, false)
	case *stomp.PartyMemberKicked:
		c.schedulePartyUpdate(e.PartyID, false)
	case *stomp.PartyMemberExpired:
		c.schedulePartyUpdate(e.PartyID, false)
	case *stomp.PartyDisbanded:
		c.schedulePartyUpdate(e.PartyID, false)
	}
}

func (c *Client) schedulePartyUpdate(eosPartyID string, reconnect bool) {
	ctx := c.backgroundContext()
	c.party.updateMu.Lock()
	if c.party.updatePending {
		c.party.updateReconnect = c.party.updateReconnect || reconnect
		if c.party.updatePartyID != eosPartyID {
			c.party.updatePartyID = ""
		}
	} else {
		c.party.updatePending = true
		c.party.updateReconnect = reconnect
		c.party.updatePartyID = eosPartyID
	}
	c.party.updateCtx = ctx
	if c.party.updateRunning {
		c.party.updateMu.Unlock()
		return
	}
	c.party.updateRunning = true
	c.party.updateMu.Unlock()

	go c.runPartyUpdates()
}

func (c *Client) runPartyUpdates() {
	for {
		c.party.updateMu.Lock()
		if !c.party.updatePending || c.party.updateCtx == nil || c.party.updateCtx.Err() != nil {
			c.party.updatePending = false
			c.party.updateRunning = false
			c.party.updateReconnect = false
			c.party.updatePartyID = ""
			c.party.updateCtx = nil
			c.party.updateMu.Unlock()
			return
		}
		ctx := c.party.updateCtx
		partyID := c.party.updatePartyID
		reconnect := c.party.updateReconnect
		c.party.updatePending = false
		c.party.updateReconnect = false
		c.party.updatePartyID = ""
		c.party.updateMu.Unlock()

		c.updatePartyContext(ctx, partyID, reconnect)
	}
}

// updatePartyContext refreshes the current party, if its ID is eosPartyID or
// that is empty. reconnect must be set after a connection was established, to
// associate it with the party. It is called without holding the lock.
func (c *Client) updatePartyContext(ctx context.Context, eosPartyID string, reconnect bool) {
	ctx, cancel := context.WithTimeout(ctx, partyBackgroundTimeout)
	defer cancel()

	c.party.mu.Lock()
	defer c.party.mu.Unlock()
	if ctx.Err() != nil {
		return
	}

	if c.party.lobbyID == "" {
		if reconnect && c.party.keep {
			c.logPartyError("create party", c.ensureParty(ctx))
		}
		return
	}
	if eosPartyID != "" && eosPartyID != party.EOSPartyID(c.party.lobbyID) {
		return
	}
	if reconnect {
		if err := c.reconnectParty(ctx); err != nil && !isPartyGone(err) {
			c.logPartyError("reconnect to party", err)
			return
		}
	}
	c.logPartyError("refresh party", c.refreshParty(ctx))
}

func (c *Client) reconnectParty(ctx context.Context) error {
	ids, err := c.EOSConnectionIDs()
	if err != nil {
		return err
	}
	accountID, err := c.accountID(ctx)
	if err != nil {
		return err
	}
	return c.Services.EOS.ConnectParty(ctx, c.config.deploymentID, party.EOSPartyID(c.party.lobbyID), accountID, ids.Public)
}

// logPartyError logs errors of work that is not done on behalf of a caller.
func (c *Client) logPartyError(action string, err error) {
	// Everything is done again once connected.
	if err != nil && !errors.Is(err, stomp.ErrNotOpen) && !errors.Is(err, context.Canceled) {
		c.config.logger.Warn("failed to "+action, "error", err)
	}
}

// keepParty makes the client always have a party, if enabled by [WithParty]. It
// is called without holding the lock.
func (c *Client) keepParty(ctx context.Context) error {
	if c.config.party == nil {
		return nil
	}
	c.party.mu.Lock()
	defer c.party.mu.Unlock()
	if c.party.lobbyID == "" {
		if _, err := c.createParty(ctx, *c.config.party); err != nil {
			return err
		}
	}
	c.party.keep = true
	return nil
}

// closeParty leaves the party without creating another one. It is called
// without holding the lock.
func (c *Client) closeParty(ctx context.Context) error {
	c.party.mu.Lock()
	defer c.party.mu.Unlock()
	c.party.keep = false
	c.stopMaintainParty()
	if c.party.lobbyID == "" {
		return nil
	}
	accountID, err := c.accountID(ctx)
	if err == nil {
		err = c.leaveParty(ctx, c.party.lobbyID, accountID)
	}
	c.party.lobbyID = ""
	return err
}
