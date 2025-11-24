BINARY := ipcounter
GEN_TESTDATA := testdata-generator
TESTDATA_DIR := test/data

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

generate-testdata:
	@echo "Building test data generator..."
	go build -o $(GEN_TESTDATA) ./test/generation/

testdata-small: generate-testdata
	@mkdir -p $(TESTDATA_DIR)
	./$(GEN_TESTDATA) -count 10000 -unique 80 -invalid 2 -output $(TESTDATA_DIR)/small.txt
	@echo "Generated small test data at $(TESTDATA_DIR)/small.txt"

testdata-medium: generate-testdata
	@mkdir -p $(TESTDATA_DIR)
	./$(GEN_TESTDATA) -count 1000000 -unique 70 -invalid 5 -output $(TESTDATA_DIR)/medium.txt
	@echo "Generated medium test data at $(TESTDATA_DIR)/medium.txt"

testdata-big: generate-testdata
	@mkdir -p $(TESTDATA_DIR)
	./$(GEN_TESTDATA) -count 10000000 -unique 60 -invalid 5 -output $(TESTDATA_DIR)/big.txt
	@echo "Generated big test data at $(TESTDATA_DIR)/big.txt"

tidy:
	go mod tidy

clean:
	rm -f $(BINARY)

clean-testdata:
	rm -rf $(TESTDATA_DIR)/*
	@echo "Cleaned generated test data."