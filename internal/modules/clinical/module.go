package clinical

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"caring-touch/internal/shared/cache"
	"caring-touch/internal/shared/events"
)

// Module represents the clinical module
type Module struct {
	// TODO: Add service and handler
}

// Config holds module dependencies
type Config struct {
	DB       *sql.DB
	Cache    *cache.Client
	EventBus *events.Bus
}

// NewModule creates a new clinical module
func NewModule(cfg Config) *Module {
	// TODO: Initialize repository, service, handler for EHR, prescriptions, consultations
	return &Module{}
}

// RegisterRoutes registers HTTP routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	clinical := router.Group("/clinical")
	{
		// EHR routes
		clinical.GET("/ehr/:patient_id", func(c *gin.Context) {
			c.JSON(501, gin.H{"error": "Not implemented yet"})
		})

		// Prescription routes
		clinical.POST("/prescriptions", func(c *gin.Context) {
			c.JSON(501, gin.H{"error": "Not implemented yet"})
		})
		clinical.GET("/prescriptions/:id", func(c *gin.Context) {
			c.JSON(501, gin.H{"error": "Not implemented yet"})
		})

		// Consultation routes
		clinical.POST("/consultations", func(c *gin.Context) {
			c.JSON(501, gin.H{"error": "Not implemented yet"})
		})
	}
}
