package application_test

import (
	"testing"
	"vectorako-svc-comments/internal/application"
	"vectorako-svc-comments/internal/domain/types"
	"vectorako-svc-comments/internal/tests"

	"github.com/stretchr/testify/assert"
)

var updateRepository = tests.NewMockSpyRepository()
var updateLogger = tests.NewStubLogger()

func TestUpdate_ItShouldUpdateAResourceOnValidValues(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository, updateLogger)
	err := sut.Do(tests.ValidId, tests.ValidResource, tests.ValidDescription, tests.ValidTags)

	assert.Nil(t, err)
	assert.True(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidId(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository, updateLogger)
	err := sut.Do(tests.NotValidId, tests.ValidResource, tests.ValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidId.Error())
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidResource(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository, updateLogger)
	err := sut.Do(tests.ValidId, tests.NotValidResource, tests.ValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidResource.Error())
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidDescription(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository, updateLogger)
	err := sut.Do(tests.ValidId, tests.ValidResource, tests.NotValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidDescription.Error())
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidTags(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository, updateLogger)
	err := sut.Do(tests.ValidId, tests.ValidResource, tests.ValidDescription, tests.NotValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidTags.Error())
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidValues(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository, updateLogger)
	err := sut.Do(tests.ValidId, tests.ValidResource, tests.NotValidDescription, tests.NotValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidTags.Error())
	assert.ErrorContains(t, err, types.ErrInvalidDescription.Error())
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}
