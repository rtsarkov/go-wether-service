package config

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/rtsarkov/weather-subscribe/pgk/httpserver"
	kafka "github.com/rtsarkov/weather-subscribe/pgk/kafka/consumer"
	"github.com/rtsarkov/weather-subscribe/pgk/redis"
)

type Config struct {
	HTTP          httpserver.Config `yaml:"server"`
	KafkaConsumer kafka.Config      `yaml:"kafka_consumer"`
	Redis         redis.Config      `yaml:"redis"`
}

type AppConfig struct {
	Name    string `yaml:"name" env:"APP_NAME"`
	Version string `yaml:"version" env:"APP_VERSION"`
	Env     string `yaml:"env" env:"APP_ENV" default:"production"`
}

func InitConfig(confPath string) (Config, error) {
	var cfg Config

	if _, err := os.Stat(confPath); os.IsNotExist(err) {
		return Config{}, fmt.Errorf("file not exist: %w", err)
	} else if err != nil {
		return Config{}, fmt.Errorf("error reading config: %w", err)
	}

	err := cleanenv.ReadConfig(confPath, &cfg)
	if err != nil {
		return Config{}, fmt.Errorf("error reading config: %w", err)
	}

	return cfg, nil
}
