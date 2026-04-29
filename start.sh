#!/bin/bash

# 社区论坛平台一键启动脚本
# macOS/Linux 通用

set -e

echo "=========================================="
echo "    社区论坛平台一键启动脚本"
echo "=========================================="
echo ""

# 项目根目录
PROJECT_ROOT="$(cd "$(dirname "$0")" && pwd)"
BACKEND_DIR="$PROJECT_ROOT/backend"
FRONTEND_DIR="$PROJECT_ROOT/frontend"
DATABASE_DIR="$PROJECT_ROOT/database"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

print_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查命令是否存在
check_command() {
    if command -v "$1" &> /dev/null; then
        return 0
    else
        return 1
    fi
}

# 环境检查
check_environment() {
    print_info "检查环境依赖..."
    
    local missing=0
    
    # 检查 Go
    if check_command go; then
        local go_version=$(go version | awk '{print $3}')
        print_info "Go 已安装: $go_version"
    else
        print_error "Go 未安装，请先安装 Go 1.19+"
        missing=1
    fi
    
    # 检查 Node.js
    if check_command node; then
        local node_version=$(node --version)
        print_info "Node.js 已安装: $node_version"
    else
        print_error "Node.js 未安装，请先安装 Node.js 18+"
        missing=1
    fi
    
    # 检查 npm
    if check_command npm; then
        local npm_version=$(npm --version)
        print_info "npm 已安装: $npm_version"
    else
        print_error "npm 未安装"
        missing=1
    fi
    
    # 检查 MySQL (可选检查)
    if check_command mysql; then
        print_info "MySQL 客户端已安装"
    else
        print_warn "MySQL 客户端未安装，数据库初始化需要手动执行"
    fi
    
    if [ $missing -eq 1 ]; then
        print_error "环境检查失败，请安装缺失的依赖后重试"
        exit 1
    fi
    
    echo ""
}

# 数据库初始化
init_database() {
    print_info "初始化数据库..."
    
    local mysql_host="127.0.0.1"
    local mysql_port="3306"
    local mysql_user="root"
    local mysql_pass="password"
    local mysql_db="community_forum"
    
    print_warn "数据库配置 (来自 backend/etc/forum-api.yaml):"
    print_warn "  Host: $mysql_host:$mysql_port"
    print_warn "  User: $mysql_user"
    print_warn "  Database: $mysql_db"
    
    # 尝试连接 MySQL
    if check_command mysql; then
        print_info "尝试连接 MySQL 并执行初始化脚本..."
        
        # 检查能否连接到 MySQL
        if mysql -h "$mysql_host" -P "$mysql_port" -u "$mysql_user" -p"$mysql_pass" -e "SELECT 1" &> /dev/null; then
            print_info "MySQL 连接成功"
            
            # 执行初始化脚本
            if mysql -h "$mysql_host" -P "$mysql_port" -u "$mysql_user" -p"$mysql_pass" < "$DATABASE_DIR/init.sql"; then
                print_info "数据库初始化成功"
            else
                print_warn "数据库初始化脚本执行失败（可能已初始化）"
            fi
        else
            print_warn "无法连接到 MySQL，数据库初始化需要手动执行"
            print_warn "请手动执行: mysql -u root -p < $DATABASE_DIR/init.sql"
        fi
    else
        print_warn "MySQL 客户端未安装，数据库初始化需要手动执行"
        print_warn "请手动执行: mysql -u root -p < $DATABASE_DIR/init.sql"
    fi
    
    echo ""
}

# 安装后端依赖
install_backend_deps() {
    print_info "安装后端依赖..."
    
    cd "$BACKEND_DIR"
    
    # 检查 go.mod 是否存在
    if [ -f "go.mod" ]; then
        print_info "执行 go mod tidy..."
        go mod tidy
        print_info "后端依赖安装完成"
    else
        print_error "go.mod 文件不存在"
        exit 1
    fi
    
    echo ""
}

# 安装前端依赖
install_frontend_deps() {
    print_info "安装前端依赖..."
    
    cd "$FRONTEND_DIR"
    
    # 检查 node_modules 是否存在
    if [ -d "node_modules" ]; then
        print_warn "node_modules 已存在，跳过安装"
    else
        print_info "执行 npm install..."
        npm install
        print_info "前端依赖安装完成"
    fi
    
    echo ""
}

