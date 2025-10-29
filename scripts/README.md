# 数据库管理脚本

本目录包含了用于管理数据库版本、迁移和种子数据的脚本工具。

## 脚本概览

### 1. `db.sh` - 数据库版本管理脚本
主要的数据库管理脚本，提供完整的数据库生命周期管理。

### 2. `migrate.sh` - 数据库迁移管理脚本
专门用于管理数据库结构变更的脚本。

### 3. `seed.sh` - 种子数据管理脚本
专门用于管理数据库初始数据和测试数据的脚本。

## 快速开始

### 初始化数据库环境
```bash
# 初始化完整的数据库环境（创建数据库、执行迁移、插入种子数据）
./scripts/db.sh setup
```

### 开发环境
```bash
# 重新创建开发环境数据库
./scripts/db.sh fresh --env dev

# 只执行迁移
./scripts/db.sh migrate

# 只执行开发环境种子数据
./scripts/db.sh seed --env dev
```

### 生产环境
```bash
# 创建生产环境数据库
./scripts/db.sh create-db

# 执行迁移
./scripts/db.sh migrate

# 执行生产环境种子数据
./scripts/db.sh seed --env prod
```

## 详细使用说明

### 数据库版本管理 (`db.sh`)

#### 基本命令
- `setup` - 初始化数据库环境
- `create-db` - 创建数据库
- `drop-db` - 删除数据库
- `migrate` - 执行数据库迁移
- `seed` - 执行种子数据
- `fresh` - 重新创建数据库并执行迁移和种子数据
- `backup` - 备份数据库
- `restore` - 恢复数据库
- `status` - 显示数据库状态
- `version` - 显示数据库版本信息
- `clean` - 清理备份文件

#### 选项
- `-f, --force` - 强制执行（跳过确认）
- `-e, --env` - 指定环境 (dev/test/prod)
- `-h, --help` - 显示帮助信息

#### 示例
```bash
# 查看帮助
./scripts/db.sh --help

# 查看数据库状态
./scripts/db.sh status

# 备份数据库
./scripts/db.sh backup

# 恢复数据库
./scripts/db.sh restore data/backups/golang_backend_backup_20240101_120000.sql

# 清理30天前的备份文件
./scripts/db.sh clean 30
```

### 数据库迁移管理 (`migrate.sh`)

#### 基本命令
- `migrate-up` - 执行所有待执行的迁移
- `migrate-down` - 回滚最后一个迁移
- `migrate-status` - 显示迁移状态
- `migrate-create` - 创建新的迁移文件
- `migrate-reset` - 重置数据库（删除所有表）
- `migrate-fresh` - 重新创建数据库并执行所有迁移

#### 示例
```bash
# 查看迁移状态
./scripts/migrate.sh migrate-status

# 执行所有待执行的迁移
./scripts/migrate.sh migrate-up

# 创建新的迁移文件
./scripts/migrate.sh migrate-create add_user_roles_table

# 回滚最后一个迁移
./scripts/migrate.sh migrate-down
```

### 种子数据管理 (`seed.sh`)

#### 基本命令
- `seed-run` - 执行所有种子数据
- `seed-run-dev` - 执行开发环境种子数据
- `seed-run-test` - 执行测试环境种子数据
- `seed-run-prod` - 执行生产环境种子数据
- `seed-clear` - 清空所有种子数据
- `seed-status` - 显示种子数据状态
- `seed-create` - 创建新的种子数据文件

#### 示例
```bash
# 查看种子数据状态
./scripts/seed.sh seed-status

# 执行开发环境种子数据
./scripts/seed.sh seed-run-dev

# 创建新的种子数据文件
./scripts/seed.sh seed-create initial_categories dev

# 清空所有种子数据
./scripts/seed.sh seed-clear
```

## 环境变量配置

可以通过环境变量来配置数据库连接信息：

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_NAME=golang_backend
export DB_USER=postgres
export DB_PASSWORD=password
export DB_SSLMODE=disable
```

## 目录结构

```
data/
├── migrations/          # 数据库迁移文件
│   ├── 001_create_users_table.sql
│   └── 002_create_auth_tables.sql
├── seeds/               # 种子数据文件
│   ├── 20240101_000000_initial_dev_data_dev.sql
│   ├── 20240101_000000_initial_test_data_test.sql
│   └── 20240101_000000_initial_prod_data_prod.sql
└── backups/             # 数据库备份文件
    └── golang_backend_backup_20240101_120000.sql
```

## 迁移文件命名规范

迁移文件应遵循以下命名规范：
- 格式：`{序号}_{描述}.sql`
- 示例：`001_create_users_table.sql`
- 回滚文件：`{序号}_{描述}_rollback.sql`

## 种子数据文件命名规范

种子数据文件应遵循以下命名规范：
- 格式：`{时间戳}_{描述}_{环境}.sql`
- 示例：`20240101_000000_initial_users_dev.sql`
- 环境：`dev`、`test`、`prod`

## 最佳实践

### 1. 迁移管理
- 每次数据库结构变更都应该创建迁移文件
- 迁移文件应该是幂等的（可以重复执行）
- 为每个迁移创建对应的回滚文件
- 在生产环境执行迁移前，先在测试环境验证

### 2. 种子数据管理
- 种子数据应该按环境分类
- 使用 `ON CONFLICT` 语句避免重复插入
- 生产环境的种子数据应该最小化
- 定期清理不需要的种子数据

### 3. 备份管理
- 定期备份数据库
- 备份文件应该包含时间戳
- 定期清理旧的备份文件
- 在生产环境部署前创建备份

### 4. 环境管理
- 使用不同的数据库名称区分环境
- 开发环境可以使用测试数据
- 测试环境应该模拟生产环境
- 生产环境应该最小化种子数据

## 故障排除

### 常见问题

1. **数据库连接失败**
   - 检查PostgreSQL服务是否运行
   - 验证连接参数是否正确
   - 检查防火墙设置

2. **迁移执行失败**
   - 检查迁移文件语法
   - 查看错误日志
   - 使用回滚功能恢复

3. **种子数据冲突**
   - 检查数据是否已存在
   - 使用 `ON CONFLICT` 处理重复数据
   - 清理冲突的种子数据

### 日志查看

脚本会输出详细的执行日志，包括：
- 执行状态（成功/失败）
- 错误信息
- 执行时间
- 影响的行数

## 安全注意事项

1. **密码安全**
   - 不要在脚本中硬编码密码
   - 使用环境变量或配置文件
   - 定期更换数据库密码

2. **权限管理**
   - 限制数据库用户权限
   - 使用最小权限原则
   - 定期审查用户权限

3. **备份安全**
   - 加密备份文件
   - 安全存储备份文件
   - 定期测试备份恢复

## 贡献指南

如果您想为这些脚本贡献代码，请遵循以下规范：

1. 保持代码简洁和可读
2. 添加适当的错误处理
3. 更新文档和注释
4. 测试所有功能
5. 遵循现有的代码风格
