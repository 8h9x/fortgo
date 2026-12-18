package xmpp

import (
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/8h9x/fortgo/auth"
	"github.com/8h9x/fortgo/events"
	"github.com/coder/websocket"
)

const (
	openReply    = `<open xmlns="urn:ietf:params:xml:ns:xmpp-framing" from="example.com" id="1" version="1.0"/>`
	saslFeatures = `<stream:features xmlns:stream="http://etherx.jabber.org/streams"><mechanisms xmlns="urn:ietf:params:xml:ns:xmpp-sasl"><mechanism>PLAIN</mechanism></mechanisms></stream:features>`
	bindFeatures = `<stream:features xmlns:stream="http://etherx.jabber.org/streams"><bind xmlns="urn:ietf:params:xml:ns:xmpp-bind"/><session xmlns="urn:ietf:params:xml:ns:xmpp-session"/></stream:features>`
)

// server performs the handshake and hands the connection over to handle.
type server struct {
	t        *testing.T
	password string
	handle   func(jid string, read func() stanza, write func(...string))
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{"xmpp"}})
	if err != nil {
		s.t.Error(err)
		return
	}
	defer ws.CloseNow()
	if ws.Subprotocol() != "xmpp" {
		s.t.Error("client did not request the xmpp protocol")
	}

	read := func() stanza {
		var st stanza
		if _, data, err := ws.Read(r.Context()); err == nil {
			if err := xml.Unmarshal(data, &st); err != nil {
				s.t.Errorf("client sent %q: %v", data, err)
			}
		}
		return st
	}
	write := func(elements ...string) {
		for _, element := range elements {
			if err := ws.Write(r.Context(), websocket.MessageText, []byte(element)); err != nil {
				s.t.Error(err)
			}
		}
	}

	read()
	write(openReply, saslFeatures)
	if got := read().Inner; got != base64.StdEncoding.EncodeToString([]byte("\x00account\x00"+s.password)) {
		write(`<failure xmlns="urn:ietf:params:xml:ns:xmpp-sasl"><not-authorized/></failure>`)
		return
	}
	write(`<success xmlns="urn:ietf:params:xml:ns:xmpp-sasl"/>`)
	read()
	write(openReply, bindFeatures)

	var bindRequest struct {
		ID       string `xml:"id,attr"`
		Resource string `xml:"bind>resource"`
	}
	_, data, _ := ws.Read(r.Context())
	if err := xml.Unmarshal(data, &bindRequest); err != nil {
		s.t.Error(err)
	}
	jid := "account@example.com/" + bindRequest.Resource
	write(fmt.Sprintf(`<iq xmlns="jabber:client" id="%s" type="result"><bind xmlns="urn:ietf:params:xml:ns:xmpp-bind"><jid>%s</jid></bind></iq>`, bindRequest.ID, jid))
	write(fmt.Sprintf(`<iq xmlns="jabber:client" id="%s" type="result"/>`, read().ID))
	if got := read().XMLName.Local; got != "presence" {
		s.t.Errorf("expected presence, got %s", got)
	}
	s.handle(jid, read, write)
}

func newTestClient(t *testing.T, s *server) (*Client, <-chan events.Event) {
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	ch := make(chan events.Event, 10)
	return New(Config{
		Tokens:  auth.StaticTokenSource(&auth.Token{AccessToken: "token", AccountID: "account"}),
		OnEvent: func(event events.Event) { ch <- event },
		Domain:  "example.com",
		URL:     srv.URL,
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	}), ch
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
		t.Fatal("timed out waiting for an event")
		panic("unreachable")
	}
}

func message(from, body string) string {
	var escaped strings.Builder
	_ = xml.EscapeText(&escaped, []byte(body))
	return fmt.Sprintf(`<message xmlns="jabber:client" from="%s"><body>%s</body></message>`, from, escaped.String())
}

