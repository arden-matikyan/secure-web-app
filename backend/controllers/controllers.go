package controllers

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"legday/backend/models"
	"legday/backend/services"

	"legday/backend/middleware"

	"github.com/gofiber/fiber/v2"
)

// SuggestionInput represents the structure for a user exercise suggestion.
type SuggestionInput struct {
	Suggestion string `json:"suggestion"`
}

// Auth request payloads
type RegisterInput struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ResetRequestInput struct {
	Email string `json:"email"`
}

type ResetPasswordInput struct {
	Token       string `json:"token"`
	NewPassword string `json:"newPassword"`
}

// Controller aggregates all service dependencies for the app’s API endpoints.
type Controller struct {
	ExerciseService *services.ExerciseService
	WorkoutService  *services.WorkoutService
	SessionService  *services.SessionService
	AuthService     *services.AuthService
	AuthMiddleware  *middleware.AuthMiddleware
}

// RegisterRoutes defines all API routes and maps them to their respective handlers.
func (ctl *Controller) RegisterRoutes(app *fiber.App) {
	app.Get("/api/health", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })

	// Auth
	app.Post("/api/register", ctl.RegisterUser)
	app.Post("/api/login", middleware.RateLimitLogin(), ctl.LoginUser)
	app.Post("/api/logout", ctl.LogoutUser)
	app.Get("/api/me", ctl.AuthMiddleware.RequireAuth, ctl.Me)
	app.Post("/api/password/request-reset", ctl.RequestReset)
	app.Post("/api/password/reset", ctl.ResetPassword)

	// Exercises
	app.Get("/api/exercises", ctl.GetExercises)
	app.Post("/api/suggestions", ctl.HandleSuggestion)

	// Workout routes add middleware
	app.Get("/api/workouts", ctl.AuthMiddleware.RequireAuth, ctl.GetWorkouts)
	app.Get("/api/workouts/:id", ctl.AuthMiddleware.RequireAuth, ctl.GetWorkoutByID)
	app.Post("/api/workouts", ctl.AuthMiddleware.RequireAuth, ctl.CreateWorkout)
	app.Post("/api/workouts/:id/duplicate", ctl.AuthMiddleware.RequireAuth, ctl.DuplicateWorkout)

	// Session routes (start, complete, view, modify) add middleware
	app.Get("/api/sessions", ctl.AuthMiddleware.RequireAuth, ctl.GetSessions)
	app.Get("/api/sessions/:id", ctl.AuthMiddleware.RequireAuth, ctl.GetSessionByID)
	app.Post("/api/sessions/start", ctl.AuthMiddleware.RequireAuth, ctl.StartSession)
	app.Post("/api/sessions/:id/complete", ctl.AuthMiddleware.RequireAuth, ctl.CompleteSession)
	app.Patch("/api/sessions/:id/entries/:entryId", ctl.AuthMiddleware.RequireAuth, ctl.ModifySessionEntry)
}

// user registration handler
func (ctl *Controller) RegisterUser(c *fiber.Ctx) error {
	var in RegisterInput
	if err := c.BodyParser(&in); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid input"})
	}
	u, err := ctl.AuthService.Register(in.Username, in.Email, in.Password)
	if err != nil {
		log.Printf(`{"level":"warn","event":"auth_register_failed","email":"%s","reason":"%s","ip":"%s"}`, in.Email, err.Error(), c.IP())
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	log.Printf(`{"level":"info","event":"auth_register_success","user_id":%d,"email":"%s","ip":"%s"}`, u.ID, u.Email, c.IP())
	return c.JSON(fiber.Map{"message": "registration successful, please log in"})
}

func (ctl *Controller) LoginUser(c *fiber.Ctx) error {
	var in LoginInput
	if err := c.BodyParser(&in); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid input"})
	}
	u, err := ctl.AuthService.Login(in.Email, in.Password)
	if err != nil {
		log.Printf(`{"level":"warn","event":"auth_login_failed","email":"%s","reason":"%s","ip":"%s"}`, in.Email, err.Error(), c.IP())
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}
	if err := ctl.AuthMiddleware.StartSession(c, u.ID); err != nil {
		log.Printf(`{"level":"error","event":"session_start_failed","user_id":%d,"ip":"%s"}`, u.ID, c.IP())
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to start session"})
	}
	log.Printf(`{"level":"info","event":"auth_login_success","user_id":%d,"ip":"%s"}`, u.ID, c.IP())
	return c.JSON(fiber.Map{"message": "login successful"})
}

func (ctl *Controller) LogoutUser(c *fiber.Ctx) error {
	ctl.AuthMiddleware.ClearSession(c)
	log.Printf(`{"level":"info","event":"auth_logout","ip":"%s"}`, c.IP())
	return c.JSON(fiber.Map{"message": "logged out"})
}

