# Coolify Deployment Guide - Ghostscript Analytics

This guide will help you deploy your Ghostscript Analytics application to Coolify with proper configuration.

## Architecture Overview

Your application requires **5 services** in Coolify:

1. **Backend API** (Go application)
2. **Frontend** (Vue.js SPA) 
3. **MySQL** (Main database)
4. **ClickHouse** (Analytics database)
5. **Redis** (Caching layer)

## Service Configuration

### 1. Backend API Service

**Service Type**: Application
**Source**: Your repository (backend folder)

#### Environment Variables
```env
# Database Configuration
DB_HOST=mysql-service-internal-url
DB_NAME=ghostscript
DB_USER=mysql
DB_PASSWORD=your-mysql-password
DB_PORT=3306

# ClickHouse Configuration  
CLICKHOUSE_HOST=clickhouse-service-internal-url
CLICKHOUSE_DATABASE=default
CLICKHOUSE_USER=analytics
CLICKHOUSE_PASSWORD=your-clickhouse-password
CLICKHOUSE_PORT=9000

# Redis Configuration
REDIS_HOST=redis-service-internal-url
REDIS_PORT=6379
REDIS_DB=0
REDIS_USER=default
REDIS_PASSWORD=your-redis-password

# Application Configuration
PORT=8000
GIN_MODE=release

# CORS Configuration
CORS_ORIGINS=https://ghostscript.xyz,https://www.ghostscript.xyz,https://app.ghostscript.xyz

# Stripe Configuration (Update with actual values)
STRIPE_PUBLISHABLE_KEY=pk_live_your_stripe_publishable_key
STRIPE_SECRET_KEY=sk_live_your_stripe_secret_key
STRIPE_WEBHOOK_SECRET=whsec_your_webhook_secret
STRIPE_PRICE_ID_FREE=price_free_plan_id
STRIPE_PRICE_ID_PRO=price_pro_plan_id  
STRIPE_PRICE_ID_ENTERPRISE=price_enterprise_plan_id
```

#### Dockerfile Location
- Source: `/backend/Dockerfile`
- Build Context: `backend/`

#### Health Check
- Path: `/health`
- Port: `8000`

#### Exposed Port
- `8000`

---

### 2. Frontend Service

**Service Type**: Application  
**Source**: Your repository (frontend folder)

#### Build Environment Variables
Create these in Coolify's build environment:
```env
VITE_API_URL=https://api.ghostscript.xyz
VITE_WS_URL=wss://api.ghostscript.xyz
VITE_APP_TITLE=Ghostscript Analytics
VITE_APP_ENV=production
```

#### Dockerfile Location
- Source: `/frontend/Dockerfile` 
- Build Context: `frontend/`

#### Exposed Port
- `80`

---

### 3. MySQL Service

**Service Type**: Database > MySQL
**Version**: 8.0

#### Environment Variables
```env
MYSQL_ROOT_PASSWORD=your-secure-root-password
MYSQL_DATABASE=ghostscript
MYSQL_USER=mysql
MYSQL_PASSWORD=your-secure-mysql-password
```

#### Volume Mounts
- `/var/lib/mysql` (for data persistence)

#### Initialization Scripts
You can add SQL initialization scripts to set up your schema. Copy any `.sql` files from your `docker/mysql-init/` directory to the database initialization.

---

### 4. ClickHouse Service

**Service Type**: Application (Custom Docker Image)
**Docker Image**: `clickhouse/clickhouse-server:latest`

#### Environment Variables
```env
CLICKHOUSE_DB=default
CLICKHOUSE_USER=analytics
CLICKHOUSE_PASSWORD=your-secure-clickhouse-password
CLICKHOUSE_DEFAULT_ACCESS_MANAGEMENT=1
```

#### Exposed Ports
- `8123` (HTTP interface)
- `9000` (Native interface)

#### Volume Mounts
- `/var/lib/clickhouse` (for data persistence)

#### Initialization Scripts
Copy any initialization scripts from `docker/clickhouse-init/` and mount them to `/docker-entrypoint-initdb.d`

---

### 5. Redis Service

**Service Type**: Database > Redis
**Version**: 7-alpine

#### Configuration
- **Persistence**: Enable RDB snapshots
- **Memory Policy**: `allkeys-lru`

#### Volume Mounts
- `/data` (for data persistence)

---

## Domain Configuration Options

You have **two main approaches** for using your custom domain `ghostscript.xyz`:

### Option 1: Coolify Built-in Domain Management (Recommended)

**Pros**: Automatic SSL, simpler setup, integrated with Coolify
**Cons**: Less control over routing

