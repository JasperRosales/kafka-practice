# Order Service Documentation

The Order Service is a microservice responsible for managing orders and publishing order events to Kafka.

## Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                      ORDER SERVICE                              │
│                                                                  │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │                    REST API (Port 8081)                   │  │
│  │                                                           │  │
│  │  POST   /api/v1/orders         - Create new order       │  │
│  │  GET    /api/v1/orders         - List all orders         │  │
│  │  GET    /api/v1/orders/:id     - Get order by ID         │  │
│  │  PATCH  /api/v1/orders/:id/status - Update status        │  │
│  │  GET    /health                - Health check            │  │
│  └──────────────────────────────────────────────────────────┘  │
│                              │                                   │
│                              ▼                                   │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │              Business Logic Layer                        │  │
│  │                                                           │  │
│  │  - Validate order request                                │  │
│  │  - Calculate total price                                 │  │
│  │  - Save to database                                      │  │
│  │  - Publish Kafka events                                 │  │
│  └──────────────────────────────────────────────────────────┘  │
│                              │                                   │
│                              ▼                                   │
│  ┌─────────────────┐   ┌─────────────────┐                     │
│  │  SQLite DB     │   │  Kafka Producer │                     │
│  │  orders table  │   │  order.created  │──────▶ Kafka Topic  │
│  └─────────────────┘   └─────────────────┘                     │
└─────────────────────────────────────────────────────────────────┘
```

## Quick Start

### Prerequisites

- Go 1.21+
- Kafka running on `localhost:9092`

### Run the Service

```bash
cd order-service
go run main.go
```

Or use Makefile:
```bash
make run-order
```

## Configuration

The Order Service can be configured via environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | 8081 | HTTP server port |
| `DATABASE_URL` | order-service.db | SQLite database path |
| `KAFKA_BROKER` | localhost:9092 | Kafka broker address |

### Setting Custom Configuration

```bash
# Using environment variables
export SERVER_PORT=8081
export DATABASE_URL=order-service.db
export KAFKA_BROKER=localhost:9092

go run main.go
```

## API Endpoints

### Create Order

Create a new order and publish event to Kafka.

**Endpoint:** `POST /api/v1/orders`

**Request Body:**

```json
{
    "customer_id": 1,
    "product_name": "MacBook Pro",
    "quantity": 1,
    "unit_price": 1999.99
}
```

**Response (201 Created):**

```json
{
    "message": "Order created successfully",
    "order": {
        "id": 1,
        "customer_id": 1,
        "product_name": "MacBook Pro",
        "quantity": 1,
        "total_price": 1999.99,
        "status": "pending",
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T10:30:00Z"
    }
}
```

**cURL Example:**

```bash
curl -X POST http://localhost:8081/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": 1,
    "product_name": "MacBook Pro",
    "quantity": 1,
    "unit_price": 1999.99
  }'
```

### Get All Orders

Retrieve all orders.

**Endpoint:** `GET /api/v1/orders`

**Response (200 OK):**

```json
{
    "count": 2,
    "orders": [
        {
            "id": 1,
            "customer_id": 1,
            "product_name": "MacBook Pro",
            "quantity": 1,
            "total_price": 1999.99,
            "status": "pending",
            "created_at": "2024-01-15T10:30:00Z",
            "updated_at": "2024-01-15T10:30:00Z"
        }
    ]
}
```

**cURL Example:**

```bash
curl http://localhost:8081/api/v1/orders
```

### Get Order by ID

Retrieve a specific order by ID.

**Endpoint:** `GET /api/v1/orders/:id`

**Response (200 OK):**

```json
{
    "id": 1,
    "customer_id": 1,
    "product_name": "MacBook Pro",
    "quantity": 1,
    "total_price": 1999.99,
    "status": "pending",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
}
```

**cURL Example:**

```bash
curl http://localhost:8081/api/v1/orders/1
```

### Update Order Status

Update the status of an existing order.

**Endpoint:** `PATCH /api/v1/orders/:id/status`

**Request Body:**

```json
{
    "status": "paid"
}
```

**Valid Status Values:**
- `pending` - Order created, awaiting payment
- `paid` - Payment received
- `shipped` - Order shipped
- `delivered` - Order delivered

**Response (200 OK):**

```json
{
    "message": "Order status updated",
    "order": {
        "id": 1,
        "customer_id": 1,
        "product_name": "MacBook Pro",
        "quantity": 1,
        "total_price": 1999.99,
        "status": "paid",
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T10:31:00Z"
    }
}
```

**cURL Example:**

```bash
curl -X PATCH http://localhost:8081/api/v1/orders/1/status \
  -H "Content-Type: application/json" \
  -d '{"status": "paid"}'
