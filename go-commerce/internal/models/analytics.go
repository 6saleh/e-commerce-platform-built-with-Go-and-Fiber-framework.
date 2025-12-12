package models

import (
	"database/sql"
	"encoding/json"
	"time"
)

// AnalyticsEvent represents an analytics event
type AnalyticsEvent struct {
	ID        int                    `json:"id"`
	EventType string                 `json:"eventType"`
	UserID    int                    `json:"userId"`
	SessionID string                 `json:"sessionId"`
	ProductID int                    `json:"productId"`
	OrderID   int                    `json:"orderId"`
	Metadata  map[string]interface{} `json:"metadata"`
	CreatedAt time.Time              `json:"createdAt"`
}

// AnalyticsSummary represents analytics summary data
type AnalyticsSummary struct {
	TotalUsers      int     `json:"totalUsers"`
	TotalOrders     int     `json:"totalOrders"`
	TotalRevenue    float64 `json:"totalRevenue"`
	AverageOrderValue float64 `json:"averageOrderValue"`
	ConversionRate  float64 `json:"conversionRate"`
}

// ProductAnalytics represents product-specific analytics
type ProductAnalytics struct {
	ProductID     int     `json:"productId"`
	ProductName   string  `json:"productName"`
	Views         int     `json:"views"`
	AddsToCart    int     `json:"addsToCart"`
	Purchases     int     `json:"purchases"`
	Revenue       float64 `json:"revenue"`
	ConversionRate float64 `json:"conversionRate"`
}

