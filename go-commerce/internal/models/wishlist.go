package models

import (
	"database/sql"
	"time"
)

// Wishlist represents a user's wishlist
type Wishlist struct {
	ID        int       `json:"id"`
	UserID    int       `json:"userId"`
	ProductID int       `json:"productId"`
	CreatedAt time.Time `json:"createdAt"`
	Product   Product   `json:"product"`
}

// AddToWishlist adds a product to user's wishlist
func AddToWishlist(db *sql.DB, userID, productID int) error {
	// Check if item already exists in wishlist
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM wishlist 
		WHERE user_id = ? AND product_id = ?
	`, userID, productID).Scan(&count)
	
	if err != nil {
		return err
	}
	
	if count > 0 {
		return nil // Already in wishlist
	}

	_, err = db.Exec(`
		INSERT INTO wishlist (user_id, product_id, created_at)
		VALUES (?, ?, ?)
	`, userID, productID, time.Now())
	
	return err
}

// RemoveFromWishlist removes a product from user's wishlist
func RemoveFromWishlist(db *sql.DB, userID, productID int) error {
	_, err := db.Exec(`
		DELETE FROM wishlist 
		WHERE user_id = ? AND product_id = ?
	`, userID, productID)
	
	return err
}

// GetUserWishlist retrieves all items in user's wishlist
func GetUserWishlist(db *sql.DB, userID int) ([]Wishlist, error) {
	rows, err := db.Query(`
		SELECT w.id, w.user_id, w.product_id, w.created_at,
		       p.id, p.name, p.description, p.price, p.image_url, p.category_id
		FROM wishlist w
		JOIN products p ON w.product_id = p.id
		WHERE w.user_id = ?
		ORDER BY w.created_at DESC
	`, userID)
	
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var wishlist []Wishlist
	for rows.Next() {
		var item Wishlist
		err := rows.Scan(&item.ID, &item.UserID, &item.ProductID, &item.CreatedAt,
			&item.Product.ID, &item.Product.Name, &item.Product.Description,
			&item.Product.Price, &item.Product.ImageURL, &item.Product.CategoryID)
		
		if err != nil {
			return nil, err
		}
		
		wishlist = append(wishlist, item)
	}

	return wishlist, nil
}

// IsInWishlist checks if a product is in user's wishlist
func IsInWishlist(db *sql.DB, userID, productID int) (bool, error) {
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM wishlist 
		WHERE user_id = ? AND product_id = ?
	`, userID, productID).Scan(&count)
	
	if err != nil {
		return false, err
	}
	
	return count > 0, nil
}

// GetWishlistCount returns the number of items in user's wishlist
func GetWishlistCount(db *sql.DB, userID int) (int, error) {
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM wishlist 
		WHERE user_id = ?
	`, userID).Scan(&count)
	
	return count, err
}