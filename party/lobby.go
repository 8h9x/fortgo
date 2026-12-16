package party

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

// The party of the social menu belongs to EOS. Each has a lobby for players of
// the same version of the game, which is what the rest of this package calls a
// party.

// LobbyID returns the ID of the lobby of an EOS party. netCL is the version of
// the game, see GetNetCL in the fortnite package.
func LobbyID(eosPartyID, netCL string) string {
	return eosPartyID + "-" + netCL + "-default"
}

// EOSPartyID returns the ID of the EOS party a lobby belongs to. IDs that
// already are those of an EOS party are returned as they are.
func EOSPartyID(lobbyID string) string {
	id, _, _ := strings.Cut(lobbyID, "-")
	return id
}

// BuildID returns the build ID of a lobby, or an empty string if lobbyID is
// not valid.
func BuildID(lobbyID string) string {
	_, rest, _ := strings.Cut(lobbyID, "-")
	netCL, _, _ := strings.Cut(rest, "-")
	if netCL == "" {
		return ""
	}
	return "1:3:" + netCL
}

// JoinLobbyPayload describes the member that is joining, and the settings that
// are used if the lobby does not exist yet.
type JoinLobbyPayload struct {
	Config   Config      `json:"config"`
	JoinInfo JoinPayload `json:"join_info"`
}

// JoinLobby joins the lobby of an EOS party that accountID is a member of. It
// is created if it does not exist yet.
func (c *Client) JoinLobby(ctx context.Context, lobbyID, accountID string, payload JoinLobbyPayload) (Party, error) {
	lobby, err := request.Do[Party](ctx, c.HTTPClient, http.MethodPost, consts.PartyService,
		request.Path(basePath+"epic-parties/%s/lobbies/%s/members/%s/join", EOSPartyID(lobbyID), lobbyID, accountID),
		request.WithJSONBody(payload))
	if err == nil && lobby.ID == "" {
		return Party{}, errors.New("party: response does not contain a lobby")
	}
	return lobby, err
}

var (
	//go:embed default_party_meta.json
	defaultPartyMeta []byte
	//go:embed default_member_meta.json
	defaultMemberMeta []byte
)

// DefaultPartyMeta returns the metadata of a lobby in which nothing has been
// changed yet.
func DefaultPartyMeta() Meta {
	return decodeDefaultMeta(defaultPartyMeta)
}

// DefaultMemberMeta returns the metadata of a member with default cosmetics.
// Without it, the member is not displayed properly.
func DefaultMemberMeta(platform consts.Platform) (Meta, error) {
	meta := decodeDefaultMeta(defaultMemberMeta)
	err := meta.SetJSON("Default:PlatformData_j", map[string]any{
		"PlatformData": map[string]any{
			"platform": map[string]any{
				"platformDescription": map[string]any{
					"name":                platform,
					"platformType":        "DESKTOP",
					"onlineSubsystem":     "None",
					"sessionType":         "",
					"externalAccountType": "",
					"crossplayPool":       "DESKTOP",
				},
			},
			"uniqueId":  "INVALID",
			"sessionId": "",
		},
	})
	return meta, err
}

// decodeDefaultMeta decodes an embedded file, in which values that are JSON are
// not encoded as strings to keep it readable.
func decodeDefaultMeta(data []byte) Meta {
	var values map[string]json.RawMessage
	if err := json.Unmarshal(data, &values); err != nil {
		panic(fmt.Sprintf("party: invalid default metadata: %v", err))
	}
	meta := make(Meta, len(values))
	for key, value := range values {
		var s string
		if json.Unmarshal(value, &s) != nil {
			var compact bytes.Buffer
			_ = json.Compact(&compact, value) // was decoded, so it is valid
			s = compact.String()
		}
		meta[key] = s
	}
	return meta
}

type squadAssignment struct {
	MemberID string `json:"memberId"`
	Index    int    `json:"absoluteMemberIdx"`
}

// SetSquadAssignments gives each member a position in the lobby.
func (m Meta) SetSquadAssignments(memberIDs []string) error {
	assignments := make([]squadAssignment, len(memberIDs))
	for i, id := range memberIDs {
		assignments[i] = squadAssignment{id, i}
	}
	return m.SetJSON(MetaSquadInformation, map[string]any{
		"SquadInformation": map[string]any{
			"rawSquadAssignments": assignments,
			"squadData":           []map[string]int{{"jamTempo": 0, "jamKey": 0, "jamMode": 0}},
		},
	})
}
