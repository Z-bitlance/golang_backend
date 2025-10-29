#!/bin/bash

# 数据库管理脚本测试
# 用于验证数据库管理工具是否正常工作

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 测试配置
TEST_DB_NAME="golang_backend_test"
TEST_DB_HOST="${DB_HOST:-localhost}"
TEST_DB_PORT="${DB_PORT:-5432}"
TEST_DB_USER="${DB_USER:-postgres}"
TEST_DB_PASSWORD="${DB_PASSWORD:-password}"
TEST_DB_SSLMODE="${DB_SSLMODE:-disable}"

# 临时设置测试数据库
export DB_NAME="$TEST_DB_NAME"

echo -e "${BLUE}🧪 数据库管理脚本测试${NC}"
echo ""

# 测试函数
test_command() {
    local command="$1"
    local description="$2"
    
    echo -e "${YELLOW}测试: $description${NC}"
    echo -e "命令: $command"
    
    if eval "$command"; then
        echo -e "${GREEN}✅ 测试通过${NC}"
    else
        echo -e "${RED}❌ 测试失败${NC}"
        return 1
    fi
    echo ""
}

# 清理函数
cleanup() {
    echo -e "${BLUE}🧹 清理测试环境...${NC}"
    
    # 删除测试数据库
    if psql "postgres://$TEST_DB_USER:$TEST_DB_PASSWORD@$TEST_DB_HOST:$TEST_DB_PORT?sslmode=$TEST_DB_SSLMODE" -c "DROP DATABASE IF EXISTS $TEST_DB_NAME;" &> /dev/null; then
        echo -e "${GREEN}✅ 测试数据库已删除${NC}"
    else
        echo -e "${YELLOW}⚠️  无法删除测试数据库${NC}"
    fi
    
    # 清理测试文件
    rm -f data/migrations/test_*.sql
    rm -f data/seeds/test_*.sql
}

# 设置清理陷阱
trap cleanup EXIT

echo -e "${BLUE}🔍 开始测试数据库管理脚本...${NC}"
echo ""

# 测试1: 检查脚本是否存在
test_command "[ -f scripts/db.sh ]" "检查db.sh脚本存在"
test_command "[ -f scripts/migrate.sh ]" "检查migrate.sh脚本存在"
test_command "[ -f scripts/seed.sh ]" "检查seed.sh脚本存在"

# 测试2: 检查脚本权限
test_command "[ -x scripts/db.sh ]" "检查db.sh脚本权限"
test_command "[ -x scripts/migrate.sh ]" "检查migrate.sh脚本权限"
test_command "[ -x scripts/seed.sh ]" "检查seed.sh脚本权限"

# 测试3: 检查帮助命令
test_command "./scripts/db.sh --help > /dev/null" "测试db.sh帮助命令"
test_command "./scripts/migrate.sh --help > /dev/null" "测试migrate.sh帮助命令"
test_command "./scripts/seed.sh --help > /dev/null" "测试seed.sh帮助命令"

# 测试4: 检查依赖
test_command "command -v psql > /dev/null" "检查psql命令"
test_command "command -v pg_dump > /dev/null" "检查pg_dump命令"

# 测试5: 检查数据库连接
test_command "psql \"postgres://$TEST_DB_USER:$TEST_DB_PASSWORD@$TEST_DB_HOST:$TEST_DB_PORT?sslmode=$TEST_DB_SSLMODE\" -c \"SELECT 1;\" > /dev/null" "检查数据库连接"

# 测试6: 测试数据库创建和删除
test_command "./scripts/db.sh create-db" "测试数据库创建"
test_command "./scripts/db.sh drop-db --force" "测试数据库删除"

# 测试7: 测试完整流程
test_command "./scripts/db.sh setup" "测试完整数据库设置"

# 测试8: 测试迁移功能
test_command "./scripts/migrate.sh migrate-status" "测试迁移状态查询"

# 测试9: 测试种子数据功能
test_command "./scripts/seed.sh seed-status" "测试种子数据状态查询"

# 测试10: 测试备份功能
test_command "./scripts/db.sh backup --force" "测试数据库备份"

# 测试11: 测试状态查询
test_command "./scripts/db.sh status" "测试数据库状态查询"

# 测试12: 测试版本查询
test_command "./scripts/db.sh version" "测试版本信息查询"

echo -e "${GREEN}🎉 所有测试通过！${NC}"
echo ""
echo -e "${BLUE}📋 测试总结:${NC}"
echo -e "  ✅ 脚本文件检查"
echo -e "  ✅ 脚本权限检查"
echo -e "  ✅ 帮助命令检查"
echo -e "  ✅ 依赖检查"
echo -e "  ✅ 数据库连接检查"
echo -e "  ✅ 数据库创建/删除"
echo -e "  ✅ 完整设置流程"
echo -e "  ✅ 迁移功能"
echo -e "  ✅ 种子数据功能"
echo -e "  ✅ 备份功能"
echo -e "  ✅ 状态查询"
echo -e "  ✅ 版本查询"
echo ""
echo -e "${GREEN}数据库管理工具已准备就绪！${NC}"
