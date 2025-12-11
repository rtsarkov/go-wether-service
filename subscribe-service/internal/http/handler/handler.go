package handler

import (
	"github.com/rtsarkov/weather-subscribe/internal/subscribe/repository"
	"github.com/rtsarkov/weather-subscribe/internal/subscribe/service"
)

type Handler struct {
	repository repository.Repository
	service    service.ServiceContract
}

func NewHandler(service service.ServiceContract, repository repository.Repository) *Handler {
	return &Handler{
		service:    service,
		repository: repository,
	}
}
