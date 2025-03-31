package utils

import (
	"context"
	"fmt"
	"user-service/models"

	"google.golang.org/api/idtoken"
)

// VerifyGoogleIDToken verifies a Google ID token and extracts user information
// clientID should be your Google OAuth2 client ID from environment/config
func VerifyGoogleIDToken(ctx context.Context, idToken string, clientID string) (*models.GoogleUserInfo, error) {
	// Validate the ID token
	payload, err := idtoken.Validate(ctx, idToken, clientID)
	if err != nil {
		return nil, fmt.Errorf("invalid ID token: %w", err)
	}

	// Extract user information from the token payload
	googleID, ok := payload.Claims["sub"].(string)
	if !ok || googleID == "" {
		return nil, fmt.Errorf("missing or invalid 'sub' claim in token")
	}

	email, ok := payload.Claims["email"].(string)
	if !ok || email == "" {
		return nil, fmt.Errorf("missing or invalid 'email' claim in token")
	}

	name, _ := payload.Claims["name"].(string)
	if name == "" {
		name, _ = payload.Claims["given_name"].(string)
	}

	profileImage, _ := payload.Claims["picture"].(string)

	emailVerified, _ := payload.Claims["email_verified"].(bool)

	return &models.GoogleUserInfo{
		GoogleID:      googleID,
		Email:         email,
		Name:          name,
		ProfileImage:  profileImage,
		EmailVerified: emailVerified,
	}, nil
}
