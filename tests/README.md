# 测试模块

本目录包含项目的所有测试文件，包括单元测试、集成测试和测试工具。

## 目录结构

```
tests/
├── unit/                    # 单元测试
│   ├── handlers/           # HTTP处理器测试
│   │   ├── auth_handler_test.go
│   │   └── user_handler_test.go
│   ├── services/           # 业务服务测试
│   └── repositories/       # 数据仓储测试
├── integration/            # 集成测试
│   ├── auth_integration_test.go
│   └── user_integration_test.go
├── testutils/              # 测试工具
│   └── testutils.go
└── fixtures/               # 测试数据
    ├── users.json
    └── auth_tokens.json
```

## 测试类型

### 单元测试 (Unit Tests)
- **位置**: `tests/unit/`
- **目的**: 测试单个函数或方法的逻辑
- **特点**: 快速、独立、使用Mock对象
- **运行**: `make test-unit`

### 集成测试 (Integration Tests)
- **位置**: `tests/integration/`
- **目的**: 测试多个组件之间的交互
- **特点**: 使用真实的数据库和Redis连接
- **运行**: `make test-integration`

## 运行测试

### 基本命令

```bash
# 运行所有测试
make test

# 运行单元测试
make test-unit

# 运行集成测试
make test-integration

# 运行测试并生成覆盖率报告
make test-coverage

# 运行特定包的测试
make test-package PACKAGE=domain/user/service

# 运行测试并检查竞态条件
make test-race
```

### 详细命令

```bash
# 安装测试依赖
make test-deps

# 运行测试并显示详细输出
make test-verbose

# 运行基准测试
make test-bench

# 生成测试报告
make test-report

# 清理测试文件
make test-clean
```

## 测试环境配置

### 环境变量
测试使用独立的测试环境配置：

```bash
ENV=testing
DB_NAME=golang_backend_test
REDIS_DB=1
```

### 数据库设置
- 测试数据库: `golang_backend_test`
- 自动清理: 每个测试前清理数据
- 迁移: 使用现有的迁移文件

### Redis设置
- 测试数据库: DB 1
- 自动清理: 每个测试前清理缓存

## 测试工具

### TestUtils
`tests/testutils/testutils.go` 提供了以下工具函数：

- `SetupTestEnvironment()`: 设置测试环境
- `CleanupTestEnvironment()`: 清理测试环境
- `CreateTestUser()`: 创建测试用户
- `WaitForDB()`: 等待数据库连接
- `WaitForRedis()`: 等待Redis连接

### Mock对象
测试中使用了以下Mock对象：

- `MockUserRepository`: 模拟用户仓储
- `MockUserService`: 模拟用户服务
- `MockRedisClient`: 模拟Redis客户端

## 测试覆盖率

### 目标覆盖率
- 整体覆盖率: > 80%
- 核心业务逻辑: > 90%
- API处理器: > 85%

### 查看覆盖率报告
```bash
make test-coverage
# 打开 coverage.html 查看详细报告
```

## 测试最佳实践

### 1. 测试命名
```go
func TestAuthHandler_Register_Success(t *testing.T) {
    // 测试成功注册场景
}

func TestAuthHandler_Register_UsernameExists(t *testing.T) {
    // 测试用户名已存在场景
}
```

### 2. 测试结构
```go
func TestFunction(t *testing.T) {
    // Arrange - 准备测试数据
    // Act - 执行被测试的功能
    // Assert - 验证结果
}
```

### 3. Mock使用
```go
// 设置Mock期望
mockRepo.On("GetByID", mock.Anything, uint(1)).Return(user, nil)

// 验证Mock调用
mockRepo.AssertExpectations(t)
```

### 4. 测试数据
- 使用固定的测试数据
- 避免硬编码敏感信息
- 使用工厂函数创建测试对象

## 持续集成

### GitHub Actions
测试在CI/CD流水线中自动运行：

```yaml
- name: Run Tests
  run: make test

- name: Generate Coverage
  run: make test-coverage
```

### 测试报告
- 测试结果: `test-results.json`
- 覆盖率报告: `coverage.html`
- 失败测试的详细日志

## 故障排除

### 常见问题

1. **数据库连接失败**
   ```bash
   # 确保Docker容器运行
   docker-compose up -d
   ```

2. **Redis连接失败**
   ```bash
   # 检查Redis容器状态
   docker ps | grep redis
   ```

3. **测试数据冲突**
   ```bash
   # 清理测试数据
   make test-clean
   ```

4. **依赖问题**
   ```bash
   # 重新安装依赖
   make test-deps
   ```

### 调试技巧

1. **详细输出**
   ```bash
   go test -v ./tests/unit/handlers/
   ```

2. **单个测试**
   ```bash
   go test -run TestAuthHandler_Register ./tests/unit/handlers/
   ```

3. **调试模式**
   ```bash
   go test -race -v ./tests/...
   ```

## 贡献指南

### 添加新测试

1. **单元测试**: 在 `tests/unit/` 对应目录添加
2. **集成测试**: 在 `tests/integration/` 添加
3. **测试工具**: 在 `tests/testutils/` 添加

### 测试要求

- 每个新功能必须有对应的测试
- 测试覆盖率不能低于现有水平
- 所有测试必须通过CI检查
- 测试代码需要添加适当的注释

### 代码审查

- 检查测试覆盖率
- 验证Mock使用正确性
- 确保测试独立性
- 检查测试数据清理

