package config

import (
	"context"
	"exchangeapp/global"
	"log"

	"github.com/redis/go-redis/v9"
	// "github.com/go-redis/redis"
)

func initRedis() {
	RedisClient := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		DB:       0,
		Password: "",
	})

	_, err := RedisClient.Ping(context.Background()).Result()

	if err != nil {
		log.Fatalf("Failed to connect to Redis, got err: %v", err)
	}

	global.RedisDB = RedisClient
}
