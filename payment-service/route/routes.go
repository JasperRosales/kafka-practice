package route

import (
	"github.com/gin-gonic/gin"

	"payment-service/controller"
)

// SetupRoutes configures all HTTP routes
func SetupRoutes(router *gin.Engine, ctrl *controller.PaymentController) {
	// Health check
	router.GET("/health", controller.HealthCheck)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		payments := v1.Group("/payments")
		{
			payments.GET("", ctrl.GetPayments)
			payments.GET("/:id", ctrl.GetPayment)
		}
	}
}
