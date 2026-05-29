
.PHONY: gen build clean

.gen:
	@echo "Generating code..."
	@protoc -I api/proto --go_out=. --go_opt=module=dapr-tutorial --go-grpc_out=. --go-grpc_opt=module=dapr-tutorial --grpc-gateway_out=module=dapr-tutorial .\api\proto\user\v1\user.proto
	@echo "Code generation completed."

build:
	@echo "Building the application..."
	@go build -o build/bin/grpc-gateway ./cmd/grpc-gateway/main.go
	@echo "Build completed."

clean:
	@echo "Cleaning up generated files..."
	@rm -rf build/bin/grpc-gateway
	@echo "Clean completed."