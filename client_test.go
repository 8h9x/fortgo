package fortgo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/8h9x/fortgo/auth"
	"github.com/8h9x/fortgo/fortnite"
	"github.com/8h9x/fortgo/party"
	"github.com/8h9x/fortgo/presence"
	"github.com/8h9x/fortgo/stomp"
	"github.com/8h9x/fortgo/xmpp"
	"github.com/coder/websocket"
)

// fakeEpic answers the requests of a client without using the network.
type fakeEpic struct {
	http.ServeMux
}

func (f *fakeEpic) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := r.Context().Err(); err != nil {
		return nil, err // like a real transport
	}
	if r.Body == nil {
		r.Body = http.NoBody
	}
	defer r.Body.Close()
	w := httptest.NewRecorder()
	f.ServeHTTP(w, r)
	res := w.Result()
	res.Request = r
	return res, nil
}

// handle registers a handler that returns a status and body.
func (f *fakeEpic) handle(pattern string, handler func(r *http.Request, body string) (int, string)) {
	f.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		status, response := handler(r, string(data))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, response)
	})
}

func newTestClient(t *testing.T, opts ...Option) (*Client, *fakeEpic) {
	epic := &fakeEpic{}
	epic.handle("/", func(r *http.Request, _ string) (int, string) {
		t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		return http.StatusNotFound, ""
	})
	logins := 0
	epic.handle("POST /account/api/oauth/token", func(_ *http.Request, body string) (int, string) {
		logins++
		if !strings.Contains(body, "grant_type=device_auth") {
			t.Errorf("unexpected grant: %s", body)
		}
		return http.StatusOK, fmt.Sprintf(`{"access_token": "token-%d", "account_id": "me", "expires_at": "9999-12-31T23:59:59.999Z"}`, logins)
	})
	return NewClient(append(opts,
		WithHTTPClient(&http.Client{Transport: epic}),
		WithTokenGrant(auth.TokenGrantDeviceAuth("me", "device", "secret")),
	)...), epic
}

// handleConnect registers what [Client.Connect] requests.
func (f *fakeEpic) handleConnect() {
	f.handle("GET /account/api/oauth/verify", func(*http.Request, string) (int, string) {
		return http.StatusOK, `{"account_id": "me"}`
	})
	f.handle("GET /account/api/public/account/me", func(*http.Request, string) (int, string) {
		return http.StatusOK, `{"id": "me", "displayName": "Me"}`
	})
	f.handle("GET /fortnite/api/version", func(*http.Request, string) (int, string) {
		return http.StatusOK, `{"branch": "Release-1.0", "cln": "123"}`
	})
}

func TestClientLifecycle(t *testing.T) {
	client, epic := newTestClient(t)
	epic.handleConnect()
	var killed []string
	epic.handle("DELETE /account/api/oauth/sessions/kill/{token}", func(r *http.Request, _ string) (int, string) {
		killed = append(killed, r.PathValue("token"))
		return http.StatusNoContent, ""
	})
	epic.handle("POST /fortnite/api/game/v2/profile/me/client/SetMtxPlatform", func(r *http.Request, body string) (int, string) {
		if got := r.Header.Get("User-Agent"); !strings.HasPrefix(got, "Fortnite/++Fortnite+Release-1.0-CL-123") {
			t.Errorf("User-Agent = %q", got)
		}
		if r.Header.Get("Authorization") != "Bearer token-2" || r.URL.Query().Get("profileId") != "common_core" || !strings.Contains(body, "EpicPC") {
			t.Errorf("unexpected request: %s %v %s", r.URL, r.Header, body)
		}
		return http.StatusOK, `{"profileId": "common_core", "profileRevision": 2}`
	})

	if err := client.Connect(t.Context()); err != nil {
		t.Fatal(err)
	}
	if me, err := client.Me(t.Context()); err != nil || me.DisplayName != "Me" {
		t.Errorf("me = %+v, %v", me, err)
	}
	// There is nothing left to log out of the second time.
	for range 2 {
		if err := client.Disconnect(t.Context()); err != nil {
			t.Error(err)
		}
	}
	if len(killed) != 1 || killed[0] != "token-1" {
		t.Errorf("killed sessions: %v", killed)
	}

	// Device auths can be used to log in again.
	res, err := client.SetMtxPlatform(t.Context(), "EpicPC")
	if err != nil || res.Revision != 2 || res.ProfileID != fortnite.ProfileCommonCore {
		t.Errorf("response = %+v, %v", res, err)
	}
}

