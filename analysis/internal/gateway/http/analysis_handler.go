package http

import (
	"net/http"

	"github.com/Xausdorf/antiplagiarism-service/analysis/internal/domain"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	useCase domain.AnalysisUseCase
}

func NewHandler(uc domain.AnalysisUseCase) *Handler {
	return &Handler{
		useCase: uc,
	}
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1")
	{
		api.GET("/analysis/:assignment_id", h.analyze)
	}
}

func (h *Handler) analyze(c *gin.Context) {
	assignmentID := c.Param("assignment_id")
	if assignmentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "assignment_id is required"})
		return
	}

	report, err := h.useCase.AnalyzeAssignment(c.Request.Context(), assignmentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": report})
}
