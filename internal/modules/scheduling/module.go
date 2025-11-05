package scheduling

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"caring-touch/internal/shared/cache"
	"caring-touch/internal/shared/events"
)

// Module represents the scheduling module
type Module struct {
	service *Service
	handler *Handler
}

// Config holds module dependencies
type Config struct {
	DB       *sql.DB
	Cache    *cache.Client
	EventBus *events.Bus
}

// NewModule creates a new scheduling module
func NewModule(cfg Config) *Module {
	repo := NewRepository(cfg.DB)
	service := NewService(repo, cfg.Cache, cfg.EventBus)
	handler := NewHandler(service)

	return &Module{
		service: service,
		handler: handler,
	}
}

// RegisterRoutes registers HTTP routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	appointments := router.Group("/appointments")
	{
		appointments.POST("", m.handler.CreateAppointment)
		appointments.GET("/:id", m.handler.GetAppointment)
		appointments.PUT("/:id", m.handler.UpdateAppointment)
		appointments.DELETE("/:id", m.handler.CancelAppointment)
		appointments.GET("/availability", m.handler.GetAvailability)
	}
}

// Service returns the scheduling service
func (m *Module) Service() *Service {
	return m.service
}