1. **DNS Configuration**:
   ```
   A record: ghostscript.xyz → your-coolify-server-ip
   A record: www.ghostscript.xyz → your-coolify-server-ip  
   A record: api.ghostscript.xyz → your-coolify-server-ip
   A record: app.ghostscript.xyz → your-coolify-server-ip
   ```

2. **Coolify Service Configuration**:
   - **Frontend**: Set domain to `ghostscript.xyz` (or `app.ghostscript.xyz`)
   - **Backend**: Set domain to `api.ghostscript.xyz`
   - Coolify will automatically handle SSL certificates via Let's Encrypt

### Option 2: VPS Nginx Reverse Proxy (Advanced)

**Pros**: Full control, can add custom middleware, rate limiting, caching
**Cons**: More complex setup, manual SSL management

1. **DNS Configuration**:
   ```
   A record: ghostscript.xyz → your-vps-ip
   A record: www.ghostscript.xyz → your-vps-ip
   A record: api.ghostscript.xyz → your-vps-ip
   ```

2. **Nginx Configuration** (see detailed config below)

3. **Coolify Services**: Keep as internal services (no public domains)

---

## Nginx Reverse Proxy Configuration (Option 2)

If you choose to use your VPS with Nginx, here's the complete configuration:

### `/etc/nginx/sites-available/ghostscript.xyz`

```nginx
# Frontend (Main App)
server {
    listen 80;
    server_name ghostscript.xyz www.ghostscript.xyz app.ghostscript.xyz;
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name ghostscript.xyz www.ghostscript.xyz app.ghostscript.xyz;

    # SSL Configuration
    ssl_certificate /etc/letsencrypt/live/ghostscript.xyz/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/ghostscript.xyz/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-RSA-AES256-GCM-SHA512:DHE-RSA-AES256-GCM-SHA512:ECDHE-RSA-AES256-GCM-SHA384:DHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;

    # Security Headers
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;

    # Proxy to Coolify Frontend Service
    location / {
        proxy_pass http://your-coolify-frontend-internal-ip:port;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Forwarded-Host $host;
        proxy_set_header X-Forwarded-Port $server_port;
        
        # Handle timeouts
        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
    }
}

# API Backend
server {
    listen 80;
    server_name api.ghostscript.xyz;
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name api.ghostscript.xyz;

    # SSL Configuration (same as above)
    ssl_certificate /etc/letsencrypt/live/ghostscript.xyz/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/ghostscript.xyz/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_prefer_server_ciphers off;

    # Security Headers
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;

    # Rate Limiting
    limit_req_zone $binary_remote_addr zone=api:10m rate=10r/s;
    limit_req zone=api burst=20 nodelay;

    # API Routes
    location / {
        proxy_pass http://your-coolify-backend-internal-ip:8000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        # CORS Headers (backup - your backend should handle this)
        add_header Access-Control-Allow-Origin "https://ghostscript.xyz" always;
        add_header Access-Control-Allow-Methods "GET, POST, PUT, DELETE, OPTIONS" always;
        add_header Access-Control-Allow-Headers "Authorization, Content-Type" always;
        
        # Handle preflight requests
        if ($request_method = OPTIONS) {
            return 204;
        }
    }

    # WebSocket Support
    location /ws {
        proxy_pass http://your-coolify-backend-internal-ip:8000;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        # WebSocket timeouts
        proxy_read_timeout 86400s;
        proxy_send_timeout 86400s;
    }

    # Tracking Script (high performance)
    location /gs.js {
        proxy_pass http://your-coolify-backend-internal-ip:8000;
        proxy_cache_bypass $http_pragma $http_authorization;
        proxy_no_cache $http_pragma $http_authorization;
        
        # Caching
        expires 1h;
        add_header Cache-Control "public, max-age=3600";
    }
}
```

### SSL Certificate Setup

```bash
# Install Certbot
sudo apt update
sudo apt install certbot python3-certbot-nginx

# Get SSL certificate
sudo certbot certonly --nginx -d ghostscript.xyz -d www.ghostscript.xyz -d api.ghostscript.xyz -d app.ghostscript.xyz

# Enable the site
sudo ln -s /etc/nginx/sites-available/ghostscript.xyz /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx

# Auto-renewal
sudo crontab -e
# Add: 0 12 * * * /usr/bin/certbot renew --quiet
```

---

## Step-by-Step Deployment

### Phase 1: Database Services

1. **Create MySQL Service**
   - Set up MySQL 8.0 with your database configuration
   - Wait for it to be fully deployed and healthy
   - Note the internal service URL

2. **Create ClickHouse Service**
   - Use the clickhouse/clickhouse-server:latest image
   - Configure with analytics user and database
   - Note the internal service URL

