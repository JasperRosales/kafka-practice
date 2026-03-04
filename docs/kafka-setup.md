# Kafka Setup & Tutorial

This document provides a comprehensive guide to setting up and using Kafka for this project.

## Overview

Apache Kafka is a distributed event streaming platform used in this project for asynchronous communication between the Order Service and Payment Service.

```
┌─────────────────────────────────────────────────────────────────────────┐
│                           KAFKA CLUSTER                                 │
│                                                                         │
│    ┌─────────────────┐           ┌─────────────────┐                    │
│    │ order.created   │           │ payment.complete│                    │
│    │     Topic       │           │     Topic       │                    │
│    └────────┬────────┘           └────────▲────────┘                    │
│             │                             │                             │
└─────────────┼─────────────────────────────┼─────────────────────────────┘
              │                             │
              ▼                             │
┌─────────────────────────┐           ┌─────────────────────────┐
│    ORDER SERVICE        │           │    PAYMENT SERVICE      │
│    Producer             │           │    Consumer             │
└─────────────────────────┘           └─────────────────────────┘
```

## Prerequisites

- Docker 20.10+
- Docker Compose 2.0+
- 4GB RAM available for Docker

## Docker Compose Configuration

### Services Used

| Service | Image | Port | Description |
|---------|-------|------|-------------|
| Zookeeper | confluentinc/cp-zookeeper:7.5.0 | 2181 | Kafka requires Zookeeper for metadata |
| Kafka | confluentinc/cp-kafka:7.5.0 | 9092, 29092 | Main Kafka broker |
| Kafka UI | provectuslabs/kafka-ui:latest | 8080 | Web UI for monitoring |

### Starting Kafka

```bash
# Start all Kafka services
docker-compose up -d

# Verify services are running
docker-compose ps
```

Expected output:
```
NAME                IMAGE                              COMMAND                SERVICE
kafka               confluentinc/cp-kafka:7.5.0       /etc/confluent/dock…   kafka
kafka-ui            provectuslabs/kafka-ui:latest     /etc/kafka/docker-e…   kafka-ui
zookeeper           confluentinc/cp-zookeeper:7.5.0   /etc/confluent/dock…   zookeeper
```

### Stopping Kafka

```bash
# Stop all services (keeps data)
docker-compose stop

# Stop and remove containers
docker-compose down

# Stop and remove volumes (deletes all data)
docker-compose down -v
```

## Kafka Topics

### Topics Created

This project uses two Kafka topics:

1. **order.created** - Published by Order Service when a new order is created
2. **payment.completed** - Published by Payment Service when payment is processed

### Topic Configuration

| Property | Value | Description |
|----------|-------|-------------|
| Partitions | 1 | Number of partitions for parallelism |
| Replication Factor | 1 | Number of replicas (development) |
| Retention | 24 hours | How long messages are kept |
| Auto Create | true | Topics created automatically |

### Managing Topics

```bash
# List all topics
docker-compose exec kafka kafka-topics --list --bootstrap-server localhost:9092

# Create a topic manually
docker-compose exec kafka kafka-topics --create \
  --topic my-topic \
  --bootstrap-server localhost:9092 \
  --partitions 1 \
  --replication-factor 1

# Describe a topic
docker-compose exec kafka kafka-topics --describe \
  --topic order.created \
  --bootstrap-server localhost:9092

# Delete a topic
docker-compose exec kafka kafka-topics --delete \
  --topic my-topic \
  --bootstrap-server localhost:9092
```

## Kafka UI (Kafka UI)

A web-based UI is provided for monitoring Kafka.

### Accessing Kafka UI

Open your browser and navigate to: **http://localhost:8080**

### Features

- **Topics List**: View all topics and their partitions
- **Topic Details**: View messages, consumer groups, configuration
- **Consumers**: Monitor consumer lag and offset positions
- **Messages**: Browse and search messages in topics
- **Schema Registry**: View Avro schemas (if configured)

## Kafka Concepts

### Producers

Producers are applications that publish messages to Kafka topics.

```go
// Example: Order Service Producer
writer := &kafka.Writer{
    Addr:     kafka.TCP("localhost:9092"),
    Topic:    "order.created",
    Balancer: &kafka.LeastBytes{},
}
```

