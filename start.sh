#!/bin/bash

# 社区论坛平台一键启动脚本
# macOS/Linux 通用

set -e

echo "=========================================="
echo "    社区论坛平台一键启动脚本"
echo "=========================================="
echo ""

# ============ 端口配置 ============
# 后端 API 端口
BACKEND_PORT=18888
# 前端开发服务器端口
FRONTEND_PORT=13000

# ============ 项目目录配置 ============
PROJECT_ROOT="$(cd "$(dirname "$0")" && pwd)"
BACKEND_DIR="$PROJECT_ROOT/backend"
FRONTEND_DIR="$PROJECT_ROOT/frontend"
DATABASE_DIR="$PROJECT_ROOT/database"
LOGS_DIR="$BACKEND_DIR/logs"

# PID 文件
BACKEND_PID_FILE="$BACKEND_DIR/backend.pid"
FRONTEND_PID_FILE="$FRONTEND_DIR/frontend.pid"

# ============ 颜色输出 ============
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

print_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_blue() {
    echo -e "${BLUE}$1${NC}"
}

# ============ 工具函数 ============

# 检查端口是否被占用
check_port() {
    local port=$1
    if command -v lsof &> /dev/null; then
        lsof -i :"$port" &> /dev/null
        return $?
    elif command -v netstat &> /dev/null; then
        netstat -an 2>/dev/null | grep -E "LISTEN" | grep -E ":$port\b" &> /dev/null
        return $?
    elif command -v ss &> /dev/null; then
        ss -tln 2>/dev/null | grep -E ":$port\b" &> /dev/null
        return $?
    else
        # 无法检查，假设端口可用
        return 1
    fi
}

# 获取占用端口的进程 PID
get_pid_by_port() {
    local port=$1
    if command -v lsof &> /dev/null; then
        lsof -t -i :"$port" 2>/dev/null
    else
        echo ""
    fi
}

# 停止进程
kill_process() {
    local pid=$1
    local name=$2
    
    if [ -z "$pid" ]; then
        return 0
    fi
    
    # 检查进程是否存在
    if ! kill -0 "$pid" 2>/dev/null; then
        return 0
    fi
    
    print_info "停止 $name 服务 (PID: $pid)..."
    
    # 尝试优雅停止
    kill "$pid" 2>/dev/null || true
    
    # 等待最多 10 秒
    local count=0
    while kill -0 "$pid" 2>/dev/null && [ $count -lt 10 ]; do
        sleep 1
        count=$((count + 1))
    done
    
    # 如果还在运行，强制停止
    if kill -0 "$pid" 2>/dev/null; then
        print_warn "强制停止 $name 服务..."
        kill -9 "$pid" 2>/dev/null || true
        sleep 1
    fi
    
    print_info "$name 服务已停止"
}

# 停止占用端口的进程
kill_process_by_port() {
    local port=$1
    local name=$2
    
    local pids=$(get_pid_by_port "$port")
    if [ -n "$pids" ]; then
        for pid in $pids; do
            kill_process "$pid" "$name (端口 $port)"
        done
    fi
}

# ============ 环境检查 ============
check_environment() {
    print_info "检查环境依赖..."
    
    local missing=0
    
    # 检查 Go
    if command -v go &> /dev/null; then
        local go_version=$(go version | awk '{print $3}')
        print_info "Go 已安装: $go_version"
    else
        print_error "Go 未安装，请先安装 Go 1.19+"
        missing=1
    fi
    
    # 检查 Node.js
    if command -v node &> /dev/null; then
        local node_version=$(node --version)
        print_info "Node.js 已安装: $node_version"
    else
        print_error "Node.js 未安装，请先安装 Node.js 18+"
        missing=1
    fi
    
    # 检查 npm
    if command -v npm &> /dev/null; then
        local npm_version=$(npm --version)
        print_info "npm 已安装: $npm_version"
    else
        print_error "npm 未安装"
        missing=1
    fi
    
    if [ $missing -eq 1 ]; then
        print_error "环境检查失败，请安装缺失的依赖后重试"
        exit 1
    fi
    
    echo ""
}

