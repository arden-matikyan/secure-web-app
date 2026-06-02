package middleware

import (
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

const (
	MaxIPPerMinute   = 10
	MaxUserPerMinute = 10
	MaxGlobalPerSec  = 50
)

// Simple counter with expiration
type counter struct {
	Count int
	Exp   time.Time
}

var (
	ipCounts    = make(map[string]*counter)
	userCounts  = make(map[uint]*counter)
	globalCount counter
	mu          sync.Mutex
)

// throttles login attempts based on:
func RateLimitLogin() fiber.Handler {
	return func(c *fiber.Ctx) error {
		mu.Lock()
		defer mu.Unlock()

		now := time.Now()

		// global rate limit
		if now.After(globalCount.Exp) {
			globalCount = counter{Count: 0, Exp: now.Add(time.Second)}
		}
		globalCount.Count++
		if globalCount.Count > MaxGlobalPerSec {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "system busy, try again",
			})
		}

		// IP rate limit
		ip := c.IP()
		entry := ipCounts[ip]
		if entry == nil || now.After(entry.Exp) {
			entry = &counter{Count: 0, Exp: now.Add(time.Minute)}
			ipCounts[ip] = entry
		}
		entry.Count++
		if entry.Count > MaxIPPerMinute {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "too many requests from this IP",
			})
		}

		// user rate limit (x2)
		var in struct{ Email string }
		_ = c.BodyParser(&in)

		if in.Email != "" {

			// only works on exusting users (email)
			idVal := c.Locals("userID")
			if idVal != nil {
				userID := idVal.(uint)
				ue := userCounts[userID]
				if ue == nil || now.After(ue.Exp) {
					ue = &counter{Count: 0, Exp: now.Add(time.Minute)}
					userCounts[userID] = ue
				}
				ue.Count++
				if ue.Count > MaxUserPerMinute {
					return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
						"error": "too many attempts for this user",
					})
				}
			}
		}

		return c.Next()
	}
}
