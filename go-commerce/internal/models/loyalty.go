package models

import (
	"database/sql"
	"time"
)

// LoyaltyPoints represents loyalty points for a user
type LoyaltyPoints struct {
	ID          int       `json:"id"`
	UserID      int       `json:"userId"`
	Points      int       `json:"points"`
	Description string    `json:"description"`
	OrderID     int       `json:"orderId"`
	ExpiresAt   time.Time `json:"expiresAt"`
	CreatedAt   time.Time `json:"createdAt"`
}

// LoyaltySummary represents user's loyalty summary
type LoyaltySummary struct {
	TotalPoints     int `json:"totalPoints"`
	AvailablePoints int `json:"availablePoints"`
	ExpiredPoints   int `json:"expiredPoints"`
	UsedPoints      int `json:"usedPoints"`
}

// AddLoyaltyPoints adds points to user's account
func AddLoyaltyPoints(db *sql.DB, userID, points int, description string, orderID int) error {
	// Set expiration date (e.g., 1 year from now)
	expiresAt := time.Now().AddDate(1, 0, 0)

	_, err := db.Exec(`
		INSERT INTO loyalty_points (user_id, points, description, order_id, expires_at)
		VALUES (?, ?, ?, ?, ?)
	`, userID, points, description, orderID, expiresAt)
	
	return err
}

// GetUserLoyaltySummary gets user's loyalty points summary
func GetUserLoyaltySummary(db *sql.DB, userID int) (*LoyaltySummary, error) {
	summary := &LoyaltySummary{}

	// Get total points
	err := db.QueryRow(`
		SELECT COALESCE(SUM(points), 0) 
		FROM loyalty_points 
		WHERE user_id = ?
	`, userID).Scan(&summary.TotalPoints)
	
	if err != nil {
		return nil, err
	}

	// Get available points (not expired)
	err = db.QueryRow(`
		SELECT COALESCE(SUM(points), 0) 
		FROM loyalty_points 
		WHERE user_id = ? AND expires_at > CURRENT_TIMESTAMP
	`, userID).Scan(&summary.AvailablePoints)
	
	if err != nil {
		return nil, err
	}

	// Get expired points
	err = db.QueryRow(`
		SELECT COALESCE(SUM(points), 0) 
		FROM loyalty_points 
		WHERE user_id = ? AND expires_at <= CURRENT_TIMESTAMP
	`, userID).Scan(&summary.ExpiredPoints)
	
	if err != nil {
		return nil, err
	}

	summary.UsedPoints = summary.TotalPoints - summary.AvailablePoints - summary.ExpiredPoints

	return summary, nil
}

// GetUserLoyaltyHistory gets user's loyalty points history
func GetUserLoyaltyHistory(db *sql.DB, userID int, limit int) ([]LoyaltyPoints, error) {
	query := `
		SELECT id, user_id, points, description, order_id, expires_at, created_at
		FROM loyalty_points 
		WHERE user_id = ?
		ORDER BY created_at DESC
	`
	
	if limit > 0 {
		query += " LIMIT ?"
	}

	var rows *sql.Rows
	var err error
	
	if limit > 0 {
		rows, err = db.Query(query, userID, limit)
	} else {
		rows, err = db.Query(query, userID)
	}
	
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var points []LoyaltyPoints
	for rows.Next() {
		var point LoyaltyPoints
		err := rows.Scan(&point.ID, &point.UserID, &point.Points, &point.Description,
			&point.OrderID, &point.ExpiresAt, &point.CreatedAt)
		
		if err != nil {
			return nil, err
		}
		
		points = append(points, point)
	}

	return points, nil
}

// CalculateLoyaltyPoints calculates points to award based on order amount
func CalculateLoyaltyPoints(orderAmount float64) int {
	// Award 1 point per dollar spent
	return int(orderAmount)
}

// RedeemLoyaltyPoints redeems loyalty points for discount
func RedeemLoyaltyPoints(db *sql.DB, userID, pointsToRedeem int) (int, error) {
	// Get available points
	var availablePoints int
	err := db.QueryRow(`
		SELECT COALESCE(SUM(points), 0) 
		FROM loyalty_points 
		WHERE user_id = ? AND expires_at > CURRENT_TIMESTAMP
	`, userID).Scan(&availablePoints)
	
	if err != nil {
		return 0, err
	}

	if availablePoints < pointsToRedeem {
		return 0, nil // Not enough points
	}

	// Create negative points entry to represent redemption
	_, err = db.Exec(`
		INSERT INTO loyalty_points (user_id, points, description, expires_at)
		VALUES (?, ?, ?, ?)
	`, userID, -pointsToRedeem, "Points redeemed", time.Now().AddDate(1, 0, 0))
	
	if err != nil {
		return 0, err
	}

	return pointsToRedeem, nil
}

// GetLoyaltyTier gets user's loyalty tier based on total points
func GetLoyaltyTier(totalPoints int) string {
	if totalPoints >= 10000 {
		return "platinum"
	} else if totalPoints >= 5000 {
		return "gold"
	} else if totalPoints >= 1000 {
		return "silver"
	}
	return "bronze"
}

// GetLoyaltyTierBenefits gets benefits for a loyalty tier
func GetLoyaltyTierBenefits(tier string) map[string]interface{} {
	benefits := map[string]interface{}{
		"bronze": map[string]interface{}{
			"discount": 0.0,
			"freeShipping": false,
			"prioritySupport": false,
			"exclusiveProducts": false,
		},
		"silver": map[string]interface{}{
			"discount": 0.05,
			"freeShipping": true,
			"prioritySupport": false,
			"exclusiveProducts": false,
		},
		"gold": map[string]interface{}{
			"discount": 0.10,
			"freeShipping": true,
			"prioritySupport": true,
			"exclusiveProducts": false,
		},
		"platinum": map[string]interface{}{
			"discount": 0.15,
			"freeShipping": true,
			"prioritySupport": true,
			"exclusiveProducts": true,
		},
	}

	if tierBenefits, exists := benefits[tier]; exists {
		return tierBenefits.(map[string]interface{})
	}
	
	return benefits["bronze"].(map[string]interface{})
}