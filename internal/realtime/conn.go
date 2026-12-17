package realtime

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/8h9x/fortgo/auth"
	"github.com/coder/websocket"
)

const (
	writeTimeout   = 15 * time.Second
	goodbyeTimeout = 3 * time.Second
	// More than enough for any message, which are usually a few KiB.
	maxMessageSize = 4 << 20
)

// Conn is a WebSocket connection that is closed gracefully when the context it
// was dialed with is done.
type Conn struct {
	ws      *websocket.Conn
	ctx     context.Context // done when the connection is unusable
	cancel  context.CancelCauseFunc
	release func()
}

// DialConfig configures [Dial].
type DialConfig struct {
	URL        string
	HTTPClient *http.Client
	Header     http.Header
	Protocol   string
	// Goodbye is sent before the connection is closed gracefully.
	Goodbye []byte
}

// Dial opens a connection. If the server responds that it is not authorized,
// the access token is reported to tokens. Release must be called when the
// connection is no longer used.
func Dial(ctx context.Context, cfg DialConfig, tokens auth.TokenSource, accessToken string) (*Conn, error) {
	opts := &websocket.DialOptions{
		HTTPClient: cfg.HTTPClient,
		HTTPHeader: cfg.Header,
	}
	if cfg.Protocol != "" {
		opts.Subprotocols = []string{cfg.Protocol}
	}
	ws, res, err := websocket.Dial(ctx, cfg.URL, opts)
	if err != nil {
		if res != nil {
			if res.StatusCode == http.StatusUnauthorized {
				auth.Invalidate(tokens, accessToken)
			}
			if res.Body != nil {
				_ = res.Body.Close()
			}
		}
		return nil, err
	}
	ws.SetReadLimit(maxMessageSize)

	// Canceling the context of a read drops the connection immediately, so it
	// has to outlive ctx for the closing handshake.
	connCtx, cancel := context.WithCancelCause(context.WithoutCancel(ctx))
	c := &Conn{ws: ws, ctx: connCtx, cancel: cancel}

	closed := make(chan struct{})
	unregister := context.AfterFunc(ctx, func() {
		defer close(closed)
		if len(cfg.Goodbye) > 0 && c.ctx.Err() == nil {
			writeCtx, writeCancel := context.WithTimeout(c.ctx, goodbyeTimeout)
			_ = ws.Write(writeCtx, websocket.MessageText, cfg.Goodbye)
			writeCancel()
		}
		_ = ws.Close(websocket.StatusNormalClosure, "")
	})
	c.release = sync.OnceFunc(func() {
		if !unregister() {
			<-closed
		}
		cancel(nil)
		_ = ws.CloseNow()
	})
	return c, nil
}

// Release frees all resources and closes the connection if it is still open.
func (c *Conn) Release() {
	c.release()
}

// Read returns the next message.
func (c *Conn) Read() ([]byte, error) {
	_, data, err := c.ws.Read(c.ctx)
	if cause := context.Cause(c.ctx); cause != nil {
		return nil, cause
	}
	return data, err
}

// Write sends a message.
func (c *Conn) Write(data []byte) error {
	ctx, cancel := context.WithTimeout(c.ctx, writeTimeout)
	defer cancel()
	return c.ws.Write(ctx, websocket.MessageText, data)
}

// Heartbeat calls beat at an interval until the connection is closed. If beat
// fails the connection is dropped and Read returns the error.
func (c *Conn) Heartbeat(interval time.Duration, beat func() error) {
	if interval <= 0 {
		return
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-c.ctx.Done():
				return
			case <-ticker.C:
			}
			if err := beat(); err != nil {
				c.cancel(fmt.Errorf("heartbeat: %w", err))
				return
			}
		}
	}()
}
