# 架构总览

## 1. 架构风格

SCPI Studio 采用 **Go 模块化单体 + 分层设计 + 接口驱动适配器 + 任务管理** 的架构，使用统一代码库覆盖 Windows、Linux、macOS 及其 AMD64/ARM64 架构。

```text
Desktop UI (Energy WV / HTML / CSS / JS)
        │  统一 IPC
        ▼
Go Application (internal/app)
        │
        ├── service       业务流程编排
        │     ├── manual      手册解析流程
        │     ├── registry    动作注册表
        │     ├── instrument  仪器会话管理
        │     ├── assistant   AI 意图识别与执行
        │     └── automation  自动化任务
        │
        ├── parser        PDF 布局 / 章节 / SCPI 语法 / 规范化
        ├── domain        核心实体与约束（无外部依赖）
        ├── adapter       mupdf / llamacpp / transport / persistence
        ├── security      参数校验、白名单、风险等级、授权
        ├── task          异步任务、进度、取消、超时
        ├── event         领域事件
        ├── config        配置加载、迁移、校验
        └── logging       结构化日志（log/slog）
```

## 2. 分层与依赖规则

| 层 | 目录 | 职责 | 允许依赖 |
| --- | --- | --- | --- |
| Domain | `internal/domain/{instrument,scpi,action,execution}` | 业务实体、SCPI 定义、动作模型、仪器对象、业务约束 | 仅 Go 标准库与同层包 |
| Service | `internal/service/*` | 编排业务流程，通过接口访问外部能力 | domain、抽象接口、config、logging、task、event |
| Parser | `internal/parser/{layout,section,syntax,normalize}` | PDF 文本结构分析与 SCPI 解析规则 | domain、stdlib |
| Adapter | `internal/adapter/{pdf,llm,transport,persistence}` | MuPDF、llama-server、TCP/Serial/USBTMC/VISA、JSON/文件系统持久化 | 通过实现接口接入上层 |
| Desktop | `internal/desktop/{bridge,platform}` | Energy WV 窗口、WebView、IPC、平台适配 | adapter、service、app |
| Security | `internal/security` | 参数校验、动作白名单、风险等级、执行前校验 | domain、config |
| Task | `internal/task` | 异步任务、进度、取消、超时 | stdlib、event |
| App | `internal/app` | 生命周期装配与启动入口 | config、logging、service（后续） |

核心业务代码不得直接依赖某一操作系统的特定实现。平台差异通过 Go Build Tags 与 `internal/desktop/platform` 隔离。

## 3. 关键数据流

### 3.1 PDF 手册 → 动作注册表

1. 用户导入可复制文本的 SCPI PDF 手册。
2. MuPDF 提取文字与布局数据。
3. `internal/parser` 完成清理、阅读顺序整理、章节定位、SCPI 语法解析与命令规范化。
4. 生成带来源页码与解析依据的原始命令数据，检查重复与冲突。
5. 转换为待审核 JSON 动作定义。
6. 人工审核批准后写入正式动作注册表（JSON + JSON Schema 校验）。

### 3.2 自然语言 → 仪器执行

1. 获取用户自然语言请求与当前仪器已批准的动作列表。
2. 构建结构化提示词并调用 llama-server（Qwen3-0.6B GGUF Q8_0）。
3. Go 侧严格校验模型输出的意图 JSON 结构与动作 ID。
4. 校验参数范围、枚举与类型；检查风险等级与执行授权。
5. 生成最终 SCPI 指令，经仪器通信适配器执行。
6. 记录模型请求、动作决策、执行结果并返回状态。

模型输出、解析错误均不得直接变成可执行指令；已批准动作才能进入自动执行流程。

### 3.3 仪器通信

业务层只依赖 `internal/domain/instrument` 的 `Transport` 契约，具体协议适配器（TCP、Serial、USBTMC、VISA）负责连接、读写、超时与错误映射。测试使用 `tests/mocks/instrumentmock` 的脚本化内存实现。

## 4. 当前实现状态（第一、二阶段）

| 模块 | 状态 |
| --- | --- |
| `cmd/scpi-studio` 入口与生命周期骨架 | 已实现（无 GUI，等待 Energy WV 桌面层） |
| `cmd/scpi-cli` 工具（version / validate-config / parse-pdf） | 已实现 |
| `internal/config` 配置默认值、迁移钩子、校验、Schema | 已实现 |
| `internal/logging` 结构化日志（json/text，stdout/stderr/文件） | 已实现 |
| `internal/app` 生命周期与构建元数据 | 已实现 |
| `internal/domain/instrument` `Transport` 契约 | 已实现 |
| `tests/mocks/instrumentmock` 模拟传输 | 已实现 |
| `internal/domain/scpi` 命令/动作原始数据模型 | 已实现 |
| `internal/adapter/pdf/mupdf` MuPDF cgo 提取适配器（页面文本布局 + 大纲） | 已实现（windows/amd64 运行时；非 cgo 为 stub） |
| `internal/parser/layout` 文本清理、字体样式提取、页眉页脚过滤 | 已实现 |
| `internal/parser/section` 基于大纲与字体样式的命令章节切分（`TektronixMSO` 规则集） | 已实现 |
| `internal/parser/syntax` SCPI 语法/助记符/参数/枚举/范围解析与参数描述关联 | 已实现 |
| `internal/parser/normalize` 规范化 ID、短形式、重复/冲突检测 | 已实现 |
| `internal/parser` 解析编排与命令定义输出 | 已实现 |
| `internal/adapter/persistence/filesystem` 原子文件写入（临时文件 + Sync + Rename） | 已实现 |
| Energy WV 桌面层与 Web 前端 | 待开发 |
| 动作注册表审核流程与待审核动作 JSON 转换 | 待开发 |
| llama-server 推理与意图校验 | 待开发 |
| TCP/Serial/USBTMC/VISA 适配器 | 待开发 |
| Security / Task / Event 模块 | 待开发 |

PDF 解析链路：`mupdf.Extractor.Extract`（默认限制 256 MiB / 10000 页，非 cgo 为 stub）→ `layout.Document`（含大纲）→ `layout.Clean`（清洗非有限坐标/字号）→ `section.Split`（大纲页码越界回退与截断）→ `syntax.ParseLines` / `EnrichParameters` → `normalize.Normalize` → `scpi.ParseResult`（命令定义、重复列表、解析问题列表）。原始命令数据以 JSON 输出（`scpi-cli parse-pdf -o <file>`），保留来源页码与原始语法行，写入采用原子替换且拒绝覆盖输入 PDF。解析结果仅作为待审核原始数据，不包含任何自动执行或自动批准路径。
