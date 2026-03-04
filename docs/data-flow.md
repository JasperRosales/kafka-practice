# Data Flow Documentation

This document describes how data flows through the Kafka-based order and payment system.

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           SYSTEM ARCHITECTURE                                │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                         KAFKA CLUSTER                                │    │
│  │                                                                      │    │
│  │   ┌──────────────────────┐       ┌───────────────────────────┐     │    │
│  │   │    order.created    │       │   payment.completed       │     │    │
│  │   │    (Topic)           │       │   (Topic)                 │     │    │
│  │   │                      │       │                           │     │    │
│  │   │  Partition: 0       │       │   Partition: 0            │     │    │
│  │   │  Retention: 24h      │       │   Retention: 24h           │     │    │
│  │   └──────────┬──────────┘       └─────────────┬─────────────┘     │    │
│  │              │                                │                   │    │
│  └──────────────┼────────────────────────────────┼───────────────────┘    │
│                 │                                │                         │
│                 │ 1. Produce                    │ 4. Produce              │
│                 ▼                                │                         │
│  ┌────────────────────────────┐                 │                         │
│  │     ORDER SERVICE          │                 │                         │
│  │     (Port: 8081)           │                 │                         │
│  │                            │                 │                         │
│  │  ┌─────────────────────┐   │                 │                         │
│  │  │  HTTP API          │   │                 │                         │
│  │  │  POST /orders      │───┼───────────────────┘                         │
│  │  └─────────────────────┘   │                                           │
│  │            │               │                                           │
│  │            ▼               │                                           │
│  │  ┌─────────────────────┐   │      ┌─────────────────────────────┐       │
│  │  │  Business Logic     │   │      │     PAYMENT SERVICE        │       │
│  │  │  - Validate        │   │      │     (Port: 8082)            │       │
│  │  │  - Calculate price │   │      │                             │       │
│  │  │  - Save to DB      │   │      │  ┌─────────────────────┐   │       │
│  │  └─────────────────────┘   │      │  │  Kafka Consumer     │   │       │
│  │            │               │      │  │  order.created      │───┼───┐   │
│  │            ▼               │      │  └─────────────────────┘   │   │   │
│  │  ┌─────────────────────┐   │      │            │               │   │   │
│  │  │  Kafka Producer    │   │      │            ▼               │   │   │
│  │  │  order.created     │───┘      │  ┌─────────────────────┐   │   │   │
│  │  └─────────────────────┘          │  │  Business Logic     │   │   │   │
│  └────────────────────────────┘      │  │  - Process payment │   │   │   │
│                                       │  │  - Save to DB      │   │   │   │
│                                       │  └─────────────────────┘   │   │   │
│                                       │            │               │   │   │
│                                       │            ▼               │   │   │
│                                       │  ┌─────────────────────┐   │   │   │
│                                       │  │  Kafka Producer    │   │   │   │
│                                       │  │  payment.completed │───┘   │   │
│                                       │  └─────────────────────┘       │   │
│                                       └───────────────────────────────┘   │
│                                                                              │
│  ┌────────────────────────┐           ┌────────────────────────────┐        │
│  │   SQLite Database      │           │   SQLite Database          │        │
│  │   orders table         │           │   payments table           │        │
│  └────────────────────────┘           └────────────────────────────┘        │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Event Flow

### Complete Order-to-Payment Flow

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           SEQUENCE DIAGRAM                                   │
│                                                                              │
│  Client              Order Service          Kafka              Payment Svc   │
│    │                      │                   │                    │          │
│    │  POST /orders        │                   │                    │          │
│    │─────────────────────>│                   │                    │          │
│    │                      │                   │                    │          │
│    │  1. Validate         │                   │                    │          │
│    │  2. Calculate price  │                   │                    │          │
│    │  3. Save to DB       │                   │                    │          │
│    │      (status=pending)│                   │                    │          │
│    │                      │                   │                    │          │
│    │  4. Create event     │                   │                    │          │
│    │     OrderCreatedEvent│                   │                    │          │
│    │─────────────────────>│                   │                    │          │
│    │                      │                   │                    │          │
│    │                      │  Publish to        │                    │          │
│    │                      │  order.created    │                    │          │
│    │                      │───────────────────>│                    │          │
│    │                      │                   │                    │          │
│    │  201 Created         │                   │                    │          │
│    │<─────────────────────│                   │                    │          │
│    │                      │                   │                    │          │
│    │                      │                   │  Consume event     │          │
│    │                      │                   │───────────────────>│          │
│    │                      │                   │                    │          │
│    │                      │                   │  5. Process        │          │
│    │                      │                   │     payment        │          │
│    │                      │                   │     (2s delay)     │          │
│    │                      │                   │                    │          │
│    │                      │                   │  6. Save payment   │          │
│    │                      │                   │     (status=completed)      │
│    │                      │                   │                    │          │
│    │                      │                   │  7. Create event   │          │
│    │                      │                   │     PaymentCompletedEvent   │
│    │                      │                   │                    │          │
│    │                      │                   │  Publish to        │          │
│    │                      │                   │  payment.completed │          │
│    │                      │                   │<───────────────────│          │
│    │                      │                   │                    │          │
│    └──────────────────────┴───────────────────┴────────────────────┘       │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Event Schemas

### OrderCreatedEvent

Published by **Order Service** to topic `order.created`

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

#### Fields

