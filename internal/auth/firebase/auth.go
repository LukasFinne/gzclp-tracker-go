package firebase

import (
	"context"
	"errors"
	"fmt"

	"firebase.google.com/go/auth"
)

func New(client *auth.Client) *FirebaseAuth {
	return &FirebaseAuth{
		client: client,
	}
}

type FirebaseAuth struct {
	client *auth.Client
}

// VerifyToken checks if the idToken sent by the client is vaild
func (fv *FirebaseAuth) VerifyToken(ctx context.Context, idToken string) (string, error) {
	if fv == nil || fv.client == nil {
		return "", errors.New("firebase auth client is not initialized")
	}

	token, err := fv.client.VerifyIDToken(ctx, idToken)
	if err != nil {
		return "", fmt.Errorf("error verifying ID token: %w", err)
	}

	return token.UID, nil
}
