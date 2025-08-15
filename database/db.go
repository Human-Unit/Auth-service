package database

import (
	"Auth/models"
	"log"
	"os"
	"path/filepath"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var db *gorm.DB

func Connect() error {
	// Ensure the directory for the DB exists
	dbPath, err := filepath.Abs("storage.db")
	if err != nil {
		log.Fatalf("Failed to get absolute path: %v", err)
		return err
	}
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		log.Fatalf("Failed to create database directory: %v", err)
		return err
	}
	// Check if DB exists before opening
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		log.Println("Database file not found. It will be created...")
	} else if err != nil {
		log.Fatalf("Failed to check database file: %v", err)
		return err
	} else {
		log.Println("Database file already exists.")
	}

	// Open or create database
	db, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
		return err
	}
	// Run migrations
	if err := db.AutoMigrate(&models.LogData{}); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	log.Println("Database setup complete")
	return nil
}

func GetDB() *gorm.DB {
	return db
}

func Close() {
	if db != nil {
		sqlDB, err := db.DB()
		if err != nil {
			log.Printf("Error getting generic database object: %v", err)
			return
		}
		if err := sqlDB.Close(); err != nil {
			log.Printf("Error closing database connection: %v", err)
		}
	}
}
