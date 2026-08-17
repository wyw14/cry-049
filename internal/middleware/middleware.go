package middleware

import (
	"context"
	"fmt"
	"runtime/debug"
	"time"

	"github.com/cry049/pattern-platform/internal/application"
	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader("X-Request-ID")
		if rid == "" {
			rid = "req-" + uuid.NewString()
		}
		c.Set("request_id", rid)
		c.Header("X-Request-ID", rid)
		ctx := application.WithRequestID(c.Request.Context(), rid)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func Recovery(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("panic recovered",
					zap.Any("panic", r),
					zap.ByteString("stack", debug.Stack()),
					zap.String("request_id", c.GetString("request_id")))
				c.AbortWithStatusJSON(500, gin.H{
					"code":       "INTERNAL_ERROR",
					"message":    fmt.Sprintf("panic: %v", r),
					"request_id": c.GetString("request_id"),
				})
			}
		}()
		c.Next()
	}
}

func StructuredLogger(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Info("http",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
			zap.String("ip", c.ClientIP()),
			zap.String("request_id", c.GetString("request_id")),
		)
	}
}

func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Next()
	}
}

func ActorResolver(userRepo domain.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetHeader("X-User-ID")
		if userID == "" {
			c.Next()
			return
		}
		user, err := userRepo.Get(c.Request.Context(), userID)
		if err == nil && user != nil {
			ctx := application.WithActor(c.Request.Context(), user)
			c.Request = c.Request.WithContext(ctx)
			c.Set("user", user)
		}
		c.Next()
	}
}

func RequireRole(roles ...domain.Role) gin.HandlerFunc {
	allowed := make(map[domain.Role]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(c *gin.Context) {
		v, ok := c.Get("user")
		if !ok {
			c.AbortWithStatusJSON(401, gin.H{"code": "UNAUTHORIZED", "message": "actor required"})
			return
		}
		user, ok := v.(*domain.User)
		if !ok {
			c.AbortWithStatusJSON(401, gin.H{"code": "UNAUTHORIZED", "message": "invalid actor"})
			return
		}
		if _, ok := allowed[user.Role]; !ok {
			c.AbortWithStatusJSON(403, gin.H{"code": "PERMISSION_DENIED", "message": "role not allowed"})
			return
		}
		c.Next()
	}
}

var _ = context.Background
