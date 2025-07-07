# Directories
PROTO_DIR := ./proto
GEN_DIR := ./gen/go
PROTO_FILE := $(PROTO_DIR)/auth/auth.proto

# Protoc compiler settings
PROTOC := protoc
PROTOC_OPTS := -I $(PROTO_DIR)
GO_OUT := --go_out=$(GEN_DIR) --go_opt=paths=source_relative
GO_GRPC_OUT := --go-grpc_out=$(GEN_DIR) --go-grpc_opt=paths=source_relative
GO_GRPC_GATEWAY_OUT := --grpc-gateway_out=./gen/go --grpc-gateway_opt=paths=source_relative

.PHONY: all clean generate dependencies run

all: run

run: dependencies
	go run cmd/auth/main.go --config_path=./config/config.yaml

docker-up:
	docker-compose up -d

generate:
	@echo "Generating Protobuf and gRPC files..."
	@mkdir -p $(GEN_DIR)
	$(PROTOC) $(PROTOC_OPTS) $(PROTO_FILE) $(GO_OUT) $(GO_GRPC_OUT)
	@echo "Generating gRPC-gateway files..."
	$(PROTOC) $(PROTOC_OPTS) $(PROTO_FILE) $(GO_GRPC_GATEWAY_OUT)

dependencies:
	go mod tidy

clean:
	@echo "Cleaning generated files..."
	@rm -rf $(GEN_DIR)