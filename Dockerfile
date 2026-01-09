# Build stage
FROM golang:1.25-alpine AS builder

# Install buf and required tools
RUN apk add --no-cache git curl unzip
RUN curl -sSL "https://github.com/bufbuild/buf/releases/latest/download/buf-Linux-x86_64" -o "/usr/local/bin/buf" && \
    chmod +x /usr/local/bin/buf

# Set working directory
WORKDIR /build

# Copy dependency files
COPY go.mod go.sum ./
RUN go mod download

# Install protoc plugins required by buf
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
RUN go install connectrpc.com/connect/cmd/protoc-gen-connect-go@latest

# Ensure Go bin directory is in PATH
ENV PATH="${PATH}:/go/bin"

# Copy buf configuration files
#COPY buf.yaml buf.gen.yaml buf.lock ./

# Copy proto files
#COPY greet/ ./greet/

# Generate protobuf code
#RUN buf generate

# Copy source code
COPY cmd/ ./cmd/
COPY gen/ ./gen/

# Build the server application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server ./cmd/server

# Runtime stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /build/server .

# Expose the port the server runs on
EXPOSE 8080

# Run the server
CMD ["./server"]