# ============ 端口检查与清理 ============
check_and_clean_ports() {
    print_blue "========== 端口检查 =========="
    echo ""
    
    local need_clean=0
    
    # 检查后端端口
    if check_port "$BACKEND_PORT"; then
        print_warn "后端端口 $BACKEND_PORT 已被占用"
        need_clean=1
    else
        print_info "后端端口 $BACKEND_PORT 可用"
    fi
    
    # 检查前端端口
    if check_port "$FRONTEND_PORT"; then
        print_warn "前端端口 $FRONTEND_PORT 已被占用"
        need_clean=1
    else
        print_info "前端端口 $FRONTEND_PORT 可用"
    fi
    
    echo ""
    
    # 如果有端口被占用，询问是否清理
    if [ $need_clean -eq 1 ]; then
        read -p "是否自动停止占用端口的进程? (y/n): " -n 1 -r
        echo
        
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            echo ""
            print_info "正在清理占用端口的进程..."
            
            # 先停止 PID 文件中的进程
            if [ -f "$BACKEND_PID_FILE" ]; then
                local pid=$(cat "$BACKEND_PID_FILE" 2>/dev/null)
                if [ -n "$pid" ]; then
                    kill_process "$pid" "后端服务"
                fi
                rm -f "$BACKEND_PID_FILE"
            fi
            
            if [ -f "$FRONTEND_PID_FILE" ]; then
                local pid=$(cat "$FRONTEND_PID_FILE" 2>/dev/null)
                if [ -n "$pid" ]; then
                    kill_process "$pid" "前端服务"
                fi
                rm -f "$FRONTEND_PID_FILE"
            fi
            
            # 再检查并停止占用端口的进程
            kill_process_by_port "$BACKEND_PORT" "后端"
            kill_process_by_port "$FRONTEND_PORT" "前端"
            
            # 等待一下确保端口释放
            sleep 2
            
            # 再次检查
            local still_used=0
            if check_port "$BACKEND_PORT"; then
                print_error "后端端口 $BACKEND_PORT 仍被占用，请手动检查"
                still_used=1
            fi
            if check_port "$FRONTEND_PORT"; then
                print_error "前端端口 $FRONTEND_PORT 仍被占用，请手动检查"
                still_used=1
            fi
            
            if [ $still_used -eq 1 ]; then
                print_error "端口清理失败，请手动停止占用进程后重试"
                print_info "你也可以运行: ./stop.sh"
                exit 1
            fi
            
            print_info "端口清理完成"
        else
            print_error "用户取消了端口清理，启动终止"
            exit 1
        fi
    else
        # 清理旧的 PID 文件
        if [ -f "$BACKEND_PID_FILE" ]; then
            local pid=$(cat "$BACKEND_PID_FILE" 2>/dev/null)
            if [ -n "$pid" ] && ! kill -0 "$pid" 2>/dev/null; then
                rm -f "$BACKEND_PID_FILE"
            fi
        fi
        if [ -f "$FRONTEND_PID_FILE" ]; then
            local pid=$(cat "$FRONTEND_PID_FILE" 2>/dev/null)
            if [ -n "$pid" ] && ! kill -0 "$pid" 2>/dev/null; then
                rm -f "$FRONTEND_PID_FILE"
            fi
        fi
    fi
    
    echo ""
}

