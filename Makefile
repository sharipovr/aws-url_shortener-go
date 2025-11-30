.PHONY: build clean deploy test

# Build all Lambda functions
build:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bootstrap cmd/create/main.go
	mkdir -p .aws-sam/build/CreateUrlFunction
	mv bootstrap .aws-sam/build/CreateUrlFunction/
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bootstrap cmd/redirect/main.go
	mkdir -p .aws-sam/build/RedirectFunction
	mv bootstrap .aws-sam/build/RedirectFunction/

# Build for SAM
sam-build:
	sam build

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -cover ./...

# Deploy to AWS
deploy: sam-build
	sam deploy

# Deploy with guided setup
deploy-guided: sam-build
	sam deploy --guided

# Clean build artifacts
clean:
	rm -rf .aws-sam
	rm -f bootstrap
	rm -f */bootstrap

# Get dependencies
deps:
	go mod tidy
	go mod download

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

