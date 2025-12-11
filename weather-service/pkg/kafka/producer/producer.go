package kafka

import (
	"context"

	"github.com/segmentio/kafka-go"
)

type Config struct {
	Brokers []string `yaml:"brokers"     required:"true" env:"KAFKA_BROKERS"`
	Topic   string   `yaml:"topic"       required:"true" env:"KAFKA_TOPIC"`
}

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(config Config) *Producer {
	return &Producer{
		writer: kafka.NewWriter(kafka.WriterConfig{
			Brokers: config.Brokers,
			Topic:   config.Topic,
		}),
	}
}

func (p *Producer) WriteMessages(ctx context.Context, messages ...kafka.Message) error {
	return p.writer.WriteMessages(ctx, messages...)
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
