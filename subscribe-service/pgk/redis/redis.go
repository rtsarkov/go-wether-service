package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
)

type Config struct {
	Address  string `yaml:"address" env:"REDIS_HOST" env-default:"localhost"`
	Username string `yaml:"username" env:"REDIS_USER"`
	Password string `yaml:"password" env:"REDIS_PASSWORD"`
	Port     int    `yaml:"port" env:"REDIS_PORT" env-default:"6379"`
	DB       int    `yaml:"db" env:"REDIS_DB" env-default:"0"`
}

type RedisConnector struct {
	Client *redis.Client
	Config Config
}

func NewRedisConnector(config Config) *RedisConnector {
	return &RedisConnector{
		Config: config,
	}
}

func (r *RedisConnector) Connection() error {
	client := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%d", r.Config.Address, r.Config.Port),
		// Username: r.Config.Username,
		Password: r.Config.Password,
		DB:       r.Config.DB,
		MaintNotificationsConfig: &maintnotifications.Config{
			Mode: maintnotifications.ModeDisabled,
		},
	})
	if err := client.Ping(context.Background()).Err(); err != nil {
		return err
	}
	r.Client = client
	return nil
}

func (r *RedisConnector) Close() error {
	if err := r.Client.Close(); err != nil {
		return err
	}
	return nil
}
