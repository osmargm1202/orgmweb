.PHONY: build install clean test

# Variables
BINARY_NAME=orgmweb
BUILD_DIR=bin
VERSION?=1.0.0
BUILD_TIME=$(shell date +%Y-%m-%dT%H:%M:%S)
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Flags de compilación
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT)"

build:
	@echo "Construyendo $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/orgmweb
	@echo "✓ Binario construido en $(BUILD_DIR)/$(BINARY_NAME)"

install: build
	@echo "Instalando $(BINARY_NAME)..."
	@mkdir -p ~/.local/bin
	@cp $(BUILD_DIR)/$(BINARY_NAME) ~/.local/bin/$(BINARY_NAME)
	@chmod +x ~/.local/bin/$(BINARY_NAME)
	@echo "✓ $(BINARY_NAME) instalado en ~/.local/bin/$(BINARY_NAME)"
	@echo "Asegúrate de que ~/.local/bin está en tu PATH"

clean:
	@echo "Limpiando..."
	@rm -rf $(BUILD_DIR)
	@go clean
	@echo "✓ Limpieza completada"

test:
	@echo "Ejecutando tests..."
	@go test -v ./...

deps:
	@echo "Descargando dependencias..."
	@go mod download
	@go mod tidy
	@echo "✓ Dependencias actualizadas"

run:
	@go run ./cmd/orgmweb


