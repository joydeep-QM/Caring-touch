package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
	ABDM     ABDMConfig
	Payment  PaymentConfig
	SMS      SMSConfig
	Email    EmailConfig
	Push     PushConfig
	Storage  StorageConfig
	Queue    QueueConfig
	CORS     CORSConfig
	Features FeatureFlags
}

type ServerConfig struct {
	Port     string
	Env      string
	LogLevel string
}

type DatabaseConfig struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

type RedisConfig struct {
	URL      string
	Password string
	DB       int
}

type JWTConfig struct {
	Secret             string
	Expiry             time.Duration
	RefreshTokenExpiry time.Duration
}

type ABDMConfig struct {
	BaseURL      string
	ClientID     string
	ClientSecret string
	GatewayURL   string
}

type PaymentConfig struct {
	RazorpayKeyID       string
	RazorpayKeySecret   string
	RazorpayWebhookSecret string
}

type SMSConfig struct {
	TwilioAccountSID  string
	TwilioAuthToken   string
	TwilioPhoneNumber string
}

type EmailConfig struct {
	SendGridAPIKey  string
	SendGridFromEmail string
	SendGridFromName  string
}

type PushConfig struct {
	FirebaseProjectID      string
	FirebaseCredentialsPath string
}

type StorageConfig struct {
	Endpoint   string
	AccessKey  string
	SecretKey  string
	UseSSL     bool
	BucketName string
	Region     string
}

type QueueConfig struct {
	Concurrency    int
	QueueCritical  int
	QueueDefault   int
	QueueLow       int
}

type CORSConfig struct {
	AllowedOrigins []string
	AllowedMethods []string
	AllowedHeaders []string
}

