package kafka

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"

	"order-service/models"
)

// OrderProducer handles publishing order events to Kafka
type OrderProducer struct {
	writer *kafka.Writer
}

// NewOrderProducer creates a new Kafka producer for order events
func NewOrderProducer(brokerAddr string) *OrderProducer {
	return &OrderProducer{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokerAddr),
			Topic:        "order.created",
			Balancer:     &kafka.LeastBytes{},
			BatchSize:    1,
			BatchTimeout: 10 * time.Millisecond,
			RequiredAcks: kafka.RequireOne,
			Async:        false,
		},
	}
}

// PublishOrderCreatedEvent sends order data to Kafka topic
func (p *OrderProducer) PublishOrderCreatedEvent(order models.Order) error {
	event := models.OrderCreatedEvent{
		OrderID:     order.ID,
		CustomerID:  order.CustomerID,
		ProductName: order.ProductName,
		Quantity:    order.Quantity,
		TotalPrice:  order.TotalPrice,
		Timestamp:   time.Now().Format(time.RFC3339),
	}

	valueBytes, err := json.Marshal(event)
	if err != nil {
		return err
	}

	msg := kafka.Message{
		Key:   []byte(string(order.ID)),
		Value: valueBytes,
		Headers: []kafka.Header{
			{Key: "event_type", Value: []byte("order_created")},
			{Key: "content_type", Value: []byte("application/json")},
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = p.writer.WriteMessages(ctx, msg)
	if err != nil {
		log.Printf("Failed to publish order created event: %v", err)
		return err
	}

	log.Printf("✅ Published OrderCreatedEvent for Order ID: %d", order.ID)
	return nil
}

// Close closes the Kafka producer
func (p *OrderProducer) Close() error {
	return p.writer.Close()
}
