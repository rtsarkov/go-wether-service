package config

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/rtsarkov/go-wether-service/pkg/database"
	"github.com/rtsarkov/go-wether-service/pkg/httpserver"
	kafkaProducer "github.com/rtsarkov/go-wether-service/pkg/kafka/producer"
	"github.com/rtsarkov/go-wether-service/pkg/logger"
	"github.com/rtsarkov/go-wether-service/pkg/redis"
)

type Config struct {
	HTTP     httpserver.Config `yaml:"server"`
	Logger   logger.Config     `yaml:"logger"`
	Database database.Config   `yaml:"database"`
	Redis    redis.Config      `yaml:"redis"`
	App      AppConfig         `yaml:"app"`
	Kafka    Kafka             `yaml:"kafka"`
}

type Kafka struct {
	Producer kafkaProducer.Config `yaml:"producer"`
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
