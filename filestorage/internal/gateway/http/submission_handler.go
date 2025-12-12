package http

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/Xausdorf/antiplagiarism-service/filestorage/internal/domain"
	"github.com/Xausdorf/antiplagiarism-service/filestorage/internal/usecase"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	useCase usecase.SubmissionUseCase
}

func NewHandler(uc usecase.SubmissionUseCase) *Handler {
	return &Handler{
		useCase: uc,
	}
}

func (h *Handler) Upload(c *gin.Context) {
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

	submission, err := h.useCase.StoreSubmission(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, submission)
}

func (h *Handler) List(c *gin.Context) {
	assignmentID := c.Param("assignmentID")

	submissions, err := h.useCase.GetSubmissionsByAssignment(assignmentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	for i := range submissions {
		key := submissions[i].DownloadURL
		submissions[i].DownloadURL = fmt.Sprintf("http://%s/files/%s", c.Request.Host, key)
	}

	c.JSON(http.StatusOK, gin.H{"data": submissions})
}

func (h *Handler) Download(c *gin.Context) {
	key := c.Param("key")
	key = strings.TrimPrefix(key, "/")
	if key == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "key is required"})
		return
	}

	rc, err := h.useCase.GetFile(c.Request.Context(), key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	reader, ok := rc.(io.ReadCloser)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid reader"})
		return
	}
	defer reader.Close()

	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, reader)
}