func (ctl *Controller) Me(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	u, err := ctl.AuthService.GetUserByID(userID)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}
	return c.JSON(fiber.Map{
		"id":       u.ID,
		"username": u.Username,
		"email":    u.Email,
	})
}

func (ctl *Controller) RequestReset(c *fiber.Ctx) error {
	var in ResetRequestInput
	if err := c.BodyParser(&in); err != nil || in.Email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid input"})
	}
	_ = ctl.AuthService.RequestPasswordReset(in.Email)
	log.Printf(`{"level":"info","event":"password_reset_requested","ip":"%s"}`, c.IP())
	return c.JSON(fiber.Map{"message": "if an account exists for that email, a reset link has been sent"})
}

func (ctl *Controller) ResetPassword(c *fiber.Ctx) error {
	var in ResetPasswordInput
	if err := c.BodyParser(&in); err != nil || in.Token == "" || in.NewPassword == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid input"})
	}
	if err := ctl.AuthService.ResetPassword(in.Token, in.NewPassword); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid or expired token"})
	}
	log.Printf(`{"level":"info","event":"password_reset_success","ip":"%s"}`, c.IP())
	return c.JSON(fiber.Map{"message": "password reset successful"})
}

// Retrieves all exercises from the database.
func (ctl *Controller) GetExercises(c *fiber.Ctx) error {
	ex, err := ctl.ExerciseService.GetAll()
	if err != nil {
		log.Printf(`{"level":"error","event":"get_exercises_failed","error":"%s"}`, err.Error())
		return c.Status(500).JSON(fiber.Map{"error": "internal error"})
	}
	return c.JSON(ex)
}

// requires authorization
// Retrieves all workout templates.
func (ctl *Controller) GetWorkouts(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	list, err := ctl.WorkoutService.GetAll(userID)
	if err != nil {
		log.Printf(`{"level":"error","event":"get_workouts_failed","user_id":%d,"error":"%s"}`, userID, err.Error())
		return c.Status(500).JSON(fiber.Map{"error": "internal error"})
	}
	return c.JSON(list)
}

// requires authorization
// Retrieves a single workout by ID.
func (ctl *Controller) GetWorkoutByID(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	id, _ := strconv.Atoi(c.Params("id"))
	w, err := ctl.WorkoutService.GetByID(userID, uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(w)
}

// CreateWorkoutInput defines input structure for creating new workouts.
type CreateWorkoutInput struct {
	Name      string                   `json:"name"`
	Exercises []models.WorkoutExercise `json:"exercises"`
}

// requires authorization
// Creates a new workout template and validates its exercises.
func (ctl *Controller) CreateWorkout(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	var in CreateWorkoutInput
	if err := c.BodyParser(&in); err != nil {
		log.Printf(`{"level":"warn","event":"workout_create_invalid_input","user_id":%d}`, userID)
		return c.Status(400).JSON(fiber.Map{"error": "invalid input"})
	}
	if in.Name == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Workout name required"})
	}
	w := &models.WorkoutTemplate{
		UserID:    userID,
		Name:      in.Name,
		CreatedAt: time.Now(),
		Exercises: []models.WorkoutExercise{},
	}
	for _, we := range in.Exercises {
		if we.Sets < 0 || we.Weight < 0 {
			return c.Status(400).JSON(fiber.Map{"error": "negative values not allowed"})
		}
		w.Exercises = append(w.Exercises, models.WorkoutExercise{
			ExerciseID: we.ExerciseID,
			Sets:       we.Sets,
			Reps:       we.Reps,
			Weight:     we.Weight,
			RestTime:   we.RestTime,
		})
	}
	if err := ctl.WorkoutService.Create(userID, w); err != nil {
		log.Printf(`{"level":"error","event":"workout_create_failed","user_id":%d,"error":"%s"}`, userID, err.Error())
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	log.Printf(`{"level":"info","event":"workout_created","user_id":%d,"workout_id":%d}`, userID, w.ID)
	return c.JSON(w)
}

// requires authorization
// Duplicates an existing workout.
func (ctl *Controller) DuplicateWorkout(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	id, _ := strconv.Atoi(c.Params("id"))
	w, err := ctl.WorkoutService.Duplicate(userID, uint(id))
	if err != nil {
		log.Printf(`{"level":"error","event":"workout_duplicate_failed","user_id":%d,"error":"%s"}`, userID, err.Error())
		return c.Status(500).JSON(fiber.Map{"error": "internal error"})
	}
	log.Printf(`{"level":"info","event":"workout_duplicated","user_id":%d,"workout_id":%d}`, userID, w.ID)
	return c.JSON(w)
}

// requires authorization
// Retrieves all workout sessions, optionally filtered by date range (?from, ?to).
func (ctl *Controller) GetSessions(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	var fromPtr, toPtr *time.Time
	from := c.Query("from")
	to := c.Query("to")

	// Parse optional date filters
	if from != "" {
		if t, err := time.Parse("2006-01-02", from); err == nil {
			fromPtr = &t
		} else {
			return c.Status(400).JSON(fiber.Map{"error": "invalid from date"})
		}
	}
	if to != "" {
		if t, err := time.Parse("2006-01-02", to); err == nil {
			next := t.Add(24 * time.Hour)
			toPtr = &next
		} else {
			return c.Status(400).JSON(fiber.Map{"error": "invalid to date"})
		}
	}

	list, err := ctl.SessionService.GetAll(userID, fromPtr, toPtr)
	if err != nil {
		log.Printf(`{"level":"error","event":"get_sessions_failed","user_id":%d,"error":"%s"}`, userID, err.Error())
		return c.Status(500).JSON(fiber.Map{"error": "internal error"})
	}
	return c.JSON(list)
}

// requires authorization
// Retrieves a specific session by ID.
func (ctl *Controller) GetSessionByID(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	id, _ := strconv.Atoi(c.Params("id"))
	s, err := ctl.SessionService.GetByID(userID, uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(s)
}

// Defines input for starting a new session.
type StartSessionInput struct {
	WorkoutTemplateID uint `json:"workoutTemplateID"`
}

// requires authorization
// Starts a new workout session.
func (ctl *Controller) StartSession(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	var in StartSessionInput
	if err := c.BodyParser(&in); err != nil || in.WorkoutTemplateID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "invalid input"})
	}
	s, err := ctl.SessionService.Start(userID, in.WorkoutTemplateID)
	if err != nil {
		log.Printf(`{"level":"error","event":"session_start_failed","user_id":%d,"error":"%s"}`, userID, err.Error())
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	log.Printf(`{"level":"info","event":"session_started","user_id":%d,"session_id":%d}`, userID, s.ID)
	return c.JSON(s)
}

