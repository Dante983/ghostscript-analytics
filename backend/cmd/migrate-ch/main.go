package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"clickalytic-analytics/internal/config"
	"clickalytic-analytics/internal/database"
)

func main() {
	// Parse command line flags
	var (
		command = flag.String("command", "migrate", "Migration command: migrate, status")
		help    = flag.Bool("help", false, "Show help")
	)
	flag.Parse()

	if *help {
		showHelp()
		return
	}

	// Load configuration
	cfg := config.Load()

	// Initialize ClickHouse connection
	if err := database.InitClickHouse(cfg); err != nil {
		log.Fatalf("Failed to connect to ClickHouse: %v", err)
	}

	conn := database.GetClickHouse()

	// Create migration service
	migrationService := database.NewClickHouseMigrationService(conn)

	ctx := context.Background()

	// Execute command
	switch *command {
	case "migrate":
		if err := migrationService.RunMigrations(); err != nil {
			log.Fatalf("Migration failed: %v", err)
		}
		fmt.Println("✅ ClickHouse migrations completed successfully")

	case "status":
		status, err := migrationService.GetMigrationStatus(ctx)
		if err != nil {
			log.Fatalf("Failed to get migration status: %v", err)
		}
		showMigrationStatus(status)

	default:
		fmt.Printf("Unknown command: %s\n", *command)
		showHelp()
		os.Exit(1)
	}
}

func showHelp() {
	fmt.Println("🚀 Ghostscript Analytics ClickHouse Migration Tool")
	fmt.Println("==================================================")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  go run cmd/migrate-ch/main.go [flags]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  migrate   - Run all pending ClickHouse migrations (default)")
	fmt.Println("  status    - Show ClickHouse migration status")
	fmt.Println()
	fmt.Println("Flags:")
	fmt.Println("  -command string")
	fmt.Println("        Migration command (default: migrate)")
	fmt.Println("  -help")
	fmt.Println("        Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  go run cmd/migrate-ch/main.go")
	fmt.Println("  go run cmd/migrate-ch/main.go -command status")
	fmt.Println()
	fmt.Println("Note: Migrations run automatically on server startup.")
	fmt.Println("      This tool is mainly for debugging and checking status.")
}

func showMigrationStatus(status map[string]interface{}) {
	fmt.Println("📊 ClickHouse Migration Status")
	fmt.Println("===============================")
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
