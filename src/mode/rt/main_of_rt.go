package rt

import (
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/logger"

	"github.com/t-kawata/wfhub/pkg/api"
	"github.com/t-kawata/wfhub/pkg/engine"
	"github.com/t-kawata/wfhub/pkg/plugin"
	"github.com/t-kawata/wfhub/pkg/store"
)

func Run() {
	// Setup structured logging
	slogger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(slogger)

	slogger.Info("starting workflow engine server")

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

	// Initialize executor
	executor := engine.NewExecutor(plugin.GlobalRegistry(), 10, slogger)

	// Setup Handlers
	handlers := api.NewHandlers(mysqlStore, executor, slogger)

	// Setup Router
	router := api.SetupRouter(handlers)

	// Health check (added here to override or supplement api router if needed, but api router doesn't have health check)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "src",
		})
	})

	// Log registered plugins
	plugins := plugin.List()
	slogger.Info("plugins registered", "count", len(plugins))
	for _, p := range plugins {
		slogger.Info("plugin", "id", p.ID, "description", p.Description)
	}

	// Start server
	port := getEnvOrDefault("PORT", "8080")

	slogger.Info("server listening", "port", port)
	if err := router.Run(":" + port); err != nil {
		slogger.Error("server failed to start", "error", err)
		log.Fatal(err)
	}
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
