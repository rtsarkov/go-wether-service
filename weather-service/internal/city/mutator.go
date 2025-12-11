package city

import "github.com/rtsarkov/go-wether-service/internal/city/cache"

func MutateCacheToModel(cache *cache.City) *City {
	return &City{
		Name:      cache.Name,
		Latitude:  cache.Latitude,
		Longitude: cache.Longitude,
	}
}

func MutateModelToCache(model *City) *cache.City {
	return &cache.City{
		Name:      model.Name,
		Latitude:  model.Latitude,
		Longitude: model.Longitude,
	}
}
