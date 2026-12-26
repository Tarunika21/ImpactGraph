package config

import (
	"os"
	"strings"
)

const DefaultAnalyzerBaseURL = "http://localhost:8082"

func GetAnalyzerBaseURL() string {
	baseURL := strings.TrimSpace(
		os.Getenv("ANALYZER_BASE_URL"),
	)

	if baseURL == "" {
		return DefaultAnalyzerBaseURL
	}

	return strings.TrimRight(baseURL, "/")
}
