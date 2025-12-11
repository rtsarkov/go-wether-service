package model

import (
	"time"

	"github.com/rtsarkov/weather-subscribe/internal/subscribe/dto"
)

type Subscriber struct {
	ID          string    `json:"id,omitempty"`
	Email       string    `json:"email"`
	City        string    `json:"city"`
	Interval    int       `json:"interval"`
	LastUpdated time.Time `json:"last_updated"`
	CreatedAt   time.Time `json:"created_at"`
}

func FromDTOToModel(dto *dto.Input) *Subscriber {
	return &Subscriber{
		Email:       dto.Email,
		City:        dto.City,
		Interval:    dto.Interval,
		LastUpdated: time.Now(),
		CreatedAt:   time.Now(),
	}
}
