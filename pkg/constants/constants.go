package constants

import "time"

const (
	MaxRequestsPerMinute = 500
	RateLimitExpiration  = 1 * time.Minute

	ServerIdleTimeout = 5 * time.Second
)
