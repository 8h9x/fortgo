package stomp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/8h9x/fortgo/auth"
	"github.com/8h9x/fortgo/events"
	"github.com/coder/websocket"
)

func TestFrameRoundTrip(t *testing.T) {
	want := frame{
		Command: commandMessage,
		Headers: map[string]string{"key:with\\special": "line\nbreak\r:"},
		Body:    []byte("first paragraph\n\nsecond paragraph"),
	}
	// Frames may be surrounded by heartbeats and share a message.
	data := append([]byte("\n"), want.encode()...)
	data = append(append(data, "\r\n\n"...), want.encode()...)

	frames, err := decodeFrames(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 2 || !reflect.DeepEqual(frames[0], want) || !reflect.DeepEqual(frames[1], want) {
		t.Errorf("frames = %q", frames)
	}
}

func TestDecodeFrames(t *testing.T) {
	tests := []struct {
		name, data string
		body       string // of the only frame
		count      int
		wantErr    bool
	}{
		{name: "heartbeat", data: "\n"},
		{name: "body containing NUL", data: "MESSAGE\ncontent-length:3\n\na\x00b\x00\n", body: "a\x00b", count: 1},
		{name: "carriage returns", data: "MESSAGE\r\nid:1\r\n\r\nbody\x00", body: "body", count: 1},
		{name: "content-length out of range", data: "MESSAGE\ncontent-length:99\n\nbody\x00", wantErr: true},
		{name: "negative content-length", data: "MESSAGE\ncontent-length:-1\n\nbody\x00", wantErr: true},
		{name: "incomplete", data: "MESSAGE\nid:1", wantErr: true},
		{name: "missing NUL terminator", data: "MESSAGE\n\nbody", wantErr: true},
		{name: "malformed header", data: "MESSAGE\nid\n\n\x00", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			frames, err := decodeFrames([]byte(tt.data))
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v", err)
			}
			if len(frames) != tt.count || (tt.count == 1 && string(frames[0].Body) != tt.body) {
				t.Errorf("frames = %q", frames)
			}
		})
	}
}

func TestNegotiateHeartbeat(t *testing.T) {
	for header, want := range map[string]time.Duration{
		"":                     22500 * time.Millisecond,
		"0,0":                  22500 * time.Millisecond,
		"0,-100":               22500 * time.Millisecond,
		"0,60000":              45 * time.Second,
		"0,999999999999999999": 45 * time.Minute,
		"malformed":            22500 * time.Millisecond,
	} {
		if got := negotiateHeartbeat(header); got != want {
			t.Errorf("negotiateHeartbeat(%q) = %s, want %s", header, got, want)
		}
	}
}

// serverConn is the server's side of a connection that was just subscribed.
type serverConn struct {
	t             *testing.T
	ctx           context.Context
	ws            *websocket.Conn
	authorization string
}

func (s *serverConn) sendMessage(body string) {
	data := frame{Command: commandMessage, Headers: map[string]string{"subscription": "x"}, Body: []byte(body)}.encode()
	if err := s.ws.Write(s.ctx, websocket.MessageText, data); err != nil {
		s.t.Error(err)
	}
}

