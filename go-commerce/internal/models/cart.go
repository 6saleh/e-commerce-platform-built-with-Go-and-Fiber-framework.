package models

import (
	"time"
)

// Cart represents a shopping cart
type Cart struct {
	ID        int        `json:"id" db:"id"`
	UserID    *int       `json:"userId" db:"user_id"`
	SessionID string     `json:"sessionId" db:"session_id"`
	Items     []CartItem `json:"items"`
	CreatedAt time.Time  `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time  `json:"updatedAt" db:"updated_at"`
}

// CartItem represents an item in a shopping cart
type CartItem struct {
	ID        int     `json:"id" db:"id"`
	CartID    int     `json:"cartId" db:"cart_id"`
	ProductID int     `json:"productId" db:"product_id"`
	Quantity  int     `json:"quantity" db:"quantity"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
	Product   Product  `json:"product"`
}

// AddToCartRequest represents the request to add an item to cart
type AddToCartRequest struct {
	ProductID int `json:"productId" validate:"required,min=1"`
	Quantity  int `json:"quantity" validate:"required,min=1"`
}