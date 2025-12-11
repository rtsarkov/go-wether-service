package repository

import (
	"github.com/rtsarkov/weather-subscribe/internal/subscribe/model"
)

type MemoryRepository struct {
	subscribers []*model.Subscriber
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		subscribers: make([]*model.Subscriber, 0),
	}
}

func (r *MemoryRepository) Add(subscriber *model.Subscriber) error {
	r.subscribers = append(r.subscribers, subscriber)
	return nil
}

func (r *MemoryRepository) List() ([]*model.Subscriber, error) {
	return r.subscribers, nil
}
