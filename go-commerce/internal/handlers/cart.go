package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go-commerce/internal/models"
)

// CartHandler handles cart-related HTTP requests
type CartHandler struct {
	db models.Database
}

// NewCartHandler creates a new cart handler
func NewCartHandler(db models.Database) *CartHandler {
	return &CartHandler{db: db}
}

// CreateCart creates a new shopping cart
func (h *CartHandler) CreateCart(c *fiber.Ctx) error {
	result, err := h.db.Exec("INSERT INTO carts DEFAULT VALUES")
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to create cart")
	}

	cartID, err := result.LastInsertId()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get cart ID")
	}

	return c.JSON(fiber.Map{"id": cartID})
}

// GetCart retrieves a cart and its items
func (h *CartHandler) GetCart(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid cart ID")
	}

	// Get cart items with product details
	query := `
		SELECT ci.id, ci.quantity, p.id, p.name, p.description, p.price, p.image_url, p.stock_quantity
		FROM cart_items ci
		JOIN products p ON ci.product_id = p.id
		WHERE ci.cart_id = ? AND p.is_active = 1
	`

	rows, err := h.db.Query(query, id)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch cart items")
	}
	defer rows.Close()

	var cart models.Cart
	cart.ID = id

	for rows.Next() {
		var item models.CartItem
		err := rows.Scan(
			&item.ID, &item.Quantity, &item.Product.ID, &item.Product.Name,
			&item.Product.Description, &item.Product.Price, &item.Product.ImageURL, &item.Product.StockQuantity,
		)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to scan cart item")
		}

		item.CartID = id
		item.ProductID = item.Product.ID
		cart.Items = append(cart.Items, item)
	}

	return c.JSON(cart)
}

// AddItem adds an item to the cart
func (h *CartHandler) AddItem(c *fiber.Ctx) error {
	cartID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid cart ID")
	}

	var req models.AddToCartRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	// Validate product exists and is active
	var product models.Product
	err = h.db.QueryRow(`
		SELECT id, name, price, stock_quantity 
		FROM products 
		WHERE id = ? AND is_active = 1
	`, req.ProductID).Scan(&product.ID, &product.Name, &product.Price, &product.StockQuantity)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Product not found")
	}

	// Check stock availability
	if product.StockQuantity < req.Quantity {
		return fiber.NewError(fiber.StatusBadRequest, "Insufficient stock")
	}

	// Check if item already exists in cart
	var existingQuantity int
	err = h.db.QueryRow(`
		SELECT quantity 
		FROM cart_items 
		WHERE cart_id = ? AND product_id = ?
	`, cartID, req.ProductID).Scan(&existingQuantity)

	if err != nil {
		// Item doesn't exist, insert new item
		_, err = h.db.Exec(`
			INSERT INTO cart_items (cart_id, product_id, quantity) 
			VALUES (?, ?, ?)
		`, cartID, req.ProductID, req.Quantity)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to add item to cart")
		}
	} else {
		// Item exists, update quantity
		newQuantity := existingQuantity + req.Quantity
		if newQuantity > product.StockQuantity {
			return fiber.NewError(fiber.StatusBadRequest, "Insufficient stock")
		}

		_, err = h.db.Exec(`
			UPDATE cart_items 
			SET quantity = ? 
			WHERE cart_id = ? AND product_id = ?
		`, newQuantity, cartID, req.ProductID)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to update cart item")
		}
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Item added to cart successfully",
	})
}

// RemoveItem removes an item from the cart
func (h *CartHandler) RemoveItem(c *fiber.Ctx) error {
	cartID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid cart ID")
	}

	productID, err := strconv.Atoi(c.Params("productId"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
	}

	result, err := h.db.Exec(`
		DELETE FROM cart_items 
		WHERE cart_id = ? AND product_id = ?
	`, cartID, productID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to remove item from cart")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to check affected rows")
	}

	if rowsAffected == 0 {
		return fiber.NewError(fiber.StatusNotFound, "Item not found in cart")
	}

	return c.JSON(fiber.Map{
		"message": "Item removed from cart successfully",
	})
}

// UpdateItemQuantity updates the quantity of an item in the cart
func (h *CartHandler) UpdateItemQuantity(c *fiber.Ctx) error {
	cartID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid cart ID")
	}

	productID, err := strconv.Atoi(c.Params("productId"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
	}

	var req struct {
		Quantity int `json:"quantity"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if req.Quantity <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "Quantity must be greater than 0")
	}

	// Check product stock
	var stockQuantity int
	err = h.db.QueryRow(`
		SELECT stock_quantity 
		FROM products 
		WHERE id = ? AND is_active = 1
	`, productID).Scan(&stockQuantity)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Product not found")
	}

	if req.Quantity > stockQuantity {
		return fiber.NewError(fiber.StatusBadRequest, "Insufficient stock")
	}

	result, err := h.db.Exec(`
		UPDATE cart_items 
		SET quantity = ? 
		WHERE cart_id = ? AND product_id = ?
	`, req.Quantity, cartID, productID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to update cart item")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to check affected rows")
	}

	if rowsAffected == 0 {
		return fiber.NewError(fiber.StatusNotFound, "Item not found in cart")
	}

	return c.JSON(fiber.Map{
		"message": "Cart item updated successfully",
	})
}