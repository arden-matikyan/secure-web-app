package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"legday/backend/controllers"
	"legday/backend/middleware"
	"legday/backend/models"
	"legday/backend/repositories"
	"legday/backend/services"

	"github.com/gofiber/fiber/v2"
	fibersession "github.com/gofiber/fiber/v2/middleware/session"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func initDB() *gorm.DB {
	dsn := os.Getenv("DATABASE_URL")
	var db *gorm.DB
	var err error
	for i := 0; i < 20; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			fmt.Println("Database connected.")
			break
		}
		log.Println("Waiting for database...", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := db.AutoMigrate(
		&models.User{},
		&models.PasswordResetToken{},
		&models.Exercise{},
		&models.WorkoutTemplate{},
		&models.WorkoutExercise{},
		&models.WorkoutSession{},
		&models.SessionExercise{},
	); err != nil {
		log.Fatal(err)
	}

	var count int64
	db.Model(&models.Exercise{}).Count(&count)
	if count == 0 {
		thumb := "/img/placeholder.png"
		exercises := []models.Exercise{
			{Name: "Squat", MuscleGroup: "Legs", Description: "Basic compound movement.", ThumbnailURL: thumb},
			{Name: "Deadlift", MuscleGroup: "Back", Description: "Full-body pull.", ThumbnailURL: thumb},
			{Name: "Bench Press", MuscleGroup: "Chest", Description: "Compound press.", ThumbnailURL: thumb},
			{Name: "Pull-Up", MuscleGroup: "Back", Description: "Bodyweight pull.", ThumbnailURL: thumb},
			{Name: "Overhead Press", MuscleGroup: "Shoulders", Description: "Standing shoulder press.", ThumbnailURL: thumb},
			{Name: "Barbell Row", MuscleGroup: "Back", Description: "Row for lats.", ThumbnailURL: thumb},
			{Name: "Lunges", MuscleGroup: "Legs", Description: "Single-leg work.", ThumbnailURL: thumb},
			{Name: "Bicep Curl", MuscleGroup: "Arms", Description: "Isolation.", ThumbnailURL: thumb},
			{Name: "Tricep Dip", MuscleGroup: "Arms", Description: "Bodyweight triceps.", ThumbnailURL: thumb},
			{Name: "Calf Raise", MuscleGroup: "Legs", Description: "Targets calves.", ThumbnailURL: thumb},
			{Name: "Plank", MuscleGroup: "Core", Description: "Core stabilization.", ThumbnailURL: thumb},
			{Name: "Crunch", MuscleGroup: "Core", Description: "Ab flexion.", ThumbnailURL: thumb},
			{Name: "Leg Press", MuscleGroup: "Legs", Description: "Machine press.", ThumbnailURL: thumb},
			{Name: "Face Pull", MuscleGroup: "Shoulders", Description: "Rear delt.", ThumbnailURL: thumb},
			{Name: "Hip Thrust", MuscleGroup: "Glutes", Description: "Glute bridge.", ThumbnailURL: thumb},
		}
		db.Create(&exercises)
		fmt.Println("Inserted 15 default exercises.")
	}
	return db
}

func main() {
	db := initDB()

	// Repositories
	userRepo := &repositories.UserRepository{DB: db}
	exRepo := &repositories.ExerciseRepository{DB: db}
	wRepo := &repositories.WorkoutRepository{DB: db}
	sRepo := &repositories.SessionRepository{DB: db}
	resetRepo := &repositories.PasswordResetRepository{DB: db}

	// Services
	authSvc := &services.AuthService{Users: userRepo, ResetToken: resetRepo}
	exSvc := &services.ExerciseService{Repo: exRepo}
	wSvc := &services.WorkoutService{Repo: wRepo}
	sSvc := &services.SessionService{Repo: sRepo, WRepo: wRepo}

	// Fiber app and middleware
	app := fiber.New()

	// Session store: secure cookie in production
	//store := fibersession.New()

	store := fibersession.New(fibersession.Config{
		CookieHTTPOnly: true,
		CookieSecure:   true, // requires HTTPS in browser
		CookieSameSite: "Strict",
	})

	authMw := &middleware.AuthMiddleware{Store: store, Users: userRepo}

	app.Use(middleware.RequestLogger())

	// Static: serve /frontend and also /frontend/img for placeholder
	app.Static("/", "./frontend")
	app.Static("/img", "./frontend/img")

	ctrl := &controllers.Controller{
		ExerciseService: exSvc,
		WorkoutService:  wSvc,
		SessionService:  sSvc,
		AuthService:     authSvc,
		AuthMiddleware:  authMw,
	}
	ctrl.RegisterRoutes(app)

	log.Println("LegDay running on :8080")
	log.Fatal(app.Listen(":8080"))
}
