package application

import (
	"vectorako-svc-comments/internal/domain/contracts"
	"vectorako-svc-comments/internal/domain/models"
)

type ListService struct {
	repository contracts.Persistence
	logger     contracts.Logger
}

func NewListService(repository contracts.Persistence, logger contracts.Logger) ListService {
	return ListService{
		repository: repository,
		logger:     logger,
	}
}

func (s ListService) Do() ([]models.Comment, error) {
	return s.repository.List()
}
