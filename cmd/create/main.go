package main

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go/aws"
)

// Request body for creating a short URL
type CreateRequest struct {
	URL string `json:"url"`
}

// Response body after creating a short URL
type CreateResponse struct {
	ShortCode   string `json:"short_code"`
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
	CreatedAt   string `json:"created_at"`
}

// Error response
type ErrorResponse struct {
	Error string `json:"error"`
}

var tableName string
var dynamoClient *dynamodb.Client

func init() {
	tableName = os.Getenv("TABLE_NAME")
	if tableName == "" {
		tableName = "url-shortener-go-table"
	}

	// Initialize DynamoDB client
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		panic(fmt.Sprintf("unable to load SDK config: %v", err))
	}
	dynamoClient = dynamodb.NewFromConfig(cfg)
}

// generateShortCode creates a short code from URL + timestamp
func generateShortCode(originalURL string) string {
	data := fmt.Sprintf("%s%d", originalURL, time.Now().UnixNano())
	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])[:7]
}

// isValidURL checks if the URL is valid
func isValidURL(urlStr string) bool {
	u, err := url.Parse(urlStr)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

// buildBaseURL constructs the base URL from request headers
func buildBaseURL(request events.APIGatewayProxyRequest) string {
	host := request.Headers["Host"]
	if host == "" {
		host = request.Headers["host"]
	}
	if host == "" {
		host = "localhost:3000"
	}

	stage := ""
	if request.RequestContext.Stage != "" {
		stage = "/" + request.RequestContext.Stage
	}

	if host == "localhost" || host == "localhost:3000" || host == "127.0.0.1:3000" {
		return fmt.Sprintf("http://%s", host)
	}
	return fmt.Sprintf("https://%s%s", host, stage)
}

// jsonResponse creates an API Gateway response
func jsonResponse(statusCode int, body interface{}) events.APIGatewayProxyResponse {
	jsonBody, _ := json.Marshal(body)
	return events.APIGatewayProxyResponse{
		StatusCode: statusCode,
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: string(jsonBody),
	}
}

func handler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// Parse request body
	var req CreateRequest
	if err := json.Unmarshal([]byte(request.Body), &req); err != nil {
		return jsonResponse(400, ErrorResponse{Error: "Invalid JSON in request body"}), nil
	}

	// Validate URL is provided
	if req.URL == "" {
		return jsonResponse(400, ErrorResponse{Error: "URL is required"}), nil
	}

	// Validate URL format
	if !isValidURL(req.URL) {
		return jsonResponse(400, ErrorResponse{Error: "Invalid URL format"}), nil
	}

	// Generate short code
	shortCode := generateShortCode(req.URL)
	createdAt := time.Now().UTC().Format(time.RFC3339)

	// Save to DynamoDB
	_, err := dynamoClient.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(tableName),
		Item: map[string]types.AttributeValue{
			"short_code":   &types.AttributeValueMemberS{Value: shortCode},
			"original_url": &types.AttributeValueMemberS{Value: req.URL},
			"created_at":   &types.AttributeValueMemberS{Value: createdAt},
			"click_count":  &types.AttributeValueMemberN{Value: "0"},
		},
	})
	if err != nil {
		fmt.Printf("Error saving to DynamoDB: %v\n", err)
		return jsonResponse(500, ErrorResponse{Error: "Internal server error"}), nil
	}

	// Build response
	baseURL := buildBaseURL(request)
	response := CreateResponse{
		ShortCode:   shortCode,
		ShortURL:    fmt.Sprintf("%s/%s", baseURL, shortCode),
		OriginalURL: req.URL,
		CreatedAt:   createdAt,
	}

	return jsonResponse(201, response), nil
}

func main() {
	lambda.Start(handler)
}

