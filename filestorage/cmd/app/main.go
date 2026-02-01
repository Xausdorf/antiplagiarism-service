package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	gateway "github.com/Xausdorf/antiplagiarism-service/filestorage/internal/gateway/http"
	"github.com/Xausdorf/antiplagiarism-service/filestorage/internal/repository"
	"github.com/Xausdorf/antiplagiarism-service/filestorage/internal/usecase"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
)

func main() {
	// Create context that listens for the interrupt signal from the OS.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = "eu-north-1"
	}

	accessKey := os.Getenv("AWS_ACCESS_KEY_ID")
	secretKey := os.Getenv("AWS_SECRET_ACCESS_KEY")
	minioEndpoint := os.Getenv("MINIO_ENDPOINT")

	var cfg aws.Config
	var err error
	cfg, err = config.LoadDefaultConfig(ctx,
		config.WithRegion(region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")),
	)
	if err != nil {
		log.Fatalf("unable to load SDK config, %v", err)
	}

	s3Client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if minioEndpoint != "" {
			o.BaseEndpoint = aws.String(minioEndpoint)
			o.UsePathStyle = true
		}
	})

	bucketName := os.Getenv("S3_BUCKET_NAME")

	// Ensure bucket exists (create if missing) to support local MinIO tests
	if bucketName != "" {
		_, err = s3Client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(bucketName)})
		if err != nil {
			_, err = s3Client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(bucketName)})
			if err != nil {
				log.Fatalf("failed to create bucket %s: %v", bucketName, err)
			}
		}
	}

	fileRepo := repository.NewS3Repository(s3Client, bucketName)
	submissionUseCase := usecase.NewSubmissionUseCase(fileRepo)
	httpHandler := gateway.NewHandler(submissionUseCase)

	router := gin.Default()
	gateway.MapRoutes(router, httpHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	// Initializing the server in a goroutine so that
	// it won't block the graceful shutdown handling below
	go func() {
		log.Printf("Starting server on port %s", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// Listen for the interrupt signal.
	<-ctx.Done()

	// Restore default behavior on the interrupt signal and notify user of shutdown.
	stop()
	log.Println("shutting down gracefully, press Ctrl+C again to force")

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal("Server forced to shutdown: ", err)
	}

	log.Println("Server exiting")
}
