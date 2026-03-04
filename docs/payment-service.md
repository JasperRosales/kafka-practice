# Payment Service Documentation

The Payment Service is a microservice responsible for processing payments by consuming order events from Kafka and publishing payment completion events.

## Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                     PAYMENT SERVICE                              │
│                                                                  │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │                    REST API (Port 8082)                   │  │
│  │                                                           │  │
│  │  GET    /api/v1/payments         - List all payments    │  │
│  │  GET    /api/v1/payments/:id    - Get payment by ID     │  │
│  │  GET    /health                  - Health check          │  │
│  └──────────────────────────────────────────────────────────┘  │
│                              │                                   │
│                              ▼                                   │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │              Business Logic Layer                         │  │
│  │                                                           │  │
│  │  - Process payment from order event                      │  │
│  │  - Simulate payment processing                            │  │
│  │  - Save to database                                      │  │
│  │  - Publish Kafka events                                  │  │
│  └──────────────────────────────────────────────────────────┘  │
│                              │                                   │
│                              ▼                                   │
│  ┌─────────────────┐   ┌─────────────────┐   ┌────────────────┐ │
│  │ Kafka Consumer │   │  SQLite DB     │   │ Kafka Producer│ │
│  │ order.created  │   │ payments table │   │ payment.compl │ │
│  │◀─────── Kafka Topic           │         │───▶ Kafka Topic│ │
│  └─────────────────┘   └─────────────────┘   └────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

## Quick Start

### Prerequisites

- Go 1.21+
- Kafka running on `localhost:9092`
- Order Service running (to generate order events)

### Run the Service

```bash
cd payment-service
go run main.go
```

Or use Makefile:
```bash
make run-payment
```

## Configuration

The Payment Service can be configured via environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | 8082 | HTTP server port |
| `DATABASE_URL` | payment-service.db | SQLite database path |
| `KAFKA_BROKER` | localhost:9092 | Kafka broker address |
| `CONSUMER_GROUP` | payment-service | Kafka consumer group ID |

### Setting Custom Configuration

```bash
# Using environment variables
export SERVER_PORT=8082
export DATABASE_URL=payment-service.db
export KAFKA_BROKER=localhost:9092
export CONSUMER_GROUP=payment-service

go run main.go
```

## API Endpoints

### Get All Payments

Retrieve all payments.

**Endpoint:** `GET /api/v1/payments`

**Response (200 OK):**

```json
{
    "count": 2,
    "payments": [
        {
            "id": 1,
            "order_id": 1,
            "customer_id": 1,
            "amount": 1999.99,
            "status": "completed",
            "payment_method": "credit_card",
            "transaction_id": "20240115103045-1",
            "processed_at": "2024-01-15T10:30:02Z",
            "created_at": "2024-01-15T10:30:00Z",
            "updated_at": "2024-01-15T10:30:02Z"
        }
    ]
}
```

**cURL Example:**

```bash
curl http://localhost:8082/api/v1/payments
```

### Get Payment by ID

Retrieve a specific payment by ID.

**Endpoint:** `GET /api/v1/payments/:id`

**Response (200 OK):**

```json
{
    "id": 1,
    "order_id": 1,
    "customer_id": 1,
    "amount": 1999.99,
    "status": "completed",
    "payment_method": "credit_card",
    "transaction_id": "20240115103045-1",
    "processed_at": "2024-01-15T10:30:02Z",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:02Z"
}
```

**cURL Example:**

```bash
curl http://localhost:8082/api/v1/payments/1
```

### Health Check

Check if the service is running.

**Endpoint:** `GET /health`

**Response (200 OK):**

```json
{
    "status": "healthy",
    "service": "payment-service"
}
```

## Kafka Integration

### Consumes From

The Payment Service consumes messages from the `order.created` topic.

### Consumes Event Schema: OrderCreatedEvent

```json
{
    "order_id": 1,
    "customer_id": 1,
    "product_name": "MacBook Pro",
    "quantity": 1,
    "total_price": 1999.99,
    "timestamp": "2024-01-15T10:30:00Z"
}
```

### Produces To

The Payment Service produces messages to the `payment.completed` topic.