func TestPartyUpdateRetriesIfStale(t *testing.T) {
	client, epic := newTestClient(t)
	const partyJSON = `{"id": "party", "revision": %d, "meta": {"old_s": "1"}, "members": [{"account_id": "me", "revision": 1}]}`
	epic.handle("GET /party/api/v1/Fortnite/user/me", func(*http.Request, string) (int, string) {
		return http.StatusOK, fmt.Sprintf(`{"current": [`+partyJSON+`]}`, 1)
	})
	epic.handle("GET /party/api/v1/Fortnite/parties/party", func(*http.Request, string) (int, string) {
		return http.StatusOK, fmt.Sprintf(partyJSON, 5)
	})
	var revisions []int
	epic.handle("PATCH /party/api/v1/Fortnite/parties/party", func(_ *http.Request, body string) (int, string) {
		var payload party.UpdatePayload
		if err := json.Unmarshal([]byte(body), &payload); err != nil {
			t.Error(err)
		}
		revisions = append(revisions, payload.Revision)
		if payload.Revision < 5 {
			return http.StatusConflict, `{"errorCode": "errors.com.epicgames.social.party.stale_revision"}`
		}
		return http.StatusNoContent, ""
	})

	p, err := client.Party(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"2", "3"} {
		err := p.UpdateMeta(t.Context(), party.MetaUpdate{Update: party.Meta{"new_s": value}, Delete: []string{"old_s"}})
		if err != nil {
			t.Fatal(err)
		}
	}
	if fmt.Sprint(revisions) != "[1 5 6]" || fmt.Sprint(p.Meta) != "map[new_s:3]" {
		t.Errorf("revisions = %v, meta = %v", revisions, p.Meta)
	}
}

// serveWebSocket calls handle with each connection, which is closed afterwards.
func serveWebSocket(t *testing.T, handle func(read func(), write func(...string))) (url string) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{"xmpp"}})
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.CloseNow()
		handle(
			func() { _, _, _ = ws.Read(context.Background()) },
			func(messages ...string) {
				for _, message := range messages {
					_ = ws.Write(context.Background(), websocket.MessageText, []byte(message))
				}
			},
		)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// useSTOMPServer makes client connect to a local server, which rejects the
// first failures connections. Presences are sent to the returned channel.
func useSTOMPServer(t *testing.T, client *Client, epic *fakeEpic, failures int32) <-chan string {
	var connections atomic.Int32
	url := serveWebSocket(t, func(read func(), write func(...string)) {
		if connections.Add(1) <= failures {
			return
		}
		read() // CONNECT
		write("CONNECTED\n\n\x00")
		read() // SUBSCRIBE
		read() // SUBSCRIBE
		write("MESSAGE\n\n" + `{"type": "core.connect.v1.connected", "connectionId": "conn"}` + "\x00")
		read() // until the client disconnects
	})

	tokens := auth.StaticTokenSource(&auth.Token{AccessToken: "eos", AccountID: "me"})
	client.Services.EOS.HTTPClient = auth.WrapHTTPClient(client.config.httpClient, tokens, nil)
	client.stomp = stomp.New(stomp.Config{Tokens: tokens, OnEvent: client.dispatch, URL: url})

	epic.handle("PATCH /epic/presence/internal/v1/_/me/presence/{connection}", func(r *http.Request, body string) (int, string) {
		if id := r.PathValue("connection"); !strings.HasPrefix(id, "conn#sub-eas-private-") || !strings.Contains(body, `"status":`) {
			t.Errorf("internal presence of %q: %s", id, body)
		}
		return http.StatusOK, ""
	})
	published := make(chan string, 100)
	epic.handle("PATCH /epic/presence/v1/"+client.config.deploymentID+"/me/presence/{connection}", func(r *http.Request, body string) (int, string) {
		if id := r.PathValue("connection"); !strings.HasPrefix(id, "conn#sub-eas-") {
			t.Errorf("connection ID = %q", id)
		}
		published <- body
		return http.StatusOK, ""
	})
	return published
}

// useXMPPServer makes client connect to a local server.
func useXMPPServer(t *testing.T, client *Client) {
	const features = `<stream:features xmlns:stream="http://etherx.jabber.org/streams"/>`
	url := serveWebSocket(t, func(read func(), write func(...string)) {
		read() // open
		write(features)
		read() // auth
		write(`<success xmlns="urn:ietf:params:xml:ns:xmpp-sasl"/>`)
		read() // open
		write(features)
		read() // bind
		write(`<iq xmlns="jabber:client" id="bind" type="result"><bind xmlns="urn:ietf:params:xml:ns:xmpp-bind"><jid>me@example.com/resource</jid></bind></iq>`)
		read() // presence
		read() // until the client disconnects
	})
	client.xmpp = xmpp.New(xmpp.Config{
		Tokens:  auth.StaticTokenSource(&auth.Token{AccessToken: "token", AccountID: "me"}),
		OnEvent: client.dispatch,
		URL:     url,
	})
}

