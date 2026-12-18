# 平台兼容性矩阵

记录工具链目标、交叉编译结果与实机运行验证状态。**目标平台支持状态以实际验证结果为准。**

## 1. 验证环境

| 项目 | 值 |
| --- | --- |
| 验证日期 | 2026-12-18 |
| 宿主平台 | Windows 10.0.26300 (amd64) |
| Go 工具链 | go1.27.3 windows/amd64（位于 `C:\config\go`） |
| C 编译器 | w64devkit 2.12.1 / GCC 16.2.0 / GNU Make 4.4.1（位于 `C:\config\w64devkit`） |
| MuPDF 运行时 | MuPDF 1.28.2（`runtimes/mupdf/windows/amd64`：头文件、`mupdfcpp64.dll`、MinGW 导入库 `libmupdf.a`） |
| 构建命令 | `bash scripts/verify/check.sh`、`bash scripts/build/build-all.sh` |
| 构建日志 | `test-output/compatibility/cross-compile.log` |

## 2. 目标矩阵

| 目标系统 | 架构 | 最低目标 | GOOS/GOARCH | 编译结果 | 实机运行验证 |
| --- | --- | --- | --- | --- | --- |
| Windows | AMD64 | Windows 10 | `windows/amd64` | **通过（cgo + MuPDF 1.28.2）**；stub 模式亦通过 | **通过（宿主实机）**：CLI、配置校验、`parse-pdf` 完整解析 1770 页样本手册（2429 条命令）；未测试桌面 GUI |
| Windows | ARM64 | Windows 10 ARM64 | `windows/arm64` | 通过（`CGO_ENABLED=0`，stub PDF 提取器） | 未验证（无设备）；无 MuPDF ARM64 运行库 |
| Linux | AMD64 | Ubuntu 22.04 LTS | `linux/amd64` | 通过（`CGO_ENABLED=0`，stub PDF 提取器） | 未验证（无环境）；无 MuPDF 运行库 |
| Linux | ARM64 | Ubuntu 22.04 LTS | `linux/arm64` | 通过（`CGO_ENABLED=0`，stub PDF 提取器） | 未验证（无环境）；无 MuPDF 运行库 |
| macOS | Intel x86_64 | macOS 10.15 | `darwin/amd64` | 通过（`CGO_ENABLED=0`，stub PDF 提取器） | 未验证（无设备）；最低系统版本需实机确认；无 MuPDF 运行库 |
| macOS | Apple Silicon | macOS 11.0 | `darwin/arm64` | 通过（`CGO_ENABLED=0`，stub PDF 提取器） | 未验证（无设备）；无 MuPDF 运行库 |
| macOS | Universal | — | 合并 amd64 + arm64 | 未生成 | 未验证（需在 macOS 上用 `lipo` 合并，当前未执行） |

产物路径：`build-output/<windows|linux|macos>/<amd64|arm64>/scpi-studio[.exe]` 与 `scpi-cli[.exe]`；宿主 `windows/amd64` 目录同时包含 `mupdfcpp64.dll`。

## 3. 当前限制与说明

- **PDF 提取仅在带 cgo + MuPDF 运行时的目标可用**：当前仅 `windows/amd64` 配置了运行时；其他目标以 `CGO_ENABLED=0` 编译为 stub 版本，`parse-pdf` 返回 `mupdf extractor unavailable` 错误，但仍可运行配置、日志、生命周期与模拟传输功能。
- **Windows MuPDF 运行库来源**：`mupdfcpp64.dll` 取自本机 Python 3.13 的 PyMuPDF 1.28.2 wheel，配套头文件来自同 wheel 的 `mupdf-devel`；`libmupdf.a` 由 MinGW `dlltool` 从 DLL 导出表生成；许可见 `runtimes/mupdf/windows/amd64/LICENSE.txt`（AGPL-3.0 / Artifex 商业双许可）。该 DLL 依赖 MSVC 运行库（`MSVCP140.dll`、`VCRUNTIME140_1.dll`、`VCRUNTIME140.dll`），目标机器需安装对应 Visual C++ Redistributable。
- **后续原生依赖**：Energy WV、VISA 等原生库尚未引入；引入后必须重新验证全部目标平台（工具链要求、动态库加载路径、签名与打包）。
- 交叉编译通过仅代表代码可针对该平台构建，不代表已在目标平台运行通过。
- macOS Universal 产物需在 macOS 上使用 `lipo` 合并，当前未生成。
