package types_test

import (
	"testing"
	"vectorako-svc-comments/internal/domain/types"

	"github.com/stretchr/testify/assert"
)

func TestResource_ItShouldCreateAResourceOnValidValues(t *testing.T) {
	value := "faq"

	sut, err := types.NewResource(value)

	assert.Nil(t, err)
	assert.IsType(t, types.Resource{}, sut)
}

func TestResource_ItShouldResultAnErrorOnInvalidValue(t *testing.T) {
	value := "123invalid"

	sut, err := types.NewResource(value)

	assert.Empty(t, sut)
	assert.ErrorIs(t, types.ErrInvalidResource, err)
}
