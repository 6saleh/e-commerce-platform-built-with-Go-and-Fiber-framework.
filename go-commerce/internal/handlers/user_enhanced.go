package handlers

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"go-commerce/internal/models"
)

type UserEnhancedHandler struct {
	store *session.Store
}

func NewUserEnhancedHandler(store *session.Store) *UserEnhancedHandler {
	return &UserEnhancedHandler{
		store: store,
	}
}

// GetUserProfile retrieves user profile
func (ueh *UserEnhancedHandler) GetUserProfile(c *fiber.Ctx) error {
	sess, err := ueh.store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	userID, ok := sess.Get("userID").(int)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
	}

	db := c.Locals("db").(models.Database)

	profile, err := models.GetUserProfile(models.GetSQLDB(db), userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if profile == nil {
		return c.JSON(fiber.Map{"profile": nil})
	}

	return c.JSON(fiber.Map{"profile": profile})
}

// UpdateUserProfile updates user profile
func (ueh *UserEnhancedHandler) UpdateUserProfile(c *fiber.Ctx) error {
	sess, err := ueh.store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	userID, ok := sess.Get("userID").(int)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
	}

	var profile models.UserProfile
	if err := c.BodyParser(&profile); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	profile.UserID = userID

	db := c.Locals("db").(models.Database)

	// Check if profile exists
	existingProfile, err := models.GetUserProfile(models.GetSQLDB(db), userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if existingProfile == nil {
		// Create new profile
		_, err = models.CreateUserProfile(models.GetSQLDB(db), profile)
	} else {
		// Update existing profile
		err = models.UpdateUserProfile(models.GetSQLDB(db), profile)
	}

	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Profile updated successfully",
	})
}

// GetUserAddresses retrieves user addresses
func (ueh *UserEnhancedHandler) GetUserAddresses(c *fiber.Ctx) error {
	sess, err := ueh.store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	userID, ok := sess.Get("userID").(int)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
	}

	db := c.Locals("db").(models.Database)

	addresses, err := models.GetUserAddresses(models.GetSQLDB(db), userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{"addresses": addresses})
}

// CreateUserAddress creates a new user address
func (ueh *UserEnhancedHandler) CreateUserAddress(c *fiber.Ctx) error {
	sess, err := ueh.store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	userID, ok := sess.Get("userID").(int)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
	}

	var address models.UserAddress
	if err := c.BodyParser(&address); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	address.UserID = userID

	db := c.Locals("db").(models.Database)

	_, err = models.CreateUserAddress(models.GetSQLDB(db), address)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Address created successfully",
	})
}

// UpdateUserAddress updates a user address
func (ueh *UserEnhancedHandler) UpdateUserAddress(c *fiber.Ctx) error {
	sess, err := ueh.store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	userID, ok := sess.Get("userID").(int)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
	}

	addressID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid address ID")
	}

	var address models.UserAddress
	if err := c.BodyParser(&address); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	address.ID = addressID
	address.UserID = userID

	db := c.Locals("db").(models.Database)

	err = models.UpdateUserAddress(models.GetSQLDB(db), address)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Address updated successfully",
	})
}

// DeleteUserAddress deletes a user address
func (ueh *UserEnhancedHandler) DeleteUserAddress(c *fiber.Ctx) error {
	sess, err := ueh.store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	userID, ok := sess.Get("userID").(int)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
	}

	addressID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid address ID")
	}

	db := c.Locals("db").(models.Database)

	err = models.DeleteUserAddress(models.GetSQLDB(db), addressID, userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Address deleted successfully",
	})
}

// GetUserPreferences retrieves user preferences
func (ueh *UserEnhancedHandler) GetUserPreferences(c *fiber.Ctx) error {
	sess, err := ueh.store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	userID, ok := sess.Get("userID").(int)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
	}

	db := c.Locals("db").(models.Database)

	prefs, err := models.GetUserPreferences(models.GetSQLDB(db), userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if prefs == nil {
		// Create default preferences
		defaultPrefs := models.UserPreferences{
			UserID:          userID,
			Currency:        "USD",
			Language:        "en",
			Newsletter:      false,
			MarketingEmails: false,
		}
		prefs, err = models.CreateUserPreferences(models.GetSQLDB(db), defaultPrefs)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
	}

	return c.JSON(fiber.Map{"preferences": prefs})
}

// UpdateUserPreferences updates user preferences
func (ueh *UserEnhancedHandler) UpdateUserPreferences(c *fiber.Ctx) error {
	sess, err := ueh.store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	userID, ok := sess.Get("userID").(int)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
	}

	var prefs models.UserPreferences
	if err := c.BodyParser(&prefs); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	prefs.UserID = userID

	db := c.Locals("db").(models.Database)

	// Check if preferences exist
	existingPrefs, err := models.GetUserPreferences(models.GetSQLDB(db), userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if existingPrefs == nil {
		// Create new preferences
		_, err = models.CreateUserPreferences(models.GetSQLDB(db), prefs)
	} else {
		// Update existing preferences
		err = models.UpdateUserPreferences(models.GetSQLDB(db), prefs)
	}

	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Preferences updated successfully",
	})
}