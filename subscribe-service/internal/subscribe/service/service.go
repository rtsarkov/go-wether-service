package service

import (
	"github.com/rtsarkov/weather-subscribe/internal/subscribe/dto"
	"github.com/rtsarkov/weather-subscribe/internal/subscribe/repository"
)

type ServiceContract interface {
	Add(dto *dto.Input) error
}
type Service struct {
	Repository repository.Repository
}

func NewService(repo repository.Repository) *Service {
	return &Service{
		Repository: repo,
	}
}