| Field | Type | Description |
|-------|------|-------------|
| `order_id` | uint | Unique order identifier |
| `customer_id` | uint | Customer who placed the order |
| `product_name` | string | Name of the product |
| `quantity` | int | Number of items ordered |
| `total_price` | float64 | Total order amount |
| `timestamp` | string | RFC3339 formatted timestamp |

#### Kafka Message Properties

| Property | Value |
|----------|-------|
| Topic | `order.created` |
| Key | Order ID (string) |
| Headers | `event_type: order_created`, `content_type: application/json` |

### PaymentCompletedEvent

Published by **Payment Service** to topic `payment.completed`

```json
{
  "order_id": 1,
  "payment_id": 1,
  "transaction_id": "20240115103045-1",
  "status": "completed",
  "timestamp": "2024-01-15T10:30:02Z"
}
```

#### Fields

| Field | Type | Description |
|-------|------|-------------|
| `order_id` | uint | Associated order ID |
| `payment_id` | uint | Unique payment identifier |
| `transaction_id` | string | Unique transaction reference |
| `status` | string | Payment status (completed/failed) |
| `timestamp` | string | RFC3339 formatted timestamp |

#### Kafka Message Properties

| Property | Value |
|----------|-------|
| Topic | `payment.completed` |
| Key | Order ID (string) |
| Headers | `event_type: payment_completed` |

## Database Schemas

### Orders Table

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint (PK) | Auto-increment ID |
| `customer_id` | uint | Foreign key to customer |
| `product_name` | string | Product name |
| `quantity` | int | Order quantity |
| `total_price` | float64 | Total price |
| `status` | string | Order status (pending/paid/shipped/delivered) |
| `created_at` | timestamp | Creation timestamp |
| `updated_at` | timestamp | Last update timestamp |

### Payments Table

| Column | Type | Description |
|--------|------|-------------|
| `id` | uint (PK) | Auto-increment ID |
| `order_id` | uint | Foreign key to order |
| `customer_id` | uint | Foreign key to customer |
| `amount` | float64 | Payment amount |
| `status` | string | Payment status (pending/completed/failed) |
| `payment_method` | string | Payment method used |
| `transaction_id` | string | Unique transaction reference |
| `processed_at` | timestamp | When payment was processed |
| `created_at` | timestamp | Creation timestamp |
| `updated_at` | timestamp | Last update timestamp |

## Data Consistency

### Eventual Consistency

The system uses eventual consistency:

1. **Order Created** → Order saved with `pending` status
2. **Event Published** → Kafka message sent asynchronously
3. **Payment Processed** → Payment saved with `completed` status
4. **Completion Event** → Optional: Order status can be updated to `paid`

### Idempotency

The system handles potential duplicate processing:

- Database constraints prevent duplicate payments (unique `transaction_id`)
- Consumer offset commits ensure at-least-once delivery
- Idempotency keys can be added for exactly-once semantics

### Failure Handling

| Scenario | Handling |
|----------|----------|
| Kafka down when publishing | Order saved, error logged, retry mechanism available |
| Payment processing fails | Error logged, can be retried on consumer restart |
| Duplicate events | Database constraints prevent duplicates |

## Message Flow Details

### Step 1: Create Order

```
Client Request: POST /api/v1/orders
{
    "customer_id": 1,
    "product_name": "Laptop",
    "quantity": 2,
    "unit_price": 999.99
}

Order Service:
1. Calculate total: 2 * 999.99 = 1999.98
2. Save to SQLite: status = "pending"
3. Generate OrderCreatedEvent
4. Publish to Kafka topic "order.created"
5. Return response with order details
```

### Step 2: Consume Order Event

```
Payment Service Kafka Consumer:
1. Subscribe to "order.created" topic
2. Receive OrderCreatedEvent message
 JSON to3. Deserialize struct
4. Process payment (2 second simulation)
5. Save Payment record to SQLite
6. Generate PaymentCompletedEvent
7. Publish to "payment.completed" topic
```

### Step 3: Optional - Update Order Status

```
Order Service (optional consumer):
1. Subscribe to "payment.completed" topic
2. Receive PaymentCompletedEvent
3. Update order status to "paid"
```

## Monitoring the Data Flow

### Using Kafka UI

1. Open http://localhost:8080
2. View messages in `order.created` topic
3. View messages in `payment.completed` topic
4. Check consumer groups and offsets

### Using API Calls

```bash
# Check orders
curl http://localhost:8081/api/v1/orders

# Check payments
curl http://localhost:8082/api/v1/payments
```

## Sequence Summary

| Step | Service | Action | Kafka Topic |
|------|---------|--------|--------------|
| 1 | Order Service | Receives HTTP POST /orders | - |
| 2 | Order Service | Saves order to SQLite (pending) | - |
| 3 | Order Service | Publishes OrderCreatedEvent | order.created |
| 4 | Payment Service | Consumes OrderCreatedEvent | order.created |
| 5 | Payment Service | Processes payment (2s) | - |
| 6 | Payment Service | Saves payment to SQLite | - |
| 7 | Payment Service | Publishes PaymentCompletedEvent | payment.completed |

## Next Steps

- [Kafka Setup](./kafka-setup.md) - Configure and run Kafka
- [Order Service](./order-service.md) - Order Service API details
- [Payment Service](./payment-service.md) - Payment Service details
- [Usage Guide](./usage.md) - Quick start and testing

