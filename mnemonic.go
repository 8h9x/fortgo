package fortgo

import (
	"cmp"
	"context"

	"github.com/8h9x/fortgo/links"
)

// Mnemonic is an island or playlist.
type Mnemonic struct {
	client *Client
	links.MnemonicData
}

// GetMnemonic returns the active version of an island or playlist. Use
// [links.Client.GetMnemonicInfo] for other versions.
func (c *Client) GetMnemonic(ctx context.Context, mnemonic string) (*Mnemonic, error) {
	data, err := c.Services.Link.GetMnemonicInfo(ctx, links.NamespaceFortnite, mnemonic, "", links.LatestVersion)
	if err != nil {
		return nil, err
	}
	return &Mnemonic{c, data}, nil
}

// GetRelated returns the mnemonics that belong to this one.
func (m *Mnemonic) GetRelated(ctx context.Context) (links.GetRelatedMnemonicsResponse, error) {
	namespace := cmp.Or(links.Namespace(m.Namespace), links.NamespaceFortnite)
	return m.client.Services.Link.GetRelatedMnemonics(ctx, namespace, m.Mnemonic, m.Version)
}
