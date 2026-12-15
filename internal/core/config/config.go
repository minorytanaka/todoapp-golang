package core_config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	TimeZone       *time.Location
	AllowedOrigins []string
}

func NewConfig() (*Config, error) {
	tz := os.Getenv("TIME_ZONE")
	if tz == "" {
		tz = "UTC"
	}

	zone, err := time.LoadLocation(tz)
	if err != nil {
		return nil, fmt.Errorf("load time zone: %s: %w", tz, err)
	}

	origins := parseList(os.Getenv("CORS_ALLOWED_ORIGINS"))

	return &Config{
		TimeZone:       zone,
		AllowedOrigins: origins,
	}, nil
}

func parseList(raw string) []string {
	var result []string

	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			result = append(result, item)
		}
	}

	return result
}

func NewConfigMust() *Config {
	config, err := NewConfig()
	if err != nil {
		err = fmt.Errorf("get core config: %w", err)
		panic(err)
	}

	return config
}
