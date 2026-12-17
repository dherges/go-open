.PHONY: build build-linux-amd64 clean

BIN := ./bin
TARGET := open

LOCAL_HOST ?= 127.0.0.1
LOCAL_PORT ?= 8080

build:
	@echo "=== Compiling $(TARGET) ==="
	@mkdir -p $(BIN)
	go build -o $(BIN)/$(TARGET) ./cmd/$(TARGET)
	@echo "Done! All binaries in $(BIN)/"

clean:
	@echo "Cleaning up old builds..."
	go clean -cache
	@rm -rf $(BIN)

serve: build
	@echo "=== Serving $(TARGET) ==="
	$(BIN)/$(TARGET)

run: build
	@echo "=== Launching & Testing $(TARGET) ==="
	$(BIN)/$(TARGET) & pid=$$!; \
	trap "echo '=== Cleaning Up ==='; kill $$pid 2>/dev/null || true" EXIT INT TERM; \
	sleep 0.5; \
	echo "Executing: curl http://$(LOCAL_HOST):$(LOCAL_PORT)/"; \
	echo "------------------------------------------------"; \
	curl --silent http://$(LOCAL_HOST):$(LOCAL_PORT)/; \
	echo "------------------------------------------------"

test:
	@echo "=== Running Go Tests ==="
	go test -v ./...
