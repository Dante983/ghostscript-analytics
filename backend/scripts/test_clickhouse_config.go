package main

import (
	"fmt"
	"log"
	"os"

	"ghostscript-analytics/internal/config"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Print all relevant environment variables
	fmt.Println("Environment variables:")
	fmt.Printf("CLICKHOUSE_HOST: %s\n", os.Getenv("CLICKHOUSE_HOST"))
	fmt.Printf("CLICKHOUSE_PORT: %s\n", os.Getenv("CLICKHOUSE_PORT"))
	fmt.Printf("CLICKHOUSE_USER: %s\n", os.Getenv("CLICKHOUSE_USER"))
	fmt.Printf("CLICKHOUSE_PASSWORD: %s\n", os.Getenv("CLICKHOUSE_PASSWORD"))
	fmt.Printf("CLICKHOUSE_DB: %s\n", os.Getenv("CLICKHOUSE_DB"))

	// Load configuration
	cfg := config.Load()

	fmt.Println("\nLoaded configuration:")
	fmt.Printf("ClickHouse.Host: %s\n", cfg.ClickHouse.Host)
	fmt.Printf("ClickHouse.Port: %s\n", cfg.ClickHouse.Port)
	fmt.Printf("ClickHouse.User: %s\n", cfg.ClickHouse.User)
	fmt.Printf("ClickHouse.Password: %s\n", cfg.ClickHouse.Password)
	fmt.Printf("ClickHouse.Database: %s\n", cfg.ClickHouse.Database)

	fmt.Println("\nTest connection URL:")
	fmt.Printf("http://%s:%s@%s:%s/%s\n",
		cfg.ClickHouse.User,
		cfg.ClickHouse.Password,
		cfg.ClickHouse.Host,
		cfg.ClickHouse.Port,
		cfg.ClickHouse.Database)
}
