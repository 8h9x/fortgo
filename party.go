package fortgo

import (
	"context"
	"errors"
	"fmt"
	"maps"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/eos"
	"github.com/8h9x/fortgo/party"
	"github.com/8h9x/fortgo/request"
)

// ErrNoParty is returned if the account is not a member of a party.
var ErrNoParty = errors.New("not in a party")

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

	if err := p.setEOSJoinability(ctx, eosJoinability(applied)); err != nil {
		return fmt.Errorf("update EOS party: %w", err)
	}

	p.client.updatePartyContext(ctx, party.EOSPartyID(p.ID), false)
	return p.Refresh(ctx)
}

func (p *ClientParty) setEOSJoinability(ctx context.Context, joinability eos.Joinability) error {
	service := p.client.Services.EOS
	for attempt := 1; ; attempt++ {
		current, err := service.GetParty(ctx, party.EOSPartyID(p.ID))
		if err != nil {
			return err
		}
		current.Config.Joinability = joinability
		_, err = service.UpdateParty(ctx, current.ID, eos.PartyUpdatePayload{
			Revision: current.Revision,
			Config:   &current.Config,
		})
		if attempt == maxPartyUpdateAttempts || !request.HasErrorCode(err, consts.ErrorSocialPartyStaleRevision) {
			return err
		}
	}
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

// editMemberMeta sends what edit changes about the metadata of the account's own
// member, if anything, and returns it.
func (p *ClientParty) editMemberMeta(ctx context.Context, edit func(party.Meta) error) (party.Meta, error) {
	var changed party.Meta
	err := p.retryIfStale(ctx, func() error {
		self := p.self()
		if self == nil {
			return ErrNoParty
		}
		changed = applyMeta(self.Meta, party.MetaUpdate{}) // a copy
		if err := edit(changed); err != nil {
			return err
		}
		maps.DeleteFunc(changed, func(key, value string) bool {
			old, ok := self.Meta[key]
			return ok && old == value
		})
		if len(changed) == 0 {
			return nil
		}
		return p.updateMemberMeta(ctx, party.MetaUpdate{Update: changed})
	})
	return changed, err
}

// SetOutfit changes the outfit of the account. id is the part of its template ID
// behind the colon, such as "CID_028_Athena_Commando_F". variants are the
// indexes of the selected styles, one for each channel of the outfit. It also
// applies to parties that are created or joined later, until
// [Client.Disconnect] is called.
func (p *ClientParty) SetOutfit(ctx context.Context, id string, variants ...int) error {
	if _, err := p.editMemberMeta(ctx, func(m party.Meta) error { return m.SetOutfit(id, variants...) }); err != nil {
		return err
	}
	p.client.party.member.rememberOutfit(id, variants)
	return nil
}

// SetLevel changes the level that is displayed for the account. Like the outfit,
// it also applies to later parties.
func (p *ClientParty) SetLevel(ctx context.Context, level int) error {
	if _, err := p.editMemberMeta(ctx, func(m party.Meta) error { return m.SetLevel(level) }); err != nil {
		return err
	}
	p.client.party.member.rememberLevel(level)
	return nil
}

// SetReady changes whether the account is ready to play.
func (p *ClientParty) SetReady(ctx context.Context, ready bool) error {
	_, err := p.editMemberMeta(ctx, func(m party.Meta) error { return m.SetReady(ready) })
	return err
}

// SetEmote performs an emote until [ClientParty.StopEmote] is called. id is the
// part of its template ID behind the colon, such as "EID_Floss", or the path of
// an asset for emotes that are not next to the others in the game files.
func (p *ClientParty) SetEmote(ctx context.Context, id string) error {
	// Games only notice a new emote once the previous one ended.
	if err := p.StopEmote(ctx); err != nil {
		return err
	}
	_, err := p.editMemberMeta(ctx, func(m party.Meta) error { return m.SetEmote(id) })
	return err
}

// StopEmote ends the current emote, if any.
func (p *ClientParty) StopEmote(ctx context.Context) error {
	_, err := p.editMemberMeta(ctx, func(m party.Meta) error { return m.SetEmote("") })
	return err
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
