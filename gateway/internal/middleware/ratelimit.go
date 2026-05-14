package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/yu/gateway/internal/cache"
)

func RateLimiter(c cache.Cache, limit int64, window time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := r.RemoteAddr
			key := fmt.Sprintf("rate_limit:%s", ip)

			ctx := r.Context()

			count, err := c.Incr(ctx, key)
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			if count == 1 {
				_ = c.Expire(ctx, key, window)
			}

			if count > limit {
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
