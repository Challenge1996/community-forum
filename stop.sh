#!/bin/bash

# 社区论坛平台停止服务脚本
# macOS/Linux 通用

# ============ 端口配置 ============
# 后端 API 端口 (与 start.sh 保持一致)
BACKEND_PORT=18888
# 前端开发服务器端口 (与 start.sh 保持一致)
FRONTEND_PORT=13000

# 旧端口 (用于兼容清理)
OLD_BACKEND_PORT=8888
OLD_FRONTEND_PORT=3000
OLD_FRONTEND_PORT2=5173

# ============ 项目目录配置 ============
PROJECT_ROOT="$(cd "$(dirname "$0")" && pwd)"
BACKEND_DIR="$PROJECT_ROOT/backend"
FRONTEND_DIR="$PROJECT_ROOT/frontend"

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

# 获取占用端口的进程 PID
get_pid_by_port() {
    local port=$1
    if command -v lsof &> /dev/null; then
        lsof -t -i :"$port" 2>/dev/null
    else
        echo ""
    fi
}

# 检查进程是否存在
is_process_running() {
    local pid=$1
    if [ -z "$pid" ]; then
        return 1
    fi
    kill -0 "$pid" 2>/dev/null
}

# 停止进程 (优雅停止 -> 强制停止)
kill_process() {
    local pid=$1
    local name=$2
    local max_wait=10
    
    if [ -z "$pid" ]; then
        return 0
    fi
    
    # 检查进程是否存在
    if ! is_process_running "$pid"; then
        return 0
    fi
    
    print_info "停止 $name 服务 (PID: $pid)..."
    
    # 1. 尝试优雅停止 (SIGTERM)
    kill "$pid" 2>/dev/null || true
    
    # 2. 等待进程停止
    local waited=0
    while is_process_running "$pid" && [ $waited -lt $max_wait ]; do
        sleep 1
        waited=$((waited + 1))
        if [ $waited -eq 5 ]; then
            print_warn "等待进程停止中... (${waited}/${max_wait}秒)"
        fi
    done
    
    # 3. 如果还在运行，发送 SIGINT
    if is_process_running "$pid"; then
        print_warn "尝试发送 SIGINT 信号..."
        kill -INT "$pid" 2>/dev/null || true
        sleep 2
    fi
    
    # 4. 如果还在运行，强制停止 (SIGKILL)
    if is_process_running "$pid"; then
        print_warn "强制停止服务 (SIGKILL)..."
        kill -9 "$pid" 2>/dev/null || true
        sleep 1
    fi
    
    # 5. 最终确认
    if is_process_running "$pid"; then
        print_error "无法停止进程 $pid，请手动检查"
        return 1
    else
        print_info "$name 服务已停止"
        return 0
    fi
}

# 通过端口停止进程
kill_by_port() {
    local port=$1
    local name=$2
    
    local pids=$(get_pid_by_port "$port")
    if [ -n "$pids" ]; then
        for pid in $pids; do
            kill_process "$pid" "$name (端口 $port)"
        done
    fi
}

# 通过项目目录查找并停止进程
kill_by_project_path() {
    local project_path=$1
    local name=$2
    
    # 使用 pgrep 查找包含项目路径的进程
    if command -v pgrep &> /dev/null; then
        # 查找正在运行的 go run / go build / node / npm / vite 等进程
        # 并检查其工作目录或命令行是否包含项目路径
        
        # macOS: 查找特定命令的进程
        local pids=""
        
        # 查找 go 进程 (后端)
        if [[ "$name" == *"后端"* ]]; then
            pids=$(pgrep -f "go run\|/tmp/forum-api\|forum-api" 2>/dev/null || true)
        fi
        
        # 查找 node/vite/npm 进程 (前端)
        if [[ "$name" == *"前端"* ]]; then
            pids=$(pgrep -f "node\|vite\|npm run dev" 2>/dev/null || true)
        fi
        
        if [ -n "$pids" ]; then
            for pid in $pids; do
                # 尝试获取进程的工作目录
                local cwd=""
                if command -v lsof &> /dev/null; then
                    cwd=$(lsof -p "$pid" 2>/dev/null | grep "cwd" | awk '{print $NF}' 2>/dev/null || true)
                fi
                
                # 检查是否在项目目录下
                if [[ "$cwd" == *"$project_path"* ]] || [[ "$cwd" == *"community-forum"* ]]; then
                    kill_process "$pid" "$name (PID: $pid)"
                fi
            done
        fi
    fi
}

