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

# 格式检查 + go vet + 单元测试 + 跨包覆盖率 + HTML 报告 + stub 适配器测试
bash scripts/verify/check.sh

# 追加 Race Detector 全量测试
CHECK_RACE=1 bash scripts/verify/check.sh

# Fuzz 测试示例（结果写入 test-output/logs/fuzz.log）
go test -run=^$ -fuzz=FuzzParseSyntax -fuzztime=10s ./internal/parser/syntax
go test -run=^$ -fuzz=FuzzParseConfig -fuzztime=10s ./internal/config
go test -run=^$ -fuzz=FuzzCleanText -fuzztime=5s ./internal/parser/layout

# 跨平台编译（宿主目标启用 cgo + MuPDF，其余目标 CGO_ENABLED=0 使用 stub）
bash scripts/build/build-all.sh

# 运行 CLI
go run ./cmd/scpi-cli version
go run ./cmd/scpi-cli validate-config configs/default.json
go run ./cmd/scpi-cli parse-pdf -o ../agent-workspace/analysis/tek-mso-commands.json tests/fixtures/manuals/MSO-Programmer-Manual-077130513.pdf
go run ./cmd/scpi-studio --version
```

也可通过 `make check` / `make build` 调用同一脚本。

`check.sh` 使用 `go test -coverpkg=./... -coverprofile=...` 统计跨包覆盖率，并在 `test-output/coverage/` 生成 `coverage.out`、`coverage-summary.txt`、`coverage.html`；当 cgo 可用时额外以 `CGO_ENABLED=0` 运行 stub 适配器测试。`parse-pdf -o` 使用临时文件 + fsync + 原子重命名写入，且拒绝输出路径与输入 PDF 相同；MuPDF 提取默认限制文件大小 256 MiB、页数 10000 页（见 `mupdf.ExtractOptions`）。

## 3.1 cgo 与 MuPDF 运行时

PDF 提取适配器 `internal/adapter/pdf/mupdf` 在 `cgo` 构建标签下编译 C shim（`extract.c`）并通过 MuPDF C API 提取页面文本布局与 PDF 大纲；在 `CGO_ENABLED=0` 时使用 `stub.go`，`Extract` 返回 `mupdf.ErrUnavailable`。

- **C 编译器**：本机已安装 w64devkit（MinGW-w64，GCC 16.2）到 `C:\config\w64devkit`。脚本自动探测该路径，也可用 `MINGW_BIN` 覆盖。
- **运行时目录**：`<workspace>/runtimes/mupdf/<goos>/<goarch>/{include,lib}`。当前 `windows/amd64` 已配置：
  - `include/mupdf/**`：MuPDF 头文件（1.28.2）
  - `lib/mupdfcpp64.dll`：MuPDF 原生库（来源：本机 Python 3.13 的 PyMuPDF 1.28.2 wheel 自带库，许可见同目录 `LICENSE.txt`）
  - `lib/libmupdf.a`：由 `dlltool` 从 DLL 导出表生成的 MinGW 导入库
- `check.sh` 检测到编译器和运行时后自动导出 `CGO_ENABLED=1`、`CGO_CFLAGS=-I<runtime>/include`、`CGO_LDFLAGS=-L<runtime>/lib`，并把运行库目录加入 `PATH`（Linux/macOS 对应 `LD_LIBRARY_PATH`/`DYLD_LIBRARY_PATH`）；否则回退为 `CGO_ENABLED=0`。
- `build-all.sh` 仅对宿主目标（当前 `windows/amd64`）启用 cgo，并把运行时 DLL 复制到 `build-output/windows/amd64/`；其余交叉目标为 stub 版本，无法解析 PDF。
- `mupdfcpp64.dll` 依赖 MSVC 运行库（`MSVCP140.dll`、`VCRUNTIME140*.dll`），目标机器缺少时需安装 Visual C++ Redistributable；其他平台需准备对应的 MuPDF 原生库并放入 `runtimes/mupdf/<os>/<arch>`。

### 解析规则

当前内置规则集 `TektronixMSO`（`internal/parser/section/rules.go`）：通过 PDF 大纲定位 `Commands listed in alphabetical order` 章节页范围；以字体 `ArialNarrow,Bold` 且字号 ≥14 识别命令标题（合并折行标题，解析 `(Query Only)` / `(No Query Form)` 后缀）；以同字体字号 11.4–13.5 识别 `Group`、`Syntax`、`Arguments`、`Examples`、`Returns`、`Related Commands`、`Conditions` 小节标签。语法解析支持折行合并、`{}`/`[]`/`|` 枚举、`<NRx>`/`<QString>` 等占位符、参数描述与范围提取、引号字面量与逗号多参数。新增厂商时扩展 `section.Rules` 与必要的语法容错，不要在主流程中硬编码厂商判断。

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

Energy WV（WebView 与窗口）、VISA、Serial/USBTMC 等原生依赖需要各自平台的 C 工具链与运行库；引入前必须分别验证 Windows（MinGW/MSVC）、Linux（GCC）、macOS（Clang，含 Intel 10.15 目标）以及 ARM64 的编译与运行兼容性，并按 `runtimes/{energy,mupdf,visa}` 组织原生运行库。当前本机已通过 w64devkit 验证 Windows/amd64 的 cgo 构建；MuPDF 其他平台运行库待补充。
