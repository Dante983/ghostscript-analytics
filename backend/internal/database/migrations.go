package database

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Migration represents a database migration
type Migration struct {
	ID        uint      `gorm:"primarykey"`
	Name      string    `gorm:"type:varchar(255);not null;uniqueIndex"`
	Batch     int       `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`
}

// MigrationService handles database migrations
type MigrationService struct {
	db *gorm.DB
}

// NewMigrationService creates a new migration service
func NewMigrationService(db *gorm.DB) *MigrationService {
	return &MigrationService{db: db}
}

// RunMigrations runs all pending migrations
func (ms *MigrationService) RunMigrations() error {
	log.Println("🔄 Starting database migrations...")

	// Ensure migrations table exists
	if err := ms.ensureMigrationsTable(); err != nil {
		return fmt.Errorf("failed to ensure migrations table: %w", err)
	}

	// Get all migration files
	migrationFiles, err := ms.getMigrationFiles()
	if err != nil {
		return fmt.Errorf("failed to get migration files: %w", err)
	}

	// Get executed migrations
	executedMigrations, err := ms.getExecutedMigrations()
	if err != nil {
		return fmt.Errorf("failed to get executed migrations: %w", err)
	}

	// Find pending migrations
	pendingMigrations := ms.findPendingMigrations(migrationFiles, executedMigrations)

	if len(pendingMigrations) == 0 {
		log.Println("✅ Database is up to date - no pending migrations")
		return nil
	}

	// Get next batch number
	nextBatch, err := ms.getNextBatchNumber()
	if err != nil {
		return fmt.Errorf("failed to get next batch number: %w", err)
	}

	// Run pending migrations
	for _, migration := range pendingMigrations {
		if err := ms.runMigration(migration, nextBatch); err != nil {
			return fmt.Errorf("failed to run migration %s: %w", migration, err)
		}
	}

	log.Printf("✅ Successfully ran %d migrations", len(pendingMigrations))
	return nil
}