# 清理 PID 文件
cleanup_pid_file() {
    local pid_file=$1
    if [ -f "$pid_file" ]; then
        local pid=$(cat "$pid_file" 2>/dev/null)
        # 检查进程是否已停止
        if [ -n "$pid" ] && ! is_process_running "$pid"; then
            rm -f "$pid_file"
        fi
    fi
}

# ============ 停止后端服务 ============
stop_backend() {
    print_blue "========== 停止后端服务 =========="
    echo ""
    
    local stopped=0
    
    # 1. 优先使用 PID 文件
    if [ -f "$BACKEND_PID_FILE" ]; then
        local pid=$(cat "$BACKEND_PID_FILE" 2>/dev/null)
        if [ -n "$pid" ]; then
            if kill_process "$pid" "后端服务"; then
                stopped=1
            fi
        fi
        # 移除 PID 文件
        rm -f "$BACKEND_PID_FILE"
    fi
    
    # 2. 通过端口查找并停止
    kill_by_port "$BACKEND_PORT" "后端"
    
    # 3. 也检查旧端口
    kill_by_port "$OLD_BACKEND_PORT" "后端(旧端口)"
    
    # 4. 通过项目路径查找
    kill_by_project_path "$BACKEND_DIR" "后端"
    
    # 5. 额外检查: 查找 go run main.go 或编译后的进程
    if command -v pgrep &> /dev/null; then
        local extra_pids=$(pgrep -f "go run main.go\|forum-api" 2>/dev/null || true)
        if [ -n "$extra_pids" ]; then
            for pid in $extra_pids; do
                kill_process "$pid" "后端进程"
            done
        fi
    fi
    
    echo ""
}

# ============ 停止前端服务 ============
stop_frontend() {
    print_blue "========== 停止前端服务 =========="
    echo ""
    
    local stopped=0
    
    # 1. 优先使用 PID 文件
    if [ -f "$FRONTEND_PID_FILE" ]; then
        local pid=$(cat "$FRONTEND_PID_FILE" 2>/dev/null)
        if [ -n "$pid" ]; then
            if kill_process "$pid" "前端服务"; then
                stopped=1
            fi
        fi
        # 移除 PID 文件
        rm -f "$FRONTEND_PID_FILE"
    fi
    
    # 2. 通过端口查找并停止
    kill_by_port "$FRONTEND_PORT" "前端"
    
    # 3. 也检查旧端口
    kill_by_port "$OLD_FRONTEND_PORT" "前端(旧端口)"
    kill_by_port "$OLD_FRONTEND_PORT2" "前端(旧端口)"
    
    # 4. 通过项目路径查找并停止 node/vite/npm 进程
    # 注意: 这可能会停止其他 node 项目，需要谨慎处理
    # 只停止工作目录在 frontend 目录下的进程
    
    if command -v pgrep &> /dev/null; then
        # 查找 vite/node 进程
        local node_pids=$(pgrep -f "node\|vite" 2>/dev/null || true)
        
        if [ -n "$node_pids" ]; then
            for pid in $node_pids; do
                # 获取进程信息
                local cwd=""
                local cmdline=""
                
                if command -v lsof &> /dev/null; then
                    cwd=$(lsof -p "$pid" 2>/dev/null | grep "cwd" | awk '{print $NF}' 2>/dev/null || true)
                fi
                
                # 获取命令行参数
                if [ -f "/proc/$pid/cmdline" ]; then
                    # Linux
                    cmdline=$(cat "/proc/$pid/cmdline" 2>/dev/null | tr '\0' ' ' || true)
                elif command -v ps &> /dev/null; then
                    # macOS
                    cmdline=$(ps -p "$pid" -o command= 2>/dev/null || true)
                fi
                
                # 检查是否是我们的前端进程
                # 条件: 工作目录在 frontend 目录 或 命令行包含 frontend/vite/npm run dev
                local is_our_process=0
                
                if [[ "$cwd" == *"$FRONTEND_DIR"* ]] || [[ "$cwd" == *"community-forum/frontend"* ]]; then
                    is_our_process=1
                fi
                
                if [[ "$cmdline" == *"community-forum/frontend"* ]] || \
                   [[ "$cmdline" == *"vite"* && "$cmdline" == *"frontend"* ]] || \
                   [[ "$cmdline" == *"npm run dev"* && "$cwd" == *"community-forum"* ]]; then
                    is_our_process=1
                fi
                
                if [ $is_our_process -eq 1 ]; then
                    kill_process "$pid" "前端进程"
                fi
            done
        fi
    fi
    
    echo ""
}

