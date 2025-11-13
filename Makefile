TAG := goapt-08
BIN := goapt
ENTRY := main.go

IN_CTR_ENTRY_DIR := /app/cmd/goapt

.PHONY: local-deps

local-deps:
	mkdir -p ./local-deps/goui ./local-deps/goui-cli ./local-deps/goui-tui-tview
	cp -r ../goui/* ./local-deps/goui/
	cp -r ../goui-cli/* ./local-deps/goui-cli/
	cp -r ../goui-tui-tview/* ./local-deps/goui-tui-tview/

# Build the Docker image
setup: ## Build an image with the environment fully set up
	docker build -t $(TAG) .

all: ## build and run locally
	@make --no-print-directory build
	@make --no-print-directory run

# Run the Docker container, mounting the source code directory
build: ## Build app in the built image
	docker run -v $(PWD):/app -w $(IN_CTR_ENTRY_DIR) $(TAG) go build -o $(BIN) $(ENTRY)

build_locally: ## Build locally
	go build -o ./cmd/goapt/$(BIN) ./cmd/goapt/$(ENTRY)

run: ## Run in the current image
	./cmd/goapt/$(BIN)

debug: ## Interactively run a container in the built image
	docker run -v $(PWD):/app -w $(IN_CTR_ENTRY_DIR) -it $(TAG)

test: ## Run all tests
	@make --no-print-directory test-unit
	@make --no-print-directory test-integration

test-unit: ## Run unit tests
	docker run -v $(PWD):/app -w /app $(TAG) go test -v -short ./...

test-integration: ## Run integration tests
	docker run -v $(PWD):/app -w /app $(TAG) go test -v -run Integration ./...

test-coverage: ## Run tests with coverage
	docker run -v $(PWD):/app -w /app $(TAG) go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Clean up Docker artifacts
clean: ## Remove container and image
	docker stop $$(docker ps -q --filter ancestor=$(TAG)) || true
	docker rm $$(docker ps -aq --filter ancestor=$(TAG)) || true
	docker rmi -f $(TAG) || true

help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":[^:]*?## "}; {printf "\033[38;5;69m%-30s\033[38;5;38m %s\033[0m\n", $$1, $$2}'
