package models

// OrderCreatedEvent is received from Kafka topic "order.created"
type OrderCreatedEvent struct {
	OrderID     uint    `json:"order_id"`
	CustomerID  uint    `json:"customer_id"`
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	TotalPrice  float64 `json:"total_price"`
	Timestamp   string  `json:"timestamp"`
}

// PaymentCompletedEvent is published when payment is processed
type PaymentCompletedEvent struct {
	OrderID       uint   `json:"order_id"`
	PaymentID     uint   `json:"payment_id"`
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"`
	Timestamp     string `json:"timestamp"`
}
