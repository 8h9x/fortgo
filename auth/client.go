package auth

import (
	"encoding/base64"

	"github.com/8h9x/fortgo/consts"
)

type AuthClient struct {
	ID     string
	Secret string
}

func NewAuthClient(clientID, secret string) *AuthClient {
	return &AuthClient{
		ID:     clientID,
		Secret: secret,
	}
}

func (ac *AuthClient) String() string {
	return ac.ID + ":" + ac.Secret
}

func (ac *AuthClient) Base64() string {
	return base64.StdEncoding.EncodeToString([]byte(ac.String()))
}

var (
	FortniteClient          = NewAuthClient(consts.FortniteClientID, consts.FortniteClientSecret)
	FortnitePCClient        = NewAuthClient(consts.FortnitePCClientID, consts.FortnitePCClientSecret)
	FortniteIOSClient       = NewAuthClient(consts.FortniteIOSClientID, consts.FortniteIOSClientSecret)
	FortniteNewIOSClient    = NewAuthClient(consts.FortniteNewIOSClientID, consts.FortniteNewIOSClientSecret)
	FortniteAndroidClient   = NewAuthClient(consts.FortniteAndroidClientID, consts.FortniteAndroidClientSecret)
	FortniteSwitchClient    = NewAuthClient(consts.FortniteSwitchClientID, consts.FortniteSwitchClientSecret)
	FortniteNewSwitchClient = NewAuthClient(consts.FortniteNewSwitchClientID, consts.FortniteNewSwitchClientSecret)
	FortniteXSXClient       = NewAuthClient(consts.FortniteXSXClientID, consts.FortniteXSXClientSecret)
	FortnitePS4USClient     = NewAuthClient(consts.FortnitePS4USClientID, consts.FortnitePS4USClientSecret)
	LauncherClient          = NewAuthClient(consts.LauncherClientID, consts.LauncherClientSecret)
	UEFNClient              = NewAuthClient(consts.UEFNClientID, consts.UEFNClientSecret)
	UnrealEditorFNClient    = NewAuthClient(consts.UnrealEditorFNClientID, consts.UnrealEditorFNClientSecret)
)
