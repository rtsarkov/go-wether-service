package handler

import (
	"github.com/rtsarkov/go-wether-service/internal/weather/city/service"
)

type Handler struct {
	service *service.Service
}

func NewHandler(s *service.Service) *Handler {
	return &Handler{
		service: s,
	}
}
