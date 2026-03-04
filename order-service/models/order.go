package models

import "time"

// Order represents an order in the system
// GORM will automatically create 'orders' table
type Order struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	CustomerID  uint      `gorm:"index" json:"customer_id"`
	ProductName string    `json:"product_name"`
	Quantity    int       `json:"quantity"`
	TotalPrice  float64   `json:"total_price"`
	Status      string    `gorm:"default:'pending'" json:"status"` // pending, paid, shipped, delivered
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName specifies custom table name
func (Order) TableName() string {
	return "orders"
}

// CreateOrderRequest is the HTTP request body for creating orders
type CreateOrderRequest struct {
	CustomerID  uint    `json:"customer_id" binding:"required"`
	ProductName string  `json:"product_name" binding:"required"`
	Quantity    int     `json:"quantity" binding:"required,min=1"`
	UnitPrice   float64 `json:"unit_price" binding:"required,min=0.01"`
}

// UpdateOrderStatusRequest is the HTTP request body for updating order status
type UpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// OrderCreatedEvent is published to Kafka when a new order is created
type OrderCreatedEvent struct {
	OrderID     uint    `json:"order_id"`
	CustomerID  uint    `json:"customer_id"`
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	TotalPrice  float64 `json:"total_price"`
	Timestamp   string  `json:"timestamp"`
}
