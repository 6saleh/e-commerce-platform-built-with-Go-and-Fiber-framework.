package models

import (
	"time"
)

// Product represents a product in the store
type Product struct {
	ID            int       `json:"id" db:"id"`
	Name          string    `json:"name" db:"name"`
	Description   string    `json:"description" db:"description"`
	Price         float64   `json:"price" db:"price"`
	ImageURL      string    `json:"imageUrl" db:"image_url"`
	CategoryID    int       `json:"categoryId" db:"category_id"`
	StockQuantity int       `json:"stockQuantity" db:"stock_quantity"`
	IsActive      bool      `json:"isActive" db:"is_active"`
	CreatedAt     time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt     time.Time `json:"updatedAt" db:"updated_at"`
	Category      *Category `json:"category,omitempty"`
}

// Category represents a product category
type Category struct {
	ID          int       `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	ImageURL    string    `json:"imageUrl" db:"image_url"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

// Review represents a user review for a product
type Review struct {
	ID        int       `json:"id" db:"id"`
	ProductID int       `json:"productId" db:"product_id"`
	UserID    int       `json:"userId" db:"user_id"`
	Rating    int       `json:"rating" db:"rating"`
	Comment   string    `json:"comment" db:"comment"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
	User      *User     `json:"user,omitempty"`
}

// CreateProductRequest represents the request to create a product
type CreateProductRequest struct {
	Name          string  `json:"name" validate:"required,min=1,max=255"`
	Description   string  `json:"description" validate:"max=1000"`
	Price         float64 `json:"price" validate:"required,min=0"`
	ImageURL      string  `json:"imageUrl" validate:"url"`
	CategoryID    int     `json:"categoryId" validate:"required,min=1"`
	StockQuantity int     `json:"stockQuantity" validate:"min=0"`
}

// UpdateProductRequest represents the request to update a product
type UpdateProductRequest struct {
	Name          *string  `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Description   *string  `json:"description,omitempty" validate:"omitempty,max=1000"`
	Price         *float64 `json:"price,omitempty" validate:"omitempty,min=0"`
	ImageURL      *string  `json:"imageUrl,omitempty" validate:"omitempty,url"`
	CategoryID    *int     `json:"categoryId,omitempty" validate:"omitempty,min=1"`
	StockQuantity *int     `json:"stockQuantity,omitempty" validate:"omitempty,min=0"`
	IsActive      *bool    `json:"isActive,omitempty"`
}

// CreateReviewRequest represents the request to create a review
type CreateReviewRequest struct {
	Rating  int    `json:"rating" validate:"required,min=1,max=5"`
	Comment string `json:"comment" validate:"max=500"`
}