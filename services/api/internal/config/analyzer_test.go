package config

import "testing"

func TestGetAnalyzerBaseURLDefault(t *testing.T) {
	t.Setenv("ANALYZER_BASE_URL", "")

	result := GetAnalyzerBaseURL()

	if result != DefaultAnalyzerBaseURL {
		t.Errorf(
			"expected %s, got %s",
			DefaultAnalyzerBaseURL,
			result,
		)
	}
}

func TestGetAnalyzerBaseURLCustom(t *testing.T) {
	t.Setenv(
		"ANALYZER_BASE_URL",
		"http://analyzer:8082",
	)

	result := GetAnalyzerBaseURL()

	if result != "http://analyzer:8082" {
		t.Errorf("unexpected URL: %s", result)
	}
}

func TestGetAnalyzerBaseURLTrailingSlash(t *testing.T) {
	t.Setenv(
		"ANALYZER_BASE_URL",
		"http://analyzer:8082/",
	)

	result := GetAnalyzerBaseURL()

	if result != "http://analyzer:8082" {
		t.Errorf("unexpected URL: %s", result)
	}
}

func TestGetAnalyzerBaseURLWhitespace(t *testing.T) {
	t.Setenv(
		"ANALYZER_BASE_URL",
		"  http://analyzer:8082/  ",
	)

	result := GetAnalyzerBaseURL()

	if result != "http://analyzer:8082" {
		t.Errorf("unexpected URL: %s", result)
	}
}

func TestGetAnalyzerBaseURLBlank(t *testing.T) {
	t.Setenv("ANALYZER_BASE_URL", "   ")

	result := GetAnalyzerBaseURL()

	if result != DefaultAnalyzerBaseURL {
		t.Errorf(
			"expected %s, got %s",
			DefaultAnalyzerBaseURL,
			result,
		)
	}
}
