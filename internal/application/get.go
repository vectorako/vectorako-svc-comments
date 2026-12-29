package application

import (
	"vectorako-svc-comments/internal/domain/contracts"
	"vectorako-svc-comments/internal/domain/models"
	"vectorako-svc-comments/internal/domain/types"
)

type GetService struct {
	repository contracts.Persistence
	logger     contracts.Logger
}

func NewGetService(repository contracts.Persistence, logger contracts.Logger) GetService {
	return GetService{
		repository: repository,
		logger:     logger,
	}
}

func (s GetService) Do(id string) (models.Comment, error) {
	validId, err := types.NewIdFromString(id)
	if err != nil {
		return models.Comment{}, err
	}

	return s.repository.Get(validId)
}
