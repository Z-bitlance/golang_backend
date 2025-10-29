-- 回滚脚本：撤销字段长度修复
-- 注意：只有在确认没有数据超过255字符时才能执行此回滚

-- 1. 删除添加的约束
ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_email_format;
ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_username_length;
ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_password_not_empty;

-- 2. 删除添加的索引
DROP INDEX IF EXISTS idx_users_is_active;
DROP INDEX IF EXISTS idx_users_created_at;
DROP INDEX IF EXISTS idx_users_updated_at;

-- 3. 回滚字段长度（谨慎操作）
-- 注意：如果存在超过255字符的数据，此操作会失败
-- ALTER TABLE refresh_tokens ALTER COLUMN token TYPE VARCHAR(255);
-- ALTER TABLE password_resets ALTER COLUMN token TYPE VARCHAR(255);
-- ALTER TABLE users ALTER COLUMN avatar TYPE VARCHAR(255);

-- 4. 删除字段注释
COMMENT ON COLUMN refresh_tokens.token IS NULL;
COMMENT ON COLUMN password_resets.token IS NULL;
COMMENT ON COLUMN users.avatar IS NULL;


