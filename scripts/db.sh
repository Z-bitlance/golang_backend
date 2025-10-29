#!/bin/bash

# 数据库版本管理脚本
# 用于管理数据库的完整生命周期：创建、迁移、种子数据、备份等

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
NC='\033[0m' # No Color

# 配置变量
MIGRATIONS_DIR="data/migrations"
SEEDS_DIR="data/seeds"
BACKUPS_DIR="data/backups"
DOCKER_COMPOSE_FILE="docker-compose.yml"
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_NAME="${DB_NAME:-golang_backend}"
DB_USER="${DB_USER:-postgres}"
DB_PASSWORD="${DB_PASSWORD:-postgres123}"
DB_SSLMODE="${DB_SSLMODE:-disable}"
DOCKER_CONTAINER="${DOCKER_CONTAINER:-golang_backend_postgres}"

# 数据库连接字符串
DB_URL="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=${DB_SSLMODE}"
DB_URL_WITHOUT_DB="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}?sslmode=${DB_SSLMODE}"

# 显示帮助信息
show_help() {
    echo -e "${BLUE}数据库版本管理脚本${NC}"
    echo ""
    echo "用法: $0 [命令] [选项]"
    echo ""
    echo "命令:"
    echo "  setup           初始化数据库环境"
    echo "  create-db        创建数据库"
    echo "  drop-db          删除数据库"
    echo "  migrate          执行数据库迁移"
    echo "  seed             执行种子数据"
    echo "  fresh            重新创建数据库并执行迁移和种子数据"
    echo "  backup           备份数据库"
    echo "  restore          恢复数据库"
    echo "  status           显示数据库状态"
    echo "  version          显示数据库版本信息"
    echo "  clean            清理备份文件"
    echo ""
    echo "选项:"
    echo "  -h, --help       显示此帮助信息"
    echo "  -v, --verbose    显示详细输出"
    echo "  -f, --force      强制执行（跳过确认）"
    echo "  -e, --env        指定环境 (dev/test/prod)"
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
    echo "  $0 setup"
    echo "  $0 fresh --env dev"
    echo "  $0 backup --force"
    echo "  $0 status"
}

# 检查Docker容器状态
check_docker_container() {
    if ! docker ps --format "table {{.Names}}" | grep -q "^${DOCKER_CONTAINER}$"; then
        echo -e "${RED}❌ Docker容器 $DOCKER_CONTAINER 未运行${NC}"
        echo -e "${YELLOW}请先启动Docker容器: docker-compose up -d postgres${NC}"
        exit 1
    fi
}

# 检查依赖
check_dependencies() {
    echo -e "${BLUE}🔍 检查依赖...${NC}"
    
    # 检查docker命令是否安装
    if ! command -v docker &> /dev/null; then
        echo -e "${RED}❌ docker命令未找到，请安装Docker${NC}"
        exit 1
    fi
    
    # 检查docker-compose命令是否安装
    if ! command -v docker-compose &> /dev/null; then
        echo -e "${RED}❌ docker-compose命令未找到，请安装Docker Compose${NC}"
        exit 1
    fi
    
    # 检查Docker容器是否运行
    check_docker_container
    
    # 检查数据库连接
    if ! docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -c "SELECT 1;" &> /dev/null; then
        echo -e "${RED}❌ 无法连接到PostgreSQL数据库${NC}"
        echo -e "${YELLOW}请检查Docker容器状态和数据库配置${NC}"
        exit 1
    fi
    
    echo -e "${GREEN}✅ 依赖检查通过${NC}"
}

# 创建必要的目录
create_directories() {
    echo -e "${BLUE}📁 创建必要的目录...${NC}"
    
    mkdir -p "$MIGRATIONS_DIR"
    mkdir -p "$SEEDS_DIR"
    mkdir -p "$BACKUPS_DIR"
    
    echo -e "${GREEN}✅ 目录创建完成${NC}"
}

# 检查数据库是否存在
database_exists() {
    docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -t -c "SELECT 1 FROM pg_database WHERE datname = '$DB_NAME';" 2>/dev/null | grep -q 1
}

# 创建数据库
create_database() {
    echo -e "${BLUE}🗄️  创建数据库...${NC}"
    
    check_dependencies
    
    if database_exists; then
        echo -e "${YELLOW}⚠️  数据库 $DB_NAME 已存在${NC}"
        return
    fi
    
    docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -c "CREATE DATABASE $DB_NAME;"
    echo -e "${GREEN}✅ 数据库 $DB_NAME 创建成功${NC}"
}

