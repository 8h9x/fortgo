package fortgo

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/eos"
	"github.com/8h9x/fortgo/party"
	"github.com/8h9x/fortgo/request"
)

var (
	// ErrNoParty is returned if the account is not a member of a party.
	ErrNoParty = errors.New("not in a party")
	// ErrNotCaptain is returned if only the captain can do what was asked.
	ErrNotCaptain = errors.New("not the party captain")
)

// How often an update is sent if others keep changing the party meanwhile.
const maxPartyUpdateAttempts = 3

// ClientParty is the party the account is a member of. It is a snapshot that
// only changes when its methods are called, see [ClientParty.Refresh]. Unlike
// [Client] it is not safe for concurrent use.
type ClientParty struct {
	client    *Client
	accountID string
	party.Party
}

// Party returns the current party of the account, or [ErrNoParty]. If the client
// is creating, joining or leaving one, it waits until that is done.
func (c *Client) Party(ctx context.Context) (*ClientParty, error) {
	accountID, err := c.accountID(ctx)
	if err != nil {
		return nil, err
	}
	// Members are announced before the lobby exists, so listeners may call this
	// while the party is still being created.
	c.party.mu.RLock()
	defer c.party.mu.RUnlock()
	state, err := c.Services.Party.GetUser(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if len(state.Current) == 0 {
		return nil, ErrNoParty
	}
	return &ClientParty{c, accountID, state.Current[0]}, nil
}

// Refresh fetches the current state of the party.
func (p *ClientParty) Refresh(ctx context.Context) error {
	current, err := p.client.Services.Party.Get(ctx, p.ID)
	if err != nil {
		return err
	}
	p.Party = current
	return nil
}

// Leave leaves the party. If [WithParty] is used, another one is created.
func (p *ClientParty) Leave(ctx context.Context) error {
	c := p.client
	c.party.mu.Lock()
	defer c.party.mu.Unlock()
	if err := c.leaveParty(ctx, p.ID, p.accountID); err != nil {
		return err
	}
	c.ensurePartyBackground()
	return nil
}

// Kick removes a member, which only the captain can do.
func (p *ClientParty) Kick(ctx context.Context, memberID string) error {
	return p.client.Services.EOS.RemovePartyMember(ctx, party.EOSPartyID(p.ID), memberID)
}

// Promote makes another member the captain, which only the captain can do.
func (p *ClientParty) Promote(ctx context.Context, memberID string) error {
	if err := p.client.Services.Party.Promote(ctx, p.ID, memberID); err != nil {
		return err
	}
	if err := p.client.Services.EOS.PromotePartyMember(ctx, party.EOSPartyID(p.ID), memberID); err != nil {
		return fmt.Errorf("promote EOS party member: %w", err)
	}
	return nil
}

// Invite invites a friend. This is also how to accept a request to join, see
// [stomp.PartyJoinRequestCreated].
func (p *ClientParty) Invite(ctx context.Context, friendID string) error {
	return p.client.Services.EOS.InviteToParty(ctx, p.accountID, friendID)
}

// SetPrivacy changes who can join the party, which only the captain can do.
func (p *ClientParty) SetPrivacy(ctx context.Context, privacy party.Privacy) error {
	baseConfig, meta, err := privacy.Settings()
	if err != nil {
		return err
	}
	var applied party.Config
	err = p.retryIfStale(ctx, func() error {
		cfg := baseConfig
		cfg.MaxSize = p.Config.MaxSize
		cfg.JoinConfirmation = p.Config.JoinConfirmation
		if err := p.client.Services.Party.Update(ctx, p.ID, party.UpdatePayload{
			Revision: p.Revision,
			Config:   &cfg,
			Meta:     meta,
		}); err != nil {
			return err
		}
		applied = cfg
		return nil
	})
	if err != nil {
		return err
	}
	p.Config.Joinability = applied.Joinability
	p.Config.Discoverability = applied.Discoverability
	p.Meta = applyMeta(p.Meta, meta)
	p.Revision++

	joinability := eosJoinability(applied)
	if err := p.updateEOSConfig(ctx, func(cfg *eos.PartyConfig) { cfg.Joinability = joinability }); err != nil {
		return fmt.Errorf("update EOS party: %w", err)
	}

	p.client.updatePartyContext(ctx, party.EOSPartyID(p.ID), false)
	return p.Refresh(ctx)
}

// SetMaxSize changes how many members the party can have, which only the
// captain can do.
func (p *ClientParty) SetMaxSize(ctx context.Context, maxSize int) error {
	if err := p.UpdateConfig(ctx, party.Config{MaxSize: maxSize}); err != nil {
		return err
	}
	if err := p.updateEOSConfig(ctx, func(cfg *eos.PartyConfig) { cfg.MaxSize = maxSize }); err != nil {
		return fmt.Errorf("update EOS party: %w", err)
	}
	p.client.updatePartyContext(ctx, party.EOSPartyID(p.ID), false)
	return nil
}

func (p *ClientParty) updateEOSConfig(ctx context.Context, edit func(*eos.PartyConfig)) error {
	service := p.client.Services.EOS
	for attempt := 1; ; attempt++ {
		current, err := service.GetParty(ctx, party.EOSPartyID(p.ID))
		if err != nil {
			return err
		}
		edit(&current.Config)
		_, err = service.UpdateParty(ctx, current.ID, eos.PartyUpdatePayload{
			Revision: current.Revision,
			Config:   &current.Config,
		})
		if attempt == maxPartyUpdateAttempts || !request.HasErrorCode(err, consts.ErrorSocialPartyStaleRevision) {
			return err
		}
	}
}

// EditMeta changes metadata of the party, which only the captain can do. edit
// is given a copy of the current metadata, possibly more than once, and what it
// changes is sent. The setters of [party.Meta] are meant to be used here:
//
//	err := p.EditMeta(ctx, func(m party.Meta) error {
//		m.SetSquadFill(false)
//		return m.SetPlaylist("playlist_defaultduo", -1)
//	})
func (p *ClientParty) EditMeta(ctx context.Context, edit func(party.Meta) error) error {
	return p.retryIfStale(ctx, func() error {
		update, err := diffMeta(p.Meta, edit)
		if err != nil || isEmptyUpdate(update) {
			return err
		}
		err = p.client.Services.Party.Update(ctx, p.ID, party.UpdatePayload{Revision: p.Revision, Meta: update})
		if err != nil {
			return err
		}
		p.Meta = applyMeta(p.Meta, update)
		p.Revision++
		return nil
	})
}

// UpdateMeta changes metadata of the party, which only the captain can do.
func (p *ClientParty) UpdateMeta(ctx context.Context, update party.MetaUpdate) error {
	if err := p.update(ctx, nil, update); err != nil {
		return err
	}
	p.Meta = applyMeta(p.Meta, update)
	p.Revision++
	return nil
}

// UpdateConfig changes settings of the party, which only the captain can do.
// Fields that are empty are left unchanged.
func (p *ClientParty) UpdateConfig(ctx context.Context, config party.Config) error {
	if err := p.update(ctx, &config, party.MetaUpdate{}); err != nil {
		return err
	}
	return p.Refresh(ctx)
}

func (p *ClientParty) update(ctx context.Context, config *party.Config, meta party.MetaUpdate) error {
	return p.retryIfStale(ctx, func() error {
		return p.client.Services.Party.Update(ctx, p.ID, party.UpdatePayload{
			Revision: p.Revision,
			Config:   config,
			Meta:     meta,
		})
	})
}

// UpdateMemberMeta changes metadata of the account's own member.
func (p *ClientParty) UpdateMemberMeta(ctx context.Context, update party.MetaUpdate) error {
	return p.retryIfStale(ctx, func() error {
		return p.updateMemberMeta(ctx, update)
	})
}

// updateMemberMeta is [ClientParty.UpdateMemberMeta] without retrying.
func (p *ClientParty) updateMemberMeta(ctx context.Context, update party.MetaUpdate) error {
	self := p.self()
	if self == nil {
		return ErrNoParty
	}
	if err := p.client.Services.Party.UpdateMember(ctx, p.ID, p.accountID, self.Revision, update); err != nil {
		return err
	}
	self.Meta = applyMeta(self.Meta, update)
	self.Revision++
	return nil
}

// EditMemberMeta changes metadata of the account's own member, like
// [ClientParty.EditMeta] does for the party. Unlike changes made by
// [ClientParty.SetOutfit] and similar methods, they only apply to this party.
func (p *ClientParty) EditMemberMeta(ctx context.Context, edit func(party.Meta) error) error {
	return p.retryIfStale(ctx, func() error {
		self := p.self()
		if self == nil {
			return ErrNoParty
		}
		update, err := diffMeta(self.Meta, edit)
		if err != nil || isEmptyUpdate(update) {
			return err
		}
		return p.updateMemberMeta(ctx, update)
	})
}

// diffMeta calls edit with a copy of meta and returns what it changed.
func diffMeta(meta party.Meta, edit func(party.Meta) error) (party.MetaUpdate, error) {
	edited := applyMeta(meta, party.MetaUpdate{}) // a copy
	if err := edit(edited); err != nil {
		return party.MetaUpdate{}, err
	}
	update := party.MetaUpdate{Update: party.Meta{}}
	for key, value := range edited {
		if old, ok := meta[key]; !ok || old != value {
			update.Update[key] = value
		}
	}
	for key := range meta {
		if _, ok := edited[key]; !ok {
			update.Delete = append(update.Delete, key)
		}
	}
	slices.Sort(update.Delete)
	return update, nil
}

func isEmptyUpdate(update party.MetaUpdate) bool {
	return len(update.Update) == 0 && len(update.Delete) == 0
}

// setRemembered changes the account's own member, also in parties entered
// later until [Client.Disconnect] is called. key names what edit changes.
func (p *ClientParty) setRemembered(ctx context.Context, key string, edit func(party.Meta) error) error {
	if err := p.EditMemberMeta(ctx, edit); err != nil {
		return err
	}
	p.client.party.member.remember(key, edit)
	return nil
}

// SetOutfit changes the outfit of the account. id is the part of its template ID
// behind the colon, such as "CID_028_Athena_Commando_F". variants are the
// indexes of the selected styles, one for each channel of the outfit. It also
// applies to parties that are created or joined later, until
// [Client.Disconnect] is called.
func (p *ClientParty) SetOutfit(ctx context.Context, id string, variants ...int) error {
	variants = slices.Clone(variants)
	return p.setRemembered(ctx, "outfit", func(m party.Meta) error { return m.SetOutfit(id, variants...) })
}

// SetBackpack changes the back bling of the account, which includes pets. An
// empty ID removes it. Like the outfit, it also applies to later parties.
func (p *ClientParty) SetBackpack(ctx context.Context, id string, variants ...int) error {
	variants = slices.Clone(variants)
	return p.setRemembered(ctx, "backpack", func(m party.Meta) error { return m.SetBackpack(id, variants...) })
}

// SetPickaxe changes the harvesting tool of the account. Like the outfit, it
// also applies to later parties.
func (p *ClientParty) SetPickaxe(ctx context.Context, id string, variants ...int) error {
	variants = slices.Clone(variants)
	return p.setRemembered(ctx, "pickaxe", func(m party.Meta) error { return m.SetPickaxe(id, variants...) })
}

// SetShoes changes the kicks of the account. An empty ID removes them. Like the
// outfit, they also apply to later parties.
func (p *ClientParty) SetShoes(ctx context.Context, id string) error {
	return p.setRemembered(ctx, "shoes", func(m party.Meta) error { return m.SetShoes(id) })
}

// SetBanner changes the banner of the account, see [party.Meta.SetBanner]. Like
// the outfit, it also applies to later parties.
func (p *ClientParty) SetBanner(ctx context.Context, iconID, colorID string) error {
	return p.setRemembered(ctx, "banner", func(m party.Meta) error { return m.SetBanner(iconID, colorID) })
}

// SetLevel changes the level that is displayed for the account. Like the outfit,
// it also applies to later parties.
func (p *ClientParty) SetLevel(ctx context.Context, level int) error {
	return p.setRemembered(ctx, "level", func(m party.Meta) error { return m.SetLevel(level) })
}

// SetReady changes whether the account is ready to play.
func (p *ClientParty) SetReady(ctx context.Context, ready bool) error {
	return p.EditMemberMeta(ctx, func(m party.Meta) error { return m.SetReady(ready) })
}

// SetEmote performs an emote until [ClientParty.StopEmote] is called. id is the
// part of its template ID behind the colon, such as "EID_Floss", or the path of
// an asset for emotes that are not next to the others in the game files.
func (p *ClientParty) SetEmote(ctx context.Context, id string) error {
	return p.emote(ctx, func(m party.Meta) error { return m.SetEmote(id) })
}

// SetEmoji shows an emoticon, such as "Emoji_GG", until [ClientParty.StopEmote]
// is called.
func (p *ClientParty) SetEmoji(ctx context.Context, id string) error {
	return p.emote(ctx, func(m party.Meta) error { return m.SetEmoji(id) })
}

func (p *ClientParty) emote(ctx context.Context, edit func(party.Meta) error) error {
	// Games only notice a new emote once the previous one ended.
	if err := p.StopEmote(ctx); err != nil {
		return err
	}
	return p.EditMemberMeta(ctx, edit)
}

// StopEmote ends the current emote or emoticon, if any.
func (p *ClientParty) StopEmote(ctx context.Context) error {
	return p.EditMemberMeta(ctx, func(m party.Meta) error { return m.SetEmote("") })
}

// SetHidden hides a member from the lobby, or shows them again, which only the
// captain can do. Hidden members remain in the party, but without a position
// in the lobby. This lasts until the account enters another party, and only
// works for parties created or joined by the client.
func (p *ClientParty) SetHidden(ctx context.Context, memberID string, hidden bool) error {
	c := p.client
	c.party.mu.Lock()
	defer c.party.mu.Unlock()
	if c.party.lobbyID != p.ID {
		return ErrNoParty
	}
	current, err := c.currentEOSParty(ctx, p.accountID)
	if err != nil {
		return err
	}
	if current == nil || current.LeaderID != p.accountID {
		return ErrNotCaptain
	}
	if hidden {
		if c.party.hidden == nil {
			c.party.hidden = map[string]bool{}
		}
		c.party.hidden[memberID] = true
	} else {
		delete(c.party.hidden, memberID)
	}
	return c.publishParty(ctx)
}

// ConfirmMember lets an account join that waits for confirmation, see
// [xmpp.PartyMemberRequiresConfirmation]. Only the captain can do this.
func (p *ClientParty) ConfirmMember(ctx context.Context, memberID string) error {
	return p.client.Services.Party.ConfirmMember(ctx, p.ID, memberID)
}

// RejectMember is the opposite of [ClientParty.ConfirmMember].
func (p *ClientParty) RejectMember(ctx context.Context, memberID string) error {
	return p.client.Services.Party.RejectMember(ctx, p.ID, memberID)
}

func (p *ClientParty) self() *party.Member {
	for i := range p.Members {
		if p.Members[i].AccountID == p.accountID {
			return &p.Members[i]
		}
	}
	return nil
}

// retryIfStale calls update again after refreshing the party if it fails
// because the party was changed by someone else.
func (p *ClientParty) retryIfStale(ctx context.Context, update func() error) error {
	for attempt := 1; ; attempt++ {
		err := update()
		if attempt == maxPartyUpdateAttempts || !request.HasErrorCode(err, consts.ErrorSocialPartyStaleRevision) {
			return err
		}
		if err := p.Refresh(ctx); err != nil {
			return fmt.Errorf("refresh party: %w", err)
		}
	}
}

func applyMeta(meta party.Meta, update party.MetaUpdate) party.Meta {
	result := maps.Clone(meta)
	if result == nil {
		result = party.Meta{}
	}
	maps.Copy(result, update.Update)
	for _, key := range update.Delete {
		delete(result, key)
	}
	return result
}

// SendMessage sends a chat message to all other members. There is no chat while
// the account is the only member.
func (p *ClientParty) SendMessage(ctx context.Context, text string) error {
	signer, err := p.client.messageSigner(ctx)
	if err != nil {
		return err
	}
	var recipients []string
	for _, m := range p.Members {
		if m.AccountID != p.accountID {
			recipients = append(recipients, m.AccountID)
		}
	}
	conversationID := eos.PartyConversationID(party.EOSPartyID(p.ID))
	send := func(reportable bool) error {
		return p.client.Services.EOS.SendMessage(ctx, signer, conversationID, text, recipients, reportable)
	}

	reportable := p.client.party.chatReportable.Load()
	err = send(reportable)
	if request.HasErrorCode(err, consts.ErrorSocialChatIsReportableMismatch) {
		if err = send(!reportable); err == nil {
			p.client.party.chatReportable.Store(!reportable)
		}
	}
	return err
}
