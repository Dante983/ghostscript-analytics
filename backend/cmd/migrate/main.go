package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"ghostscript-analytics/internal/database"
	"ghostscript-analytics/internal/config"
)

func main() {
	// Parse command line flags
	var (
		configPath = flag.String("config", "config.yaml", "Path to config file")
		command    = flag.String("command", "migrate", "Migration command: migrate, status, rollback")
		help       = flag.Bool("help", false, "Show help")
	)
	flag.Parse()

	if *help {
		showHelp()
		return
	}

	// Load configuration
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database connection
	db, err := database.InitDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Create migration service
	migrationService := database.NewMigrationService(db)

	// Execute command
	switch *command {
	case "migrate":
		if err := migrationService.RunMigrations(); err != nil {
			log.Fatalf("Migration failed: %v", err)
		}
		fmt.Println("✅ Migrations completed successfully")

	case "status":
		status, err := migrationService.GetMigrationStatus()
		if err != nil {
			log.Fatalf("Failed to get migration status: %v", err)
		}
		showMigrationStatus(status)

	case "rollback":
		if err := migrationService.RollbackLastBatch(); err != nil {
			log.Fatalf("Rollback failed: %v", err)
		}
		fmt.Println("✅ Rollback completed successfully")

	default:
		fmt.Printf("Unknown command: %s\n", *command)
		showHelp()
		os.Exit(1)
	}
}

func showHelp() {
	fmt.Println("🚀 Ghostscript Analytics Migration Tool")
	fmt.Println("=====================================")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  go run cmd/migrate/main.go [flags]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  migrate   - Run all pending migrations (default)")
	fmt.Println("  status    - Show migration status")
	fmt.Println("  rollback  - Rollback the last batch of migrations")
	fmt.Println()
	fmt.Println("Flags:")
	fmt.Println("  -config string")
	fmt.Println("        Path to config file (default: config.yaml)")
	fmt.Println("  -command string")
	fmt.Println("        Migration command (default: migrate)")
	fmt.Println("  -help")
	fmt.Println("        Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  go run cmd/migrate/main.go")
	fmt.Println("  go run cmd/migrate/main.go -command status")
	fmt.Println("  go run cmd/migrate/main.go -command rollback")
	fmt.Println("  go run cmd/migrate/main.go -config production.yaml")
}

func showMigrationStatus(status map[string]interface{}) {
	fmt.Println("📊 Migration Status")
	fmt.Println("===================")
	fmt.Printf("Total Migrations: %v\n", status["total_migrations"])
	fmt.Printf("Executed:         %v\n", status["executed"])
	fmt.Printf("Pending:          %v\n", status["pending"])
	fmt.Printf("Last Batch:       %v\n", status["last_batch"])
	
	if executed := status["executed_files"].([]string); len(executed) > 0 {
		fmt.Println("\n✅ Executed Migrations:")
		for _, file := range executed {
			fmt.Printf("  - %s\n", file)
		}
	}
	
	if pending := status["pending_files"].([]string); len(pending) > 0 {
		fmt.Println("\n⏳ Pending Migrations:")
		for _, file := range pending {
			fmt.Printf("  - %s\n", file)
		}
	} else {
		fmt.Println("\n✅ No pending migrations")
	}
}
