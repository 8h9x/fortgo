package caldera

import (
	"context"
	"net/http"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// GetAnticheatProvider returns the anti-cheat that has to be used to launch a game.
func (c *Client) GetAnticheatProvider(ctx context.Context, payload *AnticheatProviderPayload) (AnticheatProviderResponse, error) {
	return request.Do[AnticheatProviderResponse](ctx, c.HTTPClient, http.MethodPost, consts.CalderaService,
		"caldera/api/v1/launcher/racp",
		request.WithoutAuth(),
		request.WithJSONBody(payload))
}
