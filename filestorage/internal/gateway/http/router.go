package http

import (
	"github.com/gin-gonic/gin"
)

func MapRoutes(router *gin.Engine, h *Handler) {
	v1 := router.Group("/api/v1")
	{
		submissions := v1.Group("/submissions")
		{
			submissions.POST("", h.Upload)
			submissions.GET("/:assignmentID", h.List)
		}
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	router.GET("/files/*key", h.Download)
}