// TrackEvent tracks an analytics event
func TrackEvent(db *sql.DB, event AnalyticsEvent) error {
	metadataJSON, err := json.Marshal(event.Metadata)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		INSERT INTO analytics_events (event_type, user_id, session_id, product_id, order_id, metadata)
		VALUES (?, ?, ?, ?, ?, ?)
	`, event.EventType, event.UserID, event.SessionID, event.ProductID, event.OrderID, string(metadataJSON))
	
	return err
}

// GetAnalyticsSummary gets overall analytics summary
func GetAnalyticsSummary(db *sql.DB, startDate, endDate time.Time) (*AnalyticsSummary, error) {
	summary := &AnalyticsSummary{}

	// Total users
	err := db.QueryRow(`
		SELECT COUNT(DISTINCT user_id) 
		FROM analytics_events 
		WHERE created_at BETWEEN ? AND ?
	`, startDate, endDate).Scan(&summary.TotalUsers)
	
	if err != nil {
		return nil, err
	}

	// Total orders
	err = db.QueryRow(`
		SELECT COUNT(DISTINCT order_id) 
		FROM analytics_events 
		WHERE event_type = 'order_completed' AND created_at BETWEEN ? AND ?
	`, startDate, endDate).Scan(&summary.TotalOrders)
	
	if err != nil {
		return nil, err
	}

	// Total revenue
	err = db.QueryRow(`
		SELECT COALESCE(SUM(oi.quantity * oi.price), 0)
		FROM orders o
		JOIN order_items oi ON o.id = oi.order_id
		WHERE o.created_at BETWEEN ? AND ?
	`, startDate, endDate).Scan(&summary.TotalRevenue)
	
	if err != nil {
		return nil, err
	}

	// Average order value
	if summary.TotalOrders > 0 {
		summary.AverageOrderValue = summary.TotalRevenue / float64(summary.TotalOrders)
	}

	// Conversion rate (orders / sessions)
	var totalSessions int
	err = db.QueryRow(`
		SELECT COUNT(DISTINCT session_id) 
		FROM analytics_events 
		WHERE created_at BETWEEN ? AND ?
	`, startDate, endDate).Scan(&totalSessions)
	
	if err != nil {
		return nil, err
	}

	if totalSessions > 0 {
		summary.ConversionRate = float64(summary.TotalOrders) / float64(totalSessions) * 100
	}

	return summary, nil
}

// GetProductAnalytics gets product-specific analytics
func GetProductAnalytics(db *sql.DB, startDate, endDate time.Time) ([]ProductAnalytics, error) {
	rows, err := db.Query(`
		SELECT 
			p.id,
			p.name,
			COALESCE(views.count, 0) as views,
			COALESCE(cart_adds.count, 0) as adds_to_cart,
			COALESCE(purchases.count, 0) as purchases,
			COALESCE(purchases.revenue, 0) as revenue
		FROM products p
		LEFT JOIN (
			SELECT product_id, COUNT(*) as count
			FROM analytics_events
			WHERE event_type = 'product_view' AND created_at BETWEEN ? AND ?
			GROUP BY product_id
		) views ON p.id = views.product_id
		LEFT JOIN (
			SELECT product_id, COUNT(*) as count
			FROM analytics_events
			WHERE event_type = 'add_to_cart' AND created_at BETWEEN ? AND ?
			GROUP BY product_id
		) cart_adds ON p.id = cart_adds.product_id
		LEFT JOIN (
			SELECT oi.product_id, COUNT(*) as count, SUM(oi.quantity * oi.price) as revenue
			FROM order_items oi
			JOIN orders o ON oi.order_id = o.id
			WHERE o.created_at BETWEEN ? AND ?
			GROUP BY oi.product_id
		) purchases ON p.id = purchases.product_id
		ORDER BY views DESC
	`, startDate, endDate, startDate, endDate, startDate, endDate)
	
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var analytics []ProductAnalytics
	for rows.Next() {
		var a ProductAnalytics
		err := rows.Scan(&a.ProductID, &a.ProductName, &a.Views, &a.AddsToCart, &a.Purchases, &a.Revenue)
		if err != nil {
			return nil, err
		}

		// Calculate conversion rate
		if a.Views > 0 {
			a.ConversionRate = float64(a.Purchases) / float64(a.Views) * 100
		}

		analytics = append(analytics, a)
	}

	return analytics, nil
}

// GetTopProducts gets top performing products
func GetTopProducts(db *sql.DB, limit int, startDate, endDate time.Time) ([]ProductAnalytics, error) {
	rows, err := db.Query(`
		SELECT 
			p.id,
			p.name,
			COALESCE(purchases.count, 0) as purchases,
			COALESCE(purchases.revenue, 0) as revenue
		FROM products p
		LEFT JOIN (
			SELECT oi.product_id, COUNT(*) as count, SUM(oi.quantity * oi.price) as revenue
			FROM order_items oi
			JOIN orders o ON oi.order_id = o.id
			WHERE o.created_at BETWEEN ? AND ?
			GROUP BY oi.product_id
		) purchases ON p.id = purchases.product_id
		ORDER BY purchases.revenue DESC
		LIMIT ?
	`, startDate, endDate, limit)
	
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var analytics []ProductAnalytics
	for rows.Next() {
		var a ProductAnalytics
		err := rows.Scan(&a.ProductID, &a.ProductName, &a.Purchases, &a.Revenue)
		if err != nil {
			return nil, err
		}
		analytics = append(analytics, a)
	}

	return analytics, nil
}

// GetSalesTrend gets sales trend over time
func GetSalesTrend(db *sql.DB, startDate, endDate time.Time, interval string) ([]map[string]interface{}, error) {
	// Note: dateFormat variable is prepared for future use with different interval formats
	_ = interval // Suppress unused variable warning

	rows, err := db.Query(`
		SELECT 
			DATE(o.created_at) as date,
			COUNT(*) as orders,
			SUM(oi.quantity * oi.price) as revenue
		FROM orders o
		JOIN order_items oi ON o.id = oi.order_id
		WHERE o.created_at BETWEEN ? AND ?
		GROUP BY DATE(o.created_at)
		ORDER BY date
	`, startDate, endDate)
	
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trend []map[string]interface{}
	for rows.Next() {
		var date time.Time
		var orders int
		var revenue float64
		
		err := rows.Scan(&date, &orders, &revenue)
		if err != nil {
			return nil, err
		}

		trend = append(trend, map[string]interface{}{
			"date":    date.Format("2006-01-02"),
			"orders":  orders,
			"revenue": revenue,
		})
	}

	return trend, nil
}