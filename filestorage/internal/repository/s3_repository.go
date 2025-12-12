package repository

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/Xausdorf/antiplagiarism-service/filestorage/internal/domain"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type s3Repository struct {
	client     *s3.Client
	bucketName string
}

func NewS3Repository(client *s3.Client, bucketName string) domain.FileRepository {
	return &s3Repository{
		client:     client,
		bucketName: bucketName,
	}
}

func (r *s3Repository) Upload(input domain.SubmissionInput) (string, error) {
	key := fmt.Sprintf("assignments/%s/%s/%d_%s",
		input.AssignmentID,
		input.StudentID,
		time.Now().Unix(),
		input.FileName,
	)

	_, err := r.client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket:        aws.String(r.bucketName),
		Key:           aws.String(key),
		Body:          input.Payload,
		ContentLength: aws.Int64(input.Size),
		ContentType:   aws.String(input.ContentType),
	})
	if err != nil {
		return "", err
	}

	return key, nil
}

func (r *s3Repository) ListByAssignment(assignmentID string) ([]domain.Submission, error) {
	prefix := fmt.Sprintf("assignments/%s/", assignmentID)

	output, err := r.client.ListObjectsV2(context.TODO(), &s3.ListObjectsV2Input{
		Bucket: aws.String(r.bucketName),
		Prefix: aws.String(prefix),
	})
	if err != nil {
		return nil, err
	}

	var submissions []domain.Submission
	for _, obj := range output.Contents {
		key := *obj.Key
		parts := strings.Split(key, "/")
		if len(parts) < 4 {
			continue
		}

		studentID := parts[2]
		filePart := parts[3]

		fileSplit := strings.SplitN(filePart, "_", 2)
		if len(fileSplit) < 2 {
			continue
		}

		timestampStr := fileSplit[0]
		originalName := fileSplit[1]

		var submittedAt time.Time
		var timestamp int64
		_, err := fmt.Sscanf(timestampStr, "%d", &timestamp)
		if err == nil {
			submittedAt = time.Unix(timestamp, 0)
		}

		submissions = append(submissions, domain.Submission{
			AssignmentID: assignmentID,
			StudentID:    studentID,
			SubmittedAt:  submittedAt,
			FileName:     originalName,
			DownloadURL:  key,
		})
	}

	return submissions, nil
}

func (r *s3Repository) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
	out, err := r.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(r.bucketName),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, err
	}
	return out.Body, nil
}
