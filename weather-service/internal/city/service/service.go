package service

import (
	cityModel "github.com/rtsarkov/go-wether-service/internal/city"
	cityCache "github.com/rtsarkov/go-wether-service/internal/city/cache"
	cityRepository "github.com/rtsarkov/go-wether-service/internal/city/repository"
	"github.com/rtsarkov/go-wether-service/internal/client/http/geocoding"
)

type CityService interface {
	InsertCity(cityName string) (*cityModel.City, error)
}

type Service struct {
	repository cityRepository.Repository
	cache      cityCache.Cache
	client     geocoding.Client
}

func NewService(repoCity cityRepository.Repository, cityCache cityCache.Cache, client geocoding.Client) *Service {
	return &Service{
		repository: repoCity,
		cache:      cityCache,
		client:     client,
	}
}
