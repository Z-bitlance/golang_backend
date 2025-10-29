#!/bin/bash

# Docker数据库管理脚本
# 专门用于Docker环境的数据库管理

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Docker配置
DOCKER_CONTAINER="${DOCKER_CONTAINER:-golang_backend_postgres}"
DB_NAME="${DB_NAME:-golang_backend}"
DB_USER="${DB_USER:-postgres}"
DB_PASSWORD="${DB_PASSWORD:-postgres123}"

# 显示帮助信息
show_help() {
    echo -e "${BLUE}Docker数据库管理脚本${NC}"
    echo ""
    echo "用法: $0 [命令] [选项]"
    echo ""
    echo "命令:"
    echo "  start           启动Docker数据库服务"
    echo "  stop            停止Docker数据库服务"
    echo "  restart         重启Docker数据库服务"
    echo "  status          显示Docker服务状态"
    echo "  logs            查看Docker服务日志"
    echo "  shell           进入数据库shell"
    echo "  migrate-up      执行数据库迁移"
    echo "  migrate-down    回滚数据库迁移"
    echo "  migrate-status  显示迁移状态"
    echo "  seed-dev        执行开发环境种子数据"
    echo "  seed-test       执行测试环境种子数据"
    echo "  seed-prod       执行生产环境种子数据"
    echo "  backup          备份数据库"
    echo "  restore         恢复数据库"
    echo "  reset           重置数据库"
    echo ""
    echo "选项:"
    echo "  -h, --help       显示此帮助信息"
    echo ""
    echo "环境变量:"
    echo "  DOCKER_CONTAINER Docker容器名称 (默认: golang_backend_postgres)"
    echo "  DB_NAME          数据库名称 (默认: golang_backend)"
    echo "  DB_USER          数据库用户 (默认: postgres)"
    echo "  DB_PASSWORD      数据库密码 (默认: postgres123)"
    echo ""
    echo "示例:"
    echo "  $0 start"
    echo "  $0 migrate-up"
    echo "  $0 seed-dev"
    echo "  $0 backup"
}

# 检查Docker是否安装
check_docker() {
    if ! command -v docker &> /dev/null; then
        echo -e "${RED}❌ docker命令未找到，请安装Docker${NC}"
        exit 1
    fi
    
    if ! command -v docker-compose &> /dev/null; then
        echo -e "${RED}❌ docker-compose命令未找到，请安装Docker Compose${NC}"
        exit 1
    fi
}

# 检查容器是否运行
check_container() {
    if ! docker ps --format "table {{.Names}}" | grep -q "^${DOCKER_CONTAINER}$"; then
        echo -e "${RED}❌ Docker容器 $DOCKER_CONTAINER 未运行${NC}"
        echo -e "${YELLOW}请先启动容器: $0 start${NC}"
        exit 1
    fi
}

# 启动Docker服务
start_services() {
    echo -e "${BLUE}🚀 启动Docker数据库服务...${NC}"
    
    check_docker
    
    if docker-compose up -d postgres; then
        echo -e "${GREEN}✅ Docker数据库服务启动成功${NC}"
        
        # 等待数据库就绪
        echo -e "${BLUE}⏳ 等待数据库就绪...${NC}"
        sleep 5
        
        # 检查数据库连接
        if docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -c "SELECT 1;" &> /dev/null; then
            echo -e "${GREEN}✅ 数据库连接正常${NC}"
        else
            echo -e "${YELLOW}⚠️  数据库可能还在启动中，请稍后再试${NC}"
        fi
    else
        echo -e "${RED}❌ Docker数据库服务启动失败${NC}"
        exit 1
    fi
}

# 停止Docker服务
stop_services() {
    echo -e "${BLUE}🛑 停止Docker数据库服务...${NC}"
    
    check_docker
    
    if docker-compose stop postgres; then
        echo -e "${GREEN}✅ Docker数据库服务停止成功${NC}"
    else
        echo -e "${RED}❌ Docker数据库服务停止失败${NC}"
        exit 1
    fi
}

# 重启Docker服务
restart_services() {
    echo -e "${BLUE}🔄 重启Docker数据库服务...${NC}"
    
    stop_services
    start_services
}

# 显示服务状态
show_status() {
    echo -e "${BLUE}📊 Docker服务状态${NC}"
    echo ""
    
    check_docker
    
    echo -e "${YELLOW}容器状态:${NC}"
    docker ps --filter "name=$DOCKER_CONTAINER" --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"
    
    echo ""
    echo -e "${YELLOW}服务状态:${NC}"
    docker-compose ps postgres
    
    echo ""
    echo -e "${YELLOW}数据库连接测试:${NC}"
    if docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -c "SELECT 1;" &> /dev/null; then
        echo -e "${GREEN}✅ 数据库连接正常${NC}"
    else
        echo -e "${RED}❌ 数据库连接失败${NC}"
    fi
}

