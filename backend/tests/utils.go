package tests

import (
	"log"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"legday/backend/controllers"
	"legday/backend/middleware"
	"legday/backend/models"
	"legday/backend/repositories"
	"legday/backend/services"
)

// Create in-memory SQLite DB for test isolation
func setupTestDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	err = db.AutoMigrate(
		&models.User{},
		&models.PasswordResetToken{},
		&models.Exercise{},
		&models.WorkoutTemplate{},
		&models.WorkoutExercise{},
		&models.WorkoutSession{},
		&models.SessionExercise{},
	)
	if err != nil {
		log.Fatal(err)
	}

	return db
}

// Build Fiber app with routes and dependencies for testing
func setupFiberApp() *fiber.App {
	db := setupTestDB()

	userRepo := &repositories.UserRepository{DB: db}
	exRepo := &repositories.ExerciseRepository{DB: db}
	wRepo := &repositories.WorkoutRepository{DB: db}
	sRepo := &repositories.SessionRepository{DB: db}
	rpRepo := &repositories.PasswordResetRepository{DB: db}

	authSvc := &services.AuthService{Users: userRepo, ResetToken: rpRepo}
	exSvc := &services.ExerciseService{Repo: exRepo}
	wSvc := &services.WorkoutService{Repo: wRepo}
	sSvc := &services.SessionService{Repo: sRepo, WRepo: wRepo}

	app := fiber.New()

	// Add request logging middleware
	app.Use(middleware.RequestLogger())

	store := session.New()
	authMw := &middleware.AuthMiddleware{Store: store, Users: userRepo}

	ctrl := &controllers.Controller{
		ExerciseService: exSvc,
		WorkoutService:  wSvc,
		SessionService:  sSvc,
		AuthService:     authSvc,
		AuthMiddleware:  authMw,
	}

	ctrl.RegisterRoutes(app)
	return app
}

// Utility to remove files created during tests
func cleanupFile(path string) {
	_ = os.Remove(path)
}

func loginTestUser(t *testing.T, app *fiber.App) string {
	// Register
	req := httptest.NewRequest("POST", "/api/register",
		strings.NewReader(`{"username":"user123","email":"u@test.com","password":"password123"}`))
	req.Header.Set("Content-Type", "application/json")
	app.Test(req)

	// Login
	req = httptest.NewRequest("POST", "/api/login",
		strings.NewReader(`{"email":"u@test.com","password":"password123"}`))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)

	cookies := resp.Header.Values("Set-Cookie")
	if len(cookies) == 0 {
		t.Fatal("session cookie missing")
	}

	return cookies[0]
}

func TestMain(m *testing.M) {
	// Run entire test suite
	code := m.Run()

	// Cleanup files produced by suggestion tests
	cleanupFile("suggestions.log")

	os.Exit(code)
}
