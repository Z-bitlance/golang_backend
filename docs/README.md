# API文档

本项目使用Swagger/OpenAPI 3.0规范生成API文档。

## 文档访问

### 在线文档
- **Swagger UI**: http://localhost:8081/swagger/
- **API文档**: http://localhost:8081/docs
- **JSON格式**: http://localhost:8081/swagger/doc.json
- **YAML格式**: http://localhost:8081/swagger/swagger.yaml

### 本地文档
- **JSON文件**: `docs/swagger.json`
- **YAML文件**: `docs/swagger.yaml`
- **Go代码**: `docs/docs.go`

## 文档生成

### 自动生成
```bash
# 使用脚本生成
./scripts/generate-docs.sh

# 或手动生成
swag init -g docs/main.go -o docs/
```

### 更新文档
当API接口发生变化时，需要重新生成文档：

1. 更新API注释
2. 运行生成脚本
3. 重启应用

## API接口

### 认证接口 (Auth)

#### 用户注册
- **URL**: `POST /api/v1/auth/register`
- **描述**: 创建新用户账户
- **请求体**: `RegisterRequestDTO`
- **响应**: `AuthResponseDTO`

#### 用户登录
- **URL**: `POST /api/v1/auth/login`
- **描述**: 用户登录获取访问令牌
- **请求体**: `LoginRequestDTO`
- **响应**: `AuthResponseDTO`

#### 刷新令牌
- **URL**: `POST /api/v1/auth/refresh`
- **描述**: 使用刷新令牌获取新的访问令牌
- **请求体**: `RefreshTokenRequestDTO`
- **响应**: `AuthResponseDTO`

#### 用户登出
- **URL**: `POST /api/v1/auth/logout`
- **描述**: 用户登出，使令牌失效
- **认证**: Bearer Token
- **响应**: `Response`

#### 获取用户信息
- **URL**: `GET /api/v1/auth/profile`
- **描述**: 获取当前用户信息
- **认证**: Bearer Token
- **响应**: `UserDTO`

### 用户管理接口 (Users)

#### 获取用户列表
- **URL**: `GET /api/v1/users`
- **描述**: 获取用户列表（分页）
- **认证**: Bearer Token
- **查询参数**: `page`, `limit`
- **响应**: `UserListDTO`

#### 获取用户详情
- **URL**: `GET /api/v1/users/{id}`
- **描述**: 获取指定用户信息
- **认证**: Bearer Token
- **路径参数**: `id` (用户ID)
- **响应**: `UserDTO`

#### 创建用户
- **URL**: `POST /api/v1/users`
- **描述**: 创建新用户（管理员权限）
- **认证**: Bearer Token
- **请求体**: `CreateUserDTO`
- **响应**: `UserDTO`

#### 更新用户
- **URL**: `PUT /api/v1/users/{id}`
- **描述**: 更新用户信息
- **认证**: Bearer Token
- **路径参数**: `id` (用户ID)
- **请求体**: `UpdateUserDTO`
- **响应**: `UserDTO`

#### 删除用户
- **URL**: `DELETE /api/v1/users/{id}`
- **描述**: 删除用户（软删除）
- **认证**: Bearer Token
- **路径参数**: `id` (用户ID)
- **响应**: `Response`

### 健康检查接口

#### 健康检查
- **URL**: `GET /health`
- **描述**: 检查服务健康状态
- **响应**: `Response`

#### Ping测试
- **URL**: `GET /ping`
- **描述**: 简单的连通性测试
- **响应**: `"pong"`

## 数据模型

### 请求DTO

#### RegisterRequestDTO
```json
{
  "username": "string",
  "email": "string",
  "password": "string",
  "first_name": "string",
  "last_name": "string"
}
```

#### LoginRequestDTO
```json
{
  "username": "string",
  "password": "string"
}
```

#### CreateUserDTO
```json
{
  "username": "string",
  "email": "string",
  "password": "string",
  "first_name": "string",
  "last_name": "string",
  "avatar": "string"
}
```

