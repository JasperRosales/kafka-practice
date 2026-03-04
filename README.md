# Kafka Practice Project - Order & Payment System

This is a comprehensive practice project to learn Kafka for asynchronous messaging between microservices.

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│                           KAFKA CLUSTER                                  │
│                                                                         │
│    ┌─────────────────┐           ┌─────────────────┐                   │
│    │ order.created   │           │ payment.completed│                  │
│    │     Topic       │           │     Topic        │                  │
│    └────────┬────────┘           └────────▲────────┘                   │
│             │                             │                              │
└─────────────┼─────────────────────────────┼─────────────────────────────┘
              │                             │
              │ 1. Order Service publishes  │ 4. Payment Service publishes
              │    order.created event       │    payment.completed event
              ▼                             │
┌─────────────────────────┐           ┌─────────────────────────┐
│    ORDER SERVICE        │           │    PAYMENT SERVICE      │
│    (Port: 8081)         │           │    (Port: 8082)         │
│                         │           │                         │
│  - Create Order         │           │  - Consume order.created│
│  - List Orders          │──────────▶│  - Process Payment       │
│  - Update Status        │  Kafka    │  - Publish payment.completed│
│  - Publish to Kafka     │           │  - List Payments        │
└────────┬────────────────┘           └────────┬────────────────┘
         │                                   │
         ▼                                   ▼
┌─────────────────────────┐           ┌─────────────────────────┐
│   SQLite Database       │           │   SQLite Database       │
│   orders table          │           │   payments table        │
└─────────────────────────┘           └─────────────────────────┘
```

## 📚 What You'll Learn

### Kafka Fundamentals
1. **Topics** - Named feed/category for messages
2. **Producers** - Publish messages to topics
3. **Consumers** - Subscribe to topics and read messages
4. **Partitions** - Subdivide topics for parallelism
5. **Consumer Groups** - Multiple consumers sharing work
6. **Offsets** - Track processed messages
7. **Brokers** - Kafka servers that store messages

### Key Concepts Demonstrated
- **Event-Driven Architecture** - Services communicate via events
- **Loose Coupling** - Order Service doesn't know about Payment Service
- **Scalability** - Multiple consumer instances can process in parallel
- **Fault Tolerance** - Messages persist until processed
- **Asynchronous Processing** - Clients don't wait for downstream processing

## 🚀 Quick Start

### Prerequisites
- Go 1.21+
- Docker & Docker Compose

### Step 1: Start Kafka (using Docker)

```bash
# Start Kafka and related services
docker-compose up -d

# Check if Kafka is running
docker-compose ps

# Access Kafka UI (optional)
# Open http://localhost:8080 in your browser
```

### Step 2: Setup Order Service

```bash
cd order-service

# Download dependencies
go mod tidy

# Run the service
go run main.go
```

### Step 3: Setup Payment Service

```bash
cd payment-service

# Download dependencies
go mod tidy

# Run the service (in a new terminal)
go run main.go
```

## 📡 API Endpoints

### Order Service (Port 8081)

```bash
# Create a new order
POST http://localhost:8081/api/v1/orders
Content-Type: application/json

{
    "customer_id": 1,
    "product_name": "Laptop",
    "quantity": 1,
    "unit_price": 999.99
}

# Get all orders
GET http://localhost:8081/api/v1/orders

# Get order by ID
GET http://localhost:8081/api/v1/orders/1

# Update order status
PATCH http://localhost:8081/api/v1/orders/1/status
Content-Type: application/json

{
    "status": "paid"
}

# Health check
GET http://localhost:8081/health
```

### Payment Service (Port 8082)

```bash
# Get all payments
GET http://localhost:8082/api/v1/payments

# Get payment by ID
GET http://localhost:8082/api/v1/payments/1

