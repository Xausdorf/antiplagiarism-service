package domain

import "time"

type Submission struct {
	AssignmentID string    `json:"assignment_id"`
	StudentID    string    `json:"student_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
	FileName     string    `json:"file_name"`
	DownloadURL  string    `json:"download_url"`
}

type SubmissionInput struct {
	AssignmentID string `json:"assignment_id"`
	StudentID    string `json:"student_id"`
	FileName     string `json:"file_name"`
	Payload      any    `json:"payload"`
	Size         int64  `json:"size"`
	ContentType  string `json:"content_type"`
}

type Similarity struct {
	StudentAID string  `json:"student_a_id"`
	StudentBID string  `json:"student_b_id"`
	Percentage float64 `json:"percentage"`
}

type Report struct {
	AssignmentID string       `json:"assignment_id"`
	GeneratedAt  time.Time    `json:"generated_at"`
	Similarities []Similarity `json:"similarities"`
	Status       string       `json:"status"`
}