# ============ 验证端口已释放 ============
verify_ports_released() {
    print_blue "========== 验证端口状态 =========="
    echo ""
    
    local all_ok=1
    
    # 检查后端端口
    if command -v lsof &> /dev/null; then
        if lsof -i :"$BACKEND_PORT" &> /dev/null; then
            print_error "后端端口 $BACKEND_PORT 仍被占用"
            all_ok=0
        else
            print_info "后端端口 $BACKEND_PORT 已释放"
        fi
    else
        print_warn "无法检查端口状态 (lsof 不可用)"
    fi
    
    # 检查前端端口
    if command -v lsof &> /dev/null; then
        if lsof -i :"$FRONTEND_PORT" &> /dev/null; then
            print_error "前端端口 $FRONTEND_PORT 仍被占用"
            all_ok=0
        else
            print_info "前端端口 $FRONTEND_PORT 已释放"
        fi
    fi
    
    echo ""
    
    if [ $all_ok -eq 1 ]; then
        print_info "所有端口已成功释放"
    else
        print_warn "部分端口仍被占用，请手动检查"
        print_info "你可以运行以下命令查找占用端口的进程:"
        print_info "  lsof -i :$BACKEND_PORT (后端)"
        print_info "  lsof -i :$FRONTEND_PORT (前端)"
        print_info ""
        print_info "强制停止进程:"
        print_info "  kill -9 <PID>"
    fi
}

# ============ 清理残留文件 ============
cleanup_leftovers() {
    print_blue "========== 清理残留文件 =========="
    echo ""
    
    # 清理 PID 文件
    cleanup_pid_file "$BACKEND_PID_FILE"
    cleanup_pid_file "$FRONTEND_PID_FILE"
    
    # 清理临时编译文件
    if [ -f "/tmp/forum-api" ]; then
        rm -f "/tmp/forum-api" 2>/dev/null
        print_info "已清理临时编译文件"
    fi
    
    echo ""
}

# ============ 主函数 ============
main() {
    echo "=========================================="
    echo "    社区论坛平台停止服务脚本"
    echo "=========================================="
    echo ""
    
    # 停止后端服务
    stop_backend
    
    # 停止前端服务
    stop_frontend
    
    # 等待一下确保资源释放
    print_info "等待端口释放..."
    sleep 2
    
    # 验证端口已释放
    verify_ports_released
    
    # 清理残留文件
    cleanup_leftovers
    
    echo "=========================================="
    echo "    ✅ 所有服务已停止"
    echo "=========================================="
    echo ""
    print_info "端口配置:"
    print_info "  后端端口: $BACKEND_PORT"
    print_info "  前端端口: $FRONTEND_PORT"
    echo ""
    print_info "下次启动:"
    print_info "  $PROJECT_ROOT/start.sh"
    echo ""
}

# 运行主函数
main "$@"
