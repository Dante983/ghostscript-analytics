# Database Migration System

This document explains how the database migration system works in Ghostscript Analytics.

## Overview

The application uses a **dual-database architecture**:
- **MySQL**: For user data, websites, subscriptions, and privacy settings
- **ClickHouse**: For analytics data (page views, events, sessions)

Each database has its own initialization process:

## MySQL Migrations (Automatic)

### How It Works

1. **Automatic on Startup**: Migrations run automatically when the server starts
2. **Go-based**: Written in Go using GORM and raw SQL
3. **Versioned**: Each migration is tracked in the `migrations` table
4. **Rollback Support**: Can undo the last batch of migrations

### Migration Files

Migrations are stored in `backend/migrations/` and follow this naming convention:
- `001_initial_schema.sql` (if you have one)
- `002_create_privacy_tables.sql` (current)
- `003_future_feature.sql` (future)

### Current Migrations

- **002_create_privacy_tables.sql**: Creates GDPR/CCPA compliance tables
  - `privacy_consents` - Visitor consent tracking
  - `data_retention_policies` - Data retention settings
  - `data_deletion_requests` - GDPR deletion requests
  - `privacy_settings` - Website privacy configuration
  - `privacy_audit_logs` - Privacy action audit trail
- **003_add_email_confirmation.sql**: Adds email verification system
- **004_fix_email_confirmation_constraint.sql**: Fixes email confirmation constraints
- **005_add_intended_plan.sql**: Adds intended plan tracking for registration
- **006_add_premium_features.sql**: Adds premium feature flags (events, UTM, geo, device stats)

## ClickHouse Initialization (Manual)

### How It Works

1. **Separate Process**: ClickHouse tables are initialized separately from MySQL
2. **Script-based**: Uses shell scripts and SQL files
3. **Manual Execution**: Run when setting up a new environment

### Files

- `scripts/init_clickhouse.sql` - ClickHouse table definitions
- `scripts/init_clickhouse.sh` - Initialization script
- `scripts/migrate_clickhouse_utm.sh` - Migration to add UTM columns to existing tables

### ClickHouse Tables

- `page_views` - Page view analytics data (includes UTM tracking columns)
- `events` - Custom event tracking
- `sessions` - User session data
- `daily_stats_mv` - Materialized view for daily stats
- `hourly_stats_mv` - Materialized view for hourly stats

### ClickHouse Migrations

For existing ClickHouse tables that need schema updates:

```bash
# Run ClickHouse migration to add UTM columns
make migrate-clickhouse

# Or run the script directly
./scripts/migrate_clickhouse_utm.sh
```

**Note:** ClickHouse migrations must be run separately in production after deployment. They are not automatically executed like MySQL migrations.

## Commands

### Makefile Commands

```bash
# MySQL Migrations
make migrate          # Run all pending migrations
make migrate-status   # Show migration status
make migrate-rollback # Rollback last batch

# ClickHouse
make init-clickhouse  # Initialize ClickHouse tables

# Development
make dev-setup        # Setup complete development environment
```

### Direct Go Commands

```bash
# Migration commands
go run cmd/migrate/main.go                    # Run migrations
go run cmd/migrate/main.go -command status    # Show status
go run cmd/migrate/main.go -command rollback  # Rollback

# Server (includes auto-migration)
go run cmd/server/main.go
```

## Production Deployment

### MySQL Migrations (Automatic)

When you deploy to production:

1. **Push Code** → Git triggers deployment
2. **Docker Build** → New image with migrations
3. **Container Starts** → MySQL migrations run automatically
4. **Server Ready** → Database always up to date

**No manual database work needed for MySQL!**

### ClickHouse Migrations (Manual)

After deploying code that requires ClickHouse schema changes:

1. **SSH into production** or access Dokploy container
2. **Run migration**:
   ```bash
   make migrate-clickhouse
   # or
   ./scripts/migrate_clickhouse_utm.sh
   ```
3. **Verify** migration completed successfully

**Important:** Run ClickHouse migrations AFTER code is deployed but BEFORE the new features are fully enabled.

### Migration Status API

Check migration status via HTTP:
```bash
curl http://localhost:8000/migrations/status
```

Response:
```json
{
  "total_migrations": 1,
  "executed": 1,
  "pending": 0,
  "executed_files": ["002_create_privacy_tables.sql"],
  "pending_files": [],
  "last_batch": 1
}
```

## Development Workflow

### Adding New Migrations

1. **Create Migration File**:
   ```sql
   -- backend/migrations/003_new_feature.sql
   CREATE TABLE new_table (
     id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
     -- ... columns
   );
   ```

2. **Test Locally**:
   ```bash
   make migrate
   make migrate-status
   ```

3. **Commit and Deploy**: Migration runs automatically in production

### Rollback (if needed)

```bash
make migrate-rollback
```

⚠️ **Warning**: Rollbacks can cause data loss. Use with caution in production.

## Troubleshooting

### Common Issues

1. **Migration Fails**: Check MySQL logs and ensure database is accessible
2. **ClickHouse Not Ready**: Ensure ClickHouse is running before running init script
3. **Permission Denied**: Verify database user has CREATE/ALTER permissions

### Debug Commands

```bash
# Check MySQL connection
go run cmd/migrate/main.go -command status

# Check ClickHouse connection
./scripts/init_clickhouse.sh

# View migration logs
docker logs <container-name>
```

## Architecture Benefits

1. **Separation of Concerns**: Analytics vs. user data
2. **Performance**: ClickHouse optimized for analytics queries
3. **Scalability**: Each database can scale independently
4. **Compliance**: GDPR/CCPA features built into MySQL
5. **Automation**: Zero-downtime deployments with auto-migrations

## Security Notes

- Migrations run with the same database permissions as the application
- Ensure database user has minimal required permissions
- Consider using separate migration user for production
- Audit migration files before deployment
