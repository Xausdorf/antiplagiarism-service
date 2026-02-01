package usecase_test

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/Xausdorf/antiplagiarism-service/analysis/internal/domain"
	"github.com/Xausdorf/antiplagiarism-service/analysis/internal/infra/algorithm"
	"github.com/Xausdorf/antiplagiarism-service/analysis/internal/usecase"
)

type mockFileStorage struct {
	submissions []domain.Submission
	contents    map[string]string
}

func (m *mockFileStorage) GetSubmissions(ctx context.Context, assignmentID string) ([]domain.Submission, error) {
	return m.submissions, nil
}

func (m *mockFileStorage) DownloadFile(ctx context.Context, url string) (string, error) {
	if content, ok := m.contents[url]; ok {
		return content, nil
	}
	return "", fmt.Errorf("file not found: %s", url)
}

func generateRandomText(words int) string {
	vocab := []string{"lorem", "ipsum", "dolor", "sit", "amet", "consectetur", "adipiscing", "elit", "sed", "do", "eiusmod", "tempor", "incididunt", "ut", "labore", "et", "dolore", "magna", "aliqua", "ut", "enim", "ad", "minim", "veniam"}
	var sb strings.Builder
	for i := 0; i < words; i++ {
		sb.WriteString(vocab[rand.Intn(len(vocab))])
		sb.WriteString(" ")
	}
	return sb.String()
}

func BenchmarkAnalyzeAssignment(b *testing.B) {
	// Setup
	numSubmissions := 50
	submissions := make([]domain.Submission, numSubmissions)
	contents := make(map[string]string)

	for i := 0; i < numSubmissions; i++ {
		id := fmt.Sprintf("student_%d", i)
		url := fmt.Sprintf("http://storage/%s.txt", id)
		submissions[i] = domain.Submission{
			StudentID:   id,
			DownloadURL: url,
		}
		contents[url] = generateRandomText(200) // 200 words per submission
	}

	mockFS := &mockFileStorage{
		submissions: submissions,
		contents:    contents,
	}

	alg := algorithm.NewJaccardAlgorithm()
	uc := usecase.NewAnalysisUseCase(mockFS, alg)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := uc.AnalyzeAssignment(ctx, "assignment_1")
		if err != nil {
			b.Fatalf("AnalyzeAssignment failed: %v", err)
		}
	}
}
