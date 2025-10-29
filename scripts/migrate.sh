#!/bin/bash

# 数据库迁移管理脚本
# 用于执行数据库迁移和回滚操作

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置
DB_HOST="localhost"
DB_PORT="5432"
DB_USER="postgres"
DB_PASSWORD="postgres123"
MIGRATIONS_DIR="data/migrations"

# 函数：打印带颜色的消息
print_message() {
    local color=$1
    local message=$2
    echo -e "${color}${message}${NC}"
}

# 函数：检查数据库连接
check_db_connection() {
    local db_name=$1
    print_message $BLUE "检查数据库连接: $db_name"
    
    if ! docker exec golang_backend_postgres psql -U $DB_USER -d $db_name -c "SELECT 1;" > /dev/null 2>&1; then
        print_message $RED "❌ 无法连接到数据库: $db_name"
        exit 1
    fi
    print_message $GREEN "✅ 数据库连接正常: $db_name"
}

# 函数：执行迁移
run_migration() {
    local db_name=$1
    local migration_file=$2
    
    print_message $BLUE "执行迁移: $migration_file -> $db_name"
    
    if docker exec -i golang_backend_postgres psql -U $DB_USER -d $db_name < "$MIGRATIONS_DIR/$migration_file"; then
        print_message $GREEN "✅ 迁移成功: $migration_file"
    else
        print_message $RED "❌ 迁移失败: $migration_file"
        exit 1
    fi
}

# 函数：显示帮助信息
show_help() {
    echo "数据库迁移管理脚本"
    echo ""
    echo "用法: $0 [命令] [选项]"
    echo ""
    echo "命令:"
    echo "  migrate [环境]    执行所有待执行的迁移"
    echo "  rollback [环境]   回滚最近的迁移"
    echo "  status [环境]     显示迁移状态"
    echo "  fix-jwt [环境]    修复JWT令牌长度问题"
    echo "  help              显示此帮助信息"
    echo ""
    echo "环境:"
    echo "  dev, development  开发环境 (golang_backend_dev)"
    echo "  test, testing     测试环境 (golang_backend_test)"
    echo "  prod, production  生产环境 (golang_backend_prod)"
    echo ""
    echo "示例:"
    echo "  $0 migrate dev"
    echo "  $0 fix-jwt dev"
    echo "  $0 status dev"
}

# 函数：获取数据库名称
get_db_name() {
    local env=$1
    case $env in
        dev|development)
            echo "golang_backend_dev"
            ;;
        test|testing)
            echo "golang_backend_test"
            ;;
        prod|production)
            echo "golang_backend_prod"
            ;;
        *)
            print_message $RED "❌ 未知环境: $env"
            show_help
            exit 1
            ;;
    esac
}

# 函数：修复JWT令牌长度问题
fix_jwt_length() {
    local env=$1
    local db_name=$(get_db_name $env)
    
    print_message $YELLOW "🔧 修复JWT令牌长度问题..."
    
    check_db_connection $db_name
    
    # 执行JWT修复迁移
    run_migration $db_name "003_fix_jwt_token_length.sql"
    
    print_message $GREEN "✅ JWT令牌长度问题修复完成"
}

# 函数：执行全面修复
run_comprehensive_fix() {
    local env=$1
    local db_name=$(get_db_name $env)
    
    print_message $YELLOW "🔧 执行全面字段修复..."
    
    check_db_connection $db_name
    
    # 执行全面修复迁移
    run_migration $db_name "004_comprehensive_field_fixes.sql"
    
    print_message $GREEN "✅ 全面字段修复完成"
}

# 函数：显示迁移状态
show_status() {
    local env=$1
    local db_name=$(get_db_name $env)
    
    print_message $BLUE "📊 数据库迁移状态: $db_name"
    
    check_db_connection $db_name
    
    echo ""
    print_message $YELLOW "表结构信息:"
    docker exec golang_backend_postgres psql -U $DB_USER -d $db_name -c "
        SELECT 
            table_name,
            column_name,
            data_type,
            character_maximum_length,
            is_nullable
        FROM information_schema.columns 
        WHERE table_schema = 'public' 
        AND table_name IN ('users', 'refresh_tokens', 'password_resets')
        ORDER BY table_name, ordinal_position;
    "
    
    echo ""
    print_message $YELLOW "索引信息:"
    docker exec golang_backend_postgres psql -U $DB_USER -d $db_name -c "
        SELECT 
            schemaname,
            tablename,
            indexname,
            indexdef
        FROM pg_indexes 
        WHERE schemaname = 'public' 
        AND tablename IN ('users', 'refresh_tokens', 'password_resets', 'login_attempts')
        ORDER BY tablename, indexname;
    "
}

# 主逻辑
case $1 in
    migrate)
        if [ -z "$2" ]; then
            print_message $RED "❌ 请指定环境"
            show_help
            exit 1
        fi
        run_comprehensive_fix $2
        ;;
    rollback)
        if [ -z "$2" ]; then
            print_message $RED "❌ 请指定环境"
            show_help
            exit 1
        fi
        local env=$2
        local db_name=$(get_db_name $env)
        check_db_connection $db_name
        run_migration $db_name "005_rollback_field_fixes.sql"
        ;;
    status)
        if [ -z "$2" ]; then
            print_message $RED "❌ 请指定环境"
            show_help
            exit 1
        fi
        show_status $2
        ;;
    fix-jwt)
        if [ -z "$2" ]; then
            print_message $RED "❌ 请指定环境"
            show_help
            exit 1
        fi
        fix_jwt_length $2
        ;;
    help|--help|-h)
        show_help
        ;;
    *)
        print_message $RED "❌ 未知命令: $1"
        show_help
        exit 1
        ;;
esac