# 查看日志
show_logs() {
    echo -e "${BLUE}📋 Docker服务日志${NC}"
    echo ""
    
    check_docker
    check_container
    
    docker-compose logs postgres
}

# 进入数据库shell
enter_shell() {
    echo -e "${BLUE}🐚 进入数据库shell...${NC}"
    
    check_docker
    check_container
    
    docker exec -it "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME"
}

# 执行迁移
run_migrations() {
    echo -e "${BLUE}⬆️  执行数据库迁移...${NC}"
    
    check_docker
    check_container
    
    # 创建迁移表
    docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -c "
        CREATE TABLE IF NOT EXISTS schema_migrations (
            version VARCHAR(255) PRIMARY KEY,
            applied_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
        );
    " &> /dev/null
    
    # 执行迁移文件
    local migration_files=$(find data/migrations -name "*.sql" | sort)
    
    for migration_file in $migration_files; do
        local migration_name=$(basename "$migration_file" .sql)
        
        # 检查是否已执行
        if docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT 1 FROM schema_migrations WHERE version = '$migration_name';" 2>/dev/null | grep -q 1; then
            echo -e "${GREEN}✅ 迁移 $migration_name 已执行${NC}"
            continue
        fi
        
        echo -e "${BLUE}🔄 执行迁移: $migration_name${NC}"
        
        # 执行迁移
        if docker exec -i "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" < "$migration_file"; then
            # 记录迁移
            docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -c "INSERT INTO schema_migrations (version) VALUES ('$migration_name');"
            echo -e "${GREEN}✅ 迁移 $migration_name 执行成功${NC}"
        else
            echo -e "${RED}❌ 迁移 $migration_name 执行失败${NC}"
            exit 1
        fi
    done
    
    echo -e "${GREEN}🎉 所有迁移执行完成！${NC}"
}

