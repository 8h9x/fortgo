package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"flag"
	"fmt"
	"log"

	"github.com/8h9x/fortgo"
	"github.com/8h9x/fortgo/auth"
)

func main() {
	keyType := flag.String("key-type", "ed25519", "Key algorithm (ed25519 or rsa)")
	flag.Parse()

	switch *keyType {
	case "ed25519", "rsa":
		fmt.Printf("Using %s key type\n", *keyType)
	default:
		log.Fatalf("Error: invalid key type %q. Must be 'ed25519' or 'rsa'", *keyType)
	}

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

	if *keyType == "rsa" {
		rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			log.Fatal(err)
		}
		res, err := client.Services.PublicKey.RegisterKeyRSA(ctx, &rsaKey.PublicKey)
		if err != nil {
			log.Fatal(err)
		}

		log.Printf("RSA public key registered\nPublic Key: %s\nPrivate Key: %s\nJWT: %s", res.Key, base64.StdEncoding.EncodeToString(x509.MarshalPKCS1PrivateKey(rsaKey)), res.JWT)
	} else {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			log.Fatal(err)
		}
		res, err := client.Services.PublicKey.RegisterKeyED25519(ctx, pub)
		if err != nil {
			log.Fatal(err)
		}

		log.Printf("Ed25519 public key registered\nPublic Key: %s\nPrivate Key: %s\nJWT: %s", res.Key, base64.StdEncoding.EncodeToString(priv), res.JWT)
	}
}
