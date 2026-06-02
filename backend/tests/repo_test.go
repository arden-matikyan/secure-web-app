package tests

import (
	"testing"

	"legday/backend/models"
	"legday/backend/repositories"
)

func TestUserRepositoryCRUD(t *testing.T) {
	db := setupTestDB()
	repo := &repositories.UserRepository{DB: db}

	u := &models.User{
		Username:     "x",
		Email:        "x@test.com",
		PasswordHash: "hash",
	}

	if err := repo.Create(u); err != nil {
		t.Fatal(err)
	}

	loaded, err := repo.GetByEmail("x@test.com")
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Username != "x" {
		t.Fatal("username mismatch")
	}
}
