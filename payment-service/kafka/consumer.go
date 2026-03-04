package kafka

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"

	"payment-service/models"
)

// PaymentProcessor defines the interface for processing payments
type PaymentProcessor interface {
	ProcessPayment(event models.OrderCreatedEvent) error
}

// PaymentConsumer handles consuming order events from Kafka
type PaymentConsumer struct {
	reader    *kafka.Reader
	processor PaymentProcessor
}

// NewPaymentConsumer creates a new Kafka consumer for payment events
func NewPaymentConsumer(brokerAddr, groupID, topic string, processor PaymentProcessor) *PaymentConsumer {
	return &PaymentConsumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:        []string{brokerAddr},
			GroupID:        groupID,
			Topic:          topic,
			MinBytes:       10e3,
			MaxBytes:       10e6,
			MaxWait:        time.Second,
			CommitInterval: time.Second,
			StartOffset:    kafka.LastOffset,
		}),
		processor: processor,
	}
}

// StartConsuming starts the Kafka consumer loop
func (c *PaymentConsumer) StartConsuming(ctx context.Context) {
	log.Println("📥 Starting Kafka consumer...")

	for {
		select {
		case <-ctx.Done():
			log.Println("Consumer shutting down...")
			return
		default:
			msg, err := c.reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Printf("Error reading message: %v", err)
				continue
			}

			var event models.OrderCreatedEvent
			err = json.Unmarshal(msg.Value, &event)
			if err != nil {
				log.Printf("Error parsing message: %v", err)
				continue
			}

			log.Printf("📩 Received OrderCreatedEvent: OrderID=%d, Product=%s, Amount=%.2f",
				event.OrderID, event.ProductName, event.TotalPrice)

			err = c.processor.ProcessPayment(event)
			if err != nil {
				log.Printf("Failed to process payment: %v", err)
			}
		}
	}
}

// Close closes the Kafka consumer
func (c *PaymentConsumer) Close() error {
	return c.reader.Close()
}
