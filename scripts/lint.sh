#!/bin/bash

# 代码检查脚本（使用 golangci-lint）
# 需要先安装: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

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
echo -e "${GREEN}开始代码检查 (golangci-lint)${NC}"
echo -e "${GREEN}========================================${NC}"

# 检查 golangci-lint 是否安装
if ! command -v golangci-lint &> /dev/null; then
    echo -e "${YELLOW}⚠ golangci-lint 未安装${NC}"
    echo -e "${YELLOW}安装命令:${NC}"
    echo "  go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"
    echo ""
    echo -e "${YELLOW}使用基础检查替代...${NC}"
    
    # 使用基础检查
    echo -e "\n${YELLOW}运行 go vet${NC}"
    go vet ./...
    
    echo -e "\n${YELLOW}检查未使用的导入${NC}"
    if command -v goimports &> /dev/null; then
        goimports -l .
    else
        echo -e "${YELLOW}⚠ goimports 未安装，跳过导入检查${NC}"
    fi
    
    exit 0
fi

# 运行 golangci-lint
echo -e "\n${YELLOW}运行 golangci-lint${NC}"
if ! golangci-lint run; then
    echo -e "${RED}✗ 代码检查失败${NC}"
    exit 1
else
    echo -e "${GREEN}✓ 代码检查通过${NC}"
fi

echo -e "\n${GREEN}========================================${NC}"
echo -e "${GREEN}代码检查完成！✓${NC}"
echo -e "${GREEN}========================================${NC}"