func TestConnectOpensConnections(t *testing.T) {
	client, epic := newTestClient(t, WithXMPP(), WithSTOMP(), WithPresence(presence.Update{Status: presence.StatusDoNotDisturb}))
	epic.handleConnect()
	epic.handle("DELETE /account/api/oauth/sessions/kill/{token}", func(*http.Request, string) (int, string) {
		return http.StatusNoContent, ""
	})
	published := useSTOMPServer(t, client, epic, 1)
	useXMPPServer(t, client)

	isOpen := func() (bool, bool) {
		_, xmppErr := client.JID()
		_, stompErr := client.EOSConnectionIDs()
		return xmppErr == nil, stompErr == nil
	}

	// The STOMP connection fails, so the XMPP connection is closed again.
	if err := client.Connect(t.Context()); err == nil {
		t.Fatal("connecting did not fail")
	}
	if x, s := isOpen(); x || s {
		t.Errorf("open after failure: XMPP %t, STOMP %t", x, s)
	}

	// Connections that are open already are kept.
	if err := client.OpenXMPP(t.Context()); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := client.Connect(t.Context()); err != nil {
			t.Fatal(err)
		}
		if x, s := isOpen(); !x || !s {
			t.Errorf("open after connecting: XMPP %t, STOMP %t", x, s)
		}
	}
	if body := <-published; !strings.Contains(body, `"status":"dnd"`) {
		t.Errorf("presence = %s", body)
	}

	if err := client.Disconnect(t.Context()); err != nil {
		t.Error(err)
	}
	if x, s := isOpen(); x || s {
		t.Errorf("open after disconnecting: XMPP %t, STOMP %t", x, s)
	}
}

func TestOnlineWhileSTOMPIsOpen(t *testing.T) {
	client, epic := newTestClient(t)
	published := useSTOMPServer(t, client, epic, 0)

	if err := client.OpenSTOMP(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer client.CloseSTOMP()
	body := <-published
	for _, want := range []string{`"status":"online"`, `"EOS_Platform":"WIN"`, `"conn":{"props":{}}`} {
		if !strings.Contains(body, want) {
			t.Errorf("default presence %s does not contain %s", body, want)
		}
	}

	if err := client.SetPresence(t.Context(), presence.Update{
		Status: presence.StatusAway,
		Props:  map[string]string{"EOS_Platform": "PSN"},
	}); err != nil {
		t.Fatal(err)
	}
	body = <-published
	for _, want := range []string{`"status":"away"`, `"EOS_Platform":"PSN"`, `"EOS_ProductName":"Fortnite"`} {
		if !strings.Contains(body, want) {
			t.Errorf("presence %s does not contain %s", body, want)
		}
	}
}

func TestNotAuthenticated(t *testing.T) {
	if _, err := NewClient(nil).Me(t.Context()); !errors.Is(err, auth.ErrNotAuthenticated) {
		t.Errorf("err = %v", err)
	}
}

func TestPresencePropsAreCloned(t *testing.T) {
	initial := map[string]string{"k": "v1"}
	initialConn := map[string]string{"ck": "cv1"}
	client, epic := newTestClient(t, WithPresence(presence.Update{
		Status:     presence.StatusOnline,
		Props:      initial,
		Connection: presence.Connection{Props: initialConn},
	}))
	published := useSTOMPServer(t, client, epic, 0)

	// Mutating the caller's maps after WithPresence must not race or affect published presence.
	initial["k"] = "mutated"
	initialConn["ck"] = "mutated"
	if err := client.OpenSTOMP(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer client.CloseSTOMP()
	if body := <-published; !strings.Contains(body, `"k":"v1"`) || !strings.Contains(body, `"ck":"cv1"`) {
		t.Errorf("presence = %s, want k=v1 and ck=cv1", body)
	}

	nextProps := map[string]string{"k": "v2"}
	nextConn := map[string]string{"ck": "cv2"}
	if err := client.SetPresence(t.Context(), presence.Update{
		Status:     presence.StatusAway,
		Props:      nextProps,
		Connection: presence.Connection{Props: nextConn},
	}); err != nil {
		t.Fatal(err)
	}
	nextProps["k"] = "mutated2"
	nextConn["ck"] = "mutated2"
	if body := <-published; !strings.Contains(body, `"k":"v2"`) || !strings.Contains(body, `"ck":"cv2"`) {
		t.Errorf("presence = %s, want k=v2 and ck=cv2", body)
	}
}
