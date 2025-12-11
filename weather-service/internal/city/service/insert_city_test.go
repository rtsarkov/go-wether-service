package service

import (
	cityModel "github.com/rtsarkov/go-wether-service/internal/city"
	cityCache "github.com/rtsarkov/go-wether-service/internal/city/cache"
)

var (
	city = &cityModel.City{
		Name:      "Test City",
		Latitude:  40.7128,
		Longitude: -74.0060,
	}
	cache = &cityCache.City{
		Name:      "Test City",
		Latitude:  40.7128,
		Longitude: -74.0060,
	}
)

func (s *ServiceCachedSuite) TestInsertCitySuccess() {
	s.repoCity.On("Get", city.Name).Return(city, nil)
	s.cityCache.On("Set", cache.Name, cache).Return(nil)
	newCity, err := s.service.InsertCity(city.Name)

	s.NoError(err)
	s.Equal(newCity.Name, city.Name)
}

func (s *ServiceSuite) TestInsertCityWithoutCacheSuccess() {
	s.repoCity.On("Get", city.Name).Return(city, nil)
	newCity, err := s.service.InsertCity(city.Name)

	s.NoError(err)
	s.Equal(newCity.Name, city.Name)
}

func (s *ServiceCachedSuite) TestInsertCitySuccessCache() {
	s.repoCity.On("Get", city.Name).Return(city, nil)
	s.cityCache.On("Set", city.Name, cache).Return(nil)

	newCity, err := s.service.InsertCity(city.Name)

	s.NoError(err)
	s.Equal(newCity.Name, cache.Name)
}

func (s *ServiceCachedSuite) TestInsertCityWithCreate() {
	city := &cityModel.City{
		Name:      "Test City",
		Latitude:  0,
		Longitude: 0,
	}
	cache := &cityCache.City{
		Name:      city.Name,
		Latitude:  city.Latitude,
		Longitude: city.Longitude,
	}
	s.repoCity.On("Get", city.Name).Return(nil, cityModel.ErrCityNotFound)
	s.cityCache.On("Set", city.Name, cache).Return(nil)
	s.repoCity.On("Create", city).Return(nil)

	newCity, err := s.service.InsertCity(city.Name)

	s.NoError(err)
	s.Equal(newCity.Name, cache.Name)
}
