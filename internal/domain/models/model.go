package models

import (
	"time"
	"vectorako-svc-comments/internal/domain/types"
)

type Comment struct {
	Id          string
	Resource    string
	Description string
	Tags        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewComment(id, resource, description, tags string, createdAt, updatedAt time.Time) (Comment, []error) {
	var errs []error = []error{}

	validId, err := types.NewIdFromString(id)
	if err != nil {
		errs = append(errs, err)
	}

	validResource, err := types.NewResource(resource)
	if err != nil {
		errs = append(errs, err)
	}

	validDescription, err := types.NewDescription(description)
	if err != nil {
		errs = append(errs, err)
	}

	validTags, err := types.NewTags(tags)
	if err != nil {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return Comment{}, errs
	}

	return Comment{
		Id:          validId.Value(),
		Resource:    validResource.Value(),
		Description: validDescription.Value(),
		Tags:        validTags.Value(),
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}, nil
}
