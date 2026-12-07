package fortnite

import "time"

type MCPVersionModule struct {
	CLN       string    `json:"cln"`
	Build     string    `json:"build"`
	BuildDate time.Time `json:"buildDate"`
	Version   string    `json:"version"`
	Branch    string    `json:"branch"`
}

type MCPVersionResponse struct {
	App                       string                      `json:"app"`
	ServerDate                time.Time                   `json:"serverDate"`
	OverridePropertiesVersion string                      `json:"overridePropertiesVersion"`
	CLN                       string                      `json:"cln"`
	Build                     string                      `json:"build"`
	ModuleName                string                      `json:"moduleName"`
	BuildDate                 time.Time                   `json:"buildDate"`
	Version                   string                      `json:"version"`
	Branch                    string                      `json:"branch"`
	Modules                   map[string]MCPVersionModule `json:"modules"`
}