// newServer calls handle with each connection, which is closed afterwards.
func newServer(t *testing.T, handle func(n int, conn *serverConn)) string {
	connections := make(chan int, 1)
	connections <- 1
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := <-connections
		connections <- n + 1

		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.CloseNow()

		read := func(command string) frame {
			_, data, err := ws.Read(r.Context())
			frames, decodeErr := decodeFrames(data)
			if err != nil || decodeErr != nil || len(frames) != 1 || frames[0].Command != command {
				t.Errorf("expected %s, got %q, %v, %v", command, data, err, decodeErr)
				return frame{}
			}
			return frames[0]
		}
		read(commandConnect)
		connected := frame{Command: commandConnected, Headers: map[string]string{"session": "s", "heart-beat": "0,30000"}}
		if err := ws.Write(r.Context(), websocket.MessageText, connected.encode()); err != nil {
			t.Error(err)
		}
		for range 2 {
			if got := read(commandSubscribe).Headers["destination"]; got != "deploymentId/deployment/epicAccountId/account" {
				t.Errorf("destination = %q", got)
			}
		}
		handle(n, &serverConn{t, r.Context(), ws, r.Header.Get("Authorization")})
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func next[E events.Event](t *testing.T, ch <-chan events.Event) E {
	t.Helper()
	select {
	case event := <-ch:
		e, ok := event.(E)
		if !ok {
			t.Fatalf("unexpected event %T: %+v", event, event)
		}
		return e
	case <-time.After(10 * time.Second):
		t.Fatalf("timed out waiting for %s", reflect.TypeFor[E]())
		panic("unreachable")
	}
}

func TestClientReconnects(t *testing.T) {
	closed := make(chan struct{})
	url := newServer(t, func(n int, conn *serverConn) {
		conn.sendMessage(fmt.Sprintf(`{"type": "core.connect.v1.connected", "connectionId": "conn-%d"}`, n))
		if want := fmt.Sprintf("Bearer token-%d", n); conn.authorization != want {
			t.Errorf("Authorization = %q, want %q", conn.authorization, want)
		}

		if n == 1 {
			whisper := `{"type": "social.chat.v1.NEW_WHISPER", "id": "1", "payload": {"namespace": "_", "message": {"body": "b", "senderId": "friend", "time": 1000}}}`
			conn.sendMessage(whisper)
			conn.sendMessage(whisper) // delivered to both subscriptions
			conn.sendMessage(`{"type": "party.v2.MEMBER_KICKED", "payload": {"party_id": "party", "account_id": "member"}}`)
			conn.sendMessage(`{"type": "something.new", "payload": {"a": 1}}`)
			data := frame{Command: commandError, Body: []byte(`{"message": "expired", "statusCode": 4019}`)}.encode()
			_ = conn.ws.Write(conn.ctx, websocket.MessageText, data)
			return
		}
		// Wait for the client to say goodbye.
		_, data, _ := conn.ws.Read(conn.ctx)
		if !strings.HasPrefix(string(data), commandDisconnect) {
			t.Errorf("expected %s, got %q", commandDisconnect, data)
		}
		_, _, err := conn.ws.Read(conn.ctx)
		if status := websocket.CloseStatus(err); status != websocket.StatusNormalClosure {
			t.Errorf("close status = %v (%v)", status, err)
		}
		close(closed)
	})

	tokens := 0
	ch := make(chan events.Event, 10)
	client := New(Config{
		// The second connection must not use the token that was rejected.
		Tokens: auth.NewRefreshableTokenSource(nil, func(context.Context, *auth.Token) (*auth.Token, error) {
			tokens++
			return &auth.Token{AccessToken: fmt.Sprintf("token-%d", tokens), AccountID: "account"}, nil
		}),
		OnEvent:      func(event events.Event) { ch <- event },
		DeploymentID: "deployment",
		URL:          url,
		Logger:       slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if _, err := client.ConnectionIDs(); err != ErrNotOpen {
		t.Errorf("err = %v", err)
	}
	if err := client.Open(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := client.Open(t.Context()); err != ErrAlreadyOpen {
		t.Errorf("err = %v", err)
	}

	first := next[*Connected](t, ch)
	if !strings.HasPrefix(first.ConnectionIDs.Public, "conn-1#sub-eas-") || !strings.HasPrefix(first.ConnectionIDs.Private, "conn-1#sub-eas-private-") {
		t.Errorf("connection IDs = %+v", first.ConnectionIDs)
	}
	if m := next[*Message](t, ch); m.Message.SenderID != "friend" || !m.Direct() || m.SentAt().Unix() != 1 {
		t.Errorf("message = %+v", m)
	}
	if e := next[*PartyMemberKicked](t, ch); e.AccountID != "member" || e.PartyID != "party" {
		t.Errorf("event = %+v", e)
	}
	if e := next[*UnknownMessage](t, ch); e.Type != "something.new" || !json.Valid(e.Payload) {
		t.Errorf("event = %+v", e)
	}
	if e := next[*Disconnected](t, ch); !strings.Contains(e.Err.Error(), "expired") {
		t.Errorf("err = %v", e.Err)
	}
	if e := next[*Connected](t, ch); !strings.HasPrefix(e.ConnectionIDs.Public, "conn-2#") {
		t.Errorf("connection IDs = %+v", e.ConnectionIDs)
	}

	client.Close()
	<-closed
	if _, err := client.ConnectionIDs(); err != ErrNotOpen {
		t.Errorf("err = %v", err)
	}
}

func TestOpenFails(t *testing.T) {
	url := newServer(t, func(_ int, conn *serverConn) {
		conn.sendMessage(`{"type": "core.connect.v1.connect-failed", "message": "nope", "statusCode": 4000}`)
	})
	client := New(Config{
		Tokens:       auth.StaticTokenSource(&auth.Token{AccessToken: "token", AccountID: "account"}),
		OnEvent:      func(event events.Event) { t.Errorf("unexpected event: %T", event) },
		DeploymentID: "deployment",
		URL:          url,
	})
	// It can be opened again, as it is not retried by itself.
	for range 2 {
		err := client.Open(t.Context())
		if err == nil || !strings.Contains(err.Error(), "nope") {
			t.Errorf("err = %v", err)
		}
	}
	client.Close()
}

func TestEdgeCases(t *testing.T) {
	// Frame encoding automatically adds content-length for bodies containing NUL.
	f := frame{Command: commandMessage, Body: []byte("a\x00b")}
	decoded, err := decodeFrames(f.encode())
	if err != nil || len(decoded) != 1 || string(decoded[0].Body) != "a\x00b" {
		t.Fatalf("round-trip NUL body = %+v, %v", decoded, err)
	}

	// Null payload is rejected as missing payload instead of emitting a zero-value event.
	env := Envelope{Type: "social.chat.v1.NEW_WHISPER", Payload: json.RawMessage("null")}
	if _, err := env.event(); err == nil {
		t.Error("expected error for null payload")
	}

	// ServerError omits zero status code.
	if got := (&ServerError{Message: "boom"}).Error(); got != "EOS Connect: boom" {
		t.Errorf("ServerError.Error() = %q", got)
	}
	if got := (&ServerError{}).Error(); got != "EOS Connect: unknown error" {
		t.Errorf("empty ServerError.Error() = %q", got)
	}
	if !(&Message{}).SentAt().IsZero() {
		t.Error("zero Message.SentAt() should be zero")
	}
}
