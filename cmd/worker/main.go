package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"

	"caring-touch/internal/shared/config"
	"caring-touch/internal/shared/logger"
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

	log.Info("Starting Caring Touch Background Worker",
		zap.String("version", "0.1.0"),
		zap.String("env", cfg.Server.Env),
	)

	// Parse Redis URL for Asynq
	redisOpt, err := asynq.ParseRedisURI(cfg.Redis.URL)
	if err != nil {
		log.Fatal("Failed to parse Redis URL", zap.Error(err))
	}

	// Create Asynq server
	srv := asynq.NewServer(
		redisOpt,
		asynq.Config{
			Concurrency: cfg.Queue.Concurrency,
			Queues: map[string]int{
				"critical": cfg.Queue.QueueCritical,
				"default":  cfg.Queue.QueueDefault,
				"low":      cfg.Queue.QueueLow,
			},
			ErrorHandler: asynq.ErrorHandlerFunc(func(ctx interface{}, task *asynq.Task, err error) {
				log.Error("Task processing failed",
					zap.String("type", task.Type()),
					zap.Error(err),
				)
			}),
			Logger: NewAsynqLogger(log),
		},
	)

	// Create task handler multiplexer
	mux := asynq.NewServeMux()

	// Register task handlers
	// TODO: Implement task handlers for:
	// - notification:sms
	// - notification:email
	// - notification:push
	// - appointment:reminder
	// - prescription:delivery_status
	// - payment:settlement

	mux.HandleFunc("notification:sms", handleSendSMS(log))
	mux.HandleFunc("notification:email", handleSendEmail(log))
	mux.HandleFunc("notification:push", handleSendPush(log))
	mux.HandleFunc("appointment:reminder", handleAppointmentReminder(log))

	log.Info("Task handlers registered")

	// Start server in a goroutine
	go func() {
		log.Info("Starting background worker")
		if err := srv.Run(mux); err != nil {
			log.Fatal("Worker failed to start", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	log.Info("Received shutdown signal", zap.String("signal", sig.String()))

	// Graceful shutdown
	srv.Shutdown()

	log.Info("Worker exited gracefully")
}

// Task handlers (placeholder implementations)

func handleSendSMS(log *zap.Logger) func(ctx interface{}, task *asynq.Task) error {
	return func(ctx interface{}, task *asynq.Task) error {
		log.Info("Processing SMS task",
			zap.String("task_id", task.Type()),
		)
		// TODO: Implement SMS sending logic
		return nil
	}
}

func handleSendEmail(log *zap.Logger) func(ctx interface{}, task *asynq.Task) error {
	return func(ctx interface{}, task *asynq.Task) error {
		log.Info("Processing email task",
			zap.String("task_id", task.Type()),
		)
		// TODO: Implement email sending logic
		return nil
	}
}

func handleSendPush(log *zap.Logger) func(ctx interface{}, task *asynq.Task) error {
	return func(ctx interface{}, task *asynq.Task) error {
		log.Info("Processing push notification task",
			zap.String("task_id", task.Type()),
		)
		// TODO: Implement push notification logic
		return nil
	}
}

func handleAppointmentReminder(log *zap.Logger) func(ctx interface{}, task *asynq.Task) error {
	return func(ctx interface{}, task *asynq.Task) error {
		log.Info("Processing appointment reminder task",
			zap.String("task_id", task.Type()),
		)
		// TODO: Implement appointment reminder logic
		return nil
	}
}

// AsynqLogger adapter for Zap logger
type AsynqLogger struct {
	log *zap.Logger
}

func NewAsynqLogger(log *zap.Logger) *AsynqLogger {
	return &AsynqLogger{log: log}
}

func (l *AsynqLogger) Debug(args ...interface{}) {
	l.log.Debug(fmt.Sprint(args...))
}

func (l *AsynqLogger) Info(args ...interface{}) {
	l.log.Info(fmt.Sprint(args...))
}

func (l *AsynqLogger) Warn(args ...interface{}) {
	l.log.Warn(fmt.Sprint(args...))
}

func (l *AsynqLogger) Error(args ...interface{}) {
	l.log.Error(fmt.Sprint(args...))
}

func (l *AsynqLogger) Fatal(args ...interface{}) {
	l.log.Fatal(fmt.Sprint(args...))
}
