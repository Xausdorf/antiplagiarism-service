package usecase

import (
	"context"

	"github.com/Xausdorf/antiplagiarism-service/wordcloud/internal/domain"
	qc "github.com/Xausdorf/antiplagiarism-service/wordcloud/internal/infra/quickchart"
)

type WordCloudUseCase struct {
	qc *qc.Client
}

func NewWordCloudUseCase(qcClient *qc.Client) *WordCloudUseCase {
	return &WordCloudUseCase{qc: qcClient}
}

func (u *WordCloudUseCase) Generate(ctx context.Context, req domain.WordCloudRequest, width, height int) ([]byte, error) {
	return u.qc.GeneratePNG(req, width, height)
}
