-- 生产环境种子数据
-- 创建时间: 2024-01-01
-- 描述: 生产环境的管理员用户数据

-- 插入生产环境管理员用户
INSERT INTO users (username, email, password, first_name, last_name, is_active) VALUES
('admin', 'admin@company.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'System', 'Administrator', true)
ON CONFLICT (username) DO NOTHING;

-- 注意：生产环境不插入测试数据，只保留必要的管理员账户
