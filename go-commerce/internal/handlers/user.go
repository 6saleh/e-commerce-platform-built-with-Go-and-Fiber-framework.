package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"

	"go-commerce/internal/config"
	"go-commerce/internal/middleware"
	"go-commerce/internal/models"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	db     models.Database
	config *config.Config
}

// NewUserHandler creates a new user handler
func NewUserHandler(db models.Database, cfg *config.Config) *UserHandler {
	return &UserHandler{db: db, config: cfg}
}

// Register creates a new user account
func (h *UserHandler) Register(c *fiber.Ctx) error {
	var req models.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	// Validate required fields
	if req.Username == "" || req.Email == "" || req.Password == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Username, email, and password are required")
	}

	if len(req.Password) < 6 {
		return fiber.NewError(fiber.StatusBadRequest, "Password must be at least 6 characters")
	}

	// Check if username already exists
	var existingUser int
	err := h.db.QueryRow("SELECT id FROM users WHERE username = ?", req.Username).Scan(&existingUser)
	if err == nil {
		return fiber.NewError(fiber.StatusConflict, "Username already exists")
	}

	// Check if email already exists
	err = h.db.QueryRow("SELECT id FROM users WHERE email = ?", req.Email).Scan(&existingUser)
	if err == nil {
		return fiber.NewError(fiber.StatusConflict, "Email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to hash password")
	}

	// Insert user
	query := `INSERT INTO users (username, email, password, first_name, last_name) VALUES (?, ?, ?, ?, ?)`
	result, err := h.db.Exec(query, req.Username, req.Email, string(hashedPassword), req.FirstName, req.LastName)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to create user")
	}

	userID, err := result.LastInsertId()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get user ID")
	}

	// Return user data (without password)
	user := models.UserResponse{
		ID:        int(userID),
		Username:  req.Username,
		Email:     req.Email,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		IsAdmin:   false,
		IsActive:  true,
		CreatedAt: time.Now(),
	}

	return c.Status(fiber.StatusCreated).JSON(user)
}

// Login authenticates a user and creates a session
func (h *UserHandler) Login(c *fiber.Ctx) error {
	var req models.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if req.Username == "" || req.Password == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Username and password are required")
	}

	// Get user from database
	var user models.User
	query := `SELECT id, username, email, password, first_name, last_name, is_admin, is_active FROM users WHERE username = ?`
	err := h.db.QueryRow(query, req.Username).Scan(
		&user.ID, &user.Username, &user.Email, &user.Password, &user.FirstName, &user.LastName, &user.IsAdmin, &user.IsActive,
	)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Invalid credentials")
	}

	// Check if user is active
	if !user.IsActive {
		return fiber.NewError(fiber.StatusUnauthorized, "Account is deactivated")
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Invalid credentials")
	}

	// Create session
	store := middleware.GetSessionStore()
	sess, err := store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to create session")
	}

	sess.Set("userID", user.ID)
	sess.Set("isAdmin", user.IsAdmin)
	if err := sess.Save(); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to save session")
	}

	// Return user data (without password)
	userResponse := models.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		IsAdmin:   user.IsAdmin,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt,
	}

	return c.JSON(fiber.Map{
		"message": "Login successful",
		"user":    userResponse,
	})
}

// Logout destroys the user session
func (h *UserHandler) Logout(c *fiber.Ctx) error {
	store := middleware.GetSessionStore()
	sess, err := store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}

	if err := sess.Destroy(); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to destroy session")
	}

	return c.JSON(fiber.Map{"message": "Logout successful"})
}

// Me returns the current user's information
func (h *UserHandler) Me(c *fiber.Ctx) error {
	store := middleware.GetSessionStore()
	sess, err := store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}

	userID, ok := sess.Get("userID").(int)
	if !ok {
		return c.JSON(fiber.Map{"loggedIn": false})
	}

	// Get user data
	var user models.User
	query := `SELECT id, username, email, first_name, last_name, is_admin, is_active, created_at FROM users WHERE id = ?`
	err = h.db.QueryRow(query, userID).Scan(
		&user.ID, &user.Username, &user.Email, &user.FirstName, &user.LastName, &user.IsAdmin, &user.IsActive, &user.CreatedAt,
	)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get user data")
	}

	userResponse := models.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		IsAdmin:   user.IsAdmin,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt,
	}

	return c.JSON(fiber.Map{
		"loggedIn": true,
		"user":     userResponse,
	})
}