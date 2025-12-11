package service

import (
	"context"
	"testing"

	mockCityRepo "github.com/rtsarkov/go-wether-service/internal/city/repository/mocks"
	"github.com/rtsarkov/go-wether-service/internal/client/http/geocoding"
	"github.com/rtsarkov/go-wether-service/pkg/logger"
	"github.com/stretchr/testify/suite"
)

type ServiceSuite struct {
	suite.Suite
	ctx      context.Context
	service  *Service
	repoCity *mockCityRepo.MockRepository
	client   geocoding.Client
}

func (s *ServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.client = geocoding.NewClientStub()
	s.repoCity = mockCityRepo.NewMockRepository(s.T())
	s.service = NewService(s.repoCity, nil, s.client)
}

func (s *ServiceSuite) TearDownTest() {
}

func TestServiceCity(t *testing.T) {
	logger.InitDiscardLogger()
	suite.Run(t, new(ServiceSuite))
}
