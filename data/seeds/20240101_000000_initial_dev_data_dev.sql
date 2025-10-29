-- 开发环境种子数据
-- 创建时间: 2024-01-01
-- 描述: 开发环境的基础用户数据

-- 插入开发环境用户数据
INSERT INTO users (username, email, password, first_name, last_name, is_active) VALUES
('admin', 'admin@example.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'Admin', 'User', true),
('developer', 'dev@example.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'Developer', 'User', true),
('tester', 'test@example.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'Test', 'User', true)
ON CONFLICT (username) DO NOTHING;

-- 插入开发环境的刷新令牌（用于测试）
INSERT INTO refresh_tokens (user_id, token, expires_at) VALUES
(1, 'dev_refresh_token_1', NOW() + INTERVAL '7 days'),
(2, 'dev_refresh_token_2', NOW() + INTERVAL '7 days')
ON CONFLICT (token) DO NOTHING;

-- 插入一些登录尝试记录（用于测试）
INSERT INTO login_attempts (user_id, ip_address, user_agent, success) VALUES
(1, '127.0.0.1', 'Mozilla/5.0 (Development Browser)', true),
(1, '127.0.0.1', 'Mozilla/5.0 (Development Browser)', true),
(2, '127.0.0.1', 'Mozilla/5.0 (Development Browser)', true),
(3, '127.0.0.1', 'Mozilla/5.0 (Development Browser)', false)
ON CONFLICT DO NOTHING;
