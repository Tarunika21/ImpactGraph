package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/Tarunika21/ImpactGraph/services/api/internal/clients"
	"github.com/Tarunika21/ImpactGraph/services/api/internal/models"
)

type riskTestConsumers struct{}

func (riskTestConsumers) GetImpactConsumers(_ context.Context, _ string) ([]models.ImpactConsumer, error) {
	return []models.ImpactConsumer{
		{ID: "web", Name: "Web App", Endpoint: "GET /users"},
		{ID: "web", Name: "Web App", Endpoint: "GET /profiles"},
	}, nil
}

type riskTestReports struct {
	report models.ImpactReport
	calls  int
}

func (r *riskTestReports) Create(_ context.Context, report models.ImpactReport) (models.ImpactReport, error) {
	r.calls++
	report.ID = 42
	r.report = report
	return report, nil
}

func TestAnalysisHandlerRiskIntegration(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		riskStatus string
	}{
		{
			name:       "successful risk analysis",
			statusCode: http.StatusOK,
			body:       `{"riskScore":52,"severity":"HIGH","recommendation":"Coordinate with consumers"}`,
			riskStatus: "available",
		},
		{
			name:       "analyzer HTTP error",
			statusCode: http.StatusServiceUnavailable,
			body:       "Service unavailable",
			riskStatus: "unavailable",
		},
		{
			name:       "malformed analyzer response",
			statusCode: http.StatusOK,
			body:       "invalid-json",
			riskStatus: "unavailable",
		},
		{
			name:       "incomplete analyzer response",
			statusCode: http.StatusOK,
			body:       "{}",
			riskStatus: "unavailable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/api/v1/risk/analyze" {
					t.Errorf("unexpected analyzer request: %s %s", r.Method, r.URL.Path)
				}

				var request clients.RiskAnalysisRequest
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Errorf("decode analyzer request: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}

				expected := clients.RiskAnalysisRequest{
					BreakingChanges:    2,
					NonBreakingChanges: 1,
					ImpactedConsumers:  1,
				}
				if request != expected {
					t.Errorf("expected analyzer request %+v, got %+v", expected, request)
				}

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			reports := &riskTestReports{}
			handler := NewAnalysisHandler(riskTestConsumers{}, reports, clients.NewAnalyzerClient(server.URL))

			body := `{
				"serviceName":"user-service",
				"oldVersion":"1.0.0",
				"newVersion":"2.0.0",
				"oldSpec":{"paths":{
					"/users":{"get":{"responses":{}}},
					"/profiles":{"get":{"responses":{}}}
				}},
				"newSpec":{"paths":{
					"/accounts":{"get":{"responses":{}}}
				}}
			}`
			request := httptest.NewRequest(http.MethodPost, "/api/v1/analyze", strings.NewReader(body))
			recorder := httptest.NewRecorder()
			handler.Handle(recorder, request)

			if recorder.Code != http.StatusOK {
				t.Fatalf("expected HTTP 200, got %d: %s", recorder.Code, recorder.Body.String())
			}

			var response AnalysisResponse
			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatalf("decode response: %v", err)
			}

			if response.ReportID != 42 || reports.calls != 1 {
				t.Fatalf("report was not saved correctly")
			}
			if response.Comparison.BreakingCount != 2 || response.Comparison.TotalChanges != 3 {
				t.Errorf("unexpected comparison: %+v", response.Comparison)
			}
			if response.Impact.ImpactedCount != 2 {
				t.Errorf("expected two affected dependency records, got %d", response.Impact.ImpactedCount)
			}
			if response.RiskStatus != tt.riskStatus {
				t.Errorf("expected risk status %s, got %s", tt.riskStatus, response.RiskStatus)
			}

			if tt.riskStatus == "available" {
				if response.Risk == nil || response.Risk.RiskScore != 52 || response.Risk.Severity != "HIGH" {
					t.Errorf("unexpected risk: %+v", response.Risk)
				}
			} else if response.Risk != nil {
				t.Errorf("expected null risk on analyzer failure, got %+v", response.Risk)
			}

			var saved AnalysisResponse
			if err := json.Unmarshal(reports.report.Result, &saved); err != nil {
				t.Fatalf("decode saved report: %v", err)
			}
			if saved.ReportID != 0 || saved.RiskStatus != response.RiskStatus ||
				!reflect.DeepEqual(saved.Risk, response.Risk) {
				t.Errorf("unexpected saved report result: %s", reports.report.Result)
			}
		})
	}
}
