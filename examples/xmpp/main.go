// This example prints notifications about friends until it is interrupted, and
// accepts incoming friend requests. Run the device_auth example first to create
// the credentials.
package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/8h9x/fortgo"
	"github.com/8h9x/fortgo/account"
	"github.com/8h9x/fortgo/auth"
	"github.com/8h9x/fortgo/events"
	"github.com/8h9x/fortgo/xmpp"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	data, err := os.ReadFile("./deviceAuth.json")
	if err != nil {
		log.Fatal("Failed to read device auth: ", err)
	}
	var deviceAuth account.DeviceAuth
	if err := json.Unmarshal(data, &deviceAuth); err != nil {
		log.Fatal("Failed to decode device auth: ", err)
	}

	client := fortgo.NewClient(
		fortgo.WithAuthClient(auth.FortniteNewIOSClient),
		fortgo.WithTokenGrant(auth.TokenGrantDeviceAuth(deviceAuth.AccountID, deviceAuth.DeviceID, deviceAuth.Secret)),
		fortgo.WithXMPP(), // opt into xmpp service
	)

	client.AddEventListeners(
		events.NewListenerFunc(func(e *xmpp.Connected) {
			log.Println("Connected as", e.JID)
		}),
		events.NewListenerFunc(func(e *xmpp.FriendUpdated) {
			log.Printf("Friend %s: %s %s", e.AccountID, e.Direction, e.Status)
			if e.Status != xmpp.FriendshipPending || e.Direction != xmpp.FriendshipInbound {
				return
			}
			go func() {
				reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
				defer cancel()
				me, err := client.Me(reqCtx)
				if err != nil {
					log.Println("Failed to get authenticated user: ", err)
					return
				}
				if err := me.AddFriend(reqCtx, e.AccountID); err != nil {
					log.Println("Failed to accept friend request: ", err)
				}
			}()
		}),
		events.NewListenerFunc(func(e *xmpp.FriendRemoved) {
			log.Printf("Friendship of %s and %s ended: %s", e.From, e.To, e.Reason)
		}),
	)

	if err := client.Connect(ctx); err != nil {
		log.Fatal("Failed to connect: ", err)
	}
	// ctx is already canceled when this runs.
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := client.Disconnect(ctx); err != nil {
			log.Println("Failed to disconnect: ", err)
		}
	}()

	<-ctx.Done()
}
