# STAGE3-10_TEST_REPORT_HTTP_STDLIB_MIGRATION.md — HTTP 标准库迁移测试报告（HTTP-04）

> Deliverable ID：`HTTP-04` · Stage ID：`stage3-10` · 版本：V1 · 日期：2026-12-24
> 类型：`TEST_REPORT` · Status：`SUBMITTED`

## 首屏摘要（面向人）

- **一句话结论**：迁移后全量测试（含 race）与 vet 全部 PASS，新增路由 404/405 行为测试通过，`go.mod` 无第三方依赖。
- **当前状态**：测试已完成；未提交。
- **需要你做什么**：查看结果并确认验收/提交。
- **关键要点**：既有 HTTP 契约测试（下单/撤单/订单簿/错误/精度/幂等/关闭顺序）全部通过；新增路由边界测试通过；无 echo 残留引用。
- **未决问题 / 风险**：GitHub Dependabot 重新扫描需推送后确认。

## 环境

- 仓库 `/data/workspace/crypt-exchange`，分支 `stage3-design`，基线提交 `673cc28` + 未提交迁移工作区
- `go1.24.13`、`Linux 5.4.241-1-tlinux4-0017.12 x86_64`

## 实际执行结果

| 命令 | 结果 |
|---|---|
| `go build ./...` | 退出码 0 |
| `go vet ./...` | 退出码 0 |
| `go test ./... -count=1` | 全部 PASS（root/domain/engine/ledger/matching/wal；scripts/fault 无测试文件） |
| `go test -race -count=1 ./...` | 全部 PASS（root 18.6s / engine 23s 级，见实际输出） |
| `gofmt -l main.go server.go main_test.go server_test.go` | 无输出 |
| `go mod tidy` | `go.mod` 仅 `module`/`go`；无 `go.sum` |
| `grep -rn "echo" --include='*.go' .` | 仅剩注释中说明（无 echo import/调用） |

## 新增测试

`TestHTTPRouterNotFoundAndMethodNotAllowed`：`GET /unknown` 404、`PUT /order` 405 且 `Allow` 包含 `POST`、`POST /book/ETH` 405、`GET /book/ETH/extra` 404、`GET /book/ETH/` 404。

## 未覆盖

- Dependabot 告警清零：需推送后 GitHub 扫描确认（`UNKNOWN`）。
- 高并发/长时间负载：未新增压测（超出本任务范围）。
- 外部客户端对 404/405 响应体格式的依赖：未验证（旧 echo 自定义错误处理器也不写 JSON）。
- context 取消/超时响应体：未单独测试；代码路径为 `errorResponse` 默认 400 + `context canceled`/`context deadline exceeded`（旧实现经 echo 自定义 handler 为 200 空体，行为已变化并在实施报告披露）。
- ServeMux `HEAD` 自动匹配与 clean-path 301 重定向：未单独测试。

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 新建测试报告 | 用户 2026-12-24 选择移除 echo 并授权设计与实施 | 测试证据 | 待独立审查与用户验收 |
| V2 | 2026-12-24 | 补充 `Allow` 头断言说明、context 取消响应未覆盖项、HEAD/clean-path 未覆盖项 | 独立复审 NB-01/03 | 测试报告完整性 | 待用户验收 |