type FeatureFlags struct {
	ABDMEnabled        bool
	PharmacyEnabled    bool
	LabEnabled         bool
	EmergencyEnabled   bool
	HealthCoachEnabled bool
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	// Ignore error if .env file doesn't exist (use env vars instead)
	_ = viper.ReadInConfig()

	// Set defaults
	setDefaults()

	cfg := &Config{
		Server: ServerConfig{
			Port:     viper.GetString("PORT"),
			Env:      viper.GetString("ENV"),
			LogLevel: viper.GetString("LOG_LEVEL"),
		},
		Database: DatabaseConfig{
			URL:             viper.GetString("DATABASE_URL"),
			MaxOpenConns:    viper.GetInt("DATABASE_MAX_OPEN_CONNS"),
			MaxIdleConns:    viper.GetInt("DATABASE_MAX_IDLE_CONNS"),
			ConnMaxLifetime: viper.GetDuration("DATABASE_CONN_MAX_LIFETIME"),
		},
		Redis: RedisConfig{
			URL:      viper.GetString("REDIS_URL"),
			Password: viper.GetString("REDIS_PASSWORD"),
			DB:       viper.GetInt("REDIS_DB"),
		},
		JWT: JWTConfig{
			Secret:             viper.GetString("JWT_SECRET"),
			Expiry:             viper.GetDuration("JWT_EXPIRY"),
			RefreshTokenExpiry: viper.GetDuration("REFRESH_TOKEN_EXPIRY"),
		},
		ABDM: ABDMConfig{
			BaseURL:      viper.GetString("ABDM_BASE_URL"),
			ClientID:     viper.GetString("ABDM_CLIENT_ID"),
			ClientSecret: viper.GetString("ABDM_CLIENT_SECRET"),
			GatewayURL:   viper.GetString("ABDM_GATEWAY_URL"),
		},
		Payment: PaymentConfig{
			RazorpayKeyID:         viper.GetString("RAZORPAY_KEY_ID"),
			RazorpayKeySecret:     viper.GetString("RAZORPAY_KEY_SECRET"),
			RazorpayWebhookSecret: viper.GetString("RAZORPAY_WEBHOOK_SECRET"),
		},
		SMS: SMSConfig{
			TwilioAccountSID:  viper.GetString("TWILIO_ACCOUNT_SID"),
			TwilioAuthToken:   viper.GetString("TWILIO_AUTH_TOKEN"),
			TwilioPhoneNumber: viper.GetString("TWILIO_PHONE_NUMBER"),
		},
		Email: EmailConfig{
			SendGridAPIKey:    viper.GetString("SENDGRID_API_KEY"),
			SendGridFromEmail: viper.GetString("SENDGRID_FROM_EMAIL"),
			SendGridFromName:  viper.GetString("SENDGRID_FROM_NAME"),
		},
		Push: PushConfig{
			FirebaseProjectID:       viper.GetString("FIREBASE_PROJECT_ID"),
			FirebaseCredentialsPath: viper.GetString("FIREBASE_CREDENTIALS_PATH"),
		},
		Storage: StorageConfig{
			Endpoint:   viper.GetString("STORAGE_ENDPOINT"),
			AccessKey:  viper.GetString("STORAGE_ACCESS_KEY"),
			SecretKey:  viper.GetString("STORAGE_SECRET_KEY"),
			UseSSL:     viper.GetBool("STORAGE_USE_SSL"),
			BucketName: viper.GetString("STORAGE_BUCKET_NAME"),
			Region:     viper.GetString("STORAGE_REGION"),
		},
		Queue: QueueConfig{
			Concurrency:   viper.GetInt("ASYNQ_CONCURRENCY"),
			QueueCritical: viper.GetInt("ASYNQ_QUEUE_CRITICAL"),
			QueueDefault:  viper.GetInt("ASYNQ_QUEUE_DEFAULT"),
			QueueLow:      viper.GetInt("ASYNQ_QUEUE_LOW"),
		},
		CORS: CORSConfig{
			AllowedOrigins: viper.GetStringSlice("CORS_ALLOWED_ORIGINS"),
			AllowedMethods: viper.GetStringSlice("CORS_ALLOWED_METHODS"),
			AllowedHeaders: viper.GetStringSlice("CORS_ALLOWED_HEADERS"),
		},
		Features: FeatureFlags{
			ABDMEnabled:        viper.GetBool("FEATURE_ABDM_ENABLED"),
			PharmacyEnabled:    viper.GetBool("FEATURE_PHARMACY_ENABLED"),
			LabEnabled:         viper.GetBool("FEATURE_LAB_ENABLED"),
			EmergencyEnabled:   viper.GetBool("FEATURE_EMERGENCY_ENABLED"),
			HealthCoachEnabled: viper.GetBool("FEATURE_HEALTH_COACH_ENABLED"),
		},
	}

	// Validate required fields
	if err := validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func setDefaults() {
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("ENV", "development")
	viper.SetDefault("LOG_LEVEL", "info")
	viper.SetDefault("DATABASE_MAX_OPEN_CONNS", 25)
	viper.SetDefault("DATABASE_MAX_IDLE_CONNS", 5)
	viper.SetDefault("DATABASE_CONN_MAX_LIFETIME", "5m")
	viper.SetDefault("REDIS_DB", 0)
	viper.SetDefault("JWT_EXPIRY", "24h")
	viper.SetDefault("REFRESH_TOKEN_EXPIRY", "168h")
	viper.SetDefault("ASYNQ_CONCURRENCY", 10)
	viper.SetDefault("ASYNQ_QUEUE_CRITICAL", 6)
	viper.SetDefault("ASYNQ_QUEUE_DEFAULT", 3)
	viper.SetDefault("ASYNQ_QUEUE_LOW", 1)
	viper.SetDefault("STORAGE_USE_SSL", false)
	viper.SetDefault("STORAGE_REGION", "us-east-1")
	viper.SetDefault("FEATURE_ABDM_ENABLED", true)
	viper.SetDefault("FEATURE_PHARMACY_ENABLED", true)
	viper.SetDefault("FEATURE_LAB_ENABLED", true)
	viper.SetDefault("FEATURE_EMERGENCY_ENABLED", false)
	viper.SetDefault("FEATURE_HEALTH_COACH_ENABLED", false)
}

func validate(cfg *Config) error {
	if cfg.Server.Port == "" {
		return fmt.Errorf("PORT is required")
	}
	if cfg.Database.URL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.Redis.URL == "" {
		return fmt.Errorf("REDIS_URL is required")
	}
	if cfg.JWT.Secret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}
	return nil
}
