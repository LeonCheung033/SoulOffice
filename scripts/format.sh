#!/bin/bash

# 代码格式化脚本
# 自动格式化所有Go代码

set -e

# 颜色定义
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 项目根目录
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_ROOT"

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}开始格式化代码${NC}"
echo -e "${GREEN}========================================${NC}"

# 格式化代码
echo -e "\n${YELLOW}运行 gofmt -s -w .${NC}"
gofmt -s -w .

echo -e "\n${GREEN}========================================${NC}"
echo -e "${GREEN}代码格式化完成！✓${NC}"
echo -e "${GREEN}========================================${NC}"

