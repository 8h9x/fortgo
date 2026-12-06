package fortgo

import "github.com/8h9x/fortgo/links"

type Mnemonic struct {
	client *Client
	links.MnemonicData
}

func (m *Mnemonic) GetRelated() (links.GetRelatedMnemonicsResponse, error) {
	ns := links.Namespace(m.Namespace)
	if ns == "" {
		ns = links.NamespaceFortnite
	}
	return m.client.LinkService.GetRelatedMnemonics(ns, m.Mnemonic, m.Version)
}
