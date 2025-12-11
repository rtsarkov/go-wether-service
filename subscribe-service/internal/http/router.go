package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rtsarkov/weather-subscribe/internal/http/handler"
	"github.com/rtsarkov/weather-subscribe/internal/subscribe/repository"
	"github.com/rtsarkov/weather-subscribe/internal/subscribe/service"
)

func NewRouter() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)

	repository := repository.NewMemoryRepository()
	service := service.NewService(repository)

	handler := handler.NewHandler(service, repository)

	r.Post("/subscribe", handler.Subscribe())
	return r
}
