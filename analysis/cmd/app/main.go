package main

import (
	"log"
	"os"

	gateway "github.com/Xausdorf/antiplagiarism-service/analysis/internal/gateway/http"
	"github.com/Xausdorf/antiplagiarism-service/analysis/internal/infra/algorithm"
	"github.com/Xausdorf/antiplagiarism-service/analysis/internal/infra/client"
	"github.com/Xausdorf/antiplagiarism-service/analysis/internal/usecase"
	"github.com/gin-gonic/gin"
)

func main() {
	fileStorageURL := os.Getenv("FILE_STORAGE_URL")
	if fileStorageURL == "" {
		fileStorageURL = "http://localhost:8080"
	}

	fileStorageClient := client.NewFileStorage(fileStorageURL)
	algo := algorithm.NewJaccardAlgorithm()

	analysisUseCase := usecase.NewAnalysisUseCase(fileStorageClient, algo)

	handler := gateway.NewHandler(analysisUseCase)

	router := gin.Default()
	handler.RegisterRoutes(router)

	log.Println("Starting analysis service on :8081")
	if err := router.Run(":8081"); err != nil {
		log.Fatal(err)
	}
}
