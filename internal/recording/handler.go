package recording

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RecordingHandler struct {
	Service RecordingService
}

func NewRecordingHandler(service RecordingService) *RecordingHandler {
	return &RecordingHandler{Service: service}
}

type InitRecordingRequest struct {
	FileName    string `json:"fileName" binding:"required"`
	ContentType string `json:"contentType" binding:"required"`
	DurationSec int    `json:"durationSec" binding:"required"`
}

type InitRecordingResponse struct {
	ID        string          `json:"id"`
	Status    RecordingStatus `json:"status"`
	UploadURL string          `json:"uploadUrl"`
}

func (h *RecordingHandler) InitRecording(c *gin.Context) {
	var req InitRecordingRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid request body",
			"detail": err.Error(),
		})
		return
	}

	rec, uploadURL, err := h.Service.InitRecording(req.FileName, req.ContentType, req.DurationSec)
	if err != nil {
		log.Printf("InitRecording error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create recording"})
		return
	}

	c.JSON(http.StatusOK, InitRecordingResponse{
		ID:        rec.ID,
		Status:    rec.Status,
		UploadURL: uploadURL,
	})
}

func (h *RecordingHandler) ListRecordings(c *gin.Context) {
	recs, err := h.Service.ListRecordings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list recordings"})
		return
	}
	c.JSON(http.StatusOK, recs)
}
