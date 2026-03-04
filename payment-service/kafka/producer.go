package kafka

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"payment-service/models"

	"github.com/segmentio/kafka-go"
)

// PaymentProducer handles publishing payment events to Kafka
type PaymentProducer struct {
	writer *kafka.Writer
}

// NewPaymentProducer creates a new Kafka producer for payment events
func NewPaymentProducer(brokerAddr string) *PaymentProducer {
	return &PaymentProducer{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokerAddr),
			Topic:        "payment.completed",
			Balancer:     &kafka.LeastBytes{},
			BatchSize:    1,
			RequiredAcks: kafka.RequireOne,
			Async:        false,
		},
	}
}

// PublishPaymentCompletedEvent sends payment completion to Kafka
func (p *PaymentProducer) PublishPaymentCompletedEvent(payment models.Payment) error {
	event := models.PaymentCompletedEvent{
		OrderID:       payment.OrderID,
		PaymentID:     payment.ID,
		TransactionID: payment.TransactionID,
		Status:        payment.Status,
		Timestamp:     time.Now().Format(time.RFC3339),
	}

	valueBytes, err := json.Marshal(event)
	if err != nil {
		return err
	}

	msg := kafka.Message{
		Key:   []byte(string(payment.OrderID)),
		Value: valueBytes,
		Headers: []kafka.Header{
			{Key: "event_type", Value: []byte("payment_completed")},
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = p.writer.WriteMessages(ctx, msg)
	if err != nil {
		log.Printf("Failed to publish payment completed event: %v", err)
		return err
	}

	log.Printf("✅ Published PaymentCompletedEvent for Order ID: %d", payment.OrderID)
	return nil
}

// Close closes the Kafka producer
func (p *PaymentProducer) Close() error {
	return p.writer.Close()
}
