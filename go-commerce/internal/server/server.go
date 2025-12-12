package server

import (
	"context"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"go-commerce/internal/config"
	"go-commerce/internal/handlers"
	"go-commerce/internal/middleware"
	"go-commerce/pkg/database"
)

// Server represents the HTTP server
type Server struct {
	app    *fiber.App
	config *config.Config
	db     *database.DB
}

// New creates a new server instance
func New(cfg *config.Config) *Server {
	// Initialize database
	db, err := database.New(cfg.Database)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// Initialize session store
	middleware.InitSessionStore(cfg.Database.URL)

	// Create Fiber app with configuration
	app := fiber.New(fiber.Config{
		AppName:      "Go-Commerce",
		ServerHeader: "Go-Commerce",
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
		ErrorHandler: middleware.ErrorHandler,
	})

	// Setup middleware
	setupMiddleware(app, cfg)

	// Setup routes
	setupRoutes(app, cfg, db)

	return &Server{
		app:    app,
		config: cfg,
		db:     db,
	}
}

// setupMiddleware configures all middleware
func setupMiddleware(app *fiber.App, cfg *config.Config) {
	// Security middleware
	app.Use(helmet.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:3000",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: true,
	}))

	// Rate limiting
	app.Use(limiter.New(limiter.Config{
		Max:        cfg.Security.RateLimit,
		Expiration: cfg.Security.RateWindow,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
	}))

	// Logging
	app.Use(logger.New(logger.Config{
		Format:     "[${time}] ${status} - ${method} ${path} (${ip}) - ${latency}\n",
		TimeFormat: "2006-01-02 15:04:05",
	}))

	// Recovery
	app.Use(recover.New())

	// CSRF protection (will be added after implementing CSRF middleware)
	// app.Use(csrf.New(csrf.Config{
	//     KeyLookup: "header:X-CSRF-Token",
	//     Secret:    cfg.Security.CSRFSecret,
	// }))
}

// setupRoutes configures all routes
func setupRoutes(app *fiber.App, cfg *config.Config, db *database.DB) {
	// Static files
	app.Static("/", "./web/public")
	app.Static("/admin", "./web/admin")

	// API routes
	api := app.Group("/api/v1")

	// Initialize handlers
	productHandler := handlers.NewProductHandler(db)
	userHandler := handlers.NewUserHandler(db, cfg)
	cartHandler := handlers.NewCartHandler(db)
	orderHandler := handlers.NewOrderHandler(db, cfg)
	adminHandler := handlers.NewAdminHandler(db, cfg)

	// Public routes
	api.Get("/products", productHandler.GetProducts)
	api.Get("/products/:id", productHandler.GetProduct)
	api.Get("/products/:id/reviews", productHandler.GetReviews)
	api.Get("/categories", productHandler.GetCategories)

	// Auth routes
	api.Post("/register", userHandler.Register)
	api.Post("/login", userHandler.Login)
	api.Post("/logout", userHandler.Logout)
	api.Get("/me", userHandler.Me)

	// Protected routes (require authentication)
	protected := api.Group("/", middleware.AuthRequired)
	protected.Post("/products/:id/reviews", productHandler.CreateReview)

	// Cart routes
	api.Post("/cart", cartHandler.CreateCart)
	api.Get("/cart/:id", cartHandler.GetCart)
	api.Post("/cart/:id/items", cartHandler.AddItem)

	// Order routes
	protected.Post("/orders", orderHandler.CreateOrder)
	protected.Get("/orders", orderHandler.GetOrders)

	// Admin routes
	admin := app.Group("/admin", middleware.AdminAuthRequired)
	admin.Get("/dashboard", adminHandler.Dashboard)
	admin.Get("/products", adminHandler.GetProducts)
	admin.Post("/products", adminHandler.CreateProduct)
	admin.Put("/products/:id", adminHandler.UpdateProduct)
	admin.Delete("/products/:id", adminHandler.DeleteProduct)
	admin.Get("/orders", adminHandler.GetOrders)
	admin.Put("/orders/:id", adminHandler.UpdateOrder)
	admin.Get("/users", adminHandler.GetUsers)

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "ok",
			"timestamp": time.Now().Unix(),
			"version":   "1.0.0",
		})
	})
}

// Start starts the server
func (s *Server) Start() error {
	addr := s.config.Server.Host + ":" + s.config.Server.Port
	log.Printf("Starting server on %s", addr)
	return s.app.Listen(addr)
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("Shutting down server...")
	return s.app.ShutdownWithContext(ctx)
}