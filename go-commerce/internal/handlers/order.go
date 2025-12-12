package handlers

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"go-commerce/internal/config"
	"go-commerce/internal/middleware"
	"go-commerce/internal/models"
)

// OrderHandler handles order-related HTTP requests
type OrderHandler struct {
	db     models.Database
	config *config.Config
}

// NewOrderHandler creates a new order handler
func NewOrderHandler(db models.Database, cfg *config.Config) *OrderHandler {
	return &OrderHandler{db: db, config: cfg}
}

// CreateOrder creates a new order from a cart
func (h *OrderHandler) CreateOrder(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return err
	}

	var req models.CreateOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	// Get cart and validate it has items
	cart, err := h.getCartWithItems(req.CartID)
	if err != nil {
		return err
	}

	if len(cart.Items) == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "Cannot create order from empty cart")
	}

	// Calculate total amount
	var totalAmount float64
	for _, item := range cart.Items {
		totalAmount += item.Product.Price * float64(item.Quantity)
	}

	// Start transaction
	tx, err := h.db.Begin()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to start transaction")
	}
	defer tx.Rollback()

	// Create order
	orderQuery := `
		INSERT INTO orders (user_id, status, total_amount, shipping_address, billing_address, payment_method, payment_status)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	result, err := tx.Exec(orderQuery, userID, models.OrderStatusPending, totalAmount, req.ShippingAddress, req.BillingAddress, req.PaymentMethod, models.PaymentStatusPending)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to create order")
	}

	orderID, err := result.LastInsertId()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get order ID")
	}

	// Create order items and update stock
	for _, item := range cart.Items {
		// Insert order item
		_, err = tx.Exec(`
			INSERT INTO order_items (order_id, product_id, quantity, price)
			VALUES (?, ?, ?, ?)
		`, orderID, item.ProductID, item.Quantity, item.Product.Price)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to create order item")
		}

		// Update product stock
		_, err = tx.Exec(`
			UPDATE products 
			SET stock_quantity = stock_quantity - ?
			WHERE id = ?
		`, item.Quantity, item.ProductID)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to update product stock")
		}
	}

	// Clear cart
	_, err = tx.Exec("DELETE FROM cart_items WHERE cart_id = ?", req.CartID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to clear cart")
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to commit transaction")
	}

	// Return created order
	order := models.Order{
		ID:              int(orderID),
		UserID:          userID,
		Status:          models.OrderStatusPending,
		TotalAmount:     totalAmount,
		ShippingAddress: req.ShippingAddress,
		BillingAddress:  req.BillingAddress,
		PaymentMethod:   req.PaymentMethod,
		PaymentStatus:   models.PaymentStatusPending,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	return c.Status(fiber.StatusCreated).JSON(order)
}

// GetOrders retrieves orders for the current user
func (h *OrderHandler) GetOrders(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return err
	}

	// Get orders
	query := `
		SELECT id, status, total_amount, shipping_address, billing_address, 
		       payment_method, payment_status, created_at, updated_at
		FROM orders 
		WHERE user_id = ? 
		ORDER BY created_at DESC
	`

	rows, err := h.db.Query(query, userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch orders")
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var order models.Order
		err := rows.Scan(
			&order.ID, &order.Status, &order.TotalAmount, &order.ShippingAddress,
			&order.BillingAddress, &order.PaymentMethod, &order.PaymentStatus,
			&order.CreatedAt, &order.UpdatedAt,
		)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to scan order")
		}

		order.UserID = userID

		// Get order items
		items, err := h.getOrderItems(order.ID)
		if err != nil {
			return err
		}
		order.Items = items

		orders = append(orders, order)
	}

	return c.JSON(orders)
}

// GetOrder retrieves a specific order
func (h *OrderHandler) GetOrder(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return err
	}

	orderID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid order ID")
	}

	// Get order
	query := `
		SELECT id, status, total_amount, shipping_address, billing_address, 
		       payment_method, payment_status, created_at, updated_at
		FROM orders 
		WHERE id = ? AND user_id = ?
	`

	var order models.Order
	err = h.db.QueryRow(query, orderID, userID).Scan(
		&order.ID, &order.Status, &order.TotalAmount, &order.ShippingAddress,
		&order.BillingAddress, &order.PaymentMethod, &order.PaymentStatus,
		&order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Order not found")
	}

	order.UserID = userID

	// Get order items
	items, err := h.getOrderItems(order.ID)
	if err != nil {
		return err
	}
	order.Items = items

	return c.JSON(order)
}

// Helper function to get cart with items
func (h *OrderHandler) getCartWithItems(cartID int) (*models.Cart, error) {
	query := `
		SELECT ci.id, ci.quantity, p.id, p.name, p.description, p.price, p.image_url, p.stock_quantity
		FROM cart_items ci
		JOIN products p ON ci.product_id = p.id
		WHERE ci.cart_id = ? AND p.is_active = 1
	`

	rows, err := h.db.Query(query, cartID)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch cart items")
	}
	defer rows.Close()

	var cart models.Cart
	cart.ID = cartID

	for rows.Next() {
		var item models.CartItem
		err := rows.Scan(
			&item.ID, &item.Quantity, &item.Product.ID, &item.Product.Name,
			&item.Product.Description, &item.Product.Price, &item.Product.ImageURL, &item.Product.StockQuantity,
		)
		if err != nil {
			return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to scan cart item")
		}

		item.CartID = cartID
		item.ProductID = item.Product.ID
		cart.Items = append(cart.Items, item)
	}

	return &cart, nil
}

// Helper function to get order items
func (h *OrderHandler) getOrderItems(orderID int) ([]models.OrderItem, error) {
	query := `
		SELECT oi.id, oi.product_id, oi.quantity, oi.price, oi.created_at,
		       p.name, p.description, p.image_url
		FROM order_items oi
		JOIN products p ON oi.product_id = p.id
		WHERE oi.order_id = ?
	`

	rows, err := h.db.Query(query, orderID)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch order items")
	}
	defer rows.Close()

	var items []models.OrderItem
	for rows.Next() {
		var item models.OrderItem
		var productName, productDescription, productImageURL string
		err := rows.Scan(
			&item.ID, &item.ProductID, &item.Quantity, &item.Price, &item.CreatedAt,
			&productName, &productDescription, &productImageURL,
		)
		if err != nil {
			return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to scan order item")
		}

		item.OrderID = orderID
		item.Product = models.Product{
			ID:          item.ProductID,
			Name:        productName,
			Description: productDescription,
			ImageURL:    productImageURL,
		}
		items = append(items, item)
	}

	return items, nil
}