### Produces Event Schema: PaymentCompletedEvent

```json
{
    "order_id": 1,
    "payment_id": 1,
    "transaction_id": "20240115103045-1",
    "status": "completed",
    "timestamp": "2024-01-15T10:30:02Z"
}
```

### Message Headers

| Header | Value |
|--------|-------|
| `event_type` | `payment_completed` |

### Kafka Consumer Configuration

```go
// From payment-service/kafka/consumer.go
reader := kafka.NewReader(kafka.ReaderConfig{
    Brokers:        []string{"localhost:9092"},
    GroupID:        "payment-service",
    Topic:          "order.created",
    MinBytes:       10e3,
    MaxBytes:       10e6,
    MaxWait:        time.Second,
    CommitInterval: time.Second,
    StartOffset:    kafka.LastOffset,
})
```

### Kafka Producer Configuration

```go
// From payment-service/kafka/producer.go
writer := &kafka.Writer{
    Addr:         kafka.TCP("localhost:9092"),
    Topic:        "payment.completed",
    Balancer:     &kafka.LeastBytes{},
    BatchSize:    1,
    RequiredAcks: kafka.RequireOne,
    Async:        false,
}
```

## Payment Processing

### Processing Flow

```
1. Receive OrderCreatedEvent from Kafka
      │
      ▼
2. Log receipt of event
      │
      ▼
3. Simulate payment processing (2 second delay)
      │
      ▼
4. Create Payment record
      │
      ▼
5. Save to SQLite (status = "completed")
      │
      ▼
6. Publish PaymentCompletedEvent to Kafka
      │
      ▼
7. Log completion
```

### Transaction ID Generation

Transaction IDs are generated using a timestamp format:

```go
// Format: YYYYMMDDHHMMSS-OrderID
func generateTransactionID(orderID uint) string {
    return time.Now().Format("20060102150405") + "-" + string(rune(orderID+'0'))
}

// Example: "20240115103045-1"
```

### Simulated Processing

The payment service simulates real payment processing with a 2-second delay:

```go
// From payment-service/service/payment_service.go
func (s *PaymentService) ProcessPayment(event models.OrderCreatedEvent) error {
    log.Printf("💳 Processing payment for Order ID: %d, Amount: $%.2f",
        event.OrderID, event.TotalPrice)

    // Simulate payment processing
    time.Sleep(2 * time.Second)
    
    // ... rest of processing
}
```

## Database Schema

### Payments Table

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| `id` | uint | PRIMARY KEY, AUTOINCREMENT | Unique identifier |
| `order_id` | uint | INDEX | Associated order ID |
| `customer_id` | uint | INDEX | Customer ID |
| `amount` | float64 | NOT NULL | Payment amount |
| `status` | string | DEFAULT 'pending' | Payment status |
| `payment_method` | string | NOT NULL | Payment method |
| `transaction_id` | string | UNIQUE | Unique transaction reference |
| `processed_at` | timestamp | NULLABLE | When payment was processed |
| `created_at` | timestamp | NOT NULL | Creation timestamp |
| `updated_at` | timestamp | NOT NULL | Update timestamp |

### Status Values

| Status | Description |
|--------|-------------|
| `pending` | Payment not yet processed |
| `completed` | Payment successfully processed |
| `failed` | Payment processing failed |

## Project Structure

```
payment-service/
├── main.go                     # Application entry point
├── config/
│   └── config.go              # Configuration loading
├── models/
│   ├── payment.go             # Payment model
│   └── events.go              # Event schemas
├── repository/
│   └── payment_repository.go  # Database operations
├── service/
│   └── payment_service.go    # Business logic
├── controller/
│   └── payment_controller.go # HTTP handlers
├── route/
│   └── routes.go              # Route definitions
├── kafka/
│   ├── consumer.go            # Kafka consumer
│   └── producer.go            # Kafka producer
└── payment-service.db         # SQLite database (created on run)
```

## Code Flow

### Process Payment Flow

