package config

import "os"

type Config struct {
	APIAddr       string
	GitOpsRepo    string
	DefaultRegion string
}

func Load() Config {
	return Config{
		APIAddr:       getEnv("GPO_API_ADDR", ":8080"),
		GitOpsRepo:    getEnv("GPO_GITOPS_REPO", ""),
		DefaultRegion: getEnv("GPO_DEFAULT_REGION", "us-east-1"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}