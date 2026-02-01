package usecase

import (
	"context"
	"testing"
	"time"
)

// MockAlgorithmImpl is a real implementation of comparison for testing
type MockAlgorithmImpl struct{}

func (m *MockAlgorithmImpl) Compare(text1, text2 string) float64 {
	if text1 == text2 {
		return 1.0
	}
	return 0.0
}

func TestAnalyzeAssignment_ConcurrentDownloads(t *testing.T) {
	// Setup mock storage
	fs := &MockFileStorage{Delay: 10 * time.Millisecond}
	alg := &MockAlgorithmImpl{}
	uc := NewAnalysisUseCase(fs, alg)

	ctx := context.Background()

	report, err := uc.AnalyzeAssignment(ctx, "assignment-1")
	if err != nil {
		t.Fatalf("AnalyzeAssignment failed: %v", err)
	}

	if report.Status != "completed" {
		t.Errorf("Expected status completed, got %s", report.Status)
	}

	// We mocked 10 submissions.
	// In MockFileStorage, we return submissions with URLs.
	// But MockFileStorage.DownloadFile returns "some content" for all of them.
	// So all files have identical content.
	// The comparison algorithm should find them all 100% similar.

	// Number of pairs for 10 items is 10 * 9 / 2 = 45.
	if len(report.Similarities) != 45 {
		t.Errorf("Expected 45 similarities, got %d", len(report.Similarities))
	}

	for _, sim := range report.Similarities {
		if sim.Percentage != 100.0 {
			t.Errorf("Expected 100%% similarity, got %f", sim.Percentage)
		}
	}
}
