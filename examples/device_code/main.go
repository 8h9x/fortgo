package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/8h9x/fortgo"
	"github.com/8h9x/fortgo/account"
	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

const checkInterval = time.Second * 10

func main() {
	client := fortgo.NewClient()

	clientToken, err := client.Services.Account.GetToken(
		context.Background(),
		account.FortnitePS4USClient,
		account.TokenGrantClientCredentials(),
		account.TokenTypeDefault,
	)
	if err != nil {
		log.Fatal("Unable to generate client credentials: ", err)
	}

	deviceAuthorization, err := client.Services.Account.CreateDeviceCode(context.Background(), clientToken)
	if err != nil {
		log.Fatal("Unable to generate client credentials: ", err)
	}

	timeout := time.Second * time.Duration(deviceAuthorization.ExpiresIn)

	fmt.Printf("Visit this URL: %s\nthen press 'Confirm' on the epic games login page.\n\nThis login flow will time out in %v minutes\n", deviceAuthorization.VerificationURIComplete, timeout.Minutes())

	token, err := waitForConfirmAndGetToken(client, deviceAuthorization.DeviceCode, checkInterval, timeout)
	if err != nil {
		log.Fatal("Failed to login: ", err)
	}

	err = client.ConnectWithToken(token)
	if err != nil {
		log.Fatal("Failed to connect to client", err)
	}

	log.Println("Fortgo client connected!")
}

func waitForConfirmAndGetToken(client *fortgo.Client, deviceCode string, interval, timeout time.Duration) (account.Token, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return account.Token{}, ctx.Err()
		case <-ticker.C:
			token, err := client.Services.Account.GetToken(
				ctx,
				client.AuthClient(),
				account.TokenGrantDeviceCode(deviceCode),
				account.TokenTypeEG1,
			)
			if err != nil {
				var apiErr *request.EpicGamesRestError
				if errors.As(err, &apiErr) && apiErr.ErrorCode == consts.ErrorAuthorizationPending {
					log.Println(err)
					continue
				}
				return account.Token{}, err
			}

			return token, nil
		}
	}
}
