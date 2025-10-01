package database

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
)

// ClickHouseMigration represents a ClickHouse migration
type ClickHouseMigration struct {
	Name      string    `ch:"name"`
	Batch     int       `ch:"batch"`
	CreatedAt time.Time `ch:"created_at"`
}

// ClickHouseMigrationService handles ClickHouse migrations
type ClickHouseMigrationService struct {
	conn clickhouse.Conn
}

// NewClickHouseMigrationService creates a new ClickHouse migration service
func NewClickHouseMigrationService(conn clickhouse.Conn) *ClickHouseMigrationService {
	return &ClickHouseMigrationService{conn: conn}
}

// RunMigrations runs all pending ClickHouse migrations
func (cms *ClickHouseMigrationService) RunMigrations() error {
	log.Println("🔄 Starting ClickHouse migrations...")
	ctx := context.Background()

	// Ensure migrations table exists
	if err := cms.ensureMigrationsTable(ctx); err != nil {
		return fmt.Errorf("failed to ensure migrations table: %w", err)
	}

	// Get all migration files
	migrationFiles, err := cms.getMigrationFiles()
	if err != nil {
		return fmt.Errorf("failed to get migration files: %w", err)
	}

	// Get executed migrations
	executedMigrations, err := cms.getExecutedMigrations(ctx)
	if err != nil {
		return fmt.Errorf("failed to get executed migrations: %w", err)
	}

	// Find pending migrations
	pendingMigrations := cms.findPendingMigrations(migrationFiles, executedMigrations)

	if len(pendingMigrations) == 0 {
		log.Println("✅ ClickHouse is up to date - no pending migrations")
		return nil
	}

	// Get next batch number
	nextBatch, err := cms.getNextBatchNumber(ctx)
	if err != nil {
		return fmt.Errorf("failed to get next batch number: %w", err)
	}

	// Run pending migrations
	for _, migration := range pendingMigrations {
		if err := cms.runMigration(ctx, migration, nextBatch); err != nil {
			return fmt.Errorf("failed to run migration %s: %w", migration, err)
		}
	}

	log.Printf("✅ Successfully ran %d ClickHouse migrations", len(pendingMigrations))
	return nil
}

// ensureMigrationsTable creates the migrations table if it doesn't exist
func (cms *ClickHouseMigrationService) ensureMigrationsTable(ctx context.Context) error {
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS analytics.clickhouse_migrations (
		name String,
		batch Int32,
		created_at DateTime DEFAULT now()
	) ENGINE = MergeTree()
	ORDER BY (name, created_at)
	`

	return cms.conn.Exec(ctx, createTableSQL)
}

// getMigrationFiles reads all migration files from the migrations-ch directory
func (cms *ClickHouseMigrationService) getMigrationFiles() ([]string, error) {
	migrationsDir := "migrations-ch"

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
func (cms *ClickHouseMigrationService) getExecutedMigrations(ctx context.Context) (map[string]bool, error) {
	rows, err := cms.conn.Query(ctx, "SELECT name FROM analytics.clickhouse_migrations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	executed := make(map[string]bool)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		executed[name] = true
	}

	return executed, rows.Err()
}

// findPendingMigrations finds migrations that haven't been executed yet
func (cms *ClickHouseMigrationService) findPendingMigrations(migrationFiles []string, executedMigrations map[string]bool) []string {
	var pending []string
	for _, file := range migrationFiles {
		if !executedMigrations[file] {
			pending = append(pending, file)
		}
	}
	return pending
}

// getNextBatchNumber gets the next batch number for migrations
func (cms *ClickHouseMigrationService) getNextBatchNumber(ctx context.Context) (int, error) {
	var maxBatch int32
	row := cms.conn.QueryRow(ctx, "SELECT COALESCE(max(batch), 0) FROM analytics.clickhouse_migrations")
	if err := row.Scan(&maxBatch); err != nil {
		return 0, err
	}
	return int(maxBatch) + 1, nil
}

// runMigration executes a single migration file
func (cms *ClickHouseMigrationService) runMigration(ctx context.Context, migrationName string, batch int) error {
	log.Printf("🔄 Running ClickHouse migration: %s", migrationName)

	// Read migration file
	migrationPath := filepath.Join("migrations-ch", migrationName)
	content, err := ioutil.ReadFile(migrationPath)
	if err != nil {
		return fmt.Errorf("failed to read migration file: %w", err)
	}

	// Split SQL statements (separated by semicolons)
	statements := cms.splitSQLStatements(string(content))

	// Execute each statement
	for i, statement := range statements {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}

		log.Printf("  Executing statement %d/%d", i+1, len(statements))

		if err := cms.conn.Exec(ctx, statement); err != nil {
			return fmt.Errorf("failed to execute statement %d: %w\nStatement: %s", i+1, err, statement)
		}
	}

	// Record migration as executed
	insertSQL := `INSERT INTO analytics.clickhouse_migrations (name, batch, created_at) VALUES (?, ?, now())`

	if err := cms.conn.Exec(ctx, insertSQL, migrationName, batch); err != nil {
		return fmt.Errorf("failed to record migration: %w", err)
	}

	log.Printf("✅ ClickHouse migration completed: %s", migrationName)
	return nil
}

// splitSQLStatements splits SQL content into individual statements
func (cms *ClickHouseMigrationService) splitSQLStatements(content string) []string {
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
func (cms *ClickHouseMigrationService) GetMigrationStatus(ctx context.Context) (map[string]interface{}, error) {
	migrationFiles, err := cms.getMigrationFiles()
	if err != nil {
		return nil, err
	}

	executedMap, err := cms.getExecutedMigrations(ctx)
	if err != nil {
		return nil, err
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

	var lastBatch int32
	row := cms.conn.QueryRow(ctx, "SELECT COALESCE(max(batch), 0) FROM analytics.clickhouse_migrations")
	if err := row.Scan(&lastBatch); err != nil {
		return nil, err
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
