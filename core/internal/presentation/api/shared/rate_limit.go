package shared

import (
	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

// RateLimitByIP limits the requests of a route per client IP (ADR 0034). Every attempt
// counts, successful or not; a blocked one answers 429 with Retry-After and isn't counted.
// scope names the route's counter, so each route has its own budget per IP. A nil limiter
// turns the limit off.
//
// The client IP is c.ClientIP(), which only believes X-Forwarded-For from the trusted proxies
// of the router (api.Deps.TrustedProxies).
func RateLimitByIP(limiter application.AttemptLimiter, scope string) gin.HandlerFunc {
	if limiter == nil {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		key := scope + ":" + c.ClientIP()
		// One atomic step: concurrent requests can't all pass before any is counted.
		if retryAfter, allowed := limiter.Take(key); !allowed {
			RespondError(c, domainerr.TooManyRequests(retryAfter))
			return
		}
		c.Next()
	}
}
