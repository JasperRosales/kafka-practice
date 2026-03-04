package controller

import (
	"net/http"
	"strconv"

	"payment-service/service"

	"github.com/gin-gonic/gin"
)

// PaymentController handles HTTP requests for payments
type PaymentController struct {
	service *service.PaymentService
}

// NewPaymentController creates a new payment controller
func NewPaymentController(service *service.PaymentService) *PaymentController {
	return &PaymentController{service: service}
}

// GetPayments handles GET /payments
func (c *PaymentController) GetPayments(ctx *gin.Context) {
	payments, err := c.service.GetAllPayments()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"count":    len(payments),
		"payments": payments,
	})
}

// GetPayment handles GET /payments/:id
func (c *PaymentController) GetPayment(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid payment id"})
		return
	}

	payment, err := c.service.GetPaymentByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}

	ctx.JSON(http.StatusOK, payment)
}

// HealthCheck handles GET /health
func HealthCheck(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "payment-service",
	})
}
