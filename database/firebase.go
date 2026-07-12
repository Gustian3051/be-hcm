package database

import (
	"context"
	"fmt"
	"os"

	"humadify/config"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
)

var (
	FirebaseApp        *firebase.App
	FirebaseAuthClient *auth.Client
)

func InitFirebase(ctx context.Context) (*auth.Client, error) {
	credentialPath := config.Cfg.FirebasePath
	if _, err := os.Stat(credentialPath); err != nil {
		return nil, fmt.Errorf("read firebase credential %q: %w", credentialPath, err)
	}

	app, err := firebase.NewApp(ctx, nil, option.WithCredentialsFile(credentialPath))
	if err != nil {
		return nil, fmt.Errorf("initialize firebase app: %w", err)
	}

	authClient, err := app.Auth(ctx)
	if err != nil {
		return nil, fmt.Errorf("initialize firebase auth client: %w", err)
	}

	FirebaseApp = app
	FirebaseAuthClient = authClient
	return authClient, nil
}
