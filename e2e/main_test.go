package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const baseURL = "http://localhost:8085"

func waitForHealth(t *testing.T, timeout time.Duration) {
	client := &http.Client{Timeout: 5 * time.Second}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	for {
		select {
		case <-ctx.Done():
			t.Fatalf("timeout waiting for api-gateway health: %v", ctx.Err())
		default:
			r, err := client.Get(baseURL + "/health")
			if err == nil && r != nil && r.StatusCode == http.StatusOK {
				return
			}
			time.Sleep(1 * time.Second)
		}
	}
}

func postWordCloud(t *testing.T, text string) []byte {
	payload := map[string]string{"text": text}
	b, _ := json.Marshal(payload)
	resp, err := http.Post(baseURL+"/api/v1/wordcloud", "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("wordcloud request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("wordcloud unexpected status: %d body=%s", resp.StatusCode, string(body))
	}
	img, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed read wordcloud body: %v", err)
	}
	return img
}

func uploadSubmission(t *testing.T, assignmentID, studentID, filename string, content []byte) map[string]any {
	buf := &bytes.Buffer{}
	w := multipart.NewWriter(buf)
	_ = w.WriteField("assignment_id", assignmentID)
	_ = w.WriteField("student_id", studentID)
	fw, err := w.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("failed create form file: %v", err)
	}
	if _, err := fw.Write(content); err != nil {
		t.Fatalf("failed write file content: %v", err)
	}
	w.Close()
	req, err := http.NewRequest("POST", baseURL+"/api/v1/submissions", buf)
	if err != nil {
		t.Fatalf("failed create request: %v", err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("upload request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("upload unexpected status: %d body=%s", resp.StatusCode, string(body))
	}
	var sub map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&sub); err != nil {
		t.Fatalf("failed decode upload response: %v", err)
	}
	return sub
}

func getAnalysis(t *testing.T, assignmentID string) map[string]any {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(baseURL + "/api/v1/analysis/" + assignmentID)
	if err != nil {
		t.Fatalf("analysis request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("analysis unexpected status: %d body=%s", resp.StatusCode, string(body))
	}
	var ar map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&ar); err != nil {
		t.Fatalf("failed decode analysis response: %v", err)
	}
	data, ok := ar["data"].(map[string]any)
	if !ok {
		t.Fatalf("analysis response missing data field or wrong type")
	}
	return data
}

func TestWordCloud(t *testing.T) {
	waitForHealth(t, 90*time.Second)
	img := postWordCloud(t, "hello world from e2e test")
	if len(img) == 0 {
		t.Fatalf("wordcloud returned empty image")
	}
	if err := os.MkdirAll("e2e-output", 0o755); err != nil {
		t.Fatalf("failed create output dir: %v", err)
	}
	outPath := filepath.Join("e2e-output", "wordcloud.png")
	if err := os.WriteFile(outPath, img, 0o644); err != nil {
		t.Fatalf("failed to write wordcloud image: %v", err)
	}
}

func TestBulkSubmissionsAnalysis(t *testing.T) {
	waitForHealth(t, 90*time.Second)
	assignment := "bulk-assignment"
	submissions := []struct {
		student  string
		filename string
		content  string
	}{
		{"student1", "s1.txt", "same content for group A"},
		{"student2", "s2.txt", "same content for group A"},
		{"student3", "s3.txt", "different content B"},
		{"student4", "s4.txt", "same content for group A"},
		{"student5", "s5.txt", "other content C"},
		{"student6", "s6.txt", "different content B"},
	}
	for _, s := range submissions {
		uploadSubmission(t, assignment, s.student, s.filename, []byte(s.content))
	}
	data := getAnalysis(t, assignment)
	sims, ok := data["similarities"].([]any)
	if !ok {
		t.Fatalf("similarities missing or wrong type")
	}
	if len(sims) == 0 {
		t.Fatalf("expected at least one similarity result; got 0")
	}
	foundPair := false
	groupA := map[string]bool{"student1": true, "student2": true, "student4": true}
	for _, si := range sims {
		m, ok := si.(map[string]any)
		if !ok {
			continue
		}
		a, _ := m["student_a_id"].(string)
		b, _ := m["student_b_id"].(string)
		if groupA[a] && groupA[b] {
			foundPair = true
			break
		}
	}
	if !foundPair {
		t.Fatalf("expected at least one similarity pair within duplicated-content group A")
	}
}
