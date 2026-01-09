## Build stage
FROM node:20-alpine AS builder

WORKDIR /app

# Install dependencies
COPY package*.json ./
RUN npm install

# Copy source code
COPY . .

# Build the production bundle (using relative URLs, nginx will proxy)
RUN npm run build

## Runtime stage
FROM nginx:alpine

WORKDIR /usr/share/nginx/html

# Copy custom nginx config (SPA friendly)
COPY nginx.conf /etc/nginx/conf.d/default.conf

# Copy built assets from the builder stage
COPY --from=builder /app/dist ./

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]


