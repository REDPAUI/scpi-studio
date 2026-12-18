# 平台兼容性矩阵

记录工具链目标、交叉编译结果与实机运行验证状态。**目标平台支持状态以实际验证结果为准。**

## 1. 验证环境

| 项目 | 值 |
| --- | --- |
| 验证日期 | 2026-12-18 |
| 宿主平台 | Windows 10.0.26300 (amd64) |
| Go 工具链 | go1.27.3 windows/amd64（位于 `C:\config\go`） |
| CGO | `CGO_ENABLED=0`（当前仅标准库依赖，无原生库） |
| 构建命令 | `bash scripts/build/build-all.sh` |
| 构建日志 | `test-output/compatibility/cross-compile.log` |

## 2. 目标矩阵

| 目标系统 | 架构 | 最低目标 | GOOS/GOARCH | 编译结果 | 实机运行验证 |
| --- | --- | --- | --- | --- | --- |
| Windows | AMD64 | Windows 10 | `windows/amd64` | 通过 | **部分通过**：宿主实机运行 `--version`、`scpi-cli version`、`validate-config`、启动日志正常；未测试 ARM64 与桌面 GUI |
| Windows | ARM64 | Windows 10 ARM64 | `windows/arm64` | 通过 | 未验证（无设备） |
| Linux | AMD64 | Ubuntu 22.04 LTS | `linux/amd64` | 通过 | 未验证（无环境） |
| Linux | ARM64 | Ubuntu 22.04 LTS | `linux/arm64` | 通过 | 未验证（无环境） |
| macOS | Intel x86_64 | macOS 10.15 | `darwin/amd64` | 通过 | 未验证（无设备）；最低系统版本需在实机确认 |
| macOS | Apple Silicon | macOS 11.0 | `darwin/arm64` | 通过 | 未验证（无设备） |
| macOS | Universal | — | 合并 amd64 + arm64 | 未生成 | 未验证（需在 macOS 上用 `lipo` 合并，当前未执行） |

产物路径：`build-output/<windows|linux|macos>/<amd64|arm64>/scpi-studio[.exe]` 与 `scpi-cli[.exe]`。

## 3. 当前限制与说明

- 当前产物为纯 Go 程序（配置、日志、生命周期、CLI、模拟传输），尚未引入 Energy WV、MuPDF、VISA 等 CGO/原生依赖。
- 引入原生依赖后必须重新验证全部目标平台（包括工具链要求、动态库加载路径、签名与打包）。
- 交叉编译通过仅代表代码可针对该平台构建，不代表已在目标平台运行通过。
- 本机未检测到 C 编译器（`gcc`），因此 Phase 1 不包含任何需要 CGO 的组件。
