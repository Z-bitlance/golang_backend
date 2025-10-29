# Go 后端应用架构

这是一个基于Go语言的分层架构后端应用，采用标准的企业级架构模式，包含完整的用户管理和JWT认证功能。

## 项目架构

### 分层架构

```
┌─────────────────┐
│   API层         │ ← HTTP接口层，处理请求和响应
├─────────────────┤
│   Domain层      │ ← 业务领域层，实现核心业务逻辑
├─────────────────┤
│   Data层        │ ← 数据访问层，封装数据库操作
├─────────────────┤
│   Shared层      │ ← 共享层，提供通用工具和配置
└─────────────────┘
```

### 业务领域划分

- **User领域**: 用户管理相关的业务逻辑
- **Auth领域**: 认证授权相关的业务逻辑
- **Shared领域**: 跨领域的通用功能

### 项目结构

```
golang_backend/
├── cmd/
│   └── api/
│       └── main.go                    # 应用入口
├── api/                               # API层 (接口层)
│   ├── handlers/                      # HTTP处理器
│   │   ├── user_handler.go
│   │   ├── auth_handler.go
│   │   └── response.go
│   ├── middleware/                    # API中间件
│   │   ├── auth_middleware.go
│   │   ├── logger_middleware.go
│   │   └── cors_middleware.go
│   └── dto/                          # 数据传输对象
│       ├── user_dto.go
│       └── auth_dto.go
├── domain/                            # 业务领域层
│   ├── user/                          # 用户领域
│   │   ├── service/                   # 业务服务
│   │   │   └── user_service.go
│   │   ├── model/                     # 业务模型
│   │   │   └── user.go
│   │   └── repository/                # 仓储接口
│   │       └── user_repository.go
│   ├── auth/                          # 认证领域
│   │   ├── service/
│   │   │   └── auth_service.go
│   │   └── model/
│   │       └── auth.go
│   └── mapper/                        # 领域映射器
│       └── user_mapper.go
├── data/                              # 数据层
│   ├── repository/                    # 仓储实现
│   │   └── postgres/
│   │       └── user_repository_impl.go
│   ├── entity/                        # 数据库实体
│   │   └── user_entity.go
│   └── migrations/                    # 数据库迁移
│       └── 001_create_users_table.sql
├── shared/                            # 共享层
│   ├── config/                        # 配置管理
│   │   └── config.go
│   └── pkg/                          # 工具包
│       ├── jwt/
│       │   └── jwt.go
│       ├── redis/
│       │   └── redis.go
│       ├── database/
│       │   └── postgres.go
│       └── validator/
│           └── validator.go
├── docker-compose.yml
├── .env.example
├── .env
├── go.mod
└── README.md
```

## 技术栈

- **语言**: Go 1.21
- **Web框架**: Gorilla Mux
- **ORM**: GORM
- **数据库**: PostgreSQL 15
- **缓存**: Redis 7
- **JWT**: golang-jwt/jwt/v5
- **配置管理**: Viper + godotenv
- **日志**: Zap
- **数据验证**: go-playground/validator/v10
- **容器化**: Docker & Docker Compose

## 功能特性

### 用户管理
- 用户注册/登录
- JWT令牌认证
- 用户CRUD操作
- 密码加密存储
- 用户状态管理

### 认证系统
- JWT访问令牌和刷新令牌
- Redis存储刷新令牌
- 令牌自动刷新
- 用户登出（令牌失效）

### 中间件
- JWT认证中间件
- 请求日志中间件
- CORS跨域中间件
- 安全头中间件

### 数据层
- GORM ORM映射
- 数据库连接池
- 软删除支持
- 数据验证

## 快速开始

### 1. 环境要求

- Go 1.21+
- Docker & Docker Compose
- Git

### 2. 克隆项目

```bash
git clone <repository-url>
cd golang_backend
```

### 3. 配置环境变量

```bash
cp .env.example .env
# 根据需要修改 .env 文件中的配置
```

### 4. 启动服务

