package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go/aws"
)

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
	// Get short code from path parameters
	shortCode := request.PathParameters["short_code"]
	if shortCode == "" {
		return jsonResponse(400, ErrorResponse{Error: "Short code is required"}), nil
	}

	// Look up in DynamoDB
	result, err := dynamoClient.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(tableName),
		Key: map[string]types.AttributeValue{
			"short_code": &types.AttributeValueMemberS{Value: shortCode},
		},
	})
	if err != nil {
		fmt.Printf("Error reading from DynamoDB: %v\n", err)
		return jsonResponse(500, ErrorResponse{Error: "Internal server error"}), nil
	}

	// Check if item exists
	if result.Item == nil {
		return jsonResponse(404, ErrorResponse{Error: "Short URL not found"}), nil
	}

	// Get original URL
	originalURL := ""
	if v, ok := result.Item["original_url"].(*types.AttributeValueMemberS); ok {
		originalURL = v.Value
	}

	if originalURL == "" {
		return jsonResponse(500, ErrorResponse{Error: "Invalid data in database"}), nil
	}

	// Increment click counter (fire and forget)
	go func() {
		_, _ = dynamoClient.UpdateItem(context.Background(), &dynamodb.UpdateItemInput{
			TableName: aws.String(tableName),
			Key: map[string]types.AttributeValue{
				"short_code": &types.AttributeValueMemberS{Value: shortCode},
			},
			UpdateExpression: aws.String("SET click_count = click_count + :inc"),
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":inc": &types.AttributeValueMemberN{Value: "1"},
			},
		})
	}()

	// Return redirect response
	return events.APIGatewayProxyResponse{
		StatusCode: 301,
		Headers: map[string]string{
			"Location":      originalURL,
			"Cache-Control": "no-cache",
		},
		Body: "",
	}, nil
}

func main() {
	lambda.Start(handler)
}