3. **Create Redis Service**
   - Set up Redis 7-alpine
   - Enable persistence
   - Note the internal service URL

### Phase 2: Backend API

1. **Create Backend Application**
   - Connect to your Git repository
   - Set build context to `backend/`
   - Configure all environment variables with internal service URLs
   - Deploy and verify health endpoint responds

### Phase 3: Frontend Application

1. **Update Environment Configuration**
   - Set `VITE_API_URL` to your backend service's public URL
   - Set `VITE_WS_URL` to your backend service's WebSocket URL

2. **Create Frontend Application**
   - Connect to your Git repository  
   - Set build context to `frontend/`
   - Configure build environment variables
   - Deploy

### Phase 4: Database Initialization

1. **Run Database Migrations**
   - Connect to your backend service
   - Execute: `./scripts/migrate_clickhouse.sh`
   - Initialize billing plans: run the Go script `./scripts/initialize_plans.go`

2. **Verify Setup**
   - Check MySQL tables are created
   - Verify ClickHouse analytics tables exist
   - Test Redis connectivity

## Important Configuration Notes

### 1. Internal vs External URLs

- **Internal URLs**: Used for service-to-service communication within Coolify
  - Format: `service-name-internal-url` (provided by Coolify)
  - Use these for `DB_HOST`, `CLICKHOUSE_HOST`, `REDIS_HOST`

- **External URLs**: Public-facing URLs for browser access
  - Format: `https://service-name.coolify.app`
  - Use these for `CORS_ORIGINS` and frontend `VITE_API_URL`

### 2. CORS Configuration

Update your backend's `CORS_ORIGINS` environment variable with:
- Your frontend's public URL
- Any additional domains that will access the API
- Include both `https://domain.com` and `https://www.domain.com` variants

### 3. Environment-Specific Settings

**Production Settings for Backend:**
```env
GIN_MODE=release
```

**Production Settings for Frontend:**
```env
VITE_APP_ENV=production
```

### 4. SSL/TLS

Coolify automatically provides SSL certificates for your services. Make sure:
- Backend API uses HTTPS in production
- WebSocket connections use WSS (secure WebSocket)
- Frontend API calls use HTTPS URLs

## Post-Deployment Steps

### 1. Stripe Setup
- Configure your Stripe webhook endpoint: `https://your-backend.coolify.app/api/v1/stripe/webhook`
- Update Stripe environment variables with production keys
- Test payment flows

### 2. DNS Configuration
- Point `ghostscript.xyz` to your server (Coolify or VPS)
- Configure subdomains: `api.ghostscript.xyz`, `www.ghostscript.xyz`
- Update Stripe webhook endpoint: `https://api.ghostscript.xyz/api/v1/stripe/webhook`
- Verify SSL certificates are working

### 3. Monitoring Setup
- Set up health check monitoring
- Configure log aggregation
- Set up alerts for service failures

### 4. Testing
- Test user registration and login
- Verify analytics tracking works
- Test real-time WebSocket connections
- Confirm billing and subscription flows work

## Troubleshooting

### Common Issues

1. **503 Service Unavailable**
   - Check if all services are healthy
   - Verify internal service URLs are correct
   - Ensure services can communicate with each other

2. **CORS Errors**
   - Verify `CORS_ORIGINS` includes your frontend domain
   - Check that URLs use HTTPS in production

3. **Database Connection Errors**
   - Verify internal service URLs for databases
   - Check that database services are fully initialized
   - Confirm credentials are correct

4. **WebSocket Connection Failed**
   - Ensure `VITE_WS_URL` uses `wss://` protocol
   - Check that the backend WebSocket endpoint is accessible
   - Verify no proxy is blocking WebSocket connections

### Service Dependencies

Deploy in this order to avoid dependency issues:
1. MySQL
2. ClickHouse  
3. Redis
4. Backend API (after databases are ready)
5. Frontend (after backend is deployed)

### Log Monitoring

Monitor logs for each service:
- Backend: Check for database connection errors, API errors
- Frontend: Check for build errors, runtime JavaScript errors
- Databases: Check for initialization errors, connection issues

## Security Considerations

1. **Environment Variables**: Never commit real production secrets to Git
2. **Database Access**: Use strong passwords and limit access to internal networks only
3. **API Keys**: Rotate Stripe keys regularly and use webhooks for sensitive operations
4. **CORS**: Be specific with allowed origins, don't use wildcards in production
5. **Rate Limiting**: Backend includes rate limiting, but consider additional protection at proxy level

This completes your Coolify deployment setup. Each service should be configured with the appropriate environment variables and internal networking for a fully functional analytics platform.