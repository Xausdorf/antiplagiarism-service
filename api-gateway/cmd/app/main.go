package main

import (
	"log"
	"os"

	gateway "github.com/Xausdorf/antiplagiarism-service/api-gateway/internal/gateway/http"
	"github.com/Xausdorf/antiplagiarism-service/api-gateway/internal/infra/client"
	"github.com/Xausdorf/antiplagiarism-service/api-gateway/internal/usecase"
	"github.com/gin-gonic/gin"
)

func main() {
	fileStorageURL := os.Getenv("FILE_STORAGE_URL")
	if fileStorageURL == "" {
		fileStorageURL = "http://localhost:8080"
	}

	analysisURL := os.Getenv("ANALYSIS_URL")
	if analysisURL == "" {
		analysisURL = "http://localhost:8081"
	}

	fsClient := client.NewFileStorageClient(fileStorageURL)
	anClient := client.NewAnalysisClient(analysisURL)
	wordcloudURL := os.Getenv("WORDCLOUD_URL")
	if wordcloudURL == "" {
		wordcloudURL = "http://localhost:8090"
	}

	wcClient := client.NewWordCloudClient(wordcloudURL)

	usecaseSvc := usecase.NewGatewayUseCase(fsClient, anClient, wcClient)

	handler := gateway.NewHandler(usecaseSvc)

	router := gin.Default()
	handler.RegisterRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8085"
	}

	log.Printf("Starting api-gateway on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
