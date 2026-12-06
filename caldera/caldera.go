package caldera

import (
	"net/http"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/rest"
)

func (c *Client) GetAnticheatProvider(payload *AnticheatProviderPayload) (AnticheatProviderResponse, error) {
	req, err := rest.NewRequest(
		http.MethodPost,
		consts.CalderaService,
		"caldera/api/v1/launcher/racp",
		rest.WithoutAuth(),
		rest.WithJSONBody(payload),
	)
	if err != nil {
		return AnticheatProviderResponse{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return AnticheatProviderResponse{}, err
	}

	var data AnticheatProviderResponse
	if err = rest.DecodeResponse(res, &data); err != nil {
		return AnticheatProviderResponse{}, err
	}

	return data, err
}
