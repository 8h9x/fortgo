package caldera

import (
	"context"
	"net/http"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) GetAnticheatProvider(ctx context.Context, payload *AnticheatProviderPayload) (AnticheatProviderResponse, error) {
	req, err := request.NewRequestWithContext(
		ctx,
		http.MethodPost,
		consts.CalderaService,
		"caldera/api/v1/launcher/racp",
		request.WithoutAuth(),
		request.WithJSONBody(payload),
	)
	if err != nil {
		return AnticheatProviderResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return AnticheatProviderResponse{}, err
	}

	var data AnticheatProviderResponse
	if err = request.DecodeResponse(res, &data); err != nil {
		return AnticheatProviderResponse{}, err
	}

	return data, err
}
