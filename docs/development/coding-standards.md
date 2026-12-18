# 编码规范

## 1. 格式与静态检查

- 所有 Go 文件必须通过 `gofmt`；缩进使用 tab。
- 提交前必须通过 `go vet ./...`。
- 脚本使用 `#!/usr/bin/env bash` 与 `set -euo pipefail`。
- 行尾统一 LF（见 `.gitattributes`），编辑器配置见 `.editorconfig`。

## 2. 包与目录

- 遵循 `public` 入口最小化：业务实现放在 `internal/`。
- `internal/domain` 不依赖外部框架或平台实现。
- 接口定义在消费方或 domain 层，适配器实现接口；编译期用 `var _ Interface = (*Impl)(nil)` 断言。
- 平台相关文件使用 `_windows.go`、`_linux.go`、`_darwin.go` 或 `//go:build` 标签。

## 3. 错误处理

- 使用 `%w` 包装底层错误并补充上下文（文件路径、字段名、出错值、操作名）。
- 配置校验累积所有问题后用 `errors.Join` 一次性返回，避免逐个修复重试。
- 在系统边界（配置文件、外部输入、外部服务）做校验；内部调用直接信任。

## 4. 配置与日志

- 新增配置字段必须同步更新 `internal/config`、`schemas/config.schema.json`、`configs/default.json`，并补充测试。
- 日志通过 `internal/logging` 创建，使用结构化属性（`slog.String`、`slog.Int` 等），不在消息中拼接变量。
- 每个模块使用独立的 `component` 字段值。

## 5. 测试

- 单元测试与被测包同目录，文件名 `*_test.go`；测试数据放 `tests/fixtures/`。
- 模拟实现放 `tests/mocks/`；跨模块测试放 `tests/integration/`。
- 表驱动测试优先；错误测试断言错误信息包含关键上下文。
- 测试不得依赖真实仪器、网络或本机外部状态。

## 6. 注释与文档

- 代码注释解释“为什么”与隐含约束，不复述代码行为。
- 导出符号按需提供简洁文档注释。
- 架构或流程变更同步更新 `docs/` 对应文档与 `AGENTS.md` 中的状态说明。
