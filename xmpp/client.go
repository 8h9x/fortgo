// Package xmpp receives notifications about friends and parties from Epic's
// XMPP service.
//
// Being connected is also what makes an account appear to be online to the
// legacy party service: the address returned by [Client.JID] is needed to join
// parties.
package xmpp

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/8h9x/fortgo/auth"
	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/events"
	"github.com/8h9x/fortgo/internal/realtime"
)

var (
	// ErrAlreadyOpen is returned when opening a connection twice.
	ErrAlreadyOpen = realtime.ErrAlreadyOpen
	// ErrNotOpen is returned by methods that need a connection, including while
	// it is being reestablished.
	ErrNotOpen = realtime.ErrNotOpen
)

const pingInterval = 30 * time.Second

// Config configures a [Client].
type Config struct {
	// Tokens supplies account tokens, which must contain the account ID. Required.
	Tokens auth.TokenSource
	// OnEvent is called with each event, one at a time. If nil, events are
	// discarded. It must not call Client.Close, which waits for it to return:
	// close from another goroutine instead.
	OnEvent func(event events.Event)

	Platform   consts.Platform // default: consts.PlatformWindows
	Domain     string          // default: consts.XMPPDomain
	URL        string          // default: consts.XMPPService
	HTTPClient *http.Client    // used to connect, default: http.DefaultClient
	Logger     *slog.Logger    // default: slog.Default()
}

// Client maintains a connection to the XMPP service. After [Client.Open] it is
// reestablished whenever it is lost, until [Client.Close] is called.
type Client struct {
	cfg      Config
	logger   *slog.Logger
	session  *realtime.Session
	resource string

	mu  sync.Mutex
	jid string
}

// New returns a Client that is not connected yet.
func New(cfg Config) *Client {
	if cfg.Platform == "" {
		cfg.Platform = consts.PlatformWindows
	}
	if cfg.Domain == "" {
		cfg.Domain = consts.XMPPDomain
	}
	if cfg.URL == "" {
		cfg.URL = consts.XMPPService
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	if cfg.OnEvent == nil {
		cfg.OnEvent = func(events.Event) {}
	}

	var id [16]byte
	_, _ = rand.Read(id[:]) // never returns an error
	c := &Client{
		cfg:    cfg,
		logger: cfg.Logger.With("connection", "xmpp"),
		// The resource is kept when reconnecting, so that the party service
		// recognizes the connection of a party member.
		resource: fmt.Sprintf("V2:Fortnite:%s::%X", cfg.Platform, id),
	}
	c.session = &realtime.Session{
		Serve:    c.serve,
		Dispatch: cfg.OnEvent,
		Logger:   c.logger,
	}
	return c
}

// Open connects and returns once the connection can be used. ctx only applies
// to that, not to the connection itself. No further attempts are made if it
// fails.
func (c *Client) Open(ctx context.Context) error {
	return c.session.Open(ctx)
}

// Close disconnects. The client can be opened again afterwards.
func (c *Client) Close() {
	c.session.Close()
}

// JID returns the full address of the current connection, or [ErrNotOpen].
func (c *Client) JID() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.jid == "" {
		return "", ErrNotOpen
	}
	return c.jid, nil
}

func (c *Client) setJID(jid string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.jid = jid
}

// conn is the state of a single connection.
type conn struct {
	*realtime.Conn
	client *Client
}

func (c *Client) serve(ctx context.Context, ready func() bool) error {
	if c.cfg.Tokens == nil {
		return auth.ErrNotAuthenticated
	}
	token, err := c.cfg.Tokens.Token(ctx)
	if err != nil {
		return fmt.Errorf("get token: %w", err)
	}
	if token == nil || token.AccountID == "" {
		return errors.New("token does not contain an account ID")
	}

	ws, err := realtime.Dial(ctx, realtime.DialConfig{
		URL:        c.cfg.URL,
		HTTPClient: c.cfg.HTTPClient,
		Protocol:   "xmpp",
		Goodbye:    []byte(closeStream),
	}, c.cfg.Tokens, token.AccessToken)
	if err != nil {
		return err
	}
	defer ws.Release()
	s := &conn{Conn: ws, client: c}

	jid, err := s.handshake(token)
	if err != nil {
		return err
	}

	c.setJID(jid)
	if !ready() {
		c.setJID("")
		return nil
	}
	c.session.Emit(&Connected{JID: jid})

	err = s.receive(jid)
	c.setJID("")
	if ctx.Err() == nil {
		c.session.Emit(&Disconnected{Err: err})
	}
	return err
}

