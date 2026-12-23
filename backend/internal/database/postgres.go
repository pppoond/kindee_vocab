package database

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect initializes a GORM PostgreSQL connection configured for Supabase Session Pooler.
func Connect(databaseURL string, appEnv string) (*gorm.DB, error) {
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	logLevel := logger.Warn
	if appEnv == "development" {
		logLevel = logger.Info
	}

	// PreferSimpleProtocol: true is important for Supabase PgBouncer/Session Pooler
	// to avoid prepared statement cache collisions.
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  databaseURL,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to obtain underlying sql.DB: %w", err)
	}

	// Connection pool tuned safely under Supabase Free Session Pooler (~15 max clients)
	sqlDB.SetMaxIdleConns(4)
	sqlDB.SetMaxOpenConns(12)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	log.Println("Connected to PostgreSQL (Supabase Session Pooler) successfully")
	return db, nil
}
