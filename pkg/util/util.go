package util

import (
	"os"
	"strings"
)

func GetEnvOrDefault(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func IsEmptyString(placeholder string) bool {
	if len(strings.TrimSpace(placeholder)) == 0 {
		return true
	}
	return false
}
