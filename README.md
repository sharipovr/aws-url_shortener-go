# AWS URL Shortener (Go)

[![CI](https://github.com/sharipovr/aws-url_shortener-go/actions/workflows/ci.yml/badge.svg)](https://github.com/sharipovr/aws-url_shortener-go/actions/workflows/ci.yml)

Serverless URL shortener built with AWS Lambda, API Gateway, and DynamoDB.

## Architecture

```
┌──────────┐     ┌─────────────────┐     ┌────────────────┐     ┌───────────┐
│  Client  │────▶│  API Gateway    │────▶│  Lambda (Go)   │────▶│ DynamoDB  │
│          │     │  /urls (POST)   │     │  create        │     │           │
└──────────┘     │  /{code} (GET)  │     │  redirect      │     └───────────┘
                 └─────────────────┘     └────────────────┘
```

## Performance Comparison

| Metric | Go | Python | Difference |
|--------|-----|--------|------------|
| **Memory Used** | 39 MB | 83 MB | **2x less** |
| **Cold Start** | ~100ms | ~500ms | **5x faster** |
| **Binary Size** | ~8 MB | N/A | Compiled |

## API Usage

### Create Short URL

```bash
curl -X POST https://YOUR_API.execute-api.us-east-1.amazonaws.com/prod/urls \
  -H "Content-Type: application/json" \
  -d '{"url": "https://github.com"}'
```

### Redirect

```bash
curl -L https://YOUR_API.execute-api.us-east-1.amazonaws.com/prod/abc1234
```

## Project Structure

```
aws-url_shortener-go/
├── cmd/
│   ├── create/
│   │   ├── main.go          # Create URL handler
│   │   └── main_test.go     # Unit tests
│   └── redirect/
│       └── main.go          # Redirect handler
├── template.yaml            # AWS SAM template
├── Makefile                 # Build commands
├── go.mod
└── README.md
```

## Development

### Prerequisites
- Go 1.22+
- AWS CLI
- AWS SAM CLI

### Build & Test

```bash
# Get dependencies
go mod tidy

# Run tests
go test -v ./...

# Build
sam build
```

### Deploy

```bash
# First time
sam deploy --guided

# Subsequent
sam deploy
```

## Tech Stack

| Component | Technology |
|-----------|------------|
| Runtime | Go 1.22 |
| Compute | AWS Lambda (provided.al2023) |
| API | Amazon API Gateway |
| Database | Amazon DynamoDB |
| IaC | AWS SAM |

## Cleanup

```bash
sam delete --stack-name url-shortener-go
```

## License

MIT
