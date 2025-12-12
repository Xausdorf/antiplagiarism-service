package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type WordCloudClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewWordCloudClient(baseURL string) *WordCloudClient {
	return &WordCloudClient{baseURL: baseURL, httpClient: &http.Client{}}
}

func (c *WordCloudClient) Generate(text string, width, height int) ([]byte, error) {
	payload := map[string]any{"text": text}
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/api/v1/wordcloud", c.baseURL)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("wordcloud returned status: %d", resp.StatusCode)
	}

	buf := &bytes.Buffer{}
	if _, err := buf.ReadFrom(resp.Body); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