# 删除数据库
drop_database() {
    local force="$1"
    
    echo -e "${RED}⚠️  警告: 这将删除数据库 $DB_NAME！${NC}"
    
    if [ "$force" != "true" ]; then
        read -p "确定要继续吗？(y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            echo -e "${YELLOW}操作已取消${NC}"
            return
        fi
    fi
    
    echo -e "${BLUE}🗑️  删除数据库...${NC}"
    
    check_dependencies
    
    if ! database_exists; then
        echo -e "${YELLOW}⚠️  数据库 $DB_NAME 不存在${NC}"
        return
    fi
    
    # 断开所有连接
    docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -c "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = '$DB_NAME' AND pid <> pg_backend_pid();"
    
    # 删除数据库
    docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -c "DROP DATABASE IF EXISTS $DB_NAME;"
    
    echo -e "${GREEN}✅ 数据库 $DB_NAME 删除成功${NC}"
}

# 执行迁移
run_migrations() {
    echo -e "${BLUE}⬆️  执行数据库迁移...${NC}"
    
    if ! database_exists; then
        echo -e "${RED}❌ 数据库 $DB_NAME 不存在，请先创建数据库${NC}"
        exit 1
    fi
    
    # 调用迁移脚本
    ./scripts/migrate.sh migrate-up
}

# 执行种子数据
run_seeds() {
    local environment="$1"
    
    echo -e "${BLUE}🌱 执行种子数据...${NC}"
    
    if ! database_exists; then
        echo -e "${RED}❌ 数据库 $DB_NAME 不存在，请先创建数据库${NC}"
        exit 1
    fi
    
    # 调用种子数据脚本
    if [ -n "$environment" ]; then
        ./scripts/seed.sh seed-run-"$environment"
    else
        ./scripts/seed.sh seed-run
    fi
}

# 重新创建数据库
fresh_database() {
    local environment="$1"
    local force="$2"
    
    echo -e "${BLUE}🔄 重新创建数据库...${NC}"
    
    drop_database "$force"
    create_database
    run_migrations
    run_seeds "$environment"
    
    echo -e "${GREEN}🎉 数据库重新创建完成！${NC}"
}

# 备份数据库
backup_database() {
    local force="$1"
    
    echo -e "${BLUE}💾 备份数据库...${NC}"
    
    check_dependencies
    
    if ! database_exists; then
        echo -e "${RED}❌ 数据库 $DB_NAME 不存在${NC}"
        exit 1
    fi
    
    # 生成备份文件名
    local timestamp=$(date +"%Y%m%d_%H%M%S")
    local backup_file="$BACKUPS_DIR/${DB_NAME}_backup_${timestamp}.sql"
    
    echo -e "${YELLOW}📝 备份文件: $backup_file${NC}"
    
    # 执行备份
    if docker exec "$DOCKER_CONTAINER" pg_dump -U "$DB_USER" "$DB_NAME" > "$backup_file"; then
        echo -e "${GREEN}✅ 数据库备份成功${NC}"
        echo -e "${BLUE}📊 备份文件大小: $(du -h "$backup_file" | cut -f1)${NC}"
    else
        echo -e "${RED}❌ 数据库备份失败${NC}"
        exit 1
    fi
}

# 恢复数据库
restore_database() {
    local backup_file="$1"
    local force="$2"
    
    echo -e "${BLUE}📥 恢复数据库...${NC}"
    
    if [ -z "$backup_file" ]; then
        echo -e "${RED}❌ 请指定备份文件${NC}"
        echo "用法: $0 restore <备份文件路径>"
        exit 1
    fi
    
    if [ ! -f "$backup_file" ]; then
        echo -e "${RED}❌ 备份文件不存在: $backup_file${NC}"
        exit 1
    fi
    
    echo -e "${RED}⚠️  警告: 这将覆盖当前数据库！${NC}"
    
    if [ "$force" != "true" ]; then
        read -p "确定要继续吗？(y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            echo -e "${YELLOW}操作已取消${NC}"
            return
        fi
    fi
    
    check_dependencies
    
    # 删除现有数据库
    drop_database "true"
    
    # 创建新数据库
    create_database
    
    # 恢复数据
    if docker exec -i "$DOCKER_CONTAINER" psql -U "$DB_USER" "$DB_NAME" < "$backup_file"; then
        echo -e "${GREEN}✅ 数据库恢复成功${NC}"
    else
        echo -e "${RED}❌ 数据库恢复失败${NC}"
        exit 1
    fi
}

