# 开发指南

## 1. 前置条件

- Go 1.27.3（`go.mod` 声明版本与之一致）。
- Git 与 Bash（Windows 下使用 Git Bash 执行脚本）。

## 2. 工作区与缓存配置

仓库位于 `<workspace>/scpi-studio`，其上一级 `<workspace>` 为 Agent 工作区根目录。开发前必须为工具设置工作区内缓存与临时目录：

| 变量 | 值 |
| --- | --- |
| `TMP` / `TEMP` / `TMPDIR` | `<workspace>/cache/tmp` |
| `GOCACHE` | `<workspace>/cache/go-build` |
| `GOMODCACHE` | `<workspace>/cache/go-mod` |
| `GOTMPDIR` | `<workspace>/cache/go-tmp` |
| `GOPATH` | `<workspace>/cache/go-path` |
| `GOENV` | `<workspace>/cache/tools/go-env` |
| `PYTHONPYCACHEPREFIX` | `<workspace>/cache/python` |

`scripts/verify/check.sh` 与 `scripts/build/build-all.sh` 会自动导出上述变量并明确工作目录，无需手动配置。

**不要执行 `go env -w`**：它会写入用户级配置文件（`GOENV` 默认指向工作区外），违反路径约束。如需持久配置，请在工作区内维护脚本。

**已知限制**：脚本通过环境变量重定向 Go 工具链的缓存与临时目录，但操作系统或其他外部工具（如 Git、杀毒软件扫描、部分 GUI 组件的系统 API）仍可能使用系统级临时目录，本工程无法对其实现完全路径隔离。

## 3. 常用命令

```bash
cd <workspace>/scpi-studio

# 若 go 未加入 PATH（本机位于 C:\config\go\bin）
export PATH="/c/config/go/bin:$PATH"

# 格式检查 + go vet + 单元测试 + 覆盖率
bash scripts/verify/check.sh

# 跨平台编译（纯 Go，CGO_ENABLED=0）
bash scripts/build/build-all.sh

# 运行 CLI
go run ./cmd/scpi-cli version
go run ./cmd/scpi-cli validate-config configs/default.json
go run ./cmd/scpi-studio --version
```

也可通过 `make check` / `make build` 调用同一脚本。

## 4. 输出位置

| 输出 | 位置 |
| --- | --- |
| 单元测试日志 | `test-output/unit/test.log` |
| 覆盖率 | `test-output/coverage/coverage.out`、`coverage-summary.txt` |
| 集成 / 端到端 / 兼容性日志 | `test-output/{integration,e2e,compatibility}/` |
| 跨平台二进制 | `build-output/<os>/<arch>/scpi-studio[.exe]`、`scpi-cli[.exe]` |
| 阶段报告 | `agent-workspace/reports/` |
| 草稿与实验 | `agent-workspace/{drafts,experiments,analysis}/` |

## 5. 构建元数据

`scripts/build/build-all.sh` 通过 `-ldflags -X` 注入 `internal/app` 的 `Version`、`Commit`、`BuildDate`；可通过环境变量 `VERSION`、`COMMIT`、`BUILD_DATE` 覆盖。

## 6. 配置

- 默认配置：`configs/default.json`，与 `internal/config.Default()` 保持一致（有测试守护）。
- Schema：`schemas/config.schema.json`（JSON Schema 2020-12）。
- 运行时仅指定 `--config` 时加载文件；省略时使用内置默认值。
- 加载顺序：默认值 → JSON 覆盖 → 版本迁移钩子 → 归一化 → 校验；未知或高于 `CurrentVersion` 的版本会被拒绝。

## 7. 后续原生依赖注意事项

Energy WV（WebView 与窗口）、MuPDF、VISA 原生库需要 CGO 与各平台 C 工具链；引入前必须分别验证 Windows（MinGW/MSVC）、Linux（GCC）、macOS（Clang，含 Intel 10.15 目标）以及 ARM64 的编译与运行兼容性，并按 `runtimes/{energy,mupdf,visa}` 组织原生运行库。当前机器未检测到 `gcc`，第一阶段未引入任何 CGO 依赖。
