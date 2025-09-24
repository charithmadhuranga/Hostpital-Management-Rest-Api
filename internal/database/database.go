package database

import (
	"fmt"
	"log"

	"github.com/charithKalhara/hospital-management-restapi/config"
	"github.com/charithKalhara/hospital-management-restapi/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var db *gorm.DB

// Connect opens the SQLite database and performs auto-migration when enabled
func Connect(cfg config.AppConfig) (*gorm.DB, error) {
    if db != nil {
        return db, nil
    }

    dsn := cfg.DatabasePath
    connection, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
    if err != nil {
        return nil, fmt.Errorf("failed to connect database: %w", err)
    }
    db = connection

    if cfg.AutoMigrate {
        if err := migrate(); err != nil {
            return nil, err
        }
    }

    if cfg.SeedDemoData {
        if err := seed(); err != nil {
            log.Printf("seed error: %v", err)
        }
    }

    return db, nil
}

func GetDB() *gorm.DB {
    return db
}

func migrate() error {
    return db.AutoMigrate(
        &models.User{},
        &models.Patient{},
        &models.Doctor{},
        &models.Appointment{},
    )
}

func seed() error {
    // Create admin user if not exists
    var count int64
    db.Model(&models.User{}).Where("role = ?", models.RoleAdmin).Count(&count)
    if count == 0 {
        admin := models.User{
            Email:    "admin@hospital.local",
            FullName: "Admin",
            Role:     models.RoleAdmin,
        }
        if err := admin.SetPassword("admin123"); err != nil {
            return err
        }
        if err := db.Create(&admin).Error; err != nil {
            return err
        }
    }
    return nil
}


