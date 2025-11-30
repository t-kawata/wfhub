package store

import (
	"fmt"
	"log/slog"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/t-kawata/wfhub/model"
	"github.com/t-kawata/wfhub/pkg/engine"
)

// MySQLStore is a MySQL/GORM implementation of WorkflowStore and ExecutionStore.
// It provides persistent storage for workflows and execution results.
type MySQLStore struct {
	db     *gorm.DB
	logger *slog.Logger
}

// MySQLConfig holds MySQL connection configuration
type MySQLConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string

	// Connection pool settings
	MaxOpenConns int
	MaxIdleConns int

	// GORM settings
	LogLevel logger.LogLevel
}

// NewMySQLStore creates a new MySQL store with the given configuration.
func NewMySQLStore(config MySQLConfig, log *slog.Logger) (*MySQLStore, error) {
	if log == nil {
		log = slog.Default()
	}

	// Build DSN (Data Source Name)
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		config.User,
		config.Password,
		config.Host,
		config.Port,
		config.Database,
	)

	// Configure GORM logger
	gormLogger := logger.Default
	if config.LogLevel != 0 {
		gormLogger = logger.Default.LogMode(config.LogLevel)
	}

	// Open database connection
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MySQL: %w", err)
	}

	// Get underlying *sql.DB to configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying *sql.DB: %w", err)
	}

	// Set connection pool settings
	if config.MaxOpenConns > 0 {
		sqlDB.SetMaxOpenConns(config.MaxOpenConns)
	} else {
		sqlDB.SetMaxOpenConns(100) // Default
	}

	if config.MaxIdleConns > 0 {
		sqlDB.SetMaxIdleConns(config.MaxIdleConns)
	} else {
		sqlDB.SetMaxIdleConns(10) // Default
	}

	// Test connection
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping MySQL: %w", err)
	}

	log.Info("MySQL connection established",
		"host", config.Host,
		"port", config.Port,
		"database", config.Database)

	return &MySQLStore{
		db:     db,
		logger: log,
	}, nil
}

// Migrate performs database auto-migration
func (s *MySQLStore) Migrate() error {
	if err := s.db.AutoMigrate(&model.WorkflowModel{}, &model.ExecutionModel{}, &model.NodeResultModel{}); err != nil {
		return fmt.Errorf("failed to auto migrate: %w", err)
	}
	s.logger.Info("Database migration completed successfully")
	return nil
}

// Close closes the database connection
func (s *MySQLStore) Close() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// Save stores or updates a workflow
func (s *MySQLStore) Save(wf *engine.Workflow) error {
	if wf.ID == "" {
		return fmt.Errorf("workflow ID cannot be empty")
	}

	var m model.WorkflowModel
	m.FromWorkflow(wf)

	// Use GORM's Save method (INSERT or UPDATE)
	if err := s.db.Save(&m).Error; err != nil {
		s.logger.Error("failed to save workflow", "workflow_id", wf.ID, "error", err)
		return fmt.Errorf("failed to save workflow: %w", err)
	}

	s.logger.Debug("workflow saved", "workflow_id", wf.ID)
	return nil
}

// Get retrieves a workflow by ID
func (s *MySQLStore) Get(id string) (*engine.Workflow, error) {
	var m model.WorkflowModel

	if err := s.db.Where("id = ?", id).First(&m).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("workflow not found: %s", id)
		}
		s.logger.Error("failed to get workflow", "workflow_id", id, "error", err)
		return nil, fmt.Errorf("failed to get workflow: %w", err)
	}

	return m.ToWorkflow(), nil
}

// Delete removes a workflow
func (s *MySQLStore) Delete(id string) error {
	result := s.db.Where("id = ?", id).Delete(&model.WorkflowModel{})

	if result.Error != nil {
		s.logger.Error("failed to delete workflow", "workflow_id", id, "error", result.Error)
		return fmt.Errorf("failed to delete workflow: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("workflow not found: %s", id)
	}

	s.logger.Debug("workflow deleted", "workflow_id", id)
	return nil
}

// List returns all workflows
func (s *MySQLStore) List() ([]*engine.Workflow, error) {
	var models []model.WorkflowModel

	if err := s.db.Order("created_at DESC").Find(&models).Error; err != nil {
		s.logger.Error("failed to list workflows", "error", err)
		return nil, fmt.Errorf("failed to list workflows: %w", err)
	}

	workflows := make([]*engine.Workflow, len(models))
	for i, m := range models {
		workflows[i] = m.ToWorkflow()
	}

	return workflows, nil
}

// SaveExecution stores an execution result with all node results in a transaction
func (s *MySQLStore) SaveExecution(result *engine.ExecutionResult) error {
	if result.ExecutionID == "" {
		return fmt.Errorf("execution ID cannot be empty")
	}

	var m model.ExecutionModel
	m.FromExecutionResult(result)

	// Use transaction to ensure atomicity
	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Save execution
		if err := tx.Save(&m).Error; err != nil {
			return fmt.Errorf("failed to save execution: %w", err)
		}

		// Delete existing node results (in case of update)
		if err := tx.Where("execution_id = ?", result.ExecutionID).Delete(&model.NodeResultModel{}).Error; err != nil {
			return fmt.Errorf("failed to delete old node results: %w", err)
		}

		// Save new node results
		if len(m.NodeResults) > 0 {
			if err := tx.Create(&m.NodeResults).Error; err != nil {
				return fmt.Errorf("failed to save node results: %w", err)
			}
		}

		return nil
	})

	if err != nil {
		s.logger.Error("failed to save execution", "execution_id", result.ExecutionID, "error", err)
		return err
	}

	s.logger.Debug("execution saved", "execution_id", result.ExecutionID, "node_count", len(m.NodeResults))
	return nil
}

// GetExecution retrieves an execution result by ID with all node results
func (s *MySQLStore) GetExecution(id string) (*engine.ExecutionResult, error) {
	var m model.ExecutionModel

	// Preload node results
	if err := s.db.Preload("NodeResults").Where("execution_id = ?", id).First(&m).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("execution not found: %s", id)
		}
		s.logger.Error("failed to get execution", "execution_id", id, "error", err)
		return nil, fmt.Errorf("failed to get execution: %w", err)
	}

	return m.ToExecutionResult(), nil
}

// ListExecutionsByWorkflow returns all executions for a workflow
func (s *MySQLStore) ListExecutionsByWorkflow(workflowID string) ([]*engine.ExecutionResult, error) {
	var models []model.ExecutionModel

	// Preload node results for all executions
	if err := s.db.Preload("NodeResults").
		Where("workflow_id = ?", workflowID).
		Order("started_at DESC").
		Find(&models).Error; err != nil {
		s.logger.Error("failed to list executions", "workflow_id", workflowID, "error", err)
		return nil, fmt.Errorf("failed to list executions: %w", err)
	}

	results := make([]*engine.ExecutionResult, len(models))
	for i, m := range models {
		results[i] = m.ToExecutionResult()
	}

	return results, nil
}
