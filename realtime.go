package fortgo

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"sync"
	"time"

	"github.com/8h9x/fortgo/eos"
	"github.com/8h9x/fortgo/events"
	"github.com/8h9x/fortgo/presence"
	"github.com/8h9x/fortgo/stomp"
)

// OpenXMPP connects to the XMPP service, which sends notifications about
// friends and legacy parties. Being connected is required to join parties, but
// does not make the account appear online, see [Client.OpenSTOMP].
//
// It returns once the connection is ready. From then on the connection is kept
// open until [Client.CloseXMPP] or [Client.Disconnect] is called. The events are
// defined by the xmpp package.
func (c *Client) OpenXMPP(ctx context.Context) error {
	if err := c.xmpp.Open(ctx); err != nil {
		return fmt.Errorf("open XMPP connection: %w", err)
	}
	return nil
}

// CloseXMPP disconnects from the XMPP service. It may be called at any time.
func (c *Client) CloseXMPP() {
	c.xmpp.Close()
}

// OpenSTOMP connects to EOS Connect, which sends chat messages, presences of
// friends and notifications about EOS parties. It also makes the account appear
// online, unless another presence was set using [WithPresence] or
// [Client.SetPresence].
//
// It returns once the connection is ready. From then on the connection is kept
// open until [Client.CloseSTOMP] or [Client.Disconnect] is called. The events are
// defined by the stomp package.
func (c *Client) OpenSTOMP(ctx context.Context) error {
	if err := c.stomp.Open(ctx); err != nil {
		return fmt.Errorf("open STOMP connection: %w", err)
	}
	return nil
}

// CloseSTOMP disconnects from EOS Connect. It may be called at any time.
func (c *Client) CloseSTOMP() {
	c.stomp.Close()
}

// JID returns the address of the XMPP connection, or an error if it is
// not open.
func (c *Client) JID() (string, error) {
	return c.xmpp.JID()
}

// EOSConnectionIDs returns the IDs of the STOMP connection, or [stomp.ErrNotOpen].
func (c *Client) EOSConnectionIDs() (stomp.ConnectionIDs, error) {
	return c.stomp.ConnectionIDs()
}

// AddEventListeners registers listeners for the events of all connections. Use
// [events.NewListenerFunc] to create them. Each listener receives events one at
// a time and in order, in a goroutine of its own, so a slow listener only holds
// up itself. Wrap it in [events.Async] to handle each event in a new goroutine
// instead, for work that may wait and does not depend on the order.
func (c *Client) AddEventListeners(listeners ...events.Listener) {
	c.events.AddListeners(listeners...)
}

// RemoveEventListeners removes listeners that were added before.
func (c *Client) RemoveEventListeners(listeners ...events.Listener) {
	c.events.RemoveListeners(listeners...)
}

func (c *Client) dispatch(event events.Event) {
	if _, ok := event.(*stomp.Connected); ok {
		go c.republishPresence(c.backgroundContext())
	}
	c.handlePartyEvent(event)
	c.events.Dispatch(event)
}

// presenceState is the presence the account is supposed to have.
type presenceState struct {
	mu     sync.Mutex       // held while publishing, to keep the order
	update *presence.Update // nil to use the one of the config
	party  *presenceParty   // nil if not in a party
}

func (s *presenceState) clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.update = nil
	s.party = nil
}

// SetPresence sets the presence that is visible to friends while the STOMP
// connection is open. It is published right away if it is, and again whenever
// the connection is established, as presences belong to a single connection. To
// never appear online, set [presence.StatusOffline] before opening it. After
// [Client.Disconnect], the one set using [WithPresence] applies again.
//
// Properties that identify the game are added unless update contains them.
func (c *Client) SetPresence(ctx context.Context, update presence.Update) error {
	update.Props = maps.Clone(update.Props)
	update.Connection.Props = maps.Clone(update.Connection.Props)
	c.presence.mu.Lock()
	defer c.presence.mu.Unlock()
	c.presence.update = &update
	return c.publishPresence(ctx)
}

// setPresenceParty sets the party that friends can join. nil means that there
// is none.
func (c *Client) setPresenceParty(ctx context.Context, p *presenceParty) error {
	c.presence.mu.Lock()
	defer c.presence.mu.Unlock()
	c.presence.party = p
	return c.publishPresence(ctx)
}

func (c *Client) republishPresence(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	c.presence.mu.Lock()
	defer c.presence.mu.Unlock()
	if ctx.Err() != nil {
		return
	}
	if err := c.publishPresence(ctx); err != nil && !errors.Is(err, context.Canceled) {
		c.config.logger.Warn("failed to publish presence", "error", err)
	}
}

// publishPresence must be called with c.presence.mu held.
func (c *Client) publishPresence(ctx context.Context) error {
	ids, err := c.stomp.ConnectionIDs()
	if err != nil {
		return nil // published once connected
	}
	accountID, err := c.accountID(ctx)
	if err != nil {
		return err
	}

	update := c.config.presence
	if c.presence.update != nil {
		update = *c.presence.update
	}
	props := map[string]string{
		"EOS_Platform":           string(c.config.platform),
		"EOS_IntegratedPlatform": "EGS",
		"EOS_OnlinePlatformType": "100", // Epic Games
		"EOS_ProductName":        "Fortnite",
		"EOS_ProductVersion":     "++Fortnite+Release-00.00-CL-00000000",
		"EOS_Session":            `{"version":3}`,
		"EOS_Lobby":              `{"version":3}`,
	}
	var eosParty *eos.PresenceParty
	if p := c.presence.party; p != nil && update.Status != presence.StatusOffline {
		update.Activity.Value = cmp.Or(update.Activity.Value, p.activity)
		maps.Copy(props, p.props)
		eosParty = new(p.eos)
		eosParty.Timestamp = time.Now().UTC()
	}
	maps.Copy(props, update.Props)
	update.Props = props

	if err := c.Services.EOS.SetPresence(ctx, c.config.deploymentID, accountID, ids.Public, update); err != nil {
		return err
	}
	if err := c.Services.EOS.SetInternalPresence(ctx, accountID, ids.Private, update.Status, eosParty); err != nil {
		return fmt.Errorf("set internal presence: %w", err)
	}
	return nil
}
