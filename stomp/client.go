// Package stomp receives chat messages, presences and party notifications from
// EOS Connect, which speaks STOMP over a WebSocket connection.
//
// EOS Connect is not documented by Epic. What it sends may change at any time,
// unrecognized messages are delivered as [UnknownMessage].
package stomp

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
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

const (
	// Frames are sent at least this often. The server may ask for fewer.
	heartbeatInterval    = 30 * time.Second
	maxHeartbeatInterval = time.Hour

	statusInvalidToken = 4019
)

// Config configures a [Client].
type Config struct {
	// Tokens supplies EOS tokens (not EOS Connect tokens) for DeploymentID.
	// They must contain the account ID. Required.
	Tokens auth.TokenSource
	// OnEvent is called with each event, one at a time. If nil, events are
	// discarded. It must not call Client.Close, which waits for it to return:
	// close from another goroutine instead.
	OnEvent func(event events.Event)

	DeploymentID string       // default: consts.DeploymentIDLiveFN
	URL          string       // default: consts.STOMPService
	HTTPClient   *http.Client // used to connect, default: http.DefaultClient
	Logger       *slog.Logger // default: slog.Default()
}

// Client maintains a connection to EOS Connect. After [Client.Open] it is
// reestablished whenever it is lost, until [Client.Close] is called.
type Client struct {
	cfg     Config
	logger  *slog.Logger
	session *realtime.Session

	mu  sync.Mutex
	ids ConnectionIDs
}

// ConnectionIDs identify the current connection to other services. They change
// whenever the connection is reestablished.
type ConnectionIDs struct {
	// Public is used to publish presences.
	Public string
	// Private is used to join parties.
	Private string
}

// New returns a Client that is not connected yet.
func New(cfg Config) *Client {
	if cfg.DeploymentID == "" {
		cfg.DeploymentID = consts.DeploymentIDLiveFN
	}
	if cfg.URL == "" {
		cfg.URL = consts.STOMPService
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	if cfg.OnEvent == nil {
		cfg.OnEvent = func(events.Event) {}
	}
	c := &Client{cfg: cfg, logger: cfg.Logger.With("connection", "stomp")}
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

// ConnectionIDs returns the IDs of the current connection, or [ErrNotOpen].
func (c *Client) ConnectionIDs() (ConnectionIDs, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ids == (ConnectionIDs{}) {
		return ConnectionIDs{}, ErrNotOpen
	}
	return c.ids, nil
}

func (c *Client) setConnectionIDs(ids ConnectionIDs) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ids = ids
}

// ServerError is sent by EOS Connect before it closes the connection.
type ServerError struct {
	Message    string `json:"message"`
	StatusCode int    `json:"statusCode"`
}

func (e *ServerError) Error() string {
	msg := cmp.Or(e.Message, "unknown error")
	if e.StatusCode == 0 {
		return "EOS Connect: " + msg
	}
	return fmt.Sprintf("EOS Connect: %s (status %d)", msg, e.StatusCode)
}

// conn is the state of a single connection.
type conn struct {
	*realtime.Conn
	client *Client
	token  *auth.Token
	// IDs of the two subscriptions, which the connection IDs are made of.
	public, private  string
	ready            func() bool // nil once called
	heartbeatStarted bool
	seen             recentIDs
}

func (c *Client) serve(ctx context.Context, ready func() bool) (err error) {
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
		Header: http.Header{
			"Authorization":          {"Bearer " + token.AccessToken},
			"Epic-Connect-Device-Id": {" "},
			"Epic-Connect-Protocol":  {"stomp"},
		},
		Goodbye: frame{Command: commandDisconnect}.encode(),
	}, c.cfg.Tokens, token.AccessToken)
	if err != nil {
		return err
	}
	defer ws.Release()

	suffix := rand.Text()
	s := &conn{
		Conn:    ws,
		client:  c,
		token:   token,
		public:  "sub-eas-" + suffix,
		private: "sub-eas-private-" + suffix,
		ready:   ready,
	}
	defer func() {
		c.setConnectionIDs(ConnectionIDs{})
		if s.ready == nil && ctx.Err() == nil {
			c.session.Emit(&Disconnected{Err: err})
		}
	}()

	err = s.Write(frame{Command: commandConnect, Headers: map[string]string{
		"accept-version": "1.0,1.1,1.2",
		"heart-beat":     fmt.Sprintf("%d,0", heartbeatInterval.Milliseconds()),
		"authorization":  "Bearer " + token.AccessToken,
	}}.encode())
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}

	for {
		data, err := s.Read()
		if err != nil {
			return err
		}
		frames, err := decodeFrames(data)
		if err != nil {
			return err
		}
		for _, f := range frames {
			if err := s.handleFrame(f); err != nil {
				return err
			}
		}
	}
}

