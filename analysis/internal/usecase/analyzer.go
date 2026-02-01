package usecase

import (
	"context"
	"time"

	"github.com/Xausdorf/antiplagiarism-service/analysis/internal/domain"
	"golang.org/x/sync/errgroup"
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

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(10)

	for i := range submissions {
		i := i
		g.Go(func() error {
			content, err := s.fileStorage.DownloadFile(ctx, submissions[i].DownloadURL)
			if err != nil {
				return err
			}
			submissions[i].Content = content
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	var similarities []domain.Similarity

	for i := 0; i < len(submissions); i++ {
		for j := i + 1; j < len(submissions); j++ {
			subA := submissions[i]
			subB := submissions[j]

			score := s.algorithm.Compare(subA.Content, subB.Content)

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
