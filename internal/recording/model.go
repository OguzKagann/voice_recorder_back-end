package recording

import (
	"time"
)

type RecordingStatus string

const (
	StatusInitiated RecordingStatus = "INITIATED"
)

type Recording struct {
	ID          string          `json:"id"`
	FileName    string          `json:"fileName"`
	ContentType string          `json:"contentType"`
	DurationSec int             `json:"durationSec"`
	Status      RecordingStatus `json:"status"`
	ObjectKey   string          `json:"objectKey"`
	CreatedAt   time.Time       `json:"createdAt"`
}
