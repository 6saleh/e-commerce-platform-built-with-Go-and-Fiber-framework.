package main

import (
	"log"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/session"
	"go-commerce/internal/config"
	"go-commerce/internal/handlers"
	"go-commerce/internal/models"
	"go-commerce/internal/services"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := InitDB(cfg.Database.URL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Initialize session store with memory storage for simplicity
	store := session.New(session.Config{
		Expiration: 24 * time.Hour,
	})

	// Initialize services
	paymentService := services.NewPaymentService(cfg.Stripe.SecretKey)
	dbWrapper := models.NewDatabaseWrapper(db)

	// Initialize handlers
	paymentHandler := handlers.NewPaymentHandler(paymentService, store)
	wishlistHandler := handlers.NewWishlistHandler(store)
	userEnhancedHandler := handlers.NewUserEnhancedHandler(store)

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	// Add database to context
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("db", dbWrapper)
		return c.Next()
	})

	app.Static("/", "./public")

	api := app.Group("/api")

	// Products endpoints
	api.Get("/products", func(c *fiber.Ctx) error {
		searchTerm := c.Query("search")
		categoryID := c.Query("category")
		products, err := GetProducts(db, searchTerm, categoryID)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		return c.JSON(products)
	})

	api.Get("/products/:id", func(c *fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
		}

		product, err := GetProduct(db, id)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		if product == nil {
			return fiber.NewError(fiber.StatusNotFound, "Product not found")
		}

		return c.JSON(product)
	})

	// Reviews endpoints
	api.Get("/products/:id/reviews", func(c *fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
		}

		reviews, err := GetReviewsByProductID(db, id)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		return c.JSON(reviews)
	})

	type CreateReviewRequest struct {
		Rating  int    `json:"rating"`
		Comment string `json:"comment"`
	}

	api.Post("/products/:id/reviews", func(c *fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
		}

		sess, err := store.Get(c)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		userID, ok := sess.Get("userID").(int)
		if !ok {
			return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
		}

		var req CreateReviewRequest
		if err := c.BodyParser(&req); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
		}

		review, err := CreateReview(db, id, userID, req.Rating, req.Comment)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		return c.JSON(review)
	})

	// Categories endpoint
	api.Get("/categories", func(c *fiber.Ctx) error {
		categories, err := GetCategories(db)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		return c.JSON(categories)
	})

	// Cart endpoints
	api.Post("/cart", func(c *fiber.Ctx) error {
		res, err := db.Exec("INSERT INTO carts DEFAULT VALUES")
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		return c.JSON(fiber.Map{"id": id})
	})

	api.Get("/cart/:id", func(c *fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid cart ID")
		}

		cart, err := GetCart(db, id)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		return c.JSON(cart)
	})

	type AddToCartRequest struct {
		ProductID int `json:"productId"`
		Quantity  int `json:"quantity"`
	}

	api.Post("/cart/:id/items", func(c *fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid cart ID")
		}

		var req AddToCartRequest
		if err := c.BodyParser(&req); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
		}

		if err := AddItemToCart(db, id, req.ProductID, req.Quantity); err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		return c.SendStatus(fiber.StatusCreated)
	})

	// Auth endpoints
	api.Get("/me", func(c *fiber.Ctx) error {
		sess, err := store.Get(c)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		userID, ok := sess.Get("userID").(int)
		if !ok {
			return c.JSON(fiber.Map{"loggedIn": false})
		}

		return c.JSON(fiber.Map{"loggedIn": true, "userID": userID})
	})

	type AuthRequest struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	api.Post("/register", func(c *fiber.Ctx) error {
		var req AuthRequest
		if err := c.BodyParser(&req); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
		}

		user, err := CreateUser(db, req.Username, req.Password)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		return c.JSON(user)
	})

	api.Post("/login", func(c *fiber.Ctx) error {
		var req AuthRequest
		if err := c.BodyParser(&req); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
		}

		user, err := GetUserByUsername(db, req.Username)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		if user == nil || !CheckPasswordHash(req.Password, user.Password) {
			return fiber.NewError(fiber.StatusUnauthorized, "Invalid credentials")
		}

		sess, err := store.Get(c)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		sess.Set("userID", user.ID)
		if err := sess.Save(); err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		return c.JSON(fiber.Map{"message": "Login successful"})
	})

	api.Post("/logout", func(c *fiber.Ctx) error {
		sess, err := store.Get(c)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		if err := sess.Destroy(); err != nil {
		    return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		return c.SendStatus(fiber.StatusNoContent)
	})

	// Orders endpoints
	type CreateOrderRequest struct {
		CartID int `json:"cartId"`
	}

	api.Post("/orders", func(c *fiber.Ctx) error {
		log.Println("Received request to create order")
		sess, err := store.Get(c)
		if err != nil {
			log.Printf("Error getting session: %v", err)
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		userID, ok := sess.Get("userID").(int)
		if !ok {
			log.Println("User not logged in")
			return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
		}

		var req CreateOrderRequest
		if err := c.BodyParser(&req); err != nil {
			log.Printf("Error parsing request body: %v", err)
			return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
		}

		order, err := CreateOrder(db, req.CartID, userID)
		if err != nil {
			log.Printf("Error creating order: %v", err)
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		if order == nil {
			log.Println("Cannot create an empty order")
			return fiber.NewError(fiber.StatusBadRequest, "Cannot create an empty order")
		}

		log.Printf("Order created successfully: %v", order)
		return c.JSON(order)
	})

	api.Get("/orders", func(c *fiber.Ctx) error {
		log.Println("Received request to get orders")
		sess, err := store.Get(c)
		if err != nil {
			log.Printf("Error getting session: %v", err)
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		userID, ok := sess.Get("userID").(int)
		if !ok {
			log.Println("User not logged in")
			return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
		}

		orders, err := GetOrdersByUserID(db, userID)
		if err != nil {
			log.Printf("Error getting orders by user ID: %v", err)
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		log.Printf("Returning %d orders for user %d", len(orders), userID)
		return c.JSON(orders)
	})

	// Payment endpoints
	api.Post("/payment/create-intent", paymentHandler.CreatePaymentIntent)
	api.Post("/payment/confirm", paymentHandler.ConfirmPayment)
	api.Post("/payment/webhook", paymentHandler.HandleWebhook)
	api.Post("/payment/refund", paymentHandler.RefundPayment)

	// Wishlist endpoints
	api.Post("/wishlist/:productId", wishlistHandler.AddToWishlist)
	api.Delete("/wishlist/:productId", wishlistHandler.RemoveFromWishlist)
	api.Get("/wishlist", wishlistHandler.GetWishlist)
	api.Get("/wishlist/count", wishlistHandler.GetWishlistCount)
	api.Get("/wishlist/:productId/check", wishlistHandler.IsInWishlist)

	// Enhanced user endpoints
	api.Get("/user/profile", userEnhancedHandler.GetUserProfile)
	api.Put("/user/profile", userEnhancedHandler.UpdateUserProfile)
	api.Get("/user/addresses", userEnhancedHandler.GetUserAddresses)
	api.Post("/user/addresses", userEnhancedHandler.CreateUserAddress)
	api.Put("/user/addresses/:id", userEnhancedHandler.UpdateUserAddress)
	api.Delete("/user/addresses/:id", userEnhancedHandler.DeleteUserAddress)
	api.Get("/user/preferences", userEnhancedHandler.GetUserPreferences)
	api.Put("/user/preferences", userEnhancedHandler.UpdateUserPreferences)

	// Coupon endpoints
	api.Get("/coupons", func(c *fiber.Ctx) error {
		coupons, err := models.GetCoupons(dbWrapper)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		return c.JSON(coupons)
	})

	api.Post("/coupons/validate", func(c *fiber.Ctx) error {
		sess, err := store.Get(c)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		userID, ok := sess.Get("userID").(int)
		if !ok {
			return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
		}

		var req struct {
			Code        string  `json:"code"`
			OrderAmount float64 `json:"orderAmount"`
		}

		if err := c.BodyParser(&req); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
		}

		coupon, err := models.ValidateCoupon(dbWrapper, req.Code, userID, req.OrderAmount)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		if coupon == nil {
			return c.JSON(fiber.Map{
				"valid": false,
				"message": "Invalid or expired coupon",
			})
		}

		discount := models.ApplyCoupon(coupon, req.OrderAmount)
		return c.JSON(fiber.Map{
			"valid": true,
			"coupon": coupon,
			"discount": discount,
		})
	})

	// Loyalty points endpoints
	api.Get("/loyalty/summary", func(c *fiber.Ctx) error {
		sess, err := store.Get(c)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		userID, ok := sess.Get("userID").(int)
		if !ok {
			return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
		}

		summary, err := models.GetUserLoyaltySummary(dbWrapper, userID)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		tier := models.GetLoyaltyTier(summary.TotalPoints)
		benefits := models.GetLoyaltyTierBenefits(tier)

		return c.JSON(fiber.Map{
			"summary": summary,
			"tier": tier,
			"benefits": benefits,
		})
	})

	api.Get("/loyalty/history", func(c *fiber.Ctx) error {
		sess, err := store.Get(c)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		userID, ok := sess.Get("userID").(int)
		if !ok {
			return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
		}

		limit := 50
		if limitStr := c.Query("limit"); limitStr != "" {
			if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
				limit = l
			}
		}

		history, err := models.GetUserLoyaltyHistory(dbWrapper, userID, limit)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		return c.JSON(history)
	})

	// Analytics endpoints (admin only - simplified for demo)
	api.Get("/analytics/summary", func(c *fiber.Ctx) error {
		startDate := time.Now().AddDate(0, -1, 0) // Last month
		endDate := time.Now()

		summary, err := models.GetAnalyticsSummary(dbWrapper, startDate, endDate)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		return c.JSON(summary)
	})

	api.Get("/analytics/products", func(c *fiber.Ctx) error {
		startDate := time.Now().AddDate(0, -1, 0) // Last month
		endDate := time.Now()

		analytics, err := models.GetProductAnalytics(dbWrapper, startDate, endDate)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		return c.JSON(analytics)
	})

	api.Get("/analytics/top-products", func(c *fiber.Ctx) error {
		limit := 10
		if limitStr := c.Query("limit"); limitStr != "" {
			if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
				limit = l
			}
		}

		startDate := time.Now().AddDate(0, -1, 0) // Last month
		endDate := time.Now()

		products, err := models.GetTopProducts(dbWrapper, limit, startDate, endDate)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		return c.JSON(products)
	})

	// Track analytics events
	api.Post("/analytics/track", func(c *fiber.Ctx) error {
		sess, err := store.Get(c)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		var event models.AnalyticsEvent
		if err := c.BodyParser(&event); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
		}

		// Set user ID from session if available
		if userID, ok := sess.Get("userID").(int); ok {
			event.UserID = userID
		}

		// Set session ID
		event.SessionID = sess.ID()

		err = models.TrackEvent(dbWrapper, event)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}

		return c.JSON(fiber.Map{"success": true})
	})

	// Start server
	log.Printf("🚀 Go-Commerce server starting on %s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Fatal(app.Listen(":" + cfg.Server.Port))
}