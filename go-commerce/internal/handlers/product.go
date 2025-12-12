package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"go-commerce/internal/middleware"
	"go-commerce/internal/models"
)

// ProductHandler handles product-related HTTP requests
type ProductHandler struct {
	db models.Database
}

// NewProductHandler creates a new product handler
func NewProductHandler(db models.Database) *ProductHandler {
	return &ProductHandler{db: db}
}

// GetProducts retrieves all products with optional filtering
func (h *ProductHandler) GetProducts(c *fiber.Ctx) error {
	searchTerm := c.Query("search")
	categoryID := c.Query("category")
	page := c.Query("page", "1")
	limit := c.Query("limit", "12")

	// Parse pagination parameters
	pageNum, err := strconv.Atoi(page)
	if err != nil || pageNum < 1 {
		pageNum = 1
	}
	limitNum, err := strconv.Atoi(limit)
	if err != nil || limitNum < 1 || limitNum > 100 {
		limitNum = 12
	}

	offset := (pageNum - 1) * limitNum

	// Build query
	query := `
		SELECT p.id, p.name, p.description, p.price, p.image_url, p.category_id, 
		       p.stock_quantity, p.is_active, p.created_at, p.updated_at,
		       c.name as category_name
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.is_active = 1
	`
	var args []interface{}
	var whereClauses []string

	if searchTerm != "" {
		whereClauses = append(whereClauses, "(p.name LIKE ? OR p.description LIKE ?)")
		args = append(args, "%"+searchTerm+"%", "%"+searchTerm+"%")
	}

	if categoryID != "" {
		whereClauses = append(whereClauses, "p.category_id = ?")
		args = append(args, categoryID)
	}

	if len(whereClauses) > 0 {
		query += " AND " + strings.Join(whereClauses, " AND ")
	}

	query += " ORDER BY p.created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limitNum, offset)

	rows, err := h.db.Query(query, args...)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch products")
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		var categoryName string
		err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.CategoryID,
			&p.StockQuantity, &p.IsActive, &p.CreatedAt, &p.UpdatedAt, &categoryName,
		)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to scan product")
		}

		if categoryName != "" {
			p.Category = &models.Category{
				ID:   p.CategoryID,
				Name: categoryName,
			}
		}
		products = append(products, p)
	}

	// Get total count for pagination
	countQuery := "SELECT COUNT(*) FROM products p WHERE p.is_active = 1"
	countArgs := args[:len(args)-2] // Remove limit and offset
	if len(countArgs) > 0 {
		countQuery += " AND " + strings.Join(whereClauses, " AND ")
	}

	var total int
	err = h.db.QueryRow(countQuery, countArgs...).Scan(&total)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to count products")
	}

	return c.JSON(fiber.Map{
		"products": products,
		"pagination": fiber.Map{
			"page":       pageNum,
			"limit":      limitNum,
			"total":      total,
			"totalPages": (total + limitNum - 1) / limitNum,
		},
	})
}

// GetProduct retrieves a single product by ID
func (h *ProductHandler) GetProduct(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
	}

	query := `
		SELECT p.id, p.name, p.description, p.price, p.image_url, p.category_id, 
		       p.stock_quantity, p.is_active, p.created_at, p.updated_at,
		       c.name as category_name
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.id = ? AND p.is_active = 1
	`

	var p models.Product
	var categoryName string
	err = h.db.QueryRow(query, id).Scan(
		&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.CategoryID,
		&p.StockQuantity, &p.IsActive, &p.CreatedAt, &p.UpdatedAt, &categoryName,
	)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Product not found")
	}

	if categoryName != "" {
		p.Category = &models.Category{
			ID:   p.CategoryID,
			Name: categoryName,
		}
	}

	return c.JSON(p)
}

// GetCategories retrieves all categories
func (h *ProductHandler) GetCategories(c *fiber.Ctx) error {
	rows, err := h.db.Query("SELECT id, name, description, image_url FROM categories ORDER BY name")
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch categories")
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.ImageURL)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to scan category")
		}
		categories = append(categories, c)
	}

	return c.JSON(categories)
}

// GetReviews retrieves reviews for a product
func (h *ProductHandler) GetReviews(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
	}

	query := `
		SELECT r.id, r.user_id, r.rating, r.comment, r.created_at,
		       u.username, u.first_name, u.last_name
		FROM reviews r
		JOIN users u ON r.user_id = u.id
		WHERE r.product_id = ?
		ORDER BY r.created_at DESC
	`

	rows, err := h.db.Query(query, id)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch reviews")
	}
	defer rows.Close()

	var reviews []models.Review
	for rows.Next() {
		var r models.Review
		var username, firstName, lastName string
		err := rows.Scan(&r.ID, &r.UserID, &r.Rating, &r.Comment, &r.CreatedAt, &username, &firstName, &lastName)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to scan review")
		}

		r.ProductID = id
		r.User = &models.User{
			ID:        r.UserID,
			Username:  username,
			FirstName: firstName,
			LastName:  lastName,
		}
		reviews = append(reviews, r)
	}

	return c.JSON(reviews)
}

// CreateReview creates a new review for a product
func (h *ProductHandler) CreateReview(c *fiber.Ctx) error {
	productID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
	}

	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return err
	}

	var req models.CreateReviewRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	// Validate rating
	if req.Rating < 1 || req.Rating > 5 {
		return fiber.NewError(fiber.StatusBadRequest, "Rating must be between 1 and 5")
	}

	// Check if user already reviewed this product
	var existingReview int
	err = h.db.QueryRow("SELECT id FROM reviews WHERE product_id = ? AND user_id = ?", productID, userID).Scan(&existingReview)
	if err == nil {
		return fiber.NewError(fiber.StatusConflict, "You have already reviewed this product")
	}

	// Insert review
	query := `INSERT INTO reviews (product_id, user_id, rating, comment) VALUES (?, ?, ?, ?)`
	result, err := h.db.Exec(query, productID, userID, req.Rating, req.Comment)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to create review")
	}

	reviewID, err := result.LastInsertId()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get review ID")
	}

	review := models.Review{
		ID:        int(reviewID),
		ProductID: productID,
		UserID:    userID,
		Rating:    req.Rating,
		Comment:   req.Comment,
	}

	return c.Status(fiber.StatusCreated).JSON(review)
}