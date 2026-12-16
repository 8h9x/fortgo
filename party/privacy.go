package party

import "fmt"

// Privacy determines who can see and join a party.
type Privacy string

const (
	// PrivacyPublic lets everyone join.
	PrivacyPublic Privacy = "Public"
	// PrivacyFriendsOnly lets friends of the captain join.
	PrivacyFriendsOnly Privacy = "FriendsOnly"
	// PrivacyPrivate requires an invite from the captain.
	PrivacyPrivate Privacy = "Private"
)

// PresencePermission determines whose presence tells friends how to join.
type PresencePermission string

const (
	PresencePermissionAnyone PresencePermission = "Anyone"
	PresencePermissionLeader PresencePermission = "Leader"
	PresencePermissionNoone  PresencePermission = "Noone"
)

// Settings returns the changes that apply the privacy to a party.
func (p Privacy) Settings() (Config, MetaUpdate, error) {
	var (
		presence         PresencePermission
		invite           string
		inviteFrom       = "LeaderOnly"
		acceptingMembers = "true"
	)
	config := Config{Joinability: JoinabilityOpen, Discoverability: DiscoverabilityAll}
	update := MetaUpdate{Update: Meta{}}

	switch p {
	case PrivacyPublic:
		presence, invite = PresencePermissionAnyone, "Anyone"
		inviteFrom = "AnyMember"
		update.Delete = []string{metaNotAcceptingReason}
	case PrivacyFriendsOnly:
		presence, invite = PresencePermissionLeader, "Leader"
		update.Delete = []string{metaNotAcceptingReason}
	case PrivacyPrivate:
		presence, invite = PresencePermissionNoone, "Leader"
		acceptingMembers = "false"
		config = Config{Joinability: JoinabilityInviteAndFormer, Discoverability: DiscoverabilityInvitedOnly}
		update.Delete = []string{metaNotAccepting}
		update.Update[metaNotAcceptingReason] = "7"
	default:
		return Config{}, MetaUpdate{}, fmt.Errorf("party: unknown privacy %q", p)
	}

	update.Update[MetaPresencePermission] = string(presence)
	update.Update[metaInvitePermission] = invite
	update.Update[metaAcceptingMembers] = acceptingMembers
	err := update.Update.SetJSON(MetaPrivacySettings, map[string]any{
		"PrivacySettings": map[string]any{
			"partyType":                 p,
			"partyInviteRestriction":    inviteFrom,
			"bOnlyLeaderFriendsCanJoin": p != PrivacyPublic,
		},
	})
	return config, update, err
}
