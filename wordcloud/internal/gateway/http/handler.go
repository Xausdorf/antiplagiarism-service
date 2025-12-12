package http

import (
	"net/http"

	"github.com/Xausdorf/antiplagiarism-service/wordcloud/internal/domain"
	wc "github.com/Xausdorf/antiplagiarism-service/wordcloud/internal/usecase"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	uc *wc.WordCloudUseCase
}

func NewHandler(uc *wc.WordCloudUseCase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1")
	{
		api.POST("/wordcloud", h.generate)
	}
}

func (h *Handler) generate(c *gin.Context) {
	var req domain.WordCloudRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	img, err := h.uc.Generate(c.Request.Context(), req, 800, 600)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Data(http.StatusOK, "image/png", img)
}
