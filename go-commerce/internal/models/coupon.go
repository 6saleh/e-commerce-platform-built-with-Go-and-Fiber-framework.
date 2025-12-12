package models

import (
	"database/sql"
	"time"
)

// Coupon represents a discount coupon
type Coupon struct {
	ID             int       `json:"id"`
	Code           string    `json:"code"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	DiscountType   string    `json:"discountType"`   // percentage, fixed
	DiscountValue  float64   `json:"discountValue"`
	MinimumAmount  float64   `json:"minimumAmount"`
	MaximumDiscount float64  `json:"maximumDiscount"`
	UsageLimit     int       `json:"usageLimit"`
	UsedCount      int       `json:"usedCount"`
	ValidFrom      time.Time `json:"validFrom"`
	ValidUntil     time.Time `json:"validUntil"`
	IsActive       bool      `json:"isActive"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// CouponUsage represents coupon usage tracking
type CouponUsage struct {
	ID       int       `json:"id"`
	CouponID int       `json:"couponId"`
	UserID   int       `json:"userId"`
	OrderID  int       `json:"orderId"`
	UsedAt   time.Time `json:"usedAt"`
}

// CreateCoupon creates a new coupon
func CreateCoupon(db *sql.DB, coupon Coupon) (*Coupon, error) {
	res, err := db.Exec(`
		INSERT INTO coupons (code, name, description, discount_type, discount_value, minimum_amount, maximum_discount, usage_limit, valid_from, valid_until, is_active)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, coupon.Code, coupon.Name, coupon.Description, coupon.DiscountType, coupon.DiscountValue,
		coupon.MinimumAmount, coupon.MaximumDiscount, coupon.UsageLimit, coupon.ValidFrom, coupon.ValidUntil, coupon.IsActive)
	
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	coupon.ID = int(id)
	return &coupon, nil
}

// GetCouponByCode retrieves a coupon by its code
func GetCouponByCode(db *sql.DB, code string) (*Coupon, error) {
	row := db.QueryRow(`
		SELECT id, code, name, description, discount_type, discount_value, minimum_amount, maximum_discount, usage_limit, used_count, valid_from, valid_until, is_active, created_at, updated_at
		FROM coupons 
		WHERE code = ? AND is_active = 1
	`, code)

	var coupon Coupon
	err := row.Scan(&coupon.ID, &coupon.Code, &coupon.Name, &coupon.Description,
		&coupon.DiscountType, &coupon.DiscountValue, &coupon.MinimumAmount,
		&coupon.MaximumDiscount, &coupon.UsageLimit, &coupon.UsedCount,
		&coupon.ValidFrom, &coupon.ValidUntil, &coupon.IsActive,
		&coupon.CreatedAt, &coupon.UpdatedAt)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &coupon, nil
}

// ValidateCoupon validates a coupon for use
func ValidateCoupon(db *sql.DB, code string, userID int, orderAmount float64) (*Coupon, error) {
	coupon, err := GetCouponByCode(db, code)
	if err != nil {
		return nil, err
	}

	if coupon == nil {
		return nil, nil // Coupon not found
	}

	// Check if coupon is within valid date range
	now := time.Now()
	if now.Before(coupon.ValidFrom) || now.After(coupon.ValidUntil) {
		return nil, nil // Coupon expired
	}

	// Check minimum order amount
	if orderAmount < coupon.MinimumAmount {
		return nil, nil // Order amount too low
	}

	// Check usage limit
	if coupon.UsageLimit > 0 && coupon.UsedCount >= coupon.UsageLimit {
		return nil, nil // Usage limit exceeded
	}

	// Check if user has already used this coupon
	var usageCount int
	err = db.QueryRow(`
		SELECT COUNT(*) FROM coupon_usage 
		WHERE coupon_id = ? AND user_id = ?
	`, coupon.ID, userID).Scan(&usageCount)
	
	if err != nil {
		return nil, err
	}

	if usageCount > 0 {
		return nil, nil // User already used this coupon
	}

	return coupon, nil
}

// ApplyCoupon calculates discount amount for a coupon
func ApplyCoupon(coupon *Coupon, orderAmount float64) float64 {
	var discount float64

	if coupon.DiscountType == "percentage" {
		discount = orderAmount * (coupon.DiscountValue / 100)
		if coupon.MaximumDiscount > 0 && discount > coupon.MaximumDiscount {
			discount = coupon.MaximumDiscount
		}
	} else if coupon.DiscountType == "fixed" {
		discount = coupon.DiscountValue
		if discount > orderAmount {
			discount = orderAmount
		}
	}

	return discount
}

// UseCoupon marks a coupon as used
func UseCoupon(db *sql.DB, couponID, userID, orderID int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Increment used count
	_, err = tx.Exec(`
		UPDATE coupons 
		SET used_count = used_count + 1, updated_at = CURRENT_TIMESTAMP 
		WHERE id = ?
	`, couponID)
	
	if err != nil {
		return err
	}

	// Record usage
	_, err = tx.Exec(`
		INSERT INTO coupon_usage (coupon_id, user_id, order_id, used_at)
		VALUES (?, ?, ?, ?)
	`, couponID, userID, orderID, time.Now())
	
	if err != nil {
		return err
	}

	return tx.Commit()
}

// GetCoupons retrieves all active coupons
func GetCoupons(db *sql.DB) ([]Coupon, error) {
	rows, err := db.Query(`
		SELECT id, code, name, description, discount_type, discount_value, minimum_amount, maximum_discount, usage_limit, used_count, valid_from, valid_until, is_active, created_at, updated_at
		FROM coupons 
		WHERE is_active = 1 AND valid_until > CURRENT_TIMESTAMP
		ORDER BY created_at DESC
	`)
	
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var coupons []Coupon
	for rows.Next() {
		var coupon Coupon
		err := rows.Scan(&coupon.ID, &coupon.Code, &coupon.Name, &coupon.Description,
			&coupon.DiscountType, &coupon.DiscountValue, &coupon.MinimumAmount,
			&coupon.MaximumDiscount, &coupon.UsageLimit, &coupon.UsedCount,
			&coupon.ValidFrom, &coupon.ValidUntil, &coupon.IsActive,
			&coupon.CreatedAt, &coupon.UpdatedAt)
		
		if err != nil {
			return nil, err
		}
		
		coupons = append(coupons, coupon)
	}

	return coupons, nil
}