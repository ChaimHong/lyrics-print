# Stage 1: Build the application
FROM golang:1.21-alpine AS builder

# Set the Current Working Directory inside the container
WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies. They will be cached if the go.mod and go.sum files are not changed
RUN go mod download

# Copy the source code
COPY . .

# Build the Go app
# -o /server: output the executable to the root directory named 'server'
# CGO_ENABLED=0: build a statically linked binary
# GOOS=linux: ensure the binary is built for a Linux environment
RUN CGO_ENABLED=0 GOOS=linux go build -o /server .

# Stage 2: Create the final, minimal image
FROM scratch

# Set the Current Working Directory
WORKDIR /

# Copy the static binary from the builder stage
COPY --from=builder /server /server

# Copy the templates directory
COPY templates/ /templates/

# Expose port 8080 to the outside world
EXPOSE 8080

# Command to run the executable
# The server will listen on port 8080 by default
ENTRYPOINT ["/server", "-port", "8080"]