// requires authorization
// Marks a workout session as complete.
func (ctl *Controller) CompleteSession(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	id, _ := strconv.Atoi(c.Params("id"))
	s, err := ctl.SessionService.Complete(userID, uint(id))
	if err != nil {
		log.Printf(`{"level":"error","event":"session_complete_failed","user_id":%d,"error":"%s"}`, userID, err.Error())
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	log.Printf(`{"level":"info","event":"session_completed","user_id":%d,"session_id":%d}`, userID, s.ID)
	return c.JSON(s)
}

// ModifyEntryInput defines input for updating notes or marking exercises complete.
type ModifyEntryInput struct {
	Notes     *string  `json:"notes"`
	Reps      *string  `json:"reps"`
	Weight    *float64 `json:"weight"`
	Completed *bool    `json:"completed"`
}

// Allows partial modification of a session entry.
func (ctl *Controller) ModifySessionEntry(c *fiber.Ctx) error {
	entryID, _ := strconv.Atoi(c.Params("entryId"))
	var in ModifyEntryInput
	if err := c.BodyParser(&in); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid input"})
	}
	updated, err := ctl.SessionService.ModifyEntry(uint(entryID), in.Notes, in.Reps, in.Weight, in.Completed)
	if err != nil {
		log.Printf(`{"level":"error","event":"session_entry_update_failed","error":"%s"}`, err.Error())
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(updated)
}

// add encoding, length limit security measures
// Handles POST /api/suggestions - logs user-submitted suggestions to a file.
func (c *Controller) HandleSuggestion(ctx *fiber.Ctx) error {

	var input SuggestionInput
	if err := json.Unmarshal(ctx.Body(), &input); err != nil {
		log.Printf(`{"level":"warn","event":"suggestion_invalid_json","ip":"%s"}`, ctx.IP())
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	raw := strings.TrimSpace(input.Suggestion)
	if raw == "" {
		log.Printf(`{"level":"warn","event":"suggestion_empty","ip":"%s"}`, ctx.IP())
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Suggestion required"})
	}

	// Basic length limit
	const maxSuggestionLen = 2000
	if len(raw) > maxSuggestionLen {
		log.Printf(`{"level":"warn","event":"suggestion_too_long","ip":"%s","len":%d}`, ctx.IP(), len(raw))
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Suggestion too long"})
	}

	// Encode to base64 to avoid log injection / control-character issues
	enc := base64.StdEncoding.EncodeToString([]byte(raw))

	// Append to suggestions.log
	f, err := os.OpenFile("suggestions.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf(`{"level":"error","event":"suggestion_log_open_failed","error":"%s"}`, err.Error())
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to open log"})
	}
	defer f.Close()

	// log entry
	entry := time.Now().Format("2006-01-02 15:04:05") + " - " + enc + "\n"
	if _, err := f.WriteString(entry); err != nil {
		log.Printf(`{"level":"error","event":"suggestion_log_write_failed","error":"%s"}`, err.Error())
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to write log"})
	}

	log.Printf(`{"level":"info","event":"suggestion_saved","ip":"%s"}`, ctx.IP())
	return ctx.JSON(fiber.Map{"message": "Suggestion saved"})
}
