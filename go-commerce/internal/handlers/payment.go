package handlers

import (
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"go-commerce/internal/services"
)

type PaymentHandler struct {
	paymentService *services.PaymentService
	store          *session.Store
}

func NewPaymentHandler(paymentService *services.PaymentService, store *session.Store) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
		store:          store,
	}
}

// CreatePaymentIntent creates a new payment intent for checkout
func (ph *PaymentHandler) CreatePaymentIntent(c *fiber.Ctx) error {
	sess, err := ph.store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	userID, ok := sess.Get("userID").(int)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
	}

	var req struct {
		Amount      float64 `json:"amount"`
		Currency    string  `json:"currency"`
		OrderID     string  `json:"orderId"`
		Description string  `json:"description"`
	}

	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	// Convert amount to cents
	amountCents := services.DollarsToCents(req.Amount)

	paymentReq := services.PaymentIntentRequest{
		Amount:      amountCents,
		Currency:    req.Currency,
		OrderID:     req.OrderID,
		CustomerID:  strconv.Itoa(userID),
		Description: req.Description,
	}

	response, err := ph.paymentService.CreatePaymentIntent(paymentReq)
	if err != nil {
		log.Printf("Error creating payment intent: %v", err)
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to create payment intent")
	}

	return c.JSON(response)
}

// ConfirmPayment confirms a payment after successful payment
func (ph *PaymentHandler) ConfirmPayment(c *fiber.Ctx) error {
	var req struct {
		PaymentIntentID string `json:"paymentIntentId"`
	}

	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	result, err := ph.paymentService.ConfirmPayment(req.PaymentIntentID)
	if err != nil {
		log.Printf("Error confirming payment: %v", err)
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to confirm payment")
	}

	return c.JSON(result)
}

// HandleWebhook handles Stripe webhooks
func (ph *PaymentHandler) HandleWebhook(c *fiber.Ctx) error {
	payload := c.Body()
	signature := c.Get("Stripe-Signature")

	// Get webhook secret from environment
	webhookSecret := "whsec_test_webhook_secret" // This should come from config

	result, err := ph.paymentService.HandleWebhook(payload, signature, webhookSecret)
	if err != nil {
		log.Printf("Error handling webhook: %v", err)
		return fiber.NewError(fiber.StatusBadRequest, "Webhook verification failed")
	}

	// Here you would typically update order status, send confirmation emails, etc.
	log.Printf("Payment webhook processed: %+v", result)

	return c.JSON(fiber.Map{"status": "success"})
}

// RefundPayment processes a refund
func (ph *PaymentHandler) RefundPayment(c *fiber.Ctx) error {
	sess, err := ph.store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	_, ok := sess.Get("userID").(int)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Not logged in")
	}

	var req struct {
		PaymentIntentID string  `json:"paymentIntentId"`
		Amount          float64 `json:"amount"`
		Reason          string  `json:"reason"`
	}

	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	// Convert amount to cents
	amountCents := services.DollarsToCents(req.Amount)

	err = ph.paymentService.RefundPayment(req.PaymentIntentID, amountCents)
	if err != nil {
		log.Printf("Error processing refund: %v", err)
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to process refund")
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Refund processed successfully",
	})
}