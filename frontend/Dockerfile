# Build stage
FROM node:20-alpine AS builder

WORKDIR /app

# Enable npm registry mirror for speed
RUN npm config set registry https://registry.npmmirror.com

# Copy dependency files
COPY package*.json ./
# Use npm ci for deterministic builds (requires package-lock.json)
RUN npm install

# Copy source code
COPY . .
RUN npm run build

# Production stage
FROM nginx:alpine

# Copy custom Nginx configuration
COPY nginx.conf /etc/nginx/conf.d/default.conf

# Copy built files
COPY --from=builder /app/dist /usr/share/nginx/html

# Expose port
EXPOSE 80

# No need to change CMD for nginx:alpine
