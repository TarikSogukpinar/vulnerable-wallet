# Use a recent Go image with CGO support (Debian-based)
FROM golang:latest

# Set working directory
WORKDIR /app

# Copy go.mod and go.sum files first to leverage Docker cache
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the rest of the application source code
COPY . .

# Build the application
# CGO_ENABLED=1 is required for go-sqlite3
RUN CGO_ENABLED=1 GOOS=linux go build -o main .

# Expose the port the app runs on
EXPOSE 3000

# Command to run the executable
CMD ["./main"]
