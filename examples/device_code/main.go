package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/8h9x/fortgo"
	"github.com/8h9x/fortgo/account"
	"github.com/8h9x/fortgo/auth"
	"github.com/8h9x/fortgo/consts"
	"github.com/8h9x/fortgo/request"
)

const checkInterval = time.Second * 10

func main() {
	ctx := context.Background()
	authSvc := account.New(auth.NewHTTPClient(nil))

	clientToken, err := authSvc.GetToken(
		ctx,
		auth.FortnitePS4USClient,
		auth.TokenGrantClientCredentials(),
		auth.TokenTypeDefault,
	)
	if err != nil {
		log.Fatal("Unable to generate client credentials: ", err)
	}

	deviceAuthorization, err := authSvc.CreateDeviceCode(ctx, clientToken)
	if err != nil {
		log.Fatal("Unable to create device code: ", err)
	}

	timeout := time.Second * time.Duration(deviceAuthorization.ExpiresIn)
	interval := checkInterval
	if serverInterval := time.Second * time.Duration(deviceAuthorization.Interval); serverInterval > interval {
		interval = serverInterval
	}

	fmt.Printf("Visit this URL: %s\nthen press 'Confirm' on the epic games login page.\n\nThis login flow will time out in %v minutes\n", deviceAuthorization.VerificationURIComplete, timeout.Minutes())

	token, err := waitForConfirmAndGetToken(ctx, authSvc, auth.FortnitePS4USClient, deviceAuthorization.DeviceCode, interval, timeout)
	if err != nil {
		log.Fatal("Failed to login: ", err)
	}

	client := fortgo.NewClient(
		fortgo.WithAuthClient(auth.FortnitePS4USClient),
		fortgo.WithToken(token.AuthToken()),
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

func waitForConfirmAndGetToken(ctx context.Context, authSvc *account.Client, authClient *auth.AuthClient, deviceCode string, interval, timeout time.Duration) (account.Token, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return account.Token{}, ctx.Err()
		case <-ticker.C:
			token, err := authSvc.GetToken(
				ctx,
				authClient,
				auth.TokenGrantDeviceCode(deviceCode),
				auth.TokenTypeEG1,
			)
			if err != nil {
				if request.HasErrorCode(err, consts.ErrorAccountOAuthAuthorizationPending) {
					log.Println(err)
					continue
				}
				return account.Token{}, err
			}

			return token, nil
		}
	}
}
