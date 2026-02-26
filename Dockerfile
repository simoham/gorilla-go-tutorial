# --- Stage 1: Builder Stage ---
# Use an official Go image with necessary tools to build the binary
FROM golang:1.18-alpine AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy the go.mod and go.sum files to leverage Docker caching for dependencies
COPY go.mod go.sum ./

# Download the module dependencies
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the Go application, statically linked
# CGO_ENABLED=0 ensures a static binary that doesn't rely on host libraries
RUN CGO_ENABLED=0 GOOS=linux go build -v -x -o main .

RUN ls -la

# --- Stage 2: Runtime Stage ---
# Start from scratch (an empty image) for a minimal final image size
FROM alpine:3.23.3

# Add ca-certificates if your application needs to make HTTPS requests (most do)
#RUN apk --no-cache add ca-certificates # (Use this line if using an alpine base in stage 2)

# Copy the built binary from the 'builder' stage to the final image
COPY --from=builder /app/main /main

# Expose the port your application listens on (e.g., 8080)
EXPOSE 8080

# Define the command to run the executable when the container starts
CMD ["/main"]

