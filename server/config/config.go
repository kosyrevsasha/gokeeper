package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// DefaultAccessTTLMin default lifetime of access token in minutes
// DefaultRefreshTTLH default lifetime of refresh token in hours
const (
	DefaultAccessTTLMin = "15"
	DefaultRefreshTTLH  = "720" // 30 days
)

// Auth holds JWT/refresh configuration for token issuance and validation.
type Auth struct {
	JWTSecret  []byte        // HMAC-SHA256 secret
	AccessTTL  time.Duration // example 15m
	RefreshTTL time.Duration // example 720h (30d)
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// Parse returns auth settings
func Parse() Auth {
	access := getenv("ACCESS_TTL_MIN", DefaultAccessTTLMin)
	fmt.Println("ACCESS TTL " + access)
	refresh := getenv("REFRESH_TTL_H", DefaultRefreshTTLH)
	accessMin, _ := strconv.Atoi(access)
	refreshH, _ := strconv.Atoi(refresh)

	return Auth{
		JWTSecret:  []byte(getenv("JWT_SECRET", "diplom-secret")), // если бы я выпускал приложение в прод - то конечно же генерил подругому
		AccessTTL:  time.Duration(accessMin) * time.Minute,
		RefreshTTL: time.Duration(refreshH) * time.Hour,
	}
}
