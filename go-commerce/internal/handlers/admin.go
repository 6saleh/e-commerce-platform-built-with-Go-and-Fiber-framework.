package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"go-commerce/internal/config"
	"go-commerce/internal/models"
)

// AdminHandler handles admin-related HTTP requests
type AdminHandler struct {
	db     models.Database
	config *config.Config
}

// NewAdminHandler creates a new admin handler
func NewAdminHandler(db models.Database, cfg *config.Config) *AdminHandler {
	return &AdminHandler{db: db, config: cfg}
}

// Dashboard returns admin dashboard data
func (h *AdminHandler) Dashboard(c *fiber.Ctx) error {
	// Get statistics
	var stats struct {
		TotalProducts   int     `json:"totalProducts"`
		TotalOrders     int     `json:"totalOrders"`
		TotalUsers      int     `json:"totalUsers"`
		TotalRevenue    float64 `json:"totalRevenue"`
		PendingOrders   int     `json:"pendingOrders"`
		LowStockProducts int    `json:"lowStockProducts"`
	}

	// Count products
	err := h.db.QueryRow("SELECT COUNT(*) FROM products WHERE is_active = 1").Scan(&stats.TotalProducts)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to count products")
	}

	// Count orders
	err = h.db.QueryRow("SELECT COUNT(*) FROM orders").Scan(&stats.TotalOrders)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to count orders")
	}

	// Count users
	err = h.db.QueryRow("SELECT COUNT(*) FROM users WHERE is_active = 1").Scan(&stats.TotalUsers)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to count users")
	}

	// Calculate total revenue
	err = h.db.QueryRow("SELECT COALESCE(SUM(total_amount), 0) FROM orders WHERE payment_status = 'paid'").Scan(&stats.TotalRevenue)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to calculate revenue")
	}

	// Count pending orders
	err = h.db.QueryRow("SELECT COUNT(*) FROM orders WHERE status = 'pending'").Scan(&stats.PendingOrders)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to count pending orders")
	}

	// Count low stock products (less than 10)
	err = h.db.QueryRow("SELECT COUNT(*) FROM products WHERE stock_quantity < 10 AND is_active = 1").Scan(&stats.LowStockProducts)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to count low stock products")
	}

	return c.JSON(stats)
}

// GetProducts retrieves all products for admin
func (h *AdminHandler) GetProducts(c *fiber.Ctx) error {
	query := `
		SELECT p.id, p.name, p.description, p.price, p.image_url, p.category_id, 
		       p.stock_quantity, p.is_active, p.created_at, p.updated_at,
		       c.name as category_name
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		ORDER BY p.created_at DESC
	`

	rows, err := h.db.Query(query)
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

	return c.JSON(products)
}

