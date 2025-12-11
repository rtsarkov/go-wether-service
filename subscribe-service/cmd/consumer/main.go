package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/rtsarkov/weather-subscribe/config"
	kafka "github.com/rtsarkov/weather-subscribe/pgk/kafka/consumer"
	"github.com/rtsarkov/weather-subscribe/pgk/redis"
)

func main() {
	ctx := context.Background()

	// Конфиг
	cfg, err := config.InitConfig(".env")
	if err != nil {
		panic(err)
	}
	redis := redis.NewRedisConnector(cfg.Redis)
	redis.Connection()

	reader, err := kafka.NewConsumer(cfg.KafkaConsumer)
	if err != nil {
		panic(err)
	}

	defer func() {
		if err := reader.Close(); err != nil {
			log.Println("close reader:", err)
		}
	}()

	for {
		m, err := reader.ReadMessage(ctx)
		if err != nil {
			log.Println("read message:", err)
			continue
		}

		var data struct {
			City string `json:"city"`
		}
		json.Unmarshal(m.Value, &data)
		if err := redis.Client.Set(context.Background(), fmt.Sprintf("weather:%s", data.City), m.Value, 0).Err(); err != nil {
			log.Println("set redis:", err)
		}
	}
}
