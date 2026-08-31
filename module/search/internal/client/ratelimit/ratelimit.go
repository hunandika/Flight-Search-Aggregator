package ratelimit

import "golang.org/x/time/rate"

// LimiterFor returns a per-provider outbound rate limiter (token bucket).
// rate.NewLimiter(rps, burst): steady rate in requests/sec, burst = max tokens at once.
func LimiterFor(providerName string) *rate.Limiter {
	switch providerName {
	case "Garuda Indonesia":
		return rate.NewLimiter(10, 5) // 10 req/s, burst 5
	case "Lion Air":
		return rate.NewLimiter(8, 4) // 8 req/s, burst 4
	case "Batik Air":
		return rate.NewLimiter(8, 4) // 8 req/s, burst 4
	case "AirAsia":
		return rate.NewLimiter(5, 3) // 5 req/s, burst 3
	default:
		return rate.NewLimiter(10, 5) // fallback: 10 req/s, burst 5
	}
}
