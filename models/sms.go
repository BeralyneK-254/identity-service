package models

type AuthResponse struct {
	Token    string `json:"token"`
	Lifetime int    `json:"lifetime"`
}
