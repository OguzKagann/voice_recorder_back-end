package server

import (
	"context"
	"log"

	"voice-recorder-backend/internal/config"
	"voice-recorder-backend/internal/recording"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func SetupRouter(cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// 🔥 CORS MIDDLEWARE
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:5174"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 1) PostgreSQL bağlantısı
	dbpool, err := pgxpool.New(context.Background(), cfg.DBURL)
	if err != nil {
		log.Fatalf("PostgreSQL bağlantısı kurulamadı: %v", err)
	}

	// 2) MinIO client
	minioClient, err := minio.New(cfg.MinIOEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinIOAccessKey, cfg.MinIOSecretKey, ""),
		Secure: cfg.MinIOUseSSL,
	})
	if err != nil {
		log.Fatalf("MinIO client oluşturulamadı: %v", err)
	}

	// 3) Bucket kontrol/oluşturma
	ctx := context.Background()
	exists, err := minioClient.BucketExists(ctx, cfg.MinIOBucket)
	if err != nil {
		log.Fatalf("Bucket kontrol hatası: %v", err)
	}
	if !exists {
		if err := minioClient.MakeBucket(ctx, cfg.MinIOBucket, minio.MakeBucketOptions{}); err != nil {
			log.Fatalf("Bucket oluşturulamadı: %v", err)
		}
		log.Printf("Bucket '%s' oluşturuldu\n", cfg.MinIOBucket)
	}

	// 4) Service’i oluştur (DB + MinIO + config)
	recService := recording.NewRecordingService(dbpool, minioClient, cfg.MinIOBucket, cfg.PresignExpiry)

	// 5) Handler’a ver
	recHandler := recording.NewRecordingHandler(recService)

	// 6) Route'lar
	r.POST("/api/recordings/init", recHandler.InitRecording)
	r.GET("/api/recordings", recHandler.ListRecordings)

	return r
}
