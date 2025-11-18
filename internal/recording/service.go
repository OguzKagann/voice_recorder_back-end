package recording

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
)

type RecordingService interface {
	InitRecording(fileName, contentType string, durationSec int) (*Recording, string, error)
	ListRecordings() ([]Recording, error)
}

type recordingService struct {
	db            *pgxpool.Pool
	minioClient   *minio.Client
	bucketName    string
	presignExpiry time.Duration
}

func NewRecordingService(db *pgxpool.Pool, minioClient *minio.Client, bucketName string, presignExpiry time.Duration) RecordingService {
	return &recordingService{
		db:            db,
		minioClient:   minioClient,
		bucketName:    bucketName,
		presignExpiry: presignExpiry,
	}
}

func (s *recordingService) InitRecording(fileName, contentType string, durationSec int) (*Recording, string, error) {

	rec := Recording{
		ID:          uuid.New().String(),
		FileName:    fileName,
		ContentType: contentType,
		DurationSec: durationSec,
		Status:      StatusInitiated,
		CreatedAt:   time.Now(),
	}

	objectKey := rec.ID + "-" + rec.FileName
	rec.ObjectKey = objectKey

	ctx := context.Background()
	u, err := s.minioClient.PresignedPutObject(
		ctx,
		s.bucketName,
		objectKey,
		s.presignExpiry,
	)
	if err != nil {
		return nil, "", err
	}

	uploadURL := u.String()

	const insertSQL = `
		INSERT INTO recordings
			(id, file_name, content_type, duration_sec, status, object_key, created_at)
		VALUES
			($1, $2, $3, $4, $5, $6, $7)
	`

	_, err = s.db.Exec(ctx, insertSQL,
		rec.ID,
		rec.FileName,
		rec.ContentType,
		rec.DurationSec,
		string(rec.Status),
		rec.ObjectKey,
		rec.CreatedAt,
	)
	if err != nil {
		return nil, "", err
	}

	return &rec, uploadURL, nil
}

func (s *recordingService) ListRecordings() ([]Recording, error) {
	ctx := context.Background()

	const query = `
		SELECT id, file_name, content_type, duration_sec, status, object_key, created_at
		FROM recordings
		ORDER BY created_at DESC
	`

	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Recording

	for rows.Next() {
		var rec Recording
		var statusStr string

		if err := rows.Scan(
			&rec.ID,
			&rec.FileName,
			&rec.ContentType,
			&rec.DurationSec,
			&statusStr,
			&rec.ObjectKey,
			&rec.CreatedAt,
		); err != nil {
			return nil, err
		}

		rec.Status = RecordingStatus(statusStr)
		result = append(result, rec)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
