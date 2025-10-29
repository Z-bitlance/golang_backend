# Docker数据库管理指南

本指南专门针对使用Docker配置的数据库环境，提供简化的数据库管理命令。

## 快速开始

### 1. 启动Docker数据库服务
```bash
# 启动PostgreSQL服务
make docker-start

# 或者直接使用脚本
./scripts/docker-db.sh start
```

### 2. 执行数据库迁移
```bash
# 执行所有迁移
make migrate-up

# 查看迁移状态
make migrate-status
```

### 3. 执行种子数据
```bash
# 执行开发环境种子数据
make seed-dev

# 执行测试环境种子数据
make seed-test

# 执行生产环境种子数据
make seed-prod
```

### 4. 一键设置开发环境
```bash
# 启动服务 + 执行迁移 + 插入种子数据
make dev-setup
```

## Docker服务管理

### 启动和停止服务
```bash
# 启动Docker数据库服务
make docker-start

# 停止Docker数据库服务
make docker-stop

# 重启Docker数据库服务
make docker-restart

# 查看服务状态
make docker-status

# 查看服务日志
make docker-logs
```

### 进入数据库Shell
```bash
# 进入PostgreSQL命令行
make docker-shell

# 或者
./scripts/docker-db.sh shell
```

## 数据库管理

### 迁移管理
```bash
# 执行所有待执行的迁移
make migrate-up

# 回滚最后一个迁移
make migrate-down

# 查看迁移状态
make migrate-status
```

### 种子数据管理
```bash
# 执行开发环境种子数据
make seed-dev

# 执行测试环境种子数据
make seed-test

# 执行生产环境种子数据
make seed-prod
```

### 备份和恢复
```bash
# 备份数据库
make backup

# 恢复数据库（需要指定备份文件）
make restore BACKUP_FILE=data/backups/golang_backend_backup_20240101_120000.sql

# 重置数据库（删除所有数据）
make reset
```

## 环境配置

### Docker配置
根据您的`docker-compose.yml`文件，默认配置如下：

```yaml
services:
  postgres:
    image: postgres:15-alpine
    container_name: golang_backend_postgres
    environment:
      POSTGRES_DB: golang_backend
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres123
    ports:
      - "5432:5432"
```

### 环境变量
您可以通过环境变量自定义配置：

```bash
export DOCKER_CONTAINER=golang_backend_postgres
export DB_NAME=golang_backend
export DB_USER=postgres
export DB_PASSWORD=postgres123
```

## 常用工作流程

### 开发环境设置
```bash
# 1. 启动Docker服务
make docker-start

# 2. 执行迁移
make migrate-up

# 3. 插入开发数据
make seed-dev

# 4. 验证设置
make docker-status
```

### 测试环境设置
```bash
# 1. 启动服务
make docker-start

# 2. 执行迁移
make migrate-up

# 3. 插入测试数据
make seed-test
```

### 生产环境部署
```bash
# 1. 启动服务
make docker-start

# 2. 执行迁移
make migrate-up

# 3. 插入生产数据
make seed-prod

# 4. 备份数据库
make backup
```

### 数据库重置
```bash
# 重置数据库并重新设置
make dev-reset
```

## 故障排除

### 常见问题

1. **Docker容器未运行**
   ```bash
   # 检查容器状态
   make docker-status
   
   # 启动容器
   make docker-start
   ```

2. **数据库连接失败**
   ```bash
   # 检查容器日志
   make docker-logs
   
   # 重启服务
   make docker-restart
   ```

3. **迁移执行失败**
   ```bash
   # 查看迁移状态
   make migrate-status
   
   # 回滚迁移
   make migrate-down
   ```

4. **种子数据冲突**
   ```bash
   # 重置数据库
   make reset
   
   # 重新执行迁移和种子数据
   make migrate-up
   make seed-dev
   ```

### 调试技巧

1. **进入数据库Shell**
   ```bash
   make docker-shell
   ```

2. **查看服务日志**
   ```bash
   make docker-logs
   ```

3. **检查容器状态**
   ```bash
   make docker-status
   ```

## 高级用法

### 自定义Docker配置
如果您修改了`docker-compose.yml`文件，请相应更新环境变量：

```bash
# 如果容器名称改变
export DOCKER_CONTAINER=your_custom_postgres

# 如果数据库配置改变
export DB_NAME=your_database_name
export DB_USER=your_username
export DB_PASSWORD=your_password
```

### 批量操作
```bash
# 完整的开发环境重置
make docker-stop
make docker-start
make migrate-up
make seed-dev

# 或者使用快捷命令
make dev-reset
```

### 备份策略
```bash
# 定期备份
make backup

# 备份文件位置
ls -la data/backups/
```

## 与原有脚本的区别

| 功能 | 原脚本 | Docker脚本 |
|------|--------|------------|
| 数据库连接 | 直接连接 | 通过Docker容器 |
| 依赖检查 | 检查psql | 检查Docker |
| 服务管理 | 无 | 完整的Docker服务管理 |
| 备份恢复 | 本地文件 | Docker容器内操作 |
| 环境隔离 | 环境变量 | Docker容器隔离 |

## 最佳实践

1. **开发流程**
   - 使用`make dev-setup`初始化环境
   - 使用`make migrate-up`执行结构变更
   - 使用`make seed-dev`管理测试数据

2. **测试流程**
   - 使用`make test-setup`设置测试环境
   - 使用`make backup`备份测试数据

3. **生产流程**
   - 使用`make prod-setup`设置生产环境
   - 定期使用`make backup`备份数据

4. **维护流程**
   - 定期使用`make docker-logs`检查日志
   - 使用`make docker-status`监控服务状态
   - 定期清理备份文件

## 注意事项

1. **数据持久化**：Docker数据通过volume持久化，重启容器不会丢失数据
2. **端口冲突**：确保5432端口没有被其他服务占用
3. **权限问题**：确保Docker有足够权限访问项目目录
4. **备份安全**：定期备份重要数据，备份文件存储在`data/backups/`目录

## 支持

如果遇到问题，请：
1. 检查Docker服务状态：`make docker-status`
2. 查看服务日志：`make docker-logs`
3. 重启服务：`make docker-restart`
4. 查看迁移状态：`make migrate-status`


