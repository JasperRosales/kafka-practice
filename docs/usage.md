# Usage Guide

This guide provides step-by-step instructions for running and testing the Kafka-based Order and Payment system.

## Prerequisites

Before starting, ensure you have the following installed:

| Requirement | Version | Check Command |
|-------------|---------|----------------|
| Go | 1.21+ | `go version` |
| Docker | 20.10+ | `docker --version` |
| Docker Compose | 2.0+ | `docker-compose --version` |

## Quick Start

### Step 1: Start Kafka

```bash
# Start Kafka and related services
make kafka-up

# Verify Kafka is running
make kafka-status
```

Expected output:
```
NAME                IMAGE                              COMMAND                SERVICE
kafka               confluentinc/cp-kafka:7.5.0       /etc/confluent/dock…   kafka
kafka-ui            provectuslabs/kafka-ui:latest     /etc/kafka/docker-e…   kafka-ui
zookeeper           confluentinc/cp-zookeeper:7.5.0   /etc/confluent/dock…   zookeeper
```

### Step 2: Start Order Service

```bash
# In a new terminal
make run-order
```

Expected output:
```
✅ Database initialized successfully
🚀 Starting Order Service on port 8081
📋 Available endpoints:
   POST   /api/v1/orders          - Create new order
   GET    /api/v1/orders          - List all orders
   GET    /api/v1/orders/:id      - Get order by ID
   PATCH  /api/v1/orders/:id/status - Update order status
   GET    /health                 - Health check
```

### Step 3: Start Payment Service

```bash
# In another new terminal
make run-payment
```

Expected output:
```
✅ Database initialized successfully
🚀 Starting Payment Service on port 8082
📥 Consuming from Kafka topic: order.created
📋 Available endpoints:
   GET    /api/v1/payments        - List all payments
   GET    /api/v1/payments/:id    - Get payment by ID
   GET    /health                 - Health check
```

## Testing the Complete Flow

### Test Scenario: Create Order and Process Payment

#### 1. Create an Order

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

Response:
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

#### 2. Verify Order in Order Service

```bash
curl http://localhost:8081/api/v1/orders
```

#### 3. Wait for Payment Processing

The Payment Service takes ~2 seconds to process each order. Wait a moment:

```bash
sleep 2
```

#### 4. Verify Payment in Payment Service

```bash
curl http://localhost:8082/api/v1/payments
```

Response:
```json
{
    "count": 1,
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

#### 5. Monitor with Kafka UI

Open http://localhost:8080 in your browser to:
- View messages in `order.created` topic
- View messages in `payment.completed` topic
- Check consumer group offsets

## Makefile Commands

The project includes a Makefile with useful commands:

### Kafka Commands

| Command | Description |
|---------|-------------|
| `make kafka-up` | Start Kafka and related services |
| `make kafka-down` | Stop Kafka and related services |
| `make kafka-status` | Check Kafka service status |
| `make kafka-logs` | View Kafka logs |

### Service Commands

| Command | Description |
|---------|-------------|
| `make run-order` | Run Order Service |
| `make run-payment` | Run Payment Service |
| `make run-all` | Run both services |

### Build Commands

| Command | Description |
|---------|-------------|
| `make build` | Build both services |
| `make clean` | Clean build artifacts and databases |

### Utility Commands

| Command | Description |
|---------|-------------|
| `make help` | Show all available commands |

## Health Checks

### Check Order Service Health

```bash
curl http://localhost:8081/health
```

Response:
```json
{
    "status": "healthy",
    "service": "order-service"
}
```

### Check Payment Service Health

```bash
curl http://localhost:8082/health
```

Response:
```json
{
    "status": "healthy",
    "service": "payment-service"
}
```

## API Testing Examples

### Create Multiple Orders

```bash
# Order 1
curl -X POST http://localhost:8081/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{"customer_id": 1, "product_name": "iPhone", "quantity": 2, "unit_price": 999.99}'

# Order 2
curl -X POST http://localhost:8081/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{"customer_id": 2, "product_name": "iPad", "quantity": 1, "unit_price": 799.99}'

