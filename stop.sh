#!/bin/bash

# 社区论坛平台停止服务脚本

echo "=========================================="
echo "    社区论坛平台停止服务脚本"
echo "=========================================="
echo ""

# 项目根目录
PROJECT_ROOT="$(cd "$(dirname "$0")" && pwd)"
BACKEND_DIR="$PROJECT_ROOT/backend"
FRONTEND_DIR="$PROJECT_ROOT/frontend"

# 颜色输出
GREEN='\033[0;32m'
RED='\033[0;31m'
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

# 停止进程
stop_process() {
    local pid_file="$1"
    local service_name="$2"
    
    if [ -f "$pid_file" ]; then
        local pid=$(cat "$pid_file")
        
        if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
            print_info "停止 $service_name 服务 (PID: $pid)..."
            kill "$pid" 2>/dev/null || true
            
            # 等待进程停止
            local count=0
            while kill -0 "$pid" 2>/dev/null && [ $count -lt 10 ]; do
                sleep 1
                count=$((count + 1))
            done
            
            if kill -0 "$pid" 2>/dev/null; then
                print_warn "强制停止 $service_name 服务..."
                kill -9 "$pid" 2>/dev/null || true
            fi
            
            print_info "$service_name 服务已停止"
        else
            print_warn "$service_name 服务 PID $pid 不存在"
        fi
        
        # 删除 PID 文件
        rm -f "$pid_file"
    else
        print_warn "未找到 $service_name 服务 PID 文件"
    fi
}

# 停止后端服务
stop_backend() {
    print_info "停止后端服务..."
    stop_process "$BACKEND_DIR/backend.pid" "后端"
    
    # 额外检查是否有其他 go run 进程
    local backend_pids=$(pgrep -f "go run main.go" 2>/dev/null || true)
    if [ -n "$backend_pids" ]; then
        for pid in $backend_pids; do
            # 检查该进程是否在项目目录下运行
            local ppid=$(ps -o ppid= -p $pid 2>/dev/null || true)
            if [ -n "$ppid" ]; then
                print_warn "发现额外的后端进程 PID: $pid，尝试停止..."
                kill $pid 2>/dev/null || true
            fi
        done
    fi
}

# 停止前端服务
stop_frontend() {
    print_info "停止前端服务..."
    stop_process "$FRONTEND_DIR/frontend.pid" "前端"
    
    # 额外检查是否有其他 vite/node 进程
    local frontend_pids=$(pgrep -f "vite\|npm run dev" 2>/dev/null || true)
    if [ -n "$frontend_pids" ]; then
        for pid in $frontend_pids; do
            # 检查该进程是否在项目目录下运行
            local cwd=$(lsof -p $pid 2>/dev/null | grep cwd | awk '{print $NF}' 2>/dev/null || true)
            if [[ "$cwd" == *"community-forum/frontend"* ]] || [[ "$cwd" == *"community-forum"* ]]; then
                print_warn "发现额外的前端进程 PID: $pid，尝试停止..."
                kill $pid 2>/dev/null || true
            fi
        done
    fi
}

# 主函数
main() {
    echo ""
    
    # 停止后端服务
    stop_backend
    
    echo ""
    
    # 停止前端服务
    stop_frontend
    
    echo ""
    echo "=========================================="
    echo "    所有服务已停止"
    echo "=========================================="
    echo ""
}

# 运行主函数
main "$@"
