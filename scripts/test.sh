#!/bin/bash

# 测试脚本
# 运行所有测试并生成覆盖率报告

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
echo -e "${GREEN}开始运行测试${NC}"
echo -e "${GREEN}========================================${NC}"

# 创建测试输出目录
mkdir -p test-results

# 运行测试并生成覆盖率报告
echo -e "\n${YELLOW}运行测试并生成覆盖率报告${NC}"
go test -v -coverprofile=test-results/coverage.out ./...

# 生成HTML覆盖率报告
if [ -f test-results/coverage.out ]; then
    echo -e "\n${YELLOW}生成HTML覆盖率报告${NC}"
    go tool cover -html=test-results/coverage.out -o test-results/coverage.html
    
    # 显示覆盖率统计
    echo -e "\n${YELLOW}覆盖率统计:${NC}"
    go tool cover -func=test-results/coverage.out | tail -1
    
    echo -e "\n${GREEN}覆盖率报告已生成: test-results/coverage.html${NC}"
fi

echo -e "\n${GREEN}========================================${NC}"
echo -e "${GREEN}测试完成！✓${NC}"
echo -e "${GREEN}========================================${NC}"

