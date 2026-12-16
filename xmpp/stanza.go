package xmpp

import "encoding/xml"

// Only what is needed to talk to Epic's service is implemented, see RFC 7395
// (XMPP over WebSocket) and RFC 6120. Each WebSocket message is one element.

const closeStream = `<close xmlns="urn:ietf:params:xml:ns:xmpp-framing"/>`

type openStream struct {
	XMLName xml.Name `xml:"urn:ietf:params:xml:ns:xmpp-framing open"`
	To      string   `xml:"to,attr"`
	Version string   `xml:"version,attr"`
}

type saslAuth struct {
	XMLName   xml.Name `xml:"urn:ietf:params:xml:ns:xmpp-sasl auth"`
	Mechanism string   `xml:"mechanism,attr"`
	Value     string   `xml:",chardata"`
}

type bind struct {
	Resource string `xml:"resource,omitempty"`
	JID      string `xml:"jid,omitempty"`
}

type iq struct {
	XMLName xml.Name  `xml:"jabber:client iq"`
	ID      string    `xml:"id,attr"`
	Type    string    `xml:"type,attr"`
	To      string    `xml:"to,attr,omitempty"`
	From    string    `xml:"from,attr,omitempty"`
	Bind    *bind     `xml:"urn:ietf:params:xml:ns:xmpp-bind bind"`
	Session *struct{} `xml:"urn:ietf:params:xml:ns:xmpp-session session"`
	Ping    *struct{} `xml:"urn:xmpp:ping ping"`
}

type presenceStanza struct {
	XMLName xml.Name `xml:"jabber:client presence"`
}

// stanza is any element sent by the server. XMLName tells which one it is.
type stanza struct {
	XMLName xml.Name
	ID      string    `xml:"id,attr"`
	Type    string    `xml:"type,attr"`
	From    string    `xml:"from,attr"`
	Body    string    `xml:"body"`
	Show    string    `xml:"show"`
	Status  string    `xml:"status"`
	Bind    *bind     `xml:"urn:ietf:params:xml:ns:xmpp-bind bind"`
	Session *struct{} `xml:"urn:ietf:params:xml:ns:xmpp-session session"`
	Ping    *struct{} `xml:"urn:xmpp:ping ping"`
	Inner   string    `xml:",innerxml"`
}
