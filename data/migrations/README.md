# 数据库迁移管理

本目录包含数据库迁移脚本和管理工具，用于处理数据库结构变更和字段长度修复。

## 迁移脚本说明

### 现有迁移文件

1. **001_create_users_table.sql** - 创建用户表
2. **002_create_auth_tables.sql** - 创建认证相关表
3. **003_fix_jwt_token_length.sql** - 修复JWT令牌长度问题
4. **004_comprehensive_field_fixes.sql** - 全面字段修复
5. **005_rollback_field_fixes.sql** - 回滚脚本

### 问题修复

#### JWT令牌长度问题
- **问题**: JWT令牌长度约280字符，但数据库字段定义为VARCHAR(255)
- **影响**: 导致注册和刷新令牌功能失败
- **修复**: 将相关字段扩展为VARCHAR(500)

#### 修复的字段
- `refresh_tokens.token`: 255 → 500字符
- `password_resets.token`: 255 → 500字符  
- `users.avatar`: 255 → 500字符

## 迁移管理脚本

### 使用方法

```bash
# 查看帮助
./scripts/migrate.sh help

# 执行全面修复
./scripts/migrate.sh migrate dev

# 查看数据库状态
./scripts/migrate.sh status dev

# 修复JWT令牌长度问题
./scripts/migrate.sh fix-jwt dev

# 回滚迁移（谨慎使用）
./scripts/migrate.sh rollback dev
```

### 支持的环境

- `dev` / `development` - 开发环境 (golang_backend_dev)
- `test` / `testing` - 测试环境 (golang_backend_test)  
- `prod` / `production` - 生产环境 (golang_backend_prod)

## 数据库约束

### 新增约束

1. **邮箱格式验证**
   ```sql
   ALTER TABLE users ADD CONSTRAINT chk_email_format 
   CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$');
   ```

2. **用户名长度验证**
   ```sql
   ALTER TABLE users ADD CONSTRAINT chk_username_length 
   CHECK (char_length(username) >= 3 AND char_length(username) <= 50);
   ```

3. **密码非空验证**
   ```sql
   ALTER TABLE users ADD CONSTRAINT chk_password_not_empty 
   CHECK (char_length(password) > 0);
   ```

### 性能优化索引

- `idx_users_is_active` - 用户活跃状态索引
- `idx_users_created_at` - 创建时间索引
- `idx_users_updated_at` - 更新时间索引

## 实体定义更新

### 更新的实体字段

```go
// RefreshToken 实体
Token string `gorm:"uniqueIndex;not null;size:500" json:"token"`

// PasswordReset 实体  
Token string `gorm:"uniqueIndex;not null;size:500" json:"token"`

// User 实体
Avatar string `gorm:"size:500" json:"avatar"`
```

## 验证方法

### 1. 检查字段长度
```sql
SELECT 
    table_name,
    column_name,
    character_maximum_length
FROM information_schema.columns 
WHERE table_schema = 'public' 
AND column_name IN ('token', 'avatar')
ORDER BY table_name;
```

### 2. 测试JWT令牌
```bash
# 测试注册接口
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

### 3. 检查约束
```sql
SELECT 
    conname,
    contype,
    consrc
FROM pg_constraint 
WHERE conrelid = 'users'::regclass;
```

## 注意事项

1. **生产环境**: 在生产环境执行迁移前，请先备份数据库
2. **回滚**: 回滚脚本会删除约束和索引，但不会回滚字段长度（需要手动处理）
3. **数据完整性**: 确保现有数据符合新的约束条件
4. **测试**: 在开发环境充分测试后再应用到生产环境

## 故障排除

### 常见问题

1. **约束冲突**
   - 检查现有数据是否符合新约束
   - 清理不符合条件的数据

2. **字段长度不足**
   - 检查是否有数据超过新长度限制
   - 必要时进一步扩展字段长度

3. **索引冲突**
   - 删除重复索引
   - 检查索引命名规范

### 联系支持

如遇到问题，请检查：
1. 数据库连接是否正常
2. 迁移脚本语法是否正确
3. 现有数据是否符合新约束
4. 权限是否足够执行DDL操作


