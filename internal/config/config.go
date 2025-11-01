package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port        int
	CouponFiles []string
	APIKey      string
}

func LoadFromEnv() (Config, error) {
	var cfg Config

	portStr := getenv("PORT", "8080")
	port, err := strconv.Atoi(strings.TrimSpace(portStr))
	if err != nil || port <= 0 {
		return cfg, errors.New("invalid PORT; must be a positive integer")
	}
	cfg.Port = port

	couponFiles := strings.TrimSpace(getenv("COUPON_FILES", ""))
	if couponFiles != "" {
		parts := strings.Split(couponFiles, ",")
		cleaned := make([]string, 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				cleaned = append(cleaned, p)
			}
		}
		cfg.CouponFiles = cleaned
	} else {
		cfg.CouponFiles = nil
	}

	cfg.APIKey = strings.TrimSpace(getenv("API_KEY", "apitest"))
	if cfg.APIKey == "" {
		return cfg, errors.New("API_KEY cannot be empty")
	}

	return cfg, nil
}

func getenv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}
