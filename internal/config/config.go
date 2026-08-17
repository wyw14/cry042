package config

import (
	"os"
	"time"
)

type Config struct {
	Addr, DatabaseURL, ExportDir, UploadDir string
	Timeout                                 time.Duration
}

func Load() Config {
	return Config{get("HTTP_ADDR", ":8080"), get("DATABASE_URL", "postgres://studio:studio@localhost:5432/studio?sslmode=disable"), get("EXPORT_DIR", "./var/exports"), get("UPLOAD_DIR", "./var/assets"), 5 * time.Second}
}
func get(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
