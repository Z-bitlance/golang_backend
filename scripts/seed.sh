#!/bin/bash

# 数据库种子数据管理脚本
# 用于管理数据库的初始数据和测试数据

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置变量
SEEDS_DIR="data/seeds"
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_NAME="${DB_NAME:-golang_backend}"
DB_USER="${DB_USER:-postgres}"
DB_PASSWORD="${DB_PASSWORD:-password}"
DB_SSLMODE="${DB_SSLMODE:-disable}"

# 数据库连接字符串
DB_URL="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=${DB_SSLMODE}"

# 显示帮助信息
show_help() {
    echo -e "${BLUE}数据库种子数据管理脚本${NC}"
    echo ""
    echo "用法: $0 [命令] [选项]"
    echo ""
    echo "命令:"
    echo "  seed-run        执行所有种子数据"
    echo "  seed-run-dev     执行开发环境种子数据"
    echo "  seed-run-test    执行测试环境种子数据"
    echo "  seed-run-prod    执行生产环境种子数据"
    echo "  seed-clear       清空所有种子数据"
    echo "  seed-status      显示种子数据状态"
    echo "  seed-create      创建新的种子数据文件"
    echo ""
    echo "选项:"
    echo "  -h, --help       显示此帮助信息"
    echo "  -v, --verbose    显示详细输出"
    echo "  -f, --force      强制执行（跳过确认）"
    echo ""
    echo "环境变量:"
    echo "  DB_HOST          数据库主机 (默认: localhost)"
    echo "  DB_PORT          数据库端口 (默认: 5432)"
    echo "  DB_NAME          数据库名称 (默认: golang_backend)"
    echo "  DB_USER          数据库用户 (默认: postgres)"
    echo "  DB_PASSWORD      数据库密码 (默认: password)"
    echo "  DB_SSLMODE       SSL模式 (默认: disable)"
    echo ""
    echo "示例:"
    echo "  $0 seed-run"
    echo "  $0 seed-run-dev"
    echo "  $0 seed-create initial_users"
    echo "  $0 seed-clear --force"
}

# 检查依赖
check_dependencies() {
    echo -e "${BLUE}🔍 检查依赖...${NC}"
    
    # 检查psql是否安装
    if ! command -v psql &> /dev/null; then
        echo -e "${RED}❌ psql命令未找到，请安装PostgreSQL客户端${NC}"
        exit 1
    fi
    
    # 检查数据库连接
    if ! psql "$DB_URL" -c "SELECT 1;" &> /dev/null; then
        echo -e "${RED}❌ 无法连接到数据库${NC}"
        echo -e "${YELLOW}请检查数据库配置和连接信息${NC}"
        exit 1
    fi
    
    echo -e "${GREEN}✅ 依赖检查通过${NC}"
}

# 创建种子数据表
create_seeds_table() {
    echo -e "${BLUE}📋 创建种子数据表...${NC}"
    
    psql "$DB_URL" -c "
        CREATE TABLE IF NOT EXISTS seed_data (
            id SERIAL PRIMARY KEY,
            seed_name VARCHAR(255) NOT NULL UNIQUE,
            environment VARCHAR(50) NOT NULL,
            applied_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
            checksum VARCHAR(64)
        );
    " &> /dev/null
    
    echo -e "${GREEN}✅ 种子数据表创建完成${NC}"
}

# 获取已应用的种子数据
get_applied_seeds() {
    psql "$DB_URL" -t -c "SELECT seed_name FROM seed_data ORDER BY applied_at;" 2>/dev/null | tr -d ' ' | grep -v '^$' || true
}

# 获取种子数据文件
get_seed_files() {
    local environment="$1"
    if [ -z "$environment" ]; then
        find "$SEEDS_DIR" -name "*.sql" | sort
    else
        find "$SEEDS_DIR" -name "*_${environment}.sql" | sort
    fi
}

