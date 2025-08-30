# Build stage
FROM node:20-alpine AS builder

WORKDIR /app

# Accept build arguments
ARG VITE_API_URL=http://localhost:8000
ARG VITE_WS_URL=ws://localhost:8000
ARG BUILD_ENV=false
ENV VITE_API_URL=${VITE_API_URL}
ENV VITE_WS_URL=${VITE_WS_URL}
ENV BUILD_ENV=${BUILD_ENV}

# Copy package files
COPY package*.json ./

# Install all dependencies (including dev deps for build)
RUN npm ci && npm cache clean --force

# Copy source code
COPY . .

# Build the application
RUN npm run build

# Production stage
FROM nginx:alpine

# Copy built assets from builder stage
COPY --from=builder /app/dist /usr/share/nginx/html

# Copy both nginx configuration files
COPY nginx.conf.template /etc/nginx/conf.d/default.conf.template
COPY nginx.conf.production /etc/nginx/conf.d/default.conf.production

# Choose nginx configuration based on environment
ARG BUILD_ENV=false
RUN if [ "$BUILD_ENV" = "true" ]; then \
        cp /etc/nginx/conf.d/default.conf.production /etc/nginx/conf.d/default.conf; \
    else \
        cp /etc/nginx/conf.d/default.conf.template /etc/nginx/conf.d/default.conf; \
    fi

# Expose ports
EXPOSE 80
EXPOSE 443

# Start nginx
CMD ["nginx", "-g", "daemon off;"]
