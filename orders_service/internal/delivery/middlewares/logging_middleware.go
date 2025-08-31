package middlewares

import (
	"github.com/NeF2le/wb_tech_orders/common/logger"
	"github.com/gin-gonic/gin"
	"log/slog"
	"strconv"
	"time"
)

func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := logger.New(c.Request.Context())
		c.Request = c.Request.WithContext(ctx)

		logger.GetLoggerFromCtx(ctx).Info(ctx,
			"Request Info",
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.String("remote_ip", c.ClientIP()),
		)

		start := time.Now()
		c.Next()
		duration := time.Since(start)

		statusCode := c.Writer.Status()
		logger.GetLoggerFromCtx(ctx).Info(ctx,
			"Response Info",
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.String("remote_ip", c.ClientIP()),
			slog.Duration("duration", duration),
			slog.String("statusCode", strconv.Itoa(statusCode)))
	}
}
