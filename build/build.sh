#!/bin/bash
set -euo pipefail

cd "$(dirname "$0")/.."

IMAGE_NAME="entireio-cli-builder"

# Build Docker image if needed
if ! docker image inspect "$IMAGE_NAME" &>/dev/null; then
    echo "Building Docker image..."
    docker build -t "$IMAGE_NAME" -f build/Dockerfile .
fi

case "${1:-build}" in
    build)
        echo "Building binary..."
        docker run --rm -v "$PWD":/src -w /src "$IMAGE_NAME" \
            go build -ldflags "-X github.com/entireio/cli/cmd/entire/cli/buildinfo.Version=dev" \
            -o entire ./cmd/entire
        echo "Built: ./entire"
        ;;
    test)
        echo "Running tests..."
        docker run --rm -v "$PWD":/src -w /src "$IMAGE_NAME" go test ./...
        ;;
    lint)
        echo "Running linter..."
        docker run --rm -v "$PWD":/src -w /src "$IMAGE_NAME" golangci-lint run ./...
        ;;
    fmt)
        echo "Formatting code..."
        docker run --rm -v "$PWD":/src -w /src "$IMAGE_NAME" gofmt -s -w .
        ;;
    shell)
        echo "Starting shell..."
        docker run --rm -it -v "$PWD":/src -w /src "$IMAGE_NAME" /bin/bash
        ;;
    clean)
        echo "Cleaning..."
        rm -f entire
        docker rmi "$IMAGE_NAME" 2>/dev/null || true
        ;;
    rebuild)
        echo "Rebuilding Docker image..."
        docker build --no-cache -t "$IMAGE_NAME" -f build/Dockerfile .
        ;;
    *)
        echo "Usage: $0 {build|test|lint|fmt|shell|clean|rebuild}"
        exit 1
        ;;
esac
