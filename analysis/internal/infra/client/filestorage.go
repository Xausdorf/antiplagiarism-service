package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Xausdorf/antiplagiarism-service/analysis/internal/domain"
)

type FileStorage struct {
	baseURL    string
	httpClient *http.Client
}

type fileStorageResponse struct {
	Data  []domain.Submission `json:"data"`
	Error string              `json:"error"`
}

func NewFileStorage(baseURL string) *FileStorage {
	return &FileStorage{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (f *FileStorage) GetSubmissions(ctx context.Context, assignmentID string) ([]domain.Submission, error) {
	url := fmt.Sprintf("%s/api/v1/submissions/%s", f.baseURL, assignmentID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := f.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("file storage returned status: %d", resp.StatusCode)
	}

	var payload fileStorageResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	if payload.Error != "" {
		return nil, errors.New(payload.Error)
	}

	return payload.Data, nil
}

func (f *FileStorage) DownloadFile(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	resp, err := f.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to download file, status: %d", resp.StatusCode)
	}

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(content), nil
}
