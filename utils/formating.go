package utils

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func FormatMobileNoToInternational(phone string) (string, error) {
	phone = strings.TrimSpace(phone)
	if strings.HasPrefix(phone, "07") {
		return "254" + phone[1:], nil
	} else if strings.HasPrefix(phone, "254") {
		return phone, nil
	}
	return "", errors.New("invalid phone format")
}

func HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// CheckPasswordHash compares hashed password with plain text password
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func GenerateRandomCode() string {
	codeLength := 6
	rand.Seed(time.Now().UnixNano())
	const charset = "0123456789"
	code := make([]byte, codeLength)
	for i := range code {
		code[i] = charset[rand.Intn(len(charset))]
	}
	generatedCode := string(code)
	fmt.Printf("Generated Code: %s (Length: %d)\n", generatedCode, len(generatedCode))
	// Debug log
	return generatedCode
}