// handshake authenticates and binds the connection to the client's resource.
func (s *conn) handshake(token *auth.Token) (jid string, err error) {
	if _, err := s.openStream(); err != nil {
		return "", err
	}

	credentials := "\x00" + token.AccountID + "\x00" + token.AccessToken
	if err := s.send(saslAuth{
		Mechanism: "PLAIN",
		Value:     base64.StdEncoding.EncodeToString([]byte(credentials)),
	}); err != nil {
		return "", err
	}
	reply, err := s.next()
	if err != nil {
		return "", fmt.Errorf("authenticate: %w", err)
	}
	if reply.XMLName.Local != "success" {
		if !strings.Contains(reply.Inner, "temporary-auth-failure") {
			auth.Invalidate(s.client.cfg.Tokens, token.AccessToken)
		}
		return "", fmt.Errorf("authenticate: rejected: %s", strings.TrimSpace(reply.Inner))
	}

	// The stream is restarted after authenticating.
	features, err := s.openStream()
	if err != nil {
		return "", err
	}

	reply, err = s.request(iq{ID: "bind", Type: "set", Bind: &bind{Resource: s.client.resource}})
	if err != nil {
		return "", fmt.Errorf("bind resource: %w", err)
	}
	if reply.Bind == nil || reply.Bind.JID == "" {
		return "", errors.New("bind resource: no address was assigned")
	}
	if features.Session != nil {
		if _, err := s.request(iq{ID: "session", Type: "set", Session: &struct{}{}}); err != nil {
			return "", fmt.Errorf("start session: %w", err)
		}
	}

	// Without an initial presence no messages are delivered.
	if err := s.send(presenceStanza{}); err != nil {
		return "", err
	}
	return reply.Bind.JID, nil
}

// openStream opens a stream and returns its features.
func (s *conn) openStream() (*stanza, error) {
	if err := s.send(openStream{To: s.client.cfg.Domain, Version: "1.0"}); err != nil {
		return nil, fmt.Errorf("open stream: %w", err)
	}
	for {
		reply, err := s.next()
		if err != nil {
			return nil, fmt.Errorf("open stream: %w", err)
		}
		if reply.XMLName.Local == "features" {
			return reply, nil
		}
	}
}

// request sends an iq stanza and waits for its result. It is only used while
// connecting, when nothing else reads from the connection.
func (s *conn) request(request iq) (*stanza, error) {
	if err := s.send(request); err != nil {
		return nil, err
	}
	for {
		reply, err := s.next()
		if err != nil {
			return nil, err
		}
		if reply.XMLName.Local != "iq" || reply.ID != request.ID {
			continue
		}
		if reply.Type != "result" {
			return nil, fmt.Errorf("rejected: %s", strings.TrimSpace(reply.Inner))
		}
		return reply, nil
	}
}

// receive handles stanzas until the connection is lost.
func (s *conn) receive(jid string) error {
	// Servers have to reply to pings, so receiving nothing at all in between
	// two of them means that the connection is dead.
	var (
		received atomic.Bool
		pingSeq  atomic.Uint64
	)
	received.Store(true)
	s.Heartbeat(pingInterval, func() error {
		if !received.Swap(false) {
			return errors.New("server does not respond")
		}
		id := fmt.Sprintf("ping-%d", pingSeq.Add(1))
		return s.send(iq{ID: id, Type: "get", To: s.client.cfg.Domain, From: jid, Ping: &struct{}{}})
	})

	for {
		st, err := s.next()
		if err != nil {
			return err
		}
		received.Store(true)

		switch st.XMLName.Local {
		case "message":
			s.handleMessage(st)
		case "presence":
			s.handlePresence(st)
		case "iq":
			if st.Type == "get" && st.Ping != nil {
				if err := s.send(iq{ID: st.ID, Type: "result", To: st.From}); err != nil {
					return err
				}
			}
		}
	}
}

func (s *conn) send(element any) error {
	data, err := xml.Marshal(element)
	if err != nil {
		return err
	}
	return s.Write(data)
}

// next returns the next element that does not end the stream.
func (s *conn) next() (*stanza, error) {
	data, err := s.Read()
	if err != nil {
		return nil, err
	}
	st := &stanza{}
	if err := xml.Unmarshal(data, st); err != nil {
		return nil, fmt.Errorf("decode stanza: %w", err)
	}
	switch st.XMLName.Local {
	case "error":
		return nil, fmt.Errorf("stream error: %s", strings.TrimSpace(st.Inner))
	case "close":
		return nil, errors.New("stream closed by server")
	}
	return st, nil
}
