package services

import (
	"errors"
	"fmt"
	"math/rand"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"

	"legday/backend/models"
	"legday/backend/repositories"

	"golang.org/x/crypto/bcrypt"
)

//  Auth and Users added

type AuthService struct {
	Users      *repositories.UserRepository
	ResetToken *repositories.PasswordResetRepository
}

// register a new user with bcrypt password hashing
func (s *AuthService) Register(username, email, password string) (*models.User, error) {
	username = strings.TrimSpace(username)
	email = strings.TrimSpace(strings.ToLower(email))
	if len(username) < 3 {
		return nil, errors.New("username must be at least 3 characters")
	}
	if len(password) < 8 {
		return nil, errors.New("password must be at least 8 characters")
	}
	if email == "" {
		return nil, errors.New("email required")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	u := &models.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		CreatedAt:    time.Now(),
	}
	if err := s.Users.Create(u); err != nil {
		return nil, err
	}
	return u, nil
}

// login authenticates a user and returns their record
func (s *AuthService) Login(email, password string) (*models.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	u, err := s.Users.GetByEmail(email)
	if err != nil {
		// always delay and behave generically to avoid user enumeration
		delay := 150 + rand.Intn(100)
		time.Sleep(time.Duration(delay) * time.Millisecond)
		return nil, errors.New("invalid email or password")
	}

	// locked account check
	now := time.Now()
	if u.LockedUntil != nil && now.Before(*u.LockedUntil) {
		return nil, errors.New("account temporarily locked due to failed logins")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		u.FailedLogins++
		if u.FailedLogins >= 5 {
			lock := now.Add(15 * time.Minute)
			u.LockedUntil = &lock
		}
		_ = s.Users.Save(u)
		return nil, errors.New("invalid email or password")
	}

	u.FailedLogins = 0
	u.LockedUntil = nil
	_ = s.Users.Save(u)

	return u, nil
}

func (s *AuthService) GetUserByID(id uint) (*models.User, error) {
	return s.Users.GetByID(id)
}

// Password reset repository + logic (minimal implementation)
type PasswordResetRepository struct {
	DB *repositories.PasswordResetRepository
}

// RequestPasswordReset creates a time-bound token and emails it.
func (s *AuthService) RequestPasswordReset(email string) error {
	email = strings.TrimSpace(strings.ToLower(email))
	user, err := s.Users.GetByEmail(email)
	if err != nil {
		// always behave generically
		return nil
	}

	token, tokenHash, err := repositories.GenerateResetToken()
	if err != nil {
		return nil
	}
	if err := s.ResetToken.Create(user.ID, tokenHash, time.Now().Add(30*time.Minute)); err != nil {
		return nil
	}

	// send reset email using Gmail SMTP
	host := os.Getenv("SMTP_HOST")
	port := os.Getenv("SMTP_PORT")
	userName := os.Getenv("SMTP_USER")
	pass := os.Getenv("SMTP_PASS")
	from := os.Getenv("SMTP_FROM")

	if host == "" || port == "" || userName == "" || pass == "" || from == "" {
		fmt.Println("password reset email not sent: SMTP env not configured")
		return nil
	}

	addr := host + ":" + port
	auth := smtp.PlainAuth("", userName, pass, host)

	resetURL := os.Getenv("APP_BASE_URL") + "/reset.html?token=" + token
	body := "To reset your password, visit: " + resetURL + "\nIf you didn't request this, ignore this email."
	msg := []byte("To: " + user.Email + "\r\n" +
		"Subject: Password Reset\r\n\r\n" + body)

	_ = smtp.SendMail(addr, auth, from, []string{user.Email}, msg)
	return nil
}

// ResetPassword verifies token and updates password.
func (s *AuthService) ResetPassword(token, newPassword string) error {
	if len(newPassword) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	return s.ResetToken.ResetPassword(token, newPassword, s.Users)
}

// exercise retrieval
type ExerciseService struct {
	Repo *repositories.ExerciseRepository
}

func (s *ExerciseService) GetAll() ([]models.Exercise, error) { return s.Repo.GetAll() }

// manage workout templates
type WorkoutService struct {
	Repo *repositories.WorkoutRepository
}

func isNonNegativeInt(n int) bool  { return n >= 0 }
func isWholeNumber(f float64) bool { return f == float64(int(f)) && f >= 0 }

