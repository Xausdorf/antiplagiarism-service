package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/Xausdorf/antiplagiarism-service/analysis/internal/domain"
)

// MockFileStorage simulates network delay
type MockFileStorage struct {
	Delay time.Duration
}

func (m *MockFileStorage) GetSubmissions(ctx context.Context, assignmentID string) ([]domain.Submission, error) {
	// Return a fixed list of submissions
	submissions := make([]domain.Submission, 10)
	for i := 0; i < 10; i++ {
		submissions[i] = domain.Submission{
			StudentID:   "student" + string(rune(i)),
			DownloadURL: "http://example.com/file" + string(rune(i)),
		}
	}
	return submissions, nil
}

func (m *MockFileStorage) DownloadFile(ctx context.Context, url string) (string, error) {
	time.Sleep(m.Delay)
	return "some content", nil
}

// MockAlgorithm is a dummy algorithm
type MockAlgorithm struct{}

func (m *MockAlgorithm) Compare(text1, text2 string) float64 {
	return 0.5
}

func BenchmarkAnalyzeAssignment(b *testing.B) {
	// Mock with 50ms delay per file download
	fs := &MockFileStorage{Delay: 50 * time.Millisecond}
	alg := &MockAlgorithm{}
	uc := NewAnalysisUseCase(fs, alg)

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := uc.AnalyzeAssignment(ctx, "assignment-1")
		if err != nil {
			b.Fatalf("AnalyzeAssignment failed: %v", err)
		}
	}
}
