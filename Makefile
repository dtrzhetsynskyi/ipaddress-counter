BINARY := ipcounter

.PHONY: all build run lint test tidy clean

all: build

build:
	go build -o $(BINARY) ./cmd/$(BINARY)

run:
	@if [ -z "$(ARGS)" ]; then \
		echo "usage: make run ARGS=\"-w <workers> -b <buffer> <file>\""; \
		exit 1; \
	fi
	./$(BINARY) $(ARGS)

lint:
	@if ! command -v golangci-lint >/dev/null 2>&1; then \
		echo "golangci-lint not installed: skipping lint"; \
		exit 0; \
	fi
	golangci-lint run

test:
	go test ./... -race -v

benchmark:
	go test -bench=. -benchmem ./...

tidy:
	go mod tidy

clean:
	rm -f $(BINARY)