package utils

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// HashToken creates a SHA-256 hash of the token for storage
func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

// BlacklistToken adds a token to the blacklist in Redis
func BlacklistToken(ctx context.Context, redisClient *redis.Client, token string, ttl time.Duration) error {
	tokenHash := HashToken(token)
	key := fmt.Sprintf("blacklist:%s", tokenHash)
	return redisClient.Set(ctx, key, "1", ttl).Err()
}

// IsTokenBlacklisted checks if a token is in the blacklist
func IsTokenBlacklisted(ctx context.Context, redisClient *redis.Client, token string) bool {
	tokenHash := HashToken(token)
	key := fmt.Sprintf("blacklist:%s", tokenHash)
	_, err := redisClient.Get(ctx, key).Result()
	return err == nil
}

// InvalidateAllUserTokens invalidates all tokens for a specific user
func InvalidateAllUserTokens(ctx context.Context, redisClient *redis.Client, userID int) error {
	// Delete refresh token
	refreshKey := fmt.Sprintf("refresh_token:%d", userID)
	return redisClient.Del(ctx, refreshKey).Err()
}
