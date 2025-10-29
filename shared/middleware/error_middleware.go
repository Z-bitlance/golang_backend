package middleware

import (
	"net/http"

	"golang_backend/shared/errors"

	"go.uber.org/zap"
)

// ErrorRecoveryMiddleware 错误恢复中间件
func ErrorRecoveryMiddleware(logger *zap.Logger) func(http.Handler) http.Handler {
	errorHandler := errors.NewErrorHandler(logger)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if recovered := recover(); recovered != nil {
					errorHandler.HandlePanic(w, r, recovered)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

// ErrorHandlerMiddleware 错误处理中间件
func ErrorHandlerMiddleware(logger *zap.Logger) func(http.Handler) http.Handler {
	errorHandler := errors.NewErrorHandler(logger)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 创建响应包装器来捕获错误
			wrapper := &responseWrapper{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			next.ServeHTTP(wrapper, r)

			// 如果有错误，处理它
			if wrapper.err != nil {
				errorHandler.HandleError(w, r, wrapper.err)
			}
		})
	}
}

// responseWrapper 响应包装器
type responseWrapper struct {
	http.ResponseWriter
	statusCode int
	err        error
}

// WriteHeader 重写WriteHeader方法
func (rw *responseWrapper) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Write 重写Write方法
func (rw *responseWrapper) Write(b []byte) (int, error) {
	return rw.ResponseWriter.Write(b)
}

// SetError 设置错误
func (rw *responseWrapper) SetError(err error) {
	rw.err = err
}

// NotFoundHandler 404处理器
func NotFoundHandler(logger *zap.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger.Warn("Route not found",
			zap.String("path", r.URL.Path),
			zap.String("method", r.Method),
			zap.String("remote_addr", r.RemoteAddr))

		errors.WriteErrorResponse(w, errors.ErrCodeNotFound, "请求的资源不存在", http.StatusNotFound)
	}
}

// MethodNotAllowedHandler 405处理器
func MethodNotAllowedHandler(logger *zap.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger.Warn("Method not allowed",
			zap.String("path", r.URL.Path),
			zap.String("method", r.Method),
			zap.String("remote_addr", r.RemoteAddr))

		errors.WriteErrorResponse(w, errors.ErrCodeInvalidParam, "请求方法不被允许", http.StatusMethodNotAllowed)
	}
}

