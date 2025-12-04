# 代码质量检查脚本

本目录包含用于代码质量检查和CI/CD的脚本。

## 脚本说明

### 1. `check.sh` - 完整代码质量检查
运行所有代码质量检查，包括：
- 代码格式检查（gofmt）
- 静态分析（go vet）
- 依赖验证（go mod verify）
- 编译检查
- 测试运行

**使用方法：**
```bash
./scripts/check.sh
```

### 2. `format.sh` - 代码格式化
自动格式化所有Go代码。

**使用方法：**
```bash
./scripts/format.sh
```

### 3. `lint.sh` - 代码检查（需要golangci-lint）
使用 golangci-lint 进行深度代码检查。

**安装golangci-lint：**
```bash
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

**使用方法：**
```bash
./scripts/lint.sh
```

### 4. `test.sh` - 测试和覆盖率
运行所有测试并生成覆盖率报告。

**使用方法：**
```bash
./scripts/test.sh
```

生成的覆盖率报告：
- `test-results/coverage.out` - 覆盖率数据文件
- `test-results/coverage.html` - HTML格式覆盖率报告

### 5. `ci.sh` - CI/CD检查流程
在CI环境中运行的完整检查流程，适合GitHub Actions等CI系统。

**使用方法：**
```bash
./scripts/ci.sh
```

## 快速开始

### 本地开发
```bash
# 格式化代码
./scripts/format.sh

# 运行完整检查
./scripts/check.sh
```

### 提交前检查
```bash
# 1. 格式化代码
./scripts/format.sh

# 2. 运行检查
./scripts/check.sh

# 3. 运行测试（如果有）
./scripts/test.sh
```

### CI/CD集成
GitHub Actions会自动运行 `ci.sh` 脚本进行构建和检查。

## 权限设置

首次使用前，需要给脚本添加执行权限：

```bash
chmod +x scripts/*.sh
```

## 注意事项

1. **golangci-lint** 是可选的，如果未安装，`lint.sh` 会使用基础检查替代
2. **测试覆盖率** 需要先编写测试用例才能生成有意义的报告
3. 所有脚本都会在失败时退出，便于CI/CD集成