// validates reps as either a single integer or valid range
func validateReps(reps string) error {
	if strings.TrimSpace(reps) == "" {
		return errors.New("repetitions required")
	}
	parts := strings.Split(reps, "-")
	if len(parts) > 2 {
		return errors.New("invalid repetition format (use e.g. 8 or 8-10)")
	}
	for _, part := range parts {
		numStr := strings.TrimSpace(part)
		n, err := strconv.Atoi(numStr)
		if err != nil || n < 0 {
			return errors.New("repetitions must be non-negative integers or a valid range (e.g. 8-10)")
		}
	}
	return nil
}

// Creates a new workout template for a user with validation.
func (s *WorkoutService) Create(userID uint, w *models.WorkoutTemplate) error {
	if len(strings.TrimSpace(w.Name)) == 0 {
		return errors.New("Workout name required")
	}
	for _, we := range w.Exercises {
		if !isNonNegativeInt(we.Sets) {
			return errors.New("sets must be a non-negative integer")
		}
		if !isWholeNumber(we.Weight) {
			return errors.New("weight must be a non-negative integer")
		}
		if !isNonNegativeInt(we.RestTime) {
			return errors.New("rest time must be a non-negative integer")
		}
		if err := validateReps(we.Reps); err != nil {
			return err
		}
	}
	return s.Repo.Create(userID, w)
}

func (s *WorkoutService) GetAll(userID uint) ([]models.WorkoutTemplate, error) {
	return s.Repo.GetAll(userID)
}
func (s *WorkoutService) GetByID(userID, id uint) (*models.WorkoutTemplate, error) {
	return s.Repo.GetByID(userID, id)
}
func (s *WorkoutService) Duplicate(userID, id uint) (*models.WorkoutTemplate, error) {
	return s.Repo.Duplicate(userID, id)
}

// session management
type SessionService struct {
	Repo  *repositories.SessionRepository
	WRepo *repositories.WorkoutRepository
}

// Starts a new workout session based on a template for a user.
func (s *SessionService) Start(userID, workoutTemplateID uint) (*models.WorkoutSession, error) {
	wt, err := s.WRepo.GetByID(userID, workoutTemplateID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	sess := &models.WorkoutSession{
		UserID:            userID,
		WorkoutTemplateID: workoutTemplateID,
		StartedAt:         now,
		Status:            "in_progress",
	}
	for _, we := range wt.Exercises {
		sess.Entries = append(sess.Entries, models.SessionExercise{
			WorkoutExerciseID: we.ID,
			ExerciseID:        we.ExerciseID,
			Sets:              we.Sets,
			Reps:              we.Reps,
			Weight:            we.Weight,
			Notes:             "",
			Completed:         false,
		})
	}
	if err := s.Repo.Create(sess); err != nil {
		return nil, err
	}
	return sess, nil
}

// Updates fields (notes, reps, weight, completion) for a session entry.
func (s *SessionService) ModifyEntry(entryID uint, notes *string, reps *string, weight *float64, completed *bool) (*models.SessionExercise, error) {
	entry, err := s.Repo.GetEntryByID(entryID)
	if err != nil {
		return nil, err
	}
	if notes != nil {
		entry.Notes = *notes
	}
	if reps != nil {
		if err := validateReps(*reps); err != nil {
			return nil, err
		}
		entry.Reps = *reps
	}
	if weight != nil {
		if !isWholeNumber(*weight) {
			return nil, errors.New("weight must be a non-negative integer")
		}
		entry.Weight = *weight
	}
	if completed != nil {
		entry.Completed = *completed
		if *completed {
			now := time.Now()
			entry.CompletedAt = &now
		} else {
			entry.CompletedAt = nil
		}
	}
	if err := s.Repo.SaveEntry(entry); err != nil {
		return nil, err
	}
	return entry, nil
}

func (s *SessionService) Complete(userID, id uint) (*models.WorkoutSession, error) {
	orig, err := s.Repo.GetByID(userID, id)
	if err != nil {
		return nil, err
	}
	if orig.Status != "in_progress" {
		return nil, errors.New("session not in progress")
	}
	now := time.Now()
	duration := now.Sub(orig.StartedAt)
	minutes := int(duration.Minutes())
	if minutes == 0 && duration.Seconds() > 0 {
		minutes = 1
	}
	orig.CompletedAt = &now
	orig.DurationMinutes = minutes
	orig.Status = "completed"
	if err := s.Repo.Save(orig); err != nil {
		return nil, err
	}
	return orig, nil
}
func (s *SessionService) GetAll(userID uint, from, to *time.Time) ([]models.WorkoutSession, error) {
	return s.Repo.GetAll(userID, from, to)
}

// Retrieves a single session by ID for a user.
func (s *SessionService) GetByID(userID, id uint) (*models.WorkoutSession, error) {
	return s.Repo.GetByID(userID, id)
}
