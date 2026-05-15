package constants

import "os"

const (
	USER_INDEX = "user"
	POST_INDEX = "post"
)

// Phase 1: read deployment secrets from environment variables instead of hardcoding them.
func GetEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func ElasticsearchURL() string {
	return GetEnv("ES_URL", "http://localhost:9200")
}

func ElasticsearchUsername() string {
	return GetEnv("ES_USERNAME", "")
}

func ElasticsearchPassword() string {
	return GetEnv("ES_PASSWORD", "")
}

func GCSBucket() string {
	return GetEnv("GCS_BUCKET", "")
}

func JWTSecret() string {
	return GetEnv("JWT_SECRET", "dev-secret-change-me")
}
