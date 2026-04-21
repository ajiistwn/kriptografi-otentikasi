package redis

import (
	"context"
	"log"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/ajiistwn/kriptografi-otentikasi-go/config"
)

type RedisService struct {
	client *redis.Client
	ctx    context.Context
}

func NewRedisService(cfg config.RedisConfig) *RedisService {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Host,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatalf("❌ Redis connection failed: %v", err)
	}

	log.Println("✅ Redis connected")

	return &RedisService{
		client: client,
		ctx:    context.Background(),
	}
}

func (r *RedisService) Set(key string, value any, ttl time.Duration) error {
	return r.client.Set(r.ctx, key, value, ttl).Err()
}

func (r *RedisService) Get(key string) (string, error) {
	return r.client.Get(r.ctx, key).Result()
}

func (r *RedisService) Delete(key string) error {
	return r.client.Del(r.ctx, key).Err()
}

func (r *RedisService) Exists(key string) (bool, error) {
	res, err := r.client.Exists(r.ctx, key).Result()
	return res > 0, err
}
