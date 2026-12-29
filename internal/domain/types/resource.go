package types

import (
	"errors"
	"strings"
)

var (
	ErrInvalidResource = errors.New("resource must be one of the supported values: faq")
	validResources     = map[string]struct{}{
		"faq": {},
	}
)

type Resource struct {
	value string
}

func NewResource(value string) (Resource, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))

	if _, ok := validResources[normalized]; !ok {
		return Resource{}, ErrInvalidResource
	}

	return Resource{value: normalized}, nil
}

func (s Resource) Value() string {
	return s.value
}
