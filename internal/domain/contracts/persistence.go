package contracts

import (
	"vectorako-svc-comments/internal/domain/models"
	"vectorako-svc-comments/internal/domain/types"
)

type Persistence interface {
	Create(model models.Comment) error
	Update(model models.Comment) error
	Delete(id types.Id) error
	Get(id types.Id) (models.Comment, error)
	List() ([]models.Comment, error)
}
