// This example hosts a party that friends can join until it is interrupted, and
// accepts requests to join. Run the device_auth example first to create the
// credentials.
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
	"github.com/8h9x/fortgo/party"
	"github.com/8h9x/fortgo/stomp"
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
		fortgo.WithXMPP(), // both connections are needed to be in a party
		fortgo.WithSTOMP(),
		fortgo.WithParty(fortgo.PartyConfig{Privacy: party.PrivacyPublic, MaxSize: 4}),
	)

	client.AddEventListeners(
		events.NewListenerFunc(func(e *stomp.PartyMemberJoined) {
			log.Println("Joined:", e.DisplayName)
		}),
		events.NewListenerFunc(func(e *stomp.PartyMemberLeft) {
			log.Println("Left:", e.DisplayName)
		}),
		// Friends have to ask if they can not join by themselves. Requests are
		// accepted by sending an invite.
		// Each listener has its own goroutine, so requests made here do not
		// hold up other listeners.
		events.NewListenerFunc(func(e *stomp.PartyJoinRequestCreated) {
			reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			current, err := client.Party(reqCtx)
			if err != nil {
				log.Println("Failed to get party: ", err)
				return
			}
			if err := current.Invite(reqCtx, e.RequesterID); err != nil {
				log.Println("Failed to accept request to join: ", err)
			}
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