```

### Health Check

Check if the service is running.

**Endpoint:** `GET /health`

**Response (200 OK):**

```json
{
    "status": "healthy",
    "service": "order-service"
}
```

## Kafka Integration

### Topic

The Order Service produces messages to the `order.created` topic.

### Event Schema: OrderCreatedEvent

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

### Message Headers

| Header | Value |
|--------|-------|
| `event_type` | `order_created` |
| `content_type` | `application/json` |

### Kafka Producer Configuration

```go
// From order-service/kafka/producer.go
writer := &kafka.Writer{
    Addr:         kafka.TCP("localhost:9092"),
    Topic:        "order.created",
    Balancer:     &kafka.LeastBytes{},
    BatchSize:    1,
    RequiredAcks: kafka.RequireOne,
    Async:        false,
}
```

### Error Handling

If Kafka publishing fails, the order is still saved to the database, but the error is logged:

```go
// From order-service/service/order_service.go
err = s.producer.PublishOrderCreatedEvent(order)
if err != nil {
    // Log error but don't fail - order is already saved
    log.Printf("Warning: Failed to publish Kafka event: %v", err)
}
```

## Database Schema

### Orders Table

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| `id` | uint | PRIMARY KEY, AUTOINCREMENT | Unique identifier |
| `customer_id` | uint | INDEX | Customer ID |
| `product_name` | string | NOT NULL | Product name |
| `quantity` | int | NOT NULL | Order quantity |
| `total_price` | float64 | NOT NULL | Total price |
| `status` | string | DEFAULT 'pending' | Order status |
| `created_at` | timestamp | NOT NULL | Creation timestamp |
| `updated_at` | timestamp | NOT NULL | Update timestamp |

## Project Structure

```
order-service/
├── main.go                     # Application entry point
├── config/
│   └── config.go              # Configuration loading
├── models/
│   └── order.go               # Order model and DTOs
├── repository/
│   └── order_repository.go   # Database operations
├── service/
│   └── order_service.go       # Business logic
├── controller/
│   └── order_controller.go   # HTTP handlers
├── route/
│   └── routes.go              # Route definitions
├── kafka/
│   └── producer.go            # Kafka producer
└── order-service.db           # SQLite database (created on run)
```

## Code Flow

### Create Order Flow

```
1. HTTP POST /api/v1/orders
      │
      ▼
2. OrderController.CreateOrder()
      │
      ▼
3. OrderService.CreateOrder()
      │   - Calculate total price
      │   - Create Order struct
      │
      ▼
4. OrderRepository.Create()
      │
      ▼
5. Save to SQLite (status = "pending")
      │
      ▼
6. OrderProducer.PublishOrderCreatedEvent()
      │
      ▼
7. Publish to Kafka topic "order.created"
      │
      ▼
8. Return response to client
```

## Testing

### Unit Tests

Run tests for the order service:

```bash
cd order-service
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

# 3. Create an order
curl -X POST http://localhost:8081/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{"customer_id": 1, "product_name": "Test", "quantity": 1, "unit_price": 99.99}'

# 4. Verify order was created
curl http://localhost:8081/api/v1/orders

# 5. Check Kafka UI
# Open http://localhost:8080 and view order.created topic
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
# Check what's using port 8081
lsof -i :8081

# Kill the process or use different port
export SERVER_PORT=8083
go run main.go
```

### Database Error

```bash
# Check if database file exists
ls -la order-service.db

# Remove and recreate database
rm order-service.db
go run main.go
```

### Kafka Connection Failed

```bash
# Check Kafka is running
docker-compose ps

# Check Kafka logs
docker-compose logs kafka
```

## Next Steps

- [Kafka Setup](./kafka-setup.md) - Configure and run Kafka
- [Data Flow](./data-flow.md) - Understand event flow between services
- [Payment Service](./payment-service.md) - Learn about the Payment Service
- [Usage Guide](./usage.md) - Quick start and testing

