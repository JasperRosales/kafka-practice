package route

import (
	"github.com/gin-gonic/gin"

	"order-service/controller"
)

// SetupRoutes configures all HTTP routes
func SetupRoutes(router *gin.Engine, ctrl *controller.OrderController) {
	// Health check
	router.GET("/health", controller.HealthCheck)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		orders := v1.Group("/orders")
		{
			orders.POST("", ctrl.CreateOrder)
			orders.GET("", ctrl.GetOrders)
			orders.GET("/:id", ctrl.GetOrder)
			orders.PATCH("/:id/status", ctrl.UpdateOrderStatus)
		}
	}
}
