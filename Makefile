# Bookstore API - Makefile
# Untuk kemudahan menjalankan perintah pengembangan

.PHONY: run build tidy clean help

# Variabel
BINARY_NAME=bookstore-api
BUILD_DIR=./bin
MAIN_PATH=./cmd/main.go

## help: Tampilkan bantuan ini
help:
	@echo "Bookstore API - Available Commands:"
	@echo ""
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

## run: Jalankan aplikasi langsung (development)
run:
	go run $(MAIN_PATH)

## build: Build binary aplikasi
build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	@echo "Binary built: $(BUILD_DIR)/$(BINARY_NAME)"

## tidy: Download dan tidy dependencies
tidy:
	go mod tidy
	go mod download

## clean: Hapus binary hasil build
clean:
	@rm -rf $(BUILD_DIR)
	@echo "Cleaned build directory"

## test: Jalankan semua unit test
test:
	go test ./... -v

## lint: Jalankan linter (perlu golangci-lint)
lint:
	golangci-lint run ./...

## dev: Jalankan dengan hot-reload (perlu air: go install github.com/air-verse/air@latest)
dev:
	air

## setup: Setup environment awal
setup:
	cp .env.example .env
	@echo ".env file created. Please update your database credentials."
