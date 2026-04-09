package db

import (
	"fmt"
	"os"

	"github.com/nicolaegr/echobox/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() error {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	// Since we don't naturally have DB info right now, we can fallback to SQLite if DB_HOST is empty for easily local testing
	if os.Getenv("DB_HOST") == "" {
		// Just for safety if we fail connecting to postgres.
		// Actually let's just stick to postgres and assume user has it.
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}

	// Migrate models
	db.AutoMigrate(&models.Artist{}, &models.Album{}, &models.Song{})

	DB = db
	return nil
}

func Flush() error {
	if DB == nil {
		return fmt.Errorf("database not initialized")
	}

	// Be careful with this in production! Used right now to reset the mock corrupted entities
	DB.Session(&gorm.Session{AllowGlobalUpdate: true}).Unscoped().Delete(&models.Song{})
	DB.Session(&gorm.Session{AllowGlobalUpdate: true}).Unscoped().Delete(&models.Album{})
	DB.Session(&gorm.Session{AllowGlobalUpdate: true}).Unscoped().Delete(&models.Artist{})

	return nil
}
