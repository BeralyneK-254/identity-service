package models

// GoogleUserInfo contains the user information extracted from Google ID token
type GoogleUserInfo struct {
	GoogleID      string
	Email         string
	Name          string
	ProfileImage  string
	EmailVerified bool
}
