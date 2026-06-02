package middleware

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func RequestLogger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		latency := time.Since(start)

		status := c.Response().StatusCode()
		log.Printf(`{"level":"info","event":"http_request","method":"%s","path":"%s","status":%d,"ip":"%s","latency_ms":%d}`,
			c.Method(), c.Path(), status, c.IP(), latency.Milliseconds())

		return err
	}
}

func LoginLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:                    5,
		Expiration:             1 * time.Minute,
		SkipSuccessfulRequests: false,
	})
}
