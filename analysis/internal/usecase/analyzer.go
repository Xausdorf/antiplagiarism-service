package usecase

import (
	"context"
	"time"

	"github.com/Xausdorf/antiplagiarism-service/analysis/internal/domain"
)

type AnalysisUseCase struct {
	fileStorage domain.FileStorageClient
	algorithm   domain.ComparisonAlgorithm
}

func NewAnalysisUseCase(fs domain.FileStorageClient, alg domain.ComparisonAlgorithm) *AnalysisUseCase {
	return &AnalysisUseCase{
		fileStorage: fs,
		algorithm:   alg,
	}
}

func (s *AnalysisUseCase) AnalyzeAssignment(ctx context.Context, assignmentID string) (*domain.Report, error) {
	submissions, err := s.fileStorage.GetSubmissions(ctx, assignmentID)
	if err != nil {
		return nil, err
	}

	precomputed := make([]any, len(submissions))
	for i := range submissions {
		content, err := s.fileStorage.DownloadFile(ctx, submissions[i].DownloadURL)
		if err != nil {
			return nil, err
		}
		submissions[i].Content = content
		precomputed[i] = s.algorithm.Precompute(content)
	}

	var similarities []domain.Similarity

	for i := 0; i < len(submissions); i++ {
		for j := i + 1; j < len(submissions); j++ {
			subA := submissions[i]
			subB := submissions[j]

			score := s.algorithm.ComparePrecomputed(precomputed[i], precomputed[j])

			if score > 0.0 {
				similarities = append(similarities, domain.Similarity{
					StudentAID: subA.StudentID,
					StudentBID: subB.StudentID,
					Percentage: score * 100,
				})
			}
		}
	}

	report := &domain.Report{
		AssignmentID: assignmentID,
		GeneratedAt:  time.Now(),
		Similarities: similarities,
		Status:       "completed",
	}

	return report, nil
}
