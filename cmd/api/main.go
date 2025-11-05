package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"caring-touch/internal/modules/auth"
	"caring-touch/internal/modules/clinical"
	"caring-touch/internal/modules/notification"
	"caring-touch/internal/modules/patient"
	"caring-touch/internal/modules/payment"
	"caring-touch/internal/modules/scheduling"
	"caring-touch/internal/shared/cache"
	"caring-touch/internal/shared/config"
	"caring-touch/internal/shared/database"
	"caring-touch/internal/shared/events"
	"caring-touch/internal/shared/logger"
	"caring-touch/internal/shared/middleware"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log, err := logger.New(cfg.Server.LogLevel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	log.Info("Starting Caring Touch API",
		zap.String("version", "0.1.0"),
		zap.String("env", cfg.Server.Env),
		zap.String("port", cfg.Server.Port),
	)

	// Connect to PostgreSQL
	db, err := database.Connect(cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()
	log.Info("Connected to PostgreSQL database")

	// Connect to Redis
	redisClient, err := cache.NewClient(cfg.Redis)
	if err != nil {
		log.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisClient.Close()
	log.Info("Connected to Redis cache")

	// Initialize event bus
	eventBus := events.NewBus(log)
	log.Info("Initialized in-process event bus")

	// Initialize modules
	log.Info("Initializing modules...")

	authModule := auth.NewModule(auth.Config{
		DB:       db.DB,
		Cache:    redisClient,
		EventBus: eventBus,
		JWTCfg:   cfg.JWT,
	})
	log.Info("Auth module initialized")

	schedulingModule := scheduling.NewModule(scheduling.Config{
		DB:       db.DB,
		Cache:    redisClient,
		EventBus: eventBus,
	})
	log.Info("Scheduling module initialized")

	clinicalModule := clinical.NewModule(clinical.Config{
		DB:       db.DB,
		Cache:    redisClient,
		EventBus: eventBus,
	})
	log.Info("Clinical module initialized")

	patientModule := patient.NewModule(patient.Config{
		DB:       db.DB,
		Cache:    redisClient,
		EventBus: eventBus,
	})
	log.Info("Patient module initialized")

	paymentModule := payment.NewModule(payment.Config{
		DB:             db.DB,
		EventBus:       eventBus,
		RazorpayKey:    cfg.Payment.RazorpayKeyID,
		RazorpaySecret: cfg.Payment.RazorpayKeySecret,
	})
	log.Info("Payment module initialized")

	notificationModule := notification.NewModule(notification.Config{
		EventBus:          eventBus,
		TwilioAccountSID:  cfg.SMS.TwilioAccountSID,
		TwilioAuthToken:   cfg.SMS.TwilioAuthToken,
		SendGridAPIKey:    cfg.Email.SendGridAPIKey,
		FirebaseCredsPath: cfg.Push.FirebaseCredentialsPath,
	})
	log.Info("Notification module initialized")

	// Set Gin mode
	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize HTTP router
	router := gin.New()

	// Global middleware
	router.Use(middleware.Logger(log))
	router.Use(middleware.Recovery(log))
	router.Use(middleware.CORS(cfg.CORS))

	// Health check endpoints
	router.GET("/health", healthCheck(db, redisClient))
	router.GET("/ready", readinessCheck(db, redisClient))

	// API v1 routes
	v1 := router.Group("/api/v1")

	// Public routes (no authentication required)
	authModule.RegisterPublicRoutes(v1)

	// Protected routes (authentication required)
	protected := v1.Group("")
	protected.Use(authModule.AuthMiddleware())
	{
		authModule.RegisterProtectedRoutes(protected)
		schedulingModule.RegisterRoutes(protected)
		clinicalModule.RegisterRoutes(protected)
		patientModule.RegisterRoutes(protected)
		paymentModule.RegisterRoutes(protected)
	}

	log.Info("HTTP routes registered")

	// Start HTTP server
	srv := &http.Server{
		Addr:           ":" + cfg.Server.Port,
		Handler:        router,
		ReadTimeout:    15 * time.Second,
		WriteTimeout:   15 * time.Second,
		IdleTimeout:    60 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}

	// Start server in a goroutine
	go func() {
		log.Info("Starting HTTP server", zap.String("address", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	log.Info("Received shutdown signal", zap.String("signal", sig.String()))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown", zap.Error(err))
	}

	log.Info("Server exited gracefully")
}

// healthCheck returns a handler for basic health checks
func healthCheck(db *database.DB, cache *cache.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"time":   time.Now().Format(time.RFC3339),
		})
	}
}

// readinessCheck returns a handler for readiness probe (checks dependencies)
func readinessCheck(db *database.DB, cache *cache.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		// Check database
		if err := db.Health(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "unavailable",
				"reason": "database unhealthy",
			})
			return
		}

		// Check cache
		if err := cache.Health(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "unavailable",
				"reason": "cache unhealthy",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "ready",
			"time":   time.Now().Format(time.RFC3339),
		})
	}
}