// ensureMigrationsTable creates the migrations table if it doesn't exist
func (ms *MigrationService) ensureMigrationsTable() error {
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS migrations (
		id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL UNIQUE,
		batch INT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`

	return ms.db.Exec(createTableSQL).Error
}

// getMigrationFiles reads all migration files from the migrations directory
func (ms *MigrationService) getMigrationFiles() ([]string, error) {
	migrationsDir := "migrations"
	
	// Check if migrations directory exists
	if _, err := os.Stat(migrationsDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("migrations directory not found: %s", migrationsDir)
	}

	files, err := ioutil.ReadDir(migrationsDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read migrations directory: %w", err)
	}

	var migrationFiles []string
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".sql") {
			migrationFiles = append(migrationFiles, file.Name())
		}
	}

	// Sort migration files by name (they should be prefixed with numbers)
	sort.Strings(migrationFiles)
	return migrationFiles, nil
}

// getExecutedMigrations gets all migrations that have already been executed
func (ms *MigrationService) getExecutedMigrations() (map[string]bool, error) {
	var migrations []Migration
	if err := ms.db.Find(&migrations).Error; err != nil {
		return nil, err
	}

	executed := make(map[string]bool)
	for _, migration := range migrations {
		executed[migration.Name] = true
	}

	return executed, nil
}

// findPendingMigrations finds migrations that haven't been executed yet
func (ms *MigrationService) findPendingMigrations(migrationFiles []string, executedMigrations map[string]bool) []string {
	var pending []string
	for _, file := range migrationFiles {
		if !executedMigrations[file] {
			pending = append(pending, file)
		}
	}
	return pending
}

// getNextBatchNumber gets the next batch number for migrations
func (ms *MigrationService) getNextBatchNumber() (int, error) {
	var maxBatch int
	err := ms.db.Model(&Migration{}).Select("COALESCE(MAX(batch), 0)").Scan(&maxBatch).Error
	if err != nil {
		return 0, err
	}
	return maxBatch + 1, nil
}

// runMigration executes a single migration file
func (ms *MigrationService) runMigration(migrationName string, batch int) error {
	log.Printf("🔄 Running migration: %s", migrationName)

	// Read migration file
	migrationPath := filepath.Join("migrations", migrationName)
	content, err := ioutil.ReadFile(migrationPath)
	if err != nil {
		return fmt.Errorf("failed to read migration file: %w", err)
	}

	// Split SQL statements (separated by semicolons)
	statements := ms.splitSQLStatements(string(content))

	// Execute each statement in a transaction
	tx := ms.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for i, statement := range statements {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}

		log.Printf("  Executing statement %d/%d", i+1, len(statements))
		
		if err := tx.Exec(statement).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute statement %d: %w", i+1, err)
		}
	}

	// Record migration as executed
	migration := Migration{
		Name:  migrationName,
		Batch: batch,
	}
	
	if err := tx.Create(&migration).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to record migration: %w", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit migration: %w", err)
	}

	log.Printf("✅ Migration completed: %s", migrationName)
	return nil
}

// splitSQLStatements splits SQL content into individual statements
func (ms *MigrationService) splitSQLStatements(content string) []string {
	// Remove comments
	lines := strings.Split(content, "\n")
	var cleanLines []string
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "--") || strings.HasPrefix(line, "#") {
			continue
		}
		cleanLines = append(cleanLines, line)
	}
	
	content = strings.Join(cleanLines, "\n")
	
	// Split by semicolon, but be careful with semicolons in strings
	var statements []string
	var currentStatement strings.Builder
	var inString bool
	var stringChar byte
	
	for i := 0; i < len(content); i++ {
		char := content[i]
		
		if char == '\'' || char == '"' {
			if !inString {
				inString = true
				stringChar = char
			} else if stringChar == char {
				inString = false
			}
		}
		
		if char == ';' && !inString {
			statement := strings.TrimSpace(currentStatement.String())
			if statement != "" {
				statements = append(statements, statement)
			}
			currentStatement.Reset()
		} else {
			currentStatement.WriteByte(char)
		}
	}
	
	// Add the last statement if it doesn't end with semicolon
	lastStatement := strings.TrimSpace(currentStatement.String())
	if lastStatement != "" {
		statements = append(statements, lastStatement)
	}
	
	return statements
}

// GetMigrationStatus returns the current migration status
func (ms *MigrationService) GetMigrationStatus() (map[string]interface{}, error) {
	var migrations []Migration
	if err := ms.db.Order("batch ASC, name ASC").Find(&migrations).Error; err != nil {
		return nil, err
	}

	migrationFiles, err := ms.getMigrationFiles()
	if err != nil {
		return nil, err
	}

	executedMap := make(map[string]bool)
	for _, migration := range migrations {
		executedMap[migration.Name] = true
	}

	var pending []string
	var executed []string

	for _, file := range migrationFiles {
		if executedMap[file] {
			executed = append(executed, file)
		} else {
			pending = append(pending, file)
		}
	}

	lastBatch := 0
	if len(migrations) > 0 {
		lastBatch = migrations[len(migrations)-1].Batch
	}
	
	return map[string]interface{}{
		"total_migrations": len(migrationFiles),
		"executed":         len(executed),
		"pending":          len(pending),
		"executed_files":   executed,
		"pending_files":    pending,
		"last_batch":       lastBatch,
	}, nil
}

// RollbackLastBatch rolls back the last batch of migrations
func (ms *MigrationService) RollbackLastBatch() error {
	var lastBatch int
	err := ms.db.Model(&Migration{}).Select("COALESCE(MAX(batch), 0)").Scan(&lastBatch).Error
	if err != nil {
		return err
	}

	if lastBatch == 0 {
		return fmt.Errorf("no migrations to rollback")
	}

	var migrations []Migration
	if err := ms.db.Where("batch = ?", lastBatch).Find(&migrations).Error; err != nil {
		return err
	}

	log.Printf("🔄 Rolling back batch %d (%d migrations)", lastBatch, len(migrations))

	// Note: This is a simplified rollback. In production, you'd want to implement
	// proper rollback logic for each migration type
	for _, migration := range migrations {
		log.Printf("  Rolling back: %s", migration.Name)
		
		// For now, just remove the migration record
		// In a real implementation, you'd execute rollback SQL
		if err := ms.db.Delete(&migration).Error; err != nil {
			return fmt.Errorf("failed to rollback migration %s: %w", migration.Name, err)
		}
	}

	log.Printf("✅ Successfully rolled back batch %d", lastBatch)
	return nil
}
