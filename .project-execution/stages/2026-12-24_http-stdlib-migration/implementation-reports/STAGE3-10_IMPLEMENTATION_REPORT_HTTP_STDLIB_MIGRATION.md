# STAGE3-10_IMPLEMENTATION_REPORT_HTTP_STDLIB_MIGRATION.md — HTTP 标准库迁移实施报告（HTTP-03）

> Deliverable ID：`HTTP-03` · Stage ID：`stage3-10` · 版本：V1 · 日期：2026-12-24
> 类型：`IMPLEMENTATION_REPORT` · Status：`SUBMITTED`

## 首屏摘要（面向人）

- **一句话结论**：已移除 echo v3，HTTP 路由改用标准库 `net/http.ServeMux`；`go.mod` 第三方依赖清零，`go.sum` 删除；全量测试与 vet 通过。
- **当前状态**：实现完成，待独立审查与用户验收；未提交。
- **需要你做什么**：确认验收；Commit/Push 需另行授权。
- **关键要点**：修改 `server.go`、`main.go`、`main_test.go`、`server_test.go`、`go.mod`，删除 `go.sum`；新增路由 404/405 行为测试。
- **未决问题 / 风险**：Dependabot 告警需推送后 GitHub 重新扫描确认。

## 变更内容

| 文件 | 变更 |
|---|---|
| `server.go` | `registerRoutes(*http.ServeMux, *Exchange)` 使用 `GET /book/{market}`、`POST /order`、`DELETE /order/{id}`；`serveListener` 使用 `http.NewServeMux`；移除 echo import |
| `main.go` | handler 签名改为 `(w http.ResponseWriter, r *http.Request)`；`c.JSON` → `writeJSON`；`c.Param` → `r.PathValue`；`c.Request()` → `r`；移除 echo import、`httpErrorHandler`、`isContextError`；`writeEngineError(w, err)` 直接写 JSON（注意：context 取消/超时现由 default 分支返回 400 `context canceled`/`context deadline exceeded`，旧实现经自定义 handler 仅打印并返回 200 空体） |
| `main_test.go` | helper 改为 `http.Handler`/`http.NewServeMux`；`newEchoWithExchange` → `newHTTPHandlerWithExchange`；新增 `TestHTTPRouterNotFoundAndMethodNotAllowed`（含 405 `Allow` 头断言） |
| `server_test.go` | helper 名称同步 |
| `go.mod` | 移除 echo 及全部间接依赖，仅保留 `module`/`go` |
| `go.sum` | 删除（无第三方依赖） |

## 验证（实际执行）

```text
go build ./...              -> OK
go vet ./...                -> OK
go test ./... -count=1      -> root/domain/engine/ledger/matching/wal 全部 PASS（scripts/fault 无测试文件）
go test -race -count=1 ./... -> PASS（见测试报告）
gofmt -l main.go server.go main_test.go server_test.go -> 无输出
go mod tidy                 -> go.mod 无 require，无 go.sum
```

## 未执行 / 未覆盖

- 独立审查、用户验收、Commit/Push 未执行。
- 推送后 GitHub Dependabot 告警是否清零：待推送后确认（当前 UNKNOWN）。
- echo 特性（中间件、绑定、错误处理器）迁移：当前代码未使用，未覆盖。

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 新建实施报告；记录 6 个文件变更与验证命令 | 用户 2026-12-24 选择移除 echo 并授权设计与实施 | HTTP 层与依赖清单 | 待独立审查与用户验收 |
| V2 | 2026-12-24 | 按复审 NB-01/02 补充披露：context 取消响应差异、`writeJSON` 与 echo `c.JSON` 差异、路由 405 `Allow` 测试 | 独立复审 CONDITIONAL PASS | 文档准确性 | 待用户验收 |
