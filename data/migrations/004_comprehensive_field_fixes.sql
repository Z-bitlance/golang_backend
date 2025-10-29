-- 数据库字段长度修复迁移脚本
-- 修复JWT令牌长度问题和其他潜在问题

-- 1. 修复刷新令牌表的token字段长度
-- JWT令牌长度通常为280-300字符，需要将VARCHAR(255)扩展为VARCHAR(500)
ALTER TABLE refresh_tokens ALTER COLUMN token TYPE VARCHAR(500);

-- 2. 修复密码重置表的token字段长度
-- 密码重置令牌也可能使用JWT格式
ALTER TABLE password_resets ALTER COLUMN token TYPE VARCHAR(500);

-- 3. 检查并优化其他字段长度
-- 确保avatar字段足够长以存储完整的URL
ALTER TABLE users ALTER COLUMN avatar TYPE VARCHAR(500);

-- 4. 添加字段注释
COMMENT ON COLUMN refresh_tokens.token IS 'JWT刷新令牌，长度约280字符，支持最长500字符';
COMMENT ON COLUMN password_resets.token IS '密码重置令牌，长度约280字符，支持最长500字符';
COMMENT ON COLUMN users.avatar IS '用户头像URL，支持最长500字符';

-- 5. 创建性能优化索引（如果不存在）
CREATE INDEX IF NOT EXISTS idx_users_is_active ON users(is_active);
CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at);
CREATE INDEX IF NOT EXISTS idx_users_updated_at ON users(updated_at);

-- 6. 添加约束检查
-- 确保邮箱格式正确
ALTER TABLE users ADD CONSTRAINT chk_email_format CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$');

-- 7. 添加数据完整性检查
-- 确保用户名不为空且长度合理
ALTER TABLE users ADD CONSTRAINT chk_username_length CHECK (char_length(username) >= 3 AND char_length(username) <= 50);

-- 8. 添加密码强度检查
-- 确保密码不为空
ALTER TABLE users ADD CONSTRAINT chk_password_not_empty CHECK (char_length(password) > 0);