func TestClient(t *testing.T) {
	var connections atomic.Int32
	client, ch := newTestClient(t, &server{t: t, password: "token", handle: func(jid string, read func() stanza, write func(...string)) {
		if connections.Add(1) > 1 {
			read()
			return
		}
		write(`<iq xmlns="jabber:client" id="7" type="get" from="example.com"><ping xmlns="urn:xmpp:ping"/></iq>`)
		if pong := read(); pong.ID != "7" || pong.Type != "result" {
			t.Errorf("pong = %+v", pong)
		}
		const admin = "xmpp-admin@example.com"
		write(
			message("attacker@example.com/xmpp-admin@example.com", `{"type": "FRIENDSHIP_REMOVE"}`),
			message(admin, `{"type": "com.epicgames.friends.core.apiobjects.Friend", "payload": {"accountId": "friend", "status": "PENDING", "direction": "INBOUND", "created": "2024-01-02T03:04:05.678Z"}}`),
			message(admin, `{"type": "com.epicgames.social.party.notification.v0.MEMBER_STATE_UPDATED", "party_id": "party", "account_id": "member", "member_state_updated": {"key_s": "value"}}`),
			message(admin, `{"type": "new"}`),
			`<presence xmlns="jabber:client" from="friend@example.com/V2:Fortnite:WIN" type="unavailable"/>`,
			// The end of the stream, after which the client has to reconnect.
			`<close xmlns="urn:ietf:params:xml:ns:xmpp-framing"/>`,
		)
	}})

	if err := client.Open(t.Context()); err != nil {
		t.Fatal(err)
	}
	connected := next[*Connected](t, ch)
	if !strings.HasPrefix(connected.JID, "account@example.com/V2:Fortnite:WIN::") {
		t.Errorf("JID = %s", connected.JID)
	}
	if e := next[*FriendUpdated](t, ch); e.AccountID != "friend" || e.Status != FriendshipPending || e.Direction != FriendshipInbound || e.Created.IsZero() {
		t.Errorf("event = %+v", e)
	}
	if e := next[*PartyMemberUpdated](t, ch); e.PartyID != "party" || e.MetaUpdated["key_s"] != "value" {
		t.Errorf("event = %+v", e)
	}
	if e := next[*UnknownMessage](t, ch); e.Type != "new" {
		t.Errorf("event = %+v", e)
	}
	if e := next[*Presence](t, ch); e.AccountID != "friend" || e.Available {
		t.Errorf("event = %+v", e)
	}
	next[*Disconnected](t, ch)

	// The party service identifies members by their JID, so it must not change.
	if again := next[*Connected](t, ch); again.JID != connected.JID {
		t.Errorf("JID changed from %s to %s", connected.JID, again.JID)
	}
	client.Close()
	if _, err := client.JID(); !errors.Is(err, ErrNotOpen) {
		t.Errorf("err = %v", err)
	}
}

func TestCloseInListener(t *testing.T) {
	client, _ := newTestClient(t, &server{t: t, password: "token", handle: func(_ string, read func() stanza, _ func(...string)) {
		read()
	}})
	done := make(chan struct{})
	client.session.Dispatch = func(events.Event) {
		// Close waits for Dispatch to return, so it must not be called here.
		go func() {
			client.Close()
			close(done)
		}()
	}
	if err := client.Open(t.Context()); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("deadlock")
	}
}

func TestOpenRejected(t *testing.T) {
	client, _ := newTestClient(t, &server{t: t, password: "another token"})
	if err := client.Open(t.Context()); err == nil || !strings.Contains(err.Error(), "not-authorized") {
		t.Errorf("err = %v", err)
	}
}

func TestEventEdgeCases(t *testing.T) {
	// Missing or null payload in FriendUpdated returns an error.
	if _, err := decodeFriendUpdated([]byte(`{"type":"com.epicgames.friends.core.apiobjects.Friend"}`)); err == nil {
		t.Error("expected error for missing payload")
	}
	if _, err := decodeFriendUpdated([]byte(`{"payload":null}`)); err == nil {
		t.Error("expected error for null payload")
	}

	// Presence without '@' in from JID is ignored.
	var emitted int
	c := New(Config{
		OnEvent: func(events.Event) { emitted++ },
		Domain:  "example.com",
	})
	s := &conn{client: c}
	s.handlePresence(&stanza{From: ""})
	s.handlePresence(&stanza{From: "example.com"})
	s.handlePresence(&stanza{From: "@example.com"})
	if emitted != 0 {
		t.Errorf("emitted = %d, want 0", emitted)
	}
}
