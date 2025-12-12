package domain

import (
	"context"
	"io"
	"time"
)

type Submission struct {
	AssignmentID string    `json:"assignment_id"`
	StudentID    string    `json:"student_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
	FileName     string    `json:"file_name"`
	DownloadURL  string    `json:"download_url"`
}

type SubmissionInput struct {
	AssignmentID string    `json:"assignment_id"`
	StudentID    string    `json:"student_id"`
	FileName     string    `json:"file_name"`
	Payload      io.Reader `json:"payload"`
	Size         int64     `json:"size"`
	ContentType  string    `json:"content_type"`
}

type FileRepository interface {
	Upload(input SubmissionInput) (string, error)
	ListByAssignment(assignmentID string) ([]Submission, error)
	GetObject(ctx context.Context, key string) (io.ReadCloser, error)
}
