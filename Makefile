BIN := bin/tui

.PHONY: run build test vet fmt tidy clean

run: ## Run the app
	go run .

build: ## Build binary into ./bin
	go build -o $(BIN) .

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -s -w .

tidy:
	go mod tidy

clean:
	rm -rf bin
