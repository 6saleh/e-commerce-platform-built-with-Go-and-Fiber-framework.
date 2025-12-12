package models

import (
	"time"
)

// OrderStatus represents the status of an order
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
)

// PaymentStatus represents the payment status of an order
type PaymentStatus string

const (
	PaymentStatusPending PaymentStatus = "pending"
	PaymentStatusPaid    PaymentStatus = "paid"
	PaymentStatusFailed  PaymentStatus = "failed"
	PaymentStatusRefunded PaymentStatus = "refunded"
)

// Order represents an order in the system
type Order struct {
	ID            int           `json:"id" db:"id"`
	UserID        int           `json:"userId" db:"user_id"`
	Status        OrderStatus   `json:"status" db:"status"`
	TotalAmount   float64       `json:"totalAmount" db:"total_amount"`
	ShippingAddress string      `json:"shippingAddress" db:"shipping_address"`
	BillingAddress  string      `json:"billingAddress" db:"billing_address"`
	PaymentMethod   string      `json:"paymentMethod" db:"payment_method"`
	PaymentStatus   PaymentStatus `json:"paymentStatus" db:"payment_status"`
	CreatedAt       time.Time   `json:"createdAt" db:"created_at"`
	UpdatedAt       time.Time   `json:"updatedAt" db:"updated_at"`
	Items           []OrderItem `json:"items"`
	User            *User       `json:"user,omitempty"`
}

// OrderItem represents an item in an order
type OrderItem struct {
	ID        int     `json:"id" db:"id"`
	OrderID   int     `json:"orderId" db:"order_id"`
	ProductID int     `json:"productId" db:"product_id"`
	Quantity  int     `json:"quantity" db:"quantity"`
	Price     float64 `json:"price" db:"price"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	Product   Product  `json:"product"`
}

// CreateOrderRequest represents the request to create an order
type CreateOrderRequest struct {
	CartID           int    `json:"cartId" validate:"required,min=1"`
	ShippingAddress  string `json:"shippingAddress" validate:"required,min=10"`
	BillingAddress   string `json:"billingAddress" validate:"required,min=10"`
	PaymentMethod    string `json:"paymentMethod" validate:"required"`
}

// UpdateOrderRequest represents the request to update an order
type UpdateOrderRequest struct {
	Status        *OrderStatus   `json:"status,omitempty"`
	PaymentStatus *PaymentStatus `json:"paymentStatus,omitempty"`
}