# 回滚迁移
rollback_migrations() {
    echo -e "${BLUE}⬇️  回滚数据库迁移...${NC}"
    
    check_docker
    check_container
    
    # 获取最后一个迁移
    local last_migration=$(docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1;" 2>/dev/null | tr -d ' ')
    
    if [ -z "$last_migration" ]; then
        echo -e "${YELLOW}⚠️  没有可回滚的迁移${NC}"
        return
    fi
    
    echo -e "${YELLOW}🔄 回滚迁移: $last_migration${NC}"
    
    # 检查是否有回滚文件
    local rollback_file="data/migrations/${last_migration}_rollback.sql"
    if [ ! -f "$rollback_file" ]; then
        echo -e "${RED}❌ 找不到回滚文件: $rollback_file${NC}"
        exit 1
    fi
    
    # 执行回滚
    if docker exec -i "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" < "$rollback_file"; then
        # 删除迁移记录
        docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -c "DELETE FROM schema_migrations WHERE version = '$last_migration';"
        echo -e "${GREEN}✅ 迁移 $last_migration 回滚成功${NC}"
    else
        echo -e "${RED}❌ 迁移 $last_migration 回滚失败${NC}"
        exit 1
    fi
}

# 显示迁移状态
show_migration_status() {
    echo -e "${BLUE}📊 迁移状态${NC}"
    echo ""
    
    check_docker
    check_container
    
    # 创建迁移表（如果不存在）
    docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -c "
        CREATE TABLE IF NOT EXISTS schema_migrations (
            version VARCHAR(255) PRIMARY KEY,
            applied_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
        );
    " &> /dev/null
    
    # 显示已应用的迁移
    echo -e "${YELLOW}已应用的迁移:${NC}"
    local applied_migrations=$(docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT version FROM schema_migrations ORDER BY version;" 2>/dev/null | tr -d ' ' | grep -v '^$' || true)
    
    if [ -z "$applied_migrations" ]; then
        echo "   (无)"
    else
        for migration in $applied_migrations; do
            echo -e "   ${GREEN}✅ $migration${NC}"
        done
    fi
    
    # 显示所有迁移文件
    echo ""
    echo -e "${YELLOW}所有迁移文件:${NC}"
    local all_migrations=$(find data/migrations -name "*.sql" | sort | sed 's/.*\///' | sed 's/\.sql$//')
    local pending_count=0
    
    for migration in $all_migrations; do
        if echo "$applied_migrations" | grep -q "^$migration$"; then
            echo -e "   ${GREEN}✅ $migration${NC}"
        else
            echo -e "   ${RED}⏳ $migration${NC}"
            ((pending_count++))
        fi
    done
    
    if [ $pending_count -eq 0 ]; then
        echo "   (无待执行)"
    fi
}

# 执行种子数据
run_seeds() {
    local environment="$1"
    
    echo -e "${BLUE}🌱 执行种子数据 ($environment)...${NC}"
    
    check_docker
    check_container
    
    # 创建种子数据表
    docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -c "
        CREATE TABLE IF NOT EXISTS seed_data (
            id SERIAL PRIMARY KEY,
            seed_name VARCHAR(255) NOT NULL UNIQUE,
            environment VARCHAR(50) NOT NULL,
            applied_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
        );
    " &> /dev/null
    
    # 查找种子数据文件
    local seed_files=$(find data/seeds -name "*_${environment}.sql" | sort)
    
    if [ -z "$seed_files" ]; then
        echo -e "${YELLOW}⚠️  没有找到 $environment 环境的种子数据文件${NC}"
        return
    fi
    
    for seed_file in $seed_files; do
        local seed_name=$(basename "$seed_file" .sql)
        
        # 检查是否已执行
        if docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT 1 FROM seed_data WHERE seed_name = '$seed_name';" 2>/dev/null | grep -q 1; then
            echo -e "${GREEN}✅ 种子数据 $seed_name 已执行${NC}"
            continue
        fi
        
        echo -e "${BLUE}🔄 执行种子数据: $seed_name${NC}"
        
        # 执行种子数据
        if docker exec -i "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" < "$seed_file"; then
            # 记录种子数据
            docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -c "INSERT INTO seed_data (seed_name, environment) VALUES ('$seed_name', '$environment');"
            echo -e "${GREEN}✅ 种子数据 $seed_name 执行成功${NC}"
        else
            echo -e "${RED}❌ 种子数据 $seed_name 执行失败${NC}"
            exit 1
        fi
    done
    
    echo -e "${GREEN}🎉 所有种子数据执行完成！${NC}"
}

# 备份数据库
backup_database() {
    echo -e "${BLUE}💾 备份数据库...${NC}"
    
    check_docker
    check_container
    
    # 创建备份目录
    mkdir -p data/backups
    
    # 生成备份文件名
    local timestamp=$(date +"%Y%m%d_%H%M%S")
    local backup_file="data/backups/${DB_NAME}_backup_${timestamp}.sql"
    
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
    
    if [ -z "$backup_file" ]; then
        echo -e "${RED}❌ 请指定备份文件${NC}"
        echo "用法: $0 restore <备份文件路径>"
        exit 1
    fi
    
    if [ ! -f "$backup_file" ]; then
        echo -e "${RED}❌ 备份文件不存在: $backup_file${NC}"
        exit 1
    fi
    
    echo -e "${BLUE}📥 恢复数据库...${NC}"
    
    check_docker
    check_container
    
    echo -e "${RED}⚠️  警告: 这将覆盖当前数据库！${NC}"
    read -p "确定要继续吗？(y/N): " -n 1 -r
    echo
    
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo -e "${YELLOW}操作已取消${NC}"
        return
    fi
    
    # 恢复数据
    if docker exec -i "$DOCKER_CONTAINER" psql -U "$DB_USER" "$DB_NAME" < "$backup_file"; then
        echo -e "${GREEN}✅ 数据库恢复成功${NC}"
    else
        echo -e "${RED}❌ 数据库恢复失败${NC}"
        exit 1
    fi
}

# 重置数据库
reset_database() {
    echo -e "${BLUE}🔄 重置数据库...${NC}"
    
    check_docker
    check_container
    
    echo -e "${RED}⚠️  警告: 这将删除数据库中的所有数据！${NC}"
    read -p "确定要继续吗？(y/N): " -n 1 -r
    echo
    
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo -e "${YELLOW}操作已取消${NC}"
        return
    fi
    
    # 删除所有表
    docker exec "$DOCKER_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -c "
        DO \$\$ DECLARE
            r RECORD;
        BEGIN
            FOR r IN (SELECT tablename FROM pg_tables WHERE schemaname = 'public') LOOP
                EXECUTE 'DROP TABLE IF EXISTS ' || quote_ident(r.tablename) || ' CASCADE';
            END LOOP;
        END \$\$;
    "
    
    echo -e "${GREEN}✅ 数据库重置完成${NC}"
}

# 主函数
main() {
    case "${1:-}" in
        start)
            start_services
            ;;
        stop)
            stop_services
            ;;
        restart)
            restart_services
            ;;
        status)
            show_status
            ;;
        logs)
            show_logs
            ;;
        shell)
            enter_shell
            ;;
        migrate-up)
            run_migrations
            ;;
        migrate-down)
            rollback_migrations
            ;;
        migrate-status)
            show_migration_status
            ;;
        seed-dev)
            run_seeds "dev"
            ;;
        seed-test)
            run_seeds "test"
            ;;
        seed-prod)
            run_seeds "prod"
            ;;
        backup)
            backup_database
            ;;
        restore)
            restore_database "$2"
            ;;
        reset)
            reset_database
            ;;
        -h|--help|help)
            show_help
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


