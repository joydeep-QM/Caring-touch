package auth

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"caring-touch/internal/shared/cache"
	"caring-touch/internal/shared/config"
	"caring-touch/internal/shared/events"
)

// Module represents the auth module
type Module struct {
	service *Service
	handler *Handler
}

// Config holds module dependencies
type Config struct {
	DB       *sql.DB
	Cache    *cache.Client
	EventBus *events.Bus
	JWTCfg   config.JWTConfig
}

// NewModule creates a new auth module
func NewModule(cfg Config) *Module {
	repo := NewRepository(cfg.DB)
	service := NewService(repo, cfg.Cache, cfg.EventBus, cfg.JWTCfg)
	handler := NewHandler(service)

	return &Module{
		service: service,
		handler: handler,
	}
}

// RegisterPublicRoutes registers public HTTP routes (no auth required)
func (m *Module) RegisterPublicRoutes(router *gin.RouterGroup) {
	auth := router.Group("/auth")
	{
		auth.POST("/register", m.handler.Register)
		auth.POST("/login", m.handler.Login)
		auth.POST("/refresh", m.handler.RefreshToken)
	}
}

// RegisterProtectedRoutes registers protected HTTP routes (auth required)
func (m *Module) RegisterProtectedRoutes(router *gin.RouterGroup) {
	auth := router.Group("/auth")
	auth.Use(m.handler.AuthMiddleware())
	{
		auth.GET("/profile", m.handler.GetProfile)
		auth.POST("/logout", m.handler.Logout)
	}
}

// Service returns the auth service for use by other modules
func (m *Module) Service() *Service {
	return m.service
}

// AuthMiddleware returns the authentication middleware
func (m *Module) AuthMiddleware() gin.HandlerFunc {
	return m.handler.AuthMiddleware()
}

// RoleMiddleware returns the role-based authorization middleware
func (m *Module) RoleMiddleware(roles ...string) gin.HandlerFunc {
	return m.handler.RoleMiddleware(roles...)
}
