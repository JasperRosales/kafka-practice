package service

import (
	"errors"
	"log"

	"gorm.io/gorm"

	"order-service/kafka"
	"order-service/models"
	"order-service/repository"
)

// OrderService handles business logic for orders
type OrderService struct {
	repository *repository.OrderRepository
	producer   *kafka.OrderProducer
}

// NewOrderService creates a new order service
func NewOrderService(repo *repository.OrderRepository, producer *kafka.OrderProducer) *OrderService {
	return &OrderService{
		repository: repo,
		producer:   producer,
	}
}

// CreateOrder creates a new order and publishes event to Kafka
func (s *OrderService) CreateOrder(req models.CreateOrderRequest) (*models.Order, error) {
	// Calculate total price
	totalPrice := req.UnitPrice * float64(req.Quantity)

	// Create order
	order := models.Order{
		CustomerID:  req.CustomerID,
		ProductName: req.ProductName,
		Quantity:    req.Quantity,
		TotalPrice:  totalPrice,
		Status:      "pending",
	}

	// Save to database
	err := s.repository.Create(&order)
	if err != nil {
		return nil, err
	}

	// Publish event to Kafka
	err = s.producer.PublishOrderCreatedEvent(order)
	if err != nil {
		// Log error but don't fail - order is already saved
		log.Printf("Warning: Failed to publish Kafka event: %v", err)
	}

	return &order, nil
}

// GetAllOrders retrieves all orders
func (s *OrderService) GetAllOrders() ([]models.Order, error) {
	return s.repository.GetAll()
}

// GetOrderByID retrieves an order by ID
func (s *OrderService) GetOrderByID(id uint) (*models.Order, error) {
	order, err := s.repository.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("order not found")
		}
		return nil, err
	}
	return order, nil
}

// UpdateOrderStatus updates the status of an order
func (s *OrderService) UpdateOrderStatus(id uint, status string) (*models.Order, error) {
	order, err := s.repository.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("order not found")
		}
		return nil, err
	}

	order.Status = status
	err = s.repository.Update(order)
	if err != nil {
		return nil, err
	}

	return order, nil
}

