package models_test

import (
	"testing"
	"time"
	"vectorako-svc-comments/internal/domain/models"
	"vectorako-svc-comments/internal/tests"

	"github.com/stretchr/testify/assert"
)

func TestModel_ItShouldCreateAResourceOnValidValues(t *testing.T) {
	currentTime := time.Now()

	sut, errs := models.NewComment(tests.ValidId, tests.ValidResource, tests.ValidDescription, tests.ValidTags, currentTime, currentTime)

	assert.Nil(t, errs)
	assert.IsType(t, models.Comment{}, sut)
	assert.Equal(t, tests.ValidId, sut.Id)
	assert.Equal(t, tests.ValidDescription, sut.Description)
	assert.Equal(t, tests.ValidResource, sut.Resource)
	assert.Equal(t, tests.ValidTags, sut.Tags)
	assert.Equal(t, currentTime, sut.CreatedAt)
	assert.Equal(t, currentTime, sut.UpdatedAt)
}
