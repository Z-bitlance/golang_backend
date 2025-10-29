-- 修复JWT令牌长度问题
-- JWT令牌长度通常为280-300字符，需要将VARCHAR(255)扩展为VARCHAR(500)

-- 修复刷新令牌表的token字段长度
ALTER TABLE refresh_tokens ALTER COLUMN token TYPE VARCHAR(500);

-- 修复密码重置表的token字段长度
ALTER TABLE password_resets ALTER COLUMN token TYPE VARCHAR(500);

-- 添加注释说明
COMMENT ON COLUMN refresh_tokens.token IS 'JWT刷新令牌，长度约280字符';
COMMENT ON COLUMN password_resets.token IS '密码重置令牌，长度约280字符';


