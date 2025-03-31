package database

import (
	"log"
	"os"
	"user-service/config"
	"user-service/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// InitializeDB initializes the database connection
func InitializeDB(cfg *config.Config) (*gorm.DB, error) {
	// Build the Data Source Name
	tlsConfig := "false"
	if os.Getenv("ENABLE_TLS") == "true" {
		tlsConfig = "skip-verify"
	}

	dsn := cfg.DBUsername + ":" + cfg.DBPassword + "@tcp(" + cfg.DBHost + ":" + cfg.DBPort + ")/" +
		cfg.DBName + "?charset=utf8mb4&collation=utf8mb4_unicode_ci&parseTime=true&loc=UTC&timeout=30s&tls=" + tlsConfig

	// Open the database connection
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// Perform automatic migration for the User model
	err = db.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatalf("failed to auto-migrate User model: %v", err)
	}

	// Return the database connection object
	return db, nil
}
