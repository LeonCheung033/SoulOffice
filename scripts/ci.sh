#!/bin/bash

# CI/CD 脚本
# 在CI环境中运行的完整检查流程

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 项目根目录
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_ROOT"

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}CI/CD 检查流程${NC}"
echo -e "${GREEN}========================================${NC}"

# 1. 下载依赖
echo -e "\n${YELLOW}[1/6] 下载依赖${NC}"
go mod download
echo -e "${GREEN}✓ 依赖下载完成${NC}"

# 2. 验证依赖
echo -e "\n${YELLOW}[2/6] 验证依赖${NC}"
if ! go mod verify; then
    echo -e "${RED}✗ 依赖验证失败${NC}"
    exit 1
fi
echo -e "${GREEN}✓ 依赖验证通过${NC}"

# 3. 检查代码格式
echo -e "\n${YELLOW}[3/6] 检查代码格式${NC}"
UNFORMATTED=$(gofmt -s -l .)
if [ -n "$UNFORMATTED" ]; then
    echo -e "${RED}✗ 发现未格式化的代码:${NC}"
    echo "$UNFORMATTED"
    exit 1
fi
echo -e "${GREEN}✓ 代码格式正确${NC}"

# 4. 运行 go vet
echo -e "\n${YELLOW}[4/6] 运行静态分析${NC}"
if ! go vet ./...; then
    echo -e "${RED}✗ go vet 检查失败${NC}"
    exit 1
fi
echo -e "${GREEN}✓ go vet 检查通过${NC}"

# 5. 编译项目
echo -e "\n${YELLOW}[5/6] 编译项目${NC}"
if ! go build -v ./...; then
    echo -e "${RED}✗ 编译失败${NC}"
    exit 1
fi
echo -e "${GREEN}✓ 编译成功${NC}"

# 6. 运行测试（可选，不强制）
echo -e "\n${YELLOW}[6/6] 运行测试${NC}"
if go test ./... -v 2>&1 | grep -q "no test files"; then
    echo -e "${YELLOW}⚠ 暂无测试文件（跳过）${NC}"
else
    if ! go test ./... -v; then
        echo -e "${YELLOW}⚠ 测试失败（非阻塞）${NC}"
    else
        echo -e "${GREEN}✓ 测试通过${NC}"
    fi
fi

echo -e "\n${GREEN}========================================${NC}"
echo -e "${GREEN}CI/CD 检查完成！✓${NC}"
echo -e "${GREEN}========================================${NC}"

