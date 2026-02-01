package usecase_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"unicode"

	"github.com/Xausdorf/antiplagiarism-service/analysis/internal/domain"
	"github.com/Xausdorf/antiplagiarism-service/analysis/internal/infra/algorithm"
	"github.com/Xausdorf/antiplagiarism-service/analysis/internal/usecase"
)

// Legacy implementation for verification
func legacyCompare(text1, text2 string) float64 {
	tokens1 := legacyTokenize(text1)
	tokens2 := legacyTokenize(text2)

	if len(tokens1) == 0 && len(tokens2) == 0 {
		return 1.0
	}
	if len(tokens1) == 0 || len(tokens2) == 0 {
		return 0.0
	}

	set1 := make(map[string]struct{})
	for _, t := range tokens1 {
		set1[t] = struct{}{}
	}

	intersection := 0
	union := len(set1)

	for _, t := range tokens2 {
		if _, exists := set1[t]; exists {
			intersection++
		} else {
			union++
		}
	}

	if union == 0 {
		return 0.0
	}

	return float64(intersection) / float64(union)
}

func legacyTokenize(text string) []string {
	f := func(c rune) bool {
		return !unicode.IsLetter(c) && !unicode.IsNumber(c)
	}
	return strings.FieldsFunc(strings.ToLower(text), f)
}

func TestCorrectness(t *testing.T) {
	// Setup with specific cases to test edge cases and asymmetry
	submissions := []domain.Submission{
		{StudentID: "1", DownloadURL: "url1"},
		{StudentID: "2", DownloadURL: "url2"},
		{StudentID: "3", DownloadURL: "url3"},
		{StudentID: "4", DownloadURL: "url4"}, // Empty
	}
	contents := map[string]string{
		"url1": "a b",
		"url2": "a a b", // Should trigger > 1.0 if compared as (url1, url2)
		"url3": "c d",
		"url4": "",
	}

	mockFS := &mockFileStorage{
		submissions: submissions,
		contents:    contents,
	}

	alg := algorithm.NewJaccardAlgorithm()
	uc := usecase.NewAnalysisUseCase(mockFS, alg)
	ctx := context.Background()

	report, err := uc.AnalyzeAssignment(ctx, "ass1")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// Manually calculate expected similarities
	expected := make(map[string]float64)
	for i := 0; i < len(submissions); i++ {
		for j := i + 1; j < len(submissions); j++ {
			subA := submissions[i]
			subB := submissions[j]
			contentA := contents[subA.DownloadURL]
			contentB := contents[subB.DownloadURL]

			score := legacyCompare(contentA, contentB)
			if score > 0.0 {
				key := fmt.Sprintf("%s-%s", subA.StudentID, subB.StudentID)
				expected[key] = score * 100
			}
		}
	}

	// Verify report
	if len(report.Similarities) != len(expected) {
		t.Errorf("Expected %d similarities, got %d", len(expected), len(report.Similarities))
	}

	for _, sim := range report.Similarities {
		key := fmt.Sprintf("%s-%s", sim.StudentAID, sim.StudentBID)
		expScore, ok := expected[key]
		if !ok {
			t.Errorf("Unexpected similarity for pair %s", key)
			continue
		}
		if sim.Percentage != expScore {
			t.Errorf("Mismatch for %s: expected %f, got %f", key, expScore, sim.Percentage)
		}
	}
}
