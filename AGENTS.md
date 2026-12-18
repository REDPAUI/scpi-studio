# AGENTS.md — SCPI Studio 工程协作规范

本文件面向参与 SCPI Studio 开发的 Agent 与工程师，定义工作区约束、目录归属与常用开发流程。

## 1. 工作区边界

- **Git 仓库根目录**：`scpi-studio/`（本文件所在目录），存放源代码、配置、测试源码、架构文档与 Git 元数据。
- **Agent 工作区根目录**：仓库的上一级目录（`Scpi_tools/`）。所有主动创建、修改、生成的文件必须位于该工作区内，禁止改动工作区以外的项目文件或系统配置。
- **不要使用 `go env -w`**：它会写入工作区外的用户级配置文件。所有工具配置通过环境变量注入（见第 3 节）。

### 目录归属

| 目录 | 用途 |
| --- | --- |
| `scpi-studio/` | 正式项目代码与 Git 仓库 |
| `agent-workspace/{drafts,experiments,analysis,reports}` | 草稿、实验、分析、阶段报告 |
| `test-output/{unit,integration,e2e,compatibility,coverage,logs}` | 测试报告、覆盖率、日志 |
| `build-output/<os>/<arch>` | 跨平台编译与发布产物 |
| `models/qwen3-0.6b` | GGUF 模型权重 |
| `runtimes/{llama,energy,mupdf,visa}` | 原生运行时与辅助程序 |
| `cache/{tmp,go-build,go-mod,go-path,go-tmp,python,tools}` | 编译缓存与临时文件 |

## 2. 架构与依赖规则

分层：`domain` ← `service` ← `adapter` / `desktop`；`parser`、`security`、`task`、`event`、`config`、`logging` 为横向基础模块。

- `internal/domain` 不得依赖外部框架、平台实现或其他层。
- `internal/service` 只依赖 domain 与抽象接口，不直接依赖具体适配器。
- 外部实现（MuPDF、llama-server、仪器通信、持久化）放在 `internal/adapter`。
- 平台差异使用 Go Build Tags 与 `internal/desktop/platform` 隔离。
- 目录按实际实现逐步创建，不添加无意义的占位文件。

## 3. 开发环境

- Go 工具链：go1.27.3（本机位于 `C:\config\go\bin`，必要时加入 `PATH`）。
- MinGW-w64（cgo 编译）：`C:\config\w64devkit`（GCC 16.2 + GNU Make），`check.sh`/`build-all.sh` 会自动探测；也可用 `MINGW_BIN` 指定。
- MuPDF 原生运行时：`runtimes/mupdf/<goos>/<goarch>/{include,lib}`（当前已配置 `windows/amd64`）。
- 推荐通过 `scripts/verify/check.sh` 运行格式检查、静态检查与测试，脚本会自动把 `TMP`、`TEMP`、`TMPDIR`、`GOCACHE`、`GOMODCACHE`、`GOTMPDIR`、`GOPATH`、`GOENV`、`PYTHONPYCACHEPREFIX` 指向工作区 `cache/` 目录，并在检测到 C 编译器与 MuPDF 运行时时自动启用 cgo + `CGO_CFLAGS`/`CGO_LDFLAGS`，否则以 `CGO_ENABLED=0` 使用 stub 提取器。
- 手动执行命令前先导出同样的环境变量，并明确工作目录。

```bash
cd <workspace>/scpi-studio
export TMP="<workspace>/cache/tmp" TEMP="<workspace>/cache/tmp" TMPDIR="<workspace>/cache/tmp"
export GOCACHE="<workspace>/cache/go-build" GOMODCACHE="<workspace>/cache/go-mod"
export GOTMPDIR="<workspace>/cache/go-tmp" GOPATH="<workspace>/cache/go-path"
export GOENV="<workspace>/cache/tools/go-env" PYTHONPYCACHEPREFIX="<workspace>/cache/python"
```

## 4. 常用命令

```bash
bash scripts/verify/check.sh        # gofmt + go vet + 单元测试 + 覆盖率（自动 cgo/stub）
bash scripts/build/build-all.sh     # 跨平台编译，产物进入 build-output/（宿主目标启用 cgo + MuPDF）
```

直接命令示例（环境变量已按第 3 节配置）：

```bash
go test -count=1 -coverprofile=../test-output/coverage/coverage.out ./...
go build ./cmd/scpi-studio ./cmd/scpi-cli
go run ./cmd/scpi-cli parse-pdf -o ../agent-workspace/analysis/tek-mso-commands.json tests/fixtures/manuals/MSO-Programmer-Manual-077130513.pdf
```

## 5. 编码约定

- 所有 Go 代码必须通过 `gofmt`；提交前运行 `go vet ./...`。
- 错误信息需包含上下文（文件路径、字段名、出错值）。
- 配置加载默认值 + JSON 覆盖 + 版本迁移 + 显式校验；未知或更新的 version 必须拒绝。
- 日志统一使用 `internal/logging`（基于 `log/slog` 的结构化日志），包含 `component` 字段。
- 配置结构变更必须同步更新 `schemas/config.schema.json` 与 `configs/default.json`。
- 单元测试与测试源码保存在仓库内；测试输出、覆盖率与日志写入 `test-output/`，不得提交。

## 6. 当前阶段

已完成：
- 第一阶段：工程基础（配置、日志、应用生命周期、测试基础、模拟传输）。
- 第二阶段：PDF 手册解析垂直链路——MuPDF cgo 适配器（`internal/adapter/pdf/mupdf`）、布局清理（`internal/parser/layout`）、章节切分（`internal/parser/section`）、SCPI 语法解析（`internal/parser/syntax`）、规范化与重复冲突检测（`internal/parser/normalize`）、编排（`internal/parser`）、`scpi-cli parse-pdf`。样本手册 `tests/fixtures/manuals/MSO-Programmer-Manual-077130513.pdf` 可解析出 2429 条命令。

尚未实现：Energy WV 桌面层与 Web 前端、动作注册表与审核、llama-server 推理与意图校验、TCP/Serial/USBTMC/VISA 通信适配器、Security/Task/Event 模块。MuPDF 运行时目前仅提供 `windows/amd64`；其他平台需按 `runtimes/mupdf/<os>/<arch>` 准备头文件与库后再启用 cgo。
