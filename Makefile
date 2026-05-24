APP_NAME    = go-sdk-demo
BINARY      = ./$(APP_NAME)
DOCKER_IMG  = $(APP_NAME)
GOPATH      ?= $(HOME)/go

VERSION_TAG = $(shell git describe --abbrev=0 --tags 2>/dev/null || echo "dev")
VERSION_BRANCH := main
ifneq ($(shell git rev-parse --abbrev-ref HEAD 2>/dev/null),HEAD)
VERSION_BRANCH := $(shell git rev-parse --abbrev-ref HEAD)
endif
ifeq ($(VERSION_BRANCH), main)
VERSION = $(VERSION_TAG)
else
VERSION = $(VERSION_TAG)-$(VERSION_BRANCH)
endif

.PHONY: default
default: native;

all: clean lint gosec native docker

# ---- Native build ----
native:
	@echo "-[ Building $(APP_NAME) ]-"
	go build -ldflags "-s -w -X main.Version=$(VERSION)" -o "$(BINARY)" ./cmd/$(APP_NAME)

# ---- Docker build ----
docker:
	@echo "-[ Building Docker image $(DOCKER_IMG):$(VERSION) ]-"
	docker build --build-arg BUILD_VERSION=$(VERSION) -t "$(DOCKER_IMG):$(VERSION)" .

# ---- Clean ----
clean:
	@echo "-[ Cleaning ]-"
	rm -f $(BINARY)

# ---- Lint ----
lint:
	@echo "-[ Linting ]-"
	golangci-lint run ./...

# ---- Security ----
gosec:
	@echo "-[ Running gosec ]-"
	gosec ./...

# ---- Help ----
help:
	@echo "-[ Showing Help ]-"
	@echo "usage: make [target]"
	@echo ""
	@echo " native   Build using native Go (default if no target supplied)."
	@echo " docker   Build Docker image."
	@echo " clean    Deletes the compiled binary."
	@echo " lint     Lint with golangci-lint."
	@echo " gosec    Run gosec security scanner."
	@echo " all      Runs: clean lint test native docker."
	@echo " help     Show this help."
