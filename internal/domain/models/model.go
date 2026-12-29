package models

import (
	"time"
	"vectorako-svc-comments/internal/domain/types"
)

type Comment struct {
	Id          string
	Slug        string
	Description string
	Tags        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewComment(id, slug, description, tags string, createdAt, updatedAt time.Time) (Comment, []error) {
	var errs []error = []error{}

	validId, err := types.NewIdFromString(id)
	if err != nil {
		errs = append(errs, err)
	}

	validSlug, err := types.NewSlug(slug)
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
		Slug:        validSlug.Value(),
		Description: validDescription.Value(),
		Tags:        validTags.Value(),
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}, nil
}
