export MAX_RETRIES ?= 0

# Coverage output directory
COVERAGE_DIR ?= coverage

.PHONY: all
all: build test

.PHONY: build
build:
	go build ./...

.PHONY: test
test: test_deps vet
	go test ./... -timeout 120m

.PHONY: test-verbose
test-verbose: test_deps vet
	go test -v ./... -timeout 120m

.PHONY: test-race
test-race: test_deps
	go test -race ./client ./ -timeout 120m

.PHONY: test_deps
test_deps:
	go get -t ./...

.PHONY: vet
vet:
	@echo 'go vet $$(go list ./... | grep -v vendor)'
	@go vet $$(go list ./... | grep -v vendor) ; if [ $$? -eq 1 ]; then \
		echo ""; \
		echo "Vet found suspicious constructs. Please check the reported constructs"; \
		echo "and fix them if necessary before submitting the code for review."; \
		exit 1; \
	fi

.PHONY: coverage
coverage:
	@mkdir -p $(COVERAGE_DIR)
	go test -coverprofile=$(COVERAGE_DIR)/coverage.out ./client ./ ./helpers ./authentication ./crn
	go tool cover -func=$(COVERAGE_DIR)/coverage.out
	@echo "\nCoverage report generated: $(COVERAGE_DIR)/coverage.out"

.PHONY: coverage-html
coverage-html: coverage
	go tool cover -html=$(COVERAGE_DIR)/coverage.out -o $(COVERAGE_DIR)/coverage.html
	@echo "HTML coverage report: $(COVERAGE_DIR)/coverage.html"

.PHONY: coverage-report
coverage-report:
	@mkdir -p $(COVERAGE_DIR)
	@echo "=== Test Coverage Report ===" > $(COVERAGE_DIR)/report.txt
	@echo "Generated: $$(date)" >> $(COVERAGE_DIR)/report.txt
	@echo "" >> $(COVERAGE_DIR)/report.txt
	go test -coverprofile=$(COVERAGE_DIR)/coverage.out ./client ./ ./helpers ./authentication ./crn 2>&1 | tee -a $(COVERAGE_DIR)/report.txt
	@echo "" >> $(COVERAGE_DIR)/report.txt
	@echo "=== Detailed Coverage ===" >> $(COVERAGE_DIR)/report.txt
	go tool cover -func=$(COVERAGE_DIR)/coverage.out >> $(COVERAGE_DIR)/report.txt
	@echo "\nReport saved: $(COVERAGE_DIR)/report.txt"

.PHONY: fmt
fmt:
	gofmt -s -w .

.PHONY: lint
lint:
	@which golangci-lint > /dev/null || echo "golangci-lint not installed"
	golangci-lint run ./... || true

.PHONY: clean
clean:
	rm -rf $(COVERAGE_DIR)
	go clean ./...

.PHONY: help
help:
	@echo "Available targets:"
	@echo "  all            - Build and test"
	@echo "  build          - Build all packages"
	@echo "  test           - Run all tests"
	@echo "  test-verbose   - Run tests with verbose output"
	@echo "  test-race      - Run tests with race detection"
	@echo "  coverage       - Generate coverage report"
	@echo "  coverage-html  - Generate HTML coverage report"
	@echo "  coverage-report- Generate detailed text report"
	@echo "  fmt            - Format code with gofmt"
	@echo "  lint           - Run linter (if installed)"
	@echo "  vet            - Run go vet"
	@echo "  clean          - Clean build artifacts"
