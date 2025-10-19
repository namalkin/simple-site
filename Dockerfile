FROM golang:1.21-alpine

WORKDIR /app

# Copy go mod files first
COPY go.mod ./

# Install build dependencies
RUN apk add --no-cache git

# Download dependencies
RUN go mod download

# Install swag
RUN go install github.com/swaggo/swag/cmd/swag@latest

# Copy the rest of the application
COPY . .

# Generate Swagger documentation
RUN swag init

RUN go mod tidy
RUN go build -o main .

EXPOSE 8080

CMD ["./main"]