func (s *conn) handleFrame(f frame) error {
	switch f.Command {
	case commandConnected:
		if !s.heartbeatStarted {
			s.heartbeatStarted = true
			s.Heartbeat(negotiateHeartbeat(f.Headers["heart-beat"]), func() error {
				return s.Write(heartbeat)
			})
		}
		return s.subscribe(f.Headers["session"])
	case commandMessage:
		return s.handleMessage(f.Body)
	case commandError:
		serverErr := &ServerError{}
		if json.Unmarshal(f.Body, serverErr) != nil || serverErr.Message == "" {
			serverErr.Message = strings.TrimSpace(f.Headers["message"] + " " + string(f.Body))
		}
		return s.fail(serverErr)
	default:
		return nil
	}
}

func (s *conn) fail(err *ServerError) error {
	if err.StatusCode == statusInvalidToken || err.StatusCode == http.StatusUnauthorized {
		auth.Invalidate(s.client.cfg.Tokens, s.token.AccessToken)
	}
	return err
}

// negotiateHeartbeat returns how often to send a heartbeat, given the header of
// the server. It leaves a margin, as sending them at exactly the agreed interval
// causes the server to drop the connection as soon as one is delayed.
func negotiateHeartbeat(header string) time.Duration {
	interval := heartbeatInterval
	if _, wanted, ok := strings.Cut(header, ","); ok {
		if ms, err := strconv.ParseInt(strings.TrimSpace(wanted), 10, 64); err == nil && ms > 0 {
			maxMs := maxHeartbeatInterval.Milliseconds()
			if ms > maxMs {
				ms = maxMs
			}
			interval = max(interval, time.Duration(ms)*time.Millisecond)
		}
	}
	return interval * 3 / 4
}

// subscribe subscribes to the same destination twice, like the game does. Only
// the private subscription receives everything about parties.
func (s *conn) subscribe(sessionID string) error {
	destination := fmt.Sprintf("deploymentId/%s/epicAccountId/%s", s.client.cfg.DeploymentID, s.token.AccountID)
	for i, id := range []string{s.public, s.private} {
		headers := map[string]string{
			"id":                       id,
			"destination":              destination,
			"authorization":            "Bearer " + s.token.AccessToken,
			"ec-coord-accept-language": "en",
		}
		if sessionID != "" {
			headers["receipt"] = fmt.Sprintf("sub-%d-%s", i, sessionID)
		}
		if id == s.private {
			headers["ec-coord-temporary-subscription"] = "parties-internal"
		}
		if err := s.Write(frame{Command: commandSubscribe, Headers: headers}.encode()); err != nil {
			return fmt.Errorf("subscribe: %w", err)
		}
	}
	return nil
}

func (s *conn) handleMessage(body []byte) error {
	if len(body) == 0 {
		return nil
	}
	var envelope Envelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		s.client.logger.Warn("malformed message", "error", err)
		return nil
	}

	switch envelope.Type {
	case typeConnected:
		return s.handleConnected(envelope)
	case typeConnectFailed:
		serverErr := &ServerError{}
		if err := json.Unmarshal(body, serverErr); err != nil {
			return fmt.Errorf("decode connection error: %w", err)
		}
		return s.fail(serverErr)
	}

	// Chat messages are delivered to both subscriptions.
	if strings.HasPrefix(envelope.Type, typePrefixChat) && s.seen.add(envelope.ID) {
		return nil
	}
	event, err := envelope.event()
	if err != nil {
		s.client.logger.Warn("unexpected message payload", "type", envelope.Type, "error", err)
		event = &UnknownMessage{envelope}
	}
	s.client.session.Emit(event)
	return nil
}

func (s *conn) handleConnected(envelope Envelope) error {
	if s.ready == nil {
		return nil
	}
	if envelope.ConnectionID == "" {
		return errors.New("EOS Connect did not assign a connection ID")
	}
	ids := ConnectionIDs{
		Public:  envelope.ConnectionID + "#" + s.public,
		Private: envelope.ConnectionID + "#" + s.private,
	}
	s.client.setConnectionIDs(ids)
	ready := s.ready
	s.ready = nil
	if !ready() {
		return nil
	}
	s.client.session.Emit(&Connected{ids})
	return nil
}

// recentIDs remembers the IDs of the latest messages.
type recentIDs struct {
	ids  [128]string
	next int
}

// add returns whether the ID was already added. Empty ones are ignored.
func (r *recentIDs) add(id string) bool {
	if id == "" {
		return false
	}
	for _, other := range r.ids {
		if other == id {
			return true
		}
	}
	r.ids[r.next] = id
	r.next = (r.next + 1) % len(r.ids)
	return false
}
