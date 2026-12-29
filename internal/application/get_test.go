package application_test

import (
	"testing"
	"vectorako-svc-comments/internal/application"
	"vectorako-svc-comments/internal/domain/models"
	"vectorako-svc-comments/internal/domain/types"
	"vectorako-svc-comments/internal/tests"

	"github.com/stretchr/testify/assert"
)

var getRepository = tests.NewMockSpyRepository()
var getLogger = tests.NewStubLogger()

func TestGet_ItShouldCreateAResourceOnValidValues(t *testing.T) {
	sut := application.NewGetService(&getRepository, getLogger)
	model, err := sut.Do(tests.ValidId)

	assert.Nil(t, err)
	assert.IsType(t, models.Comment{}, model)
	assert.True(t, getRepository.GetHaveBeenCalled())
}

func TestGet_ItShouldResultAnErrorOnInvalidId(t *testing.T) {
	sut := application.NewGetService(&getRepository, getLogger)
	model, err := sut.Do(tests.NotValidId)

	assert.Empty(t, model)
	assert.ErrorContains(t, err, types.ErrInvalidId.Error())
	assert.False(t, getRepository.GetHaveBeenCalled())
}
