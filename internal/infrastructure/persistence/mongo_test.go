package persistence_test

import (
	"context"
	"errors"
	"log"
	"os"
	"testing"
	"time"

	"vectorako-svc-comments/internal/domain/helpers"
	"vectorako-svc-comments/internal/domain/models"
	"vectorako-svc-comments/internal/domain/types"
	"vectorako-svc-comments/internal/infrastructure/persistence"
	"vectorako-svc-comments/internal/tests"
)

func TestPersistenceCRUD(t *testing.T) {
	databaseDSN := os.Getenv("DATABASE_DSN")
	if databaseDSN == "" {
		log.Fatal("DATABASE_DSN is required for tests")
	}
	databaseName := os.Getenv("DATABASE_NAME")
	if databaseName == "" {
		log.Fatal("DATABASE_NAME is required for tests")
	}
	databaseCollection := os.Getenv("DATABASE_COLLECTION")
	if databaseCollection == "" {
		log.Fatal("DATABASE_COLLECTION is required for tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo, err := persistence.NewMongoRepository(ctx, persistence.Config{
		URI:        databaseDSN,
		Database:   databaseName,
		Collection: databaseCollection,
		Timeout:    5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewPersistence failed: %v", err)
	}
	defer func() {
		_ = repo.Close(context.Background())
	}()

	rawID, err := helpers.GenerateUUID()
	if err != nil {
		t.Fatalf("GenerateUUID failed: %v", err)
	}
	if !helpers.IsValidUUID(rawID) {
		t.Fatalf("generated UUID is not v4 valid: %s", rawID)
	}

	validID, err := types.NewIdFromString(rawID)
	if err != nil {
		t.Fatalf("NewIdFromString failed: %v", err)
	}

	now := time.Now().UTC().Truncate(time.Millisecond)
	comment, errs := models.NewComment(
		rawID,
		"como-funciona-el-pre-commit",
		"Ejecuta gitleaks, snyk y gosec",
		"appsec,golang,git",
		now,
		now,
	)
	if len(errs) > 0 {
		t.Fatalf("NewComment failed: %v", errs)
	}

	// Limpieza garantizada aunque falle alguna aserción
	t.Cleanup(func() {
		_ = repo.Delete(validID)
	})

	// 1. Create
	if err := repo.Create(comment); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// 2. Get
	got, err := repo.Get(validID)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.Id != comment.Id || got.Resource != comment.Resource || got.Description != comment.Description || got.Tags != comment.Tags {
		t.Fatalf("unexpected Get result: got %+v, want %+v", got, comment)
	}

	// 3. List
	list, err := repo.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	found := false
	for _, item := range list {
		if item.Id == comment.Id {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("created comment %s not found in List()", comment.Id)
	}

	// 4. Update
	updatedAt := now.Add(time.Second)
	updatedComment, errs := models.NewComment(
		rawID,
		tests.ValidResource+"-updated",
		tests.ValidDescription+" updated",
		tests.ValidTags,
		now,
		updatedAt,
	)
	if len(errs) > 0 {
		t.Fatalf("NewComment update failed: %v", errs)
	}
	if err := repo.Update(updatedComment); err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	gotAfterUpdate, err := repo.Get(validID)
	if err != nil {
		t.Fatalf("Get after Update failed: %v", err)
	}
	if gotAfterUpdate.Description != updatedComment.Description || gotAfterUpdate.Tags != updatedComment.Tags {
		t.Fatalf("unexpected Update result: got %+v, want %+v", gotAfterUpdate, updatedComment)
	}

	// 5. Delete
	if err := repo.Delete(validID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// 6. Confirmar borrado
	if _, err := repo.Get(validID); !errors.Is(err, persistence.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after Delete, got %v", err)
	}
}
