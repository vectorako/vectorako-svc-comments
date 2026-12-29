package application_test

import (
	"testing"
	"vectorako-svc-comments/internal/application"
	"vectorako-svc-comments/internal/domain/types"
	"vectorako-svc-comments/internal/tests"

	"github.com/stretchr/testify/assert"
)

var createRepository = tests.NewMockSpyRepository()
var createLogger = tests.NewStubLogger()

func TestCreate_ItShouldCreateAResourceOnValidValues(t *testing.T) {

	sut := application.NewCreateService(&createRepository, createLogger)
	err := sut.Do(tests.ValidId, tests.ValidResource, tests.ValidDescription, tests.ValidTags)

	assert.Nil(t, err)
	assert.True(t, createRepository.CreateHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidId(t *testing.T) {
	sut := application.NewCreateService(&createRepository, createLogger)
	err := sut.Do(tests.NotValidId, tests.ValidResource, tests.ValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidId.Error())
	assert.False(t, createRepository.CreateHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidResource(t *testing.T) {
	sut := application.NewCreateService(&createRepository, createLogger)
	err := sut.Do(tests.ValidId, tests.NotValidResource, tests.ValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidResource.Error())
	assert.False(t, createRepository.CreateHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidDescription(t *testing.T) {
	sut := application.NewCreateService(&createRepository, createLogger)
	err := sut.Do(tests.ValidId, tests.ValidResource, tests.NotValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidDescription.Error())
	assert.False(t, createRepository.CreateHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidTags(t *testing.T) {
	sut := application.NewCreateService(&createRepository, createLogger)
	err := sut.Do(tests.ValidId, tests.ValidResource, tests.ValidDescription, tests.NotValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidTags.Error())
	assert.False(t, createRepository.CreateHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidValues(t *testing.T) {
	sut := application.NewCreateService(&createRepository, createLogger)
	err := sut.Do(tests.ValidId, tests.ValidResource, tests.NotValidDescription, tests.NotValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidTags.Error())
	assert.ErrorContains(t, err, types.ErrInvalidDescription.Error())
	assert.False(t, createRepository.CreateHaveBeenCalled())
}
