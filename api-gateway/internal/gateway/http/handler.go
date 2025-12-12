package http

import (
	"net/http"

	"github.com/Xausdorf/antiplagiarism-service/api-gateway/internal/domain"
	"github.com/Xausdorf/antiplagiarism-service/api-gateway/internal/usecase"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	useCase *usecase.GatewayUseCase
}

func NewHandler(uc *usecase.GatewayUseCase) *Handler {
	return &Handler{useCase: uc}
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1")
	{
		api.POST("/submissions", h.upload)
		api.POST("/wordcloud", h.getWordCloud)
		api.GET("/analysis/:assignment_id", h.getAnalysis)
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}

func (h *Handler) upload(c *gin.Context) {
	assignmentID := c.PostForm("assignment_id")
	studentID := c.PostForm("student_id")
	if assignmentID == "" || studentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "assignment_id and student_id are required"})
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file"})
		return
	}
	defer file.Close()

	input := domain.SubmissionInput{
		AssignmentID: assignmentID,
		StudentID:    studentID,
		FileName:     fileHeader.Filename,
		Payload:      file,
		Size:         fileHeader.Size,
		ContentType:  fileHeader.Header.Get("Content-Type"),
	}

	submission, err := h.useCase.UploadSubmission(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, submission)
}

func (h *Handler) getAnalysis(c *gin.Context) {
	assignmentID := c.Param("assignment_id")
	if assignmentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "assignment_id is required"})
		return
	}

	report, err := h.useCase.GetAnalysis(c.Request.Context(), assignmentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": report})
}

func (h *Handler) getWordCloud(c *gin.Context) {
	var payload struct {
		Text string `json:"text"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	img, err := h.useCase.GenerateWordCloud(c.Request.Context(), payload.Text, 800, 600)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Data(http.StatusOK, "image/png", img)
}
