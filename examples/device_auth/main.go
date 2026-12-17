package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/8h9x/fortgo"
	"github.com/8h9x/fortgo/account"
	"github.com/8h9x/fortgo/auth"
)

const deviceAuthFile = "./deviceAuth.json"

func main() {
	var tokenGrant auth.TokenGrant
	shouldGenerate := false

	deviceAuth, err := readDeviceAuthData(deviceAuthFile)
	if errors.Is(err, os.ErrNotExist) {
		var code string

		fmt.Printf("Enter an auth code from https://www.epicgames.com/id/api/redirect?clientId=%s&responseType=code:\n", auth.FortniteNewIOSClient.ID)
		_, err := fmt.Scan(&code)
		if err != nil {
			log.Fatal("Failed to read auth code input: ", err)
		}

		tokenGrant = auth.TokenGrantAuthorizationCode(code)
		shouldGenerate = true
	} else if err != nil {
		log.Fatalf("Failed to read %s: %v", deviceAuthFile, err)
	} else {
		tokenGrant = auth.TokenGrantDeviceAuth(
			deviceAuth.AccountID,
			deviceAuth.DeviceID,
			deviceAuth.Secret,
		)
	}

	ctx := context.Background()
	client := fortgo.NewClient(
		fortgo.WithAuthClient(auth.FortniteNewIOSClient),
		fortgo.WithTokenGrant(tokenGrant),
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

	if shouldGenerate {
		log.Println("Generating new deviceAuth...")

		me, err := client.Me(ctx)
		if err != nil {
			log.Fatal("Unable to get authenticated user: ", err)
		}

		deviceAuth, err := me.CreateDeviceAuth(ctx)
		if err != nil {
			log.Fatal("Unable to create deviceAuth: ", err)
		}

		err = writeDeviceAuthData(deviceAuthFile, deviceAuth)
		if err != nil {
			log.Fatal("Unable to save deviceAuth to file: ", err)
		}

		log.Printf("New deviceAuth saved to '%s'", deviceAuthFile)
	}
}

func readDeviceAuthData(path string) (account.DeviceAuth, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return account.DeviceAuth{}, err
	}

	deviceAuth := account.DeviceAuth{}
	err = json.Unmarshal(data, &deviceAuth)
	if err != nil {
		return account.DeviceAuth{}, err
	}

	return deviceAuth, nil
}

func writeDeviceAuthData(path string, deviceAuth account.DeviceAuth) error {
	deviceAuthBytes, err := json.Marshal(deviceAuth)
	if err != nil {
		return err
	}

	return os.WriteFile(path, deviceAuthBytes, 0600)
}