#### UpdateUserDTO
```json
{
  "username": "string",
  "email": "string",
  "first_name": "string",
  "last_name": "string",
  "avatar": "string",
  "is_active": "boolean"
}
```

### 响应DTO

#### AuthResponseDTO
```json
{
  "user": {
    "id": "number",
    "username": "string",
    "email": "string",
    "first_name": "string",
    "last_name": "string",
    "avatar": "string",
    "is_active": "boolean",
    "created_at": "string",
    "updated_at": "string"
  },
  "access_token": "string",
  "refresh_token": "string",
  "expires_in": "number"
}
```

#### UserDTO
```json
{
  "id": "number",
  "username": "string",
  "email": "string",
  "first_name": "string",
  "last_name": "string",
  "avatar": "string",
  "is_active": "boolean",
  "created_at": "string",
  "updated_at": "string"
}
```

#### Response
```json
{
  "success": "boolean",
  "message": "string",
  "data": "object"
}
```

## 认证方式

### Bearer Token认证
大部分API接口需要Bearer Token认证：

```http
Authorization: Bearer <your_access_token>
```

### 获取Token
1. 通过注册或登录接口获取`access_token`
2. 将token添加到请求头的`Authorization`字段
3. Token有效期为24小时
4. 使用`refresh_token`可以获取新的`access_token`

## 错误处理

### HTTP状态码
- `200`: 成功
- `201`: 创建成功
- `400`: 请求参数错误
- `401`: 未授权
- `404`: 资源不存在
- `409`: 资源冲突
- `500`: 服务器内部错误

### 错误响应格式
```json
{
  "success": false,
  "message": "错误描述",
  "data": null
}
```

## 开发指南

### 添加新API接口

1. **添加Swagger注释**
```go
// @Summary      接口摘要
// @Description  接口描述
// @Tags         tags
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body RequestDTO true "请求参数"
// @Success      200 {object} Response{data=ResponseDTO} "成功响应"
// @Failure      400 {object} Response "错误响应"
// @Router       /path [method]
func (h *Handler) Method(w http.ResponseWriter, r *http.Request) {
    // 实现逻辑
}
```

2. **重新生成文档**
```bash
swag init -g docs/main.go -o docs/
```

3. **重启应用**
```bash
go run cmd/api/main.go development
```

### 注释规范

- `@Summary`: 接口简要描述
- `@Description`: 接口详细描述
- `@Tags`: 接口分组标签
- `@Accept`: 接受的请求格式
- `@Produce`: 返回的响应格式
- `@Security`: 安全认证方式
- `@Param`: 请求参数说明
- `@Success`: 成功响应说明
- `@Failure`: 失败响应说明
- `@Router`: 路由路径和方法

## 工具和资源

### Swagger工具
- [Swagger Editor](https://editor.swagger.io/)
- [Swagger UI](https://swagger.io/tools/swagger-ui/)
- [OpenAPI Specification](https://swagger.io/specification/)

### 相关库
- [swaggo/swag](https://github.com/swaggo/swag): Go Swagger文档生成器
- [swaggo/http-swagger](https://github.com/swaggo/http-swagger): HTTP Swagger中间件
- [swaggo/files](https://github.com/swaggo/files): Swagger文件服务

## 故障排除

### 常见问题

1. **文档不更新**
   - 检查注释格式是否正确
   - 重新生成文档
   - 重启应用

2. **Swagger UI无法访问**
   - 检查路由配置
   - 确认端口是否正确
   - 检查防火墙设置

3. **JSON格式错误**
   - 检查DTO结构体标签
   - 验证JSON序列化
   - 查看生成的文件

### 调试技巧

1. **查看生成的JSON**
```bash
cat docs/swagger.json | jq .
```

2. **验证YAML格式**
```bash
cat docs/swagger.yaml
```

3. **检查Go代码**
```bash
go run docs/docs.go
```

