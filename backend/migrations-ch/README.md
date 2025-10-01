# ClickHouse Migrations

This directory contains ClickHouse database migrations that run automatically when the server starts.

## How It Works

1. **Automatic Execution**: Migrations run automatically on server startup, similar to MySQL migrations
2. **Sequential Ordering**: Migrations are executed in alphabetical order based on filename
3. **Tracking**: Executed migrations are tracked in the `analytics.clickhouse_migrations` table
4. **Idempotent**: Migrations that have already been executed will be skipped

## Migration File Naming Convention

Migration files should follow this naming pattern:
```
XXX_description.sql
```

Where:
- `XXX` is a sequential number (e.g., 001, 002, 003)
- `description` is a brief description of what the migration does
- `.sql` extension is required

### Examples:
- `001_add_utm_columns.sql`
- `002_add_referrer_index.sql`
- `003_add_custom_events_table.sql`

## Creating a New Migration

1. Create a new `.sql` file in this directory
2. Use the next sequential number in the filename
3. Write your ClickHouse SQL statements
4. Add comments to document what the migration does

### Example Migration File:

```sql
-- Migration: Add user engagement metrics
-- This migration adds columns for tracking user engagement

ALTER TABLE analytics.page_views 
ADD COLUMN IF NOT EXISTS scroll_depth Int32 DEFAULT 0;

ALTER TABLE analytics.page_views 
ADD COLUMN IF NOT EXISTS time_on_page Int32 DEFAULT 0;
```

## Important Notes

### Use IF NOT EXISTS
Always use `IF NOT EXISTS` or `IF EXISTS` clauses to make migrations idempotent:
```sql
ALTER TABLE analytics.page_views 
ADD COLUMN IF NOT EXISTS new_column String DEFAULT '';
```

### Multiple Statements
You can have multiple SQL statements in a single migration file. Separate them with semicolons:
```sql
ALTER TABLE analytics.page_views ADD COLUMN IF NOT EXISTS column1 String DEFAULT '';
ALTER TABLE analytics.page_views ADD COLUMN IF NOT EXISTS column2 Int32 DEFAULT 0;
CREATE TABLE IF NOT EXISTS analytics.new_table (...);
```

### Comments
Use SQL comments to document your migrations:
```sql
-- This is a single-line comment
# This also works as a comment
```

## Migration Execution

### Automatic Execution (Recommended)
Migrations run automatically when:
- The server starts up
- You push to master (in production)
- Docker container restarts

### Manual Execution (Development)
If you need to test migrations locally without restarting the server:
```bash
# Start the server (migrations run on startup)
make run

# Or build and run directly
go run cmd/server/main.go
```

## Deployment

When you push to master:
1. Your code is deployed
2. Docker container is rebuilt
3. Server starts up
4. MySQL migrations run first
5. ClickHouse migrations run automatically
6. Server becomes available

## Migration Status

The migration system tracks:
- **Migration Name**: The filename of the migration
- **Batch Number**: Migrations run together get the same batch number
- **Created At**: When the migration was executed

Check the `analytics.clickhouse_migrations` table to see execution history:
```sql
SELECT * FROM analytics.clickhouse_migrations ORDER BY created_at DESC;
```

## Troubleshooting

### Migration Failed During Startup
If a migration fails:
1. The server will not start
2. Check the error logs for details
3. Fix the migration file
4. Restart the server

### Migration Already Executed
If you need to re-run a migration:
1. Remove it from the `analytics.clickhouse_migrations` table
2. Restart the server

```sql
DELETE FROM analytics.clickhouse_migrations WHERE name = '001_your_migration.sql';
```

### Testing Migrations Locally
Before pushing to production:
1. Test migrations locally
2. Verify data integrity
3. Check performance impact on large tables

## Best Practices

1. **Keep migrations small and focused**: One migration = one logical change
2. **Test locally first**: Always test migrations on your local environment
3. **Use transactions where possible**: Though ClickHouse has limited transaction support
4. **Document your changes**: Add comments explaining what and why
5. **Never modify executed migrations**: Create a new migration to make changes
6. **Backup production data**: Before running migrations on production

## Examples

### Adding a Column
```sql
-- Migration: Add device_type column for mobile analytics
ALTER TABLE analytics.page_views 
ADD COLUMN IF NOT EXISTS device_type String DEFAULT 'unknown';
```

### Creating an Index
```sql
-- Migration: Add index for faster UTM filtering
ALTER TABLE analytics.page_views 
ADD INDEX IF NOT EXISTS idx_utm_campaign (utm_campaign) TYPE minmax GRANULARITY 4;
```

### Creating a New Table
```sql
-- Migration: Create custom events tracking table
CREATE TABLE IF NOT EXISTS analytics.custom_events (
    event_id String,
    website_id String,
    event_name String,
    event_data String,
    timestamp DateTime DEFAULT now(),
    visitor_id String,
    session_id String
) ENGINE = MergeTree()
ORDER BY (website_id, timestamp)
PARTITION BY toYYYYMM(timestamp);
```

## Migration History

- `001_add_utm_columns.sql` - Added UTM tracking columns for campaign analytics

