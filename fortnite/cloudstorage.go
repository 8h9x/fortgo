package fortnite

import (
	"bytes"
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// CloudstorageFilePointer describes a file without its content.
type CloudstorageFilePointer struct {
	UniqueFilename string            `json:"uniqueFilename"`
	Filename       string            `json:"filename"`
	Hash           string            `json:"hash"`    // SHA-1
	Hash256        string            `json:"hash256"` // SHA-256
	Length         int               `json:"length"`
	ContentType    string            `json:"contentType"`
	Uploaded       time.Time         `json:"uploaded"`
	StorageType    string            `json:"storageType"`
	StorageIDs     map[string]string `json:"storageIds"`
}

// CloudstorageFilePointerSystem describes a file that is shared by all players.
type CloudstorageFilePointerSystem struct {
	CloudstorageFilePointer
	DoNotCache bool `json:"doNotCache"`
}

// CloudstorageFilePointerUser describes a file that belongs to an account.
type CloudstorageFilePointerUser struct {
	CloudstorageFilePointer
	Metadata  map[string]any `json:"metadata"`
	AccountID string         `json:"accountId"`
}

// CloudstorageConfigTransport is a way for the game to transfer files.
type CloudstorageConfigTransport struct {
	Name           string `json:"name"`
	Type           string `json:"type"`
	AppName        string `json:"appName"`
	IsEnabled      bool   `json:"isEnabled"`
	IsRequired     bool   `json:"isRequired"`
	IsPrimary      bool   `json:"isPrimary"`
	TimeoutSeconds int    `json:"timeoutSeconds"`
	Priority       int    `json:"priority"`
}

// CloudstorageConfig tells the game how to use the cloud storage.
type CloudstorageConfig struct {
	LastUpdated        time.Time                              `json:"lastUpdated"`
	DisableV2          bool                                   `json:"disableV2"`
	IsAuthenticated    bool                                   `json:"isAuthenticated"`
	EnumerateFilesPath string                                 `json:"enumerateFilesPath"`
	EnableMigration    bool                                   `json:"enableMigration"`
	EnableWrites       bool                                   `json:"enableWrites"`
	EpicAppName        string                                 `json:"epicAppName"`
	Transports         map[string]CloudstorageConfigTransport `json:"transports"`
}

// CloudstorageUsage is how much an account has stored.
type CloudstorageUsage struct {
	AccountID    string `json:"accountId"`
	TotalStorage int64  `json:"totalStorage"`
	TotalUsed    int64  `json:"totalUsed"`
}

// UpdateUserFilePointerPayload moves a file to another storage.
type UpdateUserFilePointerPayload struct {
	ModuleName string `json:"moduleName"`
	Pointer    string `json:"pointer"`
	FileHash   string `json:"fileHash"`
	Length     int    `json:"length"`
}

// GetSystemCloudstorageConfig returns the configuration of the system cloud storage.
func (c *Client) GetSystemCloudstorageConfig(ctx context.Context) (CloudstorageConfig, error) {
	return request.Do[CloudstorageConfig](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		"fortnite/api/cloudstorage/system/config")
}

// ListSystemCloudstorage returns the pointers of all system files.
func (c *Client) ListSystemCloudstorage(ctx context.Context) ([]CloudstorageFilePointerSystem, error) {
	return request.Do[[]CloudstorageFilePointerSystem](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		"fortnite/api/cloudstorage/system")
}

// GetSystemFile returns the content of a system file.
func (c *Client) GetSystemFile(ctx context.Context, uniqueFilename string) ([]byte, error) {
	return request.Bytes(ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		request.Path("fortnite/api/cloudstorage/system/%s", uniqueFilename))
}

// GetUserCloudstorageConfig returns the configuration of the user cloud storage.
func (c *Client) GetUserCloudstorageConfig(ctx context.Context) (CloudstorageConfig, error) {
	return request.Do[CloudstorageConfig](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		"fortnite/api/cloudstorage/user/config")
}

// GetUserCloudstorageUsage returns how much storage an account uses.
func (c *Client) GetUserCloudstorageUsage(ctx context.Context, accountID string) (CloudstorageUsage, error) {
	return request.Do[CloudstorageUsage](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		request.Path("fortnite/api/cloudstorage/storage/%s/info", accountID))
}

// ListUserCloudstorage returns the pointers of all files stored for accountID.
func (c *Client) ListUserCloudstorage(ctx context.Context, accountID string) ([]CloudstorageFilePointerUser, error) {
	return request.Do[[]CloudstorageFilePointerUser](ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		request.Path("fortnite/api/cloudstorage/user/%s", accountID))
}

// GetUserFile returns the content of a user file.
func (c *Client) GetUserFile(ctx context.Context, accountID, uniqueFilename string) ([]byte, error) {
	return request.Bytes(ctx, c.HTTPClient, http.MethodGet, consts.FortniteMCPService,
		request.Path("fortnite/api/cloudstorage/user/%s/%s", accountID, uniqueFilename))
}

// PutUserFile creates or overwrites a user file.
func (c *Client) PutUserFile(ctx context.Context, accountID, uniqueFilename string, content []byte) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodPut, consts.FortniteMCPService,
		request.Path("fortnite/api/cloudstorage/user/%s/%s", accountID, uniqueFilename),
		request.WithBody(bytes.NewReader(content), "application/octet-stream"))
}

// DeleteUserFile removes a user file.
func (c *Client) DeleteUserFile(ctx context.Context, accountID, uniqueFilename string) error {
	return request.Exec(ctx, c.HTTPClient, http.MethodDelete, consts.FortniteMCPService,
		request.Path("fortnite/api/cloudstorage/user/%s/%s", accountID, uniqueFilename))
}

// UpdateUserFilePointer moves a user file to another storage.
func (c *Client) UpdateUserFilePointer(ctx context.Context, accountID, uniqueFilename string, shouldMigrate bool, payload UpdateUserFilePointerPayload) (CloudstorageFilePointerUser, error) {
	query := url.Values{}
	if shouldMigrate {
		query.Set("shouldMigrate", "true")
	}
	return request.Do[CloudstorageFilePointerUser](ctx, c.HTTPClient, http.MethodPost, consts.FortniteMCPService,
		request.Path("fortnite/api/cloudstorage/user/%s/%s/updatePointer", accountID, uniqueFilename),
		request.WithQueryParameters(query),
		request.WithJSONBody(payload))
}
