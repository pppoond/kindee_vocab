package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                   string
	AppEnv                 string
	CORSOrigins            string
	DatabaseURL            string
	SupabaseURL            string
	SupabaseAnonKey        string
	SupabaseServiceRoleKey string
	SupabaseStorageBucket  string
	CookieSecure           bool
	CookieSameSite         string
	CookieDomain           string
	ResendAPIKey           string
	SMTPHost               string
	SMTPPort               string
	SMTPUser               string
	SMTPPass               string
	MailFrom               string
	VAPIDPublicKey         string
	VAPIDPrivateKey        string
	VAPIDSubject           string
}

func Load() *Config {
	// Load .env.local first (local dev overrides), then .env as fallback.
	// Existing system/Docker environment variables always take highest priority.
	_ = godotenv.Load(".env.local")
	if err := godotenv.Load(".env"); err != nil {
		log.Println("No .env file found in backend directory, using system environment variables")
	}

	cfg := &Config{
		Port:                   getEnv("PORT", "8080"),
		AppEnv:                 getEnv("APP_ENV", "development"),
		CORSOrigins:            getEnv("CORS_ORIGINS", "http://localhost:3000"),
		DatabaseURL:            getEnv("DATABASE_URL", ""),
		SupabaseURL:            strings.TrimRight(getEnv("SUPABASE_URL", ""), "/"),
		SupabaseAnonKey:        getEnv("SUPABASE_ANON_KEY", ""),
		SupabaseServiceRoleKey: getEnv("SUPABASE_SERVICE_ROLE_KEY", ""),
		SupabaseStorageBucket:  getEnv("SUPABASE_STORAGE_BUCKET", "kindee-vocab"),
		CookieSecure:           strings.EqualFold(getEnv("COOKIE_SECURE", "false"), "true"),
		CookieSameSite:         getEnv("COOKIE_SAME_SITE", "Lax"),
		CookieDomain:           getEnv("COOKIE_DOMAIN", ""),
		ResendAPIKey:           getEnv("RESEND_API_KEY", ""),
		SMTPHost:               getEnv("SMTP_HOST", ""),
		SMTPPort:               getEnv("SMTP_PORT", "587"),
		SMTPUser:               getEnv("SMTP_USER", ""),
		SMTPPass:               getEnv("SMTP_PASS", ""),
		MailFrom:               getEnv("MAIL_FROM", ""),
		VAPIDPublicKey:         getEnv("VAPID_PUBLIC_KEY", ""),
		VAPIDPrivateKey:        getEnv("VAPID_PRIVATE_KEY", ""),
		VAPIDSubject:           getEnv("VAPID_SUBJECT", "mailto:sompond.dev@gmail.com"),
	}

	if cfg.DatabaseURL == "" {
		log.Println("WARNING: DATABASE_URL is not set")
	}
	if cfg.SupabaseURL == "" || cfg.SupabaseAnonKey == "" {
		log.Println("WARNING: SUPABASE_URL or SUPABASE_ANON_KEY is not set")
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}
