package middleware

import (
	"strings"

	"golang_backend/shared/config"

	"go.uber.org/zap"
)

// MiddlewareConfig 中间件配置
type MiddlewareConfig struct {
	// CORS配置
	CORS CORSConfig `json:"cors"`

	// 安全配置
	Security SecurityConfig `json:"security"`

	// 日志配置
	Logging LoggingConfig `json:"logging"`

	// 认证配置
	Auth AuthConfig `json:"auth"`
}

// CORSConfig CORS配置
type CORSConfig struct {
	AllowedOrigins   []string `json:"allowed_origins"`
	AllowedMethods   []string `json:"allowed_methods"`
	AllowedHeaders   []string `json:"allowed_headers"`
	ExposedHeaders   []string `json:"exposed_headers"`
	AllowCredentials bool     `json:"allow_credentials"`
	MaxAge           int      `json:"max_age"`
}

// SecurityConfig 安全配置
type SecurityConfig struct {
	EnableSecurityHeaders bool     `json:"enable_security_headers"`
	ContentTypeOptions    string   `json:"content_type_options"`
	FrameOptions          string   `json:"frame_options"`
	XSSProtection         string   `json:"xss_protection"`
	ReferrerPolicy        string   `json:"referrer_policy"`
	PermissionsPolicy     []string `json:"permissions_policy"`
}

// LoggingConfig 日志配置
type LoggingConfig struct {
	EnableRequestLogging bool     `json:"enable_request_logging"`
	LogRequestBody       bool     `json:"log_request_body"`
	LogResponseBody      bool     `json:"log_response_body"`
	LogHeaders           bool     `json:"log_headers"`
	SkipPaths            []string `json:"skip_paths"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	EnableAuth        bool     `json:"enable_auth"`
	TokenHeader       string   `json:"token_header"`
	TokenQuery        string   `json:"token_query"`
	SkipPaths         []string `json:"skip_paths"`
	OptionalAuthPaths []string `json:"optional_auth_paths"`
}

// NewMiddlewareConfig 创建中间件配置
func NewMiddlewareConfig(cfg *config.Config) *MiddlewareConfig {
	return &MiddlewareConfig{
		CORS: CORSConfig{
			AllowedOrigins:   []string{"*"}, // 开发环境允许所有源
			AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
			AllowedHeaders:   []string{"*"},
			ExposedHeaders:   []string{"Authorization"},
			AllowCredentials: true,
			MaxAge:           86400,
		},
		Security: SecurityConfig{
			EnableSecurityHeaders: true,
			ContentTypeOptions:    "nosniff",
			FrameOptions:          "DENY",
			XSSProtection:         "1; mode=block",
			ReferrerPolicy:        "strict-origin-when-cross-origin",
			PermissionsPolicy:     []string{"geolocation=()", "microphone=()", "camera=()"},
		},
		Logging: LoggingConfig{
			EnableRequestLogging: true,
			LogRequestBody:       cfg.IsDevelopment(),
			LogResponseBody:      cfg.IsDevelopment(),
			LogHeaders:           cfg.IsDevelopment(),
			SkipPaths:            []string{"/health", "/ping"},
		},
		Auth: AuthConfig{
			EnableAuth:        true,
			TokenHeader:       "Authorization",
			TokenQuery:        "token",
			SkipPaths:         []string{"/health", "/ping", "/api/v1/auth/register", "/api/v1/auth/login", "/api/v1/auth/refresh"},
			OptionalAuthPaths: []string{"/api/v1/users"},
		},
	}
}

// ShouldSkipPath 检查是否应该跳过某个路径
func (mc *MiddlewareConfig) ShouldSkipPath(path string, skipPaths []string) bool {
	for _, skipPath := range skipPaths {
		if strings.HasPrefix(path, skipPath) {
			return true
		}
	}
	return false
}

// ShouldSkipAuth 检查是否应该跳过认证
func (mc *MiddlewareConfig) ShouldSkipAuth(path string) bool {
	return mc.ShouldSkipPath(path, mc.Auth.SkipPaths)
}

// ShouldSkipLogging 检查是否应该跳过日志
func (mc *MiddlewareConfig) ShouldSkipLogging(path string) bool {
	return mc.ShouldSkipPath(path, mc.Logging.SkipPaths)
}

// IsOptionalAuth 检查是否为可选认证路径
func (mc *MiddlewareConfig) IsOptionalAuth(path string) bool {
	return mc.ShouldSkipPath(path, mc.Auth.OptionalAuthPaths)
}

// PrintConfig 打印中间件配置
func (mc *MiddlewareConfig) PrintConfig(logger *zap.Logger) {
	logger.Info("Middleware Configuration",
		zap.Bool("cors_enabled", true),
		zap.Strings("cors_origins", mc.CORS.AllowedOrigins),
		zap.Bool("security_headers", mc.Security.EnableSecurityHeaders),
		zap.Bool("request_logging", mc.Logging.EnableRequestLogging),
		zap.Bool("auth_enabled", mc.Auth.EnableAuth),
		zap.String("token_header", mc.Auth.TokenHeader),
	)
}
