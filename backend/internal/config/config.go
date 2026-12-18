package config

import (
"fmt"
"os"
"path/filepath"
"strings"

"github.com/joho/godotenv"
)

type Config struct {
Port        string
DatabaseURL string
JWTSecret   string
UploadDir   string
CORSOrigins []string
FrontendURL string
GinMode     string
}

func Load() (*Config, error) {
loadEnvFiles()

cfg := &Config{
Port:        getEnv("PORT", "8080"),
DatabaseURL: os.Getenv("DATABASE_URL"),
JWTSecret:   os.Getenv("JWT_SECRET"),
UploadDir:   getEnv("UPLOAD_DIR", "./uploads"),
CORSOrigins: splitCSV(getEnv("CORS_ORIGINS", "http://localhost:4200")),
FrontendURL: getEnv("FRONTEND_API_URL", "http://localhost:8080/api/v1"),
GinMode:     getEnv("GIN_MODE", "release"),
}

if cfg.DatabaseURL == "" {
return nil, fmt.Errorf("DATABASE_URL is required")
}
if cfg.JWTSecret == "" {
return nil, fmt.Errorf("JWT_SECRET is required")
}
return cfg, nil
}

// loadEnvFiles tries .env in CWD, then walks up parents looking for a repo-root .env.
func loadEnvFiles() {
if _, err := os.Stat(".env"); err == nil {
_ = godotenv.Load(".env")
return
}
dir, err := os.Getwd()
if err != nil {
return
}
for i := 0; i < 5; i++ {
dir = filepath.Dir(dir)
candidate := filepath.Join(dir, ".env")
if _, err := os.Stat(candidate); err == nil {
_ = godotenv.Load(candidate)
return
}
}
}

func getEnv(key, def string) string {
if v := strings.TrimSpace(os.Getenv(key)); v != "" {
return v
}
return def
}

func splitCSV(s string) []string {
parts := strings.Split(s, ",")
out := make([]string, 0, len(parts))
for _, p := range parts {
if p = strings.TrimSpace(p); p != "" {
out = append(out, p)
}
}
return out
}
