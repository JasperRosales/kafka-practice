package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"order-service/config"
	"order-service/controller"
	"order-service/kafka"
	"order-service/models"
	"order-service/repository"
	"order-service/route"
	"order-service/service"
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
	if err := db.AutoMigrate(&models.Order{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	log.Println("✅ Database initialized successfully")

	// Initialize Kafka producer
	producer := kafka.NewOrderProducer(cfg.KafkaBroker)
	defer producer.Close()

	// Initialize layers
	orderRepo := repository.NewOrderRepository(db)
	orderService := service.NewOrderService(orderRepo, producer)
	orderController := controller.NewOrderController(orderService)

	// Initialize Gin router
	router := gin.Default()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Setup routes
	route.SetupRoutes(router, orderController)

	// Start server
	log.Printf("🚀 Starting Order Service on port %s", cfg.ServerPort)
	log.Printf("📋 Available endpoints:")
	log.Printf("   POST   /api/v1/orders          - Create new order")
	log.Printf("   GET    /api/v1/orders          - List all orders")
	log.Printf("   GET    /api/v1/orders/:id      - Get order by ID")
	log.Printf("   PATCH  /api/v1/orders/:id/status - Update order status")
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

	log.Println("Shutting down server...")
}
