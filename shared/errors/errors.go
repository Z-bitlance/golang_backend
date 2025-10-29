package errors

import (
	"fmt"
	"net/http"
)

// ErrorCode 错误码类型
type ErrorCode string

// 定义错误码常量
const (
	// 通用错误码
	ErrCodeInternal     ErrorCode = "INTERNAL_ERROR"
	ErrCodeInvalidParam ErrorCode = "INVALID_PARAMETER"
	ErrCodeNotFound     ErrorCode = "NOT_FOUND"
	ErrCodeUnauthorized ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden    ErrorCode = "FORBIDDEN"
	ErrCodeConflict     ErrorCode = "CONFLICT"
	ErrCodeValidation   ErrorCode = "VALIDATION_ERROR"

	// 认证相关错误码
	ErrCodeAuthFailed          ErrorCode = "AUTH_FAILED"
	ErrCodeTokenExpired        ErrorCode = "TOKEN_EXPIRED"
	ErrCodeTokenInvalid        ErrorCode = "TOKEN_INVALID"
	ErrCodeRefreshTokenInvalid ErrorCode = "REFRESH_TOKEN_INVALID"
	ErrCodeUserNotFound        ErrorCode = "USER_NOT_FOUND"
	ErrCodePasswordIncorrect   ErrorCode = "PASSWORD_INCORRECT"
	ErrCodeUserInactive        ErrorCode = "USER_INACTIVE"

	// 用户相关错误码
	ErrCodeUsernameExists   ErrorCode = "USERNAME_EXISTS"
	ErrCodeEmailExists      ErrorCode = "EMAIL_EXISTS"
	ErrCodeUserCreateFailed ErrorCode = "USER_CREATE_FAILED"
	ErrCodeUserUpdateFailed ErrorCode = "USER_UPDATE_FAILED"
	ErrCodeUserDeleteFailed ErrorCode = "USER_DELETE_FAILED"

	// 数据库相关错误码
	ErrCodeDatabaseError      ErrorCode = "DATABASE_ERROR"
	ErrCodeDatabaseTimeout    ErrorCode = "DATABASE_TIMEOUT"
	ErrCodeDatabaseConnection ErrorCode = "DATABASE_CONNECTION_ERROR"

	// Redis相关错误码
	ErrCodeRedisError      ErrorCode = "REDIS_ERROR"
	ErrCodeRedisTimeout    ErrorCode = "REDIS_TIMEOUT"
	ErrCodeRedisConnection ErrorCode = "REDIS_CONNECTION_ERROR"
)

// AppError 应用错误结构
type AppError struct {
	Code       ErrorCode `json:"code"`
	Message    string    `json:"message"`
	Details    string    `json:"details,omitempty"`
	HTTPStatus int       `json:"-"`
	Cause      error     `json:"-"`
}

// Error 实现error接口
func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (caused by: %v)", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap 支持错误链
func (e *AppError) Unwrap() error {
	return e.Cause
}

// New 创建新的应用错误
func New(code ErrorCode, message string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: getHTTPStatus(code),
	}
}

// NewWithDetails 创建带详细信息的应用错误
func NewWithDetails(code ErrorCode, message, details string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		Details:    details,
		HTTPStatus: getHTTPStatus(code),
	}
}

// Wrap 包装现有错误
func Wrap(err error, code ErrorCode, message string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: getHTTPStatus(code),
		Cause:      err,
	}
}

// WrapWithDetails 包装现有错误并添加详细信息
func WrapWithDetails(err error, code ErrorCode, message, details string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		Details:    details,
		HTTPStatus: getHTTPStatus(code),
		Cause:      err,
	}
}

// getHTTPStatus 根据错误码获取HTTP状态码
func getHTTPStatus(code ErrorCode) int {
	switch code {
	case ErrCodeInvalidParam, ErrCodeValidation:
		return http.StatusBadRequest
	case ErrCodeUnauthorized, ErrCodeAuthFailed, ErrCodeTokenExpired, ErrCodeTokenInvalid, ErrCodeRefreshTokenInvalid, ErrCodePasswordIncorrect:
		return http.StatusUnauthorized
	case ErrCodeForbidden, ErrCodeUserInactive:
		return http.StatusForbidden
	case ErrCodeNotFound, ErrCodeUserNotFound:
		return http.StatusNotFound
	case ErrCodeConflict, ErrCodeUsernameExists, ErrCodeEmailExists:
		return http.StatusConflict
	case ErrCodeDatabaseTimeout, ErrCodeRedisTimeout:
		return http.StatusRequestTimeout
	case ErrCodeDatabaseConnection, ErrCodeRedisConnection:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

// 预定义的常用错误
var (
	// 通用错误
	ErrInternal     = New(ErrCodeInternal, "内部服务器错误")
	ErrInvalidParam = New(ErrCodeInvalidParam, "请求参数无效")
	ErrNotFound     = New(ErrCodeNotFound, "资源不存在")
	ErrUnauthorized = New(ErrCodeUnauthorized, "未授权访问")
	ErrForbidden    = New(ErrCodeForbidden, "禁止访问")
	ErrConflict     = New(ErrCodeConflict, "资源冲突")
	ErrValidation   = New(ErrCodeValidation, "数据验证失败")

	// 认证错误
	ErrAuthFailed          = New(ErrCodeAuthFailed, "认证失败")
	ErrTokenExpired        = New(ErrCodeTokenExpired, "令牌已过期")
	ErrTokenInvalid        = New(ErrCodeTokenInvalid, "令牌无效")
	ErrRefreshTokenInvalid = New(ErrCodeRefreshTokenInvalid, "刷新令牌无效")
	ErrUserNotFound        = New(ErrCodeUserNotFound, "用户不存在")
	ErrPasswordIncorrect   = New(ErrCodePasswordIncorrect, "密码错误")
	ErrUserInactive        = New(ErrCodeUserInactive, "用户账户已停用")

	// 用户错误
	ErrUsernameExists   = New(ErrCodeUsernameExists, "用户名已存在")
	ErrEmailExists      = New(ErrCodeEmailExists, "邮箱已存在")
	ErrUserCreateFailed = New(ErrCodeUserCreateFailed, "用户创建失败")
	ErrUserUpdateFailed = New(ErrCodeUserUpdateFailed, "用户更新失败")
	ErrUserDeleteFailed = New(ErrCodeUserDeleteFailed, "用户删除失败")

	// 数据库错误
	ErrDatabaseError      = New(ErrCodeDatabaseError, "数据库操作失败")
	ErrDatabaseTimeout    = New(ErrCodeDatabaseTimeout, "数据库操作超时")
	ErrDatabaseConnection = New(ErrCodeDatabaseConnection, "数据库连接失败")

	// Redis错误
	ErrRedisError      = New(ErrCodeRedisError, "Redis操作失败")
	ErrRedisTimeout    = New(ErrCodeRedisTimeout, "Redis操作超时")
	ErrRedisConnection = New(ErrCodeRedisConnection, "Redis连接失败")
)

// IsAppError 检查是否为应用错误
func IsAppError(err error) bool {
	_, ok := err.(*AppError)
	return ok
}

// GetAppError 获取应用错误
func GetAppError(err error) *AppError {
	if appErr, ok := err.(*AppError); ok {
		return appErr
	}
	return nil
}

// GetOrCreateAppError 获取应用错误或创建新的
func GetOrCreateAppError(err error) *AppError {
	if appErr := GetAppError(err); appErr != nil {
		return appErr
	}
	return Wrap(err, ErrCodeInternal, "内部服务器错误")
}

