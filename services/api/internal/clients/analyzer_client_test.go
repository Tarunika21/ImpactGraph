package clients

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnalyzeRiskSuccess(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			if r.Method != http.MethodPost {
				t.Errorf("expected POST, got %s", r.Method)
			}

			if r.URL.Path != "/api/v1/risk/analyze" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}

			if r.Header.Get("Content-Type") != "application/json" {
				t.Error("expected application/json content type")
			}

			var request RiskAnalysisRequest

			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("failed to decode request: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			if request.BreakingChanges != 2 {
				t.Error("expected 2 breaking changes")
			}

			if request.NonBreakingChanges != 3 {
				t.Error("expected 3 non-breaking changes")
			}

			if request.ImpactedConsumers != 2 {
				t.Error("expected 2 impacted consumers")
			}

			w.Header().Set("Content-Type", "application/json")

			json.NewEncoder(w).Encode(RiskAnalysisResponse{
				RiskScore:      66,
				Severity:       "HIGH",
				Recommendation: "Consumer coordination required",
			})
		}),
	)

	defer server.Close()

	client := NewAnalyzerClient(server.URL)

	result, err := client.AnalyzeRisk(
		context.Background(),
		RiskAnalysisRequest{
			BreakingChanges:    2,
			NonBreakingChanges: 3,
			ImpactedConsumers:  2,
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.RiskScore != 66 {
		t.Errorf("expected risk score 66, got %d", result.RiskScore)
	}

	if result.Severity != "HIGH" {
		t.Errorf("expected HIGH, got %s", result.Severity)
	}

	if result.Recommendation != "Consumer coordination required" {
		t.Errorf("unexpected recommendation: %s", result.Recommendation)
	}
}

func TestAnalyzeRiskHTTPError(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}),
	)

	defer server.Close()

	client := NewAnalyzerClient(server.URL)

	result, err := client.AnalyzeRisk(
		context.Background(),
		RiskAnalysisRequest{},
	)

	if err == nil {
		t.Fatal("expected an error")
	}

	if result != nil {
		t.Fatal("expected nil result")
	}

	if !strings.Contains(err.Error(), "HTTP 500") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestAnalyzeRiskInvalidJSON(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("invalid-json"))
		}),
	)

	defer server.Close()

	client := NewAnalyzerClient(server.URL)

	_, err := client.AnalyzeRisk(
		context.Background(),
		RiskAnalysisRequest{},
	)

	if err == nil {
		t.Fatal("expected JSON decoding error")
	}

	if !strings.Contains(err.Error(), "failed to decode") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestAnalyzeRiskServiceUnavailable(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}),
	)

	client := NewAnalyzerClient(server.URL)

	server.Close()

	_, err := client.AnalyzeRisk(
		context.Background(),
		RiskAnalysisRequest{},
	)

	if err == nil {
		t.Fatal("expected connection error")
	}

	if !strings.Contains(err.Error(), "analyzer service request failed") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestAnalyzeRiskCancelledContext(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}),
	)

	defer server.Close()

	client := NewAnalyzerClient(server.URL)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.AnalyzeRisk(
		ctx,
		RiskAnalysisRequest{},
	)

	if err == nil {
		t.Fatal("expected context cancellation error")
	}
}
