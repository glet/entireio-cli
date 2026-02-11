IMAGE_NAME := entireio-cli-builder
DOCKER := docker

.PHONY: image build test lint shell clean

# Build the Docker image
image:
	$(DOCKER) build -t $(IMAGE_NAME) -f build/Dockerfile .

# Build the binary
build: image
	$(DOCKER) run --rm -v $(PWD):/src -w /src $(IMAGE_NAME) \
		go build -ldflags "-X github.com/entireio/cli/cmd/entire/cli/buildinfo.Version=dev" \
		-o entire ./cmd/entire

# Run tests
test: image
	$(DOCKER) run --rm -v $(PWD):/src -w /src $(IMAGE_NAME) \
		go test ./...

# Run tests with race detection
test-race: image
	$(DOCKER) run --rm -v $(PWD):/src -w /src $(IMAGE_NAME) \
		go test -race ./...

# Run linter
lint: image
	$(DOCKER) run --rm -v $(PWD):/src -w /src $(IMAGE_NAME) \
		golangci-lint run ./...

# Format code
fmt: image
	$(DOCKER) run --rm -v $(PWD):/src -w /src $(IMAGE_NAME) \
		gofmt -s -w .

# Interactive shell in the container
shell: image
	$(DOCKER) run --rm -it -v $(PWD):/src -w /src $(IMAGE_NAME) /bin/bash

# Clean build artifacts
clean:
	rm -f entire
	$(DOCKER) rmi $(IMAGE_NAME) 2>/dev/null || true