# ============ 安装后端依赖 ============
install_backend_deps() {
    print_blue "========== 安装后端依赖 =========="
    echo ""
    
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

# ============ 安装前端依赖 ============
install_frontend_deps() {
    print_blue "========== 安装前端依赖 =========="
    echo ""
    
    cd "$FRONTEND_DIR"
    
    # 检查 node_modules 是否存在
    if [ -d "node_modules" ]; then
        print_warn "node_modules 已存在"
        read -p "是否重新安装依赖? (y/n): " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            print_info "重新安装依赖..."
            rm -rf node_modules package-lock.json 2>/dev/null || true
        else
            print_info "跳过前端依赖安装"
            echo ""
            return
        fi
    fi
    
    print_info "执行 npm install..."
    npm install
    print_info "前端依赖安装完成"
    
    echo ""
}

# ============ 启动后端服务 ============
start_backend() {
    print_blue "========== 启动后端服务 =========="
    echo ""
    
    cd "$BACKEND_DIR"
    
    # 创建日志目录
    mkdir -p "$LOGS_DIR"
    
    # 后端日志文件
    local log_file="$LOGS_DIR/forum-api.log"
    
    print_info "后端服务将在端口 $BACKEND_PORT 启动..."
    print_info "后端日志文件: $log_file"
    
    # 先编译，再运行
    print_info "编译后端代码..."
    if ! go build -o /tmp/forum-api main.go; then
        print_error "后端编译失败"
        exit 1
    fi
    print_info "编译成功"
    
    # 启动后端服务
    echo ""
    print_info "启动后端服务..."
    
    # 使用 nohup 或直接后台运行
    if command -v nohup &> /dev/null; then
        nohup /tmp/forum-api -f etc/forum-api.yaml > "$log_file" 2>&1 &
    else
        /tmp/forum-api -f etc/forum-api.yaml > "$log_file" 2>&1 &
    fi
    
    BACKEND_PID=$!
    echo "$BACKEND_PID" > "$BACKEND_PID_FILE"
    
    print_info "后端服务已启动，PID: $BACKEND_PID"
    
    # 等待服务启动
    print_info "等待后端服务启动..."
    local max_wait=30
    local waited=0
    local started=0
    
    while [ $waited -lt $max_wait ]; do
        sleep 1
        waited=$((waited + 1))
        
        # 检查端口是否可用
        if check_port "$BACKEND_PORT"; then
            started=1
            break
        fi
        
        # 检查进程是否还在运行
        if ! kill -0 "$BACKEND_PID" 2>/dev/null; then
            print_error "后端服务启动失败"
            print_info "请查看日志: $log_file"
            if [ -f "$log_file" ]; then
                echo ""
                tail -30 "$log_file" 2>/dev/null || true
            fi
            exit 1
        fi
    done
    
    if [ $started -eq 1 ]; then
        print_info "后端服务启动成功 (耗时 ${waited}秒)"
    else
        print_warn "后端服务启动超时，请检查日志"
        print_info "日志文件: $log_file"
    fi
    
    echo ""
}

# ============ 启动前端服务 ============
start_frontend() {
    print_blue "========== 启动前端服务 =========="
    echo ""
    
    cd "$FRONTEND_DIR"
    
    print_info "前端服务将在端口 $FRONTEND_PORT 启动..."
    
    # 启动前端服务
    print_info "启动前端服务..."
    
    if command -v nohup &> /dev/null; then
        nohup npm run dev > /dev/null 2>&1 &
    else
        npm run dev > /dev/null 2>&1 &
    fi
    
    FRONTEND_PID=$!
    echo "$FRONTEND_PID" > "$FRONTEND_PID_FILE"
    
    print_info "前端服务已启动，PID: $FRONTEND_PID"
    
    # 等待服务启动
    print_info "等待前端服务启动..."
    local max_wait=30
    local waited=0
    local started=0
    
    while [ $waited -lt $max_wait ]; do
        sleep 1
        waited=$((waited + 1))
        
        # 检查端口是否可用
        if check_port "$FRONTEND_PORT"; then
            started=1
            break
        fi
        
        # 检查进程是否还在运行
        if ! kill -0 "$FRONTEND_PID" 2>/dev/null; then
            print_error "前端服务启动失败"
            exit 1
        fi
    done
    
    if [ $started -eq 1 ]; then
        print_info "前端服务启动成功 (耗时 ${waited}秒)"
    else
        print_warn "前端服务启动超时，请手动检查"
    fi
    
    echo ""
}

# ============ 显示访问信息 ============
show_access_info() {
    echo "=========================================="
    echo "    🎉 服务启动完成！"
    echo "=========================================="
    echo ""
    print_blue "访问地址:"
    print_info "  前端地址: http://localhost:$FRONTEND_PORT"
    print_info "  后端地址: http://localhost:$BACKEND_PORT"
    echo ""
    print_blue "进程信息:"
    print_info "  后端 PID: $(cat "$BACKEND_PID_FILE" 2>/dev/null || echo "未知")"
    print_info "  前端 PID: $(cat "$FRONTEND_PID_FILE" 2>/dev/null || echo "未知")"
    echo ""
    print_blue "管理命令:"
    print_info "  停止服务: $PROJECT_ROOT/stop.sh"
    print_info "  查看后端日志: tail -f $LOGS_DIR/forum-api.log"
    echo ""
}

# ============ 主函数 ============
main() {
    # 检查是否以 root 运行
    if [ "$(id -u)" -eq 0 ]; then
        print_warn "不建议以 root 用户运行"
        read -p "是否继续? (y/n): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            print_info "启动已取消"
            exit 0
        fi
        echo ""
    fi
    
    # 环境检查
    check_environment
    
    # 端口检查与清理
    check_and_clean_ports
    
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
