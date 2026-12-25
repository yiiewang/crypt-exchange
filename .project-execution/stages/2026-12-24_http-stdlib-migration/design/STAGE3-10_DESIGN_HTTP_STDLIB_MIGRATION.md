# STAGE3-10_DESIGN_HTTP_STDLIB_MIGRATION.md — 移除 echo v3、迁移标准库 net/http 设计

> Deliverable ID：`HTTP-02` · Stage ID：`stage3-10` · 版本：V1 · 日期：2026-12-24
> 类型：`DESIGN`（**RETROSPECTIVE DESIGN**：用户同轮授权设计与实施，本文件在实施同时编写并如实标记）
> 输入：用户 2026-12-24 选择「移除 echo，改用标准库」并指令进入设计与实施；2026-12-24 依赖与漏洞检查（19 项 alerts）

## 首屏摘要（面向人）

- **一句话结论**：用 Go 1.22+ 标准库 `net/http.ServeMux` 方法/路径模式替代 echo v3 的 3 个路由，移除 `echo` 依赖并清空 `go.mod` 全部第三方依赖，保持现有 HTTP 接口状态码/JSON 响应契约不变。
- **当前状态**：设计与实现已完成，`go test ./... -count=1`、`go vet ./...` 通过；待独立审查与用户验收。
- **需要你做什么**：确认验收；Commit/Push 需另行授权。
- **关键要点**：
  1. 变更范围：`server.go`（路由注册/ServeMux）、`main.go`（handler 签名 `http.ResponseWriter, *http.Request`、`writeJSON`、`PathValue`）、测试 helper 适配；Engine/Ledger/WAL/HTTP 业务语义不变。
  2. 兼容性：路由 GET `/book/{market}`、POST `/order`、DELETE `/order/{id}`；常规 JSON 响应 `Content-Type: application/json; charset=UTF-8` 与紧凑 encoder 行为保持一致（不实现 echo 的 `?pretty` 缩进、`Encode` 错误不向上返回）；新增 404/405（含 `Allow` 头）/嵌套路径/trailing slash 路由行为测试。
  3. 依赖：`go.mod` 零第三方 require；`go.sum` 删除；移除 echo 间接引入的 `x/crypto`、`x/net`、`gommon`、`fasttemplate` 等。
  4. 行为边界变化（如实披露）：移除 `httpErrorHandler` 与 `isContextError` 包装；未匹配路由/方法由 ServeMux 返回标准 404/405（405 带 `Allow` 头）；context 取消/超时不再走 echo 错误包装（旧实现返回 error 经自定义 handler 仅打印、响应 200 空体），现落入 `errorResponse` 默认分支返回 `400 {"msg":"context canceled" | "context deadline exceeded"}`；ServeMux `GET` 模式同时匹配 `HEAD`，并可能对含 `//`/`.`/`..` 的路径返回 301 clean-path 重定向（未单独测试）。
- **未决问题 / 风险**：GitHub Dependabot 告警清除需推送后重新扫描确认；`echo` 中间件/错误处理器特性不再可用（当前代码未使用）。

## 1. 目标与非目标

- 目标：移除 `github.com/labstack/echo v3.3.10+incompatible`（CVE-2026-55677，无补丁），消除由其引入的 `golang.org/x/crypto`（15 项）与 `golang.org/x/net`（3 项）间接依赖告警；保持 HTTP 契约。
- 非目标：不新增 HTTP 功能、不改错误码映射、不改 Engine 提交/幂等语义、不做部署。

## 2. 现状与依赖链（2026-12-24 只读检查）

- echo v3.3.10：1 high（`GHSA-vfp3-v2gw-7wfq`，`%2F` 编码绕过静态文件访问控制；无补丁）。
- `go mod why`：`x/crypto`、`x/net` 来自 echo 的 `golang.org/x/crypto/acme/autocert` 与 `x/net/idna`；当前代码未使用 ACME/静态文件/中间件。
- 测试引用：仅 `main_test.go`/`server_test.go` 使用 `newTestServer`/`newEchoWithExchange`/`doHTTP` helper。

## 3. 设计

| 项 | 迁移前（echo v3） | 迁移后（stdlib） |
|---|---|---|
| 路由 | `e.GET("/book/:market")`、`e.POST("/order")`、`e.DELETE("/order/:id")` | `mux.HandleFunc("GET /book/{market}")`、`POST /order`、`DELETE /order/{id}`（Go 1.22+ 模式） |
| 参数 | `c.Param("market")` / `c.Param("id")` | `r.PathValue("market")` / `r.PathValue("id")` |
| 请求/上下文 | `c.Request()` | `r`（`r.Body`/`r.Header`/`r.Context()`） |
| JSON 响应 | `c.JSON(status, payload)`（支持 `?pretty`，返回 Encode error） | `writeJSON(w, status, payload)`：`Content-Type: application/json; charset=UTF-8` + `json.NewEncoder(w).Encode`（始终紧凑，忽略 Encode error） |
| 错误响应 | `writeEngineError(c, err)`：context 取消返回 error；其余写 JSON | `writeEngineError(w, err)`：直接写 JSON 状态码/msg；context 取消落入 default → 400 msg |
| 404/405 | echo 默认/自定义 error handler（仅打印） | `ServeMux` 标准 404/405（405 带 `Allow`） |
| 依赖 | echo + 8 个间接依赖 | 无第三方 require、无 `go.sum` |

## 4. 测试设计

- 既有全量测试（`go test ./... -count=1`、`-race`）验证所有订单/撤单/订单簿/幂等/持久化/Engine/Server 行为不变。
- 新增 `TestHTTPRouterNotFoundAndMethodNotAllowed`：验证未知路由 404、`PUT /order` 405、`POST /book/ETH` 405、`/book/ETH/extra` 404、`/book/ETH/` 404。
- 静态检查：`go vet ./...`、`gofmt -l`、`go mod tidy` 后 `go.mod` 仅含 module/go 指令、无 `echo`/`go.sum` 引用。

## 5. 风险与回滚

- 风险：ServeMux 的 404/405 响应体格式与 echo 不同（纯文本）；当前客户端/测试未依赖该格式；如外部依赖旧格式需另行兼容。
- 风险：路径匹配细节（encoded slash、trailing slash）与 echo 不完全一致；新增测试固定当前行为。
- 回滚：恢复 `go.mod`/`go.sum` 与旧版 `*_test.go` helper；本次改动集中于 6 个文件（+ 新增路由测试）。

## 6. 结论

方案简单、风险低、可彻底清除 19 项依赖告警；按用户选择执行标准库迁移。

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 新建设计（与实施同轮，标记 RETROSPECTIVE DESIGN） | 用户 2026-12-24 选择移除 echo 并授权设计与实施 | HTTP 依赖整改方案 | 待独立审查与用户验收 |
| V2 | 2026-12-24 | 按独立复审 NB-01/02/03 修正披露：context 取消响应差异、`writeJSON` 与 echo `c.JSON` 细节差异、ServeMux `HEAD`/clean-path 行为与 405 `Allow` 测试 | 独立复审 CONDITIONAL PASS（0 BLOCKING，4 NON-BLOCKING） | 设计文档准确性 | 待用户验收 |
