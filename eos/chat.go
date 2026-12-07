package eos

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) CreateConversation(ctx context.Context, title string, conversationType string, members []string, createIfExists bool) (Conversation, error) {
	query := url.Values{}
	if createIfExists {
		query.Add("createIfExists", "true")
	}

	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPost,
		consts.EOSService,
		"chat/v1/public/_/conversations",
		request.WithQueryParameters(query),
		request.WithJSONBody(&CreateConversationPayload{
			Title:   title,
			Type:    conversationType,
			Members: members,
		}),
	)
	if err != nil {
		return Conversation{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return Conversation{}, err
	}

	var data Conversation
	if err = request.DecodeResponse(res, &data); err != nil {
		return Conversation{}, err
	}

	return data, err
}

func (c *Client) GetConversationSummary(ctx context.Context, accountID string) (ConversationSummary, error) {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodGet,
		consts.EOSService,
		fmt.Sprintf("chat/v1/public/_/users/%s/summary", url.PathEscape(accountID)),
	)
	if err != nil {
		return ConversationSummary{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return ConversationSummary{}, err
	}

	var data ConversationSummary
	if err = request.DecodeResponse(res, &data); err != nil {
		return ConversationSummary{}, err
	}

	return data, err
}
