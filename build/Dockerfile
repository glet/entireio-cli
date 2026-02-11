FROM golang:1.25.6-alpine

# Install build dependencies
RUN apk add --no-cache \
    git \
    make \
    bash \
    shellcheck \
    curl

# Install golangci-lint
RUN curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | \
    sh -s -- -b /usr/local/bin v2.8.0

WORKDIR /src

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Default command
CMD ["go", "build", "-o", "entire", "./cmd/entire"]
