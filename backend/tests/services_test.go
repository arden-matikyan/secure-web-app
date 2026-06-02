package tests

import (
	"testing"

	"legday/backend/models"
	"legday/backend/repositories"
	"legday/backend/services"
)

func TestRegisterValidationUsernameTooShort(t *testing.T) {
	db := setupTestDB()
	repo := &repositories.UserRepository{DB: db}
	svc := &services.AuthService{Users: repo}

	_, err := svc.Register("ab", "x@test.com", "password123")
	if err == nil {
		t.Fatal("expected username <3 error")
	}
}

func TestRegisterValidationPasswordTooShort(t *testing.T) {
	db := setupTestDB()
	repo := &repositories.UserRepository{DB: db}
	svc := &services.AuthService{Users: repo}

	_, err := svc.Register("validname", "x@test.com", "short")
	if err == nil {
		t.Fatal("expected password <8 error")
	}
}

func TestWorkoutServiceValidation(t *testing.T) {
	db := setupTestDB()
	wRepo := &repositories.WorkoutRepository{DB: db}
	svc := &services.WorkoutService{Repo: wRepo}

	valid := &models.WorkoutTemplate{
		Name: "Good",
		Exercises: []models.WorkoutExercise{{
			ExerciseID: 1,
			Sets:       3,
			Reps:       "8-10",
			Weight:     20,
			RestTime:   60,
		}},
	}

	// valid baseline
	if err := svc.Create(1, valid); err != nil {
		t.Fatalf("expected valid workout, got error: %v", err)
	}

	// negative sets
	badSets := *valid
	badSets.Exercises = []models.WorkoutExercise{{
		ExerciseID: 1, Sets: -1, Reps: "8-10", Weight: 20, RestTime: 60,
	}}
	if err := svc.Create(1, &badSets); err == nil {
		t.Fatal("expected error for negative sets")
	}

	// non-whole weight
	badWeight := *valid
	badWeight.Exercises = []models.WorkoutExercise{{
		ExerciseID: 1, Sets: 3, Reps: "8-10", Weight: 20.5, RestTime: 60,
	}}
	if err := svc.Create(1, &badWeight); err == nil {
		t.Fatal("expected error for non-whole weight")
	}

	// invalid reps format
	badReps := *valid
	badReps.Exercises = []models.WorkoutExercise{{
		ExerciseID: 1, Sets: 3, Reps: "ten-twelve", Weight: 20, RestTime: 60,
	}}
	if err := svc.Create(1, &badReps); err == nil {
		t.Fatal("expected error for invalid reps")
	}
}
