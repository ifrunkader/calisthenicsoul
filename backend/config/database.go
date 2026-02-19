package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/lib/pq"
)

type Database struct {
	*sql.DB
}

func NewDatabase() (*Database, error) {
	// Database connection parameters
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "calisthenicsoul")
	password := getEnv("DB_PASSWORD", "")
	dbname := getEnv("DB_NAME", "calisthenicsoul_db")
	sslmode := getEnv("DB_SSLMODE", "disable")

	// Build connection string
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode)

	// Open database connection
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Printf("✅ Database connected successfully")
	return &Database{db}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Migrate runs the database schema
func (d *Database) Migrate() error {
	log.Printf("🔄 Running database migrations...")

	// Read schema file
	schema, err := os.ReadFile("database/schema.sql")
	if err != nil {
		return fmt.Errorf("failed to read schema file: %w", err)
	}

	// Execute schema with ON CONFLICT DO NOTHING for existing tables
	schemaStr := string(schema)

	// Simple approach: just execute the schema and ignore "already exists" errors
	if _, err := d.Exec(schemaStr); err != nil {
		// Check if it's just a "already exists" error
		if errStr := err.Error(); strings.Contains(errStr, "already exists") {
			log.Printf("ℹ️  Schema already exists, continuing...")
		} else {
			return fmt.Errorf("failed to execute schema: %w", err)
		}
	}

	log.Printf("✅ Database migrations completed")
	return nil
}