### Consumers

Consumers are applications that subscribe to topics and read messages.

```go
// Example: Payment Service Consumer
reader := kafka.NewReader(kafka.ReaderConfig{
    Brokers:  []string{"localhost:9092"},
    GroupID:  "payment-service",
    Topic:    "order.created",
    MinBytes: 10e3,
    MaxBytes: 10e6,
})
```

### Consumer Groups

Multiple consumers can form a consumer group to share the work of processing messages.

```
┌─────────────────────────────────────────────────────────┐
│                   Consumer Group                        │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐      │
│  │ Consumer 1  │  │ Consumer 2  │  │ Consumer 3  │      │
│  │ Partition 0 │  │ Partition 1 │  │ Partition 2 │      │
│  └─────────────┘  └─────────────┘  └─────────────┘      │
└─────────────────────────────────────────────────────────┘
```

### Offsets

Offsets track the position of a consumer within a partition.

- **Current Offset**: Last processed message
- **Committed Offset**: Last saved position
- **Consumer Lag**: Difference between latest and processed

## Troubleshooting

### Connection Issues

```bash
# Check Kafka logs
docker-compose logs kafka

# Check if Kafka is ready
docker-compose exec kafka kafka-broker-api-versions --bootstrap-server localhost:9092
```

### Common Errors

#### Connection Refused

```
dial tcp: lookup kafka on 127.0.0.53:53: no such host
```

**Solution**: Ensure Docker network is properly configured. Check `docker-compose.yml`.

#### Topic Not Found

```
Topic authorization failed
```

**Solution**: Topics are auto-created. If not, create manually:
```bash
docker-compose exec kafka kafka-topics --create \
  --topic order.created \
  --bootstrap-server localhost:9092 \
  --partitions 1 \
  --replication-factor 1
```

#### Consumer Group Issues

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
```

## Testing Kafka

### Produce Test Messages

```bash
# Produce messages to order.created topic
docker-compose exec kafka kafka-console-producer \
  --topic order.created \
  --bootstrap-server localhost:9092

# Enter JSON message:
# {"order_id":1,"customer_id":1,"product_name":"Test","quantity":1,"total_price":99.99,"timestamp":"2024-01-01T00:00:00Z"}
```

### Consume Test Messages

```bash
# Consume messages from order.created topic
docker-compose exec kafka kafka-console-consumer \
  --topic order.created \
  --from-beginning \
  --bootstrap-server localhost:9092
```

## Performance Tuning

### Development Settings

In `docker-compose.yml`:

```yaml
KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR: 1
KAFKA_AUTO_CREATE_TOPICS_ENABLE: "true"
KAFKA_LOG_RETENTION_HOURS: 24
KAFKA_LOG_SEGMENT_BYTES: 1073741824
KAFKA_NUM_PARTITIONS: 1
```

### Production Considerations

1. **Replication Factor**: Set to 3 for fault tolerance
2. **Partitions**: Scale based on consumer count
3. **Retention**: Adjust based on business requirements
4. **Compression**: Enable Snappy or LZ4 for compression
5. **Monitoring**: Add Prometheus metrics exporter

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `KAFKA_BROKER_ID` | 1 | Unique broker ID |
| `KAFKA_ZOOKEEPER_CONNECT` | zookeeper:2181 | Zookeeper connection |
| `KAFKA_ADVERTISED_LISTENERS` | PLAINTEXT://kafka:29092,PLAINTEXT_HOST://localhost:9092 | Listener addresses |
| `KAFKA_LISTENER_SECURITY_PROTOCOL_MAP` | PLAINTEXT:PLAINTEXT,PLAINTEXT_HOST:PLAINTEXT | Security protocol |
| `KAFKA_INTER_BROKER_LISTENER_NAME` | PLAINTEXT | Inter-broker listener |
| `KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR` | 1 | Replication factor |
| `KAFKA_AUTO_CREATE_TOPICS_ENABLE` | true | Auto-create topics |

## Next Steps

- [Data Flow Documentation](./data-flow.md) - Understand how data flows between services
- [Order Service](./order-service.md) - Learn about the Order Service
- [Payment Service](./payment-service.md) - Learn about the Payment Service

