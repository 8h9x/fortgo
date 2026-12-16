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

// Party returns the current party of the account, or [ErrNoParty].
func (c *Client) Party(ctx context.Context) (*ClientParty, error) {
	accountID, err := c.accountID(ctx)
	if err != nil {
		return nil, err
	}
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
	c.logPartyError("create party", c.ensureParty(ctx))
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
	return p.client.Services.EOS.PromotePartyMember(ctx, party.EOSPartyID(p.ID), memberID)
}

// Invite invites a friend. This is also how to accept a request to join, see
// [stomp.PartyJoinRequestCreated].
func (p *ClientParty) Invite(ctx context.Context, friendID string) error {
	return p.client.Services.EOS.InviteToParty(ctx, p.accountID, friendID)
}

// SetPrivacy changes who can join the party, which only the captain can do.
func (p *ClientParty) SetPrivacy(ctx context.Context, privacy party.Privacy) error {
	config, meta, err := privacy.Settings()
	if err != nil {
		return err
	}
	config.MaxSize = p.Config.MaxSize
	config.JoinConfirmation = p.Config.JoinConfirmation
	if err := p.update(ctx, &config, meta); err != nil {
		return err
	}
	if err := p.setEOSJoinability(ctx, eosJoinability(config)); err != nil {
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
	var self *party.Member
	err := p.retryIfStale(ctx, func() error {
		if self = p.self(); self == nil {
			return ErrNoParty
		}
		return p.client.Services.Party.UpdateMember(ctx, p.ID, p.accountID, self.Revision, update)
	})
	if err != nil {
		return err
	}
	self.Meta = applyMeta(self.Meta, update)
	self.Revision++
	return nil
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

// SendMessage sends a chat message to all members.
func (p *ClientParty) SendMessage(ctx context.Context, text string) error {
	signer, err := p.client.messageSigner(ctx)
	if err != nil {
		return err
	}
	recipients := make([]string, len(p.Members))
	for i, m := range p.Members {
		recipients[i] = m.AccountID
	}
	conversationID := eos.PartyConversationID(party.EOSPartyID(p.ID))
	return p.client.Services.EOS.SendMessage(ctx, signer, conversationID, text, recipients)
}
