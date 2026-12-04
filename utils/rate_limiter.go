package utils

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"golang.org/x/time/rate"
)

func NewRateLimiterFromEnv() *rate.Limiter {
	rateLimit := parseEnvFloat("RATE_LIMIT", 1000)
	burst := parseEnvInt("RATE_BURST", 100)

	log.Printf("[RATE] limiter initialized: RATE_LIMIT=%.0f RATE_BURST=%d", rateLimit, burst)

	return rate.NewLimiter(rate.Limit(rateLimit), burst)
}

func RateLimitMiddleware(limiter *rate.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !limiter.Allow() {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":"too many requests"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func parseEnvFloat(key string, def float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
		log.Printf("[RATE] invalid %s=%q, using default %.0f", key, v, def)
	}
	return def
}

func parseEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
		log.Printf("[RATE] invalid %s=%q, using default %d", key, v, def)
	}
	return def
}