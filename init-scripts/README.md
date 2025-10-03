# Database Initialization Scripts

These scripts are used to initialize your MySQL and ClickHouse databases when deploying to Coolify.

## Files

- `mysql-init.sql` - Creates all MySQL tables and initial data
- `clickhouse-init.sql` - Creates ClickHouse analytics tables and materialized views

## Usage in Coolify

### For MySQL Service

1. Copy the contents of `mysql-init.sql`
2. In your MySQL service configuration in Coolify:
   - Go to "Advanced" or "Initialization Scripts" section
   - Add the SQL content as an initialization script
   - Ensure it runs on first container startup

### For ClickHouse Service

1. Copy the contents of `clickhouse-init.sql`
2. In your ClickHouse service configuration in Coolify:
   - Mount this file to `/docker-entrypoint-initdb.d/init.sql`
   - Or execute it manually after the service starts

## Manual Execution

If you need to run these scripts manually:

### MySQL
```bash
mysql -h your-mysql-host -u mysql -p ghostscript < mysql-init.sql
```

### ClickHouse
```bash
curl -X POST 'http://analytics:password@your-clickhouse-host:8123/' \
  --data-binary @clickhouse-init.sql
```

## Default Credentials

The MySQL script creates a default admin user:
- **Email**: admin@clickalytic.local
- **Password**: admin123

⚠️ **IMPORTANT**: Change this password immediately after deployment!

## Tables Created

### MySQL Tables
- `users` - User accounts and authentication
- `websites` - Website tracking configurations
- `api_keys` - API access keys
- `plans` - Subscription plans
- `subscriptions` - User subscriptions
- `payments` - Payment history
- `usage_histories` - Usage tracking

### ClickHouse Tables
- `page_views` - Individual page view events
- `sessions` - User sessions
- `events` - Custom events
- `daily_stats` - Daily aggregated statistics
- `hourly_stats` - Hourly aggregated statistics

### Materialized Views
- `daily_stats_mv` - Auto-aggregation for daily stats
- `hourly_stats_mv` - Auto-aggregation for hourly stats

## Notes

- All tables use appropriate indexes for performance
- ClickHouse tables include TTL (Time To Live) settings for automatic data cleanup
- The scripts are idempotent - safe to run multiple times
- Foreign key constraints ensure data integrity in MySQL
