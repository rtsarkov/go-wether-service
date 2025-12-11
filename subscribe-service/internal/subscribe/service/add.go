package service

import (
	"github.com/rtsarkov/weather-subscribe/internal/subscribe/dto"
	"github.com/rtsarkov/weather-subscribe/internal/subscribe/model"
)

func (s *Service) Add(dto *dto.Input) error {
	model := model.FromDTOToModel(dto)
	return s.Repository.Add(model)
}
