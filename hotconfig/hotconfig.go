package hotconfig

import (
	"context"
	"net/http"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// Filename is the name of a config, of which there is one per environment.
type Filename string

// Known configs.
const (
	FilenameCI      Filename = "ci.json"
	FilenameGameDev Filename = "gamedev.json"
	FilenameLiveFN  Filename = "livefn.json" // used by the released game
	FilenameProd    Filename = "prod.json"
	FilenameStage   Filename = "stage.json"
)

// ModuleGameServiceMCP is the [Module] with the hosts of
// [consts.FortniteMCPService].
const ModuleGameServiceMCP = "GameServiceMcp"

// PlatformDefault is the key of [Module.Endpoints] for all platforms that are
// not listed.
const PlatformDefault = "Default"

// Config contains the settings of an environment.
type Config struct {
	Apps []App `json:"HotConfigData"`
}

// App contains the settings of a single app.
type App struct {
	AppID   string   `json:"AppId"`
	EpicApp string   `json:"EpicApp"`
	Modules []Module `json:"Modules"`
}

// Module is a part of the game that calls a service.
type Module struct {
	Name string `json:"ModuleName"`
	// Endpoints maps platforms, such as Windows or PS5, to a host without a
	// scheme.
	Endpoints map[string]string `json:"Endpoints"`
}

// Get returns a config.
func (c *Client) Get(ctx context.Context, filename Filename) (Config, error) {
	return request.Do[Config](ctx, c.HTTPClient, http.MethodGet, consts.HotconfigService,
		request.Path("hotconfigs/v2/%s", string(filename)),
		request.WithoutAuth())
}
