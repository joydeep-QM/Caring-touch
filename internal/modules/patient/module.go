package patient

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"caring-touch/internal/shared/cache"
	"caring-touch/internal/shared/events"
)

// Module represents the patient module
type Module struct {
	// TODO: Add service and handler
}

// Config holds module dependencies
type Config struct {
	DB       *sql.DB
	Cache    *cache.Client
	EventBus *events.Bus
}

// NewModule creates a new patient module
func NewModule(cfg Config) *Module {
	// TODO: Initialize repository, service, handler
	return &Module{}
}

// RegisterRoutes registers HTTP routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	patients := router.Group("/patients")
	{
		// TODO: Implement patient routes
		patients.GET("/:id", func(c *gin.Context) {
			c.JSON(501, gin.H{"error": "Not implemented yet"})
		})
	}
}
