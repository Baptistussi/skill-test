# 1) Build stage
FROM golang:1.22 AS builder

WORKDIR /app

# Download modules first for caching
COPY go.mod go.sum ./
RUN go mod download

# Copy all source
COPY . .

# Build Go binary statically
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o student-report-service .

# 2) Final minimal image
FROM alpine:3.20

WORKDIR /app

COPY --from=builder /app/student-report-service .

# Expose the service port
EXPOSE 8080

# Run the service
ENTRYPOINT ["./student-report-service"]