# 计算文件校验和
calculate_checksum() {
    local file="$1"
    if command -v sha256sum &> /dev/null; then
        sha256sum "$file" | cut -d' ' -f1
    elif command -v shasum &> /dev/null; then
        shasum -a 256 "$file" | cut -d' ' -f1
    else
        echo "no-checksum"
    fi
}

# 执行种子数据
run_seeds() {
    local environment="$1"
    local force="$2"
    
    echo -e "${BLUE}🌱 执行种子数据...${NC}"
    
    check_dependencies
    create_seeds_table
    
    local applied_seeds=$(get_applied_seeds)
    local seed_files=$(get_seed_files "$environment")
    
    if [ -z "$seed_files" ]; then
        echo -e "${YELLOW}⚠️  没有找到种子数据文件${NC}"
        return
    fi
    
    local new_seeds=()
    for seed_file in $seed_files; do
        local seed_name=$(basename "$seed_file" .sql)
        if ! echo "$applied_seeds" | grep -q "^$seed_name$"; then
            new_seeds+=("$seed_file")
        fi
    done
    
    if [ ${#new_seeds[@]} -eq 0 ]; then
        echo -e "${GREEN}✅ 没有待执行的种子数据${NC}"
        return
    fi
    
    echo -e "${YELLOW}📝 发现 ${#new_seeds[@]} 个待执行的种子数据:${NC}"
    for seed_file in "${new_seeds[@]}"; do
        echo -e "   - $(basename "$seed_file")"
    done
    
    if [ "$force" != "true" ]; then
        echo ""
        read -p "确定要执行这些种子数据吗？(y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            echo -e "${YELLOW}操作已取消${NC}"
            return
        fi
    fi
    
    for seed_file in "${new_seeds[@]}"; do
        local seed_name=$(basename "$seed_file" .sql)
        local seed_env=$(echo "$seed_name" | sed 's/.*_//')
        
        echo -e "${BLUE}🔄 执行种子数据: $seed_name${NC}"
        
        # 开始事务
        psql "$DB_URL" -c "BEGIN;"
        
        # 执行种子数据
        if psql "$DB_URL" -f "$seed_file"; then
            # 记录种子数据
            local checksum=$(calculate_checksum "$seed_file")
            psql "$DB_URL" -c "INSERT INTO seed_data (seed_name, environment, checksum) VALUES ('$seed_name', '$seed_env', '$checksum');"
            psql "$DB_URL" -c "COMMIT;"
            echo -e "${GREEN}✅ 种子数据 $seed_name 执行成功${NC}"
        else
            psql "$DB_URL" -c "ROLLBACK;"
            echo -e "${RED}❌ 种子数据 $seed_name 执行失败${NC}"
            exit 1
        fi
    done
    
    echo -e "${GREEN}🎉 所有种子数据执行完成！${NC}"
}

# 清空种子数据
clear_seeds() {
    local force="$1"
    
    echo -e "${RED}⚠️  警告: 这将清空所有种子数据！${NC}"
    
    if [ "$force" != "true" ]; then
        read -p "确定要继续吗？(y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            echo -e "${YELLOW}操作已取消${NC}"
            return
        fi
    fi
    
    echo -e "${BLUE}🗑️  清空种子数据...${NC}"
    
    check_dependencies
    create_seeds_table
    
    # 获取所有种子数据记录
    local applied_seeds=$(psql "$DB_URL" -t -c "SELECT seed_name FROM seed_data;" 2>/dev/null | tr -d ' ' | grep -v '^$' || true)
    
    if [ -z "$applied_seeds" ]; then
        echo -e "${YELLOW}⚠️  没有种子数据需要清空${NC}"
        return
    fi
    
    echo -e "${YELLOW}📝 将清空以下种子数据:${NC}"
    for seed in $applied_seeds; do
        echo -e "   - $seed"
    done
    
    # 清空种子数据表
    psql "$DB_URL" -c "TRUNCATE TABLE seed_data RESTART IDENTITY CASCADE;"
    
    echo -e "${GREEN}✅ 种子数据清空完成${NC}"
}

# 显示种子数据状态
show_seed_status() {
    echo -e "${BLUE}📊 种子数据状态${NC}"
    echo ""
    
    check_dependencies
    create_seeds_table
    
    local applied_seeds=$(get_applied_seeds)
    local all_seeds=$(find "$SEEDS_DIR" -name "*.sql" | sort | sed 's/.*\///' | sed 's/\.sql$//')
    
    echo -e "${YELLOW}已应用的种子数据:${NC}"
    if [ -z "$applied_seeds" ]; then
        echo "   (无)"
    else
        for seed in $applied_seeds; do
            echo -e "   ${GREEN}✅ $seed${NC}"
        done
    fi
    
    echo ""
    echo -e "${YELLOW}所有种子数据文件:${NC}"
    for seed in $all_seeds; do
        if echo "$applied_seeds" | grep -q "^$seed$"; then
            echo -e "   ${GREEN}✅ $seed${NC}"
        else
            echo -e "   ${RED}⏳ $seed${NC}"
        fi
    done
    
    echo ""
    echo -e "${BLUE}环境分类:${NC}"
    echo -e "   ${YELLOW}开发环境:${NC} $(find "$SEEDS_DIR" -name "*_dev.sql" | wc -l) 个文件"
    echo -e "   ${YELLOW}测试环境:${NC} $(find "$SEEDS_DIR" -name "*_test.sql" | wc -l) 个文件"
    echo -e "   ${YELLOW}生产环境:${NC} $(find "$SEEDS_DIR" -name "*_prod.sql" | wc -l) 个文件"
}

# 创建种子数据文件
create_seed() {
    local seed_name="$1"
    local environment="$2"
    
    if [ -z "$seed_name" ]; then
        echo -e "${RED}❌ 请提供种子数据名称${NC}"
        echo "用法: $0 seed-create <种子数据名称> [环境]"
        exit 1
    fi
    
    if [ -z "$environment" ]; then
        environment="dev"
    fi
    
    # 生成时间戳
    local timestamp=$(date +"%Y%m%d_%H%M%S")
    local seed_file="${timestamp}_${seed_name}_${environment}.sql"
    
    echo -e "${BLUE}📝 创建种子数据文件...${NC}"
    
    # 创建种子数据文件
    cat > "$SEEDS_DIR/$seed_file" << EOF
-- 种子数据: $seed_name
-- 环境: $environment
-- 创建时间: $(date)
-- 描述: 

-- 在这里编写您的种子数据SQL

-- 示例：
-- INSERT INTO users (username, email, password, first_name, last_name, is_active) VALUES
-- ('admin', 'admin@example.com', '\$2a\$10\$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'Admin', 'User', true),
-- ('testuser', 'test@example.com', '\$2a\$10\$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'Test', 'User', true)
-- ON CONFLICT (username) DO NOTHING;

EOF
    
    echo -e "${GREEN}✅ 种子数据文件创建成功:${NC}"
    echo -e "   - $SEEDS_DIR/$seed_file"
}

# 主函数
main() {
    local force="false"
    
    # 解析参数
    while [[ $# -gt 0 ]]; do
        case $1 in
            -f|--force)
                force="true"
                shift
                ;;
            -h|--help|help)
                show_help
                exit 0
                ;;
            *)
                break
                ;;
        esac
    done
    
    case "${1:-}" in
        seed-run)
            run_seeds "" "$force"
            ;;
        seed-run-dev)
            run_seeds "dev" "$force"
            ;;
        seed-run-test)
            run_seeds "test" "$force"
            ;;
        seed-run-prod)
            run_seeds "prod" "$force"
            ;;
        seed-clear)
            clear_seeds "$force"
            ;;
        seed-status)
            show_seed_status
            ;;
        seed-create)
            create_seed "$2" "$3"
            ;;
        "")
            show_help
            ;;
        *)
            echo -e "${RED}❌ 未知命令: $1${NC}"
            echo ""
            show_help
            exit 1
            ;;
    esac
}

# 执行主函数
main "$@"
