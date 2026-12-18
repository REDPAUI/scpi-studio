# 测试策略

## 1. 分层

| 层级 | 位置 | 关注点 |
| --- | --- | --- |
| 单元测试 | 各包 `*_test.go` | 配置解析/迁移/校验、日志级别与输出、应用生命周期、CLI 命令、模拟传输行为 |
| 集成测试 | `tests/integration/` | 跨包协作，如 domain 契约与模拟传输 |
| 端到端测试 | `tests/e2e/` | 桌面应用与 CLI 的完整流程（待桌面层实现后补充） |
| 兼容性验证 | `tests/compatibility/` 与 `scripts/build/build-all.sh` | 各目标平台交叉编译与实机验证记录 |
| 解析器数据集 | `tests/fixtures/` | 后续 SCPI 手册解析样例与期望输出 |
| 模拟环境 | `tests/mocks/` | 脚本化仪器传输（响应用例、错误注入、命令记录） |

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

该脚本依次执行 `gofmt` 检查、`go vet ./...`、`go test -count=1 -covermode=atomic -coverprofile=...`，并生成：

- `test-output/unit/test.log`：测试输出
- `test-output/coverage/coverage.out`：覆盖率原始数据
- `test-output/coverage/coverage-summary.txt`：按函数与总覆盖率汇总

CI（`.github/workflows/ci.yml`）在 Ubuntu 上执行 `gofmt`、`go vet`、`go test -race ./...`。

## 4. 规划中的专项测试

- SCPI 解析器测试数据集：覆盖多厂商章节格式、参数范围、枚举、查询/设置命令、冲突定义。
- AI 意图 JSON 结构校验测试：非法 JSON、未知动作 ID、参数越界、高风险动作未确认等拒绝路径。
- 通信适配器测试：TCP 回环、串口模拟、USBTMC/VISA 能力检测与降级错误。
- 跨平台编译与运行验证：Windows/Linux/macOS × AMD64/ARM64。
