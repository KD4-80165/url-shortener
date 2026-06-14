package config

import (
	"context"
	"fmt"
	"log"

	"github.com/redis/go-redis/v9"
)

var Redis *redis.Client

func ConnectRedis() {
	client := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", App.RedisHost, App.RedisPort),
	})

	_, err := client.Ping(context.Background()).Result()
	if err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}

	Redis = client
	fmt.Println("Redis connected successfully")

}
