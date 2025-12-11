package service

import (
	"errors"

	cityModel "github.com/rtsarkov/go-wether-service/internal/city"
	cityCache "github.com/rtsarkov/go-wether-service/internal/city/cache"
	"github.com/rtsarkov/go-wether-service/pkg/logger"
)

func (s *Service) InsertCity(cityName string) (*cityModel.City, error) {
	city, err := s.repository.Get(cityName)
	logger.Log.Debug("Insert city", cityName)
	if err != nil {
		if errors.Is(err, cityModel.ErrCityNotFound) {
			geoRes, err := s.client.GetCoords(cityName)
			if err != nil {
				return nil, err
			}
			newCity := &cityModel.City{
				Name:      cityName,
				Latitude:  geoRes.Latitude,
				Longitude: geoRes.Longitude,
			}
			if err := s.repository.Create(newCity); err != nil {
				return nil, err
			}
			if s.cache != nil {
				cache := &cityCache.City{
					Name:      newCity.Name,
					Latitude:  newCity.Latitude,
					Longitude: newCity.Longitude,
				}
				if err := s.cache.Set(cityName, cache); err != nil {
					return nil, err
				}
			}
			return newCity, nil
		}
		return nil, err
	}
	if s.cache != nil {
		cache := &cityCache.City{
			Name:      cityName,
			Latitude:  city.Latitude,
			Longitude: city.Longitude,
		}
		if err := s.cache.Set(cityName, cache); err != nil {
			return nil, err
		}
	}
	return city, nil
}
