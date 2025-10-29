package errors

import (
	"encoding/json"
	"fmt"
	"net/http"

	"go.uber.org/zap"
)

// ErrorResponse 错误响应结构
type ErrorResponse struct {
	Success bool        `json:"success"`
	Code    ErrorCode   `json:"code"`
	Message string      `json:"message"`
	Details string      `json:"details,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorHandler 错误处理器
type ErrorHandler struct {
	logger *zap.Logger
}

// NewErrorHandler 创建错误处理器
func NewErrorHandler(logger *zap.Logger) *ErrorHandler {
	return &ErrorHandler{
		logger: logger,
	}
}

// HandleError 处理错误并返回HTTP响应
func (h *ErrorHandler) HandleError(w http.ResponseWriter, r *http.Request, err error) {
	appErr := GetOrCreateAppError(err)

	// 记录错误日志
	h.logError(r, appErr)

	// 设置响应头
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.HTTPStatus)

	// 创建错误响应
	response := ErrorResponse{
		Success: false,
		Code:    appErr.Code,
		Message: appErr.Message,
		Details: appErr.Details,
	}

	// 序列化并发送响应
	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.Error("Failed to encode error response", zap.Error(err))
	}
}

// HandleValidationError 处理验证错误
func (h *ErrorHandler) HandleValidationError(w http.ResponseWriter, r *http.Request, validationErrors map[string]string) {
	h.logger.Warn("Validation error",
		zap.String("path", r.URL.Path),
		zap.String("method", r.Method),
		zap.Any("errors", validationErrors))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)

	response := ErrorResponse{
		Success: false,
		Code:    ErrCodeValidation,
		Message: "数据验证失败",
		Data:    validationErrors,
	}

	json.NewEncoder(w).Encode(response)
}

// HandlePanic 处理panic恢复
func (h *ErrorHandler) HandlePanic(w http.ResponseWriter, r *http.Request, recovered interface{}) {
	err := fmt.Errorf("panic recovered: %v", recovered)
	appErr := Wrap(err, ErrCodeInternal, "服务器内部错误")

	h.logger.Error("Panic recovered",
		zap.String("path", r.URL.Path),
		zap.String("method", r.Method),
		zap.Any("panic", recovered),
		zap.Error(appErr))

	h.HandleError(w, r, appErr)
}

// logError 记录错误日志
func (h *ErrorHandler) logError(r *http.Request, appErr *AppError) {
	fields := []zap.Field{
		zap.String("path", r.URL.Path),
		zap.String("method", r.Method),
		zap.String("error_code", string(appErr.Code)),
		zap.String("error_message", appErr.Message),
		zap.Int("http_status", appErr.HTTPStatus),
	}

	if appErr.Details != "" {
		fields = append(fields, zap.String("details", appErr.Details))
	}

	if appErr.Cause != nil {
		fields = append(fields, zap.Error(appErr.Cause))
	}

	// 根据HTTP状态码选择日志级别
	switch {
	case appErr.HTTPStatus >= 500:
		h.logger.Error("Server error", fields...)
	case appErr.HTTPStatus >= 400:
		h.logger.Warn("Client error", fields...)
	default:
		h.logger.Info("Request error", fields...)
	}
}

// WriteErrorResponse 直接写入错误响应（用于中间件等场景）
func WriteErrorResponse(w http.ResponseWriter, code ErrorCode, message string, httpStatus int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)

	response := ErrorResponse{
		Success: false,
		Code:    code,
		Message: message,
	}

	json.NewEncoder(w).Encode(response)
}

// WriteValidationErrorResponse 写入验证错误响应
func WriteValidationErrorResponse(w http.ResponseWriter, validationErrors map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)

	response := ErrorResponse{
		Success: false,
		Code:    ErrCodeValidation,
		Message: "数据验证失败",
		Data:    validationErrors,
	}

	json.NewEncoder(w).Encode(response)
}

// WriteSuccessResponse 写入成功响应
func WriteSuccessResponse(w http.ResponseWriter, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := map[string]interface{}{
		"success": true,
		"message": message,
		"data":    data,
	}

	json.NewEncoder(w).Encode(response)
}

// WriteCreatedResponse 写入创建成功响应
func WriteCreatedResponse(w http.ResponseWriter, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	response := map[string]interface{}{
		"success": true,
		"message": message,
		"data":    data,
	}

	json.NewEncoder(w).Encode(response)
}

