# Fortgo

Fortgo is in active pre-release development and constant breaking changes between commit versions are to be expected.

A library for making requests to Epic Games APIs--primarily targeting Fortnite-related endpoints.

Installation: `go get github.com/8h9x/fortgo` (requires Go 1.27)

## Getting started

#### `/examples/authorization_code/main.go`

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/8h9x/fortgo"
	"github.com/8h9x/fortgo/auth"
)

func main() {
	var code string

	fmt.Printf("Enter an auth code from https://www.epicgames.com/id/api/redirect?clientId=%s&responseType=code:\n", auth.FortniteNewIOSClient.ID)
	_, err := fmt.Scan(&code)
	if err != nil {
		log.Fatal(err)
	}

	client := fortgo.NewClient(
		fortgo.WithAuthClient(auth.FortniteNewIOSClient),
		fortgo.WithTokenGrant(auth.TokenGrantAuthorizationCode(code)),
	)

	err = client.Connect(context.Background())
	if err != nil {
		log.Fatal("Failed to connect to client: ", err)
	}

	log.Println("Fortgo client connected!")
}
```

Tokens are refreshed when needed. To resume a session later, save them using `WithOnTokenRefresh` and pass the latest one to `WithToken`, or log in using a device auth as in [`examples/device_auth`](examples/device_auth/main.go).

## Usage

The client has methods for what is commonly done on behalf of its account:

```go
me, err := client.Me(ctx)
friends, err := me.FetchFriends(ctx)

p, err := client.Party(ctx) // fortgo.ErrNoParty if there is none
err = p.Invite(ctx, friendID)

err = client.SendWhisper(ctx, friendID, "Hello!")
```

Everything else is available through `client.Services`, which shares the client's tokens:

```go
catalog, err := client.Services.Fortnite.GetCatalog(ctx, "en")
```

Unsuccessful responses are returned as `*request.EpicGamesRestError`. Use `request.HasErrorCode` to check for one of the codes in the `consts` package.

### Profiles

Profiles are handled by the `mcp` package, which is not specific to Fortnite. The attributes of items are kept as raw JSON, so they can be decoded into any struct after looking at the template ID. The `fortnite` package contains some for well-known items:

```go
profile, err := client.Profile(ctx, fortnite.ProfileCampaign)

for id, item := range profile.ItemsOfType(fortnite.ItemTypeHero) {
    hero, err := item.Attributes.As[fortnite.HeroAttributes]()
    // ...
    fmt.Println(id, item.TemplateID, hero.Level)
}
```

Parts of a profile that are not needed can be left out of the response:

```go
profile, err := client.Profile(ctx, fortnite.ProfileAthena,
    fortnite.WithOmissionGroups(fortnite.OmissionGroupLocker, fortnite.OmissionGroupQuest))
```

There is a method for every known operation, such as `client.ClaimQuestReward`. The others can be sent using `client.ProfileOperation`.

Everything can be encoded as well, for example to implement a compatible backend:

```go
quest, err := mcp.NewItem("Quest:daily_kills", 1, fortnite.QuestAttributes{State: "Active"})
err = fortnite.SetQuestObjectives(quest.Attributes, map[string]int{"kills": 0})
```

`mcp.NewNotification`, `mcp.NewItemAttrChanged` and `mcp.NewStatModified` do the same for the other parts of an `mcp.Response`.

### Events

Events are received over two connections, which `Connect` opens if they are enabled:

- `WithXMPP`: notifications about friends and parties.
- `WithSTOMP`: chat messages, presences of friends and EOS parties. It also makes the account appear online. Use `WithPresence` or `SetPresence` to change its status or activity.

```go
client := fortgo.NewClient(
    // ...
    fortgo.WithXMPP(),
    fortgo.WithSTOMP(),
)
client.AddEventListeners(events.NewListenerFunc(func(e *xmpp.FriendUpdated) {
    log.Println(e.AccountID, e.Status)
}))
err := client.Connect(ctx)
```

Each listener receives events one at a time and in order, in a goroutine of its own, so a slow listener only holds up itself. Wrap one in `events.Async` to handle each event in a new goroutine instead, for work that waits and does not depend on the order:

```go
client.AddEventListeners(events.Async(events.NewListenerFunc(func(e *stomp.PartyMemberJoined) {
    time.Sleep(3 * time.Second) // until their game loaded the party
    p, err := client.Party(ctx)
    // ...
    err = p.SetEmote(ctx, "EID_Floss")
})))
```

Once open, connections are reestablished automatically until `Disconnect` is called. To open or close one at any other time, use `OpenXMPP`, `CloseXMPP`, `OpenSTOMP` and `CloseSTOMP`.

### Parties

An account that is online is not in a party yet, so friends can not join it. `WithParty` makes `Connect` create one, which requires both connections. It is kept alive, and replaced whenever the account is not in a party anymore.

```go
client := fortgo.NewClient(
    // ...
    fortgo.WithXMPP(),
    fortgo.WithSTOMP(),
    fortgo.WithParty(fortgo.PartyConfig{Privacy: party.PrivacyPublic, MaxSize: 4}),
)
```

Use `CreateParty` or `JoinParty` to do so at any other time, and the `SetPrivacy` method of the party to change who can join. Requests to join are received as `*stomp.PartyJoinRequestCreated` and accepted by inviting the account.

The party also has methods for the chat and for how the account appears in the lobby:

```go
p, err := client.Party(ctx)
err = p.SendMessage(ctx, "Hello!")
err = p.SetOutfit(ctx, "CID_028_Athena_Commando_F")
err = p.SetLevel(ctx, 200)
err = p.SetReady(ctx, true)
err = p.SetEmote(ctx, "EID_Floss") // until StopEmote is called
```

The outfit and level are kept if the account enters another party. Use `UpdateMemberMeta` to change anything else.

Unlike the game, the client only sends the metadata that is needed for others to join and what is set using these methods, so there are no defaults that have to be kept up to date with the game. Call `SetOutfit` to choose how the account looks.

See [`examples`](examples) for complete programs. For a more complete example, see [Blast](https://github.com/8h9x/BlastBot)