# 启动后端服务
start_backend() {
    print_info "启动后端服务..."
    
    cd "$BACKEND_DIR"
    
    # 创建日志目录
    mkdir -p logs
    
    # 启动后端服务（后台运行）
    print_info "后端服务将在端口 8888 端口启动..."
    print_info "后端日志文件: $BACKEND_DIR/logs/forum-api.log"
    
    # 使用 nohup 启动后台运行
    if command -v nohup &> /dev/null; then
        nohup go run main.go > logs/forum-api.log 2>&1 &
        BACKEND_PID=$!
        echo "$BACKEND_PID" > backend.pid
        print_info "后端服务已启动，PID: $BACKEND_PID"
    else
        # macOS 上可能没有 nohup，使用 & 直接后台运行
        go run main.go > logs/forum-api.log 2>&1 &
        BACKEND_PID=$!
        echo "$BACKEND_PID" > backend.pid
        print_info "后端服务已启动，PID: $BACKEND_PID"
    fi
    
    # 等待服务启动
    print_info "等待后端服务启动..."
    sleep 3
    
    # 检查服务是否启动成功
    if curl -s http://localhost:8888/health &> /dev/null || curl -s http://localhost:8888/user/login &> /dev/null; then
        print_info "后端服务启动成功"
    else
        print_warn "后端服务启动检查超时，请手动检查日志"
        print_warn "日志文件: $BACKEND_DIR/logs/forum-api.log"
    fi
    
    echo ""
}

# 启动前端服务
start_frontend() {
    print_info "启动前端服务..."
    
    cd "$FRONTEND_DIR"
    
    # 启动前端服务（后台运行）
    print_info "前端服务将在端口 5173 启动..."
    
    if command -v nohup &> /dev/null; then
        nohup npm run dev > /dev/null 2>&1 &
        FRONTEND_PID=$!
        echo "$FRONTEND_PID" > frontend.pid
        print_info "前端服务已启动，PID: $FRONTEND_PID"
    else
        npm run dev > /dev/null 2>&1 &
        FRONTEND_PID=$!
        echo "$FRONTEND_PID" > frontend.pid
        print_info "前端服务已启动，PID: $FRONTEND_PID"
    fi
    
    # 等待服务启动
    print_info "等待前端服务启动..."
    sleep 5
    
    # 检查服务是否启动成功
    if curl -s http://localhost:5173 &> /dev/null; then
        print_info "前端服务启动成功"
    else
        print_warn "前端服务启动检查超时，请稍后再试"
    fi
    
    echo ""
}

# 显示访问信息
show_access_info() {
    echo "=========================================="
    echo "    服务启动完成！"
    echo "=========================================="
    echo ""
    print_info "前端地址: http://localhost:5173"
    print_info "后端地址: http://localhost:8888"
    echo ""
    print_warn "默认管理员账号:"
    print_warn "  用户名: admin"
    print_warn "  密码: admin123 (需要在首次登录后修改密码)"
    echo ""
    print_info "停止服务命令:"
    print_info "  ./stop.sh"
    echo ""
    print_info "查看后端日志:"
    print_info "  tail -f $BACKEND_DIR/logs/forum-api.log"
    echo ""
}

# 主函数
main() {
    # 检查是否已有服务是否已运行
    if [ -f "$BACKEND_DIR/backend.pid" ] || [ -f "$FRONTEND_DIR/frontend.pid" ]; then
        print_warn "检测到 PID 文件，服务可能已在运行"
        print_warn "如需重启请先运行: ./stop.sh"
        read -p "是否继续启动? (y/n): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            print_info "退出启动已取消"
            exit 0
        fi
    fi
    
    echo ""
    
    # 环境检查
    check_environment
    
    # 数据库初始化
    init_database
    
    # 安装依赖
    install_backend_deps
    install_frontend_deps
    
    # 启动服务
    start_backend
    start_frontend
    
    # 显示访问信息
    show_access_info
}

# 运行主函数
main "$@"
