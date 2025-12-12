package main

import (
	"log"
	"os"

	gateway "github.com/Xausdorf/antiplagiarism-service/wordcloud/internal/gateway/http"
	"github.com/Xausdorf/antiplagiarism-service/wordcloud/internal/infra/quickchart"
	"github.com/Xausdorf/antiplagiarism-service/wordcloud/internal/usecase"
	"github.com/gin-gonic/gin"
)

func main() {
	quickchartURL := os.Getenv("QUICKCHART_URL")
	if quickchartURL == "" {
		quickchartURL = "https://quickchart.io"
	}

	qcClient := quickchart.NewClient(quickchartURL)
	uc := usecase.NewWordCloudUseCase(qcClient)

	router := gin.Default()
	h := gateway.NewHandler(uc)
	h.RegisterRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}

	log.Printf("Starting wordcloud on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
