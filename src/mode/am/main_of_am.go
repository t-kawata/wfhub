package am

import (
	"fmt"
	"log"
	"log/slog"
	"os"

	"gorm.io/gorm/logger"

	"github.com/t-kawata/wfhub/pkg/store"
)

func Run() {
	// Setup structured logging
	slogger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(slogger)

	slogger.Info("starting database auto migration")

	// MySQL configuration from environment variables
	mysqlConfig := store.MySQLConfig{
		Host:         getEnvOrDefault("MYSQL_HOST", "localhost"),
		Port:         getEnvIntOrDefault("MYSQL_PORT", 3306),
		User:         getEnvOrDefault("MYSQL_USER", "root"),
		Password:     getEnvOrDefault("MYSQL_PASSWORD", ""),
		Database:     getEnvOrDefault("MYSQL_DATABASE", "workflow_engine"),
		MaxOpenConns: getEnvIntOrDefault("MYSQL_MAX_OPEN_CONNS", 100),
		MaxIdleConns: getEnvIntOrDefault("MYSQL_MAX_IDLE_CONNS", 10),
		LogLevel:     logger.Info,
	}

	// Initialize MySQL store
	mysqlStore, err := store.NewMySQLStore(mysqlConfig, slogger)
	if err != nil {
		slogger.Error("failed to initialize MySQL store", "error", err)
		log.Fatal(err)
	}
	defer mysqlStore.Close()

	// Execute migration
	if err := mysqlStore.Migrate(); err != nil {
		slogger.Error("failed to execute auto migration", "error", err)
		log.Fatal(err)
	}

	slogger.Info("database auto migration completed successfully")
}

// Helper functions for environment variables
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var intValue int
		if _, err := fmt.Sscanf(value, "%d", &intValue); err == nil {
			return intValue
		}
	}
	return defaultValue
}
