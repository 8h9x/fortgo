package party

import (
	"context"
	"errors"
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
	eosID, rest, ok1 := strings.Cut(lobbyID, "-")
	netCL, suffix, ok2 := strings.Cut(rest, "-")
	if !ok1 || !ok2 || eosID == "" || netCL == "" || suffix == "" {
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
