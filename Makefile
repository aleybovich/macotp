.PHONY: build test clean run install uninstall

BINARY_NAME=macotp
INSTALL_DIR=$(HOME)/.local/bin
PLIST_NAME=com.macotp.daemon.plist
PLIST_SOURCE=daemon/$(PLIST_NAME)
LAUNCHAGENT_DIR=$(HOME)/Library/LaunchAgents

# Build the macOTP app
build:
	go build -o $(BINARY_NAME) cmd/main.go

# Run tests
test:
	go test ./...

# Clean build artifacts
clean:
	rm -f $(BINARY_NAME)

# Run the app
run: build
	-codesign -s - $(BINARY_NAME)
	./$(BINARY_NAME)

# Install to system using binary's --install flag
install: build
	./$(BINARY_NAME) --install

# Uninstall using binary's --uninstall flag
uninstall:
	./$(BINARY_NAME) --uninstall || $(INSTALL_DIR)/$(BINARY_NAME) --uninstall

# Tidy dependencies
tidy:
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Lint (requires golangci-lint)
lint:
	golangci-lint run

# All: tidy, fmt, test, build
all: tidy fmt test build