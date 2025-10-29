-- 测试环境种子数据
-- 创建时间: 2024-01-01
-- 描述: 测试环境的基础用户数据

-- 插入测试环境用户数据
INSERT INTO users (username, email, password, first_name, last_name, is_active) VALUES
('testadmin', 'testadmin@example.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'Test', 'Admin', true),
('testuser1', 'testuser1@example.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'Test', 'User1', true),
('testuser2', 'testuser2@example.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'Test', 'User2', true),
('inactiveuser', 'inactive@example.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'Inactive', 'User', false)
ON CONFLICT (username) DO NOTHING;

-- 插入测试环境的刷新令牌
INSERT INTO refresh_tokens (user_id, token, expires_at) VALUES
(1, 'test_refresh_token_1', NOW() + INTERVAL '1 day'),
(2, 'test_refresh_token_2', NOW() + INTERVAL '1 day')
ON CONFLICT (token) DO NOTHING;

-- 插入一些登录尝试记录（用于测试安全功能）
INSERT INTO login_attempts (user_id, ip_address, user_agent, success) VALUES
(1, '192.168.1.100', 'Mozilla/5.0 (Test Browser)', true),
(1, '192.168.1.100', 'Mozilla/5.0 (Test Browser)', true),
(2, '192.168.1.101', 'Mozilla/5.0 (Test Browser)', true),
(2, '192.168.1.101', 'Mozilla/5.0 (Test Browser)', false),
(2, '192.168.1.101', 'Mozilla/5.0 (Test Browser)', false),
(2, '192.168.1.101', 'Mozilla/5.0 (Test Browser)', false),
(3, '192.168.1.102', 'Mozilla/5.0 (Test Browser)', true)
ON CONFLICT DO NOTHING;
