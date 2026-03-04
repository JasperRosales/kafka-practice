package service

import (
	"log"
	"time"

	"payment-service/kafka"
	"payment-service/models"
	"payment-service/repository"
)

// PaymentService handles business logic for payments
type PaymentService struct {
	repository *repository.PaymentRepository
	producer   *kafka.PaymentProducer
}

// NewPaymentService creates a new payment service
func NewPaymentService(repo *repository.PaymentRepository, producer *kafka.PaymentProducer) *PaymentService {
	return &PaymentService{
		repository: repo,
		producer:   producer,
	}
}

// ProcessPayment processes payment for an order
func (s *PaymentService) ProcessPayment(event models.OrderCreatedEvent) error {
	log.Printf("💳 Processing payment for Order ID: %d, Amount: $%.2f",
		event.OrderID, event.TotalPrice)

	// Simulate payment processing
	time.Sleep(2 * time.Second)

	// Create payment record
	now := time.Now()
	payment := models.Payment{
		OrderID:       event.OrderID,
		CustomerID:    event.CustomerID,
		Amount:        event.TotalPrice,
		Status:        "completed",
		PaymentMethod: "credit_card",
		TransactionID: generateTransactionID(event.OrderID),
		ProcessedAt:   &now,
	}

	// Save to database
	err := s.repository.Create(&payment)
	if err != nil {
		log.Printf("Failed to save payment: %v", err)
		return err
	}

	log.Printf("✅ Payment completed: PaymentID=%d, TransactionID=%s",
		payment.ID, payment.TransactionID)

	// Publish payment completion event
	err = s.producer.PublishPaymentCompletedEvent(payment)
	if err != nil {
		log.Printf("Warning: Failed to publish payment completed event: %v", err)
	}

	return nil
}

// GetAllPayments retrieves all payments
func (s *PaymentService) GetAllPayments() ([]models.Payment, error) {
	return s.repository.GetAll()
}

// GetPaymentByID retrieves a payment by ID
func (s *PaymentService) GetPaymentByID(id uint) (*models.Payment, error) {
	return s.repository.GetByID(id)
}

// generateTransactionID creates a simple transaction ID
func generateTransactionID(orderID uint) string {
	return time.Now().Format("20060102150405") + "-" + string(rune(orderID+'0'))
}
