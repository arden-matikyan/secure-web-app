package models

import "time"

// app user object
type User struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	Username     string     `gorm:"unique;not null;size:50" json:"username"`
	Email        string     `gorm:"unique;not null;size:255" json:"email"`
	PasswordHash string     `gorm:"not null" json:"-"`
	FailedLogins int        `json:"-"`
	LockedUntil  *time.Time `json:"-"`
	CreatedAt    time.Time  `json:"createdAt"`
}

// password reset token
type PasswordResetToken struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"index"`
	TokenHash string    `gorm:"not null"`
	ExpiresAt time.Time `gorm:"index"`
	UsedAt    *time.Time
	User      User
}

// exercise object
type Exercise struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	Name         string `gorm:"unique;not null" json:"name"`
	MuscleGroup  string `json:"muscleGroup"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
}

// workout template object - owned by user
type WorkoutTemplate struct {
	ID        uint              `gorm:"primaryKey" json:"id"`
	UserID    uint              `gorm:"index" json:"userID"`
	Name      string            `gorm:"not null;size:50" json:"name"`
	CreatedAt time.Time         `json:"createdAt"`
	Exercises []WorkoutExercise `json:"exercises"`
}

// workout and esercise junction table
type WorkoutExercise struct {
	ID                uint     `gorm:"primaryKey" json:"id"`
	WorkoutTemplateID uint     `json:"workoutTemplateID"`
	ExerciseID        uint     `json:"exerciseID"`
	Sets              int      `json:"sets"`
	Reps              string   `json:"reps"`
	Weight            float64  `json:"weight"`
	RestTime          int      `json:"restTime"`
	Exercise          Exercise `json:"exercise"`
}

// workout session object - owned by a user
type WorkoutSession struct {
	ID                uint              `gorm:"primaryKey" json:"id"`
	UserID            uint              `gorm:"index" json:"userID"`
	WorkoutTemplateID uint              `json:"workoutTemplateID"`
	StartedAt         time.Time         `json:"startedAt"`
	CompletedAt       *time.Time        `json:"completedAt"`
	DurationMinutes   int               `json:"durationMinutes"`
	Status            string            `json:"status"`
	Entries           []SessionExercise `json:"entries"`
	WorkoutTemplate   WorkoutTemplate   `json:"workoutTemplate"`
}

// single ecercise entry in a workout session
type SessionExercise struct {
	ID                uint       `gorm:"primaryKey" json:"id"`
	WorkoutSessionID  uint       `json:"workoutSessionID"`
	WorkoutExerciseID uint       `json:"workoutExerciseID"`
	ExerciseID        uint       `json:"exerciseID"`
	Sets              int        `json:"sets"`
	Reps              string     `json:"reps"`
	Weight            float64    `json:"weight"`
	Notes             string     `json:"notes"`
	Completed         bool       `json:"completed"`
	CompletedAt       *time.Time `json:"completedAt"`
	Exercise          Exercise   `json:"exercise"`
}