# Health check
GET http://localhost:8082/health
```

## 🔄 How It Works (Step by Step)

### 1. Create Order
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

### 2. What Happens Internally

```
Order Service                          Kafka                         Payment Service
    │                                      │                                │
    │  1. Save order to SQLite            │                                │
    │     Status: "pending"               │                                │
    │                                      │                                │
    │  2. Create OrderCreatedEvent        │                                │
    │     {order_id, customer_id,         │                                │
    │      amount, product_name, ...}     │                                │
    │                                      │                                │
    │ ──────────────────────────────────▶  │                                │
    │     Publish to "order.created"      │                                │
    │     Topic                            │                                │
    │                                      │ ─────────────────────────────▶ │
    │                                      │     Consume from               │
    │                                      │     "order.created"            │
    │                                      │                                │
    │                                      │     3. Process Payment         │
    │                                      │        (simulate 2s delay)     │
    │                                      │                                │
    │                                      │     4. Save to SQLite          │
    │                                      │        Status: "completed"     │
    │                                      │                                │
    │                                      │     5. Create PaymentCompletedEvent
    │                                      │                                │
    │ ◀────────────────────────────────── │                                │
    │     Publish to "payment.completed"  │                                │
    │                                      │                                │
    │  6. (Optional) Update order status  │                                │
    │     to "paid"                       │                                │
```

### 3. Check Results
```bash
# Check orders
curl http://localhost:8081/api/v1/orders

# Check payments
curl http://localhost:8082/api/v1/payments

# Watch Kafka UI
# Open http://localhost:8080
```

## 🧪 Testing the Flow

### Test Case 1: Normal Flow
1. Create order → Order saved with "pending" status
2. Kafka message published → Payment Service consumes
3. Payment processed → Status becomes "completed"
4. Check both services to verify data

### Test Case 2: Multiple Orders
1. Create multiple orders quickly
2. Observe how Payment Service processes them
3. Check Kafka partitions (if using multiple)

### Test Case 3: Restart Payment Service
1. Create orders while Payment Service is running
2. Stop Payment Service (Ctrl+C)
3. Create more orders
4. Restart Payment Service
5. Observe it processes missed orders (Kafka retention!)

## 📁 Project Structure

```
kafka-practice/
├── docker-compose.yml          # Kafka + Zookeeper + Kafka UI
├── README.md                   # This file
├── TODO.md                     # Development notes
│
├── order-service/              # Order Service
│   ├── go.mod                  # Go module definition
│   ├── go.sum                  # Dependency checksums
│   ├── main.go                 # Application code
│   └── order-service.db        # SQLite database (created on run)
│
└── payment-service/            # Payment Service
    ├── go.mod                  # Go module definition
    ├── go.sum                  # Dependency checksums
    ├── main.go                 # Application code
    └── payment-service.db      # SQLite database (created on run)
```

## 🔧 Configuration

### Kafka Connection
Both services connect to `localhost:9092` by default. To change:

```go
// In main.go
kafkaBroker := "localhost:9092"  // Change this
```

### Database Path
Default is SQLite file in current directory. To change:

```go
// In main.go
dbPath := "order-service.db"  // Change this
```

## 🛠️ Common Issues

### Kafka Connection Refused
```bash
# Check Kafka is running
docker-compose ps

# Check Kafka logs
docker-compose logs kafka
```

### Topic Not Found
```bash
# Create topic manually
docker-compose exec kafka kafka-topics --create \
  --topic order.created \
  --bootstrap-server localhost:9092 \
  --partitions 1 \
  --replication-factor 1

# List topics
docker-compose exec kafka kafka-topics --list \
  --bootstrap-server localhost:9092
```

### Port Already in Use
```bash
# Check what's using the port
lsof -i :8081

# Kill process or change port in main.go
```

## 🎓 Learning Exercises

1. **Add Order Service Consumer**: Modify Order Service to consume `payment.completed` events and auto-update order status to "paid"

2. **Add Dead Letter Queue**: Handle failed payments by sending to a `payment.failed` topic

3. **Add Retry Logic**: Implement exponential backoff for failed payments

4. **Multiple Payment Services**: Run multiple instances to see partition assignment

5. **Add Order Items**: Expand the data model to support multiple items per order

6. **Add Authentication**: Add JWT auth between services

## 📖 Further Reading

- [Kafka Documentation](https://kafka.apache.org/documentation/)
- [Kafka Go Client](https://github.com/segmentio/kafka-go)
- [Gin Web Framework](https://gin-gonic.com/docs/)
- [GORM Guide](https://gorm.io/docs/)
- [Event-Driven Architecture](https://martinfowler.com/articles/201701-event-driven.html)

## 🧹 Cleanup

```bash
# Stop all services
docker-compose down

# Remove databases (optional)
rm order-service/*.db
rm payment-service/*.db
```

## 📝 License

MIT License - Feel free to use for learning!

