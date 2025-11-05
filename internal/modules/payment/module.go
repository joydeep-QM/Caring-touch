package payment

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"caring-touch/internal/shared/events"
)

// Module represents the payment module
type Module struct {
	// TODO: Add service and handler
}

// Config holds module dependencies
type Config struct {
	DB             *sql.DB
	EventBus       *events.Bus
	RazorpayKey    string
	RazorpaySecret string
}

// NewModule creates a new payment module
func NewModule(cfg Config) *Module {
	// TODO: Initialize repository, service, handler
	return &Module{}
}

// RegisterRoutes registers HTTP routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	payments := router.Group("/payments")
	{
		// TODO: Implement payment routes
		payments.POST("/initiate", func(c *gin.Context) {
			c.JSON(501, gin.H{"error": "Not implemented yet"})
		})
		payments.POST("/webhook", func(c *gin.Context) {
			c.JSON(501, gin.H{"error": "Not implemented yet"})
		})
	}
}
