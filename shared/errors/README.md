# 错误处理模块

本项目实现了统一的错误处理机制，包括错误码定义、错误处理器和中间件。

## 目录结构

```
shared/errors/
├── errors.go          # 错误码定义和错误结构
├── handler.go         # 错误处理器
└── README.md          # 本文档

shared/middleware/
└── error_middleware.go # 错误处理中间件
```

## 错误码系统

### 错误码类型
使用 `ErrorCode` 类型定义错误码，采用字符串常量：

```go
type ErrorCode string

const (
    ErrCodeInternal     ErrorCode = "INTERNAL_ERROR"
    ErrCodeInvalidParam ErrorCode = "INVALID_PARAMETER"
    ErrCodeNotFound     ErrorCode = "NOT_FOUND"
    // ... 更多错误码
)
```

### 错误码分类

#### 通用错误码
- `INTERNAL_ERROR`: 内部服务器错误
- `INVALID_PARAMETER`: 请求参数无效
- `NOT_FOUND`: 资源不存在
- `UNAUTHORIZED`: 未授权访问
- `FORBIDDEN`: 禁止访问
- `CONFLICT`: 资源冲突
- `VALIDATION_ERROR`: 数据验证失败

#### 认证相关错误码
- `AUTH_FAILED`: 认证失败
- `TOKEN_EXPIRED`: 令牌已过期
- `TOKEN_INVALID`: 令牌无效
- `REFRESH_TOKEN_INVALID`: 刷新令牌无效
- `USER_NOT_FOUND`: 用户不存在
- `PASSWORD_INCORRECT`: 密码错误
- `USER_INACTIVE`: 用户账户已停用

#### 用户相关错误码
- `USERNAME_EXISTS`: 用户名已存在
- `EMAIL_EXISTS`: 邮箱已存在
- `USER_CREATE_FAILED`: 用户创建失败
- `USER_UPDATE_FAILED`: 用户更新失败
- `USER_DELETE_FAILED`: 用户删除失败

#### 数据库相关错误码
- `DATABASE_ERROR`: 数据库操作失败
- `DATABASE_TIMEOUT`: 数据库操作超时
- `DATABASE_CONNECTION_ERROR`: 数据库连接失败

#### Redis相关错误码
- `REDIS_ERROR`: Redis操作失败
- `REDIS_TIMEOUT`: Redis操作超时
- `REDIS_CONNECTION_ERROR`: Redis连接失败

## 错误结构

### AppError 结构
```go
type AppError struct {
    Code       ErrorCode `json:"code"`
    Message    string    `json:"message"`
    Details    string    `json:"details,omitempty"`
    HTTPStatus int       `json:"-"`
    Cause      error     `json:"-"`
}
```

### 错误响应格式
```json
{
    "success": false,
    "code": "USERNAME_EXISTS",
    "message": "用户名已存在",
    "details": "详细错误信息（可选）"
}
```

## 使用方法

### 创建错误

#### 1. 创建简单错误
```go
err := errors.New(errors.ErrCodeUsernameExists, "用户名已存在")
```

#### 2. 创建带详细信息的错误
```go
err := errors.NewWithDetails(
    errors.ErrCodeValidation, 
    "数据验证失败", 
    "用户名长度必须在3-20个字符之间",
)
```

#### 3. 包装现有错误
```go
err := errors.Wrap(dbErr, errors.ErrCodeDatabaseError, "数据库操作失败")
```

#### 4. 包装错误并添加详细信息
```go
err := errors.WrapWithDetails(
    dbErr, 
    errors.ErrCodeDatabaseError, 
    "数据库操作失败",
    "用户表插入失败",
)
```

### 处理错误

#### 1. 在处理器中处理错误
```go
func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
    user, err := h.userService.CreateUser(r.Context(), req)
    if err != nil {
        appErr := errors.GetOrCreateAppError(err)
        errors.WriteErrorResponse(w, appErr.Code, appErr.Message, appErr.HTTPStatus)
        return
    }
    
    errors.WriteCreatedResponse(w, "用户创建成功", user)
}
```

#### 2. 使用错误处理器
```go
errorHandler := errors.NewErrorHandler(logger)
errorHandler.HandleError(w, r, err)
```

#### 3. 处理验证错误
```go
validationErrors := map[string]string{
    "username": "用户名不能为空",
    "email": "邮箱格式不正确",
}
errors.WriteValidationErrorResponse(w, validationErrors)
```

### 中间件使用

#### 1. 错误恢复中间件
```go
router.Use(middleware.ErrorRecoveryMiddleware(logger))
```

#### 2. 错误处理中间件
```go
router.Use(middleware.ErrorHandlerMiddleware(logger))
```

#### 3. 404和405处理器
```go
router.NotFoundHandler = middleware.NotFoundHandler(logger)
router.MethodNotAllowedHandler = middleware.MethodNotAllowedHandler(logger)
```

## 中间件配置

### 在路由器中配置
```go
func (r *APIRouter) applyGlobalMiddleware() {
    // 错误恢复中间件（最外层）
    r.router.Use(r.middleware.ErrorRecovery)
    
    // 错误处理中间件
    r.router.Use(r.middleware.ErrorHandler)

    // 其他中间件...
}
```

