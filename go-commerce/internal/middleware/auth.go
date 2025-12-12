package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/gofiber/storage/sqlite3"
)

var store *session.Store

// InitSessionStore initializes the session store
func InitSessionStore(dbPath string) {
	store = session.New(session.Config{
		Storage: sqlite3.New(sqlite3.Config{
			Database: "./database/sessions.db",
			Table:    "sessions",
		}),
		Expiration: 24 * time.Hour, // 24 hours
	})
}

// AuthRequired middleware checks if user is authenticated
func AuthRequired(c *fiber.Ctx) error {
	if store == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Session store not initialized",
		})
	}

	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get session",
		})
	}

	userID := sess.Get("userID")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Authentication required",
		})
	}

	// Store user ID in context for use in handlers
	c.Locals("userID", userID)
	return c.Next()
}

// AdminAuthRequired middleware checks if user is authenticated and is admin
func AdminAuthRequired(c *fiber.Ctx) error {
	if store == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Session store not initialized",
		})
	}

	sess, err := store.Get(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get session",
		})
	}

	userID := sess.Get("userID")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Authentication required",
		})
	}

	isAdmin := sess.Get("isAdmin")
	if isAdmin == nil || !isAdmin.(bool) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Admin access required",
		})
	}

	// Store user ID in context for use in handlers
	c.Locals("userID", userID)
	return c.Next()
}

// GetUserIDFromContext extracts user ID from context
func GetUserIDFromContext(c *fiber.Ctx) (int, error) {
	userID, ok := c.Locals("userID").(int)
	if !ok {
		return 0, fiber.NewError(fiber.StatusInternalServerError, "User ID not found in context")
	}
	return userID, nil
}

// GetSessionStore returns the session store
func GetSessionStore() *session.Store {
	return store
}