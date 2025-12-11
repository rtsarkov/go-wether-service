package app

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	cache "github.com/rtsarkov/go-wether-service/internal/city/cache"
	repository "github.com/rtsarkov/go-wether-service/internal/city/repository"
	service "github.com/rtsarkov/go-wether-service/internal/city/service"
	"github.com/rtsarkov/go-wether-service/internal/client/http/geocoding"
	"github.com/redis/go-redis/v9"
)

type City struct {
	Repository repository.Repository
	Service    service.CityService
	Cache      cache.Cache
}

func NewCity(conn *pgx.Conn, redisClient *redis.Client) *City {
	repository := repository.NewPostgresCityRepository(conn)
	// cache := cache.NewSimpleCache()
	httpClient := &http.Client{
		Timeout: time.Second * 10,
	}
	geocodingClient := geocoding.NewClient(httpClient)

	cache := cache.NewRedisCache(redisClient)
	service := service.NewService(repository, cache, geocodingClient)

	return &City{
		Repository: repository,
		Service:    service,
		Cache:      cache,
	}
}
