package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"payment-service/config"
	"payment-service/controller"
	"payment-service/kafka"
	"payment-service/models"
	"payment-service/repository"
	"payment-service/route"
	"payment-service/service"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := gorm.Open(sqlite.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto migrate
	if err := db.AutoMigrate(&models.Payment{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	log.Println("✅ Database initialized successfully")

	// Initialize Kafka producer
	producer := kafka.NewPaymentProducer(cfg.KafkaBroker)
	defer producer.Close()

	// Initialize layers
	paymentRepo := repository.NewPaymentRepository(db)
	paymentService := service.NewPaymentService(paymentRepo, producer)
	paymentController := controller.NewPaymentController(paymentService)

	// Initialize Kafka consumer
	consumer := kafka.NewPaymentConsumer(
		cfg.KafkaBroker,
		cfg.ConsumerGroup,
		"order.created",
		paymentService,
	)
	defer consumer.Close()

	// Create context for consumer
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start consuming in background
	go consumer.StartConsuming(ctx)

	// Initialize Gin router
	router := gin.Default()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Setup routes
	route.SetupRoutes(router, paymentController)

	// Start server
	log.Printf("🚀 Starting Payment Service on port %s", cfg.ServerPort)
	log.Printf("📥 Consuming from Kafka topic: order.created")
	log.Printf("📋 Available endpoints:")
	log.Printf("   GET    /api/v1/payments        - List all payments")
	log.Printf("   GET    /api/v1/payments/:id    - Get payment by ID")
	log.Printf("   GET    /health                 - Health check")

	go func() {
		if err := router.Run(":" + cfg.ServerPort); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down service...")
	cancel()
}
