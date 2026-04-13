package database

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/kartik/taskflow/internal/config"
	"github.com/kartik/taskflow/internal/models"
	"github.com/kartik/taskflow/internal/utils"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Connect() {
	cfg := config.AppConfig

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		slog.Error("Failed to get underlying sql.DB", "error", err)
		os.Exit(1)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	slog.Info("Database connected successfully")
	SeedData()
}

func SeedData() {
	var count int64
	DB.Model(&models.User{}).Where("email = ?", "test@example.com").Count(&count)
	if count == 0 {
		hashedPassword, err := utils.HashPassword("password123")
		if err != nil {
			slog.Error("Failed to hash seeded password", "error", err)
			return
		}

		user := models.User{
			Name:     "Test User",
			Email:    "test@example.com",
			Password: hashedPassword,
		}

		if err := DB.Create(&user).Error; err != nil {
			slog.Error("Failed to seed default user", "error", err)
		} else {
			slog.Info("Default user seeded successfully", "email", "test@example.com")
		}
	}
}

func GetDSN() string {
	cfg := config.AppConfig
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBSSLMode,
	)
}
