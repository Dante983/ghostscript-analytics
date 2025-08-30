#!/bin/bash

# Ghostscript Analytics Deployment Script

echo "🚀 Ghostscript Analytics Deployment"

# Check if we're deploying to production
if [ "$1" = "production" ]; then
    echo "📦 Deploying to PRODUCTION (HTTPS enforced)"
    export PRODUCTION=true
    export WEB_PORT=80
    export VITE_API_URL=https://api.ghostscript.xyz
    export VITE_WS_URL=wss://api.ghostscript.xyz
    export SSL_CERT_PATH=./ssl
    
    # Check if SSL certificates exist
    if [ ! -d "./ssl" ] || [ ! -f "./ssl/cert.pem" ] || [ ! -f "./ssl/key.pem" ]; then
        echo "❌ ERROR: SSL certificates not found!"
        echo "   Please create ./ssl/cert.pem and ./ssl/key.pem"
        exit 1
    fi
    
    echo "✅ SSL certificates found"
else
    echo "🔧 Deploying to DEVELOPMENT (HTTP allowed)"
    export PRODUCTION=false
    export WEB_PORT=8081
    export VITE_API_URL=http://localhost:8000
    export VITE_WS_URL=ws://localhost:8000
    export SSL_CERT_PATH=/dev/null
fi

echo "🌐 API URL: $VITE_API_URL"
echo "🔌 WebSocket URL: $VITE_WS_URL"
echo "🏗️  Build Environment: $PRODUCTION"
echo "🌐 Web Port: $WEB_PORT"

# Build and start services
echo "🔨 Building and starting services..."
docker-compose down
docker-compose up --build -d

echo "✅ Deployment complete!"
echo ""
if [ "$PRODUCTION" = "true" ]; then
    echo "🌍 Production mode:"
    echo "   - Frontend: https://yourdomain.com"
    echo "   - HTTP → HTTPS redirect enabled"
    echo "   - Strict security policies"
else
    echo "💻 Development mode:"
    echo "   - Frontend: http://localhost:8081"
    echo "   - HTTP access allowed"
    echo "   - Relaxed security for development"
fi
