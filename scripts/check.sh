#!/bin/bash

# 代码质量检查脚本
# 用于检查代码格式、静态分析、测试等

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
echo -e "${GREEN}开始代码质量检查${NC}"
echo -e "${GREEN}========================================${NC}"

# 1. 检查代码格式
echo -e "\n${YELLOW}[1/5] 检查代码格式 (gofmt)${NC}"
UNFORMATTED=$(gofmt -s -l .)
if [ -n "$UNFORMATTED" ]; then
    echo -e "${RED}✗ 发现未格式化的代码:${NC}"
    echo "$UNFORMATTED"
    echo -e "\n${YELLOW}运行以下命令修复:${NC}"
    echo "  gofmt -s -w ."
    exit 1
else
    echo -e "${GREEN}✓ 代码格式正确${NC}"
fi

# 2. 运行 go vet
echo -e "\n${YELLOW}[2/5] 运行静态分析 (go vet)${NC}"
if ! go vet ./...; then
    echo -e "${RED}✗ go vet 检查失败${NC}"
    exit 1
else
    echo -e "${GREEN}✓ go vet 检查通过${NC}"
fi

# 3. 检查依赖
echo -e "\n${YELLOW}[3/5] 检查依赖 (go mod verify)${NC}"
if ! go mod verify; then
    echo -e "${RED}✗ 依赖验证失败${NC}"
    exit 1
else
    echo -e "${GREEN}✓ 依赖验证通过${NC}"
fi

# 4. 尝试编译
echo -e "\n${YELLOW}[4/5] 尝试编译项目${NC}"
if ! go build -v ./...; then
    echo -e "${RED}✗ 编译失败${NC}"
    exit 1
else
    echo -e "${GREEN}✓ 编译成功${NC}"
fi

# 5. 运行测试（如果存在）
echo -e "\n${YELLOW}[5/5] 运行测试${NC}"
if go test ./... -v 2>&1 | grep -q "no test files"; then
    echo -e "${YELLOW}⚠ 暂无测试文件${NC}"
else
    if ! go test ./... -v; then
        echo -e "${RED}✗ 测试失败${NC}"
        exit 1
    else
        echo -e "${GREEN}✓ 测试通过${NC}"
    fi
fi

echo -e "\n${GREEN}========================================${NC}"
echo -e "${GREEN}所有检查通过！✓${NC}"
echo -e "${GREEN}========================================${NC}"

