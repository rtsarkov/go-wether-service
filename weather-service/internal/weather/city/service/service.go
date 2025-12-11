package service

import (
	"errors"

	cityModel "github.com/rtsarkov/go-wether-service/internal/city"
	cityCache "github.com/rtsarkov/go-wether-service/internal/city/cache"
	cityRepo "github.com/rtsarkov/go-wether-service/internal/city/repository"
	cityService "github.com/rtsarkov/go-wether-service/internal/city/service"
	"github.com/rtsarkov/go-wether-service/internal/weather/city"
	weatherRepo "github.com/rtsarkov/go-wether-service/internal/weather/city/repository"
	"github.com/rtsarkov/go-wether-service/pkg/logger"
)

var ErrCityNotFound = errors.New("city not found")

type WeatherService interface {
	GetWeather(cityName string) (*city.City, error)
}

type Service struct {
	repoWeather weatherRepo.Repository
	repoCity    cityRepo.Repository
	cityCache   cityCache.Cache
	cityService cityService.CityService
}

func NewService(
	repo weatherRepo.Repository,
	repoCity cityRepo.Repository,
	cityService cityService.CityService,
	cityCache cityCache.Cache,
) Service {
	return Service{
		repoWeather: repo,
		repoCity:    repoCity,
		cityCache:   cityCache,
		cityService: cityService,
	}
}

func (s *Service) GetCityWeather(cityName string) (*city.City, error) {
	var cName string

	logger.Log.Info("WeatherService.GetCityWeather", cityName)
	if s.cityCache != nil {
		city, err := s.cityCache.Get(cityName)
		if err == nil && city != nil {
			cName = city.Name
		} else if err != nil {
			return nil, err
		}
	}

	if cName == "" {
		city, err := s.repoCity.Get(cityName)

		if err != nil {
			if errors.Is(err, cityModel.ErrCityNotFound) {
				city, err := s.cityService.InsertCity(cityName)
				if err != nil {
					return nil, err
				}
				cName = city.Name
			} else {
				return nil, err
			}
		}

		cityCache := cityModel.MutateModelToCache(city)
		if s.cityCache != nil {
			if err := s.cityCache.Set(cityName, cityCache); err != nil {
				return nil, err
			}
		}
		cName = city.Name
	}
	return s.repoWeather.GetCityWeather(cName)
}
