package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rtsarkov/go-wether-service/internal/weather/city/handler"
)

// Роутинг
func NewWeatherRouter(handler handler.Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)

	r.Get("/{city}", handler.GetCityWeather)
	return r
}
