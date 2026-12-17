// This example prints quests and the level of an account. It decodes quests
// using a shape that fortgo provides, and gliders using one of its own.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/8h9x/fortgo"
	"github.com/8h9x/fortgo/auth"
	"github.com/8h9x/fortgo/fortnite"
)

// Any struct can be used to decode an item. Only the attributes that are of
// interest have to be listed.
type gliderAttributes struct {
	Seen bool `json:"item_seen"`
}

func main() {
	var code string

	fmt.Printf("Enter an auth code from https://www.epicgames.com/id/api/redirect?clientId=%s&responseType=code:\n", auth.FortniteNewIOSClient.ID)
	if _, err := fmt.Scan(&code); err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	client := fortgo.NewClient(
		fortgo.WithAuthClient(auth.FortniteNewIOSClient),
		fortgo.WithTokenGrant(auth.TokenGrantAuthorizationCode(code)),
	)
	defer func() {
		if err := client.Disconnect(ctx); err != nil {
			log.Println("Failed to disconnect: ", err)
		}
	}()

	profile, err := client.Profile(ctx, fortnite.ProfileAthena)
	if err != nil {
		log.Fatal("Failed to query profile: ", err)
	}

	stats, err := profile.Stats.Attributes.As[fortnite.AthenaStats]()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Level:", stats.Level)

	for _, item := range profile.Items {
		switch item.Type() {
		case fortnite.ItemTypeQuest:
			quest, err := item.Attributes.As[fortnite.QuestAttributes]()
			if err != nil {
				log.Println(item.TemplateID, err)
				continue
			}
			fmt.Printf("Quest %s is %s\n", item.Name(), quest.State)
		case fortnite.ItemTypeAthenaGlider:
			glider, err := item.Attributes.As[gliderAttributes]()
			if err != nil {
				log.Println(item.TemplateID, err)
				continue
			}
			fmt.Printf("Glider %s, seen: %t\n", item.Name(), glider.Seen)
		}
	}
}
