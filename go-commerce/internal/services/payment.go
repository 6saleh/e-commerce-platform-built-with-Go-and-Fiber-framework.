package services

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/paymentintent"
	"github.com/stripe/stripe-go/v76/refund"
	"github.com/stripe/stripe-go/v76/webhook"
)

type PaymentService struct {
	secretKey string
}

type PaymentIntentRequest struct {
	Amount      int64  `json:"amount"`
	Currency    string `json:"currency"`
	OrderID     string `json:"orderId"`
	CustomerID  string `json:"customerId"`
	Description string `json:"description"`
}

type PaymentIntentResponse struct {
	ClientSecret string `json:"clientSecret"`
	PaymentID    string `json:"paymentId"`
}

type PaymentResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	OrderID string `json:"orderId"`
}

func NewPaymentService(secretKey string) *PaymentService {
	stripe.Key = secretKey
	return &PaymentService{
		secretKey: secretKey,
	}
}

func (ps *PaymentService) CreatePaymentIntent(req PaymentIntentRequest) (*PaymentIntentResponse, error) {
	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(req.Amount),
		Currency: stripe.String(req.Currency),
		Metadata: map[string]string{
			"order_id": req.OrderID,
		},
	}

	if req.CustomerID != "" {
		params.Customer = stripe.String(req.CustomerID)
	}

	if req.Description != "" {
		params.Description = stripe.String(req.Description)
	}

	pi, err := paymentintent.New(params)
	if err != nil {
		log.Printf("Error creating payment intent: %v", err)
		return nil, err
	}

	return &PaymentIntentResponse{
		ClientSecret: pi.ClientSecret,
		PaymentID:    pi.ID,
	}, nil
}

func (ps *PaymentService) ConfirmPayment(paymentIntentID string) (*PaymentResult, error) {
	pi, err := paymentintent.Get(paymentIntentID, nil)
	if err != nil {
		log.Printf("Error retrieving payment intent: %v", err)
		return nil, err
	}

	if pi.Status == stripe.PaymentIntentStatusSucceeded {
		orderID := pi.Metadata["order_id"]
		return &PaymentResult{
			Success: true,
			Message: "Payment successful",
			OrderID: orderID,
		}, nil
	}

	return &PaymentResult{
		Success: false,
		Message: fmt.Sprintf("Payment failed with status: %s", pi.Status),
	}, nil
}

func (ps *PaymentService) HandleWebhook(payload []byte, signature string, webhookSecret string) (*PaymentResult, error) {
	event, err := webhook.ConstructEvent(payload, signature, webhookSecret)
	if err != nil {
		log.Printf("Error verifying webhook signature: %v", err)
		return nil, err
	}

	switch event.Type {
	case "payment_intent.succeeded":
		var paymentIntent stripe.PaymentIntent
		err := json.Unmarshal(event.Data.Raw, &paymentIntent)
		if err != nil {
			log.Printf("Error parsing payment intent: %v", err)
			return nil, err
		}

		orderID := paymentIntent.Metadata["order_id"]
		return &PaymentResult{
			Success: true,
			Message: "Payment succeeded",
			OrderID: orderID,
		}, nil

	case "payment_intent.payment_failed":
		var paymentIntent stripe.PaymentIntent
		err := json.Unmarshal(event.Data.Raw, &paymentIntent)
		if err != nil {
			log.Printf("Error parsing payment intent: %v", err)
			return nil, err
		}

		return &PaymentResult{
			Success: false,
			Message: "Payment failed",
			OrderID: paymentIntent.Metadata["order_id"],
		}, nil

	default:
		log.Printf("Unhandled event type: %s", event.Type)
		return nil, fmt.Errorf("unhandled event type: %s", event.Type)
	}
}

func (ps *PaymentService) RefundPayment(paymentIntentID string, amount int64) error {
	params := &stripe.RefundParams{
		PaymentIntent: stripe.String(paymentIntentID),
	}

	if amount > 0 {
		params.Amount = stripe.Int64(amount)
	}

	_, err := refund.New(params)
	if err != nil {
		log.Printf("Error creating refund: %v", err)
		return err
	}

	return nil
}

// Helper function to convert dollars to cents
func DollarsToCents(dollars float64) int64 {
	return int64(dollars * 100)
}

// Helper function to convert cents to dollars
func CentsToDollars(cents int64) float64 {
	return float64(cents) / 100
}