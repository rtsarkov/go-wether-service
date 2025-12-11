package app

import (
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/rtsarkov/go-wether-service/internal/weather/city/handler"
	"github.com/rtsarkov/go-wether-service/internal/weather/city/repository"
	"github.com/rtsarkov/go-wether-service/internal/weather/city/service"
)

type Weather struct {
	Repository repository.Repository
	Service    service.Service
	Handler    handler.Handler
	Router     http.Handler
}

func NewWeather(conn *pgx.Conn, appCity *City) *Weather {
	repo := repository.NewPostgresRepository(conn)
	service := service.NewService(repo, appCity.Repository, appCity.Service, appCity.Cache)
	handler := handler.NewHandler(&service)
	return &Weather{
		Repository: repo,
		Service:    service,
		Handler:    *handler,
	}
}
