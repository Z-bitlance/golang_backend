package middleware

import (
	"net/http"

	"golang_backend/domain/auth/service"
	"golang_backend/shared/config"

	"go.uber.org/zap"
)

// MiddlewareManager 中间件管理器
type MiddlewareManager struct {
	config           *MiddlewareConfig
	authMiddleware   *AuthMiddleware
	loggerMiddleware *LoggerMiddleware
	corsMiddleware   *CORSMiddleware
	logger           *zap.Logger
}

// NewMiddlewareManager 创建中间件管理器
func NewMiddlewareManager(
	authService *service.AuthService,
	logger *zap.Logger,
	cfg *config.Config,
) *MiddlewareManager {
	middlewareConfig := NewMiddlewareConfig(cfg)

	return &MiddlewareManager{
		config:           middlewareConfig,
		authMiddleware:   NewAuthMiddleware(authService, middlewareConfig),
		loggerMiddleware: NewLoggerMiddleware(logger, middlewareConfig),
		corsMiddleware:   NewCORSMiddleware(middlewareConfig),
		logger:           logger,
	}
}

// CORS CORS中间件
func (m *MiddlewareManager) CORS(next http.Handler) http.Handler {
	return m.corsMiddleware.CORS(next)
}

// SecurityHeaders 安全头中间件
func (m *MiddlewareManager) SecurityHeaders(next http.Handler) http.Handler {
	return m.corsMiddleware.SecurityHeaders(next)
}

// Logging 日志中间件
func (m *MiddlewareManager) Logging(next http.Handler) http.Handler {
	return m.loggerMiddleware.Logging(next)
}

// RequireAuth 需要认证的中间件
func (m *MiddlewareManager) RequireAuth(next http.Handler) http.Handler {
	return m.authMiddleware.RequireAuth(next)
}

// OptionalAuth 可选认证的中间件
func (m *MiddlewareManager) OptionalAuth(next http.Handler) http.Handler {
	return m.authMiddleware.OptionalAuth(next)
}

// GetConfig 获取中间件配置
func (m *MiddlewareManager) GetConfig() *MiddlewareConfig {
	return m.config
}

// ErrorRecovery 错误恢复中间件
func (m *MiddlewareManager) ErrorRecovery(next http.Handler) http.Handler {
	return ErrorRecoveryMiddleware(m.logger)(next)
}

// ErrorHandler 错误处理中间件
func (m *MiddlewareManager) ErrorHandler(next http.Handler) http.Handler {
	return ErrorHandlerMiddleware(m.logger)(next)
}

// NotFoundHandler 404处理器
func (m *MiddlewareManager) NotFoundHandler() http.HandlerFunc {
	return NotFoundHandler(m.logger)
}

// MethodNotAllowedHandler 405处理器
func (m *MiddlewareManager) MethodNotAllowedHandler() http.HandlerFunc {
	return MethodNotAllowedHandler(m.logger)
}

// PrintConfig 打印中间件配置
func (m *MiddlewareManager) PrintConfig(logger *zap.Logger) {
	m.config.PrintConfig(logger)
}
