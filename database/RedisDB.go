package database

import (
	"context"
	"log"
	"time"
	"user-service/config"

	"github.com/redis/go-redis/v9"
)

var RDBClient *redis.Client
var cfg = config.LoadConfig()

func RedisConn() *redis.Client {
	redisAddr := cfg.RedisHost + ":" + cfg.RedisPort
	log.Printf("Connecting to Redis at: %s", redisAddr)

	client := redis.NewClient(&redis.Options{
		Addr:         redisAddr,
		Password:     cfg.RedisPassword,
		DB:           0,
		PoolSize:     10, // Number of socket connections
		MinIdleConns: 3,  // Keep some connections alive
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatalf("❌ Redis connection failed: %v", err)
	}

	log.Println("✅ Connected to Redis")
	return client
}

func RedisInstance() *redis.Client {
	if RDBClient == nil {
		RDBClient = RedisConn()
	}
	return RDBClient
}

func EnsureRedisHealthy() {
	ctx := context.Background()
	if err := RedisInstance().Ping(ctx).Err(); err != nil {
		log.Printf("⚠️ Redis ping failed: %v — reconnecting...", err)
		RDBClient = RedisConn()
	}
}

func StoreSession(ctx context.Context, key string, value string, ttl time.Duration) error {
	EnsureRedisHealthy()
	return RedisInstance().Set(ctx, key, value, ttl).Err()
}
