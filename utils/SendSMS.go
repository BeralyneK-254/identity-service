package utils

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"user-service/models"
)

func GenerateAuthTokenString() (string, error) {
	username := os.Getenv("AUTH_USERNAME")
	password := os.Getenv("AUTH_PASSWORD")
	testAuthURL := os.Getenv("AUTH_URL")

	if username == "" || password == "" || testAuthURL == "" {
		return "", fmt.Errorf("one or more required environment variables are empty")
	}

	auth := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", username, password)))

	client := &http.Client{}

	req, err := http.NewRequest("GET", testAuthURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %v", err)
	}

	if resp.StatusCode != http.StatusAccepted {
		return "", fmt.Errorf("failed to get token, confirm your credentials, status code: %d", resp.StatusCode)
	}

	var result models.AuthResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to unmarshal JSON: %v", err)
	}

	return result.Token, nil
}

func SendSMS(msisdn, message string) error {
	smsAPIUrl := os.Getenv("SMS_TRANSACTIONAL")
	senderID := os.Getenv("SENDER_ID")

	apiKey, err := GenerateAuthTokenString()
	if err != nil {
		return fmt.Errorf("failed to get api key: %v", err)
	}

	payload := map[string]interface{}{
		"message":   message,
		"msisdn":    msisdn,
		"sender_id": senderID,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON payload: %v", err)
	}

	req, err := http.NewRequest("POST", smsAPIUrl, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return fmt.Errorf("failed to create HTTP request: %v", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api-key", apiKey)

	// Send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send SMS request: %v", err)
	}
	defer resp.Body.Close()

	// Check the response
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("SMS API request failed with status: %s", resp.Status)
	}

	return nil
}
