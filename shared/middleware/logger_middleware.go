package middleware

import (
	"net/http"
	"time"

	"go.uber.org/zap"
)

// LoggerMiddleware 日志中间件
type LoggerMiddleware struct {
	logger *zap.Logger
	config *MiddlewareConfig
}

// NewLoggerMiddleware 创建日志中间件
func NewLoggerMiddleware(logger *zap.Logger, config *MiddlewareConfig) *LoggerMiddleware {
	return &LoggerMiddleware{
		logger: logger,
		config: config,
	}
}

// Logging 日志中间件
func (m *LoggerMiddleware) Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 创建响应写入器包装器
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// 处理请求
		next.ServeHTTP(wrapped, r)

		// 记录日志
		duration := time.Since(start)

		m.logger.Info("HTTP Request",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.String("query", r.URL.RawQuery),
			zap.String("remote_addr", r.RemoteAddr),
			zap.String("user_agent", r.UserAgent()),
			zap.Int("status_code", wrapped.statusCode),
			zap.Duration("duration", duration),
			zap.String("request_id", r.Header.Get("X-Request-ID")),
		)
	})
}

// responseWriter 响应写入器包装器
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader 写入状态码
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
