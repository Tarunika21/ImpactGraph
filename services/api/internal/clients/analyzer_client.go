package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type RiskAnalysisRequest struct {
	BreakingChanges    int `json:"breakingChanges"`
	NonBreakingChanges int `json:"nonBreakingChanges"`
	ImpactedConsumers  int `json:"impactedConsumers"`
}

type RiskAnalysisResponse struct {
	RiskScore      int    `json:"riskScore"`
	Severity       string `json:"severity"`
	Recommendation string `json:"recommendation"`
}

type AnalyzerClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewAnalyzerClient(baseURL string) *AnalyzerClient {
	return &AnalyzerClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *AnalyzerClient) AnalyzeRisk(
	ctx context.Context,
	request RiskAnalysisRequest,
) (*RiskAnalysisResponse, error) {

	payload, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to encode risk analysis request: %w", err,
		)
	}

	url := c.baseURL + "/api/v1/risk/analyze"

	httpRequest, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		bytes.NewReader(payload),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"failed to create analyzer request: %w", err,
		)
	}

	httpRequest.Header.Set(
		"Content-Type", "application/json",
	)

	httpRequest.Header.Set(
		"Accept", "application/json",
	)

	response, err := c.httpClient.Do(httpRequest)
	if err != nil {
		return nil, fmt.Errorf(
			"analyzer service request failed: %w", err,
		)
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"analyzer service returned HTTP %d",
			response.StatusCode,
		)
	}

	var result RiskAnalysisResponse

	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf(
			"failed to decode analyzer response: %w", err,
		)
	}

	return &result, nil
}
