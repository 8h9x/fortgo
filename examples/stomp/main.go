// This example appears online and replies to direct messages until it is
// interrupted. Run the device_auth example first to create the credentials.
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
	"github.com/8h9x/fortgo/presence"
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
		fortgo.WithSTOMP(),
		fortgo.WithPresence(presence.Update{
			Status:   presence.StatusOnline,
			Activity: presence.Activity{Value: "Powered by fortgo"},
		}),
	)

	client.AddEventListeners(events.NewListenerFunc(func(e *stomp.Message) {
		// The account's own messages are received as well.
		if !e.Direct() || e.Message.SenderID == deviceAuth.AccountID {
			return
		}
		content, err := e.Content()
		if err != nil {
			log.Println("Failed to decode message: ", err)
			return
		}
		log.Printf("%s: %s", e.Message.SenderID, content.Text)
		go func() {
			reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			if err := client.SendWhisper(reqCtx, e.Message.SenderID, "You said: "+content.Text); err != nil {
				log.Println("Failed to reply: ", err)
			}
		}()
	}))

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
