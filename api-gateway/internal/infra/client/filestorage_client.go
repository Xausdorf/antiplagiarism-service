package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Xausdorf/antiplagiarism-service/api-gateway/internal/domain"
)

type FileStorageClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewFileStorageClient(baseURL string) *FileStorageClient {
	return &FileStorageClient{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

func (c *FileStorageClient) Upload(input domain.SubmissionInput) (domain.Submission, error) {
	var submission domain.Submission

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	_ = writer.WriteField("assignment_id", input.AssignmentID)
	_ = writer.WriteField("student_id", input.StudentID)

	part, err := writer.CreateFormFile("file", filepath.Base(input.FileName))
	if err != nil {
		return submission, err
	}

	switch r := input.Payload.(type) {
	case *os.File:
		defer r.Close()
		if _, err := io.Copy(part, r); err != nil {
			return submission, err
		}
	case io.Reader:
		if _, err := io.Copy(part, r); err != nil {
			return submission, err
		}
	default:
		return submission, fmt.Errorf("unsupported payload type")
	}

	if err := writer.Close(); err != nil {
		return submission, err
	}

	url := fmt.Sprintf("%s/api/v1/submissions", c.baseURL)
	req, err := http.NewRequest(http.MethodPost, url, body)
	if err != nil {
		return submission, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return submission, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return submission, fmt.Errorf("filestorage returned status: %d", resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(&submission); err != nil {
		return submission, err
	}

	return submission, nil
}
