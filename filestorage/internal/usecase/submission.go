package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/Xausdorf/antiplagiarism-service/filestorage/internal/domain"
)

type SubmissionUseCase interface {
	StoreSubmission(input domain.SubmissionInput) (*domain.Submission, error)
	GetSubmissionsByAssignment(assignmentID string) ([]domain.Submission, error)
	GetFile(ctx context.Context, key string) (any, error)
}

type submissionUseCase struct {
	repo domain.FileRepository
}

func NewSubmissionUseCase(repo domain.FileRepository) SubmissionUseCase {
	return &submissionUseCase{
		repo: repo,
	}
}

func (u *submissionUseCase) StoreSubmission(input domain.SubmissionInput) (*domain.Submission, error) {
	if input.AssignmentID == "" || input.StudentID == "" {
		return nil, errors.New("missing required identifiers")
	}

	key, err := u.repo.Upload(input)
	if err != nil {
		return nil, err
	}

	return &domain.Submission{
		AssignmentID: input.AssignmentID,
		StudentID:    input.StudentID,
		SubmittedAt:  time.Now(),
		FileName:     input.FileName,
		DownloadURL:  key,
	}, nil
}

func (u *submissionUseCase) GetSubmissionsByAssignment(assignmentID string) ([]domain.Submission, error) {
	if assignmentID == "" {
		return nil, errors.New("assignment id is required")
	}
	return u.repo.ListByAssignment(assignmentID)
}

func (u *submissionUseCase) GetFile(ctx context.Context, key string) (any, error) {
	return u.repo.GetObject(ctx, key)
}
