package cache

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
)

var RDB *redis.Client
var ctx = context.Background()

func InitRedis(addr string) {
	RDB = redis.NewClient(&redis.Options{
		Addr: addr,
	})

	_, err := RDB.Ping(ctx).Result()
	if err != nil {
		log.Fatal("Redis not connected:", err)
	}

	log.Println("✅ Connected to Redis")

}
