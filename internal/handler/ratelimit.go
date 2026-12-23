package handler

import (
	"awesomeProject1/internal/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// RateLimit rejects a client IP with 429 once its token bucket is empty.
func RateLimit(limiter repository.RateLimiter) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		retryAfter, err := limiter.Take(ctx.Request.Context(), ctx.ClientIP())
		if err != nil {
			// Fail open: a broken limiter must not take the API down with it.
			log.Error().Err(err).Msg("rate limit check failed")
			return
		}
		if retryAfter > 0 {
			ctx.Header("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
			ctx.AbortWithStatusJSON(http.StatusTooManyRequests, errorResponse{Error: "Too many requests"})
		}
	}
}
