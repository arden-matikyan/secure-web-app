package repositories

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"legday/backend/models"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// ---------------- Users ----------------

type UserRepository struct{ DB *gorm.DB }

func (r *UserRepository) Create(user *models.User) error {
	return r.DB.Create(user).Error
}

func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	var u models.User
	if err := r.DB.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) GetByID(id uint) (*models.User, error) {
	var u models.User
	if err := r.DB.First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) Save(user *models.User) error {
	return r.DB.Save(user).Error
}

// ---------------- Exercises ----------------

// Handles database operations related to exercises.
type ExerciseRepository struct{ DB *gorm.DB }

func (r *ExerciseRepository) GetAll() ([]models.Exercise, error) {
	var exercises []models.Exercise
	if err := r.DB.Order("name asc").Find(&exercises).Error; err != nil {
		return nil, err
	}
	return exercises, nil
}

// ---------------- Workouts ----------------

// Manages CRUD operations for workout templates.
type WorkoutRepository struct{ DB *gorm.DB }

// Create workout owned by user.
func (r *WorkoutRepository) Create(userID uint, workout *models.WorkoutTemplate) error {
	workout.UserID = userID
	return r.DB.Create(workout).Error
}

// Get all workouts owned by user.
func (r *WorkoutRepository) GetAll(userID uint) ([]models.WorkoutTemplate, error) {
	var list []models.WorkoutTemplate
	if err := r.DB.
		Preload("Exercises.Exercise").
		Where("user_id = ?", userID).
		Order("created_at desc").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// Get workout by id ensuring ownership.
func (r *WorkoutRepository) GetByID(userID, id uint) (*models.WorkoutTemplate, error) {
	var wt models.WorkoutTemplate
	if err := r.DB.
		Preload("Exercises.Exercise").
		Where("id = ? AND user_id = ?", id, userID).
		First(&wt).Error; err != nil {
		return nil, err
	}
	return &wt, nil
}

// Creates a copy of an existing workout template for the same owner.
func (r *WorkoutRepository) Duplicate(userID, id uint) (*models.WorkoutTemplate, error) {
	src, err := r.GetByID(userID, id)
	if err != nil {
		return nil, err
	}
	cp := models.WorkoutTemplate{
		UserID: userID,
		Name:   src.Name + " (Copy)",
	}
	for _, we := range src.Exercises {
		cp.Exercises = append(cp.Exercises, models.WorkoutExercise{
			ExerciseID: we.ExerciseID,
			Sets:       we.Sets,
			Reps:       we.Reps,
			Weight:     we.Weight,
			RestTime:   we.RestTime,
		})
	}
	if err := r.DB.Create(&cp).Error; err != nil {
		return nil, err
	}
	return &cp, nil
}

// ---------------- Sessions ----------------

// Manages workout session persistence and queries.
type SessionRepository struct{ DB *gorm.DB }

// Ensures only one active in-progress session at a time per user.
func (r *SessionRepository) Create(sess *models.WorkoutSession) error {
	var count int64
	r.DB.Model(&models.WorkoutSession{}).
		Where("status = ? AND user_id = ?", "in_progress", sess.UserID).
		Count(&count)
	if count > 0 {
		return errors.New("another session in progress for this user")
	}
	return r.DB.Create(sess).Error
}

// Retrieves all sessions within an optional date range for a user.
func (r *SessionRepository) GetAll(userID uint, from, to *time.Time) ([]models.WorkoutSession, error) {
	var list []models.WorkoutSession
	q := r.DB.Preload("WorkoutTemplate").
		Where("user_id = ?", userID).
		Order("started_at desc")
	if from != nil {
		q = q.Where("started_at >= ?", *from)
	}
	if to != nil {
		q = q.Where("started_at < ?", *to)
	}
	if err := q.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// Retrieves session with exercises, ownership enforced.
func (r *SessionRepository) GetByID(userID, id uint) (*models.WorkoutSession, error) {
	var s models.WorkoutSession
	if err := r.DB.
		Preload("Entries.Exercise").
		Preload("WorkoutTemplate").
		Where("id = ? AND user_id = ?", id, userID).
		First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SessionRepository) Save(s *models.WorkoutSession) error {
	return r.DB.Save(s).Error
}

func (r *SessionRepository) SaveEntry(e *models.SessionExercise) error {
	return r.DB.Save(e).Error
}

// Retrieves a single session entry.
func (r *SessionRepository) GetEntryByID(id uint) (*models.SessionExercise, error) {
	var e models.SessionExercise
	if err := r.DB.Preload("Exercise").First(&e, id).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

// creartes a secure random token and its bcrypt hash
func GenerateResetToken() (string, string, error) {

	bytes := make([]byte, 32) // 256-bit
	if _, err := rand.Read(bytes); err != nil {
		return "", "", err
	}
	token := hex.EncodeToString(bytes)

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(token), bcrypt.DefaultCost)
	if err != nil {
		return "", "", err
	}

	return token, string(hashBytes), nil
}

type PasswordResetRepository struct {
	DB *gorm.DB
}

// Create a new reset token for a user
func (r *PasswordResetRepository) Create(userID uint, tokenHash string, expiresAt time.Time) error {
	entry := models.PasswordResetToken{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	}
	return r.DB.Create(&entry).Error
}

func (r *PasswordResetRepository) ResetPassword(tokenPlain string, newPassword string, users *UserRepository) error {
	var entry models.PasswordResetToken

	// Load tokens that are valid
	err := r.DB.Where("used_at IS NULL AND expires_at > ?", time.Now()).
		Find(&entry).Error
	if err != nil {
		return errors.New("invalid or expired token")
	}

	// Compare token
	if bcrypt.CompareHashAndPassword([]byte(entry.TokenHash), []byte(tokenPlain)) != nil {
		return errors.New("invalid or expired token")
	}

	// Load user
	user, err := users.GetByID(entry.UserID)
	if err != nil {
		return errors.New("user not found")
	}

	// Hash new password
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash password")
	}
	user.PasswordHash = string(hash)

	// Mark token as used
	now := time.Now()
	entry.UsedAt = &now

	// Save changes
	if err := r.DB.Save(user).Error; err != nil {
		return err
	}
	return r.DB.Save(&entry).Error
}
