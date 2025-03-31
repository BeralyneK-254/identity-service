package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"os"
)

var encryptionKey []byte

func init() {
	// Load from environment or use a default for dev (warn in logs in real app)
	keyStr := os.Getenv("ENCRYPTION_KEY")
	if keyStr != "" {
		var err error
		encryptionKey, err = base64.StdEncoding.DecodeString(keyStr)
		if err != nil || len(encryptionKey) != 32 {
		}
	}
}

// EncryptField encrypts a string using AES-256-GCM
func EncryptField(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}

	if len(encryptionKey) != 32 {
		return "", errors.New("invalid encryption key")
	}

	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptField decrypts a base64 encoded string
func DecryptField(ciphertext string) (string, error) {
	if ciphertext == "" {
		return "", nil
	}

	if len(encryptionKey) != 32 {
		return "", errors.New("invalid encryption key")
	}

	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
