# 测试策略

## 1. 分层

| 层级 | 位置 | 关注点 |
| --- | --- | --- |
| 单元测试 | 各包 `*_test.go` | 配置解析/迁移/校验、日志级别与输出、应用生命周期、CLI 命令、模拟传输行为、布局清理、章节切分、SCPI 助记符/语法/参数/范围解析、规范化与重复冲突 |
| 集成测试 | `tests/integration/` | domain 契约与模拟传输；真实样本手册端到端解析（MuPDF → 解析器） |
| 端到端测试 | `tests/e2e/` | 桌面应用与 CLI 的完整流程（待桌面层实现后补充） |
| 兼容性验证 | `tests/compatibility/` 与 `scripts/build/build-all.sh` | 各目标平台交叉编译与实机验证记录 |
| 解析器数据集 | `tests/fixtures/manuals/`、`tests/fixtures/config/` | 真实 SCPI 手册样本（Tektronix 4/5/6 系列 MSO，1770 页）与配置夹具 |
| 模拟环境 | `tests/mocks/` | 脚本化仪器传输（响应用例、错误注入、命令记录） |

### 1.1 PDF 解析测试现状

- `internal/adapter/pdf/mupdf`：真实手册提取（1770 页、大纲、字体样式断言），无效文件/目录/损坏 PDF、文件大小与页数限制、上下文取消、布局 JSON 解码错误/页数不一致。非 cgo 构建时真实手册用例自动跳过，错误路径覆盖 stub。
- `internal/parser/*`：纯 Go 合成夹具与表驱动测试覆盖布局清理（含 NaN/Inf 坐标清洗）、命令标题合并与后缀、跨页章节、大纲页码越界回退、语法折行（`|` 续行、冒号处断词）、空格查询符、引号字面量、逗号多参数、列表语法、模板笔误容错、嵌套花括号、可选助记符节点长短形式、单位标准化全表、参数描述/枚举说明/范围/单位提取、重复与冲突检测。
- `tests/integration/parse_manual_test.go`：真实样本手册端到端断言 1770 页、2429 条命令、2 条冲突重复命令、1 条手册自身语法笔误告警，并抽查代表性命令的语法、参数、枚举说明、来源页码、返回值与示例。
- `internal/config`：严格 JSON 解析（未知字段拒绝、必填非空 version、类型错误、尾随数据、BOM、最大 1 MiB 文件限制）。
- `internal/adapter/persistence/filesystem`：原子写入创建/覆盖、空路径、缺失目录、目标为目录时的临时文件清理。
- `tests/mocks/instrumentmock`：脚本响应、错误注入、取消上下文、并发读写（配合 Race Detector）。
- CLI：`runCLI`/`mainExit` 退出码与 stdout/stderr、`parse-pdf` 输出成功/写入失败/输入输出同路径拒绝。
- Fuzz：`FuzzParseSyntax`、`FuzzParseConfig`、`FuzzCleanText`（种子语料随普通测试运行，`-fuzz` 结果记录在 `test-output/logs/fuzz.log`）。
- 跨包覆盖率（`-coverpkg=./...`）：从 88.0%（原按包统计）/ 91.3%（修复前跨包基线）提升至 **97.7%**（1225 条语句，1197 已覆盖，剩余 28 条为入口包装与难以注入的防御性错误分支）；样本手册解析基线为 4394 个语法形式、2290 个参数、4217 个枚举值、114 个带数值范围的参数，完整输出写入 `agent-workspace/analysis/tek-mso-commands.json`。

## 2. 模拟仪器

`tests/mocks/instrumentmock` 实现 `internal/domain/instrument.Transport`：

- `OnQuery(cmd, resp)` 预设查询响应；未预设的查询返回明确错误，避免测试误通过。
- `FailOpen` / `FailWrites` / `FailQueries` 注入错误。
- `Commands()` 返回按顺序记录的全部命令。
- `Opened()` 反映连接状态。

后续 TCP/Serial/USBTMC/VISA 适配器必须通过同一契约测试，可扩展 mock 以覆盖超时与分片读取。

## 3. 运行与输出

```bash
bash scripts/verify/check.sh
```

该脚本检测 C 编译器（`MINGW_BIN` 或 `C:\config\w64devkit\bin`）与 `runtimes/mupdf/<goos>/<goarch>`：存在时自动启用 cgo 与 MuPDF 运行时（真实手册集成测试会执行）；否则回退 `CGO_ENABLED=0`（使用 stub，真实手册用例跳过）。随后依次执行 `gofmt` 检查、`go vet ./...`、`go test -count=1 -covermode=atomic -coverpkg=./... -coverprofile=... ./...`（cgo 可用时额外运行 `CGO_ENABLED=0` stub 适配器测试），并生成：

- `test-output/unit/test.log`：测试输出；`test-output/unit/stub-adapter.log`：stub 适配器测试输出
- `test-output/coverage/coverage.out`：跨包合并覆盖率原始数据
- `test-output/coverage/coverage-summary.txt`：按函数与总覆盖率汇总
- `test-output/coverage/coverage.html`：可视化 HTML 覆盖率报告

设置 `CHECK_RACE=1` 时额外执行 `go test -race -count=1 ./...` 并写入 `test-output/logs/race.log`。

CI（`.github/workflows/ci.yml`）在 Ubuntu 上执行 `gofmt`、`go vet`、`go test -race ./...`。

## 4. 规划中的专项测试

- SCPI 解析器测试数据集扩展：增加其他厂商章节格式、多列版面、表格参数与更多手册笔误样本。
- AI 意图 JSON 结构校验测试：非法 JSON、未知动作 ID、参数越界、高风险动作未确认等拒绝路径。
- 通信适配器测试：TCP 回环、串口模拟、USBTMC/VISA 能力检测与降级错误。
- 跨平台编译与运行验证：Windows/Linux/macOS × AMD64/ARM64；MuPDF 原生运行时逐平台补齐后验证真实解析运行。
