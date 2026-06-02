package middleware

import (
	"errors"
	"log"
	"time"

	"legday/backend/repositories"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
)

type AuthMiddleware struct {
	Store *session.Store
	Users *repositories.UserRepository
}

// get current user ID from session
func (m *AuthMiddleware) CurrentUserID(c *fiber.Ctx) (uint, error) {
	sess, err := m.Store.Get(c)

	if err != nil {
		return 0, errors.New("unauthorized")
	}

	val := sess.Get("userID")
	if val == nil {
		return 0, errors.New("unauthorized")
	}

	var id uint
	switch v := val.(type) {
	case uint:
		id = v
	case int:
		id = uint(v)
	case int64:
		id = uint(v)
	case string:
		return 0, errors.New("unauthorized")
	default:
		return 0, errors.New("unauthorized")
	}

	// Refresh userID in context
	c.Locals("userID", id)
	return id, nil
}

// Middleware to require authentication
func (m *AuthMiddleware) RequireAuth(c *fiber.Ctx) error {
	id, err := m.CurrentUserID(c)
	if err != nil || id == 0 {
		log.Printf(`{"level":"warn","event":"unauthorized_access","ip":"%s","path":"%s"}`,
			c.IP(), c.Path())
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}
	return c.Next()
}

// creates a new session for the given user ID
func (m *AuthMiddleware) StartSession(c *fiber.Ctx, userID uint) error {
	sess, err := m.Store.Get(c)
	if err != nil {
		return err
	}
	sess.Set("userID", userID)
	sess.Set("createdAt", time.Now().UTC().Format(time.RFC3339))
	if err := sess.Save(); err != nil {
		return err
	}
	return nil
}

// Logout clears the session
func (m *AuthMiddleware) ClearSession(c *fiber.Ctx) {
	sess, err := m.Store.Get(c)
	if err == nil {
		_ = sess.Destroy()
	}
}
