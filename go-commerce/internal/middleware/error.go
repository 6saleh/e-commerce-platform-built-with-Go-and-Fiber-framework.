package middleware

import (
	"log"

	"github.com/gofiber/fiber/v2"
)

// ErrorHandler is the global error handler
func ErrorHandler(c *fiber.Ctx, err error) error {
	// Default 500 status code
	code := fiber.StatusInternalServerError

	// Retrieve the custom status code if it's a fiber.*Error
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	// Log the error
	log.Printf("Error: %v - Path: %s - Method: %s - IP: %s", 
		err, c.Path(), c.Method(), c.IP())

	// Set Content-Type: text/plain; charset=utf-8
	c.Set(fiber.HeaderContentType, fiber.MIMETextPlainCharsetUTF8)

	// Return status code with error message
	return c.Status(code).JSON(fiber.Map{
		"error":   err.Error(),
		"code":    code,
		"path":    c.Path(),
		"method":  c.Method(),
		"timestamp": c.Context().Time().Unix(),
	})
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrors represents multiple validation errors
type ValidationErrors struct {
	Errors []ValidationError `json:"errors"`
}

// Error implements the error interface
func (ve ValidationErrors) Error() string {
	return "Validation failed"
}

// HandleValidationError handles validation errors
func HandleValidationError(c *fiber.Ctx, err error) error {
	if validationErr, ok := err.(ValidationErrors); ok {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"details": validationErr.Errors,
		})
	}
	return ErrorHandler(c, err)
}