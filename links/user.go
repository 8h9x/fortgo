package links

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

func (c *Client) CreateUserMnemonic(namespace string, accountID string, payload CreateUserMnemonicPayload) (MnemonicDataWithActivationHistory, error) {
	req, err := request.NewRequest(
		http.MethodPost,
		consts.LinksService,
		fmt.Sprintf("links/api/%s/author/%s", url.PathEscape(namespace), url.PathEscape(accountID)),
		request.WithJSONBody(payload),
	)
	if err != nil {
		return MnemonicDataWithActivationHistory{}, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return MnemonicDataWithActivationHistory{}, err
	}

	var data MnemonicDataWithActivationHistory
	if err = request.DecodeResponse(res, &data); err != nil {
		return MnemonicDataWithActivationHistory{}, err
	}

	return data, err
}
