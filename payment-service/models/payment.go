package models

import "time"

// Payment represents a payment in the system
type Payment struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	OrderID       uint       `gorm:"index" json:"order_id"`
	CustomerID    uint       `gorm:"index" json:"customer_id"`
	Amount        float64    `json:"amount"`
	Status        string     `gorm:"default:'pending'" json:"status"` // pending, completed, failed
	PaymentMethod string     `json:"payment_method"`                  // credit_card, debit_card, etc
	TransactionID string     `gorm:"unique" json:"transaction_id"`
	ProcessedAt   *time.Time `json:"processed_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// TableName specifies custom table name
func (Payment) TableName() string {
	return "payments"
}
