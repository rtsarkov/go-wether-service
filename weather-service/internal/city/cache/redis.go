package cache

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(client *redis.Client) *RedisCache {
	return &RedisCache{
		client: client,
	}
}

func (r *RedisCache) Get(key string) (*City, error) {
	val, err := r.client.Get(context.Background(), key).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var city City
	err = json.Unmarshal([]byte(val), &city)
	if err != nil {
		return nil, err
	}
	return &city, nil
}

func (r *RedisCache) Set(key string, value *City) error {
	val, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return r.client.Set(context.Background(), key, val, 0).Err()
}

func (*RedisCache) Warmup() error {
	// Implement warmup logic here
	return nil
}