# Order 3
curl -X POST http://localhost:8081/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{"customer_id": 1, "product_name": "AirPods", "quantity": 3, "unit_price": 199.99}'
```

### Get Specific Order

```bash
curl http://localhost:8081/api/v1/orders/1
```

### Update Order Status

```bash
curl -X PATCH http://localhost:8081/api/v1/orders/1/status \
  -H "Content-Type: application/json" \
  -d '{"status": "paid"}'
```

### Get Specific Payment

```bash
curl http://localhost:8082/api/v1/payments/1
```

## Testing Different Scenarios

### Scenario 1: Multiple Orders Processing

```bash
# Create multiple orders quickly
for i in {1..5}; do
  curl -s -X POST http://localhost:8081/api/v1/orders \
    -H "Content-Type: application/json" \
    -d "{\"customer_id\": $i, \"product_name\": \"Product $i\", \"quantity\": 1, \"unit_price\": 99.99}" &
done
wait

# Wait for processing
sleep 3

# Check payments
curl http://localhost:8082/api/v1/payments
```

### Scenario 2: Payment Service Restart

```bash
# 1. Stop Payment Service (Ctrl+C)

# 2. Create orders while Payment Service is down
curl -X POST http://localhost:8081/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{"customer_id": 1, "product_name": "Test", "quantity": 1, "unit_price": 50.00}'

# 3. Restart Payment Service
make run-payment

# 4. Note: Orders created while service was down won't be processed
# (This demonstrates the at-least-once delivery model)
```

### Scenario 3: Check Kafka Topics

```bash
# View order.created topic messages
docker-compose exec kafka kafka-console-consumer \
  --topic order.created \
  --from-beginning \
  --bootstrap-server localhost:9092

# View payment.completed topic messages
docker-compose exec kafka kafka-console-consumer \
  --topic payment.completed \
  --from-beginning \
  --bootstrap-server localhost:9092
```

## Environment Variables

### Order Service

```bash
export SERVER_PORT=8081
export DATABASE_URL=order-service.db
export KAFKA_BROKER=localhost:9092
```

### Payment Service

```bash
export SERVER_PORT=8082
export DATABASE_URL=payment-service.db
export KAFKA_BROKER=localhost:9092
export CONSUMER_GROUP=payment-service
```

## Cleanup

### Stop All Services

```bash
# Stop Kafka
make kafka-down

# Stop services (Ctrl+C in terminals)
```

### Clean Up Databases and Build Artifacts

```bash
make clean
```

### Complete Cleanup

```bash
# Stop everything
make kafka-down

# Remove databases
rm -f order-service/*.db
rm -f payment-service/*.db

# Remove build artifacts
rm -f order-service/order-service
rm -f payment-service/payment-service
```

## Troubleshooting

### Service Won't Start

```bash
# Check if ports are available
lsof -i :8081  # Order Service
lsof -i :8082  # Payment Service
lsof -i :9092  # Kafka
lsof -i :8080  # Kafka UI
```

### Kafka Connection Issues

```bash
# Check Kafka status
docker-compose ps

# Check Kafka logs
docker-compose logs kafka

# Restart Kafka
make kafka-down
make kafka-up
```

### Database Issues

```bash
# Remove old databases and restart
rm -f order-service/order-service.db
rm -f payment-service/payment-service.db
```

## Next Steps

Now that you have the system running:

1. [Explore the Code](./order-service.md) - Understand how the Order Service works
2. [Explore the Code](./payment-service.md) - Understand how the Payment Service works
3. [Understand the Data Flow](./data-flow.md) - Learn how events flow through the system
4. [Learn Kafka](./kafka-setup.md) - Deep dive into Kafka configuration

## Learning Exercises

Try these exercises to deepen your understanding:

1. **Add Order Status Update**: Modify Order Service to consume `payment.completed` events and auto-update order status

2. **Add Retry Logic**: Implement exponential backoff for failed payments

3. **Multiple Payment Instances**: Run multiple Payment Service instances to see partition assignment

4. **Add Dead Letter Queue**: Handle failed payments by sending to a `payment.failed` topic

5. **Add Authentication**: Add JWT authentication between services

