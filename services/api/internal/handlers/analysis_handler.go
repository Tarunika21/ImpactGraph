package handlers

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/Tarunika21/ImpactGraph/services/api/internal/clients"
	"github.com/Tarunika21/ImpactGraph/services/api/internal/models"
	"github.com/Tarunika21/ImpactGraph/services/api/internal/services"
)

type impactConsumerReader interface {
	GetImpactConsumers(ctx context.Context, serviceName string) ([]models.ImpactConsumer, error)
}

type impactReportWriter interface {
	Create(ctx context.Context, report models.ImpactReport) (models.ImpactReport, error)
}

type AnalysisHandler struct {
	dependencyRepository impactConsumerReader
	reportRepository     impactReportWriter
	analyzerClient       *clients.AnalyzerClient
}

type AnalysisRequest struct {
	ServiceName string             `json:"serviceName"`
	OldVersion  string             `json:"oldVersion"`
	NewVersion  string             `json:"newVersion"`
	OldSpec     models.OpenAPISpec `json:"oldSpec"`
	NewSpec     models.OpenAPISpec `json:"newSpec"`
}

type AnalysisResponse struct {
	ReportID   int64                         `json:"reportId"`
	Comparison models.ComparisonResponse     `json:"comparison"`
	Impact     models.ImpactResponse         `json:"impact"`
	Risk       *clients.RiskAnalysisResponse `json:"risk"`
	RiskStatus string                        `json:"riskStatus"`
}

func NewAnalysisHandler(
	dependencyRepository impactConsumerReader,
	reportRepository impactReportWriter,
	analyzerClient *clients.AnalyzerClient,
) *AnalysisHandler {
	return &AnalysisHandler{
		dependencyRepository: dependencyRepository,
		reportRepository:     reportRepository,
		analyzerClient:       analyzerClient,
	}
}

func (h *AnalysisHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	defer r.Body.Close()

	var request AnalysisRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "Invalid analysis request: "+err.Error(), http.StatusBadRequest)
		return
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		http.Error(w, "Request must contain exactly one JSON object", http.StatusBadRequest)
		return
	}

	request.ServiceName = strings.TrimSpace(request.ServiceName)
	request.OldVersion = strings.TrimSpace(request.OldVersion)
	request.NewVersion = strings.TrimSpace(request.NewVersion)

	if request.ServiceName == "" ||
		request.OldVersion == "" ||
		request.NewVersion == "" ||
		request.OldSpec.Paths == nil ||
		request.NewSpec.Paths == nil {
		http.Error(w, "serviceName, oldVersion, newVersion, oldSpec.paths and newSpec.paths are required", http.StatusBadRequest)
		return
	}

	if len(request.ServiceName) > 150 ||
		len(request.OldVersion) > 100 ||
		len(request.NewVersion) > 100 {
		http.Error(w, "Service name or version exceeds the allowed length", http.StatusBadRequest)
		return
	}

	comparison, err := services.CompareSpecsChecked(request.OldSpec, request.NewSpec)
	if err != nil {
		http.Error(w, "Contract comparison failed: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}

	consumers, err := h.dependencyRepository.GetImpactConsumers(
		r.Context(),
		request.ServiceName,
	)
	if err != nil {
		log.Printf("Failed to retrieve consumer dependencies: %v", err)
		http.Error(w, "Failed to retrieve consumer dependencies", http.StatusInternalServerError)
		return
	}

	impact := services.AnalyzeImpact(comparison.Changes, consumers)

	response := AnalysisResponse{
		Comparison: comparison,
		Impact:     impact,
		RiskStatus: "unavailable",
	}

	// Count each downstream consumer once, even if multiple endpoints are affected.
	impactedIDs := make(map[string]struct{})
	for _, consumer := range impact.ImpactedConsumers {
		impactedIDs[consumer.ConsumerID] = struct{}{}
	}

	risk, err := h.analyzerClient.AnalyzeRisk(r.Context(), clients.RiskAnalysisRequest{
		BreakingChanges:    comparison.BreakingCount,
		NonBreakingChanges: comparison.TotalChanges - comparison.BreakingCount,
		ImpactedConsumers:  len(impactedIDs),
	})
	if err != nil {
		log.Printf("Risk analyzer unavailable: %v", err)
	} else if !validRiskResponse(risk) {
		log.Print("Risk analyzer returned an invalid result")
	} else {
		response.Risk = risk
		response.RiskStatus = "available"
	}

	resultJSON, err := json.Marshal(struct {
		Comparison models.ComparisonResponse     `json:"comparison"`
		Impact     models.ImpactResponse         `json:"impact"`
		Risk       *clients.RiskAnalysisResponse `json:"risk"`
		RiskStatus string                        `json:"riskStatus"`
	}{
		Comparison: response.Comparison,
		Impact:     response.Impact,
		Risk:       response.Risk,
		RiskStatus: response.RiskStatus,
	})
	if err != nil {
		log.Printf("Failed to serialize analysis report: %v", err)
		http.Error(w, "Failed to serialize analysis report", http.StatusInternalServerError)
		return
	}

	report := models.ImpactReport{
		ServiceName: request.ServiceName,
		OldVersion:  request.OldVersion,
		NewVersion:  request.NewVersion,
		Result:      resultJSON,
	}

	savedReport, err := h.reportRepository.Create(r.Context(), report)
	if err != nil {
		log.Printf("Failed to save analysis report: %v", err)
		http.Error(w, "Failed to save analysis report", http.StatusInternalServerError)
		return
	}

	response.ReportID = savedReport.ID

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to write analysis response: %v", err)
	}
}

func validRiskResponse(risk *clients.RiskAnalysisResponse) bool {
	if risk == nil || risk.RiskScore < 0 || risk.RiskScore > 100 ||
		strings.TrimSpace(risk.Recommendation) == "" {
		return false
	}

	switch risk.Severity {
	case "LOW", "MEDIUM", "HIGH", "CRITICAL":
		return true
	default:
		return false
	}
}
