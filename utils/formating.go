package utils

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"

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

// GenerateRandomCode generates a cryptographically secure random 6-digit code
func GenerateRandomCode() string {
	const charset = "0123456789"
	const codeLength = 6

	code := make([]byte, codeLength)
	for i := range code {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			fmt.Printf("Error generating random code: %v\n", err)
			return ""
		}
		code[i] = charset[num.Int64()]
	}

	return string(code)
}
