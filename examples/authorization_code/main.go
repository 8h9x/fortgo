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

	ctx := context.Background()
	client := fortgo.NewClient(
		fortgo.WithAuthClient(auth.FortniteNewIOSClient),
		fortgo.WithTokenGrant(auth.TokenGrantAuthorizationCode(code)),
	)

	err = client.Connect(ctx)
	if err != nil {
		log.Fatal("Failed to connect to client: ", err)
	}
	defer func() {
		if err := client.Disconnect(ctx); err != nil {
			log.Println("Failed to disconnect: ", err)
		}
	}()

	log.Println("Fortgo client connected!")
}