```bash
# 启动数据库和Redis
docker-compose up -d

# 安装依赖
go mod tidy

# 运行应用
go run cmd/api/main.go
```

### 5. 验证服务

```bash
# 健康检查
curl http://localhost:8081/health

# 用户注册
curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123",
    "first_name": "Test",
    "last_name": "User"
  }'
```

## API接口

### 认证接口

#### 用户注册
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "username": "testuser",
  "email": "test@example.com",
  "password": "password123",
  "first_name": "Test",
  "last_name": "User"
}
```

#### 用户登录
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "username": "testuser",
  "password": "password123"
}
```

#### 刷新令牌
```http
POST /api/v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "your_refresh_token"
}
```

#### 用户登出
```http
POST /api/v1/auth/logout
Authorization: Bearer your_access_token
```

### 用户管理接口

#### 获取用户列表
```http
GET /api/v1/users?page=1&limit=10
Authorization: Bearer your_access_token
```

#### 获取用户详情
```http
GET /api/v1/users/{id}
Authorization: Bearer your_access_token
```

#### 创建用户
```http
POST /api/v1/users
Authorization: Bearer your_access_token
Content-Type: application/json

{
  "username": "newuser",
  "email": "new@example.com",
  "password": "password123",
  "first_name": "New",
  "last_name": "User"
}
```

#### 更新用户
```http
PUT /api/v1/users/{id}
Authorization: Bearer your_access_token
Content-Type: application/json

{
  "first_name": "Updated",
  "last_name": "Name"
}
```

#### 删除用户
```http
DELETE /api/v1/users/{id}
Authorization: Bearer your_access_token
```

## 配置说明

### 环境变量

| 变量名 | 描述 | 默认值 |
|--------|------|--------|
| `DB_HOST` | 数据库主机 | localhost |
| `DB_PORT` | 数据库端口 | 5432 |
| `DB_USER` | 数据库用户名 | postgres |
| `DB_PASSWORD` | 数据库密码 | postgres123 |
| `DB_NAME` | 数据库名称 | golang_backend |
| `REDIS_HOST` | Redis主机 | localhost |
| `REDIS_PORT` | Redis端口 | 6379 |
| `JWT_SECRET` | JWT密钥 | your-super-secret-jwt-key |
| `SERVER_PORT` | 服务器端口 | 8081 |
| `LOG_LEVEL` | 日志级别 | info |

## 开发指南

### 添加新的API接口

1. 在 `api/dto/` 中定义请求和响应DTO
2. 在 `domain/{领域}/model/` 中定义业务模型
3. 在 `domain/{领域}/service/` 中实现业务逻辑
4. 在 `api/handlers/` 中实现HTTP处理器
5. 在 `cmd/api/main.go` 中注册路由

### 数据库迁移

1. 在 `data/migrations/` 目录下创建SQL文件
2. 文件名格式：`{序号}_{描述}.sql`
3. 重启Docker容器以应用迁移

### 测试

```bash
# 运行测试
go test ./...

# 运行特定包的测试
go test ./internal/service

# 运行测试并显示覆盖率
go test -cover ./...
```

## 部署

### Docker部署

```bash
# 构建镜像
docker build -t golang_backend .

# 运行容器
docker run -p 8081:8081 --env-file .env golang_backend
```

### 生产环境配置

1. 修改 `.env` 文件中的生产环境配置
2. 设置强密码和JWT密钥
3. 配置数据库连接池
4. 启用HTTPS
5. 设置日志级别为 `error`

## 故障排除

### 常见问题

1. **数据库连接失败**
   - 检查Docker容器是否运行
   - 验证数据库配置参数

2. **Redis连接失败**
   - 检查Redis容器状态
   - 验证Redis配置

3. **JWT令牌无效**
   - 检查JWT密钥配置
   - 验证令牌格式

4. **CORS错误**
   - 检查CORS中间件配置
   - 验证请求头设置

## 贡献指南

1. Fork项目
2. 创建功能分支
3. 提交更改
4. 推送到分支
5. 创建Pull Request

## 许可证

MIT License