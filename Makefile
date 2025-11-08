.PHONY: build clean install test help

# Build the binary
build:
	@echo "Building cf-dns..."
	@go build -o bin/cf-dns main.go
	@echo "✓ Built successfully to bin/cf-dns"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@echo "✓ Cleaned"

# Install to /usr/local/bin
install: build
	@echo "Installing cf-dns to /usr/local/bin..."
	@cp bin/cf-dns /usr/local/bin/
	@echo "✓ Installed successfully"

# Run tests
test:
	@go test -v ./...

# Show help
help:
	@echo "Available targets:"
	@echo "  build    - Build the binary to bin/cf-dns"
	@echo "  clean    - Remove build artifacts"
	@echo "  install  - Build and install to /usr/local/bin"
	@echo "  test     - Run tests"
	@echo "  help     - Show this help message"
