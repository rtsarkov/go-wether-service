package repository

import "github.com/rtsarkov/weather-subscribe/internal/subscribe/model"

type Repository interface {
	Add(subscriber *model.Subscriber) error
	List() ([]*model.Subscriber, error)
}
