// Package config loads runtime configuration from environment variables.
package config

import (
	"os"
	"strconv"
)

type Alerting struct {
	SlackWebhook  string
	TeamsWebhook  string
	EmailSMTPHost string
	EmailSMTPPort int
	EmailFrom     string
	EmailTo       string
	EmailUser     string
	EmailPassword string
}

type Config struct {
	OpencostURL   string
	PrometheusURL string
	LokiURL       string
	DataFile      string
	APIAddr       string
	APIToken      string
	RootPath      string
	Alerting      Alerting
}

func Load() *Config {
	return &Config{
		OpencostURL:   getEnv("OPENCOST_URL", "http://host.docker.internal:9003"),
		PrometheusURL: getEnv("PROMETHEUS_URL", "http://prometheus:9090"),
		LokiURL:       getEnv("LOKI_URL", "http://loki:3100"),
		DataFile:      getEnv("DATA_FILE", "/tmp/observer-state.json"),
		APIAddr:       getEnv("API_ADDR", ":8080"),
		RootPath:      getEnv("ROOT_PATH", ""),
		Alerting: Alerting{
			SlackWebhook:  os.Getenv("SLACK_WEBHOOK_URL"),
			TeamsWebhook:  os.Getenv("TEAMS_WEBHOOK_URL"),
			EmailSMTPHost: os.Getenv("SMTP_HOST"),
			EmailSMTPPort: getEnvInt("SMTP_PORT", 587),
			EmailFrom:     os.Getenv("SMTP_FROM"),
			EmailTo:       os.Getenv("SMTP_TO"),
			EmailUser:     os.Getenv("SMTP_USER"),
			EmailPassword: os.Getenv("SMTP_PASSWORD"),
		},
	}
}

func getEnv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func getEnvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
