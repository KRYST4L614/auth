PROTO_DIR := ./proto
GEN_DIR := ./gen/go
PROTO_FILE := $(PROTO_DIR)/auth/auth.proto

PROTOC := protoc
PROTOC_OPTS := -I $(PROTO_DIR)

GO := go
GO_OUT := --go_out=$(GEN_DIR) --go_opt=paths=source_relative
GO_GRPC_OUT := --go-grpc_out=$(GEN_DIR) --go-grpc_opt=paths=source_relative
GO_GRPC_GATEWAY_OUT := --grpc-gateway_out=./gen/go --grpc-gateway_opt=paths=source_relative

.PHONY: all run build generate test test-cover dependencies lint lint-fix clean

all: run

run: dependencies
	$(GO) run cmd/auth/main.go --config_path=./config/config.yaml

build: generate
	$(GO) build -o auth-service ./cmd/auth

docker-up:
	docker-compose up -d

generate: dependencies
	@mkdir -p $(GEN_DIR)
	$(PROTOC) $(PROTOC_OPTS) $(PROTO_FILE) $(GO_OUT) $(GO_GRPC_OUT)
	$(PROTOC) $(PROTOC_OPTS) $(PROTO_FILE) $(GO_GRPC_GATEWAY_OUT)
	

test:
	$(GO) generate ./...
	$(GO) test ./internal/...

test-cover:
	$(GO) generate ./...
	$(GO) test ./internal/... -coverprofile=coverage.txt
	$(GO) tool cover -html coverage.txt -o index.html

lint:
	golangci-lint run ./...

lint-fix:
	golangci-lint run ./... --fix


dependencies:
	$(GO) install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.10
	$(GO) install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
	$(GO) install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.27.3
	$(GO) install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8
	$(GO) install go.uber.org/mock/mockgen@v0.6.0
	$(GO) mod tidy

clean:
	@rm -rf $(GEN_DIR)