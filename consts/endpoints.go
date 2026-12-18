// Package consts defines Epic Games service URLs, OAuth client credentials,
// deployments, platforms, and API error codes.
package consts

// Hosts of the HTTP services.
const (
	AccountService                = "https://account-public-service-prod.ol.epicgames.com"
	AccountProxyService           = "https://egp-idsoc-proxy-prod.ol.epicgames.com"
	AffiliateService              = "https://affiliate-public-service-prod.ol.epicgames.com"
	AvatarService                 = "https://avatar-service-prod.identity.live.on.epicgames.com"
	CalderaService                = "https://caldera-service-prod.ecosec.on.epicgames.com"
	CatalogService                = "https://catalog-public-service-prod.ol.epicgames.com"
	DiscoveryService              = "https://fn-service-discovery-live-public.ogs.live.on.epicgames.com"
	EulaService                   = "https://eulatracking-public-service-prod-m.ol.epicgames.com"
	EventsService                 = "https://events-public-service-live.ol.epicgames.com"
	FriendsService                = "https://friends-public-service-prod.ol.epicgames.com"
	FriendsProxyService           = "https://egp-idsoc-proxy-prod.ol.epicgames.com"
	FortniteContentWebsiteService = "https://fortnitecontent-website-prod07.ol.epicgames.com"
	FortniteMCPService            = "https://mcp-gc.live.fngw.ol.epicgames.com"
	FortnitePublicService         = "https://fortnite-public-service-prod11.ol.epicgames.com"
	FortniteLockerService         = "https://fngw-svc-gc-livefn.ol.epicgames.com"
	FulfillmentService            = "https://fulfillment-public-service-prod.ol.epicgames.com"
	GlobalProfileService          = "https://global-profile-service.game-social.epicgames.com"
	HotconfigService              = "https://fn-hotconfigs.ogs.live.on.epicgames.com"
	InteractionsService           = "https://interactions-service-prod.ol.epicgames.com"
	LightswitchService            = "https://lightswitch-public-service-prod06.ol.epicgames.com"
	LinksService                  = "https://links-public-service-live.ol.epicgames.com"
	PartyService                  = "https://party-service-prod.ol.epicgames.com"
	PRMDialogService              = "https://prm-dialogue-public-api-prod.edea.live.use1a.on.epicgames.com"
	PresenceService               = "https://presence-public-service-prod.ol.epicgames.com"
	PublicKeyService              = "https://publickey-service-prod.ecbc.live.use1a.on.epicgames.com"
	StatsService                  = "https://statsproxy-public-service-live.ol.epicgames.com"
	UserSearchService             = "https://user-search-service-prod.ol.epicgames.com"

	EOSService            = "https://api.epicgames.dev/epic"
	EOSServiceAuth        = EOSService + "/oauth/v2"
	EOSConnectAuthService = "https://api.epicgames.dev/auth/v1"
)

// Realtime services, which are connected to by the xmpp and stomp packages.
const (
	XMPPService  = "wss://xmpp-service-prod.ol.epicgames.com"
	XMPPDomain   = "prod.ol.epicgames.com"
	STOMPService = "wss://connect.epicgames.dev/v2"
)
