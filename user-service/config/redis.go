package config

import (
	"context"

	"github.com/go-redis/redis"
)

var Ctx = context.Background()

func NewRedisClient() *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379", // Ganti sesuai dengan pengaturan Docker atau alamat Redis
	})

	//Memastikan Redis terhubung
	_, err := client.Ping(Ctx).Result()
	if err != nil {
		panic(err)
	}

	return client
}
