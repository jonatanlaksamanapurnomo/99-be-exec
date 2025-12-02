.PHONY: deps mocks build test run-listing run-user run-public clean

# Install dependencies
deps:
	go mod tidy
	go install go.uber.org/mock/mockgen@latest

# Generate mocks
mocks:
	go generate ./user_service/interfaces/...

# Build services
build:
	go build -o bin/user_service ./user_service

# Run tests
test:
	go test -v ./user_service/...

# Run services
run-listing:
	python3 listing_service.py --port=6000 --debug=true

run-user:
	go run ./user_service --port=6001 --debug=true

# Clean
clean:
	rm -rf bin/
	rm -f users.db listings.db