# 显示数据库状态
show_status() {
    echo -e "${BLUE}📊 数据库状态${NC}"
    echo ""
    
    check_dependencies
    
    # 数据库存在性
    if database_exists; then
        echo -e "${GREEN}✅ 数据库 $DB_NAME 存在${NC}"
    else
        echo -e "${RED}❌ 数据库 $DB_NAME 不存在${NC}"
        return
    fi
    
    echo ""
    
    # 连接信息
    echo -e "${YELLOW}连接信息:${NC}"
    echo -e "   主机: $DB_HOST"
    echo -e "   端口: $DB_PORT"
    echo -e "   数据库: $DB_NAME"
    echo -e "   用户: $DB_USER"
    echo -e "   SSL模式: $DB_SSLMODE"
    
    echo ""
    
    # 表信息
    echo -e "${YELLOW}表信息:${NC}"
    local table_count=$(docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public';" 2>/dev/null | tr -d ' ')
    echo -e "   表数量: $table_count"
    
    if [ "$table_count" -gt 0 ]; then
        echo -e "   表列表:"
        docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT table_name FROM information_schema.tables WHERE table_schema = 'public' ORDER BY table_name;" 2>/dev/null | while read -r table; do
            if [ -n "$table" ]; then
                echo -e "     - $table"
            fi
        done
    fi
    
    echo ""
    
    # 迁移状态
    echo -e "${YELLOW}迁移状态:${NC}"
    ./scripts/migrate.sh migrate-status
    
    echo ""
    
    # 种子数据状态
    echo -e "${YELLOW}种子数据状态:${NC}"
    ./scripts/seed.sh seed-status
}

# 显示版本信息
show_version() {
    echo -e "${BLUE}📋 版本信息${NC}"
    echo ""
    
    # PostgreSQL版本
    echo -e "${YELLOW}PostgreSQL版本:${NC}"
    docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -c "SELECT version();" 2>/dev/null || echo "无法获取版本信息"
    
    echo ""
    
    # 数据库大小
    if database_exists; then
        echo -e "${YELLOW}数据库大小:${NC}"
        docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -c "SELECT pg_size_pretty(pg_database_size('$DB_NAME'));" 2>/dev/null || echo "无法获取大小信息"
    fi
    
    echo ""
    
    # 迁移文件数量
    echo -e "${YELLOW}迁移文件:${NC}"
    local migration_count=$(find "$MIGRATIONS_DIR" -name "*.sql" | wc -l)
    echo -e "   迁移文件数量: $migration_count"
    
    # 种子数据文件数量
    echo -e "${YELLOW}种子数据文件:${NC}"
    local seed_count=$(find "$SEEDS_DIR" -name "*.sql" | wc -l)
    echo -e "   种子数据文件数量: $seed_count"
    
    # 备份文件数量
    echo -e "${YELLOW}备份文件:${NC}"
    local backup_count=$(find "$BACKUPS_DIR" -name "*.sql" | wc -l)
    echo -e "   备份文件数量: $backup_count"
}

# 清理备份文件
clean_backups() {
    local days="${1:-30}"
    local force="$2"
    
    echo -e "${BLUE}🧹 清理备份文件...${NC}"
    
    # 查找超过指定天数的备份文件
    local old_backups=$(find "$BACKUPS_DIR" -name "*.sql" -mtime +$days 2>/dev/null || true)
    
    if [ -z "$old_backups" ]; then
        echo -e "${GREEN}✅ 没有需要清理的备份文件${NC}"
        return
    fi
    
    echo -e "${YELLOW}📝 将删除以下备份文件 (超过 $days 天):${NC}"
    echo "$old_backups" | while read -r file; do
        if [ -n "$file" ]; then
            echo -e "   - $file"
        fi
    done
    
    if [ "$force" != "true" ]; then
        read -p "确定要删除这些文件吗？(y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            echo -e "${YELLOW}操作已取消${NC}"
            return
        fi
    fi
    
    # 删除文件
    echo "$old_backups" | while read -r file; do
        if [ -n "$file" ] && [ -f "$file" ]; then
            rm "$file"
            echo -e "${GREEN}✅ 已删除: $file${NC}"
        fi
    done
    
    echo -e "${GREEN}🎉 备份文件清理完成！${NC}"
}

# 初始化数据库环境
setup_database() {
    echo -e "${BLUE}🚀 初始化数据库环境...${NC}"
    
    create_directories
    create_database
    run_migrations
    run_seeds "dev"
    
    echo -e "${GREEN}🎉 数据库环境初始化完成！${NC}"
}

# 主函数
main() {
    local force="false"
    local environment=""
    
    # 解析参数
    while [[ $# -gt 0 ]]; do
        case $1 in
            -f|--force)
                force="true"
                shift
                ;;
            -e|--env)
                environment="$2"
                shift 2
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
        setup)
            setup_database
            ;;
        create-db)
            create_database
            ;;
        drop-db)
            drop_database "$force"
            ;;
        migrate)
            run_migrations
            ;;
        seed)
            run_seeds "$environment"
            ;;
        fresh)
            fresh_database "$environment" "$force"
            ;;
        backup)
            backup_database "$force"
            ;;
        restore)
            restore_database "$2" "$force"
            ;;
        status)
            show_status
            ;;
        version)
            show_version
            ;;
        clean)
            clean_backups "$2" "$force"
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
