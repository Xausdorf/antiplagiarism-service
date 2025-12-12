package domain

import "context"

type FileStorageClient interface {
	GetSubmissions(ctx context.Context, assignmentID string) ([]Submission, error)
	DownloadFile(ctx context.Context, url string) (string, error)
}

type ComparisonAlgorithm interface {
	Compare(text1, text2 string) float64
}

type AnalysisUseCase interface {
	AnalyzeAssignment(ctx context.Context, assignmentID string) (*Report, error)
}