```
1. Kafka Consumer receives OrderCreatedEvent
      │
      ▼
2. Deserialize JSON to OrderCreatedEvent struct
      │
      ▼
3. PaymentService.ProcessPayment()
      │   - Log receipt
      │   - Sleep 2 seconds (simulate processing)
      │   - Generate transaction ID
      │   - Create Payment struct
      │
      ▼
4. PaymentRepository.Create()
      │
      ▼
5. Save to SQLite (status = "completed")
      │
      ▼
6. PaymentProducer.PublishPaymentCompletedEvent()
      │
      ▼
7. Publish to Kafka topic "payment.completed"
      │
      ▼
8. Log completion
```

### Event Sequence

```
Kafka Topic: order.created    Payment Service    Kafka Topic: payment.completed
     │                            │                        │
     │ OrderCreatedEvent         │                        │
     │──────────────────────────>│                        │
     │                            │                        │
     │                            │  Process Payment       │
     │                            │  (2 second delay)      │
     │                            │                        │
     │                            │  Save to DB            │
     │                            │                        │
     │                            │ PaymentCompletedEvent  │
     │                            │───────────────────────>│
     │                            │                        │
```

## Testing

### Unit Tests

Run tests for the payment service:

```bash
cd payment-service
go test ./...
```

### Integration Tests

Test the full flow:

```bash
# 1. Start Kafka
docker-compose up -d

# 2. Start Order Service
cd order-service
go run main.go

# 3. Start Payment Service
cd payment-service
go run main.go

# 4. Create an order (this triggers payment processing)
curl -X POST http://localhost:8081/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{"customer_id": 1, "product_name": "Test", "quantity": 1, "unit_price": 99.99}'

# 5. Wait 2 seconds for payment processing
sleep 2

# 6. Check payments (should have the new payment)
curl http://localhost:8082/api/v1/payments

# 7. Check Kafka UI
# Open http://localhost:8080 and view both topics
```

## Dependencies

| Package | Version | Purpose |
|---------|---------|---------|
| gin | ^1.9.x | HTTP web framework |
| gorm | ^1.25.x | ORM for database |
| sqlite3 | ^1.14.x | SQLite driver |
| kafka-go | ^0.4.x | Kafka client |

## Troubleshooting

### Port Already in Use

```bash
# Check what's using port 8082
lsof -i :8082

# Kill the process or use different port
export SERVER_PORT=8083
go run main.go
```

### Database Error

```bash
# Check if database file exists
ls -la payment-service.db

# Remove and recreate database
rm payment-service.db
go run main.go
```

### Kafka Connection Failed

```bash
# Check Kafka is running
docker-compose ps

# Check Kafka logs
docker-compose logs kafka
```

### Consumer Not Receiving Messages

```bash
# List consumer groups
docker-compose exec kafka kafka-consumer-groups \
  --bootstrap-server localhost:9092 \
  --list

# Describe consumer group
docker-compose exec kafka kafka-consumer-groups \
  --bootstrap-server localhost:9092 \
  --group payment-service \
  --describe

# Check if topic has messages
docker-compose exec kafka kafka-console-consumer \
  --topic order.created \
  --from-beginning \
  --bootstrap-server localhost:9092
```

### Consumer Lag

Consumer lag indicates the difference between the latest offset and the processed offset:

```bash
# Check consumer lag
docker-compose exec kafka kafka-consumer-groups \
  --bootstrap-server localhost:9092 \
  --group payment-service \
  --describe
```

## Advanced Features

### Multiple Consumer Instances

You can run multiple instances of the Payment Service to scale processing:

```bash
# Terminal 1
cd payment-service
go run main.go

# Terminal 2
cd payment-service
go run main.go
```

Each instance will be part of the same consumer group and will process orders in parallel.

### Restart and Recovery

The Payment Service handles restarts gracefully:

1. Consumer starts from `kafka.LastOffset` (latest messages)
2. Missed orders during downtime will NOT be processed automatically
3. For replay processing, use `kafka.FirstOffset` or reset offset

## Next Steps

- [Kafka Setup](./kafka-setup.md) - Configure and run Kafka
- [Data Flow](./data-flow.md) - Understand event flow between services
- [Order Service](./order-service.md) - Learn about the Order Service
- [Usage Guide](./usage.md) - Quick start and testing