### 设置错误处理器
```go
func (r *APIRouter) SetupErrorHandlers() {
    r.router.NotFoundHandler = r.middleware.NotFoundHandler()
    r.router.MethodNotAllowedHandler = r.middleware.MethodNotAllowedHandler()
}
```

## HTTP状态码映射

错误码自动映射到相应的HTTP状态码：

| 错误码类型 | HTTP状态码 |
|-----------|-----------|
| `INVALID_PARAMETER`, `VALIDATION_ERROR` | 400 Bad Request |
| `UNAUTHORIZED`, `AUTH_FAILED`, `TOKEN_EXPIRED` | 401 Unauthorized |
| `FORBIDDEN`, `USER_INACTIVE` | 403 Forbidden |
| `NOT_FOUND`, `USER_NOT_FOUND` | 404 Not Found |
| `CONFLICT`, `USERNAME_EXISTS`, `EMAIL_EXISTS` | 409 Conflict |
| `DATABASE_TIMEOUT`, `REDIS_TIMEOUT` | 408 Request Timeout |
| `DATABASE_CONNECTION`, `REDIS_CONNECTION` | 503 Service Unavailable |
| 其他错误 | 500 Internal Server Error |

## 日志记录

### 自动日志记录
错误处理器会自动记录错误日志：

- **500+ 错误**: ERROR级别
- **400-499 错误**: WARN级别
- **其他错误**: INFO级别

### 日志字段
```go
fields := []zap.Field{
    zap.String("path", r.URL.Path),
    zap.String("method", r.Method),
    zap.String("error_code", string(appErr.Code)),
    zap.String("error_message", appErr.Message),
    zap.Int("http_status", appErr.HTTPStatus),
}
```

## 最佳实践

### 1. 错误创建
```go
// ✅ 好的做法
if username == "" {
    return errors.New(errors.ErrCodeInvalidParam, "用户名不能为空")
}

// ❌ 避免的做法
if username == "" {
    return fmt.Errorf("用户名不能为空")
}
```

### 2. 错误处理
```go
// ✅ 好的做法
if err != nil {
    appErr := errors.GetOrCreateAppError(err)
    errors.WriteErrorResponse(w, appErr.Code, appErr.Message, appErr.HTTPStatus)
    return
}

// ❌ 避免的做法
if err != nil {
    http.Error(w, err.Error(), http.StatusInternalServerError)
    return
}
```

### 3. 错误包装
```go
// ✅ 好的做法
if err := db.Create(user); err != nil {
    return errors.Wrap(err, errors.ErrCodeUserCreateFailed, "用户创建失败")
}

// ❌ 避免的做法
if err := db.Create(user); err != nil {
    return fmt.Errorf("用户创建失败: %w", err)
}
```

### 4. 验证错误
```go
// ✅ 好的做法
validationErrors := make(map[string]string)
if username == "" {
    validationErrors["username"] = "用户名不能为空"
}
if len(validationErrors) > 0 {
    errors.WriteValidationErrorResponse(w, validationErrors)
    return
}
```

## 扩展错误码

### 添加新的错误码
1. 在 `errors.go` 中添加新的错误码常量
2. 在 `getHTTPStatus` 函数中添加状态码映射
3. 创建预定义错误（可选）

```go
// 1. 添加错误码
const (
    ErrCodeFileNotFound ErrorCode = "FILE_NOT_FOUND"
)

// 2. 添加状态码映射
func getHTTPStatus(code ErrorCode) int {
    switch code {
    case ErrCodeFileNotFound:
        return http.StatusNotFound
    // ...
    }
}

// 3. 创建预定义错误（可选）
var ErrFileNotFound = New(ErrCodeFileNotFound, "文件不存在")
```

## 测试

### 单元测试示例
```go
func TestErrorCreation(t *testing.T) {
    err := errors.New(errors.ErrCodeNotFound, "资源不存在")
    
    assert.Equal(t, errors.ErrCodeNotFound, err.Code)
    assert.Equal(t, "资源不存在", err.Message)
    assert.Equal(t, http.StatusNotFound, err.HTTPStatus)
}

func TestErrorWrapping(t *testing.T) {
    originalErr := fmt.Errorf("原始错误")
    wrappedErr := errors.Wrap(originalErr, errors.ErrCodeInternal, "包装错误")
    
    assert.Equal(t, errors.ErrCodeInternal, wrappedErr.Code)
    assert.Equal(t, originalErr, wrappedErr.Cause)
}
```

## 故障排除

### 常见问题

1. **错误码未映射到正确的HTTP状态码**
   - 检查 `getHTTPStatus` 函数
   - 确保错误码常量正确

2. **错误日志未记录**
   - 检查日志配置
   - 确保错误处理器正确初始化

3. **中间件未生效**
   - 检查中间件顺序
   - 确保错误恢复中间件在最外层

### 调试技巧

1. **检查错误类型**
```go
if appErr := errors.GetAppError(err); appErr != nil {
    log.Printf("错误码: %s, 消息: %s", appErr.Code, appErr.Message)
}
```

2. **查看错误链**
```go
for err != nil {
    log.Printf("错误: %v", err)
    err = errors.Unwrap(err)
}
```

3. **验证HTTP状态码**
```go
appErr := errors.GetOrCreateAppError(err)
log.Printf("HTTP状态码: %d", appErr.HTTPStatus)
```

