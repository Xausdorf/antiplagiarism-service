package client

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Xausdorf/antiplagiarism-service/api-gateway/internal/domain"
)

type AnalysisClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewAnalysisClient(baseURL string) *AnalysisClient {
	return &AnalysisClient{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

func (c *AnalysisClient) GetAnalysis(assignmentID string) (domain.Report, error) {
	var report domain.Report
	url := fmt.Sprintf("%s/api/v1/analysis/%s", c.baseURL, assignmentID)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return report, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return report, fmt.Errorf("analysis returned status: %d", resp.StatusCode)
	}

	var payload struct {
		Data domain.Report `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return report, err
	}

	return payload.Data, nil
}
