package application_test

import (
	"testing"
	"vectorako-svc-comments/internal/application"
	"vectorako-svc-comments/internal/domain/models"
	"vectorako-svc-comments/internal/tests"

	"github.com/stretchr/testify/assert"
)

var listRepository = tests.NewMockSpyRepository()
var listLogger = tests.NewStubLogger()

func TestList_ItShouldCreateAResources(t *testing.T) {
	sut := application.NewListService(&listRepository, listLogger)
	model, err := sut.Do()

	assert.Nil(t, err)
	assert.IsType(t, []models.Comment{}, model)
	assert.True(t, listRepository.ListHaveBeenCalled())
}
