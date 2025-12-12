package usecase

import (
	"context"

	"github.com/Xausdorf/antiplagiarism-service/api-gateway/internal/domain"
	clientfs "github.com/Xausdorf/antiplagiarism-service/api-gateway/internal/infra/client"
)

type GatewayUseCase struct {
	fsClient *clientfs.FileStorageClient
	anClient *clientfs.AnalysisClient
	wcClient *clientfs.WordCloudClient
}

func NewGatewayUseCase(fs *clientfs.FileStorageClient, an *clientfs.AnalysisClient, wc *clientfs.WordCloudClient) *GatewayUseCase {
	return &GatewayUseCase{fsClient: fs, anClient: an, wcClient: wc}
}

func (s *GatewayUseCase) UploadSubmission(ctx context.Context, input domain.SubmissionInput) (domain.Submission, error) {
	return s.fsClient.Upload(input)
}

func (s *GatewayUseCase) GetAnalysis(ctx context.Context, assignmentID string) (domain.Report, error) {
	return s.anClient.GetAnalysis(assignmentID)
}

func (s *GatewayUseCase) GenerateWordCloud(ctx context.Context, text string, width, height int) ([]byte, error) {
	return s.wcClient.Generate(text, width, height)
}
