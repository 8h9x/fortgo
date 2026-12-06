package caldera

type AntiCheatProvider string

const (
	ProviderEasyAntiCheat    AntiCheatProvider = "EasyAntiCheat"
	ProviderEasyAntiCheatEOS AntiCheatProvider = "EasyAntiCheatEOS"
)

type AnticheatProviderResponse struct {
	Provider     string `json:"provider"`
	JWT          string `json:"jwt"`
	DeploymentID string `json:"deployment_id"`
	SandboxID    string `json:"sandbox_id"`
}

type AnticheatProviderPayload struct {
	AccountID    string `json:"account_id"`
	ExchangeCode string `json:"exchange_code"`
	EpicApp      string `json:"epic_app"`
	TestMode     bool   `json:"test_mode"`
	GDKMode      bool   `json:"gdk_mode"`
	Nvidia       bool   `json:"nvidia"`
	Luna         bool   `json:"luna"`
	Salmon       bool   `json:"salmon"`
}

func NewAnticheatProviderPayload() *AnticheatProviderPayload {
	return &AnticheatProviderPayload{}
}

func (c *AnticheatProviderPayload) WithAccountID(accountID string) *AnticheatProviderPayload {
	c.AccountID = accountID
	return c
}

func (c *AnticheatProviderPayload) WithExchangeCode(exchangeCode string) *AnticheatProviderPayload {
	c.ExchangeCode = exchangeCode
	return c
}

func (c *AnticheatProviderPayload) WithEpicApp(epicApp string) *AnticheatProviderPayload {
	c.EpicApp = epicApp
	return c
}

func (c *AnticheatProviderPayload) WithTestMode(testMode bool) *AnticheatProviderPayload {
	c.TestMode = testMode
	return c
}

func (c *AnticheatProviderPayload) WithGDKMode(gdkMode bool) *AnticheatProviderPayload {
	c.GDKMode = gdkMode
	return c
}

func (c *AnticheatProviderPayload) WithNvidia(nvidia bool) *AnticheatProviderPayload {
	c.Nvidia = nvidia
	return c
}

func (c *AnticheatProviderPayload) WithLuna(luna bool) *AnticheatProviderPayload {
	c.Luna = luna
	return c
}

func (c *AnticheatProviderPayload) WithSalmon(salmon bool) *AnticheatProviderPayload {
	c.Salmon = salmon
	return c
}
