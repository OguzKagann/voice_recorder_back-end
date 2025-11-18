package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort string

	DBURL string

	MinIOEndpoint  string
	MinIOAccessKey string
	MinIOSecretKey string
	MinIOUseSSL    bool
	MinIOBucket    string
	PresignExpiry  time.Duration
}

func Load() *Config {

	_ = godotenv.Load()

	appPort := getEnv("APP_PORT", ":8080")
	dbURL := getEnv("DB_URL", "postgres://oguzkagankilic@localhost:5432/voice_recorder?sslmode=disable")

	minioEndpoint := getEnv("MINIO_ENDPOINT", "localhost:9000")
	minioAccessKey := getEnv("MINIO_ACCESS_KEY", "minioadmin")
	minioSecretKey := getEnv("MINIO_SECRET_KEY", "minioadmin")
	minioBucket := getEnv("MINIO_BUCKET", "voice-recordings")

	useSSLStr := getEnv("MINIO_USE_SSL", "false")
	useSSL, err := strconv.ParseBool(useSSLStr)
	if err != nil {
		log.Printf("WARN: MINIO_USE_SSL parse edilemedi, false kullanılıyor: %v\n", err)
		useSSL = false
	}

	expiryMinStr := getEnv("MINIO_PRESIGN_EXPIRY_MINUTES", "15")
	expiryMin, err := strconv.Atoi(expiryMinStr)
	if err != nil {
		log.Printf("WARN: MINIO_PRESIGN_EXPIRY_MINUTES parse edilemedi, 15 kullanılıyor: %v\n", err)
		expiryMin = 15
	}
	expiry := time.Duration(expiryMin) * time.Minute

	return &Config{
		AppPort: appPort,

		DBURL: dbURL,

		MinIOEndpoint:  minioEndpoint,
		MinIOAccessKey: minioAccessKey,
		MinIOSecretKey: minioSecretKey,
		MinIOUseSSL:    useSSL,
		MinIOBucket:    minioBucket,
		PresignExpiry:  expiry,
	}
}

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}