// CreateProduct creates a new product
func (h *AdminHandler) CreateProduct(c *fiber.Ctx) error {
	var req models.CreateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	// Validate required fields
	if req.Name == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Product name is required")
	}
	if req.Price <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "Price must be greater than 0")
	}
	if req.CategoryID <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "Category ID is required")
	}

	// Check if category exists
	var categoryExists bool
	err := h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM categories WHERE id = ?)", req.CategoryID).Scan(&categoryExists)
	if err != nil || !categoryExists {
		return fiber.NewError(fiber.StatusBadRequest, "Category not found")
	}

	// Insert product
	query := `
		INSERT INTO products (name, description, price, image_url, category_id, stock_quantity)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	result, err := h.db.Exec(query, req.Name, req.Description, req.Price, req.ImageURL, req.CategoryID, req.StockQuantity)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to create product")
	}

	productID, err := result.LastInsertId()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get product ID")
	}

	// Return created product
	product := models.Product{
		ID:            int(productID),
		Name:          req.Name,
		Description:   req.Description,
		Price:         req.Price,
		ImageURL:      req.ImageURL,
		CategoryID:    req.CategoryID,
		StockQuantity: req.StockQuantity,
		IsActive:      true,
	}

	return c.Status(fiber.StatusCreated).JSON(product)
}

// UpdateProduct updates an existing product
func (h *AdminHandler) UpdateProduct(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
	}

	var req models.UpdateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	// Build update query dynamically
	setParts := []string{}
	args := []interface{}{}

	if req.Name != nil {
		setParts = append(setParts, "name = ?")
		args = append(args, *req.Name)
	}
	if req.Description != nil {
		setParts = append(setParts, "description = ?")
		args = append(args, *req.Description)
	}
	if req.Price != nil {
		setParts = append(setParts, "price = ?")
		args = append(args, *req.Price)
	}
	if req.ImageURL != nil {
		setParts = append(setParts, "image_url = ?")
		args = append(args, *req.ImageURL)
	}
	if req.CategoryID != nil {
		setParts = append(setParts, "category_id = ?")
		args = append(args, *req.CategoryID)
	}
	if req.StockQuantity != nil {
		setParts = append(setParts, "stock_quantity = ?")
		args = append(args, *req.StockQuantity)
	}
	if req.IsActive != nil {
		setParts = append(setParts, "is_active = ?")
		args = append(args, *req.IsActive)
	}

	if len(setParts) == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "No fields to update")
	}

	setParts = append(setParts, "updated_at = CURRENT_TIMESTAMP")
	args = append(args, id)

	query := "UPDATE products SET " + strings.Join(setParts, ", ") + " WHERE id = ?"
	result, err := h.db.Exec(query, args...)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to update product")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to check affected rows")
	}

	if rowsAffected == 0 {
		return fiber.NewError(fiber.StatusNotFound, "Product not found")
	}

	return c.JSON(fiber.Map{"message": "Product updated successfully"})
}

// DeleteProduct deletes a product (soft delete)
func (h *AdminHandler) DeleteProduct(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
	}

	result, err := h.db.Exec("UPDATE products SET is_active = 0 WHERE id = ?", id)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to delete product")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to check affected rows")
	}

	if rowsAffected == 0 {
		return fiber.NewError(fiber.StatusNotFound, "Product not found")
	}

	return c.JSON(fiber.Map{"message": "Product deleted successfully"})
}

// GetOrders retrieves all orders for admin
func (h *AdminHandler) GetOrders(c *fiber.Ctx) error {
	query := `
		SELECT o.id, o.user_id, o.status, o.total_amount, o.shipping_address, 
		       o.billing_address, o.payment_method, o.payment_status, o.created_at, o.updated_at,
		       u.username, u.email, u.first_name, u.last_name
		FROM orders o
		JOIN users u ON o.user_id = u.id
		ORDER BY o.created_at DESC
	`

	rows, err := h.db.Query(query)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch orders")
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var order models.Order
		var username, email, firstName, lastName string
		err := rows.Scan(
			&order.ID, &order.UserID, &order.Status, &order.TotalAmount, &order.ShippingAddress,
			&order.BillingAddress, &order.PaymentMethod, &order.PaymentStatus,
			&order.CreatedAt, &order.UpdatedAt, &username, &email, &firstName, &lastName,
		)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to scan order")
		}

		order.User = &models.User{
			ID:        order.UserID,
			Username:  username,
			Email:     email,
			FirstName: firstName,
			LastName:  lastName,
		}

		orders = append(orders, order)
	}

	return c.JSON(orders)
}

// UpdateOrder updates an order status
func (h *AdminHandler) UpdateOrder(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid order ID")
	}

	var req models.UpdateOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	// Build update query
	setParts := []string{}
	args := []interface{}{}

	if req.Status != nil {
		setParts = append(setParts, "status = ?")
		args = append(args, string(*req.Status))
	}
	if req.PaymentStatus != nil {
		setParts = append(setParts, "payment_status = ?")
		args = append(args, string(*req.PaymentStatus))
	}

	if len(setParts) == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "No fields to update")
	}

	setParts = append(setParts, "updated_at = CURRENT_TIMESTAMP")
	args = append(args, id)

	query := "UPDATE orders SET " + strings.Join(setParts, ", ") + " WHERE id = ?"
	result, err := h.db.Exec(query, args...)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to update order")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to check affected rows")
	}

	if rowsAffected == 0 {
		return fiber.NewError(fiber.StatusNotFound, "Order not found")
	}

	return c.JSON(fiber.Map{"message": "Order updated successfully"})
}

// GetUsers retrieves all users for admin
func (h *AdminHandler) GetUsers(c *fiber.Ctx) error {
	query := `
		SELECT id, username, email, first_name, last_name, is_admin, is_active, created_at
		FROM users
		ORDER BY created_at DESC
	`

	rows, err := h.db.Query(query)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch users")
	}
	defer rows.Close()

	var users []models.UserResponse
	for rows.Next() {
		var user models.UserResponse
		err := rows.Scan(
			&user.ID, &user.Username, &user.Email, &user.FirstName, &user.LastName,
			&user.IsAdmin, &user.IsActive, &user.CreatedAt,
		)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to scan user")
		}
		users = append(users, user)
	}

	return c.JSON(users)
}