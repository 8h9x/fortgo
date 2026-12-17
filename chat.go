package fortgo

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"sync"
	"time"

	"github.com/8h9x/fortgo/eos"
)

// signerState caches the key that chat messages are signed with.
type signerState struct {
	mu      sync.Mutex
	signer  *eos.MessageSigner
	expires time.Time
}

func (s *signerState) clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.signer = nil
	s.expires = time.Time{}
}

// messageSigner returns the signer of the account. Its key only exists in
// memory and is replaced before its certificate expires.
func (c *Client) messageSigner(ctx context.Context) (*eos.MessageSigner, error) {
	c.signer.mu.Lock()
	defer c.signer.mu.Unlock()

	if c.signer.signer != nil && time.Until(c.signer.expires) > time.Minute {
		return c.signer.signer, nil
	}

	accountID, err := c.accountID(ctx)
	if err != nil {
		return nil, err
	}
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	res, err := c.Services.PublicKey.RegisterKeyED25519(ctx, public)
	if err != nil {
		return nil, fmt.Errorf("register message key: %w", err)
	}

	c.signer.signer = &eos.MessageSigner{
		AccountID:   accountID,
		Platform:    c.config.platform,
		Key:         private,
		Certificate: res.JWT,
	}
	c.signer.expires = res.Expiration
	return c.signer.signer, nil
}

// SendWhisper sends a direct message to a friend.
func (c *Client) SendWhisper(ctx context.Context, friendID, text string) error {
	signer, err := c.messageSigner(ctx)
	if err != nil {
		return err
	}
	members := []string{friendID, signer.AccountID}
	conversation, err := c.Services.EOS.CreateConversation(ctx, "", eos.ConversationTypeDM, members, false)
	if err != nil {
		return fmt.Errorf("get conversation: %w", err)
	}
	return c.Services.EOS.SendMessage(ctx, signer, conversation.ConversationID, text, members, conversation.IsReportable)
}
