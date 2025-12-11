package service

import (
	"context"
	"testing"

	mockCityCache "github.com/rtsarkov/go-wether-service/internal/city/cache/mocks"
	mockCityRepo "github.com/rtsarkov/go-wether-service/internal/city/repository/mocks"
	"github.com/rtsarkov/go-wether-service/internal/client/http/geocoding"
	"github.com/rtsarkov/go-wether-service/pkg/logger"
	"github.com/stretchr/testify/suite"
)

type ServiceCachedSuite struct {
	suite.Suite
	ctx       context.Context
	service   *Service
	repoCity  *mockCityRepo.MockRepository
	cityCache *mockCityCache.MockCache
	client    *geocoding.ClientStub
}

func (s *ServiceCachedSuite) SetupTest() {
	s.ctx = context.Background()
	s.repoCity = mockCityRepo.NewMockRepository(s.T())
	s.client = geocoding.NewClientStub()
	s.cityCache = mockCityCache.NewMockCache(s.T())

	s.service = NewService(s.repoCity, s.cityCache, s.client)
}

func (s *ServiceCachedSuite) TearDownTest() {
}

func TestServiceCachedCity(t *testing.T) {
	logger.InitDiscardLogger()
	suite.Run(t, new(ServiceCachedSuite))
}
