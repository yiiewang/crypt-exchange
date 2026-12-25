# STAGE3-10_IMPLEMENTATION_REVIEW_HTTP_STDLIB_MIGRATION.md — Stage 3.10（移除 echo v3、迁移标准库 net/http）独立实施审查报告

> **文档性质：INDEPENDENT IMPLEMENTATION REVIEW（独立只读审查）**
>
> - **Task**：Stage 3.10 HTTP 依赖整改（移除 echo v3、迁移标准库 `net/http`）独立实施审查（未参与本次设计、实施与测试）。
> - **独立审查主体 / 方式**：独立 Reviewer agent 编写。该 agent **未参与** Stage 3.10 的方案选择、设计、代码/测试修改、文档编写与测试执行；仅以只读方式核对工作区代码、测试、阶段文档、索引文件与 Git 状态，并独立实际执行构建/静态检查/测试/依赖检查与 echo v3 模块缓存源码核对；**仅创建本报告文件**，未修改任何其他仓库文件，未执行任何 Git 写操作。
> - **审查对象**（当前工作区未提交）：
>   - 代码：`server.go`、`main.go`、`main_test.go`、`server_test.go`、`go.mod`、`go.sum`（已删除）
>   - 阶段文档：`.project-execution/stages/2026-12-24_http-stdlib-migration/` 下 `MANIFEST.md`、`decisions/STAGE3-10_DECISION_RECORD_HTTP_STDLIB_MIGRATION.md`、`design/STAGE3-10_DESIGN_HTTP_STDLIB_MIGRATION.md`（标记 `RETROSPECTIVE DESIGN`）、`implementation-reports/STAGE3-10_IMPLEMENTATION_REPORT_HTTP_STDLIB_MIGRATION.md`、`test-reports/STAGE3-10_TEST_REPORT_HTTP_STDLIB_MIGRATION.md`
>   - 索引更新：`.project-execution/project-management/STAGES.md`、`.project-execution/project-management/IMPLEMENTATION_STATUS.md`、`CHANGELOG.md`
> - **审查日期**：2026-12-25（环境时钟 `2026-12-25T08:09:14Z` / `2026-12-25T16:09:14+0800`）。
> - **范围与限制**：只读检查并只读执行验证命令（`go mod tidy` 使用 `-diff` 只读形式，避免改写依赖文件）；未修改生产代码、测试、既有报告或索引，未执行 Commit/Push/Reset/Checkout/Stash/Clean 等 Git 写操作；未联网核实 Dependabot/漏洞告警平台状态。唯一写入为本报告文件。

---

## 首屏摘要（面向人）

- **一句话结论**：核心迁移实现正确：3 条业务路由（`GET /book/{market}`、`POST /order`、`DELETE /order/{id}`）、`r.PathValue` 参数、请求体严格 JSON 解码（`UseNumber` + 尾随 token 拒绝）、业务状态码与 `msg` JSON 响应、`errorResponse` 映射均与迁移前等价；`go.mod` 第三方依赖清零、`go.sum` 已删除；全量测试/vet/race/gofmt/`go mod tidy -diff` 全部通过；`Engine`/`Ledger`/`WAL`/`domain`/`matching` 零改动；`MANIFEST.md` 哈希表与文件 SHA-256 逐项匹配。**未发现 BLOCKING 问题**；发现 4 项 NON-BLOCKING 问题：context 取消分支删除后的可观察 HTTP 行为变化（旧：返回 error 交 echo 自定义 handler 仅打印、响应 200 空体；新：400 JSON）未在报告中被明确披露且无测试；`writeJSON` 相对 echo `c.JSON` 丢失 `?pretty` 缩进行为但文档称 encoder 行为一致；路由边界测试未断言 `Allow` 头/未覆盖设计声称的 encoded slash 与新增的 HEAD 匹配行为；`STAGES.md` 首屏与 `README.md` 存在陈旧表述。结论：**`CONDITIONAL PASS`**（核心实现 PASS；建议在验收/提交前补齐披露与文档一致性）。
- **状态**：`CONDITIONAL PASS`（条件见 §6；不构成用户验收，不授权 Commit/Push）。
- **用户需要做什么**：知悉结论与 4 项 NON-BLOCKING 问题；决定是否要求在验收/提交前修正文档披露（NB-01～04）与可选补测；Commit/Push 由你另行授权。
- **关键要点**：
  1. **行为兼容性（业务路径）PASS**：`server.go:25-29` 的 ServeMux 模式、`main.go:345/388` 的 `r.PathValue`、`main.go:215-227` 的 JSON 解码逻辑（`UseNumber`、第二段 `Decode` 必须为 `io.EOF`）与迁移前逐行等价；`errorResponse`（`main.go:156-173`）分支未变；`writeJSON`（`main.go:30-34`）的 `Content-Type: application/json; charset=UTF-8`、先 `WriteHeader` 后 `json.NewEncoder(w).Encode`（带尾随换行）与 echo v3 `c.JSON` 核心行为一致。
  2. **context 取消分支（NB-01）**：旧 `writeEngineError` 对 `context.Canceled/DeadlineExceeded` 返回 error 给 echo，旧自定义 `httpErrorHandler` 仅 `fmt.Println(err)` 不写响应（实际 HTTP 200 空体）；新实现移除该分支，落入 `errorResponse` 默认分支，返回 `400 {"msg":"context canceled"}` / `{"msg":"context deadline exceeded"}`。设计/实施报告只写了“移除 `httpErrorHandler` 与 `isContextError` 包装”，未说明旧/新可观察状态码与响应体差异；测试报告未将其列入未覆盖，也无测试。属文档披露与测试覆盖不足，非交易/账务语义问题。
  3. **路由边界**：新增 `TestHTTPRouterNotFoundAndMethodNotAllowed`（`main_test.go:118-136`）真实断言 5 个场景（未知 404、`PUT /order` 405、`POST /book/ETH` 405、`/book/ETH/extra` 404、`/book/ETH/` 404）并 PASS；但未断言 405 的 `Allow` 头，也未测试设计 §5 提到的 encoded slash（`%2F`）；Go 1.22+ ServeMux 的 `GET` 模式同时匹配 `HEAD`、以及 path clean 301 重定向行为未在文档/测试中体现（旧 echo 对 HEAD 为 405→仅打印→200 空体）。
  4. **依赖与范围**：`go.mod` 仅 `module`/`go 1.23.3`、零第三方 require；`go.sum` 不存在；`go list -m all` 仅本项目；`go mod tidy -diff` 退出码 0 无差异；代码中 `echo` 仅剩 2 处说明性注释（`main.go:29`、`server.go:24`）；`git diff --name-only` 仅 9 个已跟踪文件（代码/测试/go.mod/go.sum/3 个索引），`engine`/`ledger`/`wal`/`domain`/`matching` 零改动。
  5. **实际验证**：`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race -count=1 ./...`、`gofmt -l`、`git diff --check` 全部退出码 0；`MANIFEST.md:137-141` 的 5 个文件 SHA-256 与现场 `sha256sum` 完全一致；`RETROSPECTIVE DESIGN` 标记诚实且显式；Dependabot 清零在全部文档中如实标为推送后 `UNKNOWN`。

---

## 1. 独立性声明

- 本次审查由未参与 Stage 3.10 方案选择、设计、实施、测试编写与测试执行的独立 Reviewer agent 完成。
- 全部结论基于只读检查工作区代码/文档/Git 状态与独立执行命令的现场输出；未以实施报告或测试报告的自述作为证据（对 echo v3 旧行为的结论另行读取本机 Go 模块缓存中的 `echo@v3.3.10+incompatible` 源码核对，见 §3 命令 #13）。
- 未修改任何被审查代码、测试、阶段文档或索引文件；唯一写入为创建本报告文件；未执行任何 Git 写操作（无 add/commit/push/reset/checkout/stash/clean）。

---

## 2. 审查对象与 SHA-256

| 编号 | 输入文件 / 对象 | 独立核实 SHA-256 / 值 |
|---|---|---|
| IN-01 | `server.go` | `8ecd7870e05e2414ebe2e828f1506c2ca255f8407e0f338d6d6ab23c2ad6cd83` |
| IN-02 | `main.go` | `bc2d5fc55afe69e786a36e35f4727583bd29bf5b09383f9ff5241c2d8c198b4f` |
| IN-03 | `main_test.go` | `1c130c270dc2efdd3e5980a52ab2f955142f946bac88883b1f0bdbd31cb72d4c` |
| IN-04 | `server_test.go` | `44a618fdb22b749bebf789d0b712f7d066b9745cda22360f131ef6a31c83efbf` |
| IN-05 | `go.mod` | `cd8d694338d2198cfc97c3ec645b224743b8a3bfdadcdeacf9eb5bd290f908d2` |
| IN-06 | `go.sum`（已删除） | 不存在（`ls` 报 No such file；`git status` 显示 `D go.sum`） |
| IN-07 | `.project-execution/stages/2026-12-24_http-stdlib-migration/MANIFEST.md` | `179f97aa4bf53a09cadeee99dce61499a57b2c0c5de0f72d76ffa039d3b6a5d9` |
| IN-08 | `.../decisions/STAGE3-10_DECISION_RECORD_HTTP_STDLIB_MIGRATION.md` | `4556bff315dcce8ceb25130d5f0d05f59cf2d87ae9c7973e69e84f14cedcbe56` |
| IN-09 | `.../design/STAGE3-10_DESIGN_HTTP_STDLIB_MIGRATION.md` | `e273bf96b669bd348d00aa5ace11e6f9fea7c38cbfd1db34dee00404217570c4` |
| IN-10 | `.../implementation-reports/STAGE3-10_IMPLEMENTATION_REPORT_HTTP_STDLIB_MIGRATION.md` | `08a6264ee0316415886cabe05ae36c9a32b25e540ebaab4ad7723256dc990610` |
| IN-11 | `.../test-reports/STAGE3-10_TEST_REPORT_HTTP_STDLIB_MIGRATION.md` | `0e41d8fb64361e78e2911b261571e16c61c3c3c26acec40383cf1a4a28fc2375` |
| IN-12 | `.project-execution/project-management/STAGES.md` | `57acac0fe38ff4acc3f08771b51642fd9efdf33aceeef3c677a70f37cb5f6435` |
| IN-13 | `.project-execution/project-management/IMPLEMENTATION_STATUS.md` | `d1da9a319e0b5def25028c437d1fe22e84d8f58d77d3bb8a0b46ee37da961a70` |
| IN-14 | `CHANGELOG.md` | `83815ed27b18efbcc3bbae602ae34ab552e12ae25171253a25ff90f7edb9ae6b` |
| IN-15 | 分支 / HEAD | `stage3-design` / `673cc280f26d83f9dc6f1d9ffca0ed48b86fd917` |

- 独立复核 `MANIFEST.md:137-141`「变更文件哈希（迁移后）」5 行（`server.go`、`main.go`、`main_test.go`、`server_test.go`、`go.mod`）与表中 IN-01～IN-05 逐字符一致。
- 审查前工作区（`git status --short --untracked-files=all`）：`M` 5 个代码/依赖文件（`main.go`、`main_test.go`、`server.go`、`server_test.go`、`go.mod`）+ `D go.sum` + `M` 3 个索引文件（`STAGES.md`、`IMPLEMENTATION_STATUS.md`、`CHANGELOG.md`）；`??` 仅 Stage 3.10 阶段目录 5 个文档；无已暂存改动，无其他未跟踪文件。

---

## 3. 实际执行的命令与结果摘要

| # | 命令（均在 `/data/workspace/crypt-exchange`） | 退出码 | 实际结果 |
|---|---|---|---|
| 1 | `git status --short --untracked-files=all` | 0 | 如上：9 个已跟踪改动（含 `D go.sum`）+ Stage 3.10 的 5 个 `??` 文档；无暂存改动 |
| 2 | `git diff --name-only`；`git diff --stat` | 0 | 仅 `.project-execution/project-management/IMPLEMENTATION_STATUS.md`、`STAGES.md`、`CHANGELOG.md`、`go.mod`、`go.sum`、`main.go`、`main_test.go`、`server.go`、`server_test.go`；`engine`/`ledger`/`wal`/`domain`/`matching` 无改动 |
| 3 | `sha256sum` 上述代码/文档/索引文件 | 0 | 与 §2 表一致；`MANIFEST.md` 5 行哈希全部匹配 |
| 4 | `go build ./...` | 0 | `BUILD_OK`，无输出错误 |
| 5 | `go vet ./...` | 0 | 无输出 |
| 6 | `go test ./... -count=1`（另 `-v` 全量输出至 `/tmp/stage310_review_test_full.log`） | 0 | `ok root 1.373s / domain 0.005s / engine 3.520s / ledger 0.221s / matching 0.037s / wal 0.530s`；`scripts/fault/harness`、`scripts/fault/vminit` 为 `[no test files]`；`--- PASS: TestHTTPRouterNotFoundAndMethodNotAllowed (0.04s)` |
| 7 | `go test -race -count=1 ./...` | 0 | `ok root 3.753s / domain 1.030s / engine 9.137s / ledger 1.796s / matching 1.200s / wal 3.533s`；无 DATA RACE；全体 PASS |
| 8 | `gofmt -l main.go server.go main_test.go server_test.go`；`gofmt -l .` | 0 | 均无输出 |
| 9 | `go mod tidy -diff`（只读检查，避免改写 `go.mod`） | 0 | 无输出（当前 `go.mod` 已 tidy）；`ls go.sum` 报不存在 |
| 10 | `go list -m all` | 0 | 仅 `github.com/cloakscn/crypto-exchange`（无第三方模块） |
| 11 | `grep -rn "echo" --include='*.go' .`；`grep -rn "isContextError\|httpErrorHandler" --include='*.go' .` | 0 / 1 | 仅 2 处注释：`main.go:29`、`server.go:24`；`isContextError`/`httpErrorHandler` 无代码残留（exit 1 为无匹配） |
| 12 | `git diff --check` | 0 | 无输出（无空白/冲突标记问题） |
| 13 | 只读核对 echo v3 源码：`$(go env GOMODCACHE)/github.com/labstack/echo@v3.3.10+incompatible` 的 `echo.go`、`context.go`、`router.go`；`httptest.NewRecorder` 源码 | 0 | echo `ServeHTTP` 在 handler 返回 error 时仅调用 `e.HTTPErrorHandler(err, c)`（`echo.go:593-595`）；旧 `httpErrorHandler` 仅 `fmt.Println(err)` 不写响应；`httptest.NewRecorder` 默认 `Code: 200`（`recorder.go:51-57`）。`c.JSON` 设置 `MIMEApplicationJSONCharsetUTF8`（`echo.go:149,168` = `application/json; charset=UTF-8`）、先 `WriteHeader` 后 `Encode`，并会因 `?pretty` 查询参数或 Debug 启用 2 空格缩进（`context.go:427-443`）；`writeContentType` 仅在 header 为空时设置（`context.go:210-215`） |
| 14 | 环境核对：`go version`、`uname -srmo` | 0 | `go version go1.24.13 linux/amd64`；`Linux 5.4.241-1-tlinux4-0017.12 x86_64 GNU/Linux`；与测试报告 `:17` 一致 |

**未执行 / 未声称**：未联网核实 GitHub Dependabot 告警是否清零（保持 `UNKNOWN`）；未做真实外部客户端兼容性测试；未执行 Git 写操作；未修改任何被审查文件（本报告除外）。

---

## 4. 逐项核验

### 4.1 行为兼容性

| 核验项 | 结论 | 独立核实证据 |
|---|---|---|
| 3 条路由注册 | **一致** | `server.go:25-29`：`GET /book/{market}`、`POST /order`、`DELETE /order/{id}` 对应旧 `e.GET("/book/:market")`、`e.POST("/order")`、`e.DELETE("/order/:id")`（`git diff server.go`）；`serveListener` 使用 `http.NewServeMux()` + `http.Server{Handler: mux}`（`server.go:62-65`），与旧 echo handler 等价承载 |
| 路径参数 | **一致** | `handleGetBook` 使用 `r.PathValue("market")`（`main.go:345`）、`cancelOrder` 使用 `r.PathValue("id")`（`main.go:388`），对应旧 `c.Param`；`TestStage36HTTPCancelOrderIDParseBoundaries` 等既有测试通过 |
| 请求体 JSON 解码 | **一致** | `main.go:215-227` 与旧代码 diff 显示仅 `c.Request().Body`→`r.Body`、响应写法变化；`dec.UseNumber()`（`:218`）、首段解码失败返回 400 `invalid request`（`:220`）、第二段 `dec.Decode(&trailing) != io.EOF` 拒绝尾随 token（`:223-227`）完全保留 |
| 状态码与 `msg` JSON 响应 | **一致** | 所有 `c.JSON(status, map[string]any{"msg": ...})` 在同位置改为 `writeJSON(w, status, ...)`；`417 invalid order type`、400 各校验分支、200 `limit order placed`/`matches`/`order cancelled`/订单簿等均保持（`git diff main.go`）；`errorResponse`（`main.go:156-173`）7 个分支与旧实现逐行未改 |
| `writeJSON` Content-Type 与 encoder 行为 | **基本一致（有未披露细差，NB-02）** | `main.go:30-34`：`Set("Content-Type", "application/json; charset=UTF-8")` → `WriteHeader(status)` → `json.NewEncoder(w).Encode(payload)`；与 echo v3 `context.go:427-435` 顺序、媒体类型（`echo.go:149,168` 实测常量 `application/json; charset=UTF-8`）、编码后尾随换行一致。差异：echo 仅在 `Content-Type` 为空时写入、`c.JSON` 支持 `?pretty` 两空格缩进且返回 Encode error，新 `writeJSON` 无条件覆盖、始终紧凑输出、丢弃 Encode error（当前 handler 未预设 Content-Type，前两项不影响普通请求；`?pretty` 为可观察字节差异） |
| `writeEngineError` 映射 | **映射保持；context 分支变化未充分披露（NB-01）** | `errorResponse` 未变（`main.go:156-173`）；旧 `writeEngineError` 在 `isContextError(err)` 时直接 `return err` 给 echo（旧 `main.go` diff），旧 `httpErrorHandler` 仅 `fmt.Println(err)` 不写响应（echo `ServeHTTP` `echo.go:593-595`，`httptest.NewRecorder` 默认 200）→ 旧行为为 200 空体并打印错误；新 `writeEngineError`（`main.go:180-183`）直接写 JSON，context 错误落入 `errorResponse` 默认分支 → `400 {"msg":"context canceled"}` 或 `{"msg":"context deadline exceeded"}`。设计 `:16,38` 与实施报告 `:19` 仅写明移除 `httpErrorHandler`/`isContextError` 包装，未描述状态码/响应体的可观察变化；测试报告 `:35-39` 未覆盖此项；无测试触发取消 context 的 HTTP 请求 |
| 404/405 未匹配路由 | **行为有意变化，已部分披露** | 新 ServeMux 默认返回标准 `404`/`405`（405 带 `Allow`）；旧 echo 自定义 `HTTPErrorHandler` 仅打印不写响应，实际旧行为为 `200` 空体。设计 `:39` 表格写明“echo 默认/自定义 error handler（仅打印）” vs “ServeMux 标准 404/405（405 带 Allow）”，`:50` 风险段仅强调响应体格式不同，未明说旧状态码实际为 200；测试报告 `:39` 提到旧 handler 也不写 JSON。总体方向已披露，但状态码变化表述可更明确 |

### 4.2 路由边界与新增测试

| 核验项 | 结论 | 独立核实证据 |
|---|---|---|
| ServeMux 模式合法性 | **合规** | `server.go:25-29` 三条模式方法互异、路径不冲突；`go.mod` 的 `go 1.23.3` ≥ Go 1.22，支持方法与 `{wildcard}` 模式；`go test` 启动无 panic |
| 新增测试真实断言 | **合规** | `main_test.go:118-136` 对 5 个请求逐一断言 `rec.Code` 等于 404/405 并用 `t.Fatalf` 报告实际值；实跑 `--- PASS: TestHTTPRouterNotFoundAndMethodNotAllowed (0.04s)`；`doHTTP` 通过 `httptest.NewRequest` + `handler.ServeHTTP(rec, req)` 真实走 ServeMux 路由链，不是伪断言 |
| 404/405 与 `Allow` 头 | **覆盖不完整（NB-03）** | 设计 `:39` 声称“405 带 `Allow`”，新测试只断言状态码，未断言 `rec.Header().Get("Allow")`；未测 `DELETE /order`、`GET /order` 等 405 变体 |
| trailing slash / 嵌套路径 | **已覆盖** | `/book/ETH/`→404、`/book/ETH/extra`→404 均真实断言并 PASS；`/order/`、`/order/extra` 等其他边界未覆盖（可接受） |
| encoded slash / HEAD / clean-path | **未覆盖且文档有过度表述（NB-03）** | 设计 `:51` 写“路径匹配细节（encoded slash、trailing slash）与 echo 不完全一致；新增测试固定当前行为”，但测试未含 `%2F`（如 `/book/ETH%2Ffoo`）用例；Go 1.22+ ServeMux 的 `GET` 模式同时匹配 `HEAD`（旧 echo `router.go:250-290` 对 HEAD 使用单独 `head` handler，未注册则走 `MethodNotAllowedHandler`→旧自定义 handler 仅打印→200 空体）；ServeMux 还会对 `//book/ETH`、`/book/./ETH` 等发起 301 clean-path 重定向；这些均未在文档/测试中披露 |

### 4.3 依赖清理

| 核验项 | 结论 | 独立核实证据 |
|---|---|---|
| `go.mod` 零第三方 require | **合规** | `go.mod` 仅 3 行：`module github.com/cloakscn/crypto-exchange`、空行、`go 1.23.3`；无 `require` 块 |
| `go.sum` 与 echo/x-crypto/x-net 残留 | **合规** | `go.sum` 文件不存在且 Git 状态为 `D go.sum`；`go.mod` 无 `echo`/`labstack`/`golang.org/x` 文本；`go list -m all` 仅本项目模块；代码中 `echo` 仅 2 处说明性注释（`main.go:29`、`server.go:24`）；旧 `go.mod` 中 `echo`、`gommon`、`fasttemplate`、`x/crypto`、`x/net` 等已全部移除 |
| `go mod tidy` 一致性 | **合规** | 以只读 `go mod tidy -diff` 检查：退出码 0、无输出；未创建 `go.sum`、未改写 `go.mod`；命令后复核 `go.mod`/`main.go` 等 SHA-256 与 §2 一致 |

### 4.4 范围与项目规范

| 核验项 | 结论 | 独立核实证据 |
|---|---|---|
| Engine/Ledger/WAL/domain/matching 零改动 | **合规** | `git diff --name-only` 仅 9 个已跟踪文件（3 个索引 + `main.go`/`main_test.go`/`server.go`/`server_test.go`/`go.mod`/`go.sum`）；`git diff --stat` 无 `engine/`、`ledger/`、`wal/`、`domain/`、`matching/` 路径；未跟踪文件仅 Stage 3.10 的 5 个文档 |
| 既有测试语义未被削弱 | **合规** | `git diff main_test.go server_test.go` 仅 helper 类型/名称迁移（`newTestServer` 返回 `http.Handler`、`newEchoWithExchange`→`newHTTPHandlerWithExchange`、`doHTTP` 接收 `http.Handler`），未删除/放宽既有断言；新增测试只增不改 |
| 测试命名与断言风格 | **合规** | `TestHTTPRouterNotFoundAndMethodNotAllowed` 符合既有 `TestHTTP...`/`TestStage36HTTP...` 命名；断言使用 `t.Fatalf` + `actual = %d, want 404` 风格与既有测试一致；无跳过、无占位断言 |
| 注释与代码风格 | **合规** | `server.go`/`main.go` 新增注释为英文，与既有代码注释风格一致；`gofmt -l` 无输出；`go vet` 无告警；无新增 `TODO`/调试输出；`writeJSON` 注释明确说明与旧 echo handler 行为关系（但该注释中“same ... behavior”对 `?pretty` 等细差略不严谨，见 NB-02） |
| 测试 helper 残留命名 | **观察（非问题）** | `doHTTP` 参数仍命名为 `e`、`newTestServer` 局部变量仍为 `e`（历史 echo 命名残留），不影响功能与规范，属可选清理项 |

### 4.5 文档与实际一致性

| 核验项 | 结论 | 独立核实证据 |
|---|---|---|
| MANIFEST 哈希表匹配 | **一致** | `sha256sum server.go main.go main_test.go server_test.go go.mod` 与 `MANIFEST.md:137-141` 5 行完全一致（见 §2） |
| 报告中的验证命令/结果一致性 | **基本一致** | 实施报告 `:28-33` 与测试报告 `:23-29` 列的 `go build`/`go vet`/`go test`/`go test -race`/`gofmt`/`go mod tidy`/`grep echo` 均已独立复现退出码 0 与对应结论；测试报告 `:26` 的 race 时长为 `root 18.6s / engine 23s 级`，本次实测 `root 3.753s / engine 9.137s`（均 PASS，属机器负载波动，报告已写“见实际输出”，不视为错误） |
| `RETROSPECTIVE DESIGN` 标记 | **诚实** | 设计文档头 `:4` 与 `MANIFEST.md:27,65,80` 明确标注因用户同轮授权设计与实施而标记 `RETROSPECTIVE DESIGN`；未伪装为实施前设计；文件时间（代码 16:05、文档 16:06）与同轮编写叙述一致 |
| 未覆盖项诚实性 | **大体诚实，有遗漏** | Dependabot 告警清零在 decision `:11`、design `:17`、manifest `:8,130`、implementation `:12,39`、test `:12,37` 均明确标 `UNKNOWN`/推送后确认；echo 中间件/绑定/静态文件未使用已在设计 `:17`、实施 `:40`、测试 `:39` 说明；外部客户端对 404/405 响应体依赖未验证已列出。但 context 取消分支变化（NB-01）与 `?pretty` 行为丢失（NB-02）未列入未覆盖/行为变化清单 |
| 索引与周边文档一致性 | **存在陈旧表述（NB-04）** | `STAGES.md:9` 仍写“仅 stage3-7 有 `MANIFEST.md`（其余历史阶段按用户 2026-12-24 决定不补建）”，但本次 V7 已新增 stage3-10 行并指向其 `MANIFEST.md`（`:34`），且同表 stage3-8/3-9 行也已有各自 Manifest 路径（`STAGES.md:32-33`），该句在 V7 修改摘要同一行时未同步修正；`STAGES.md:8` 一句话结论未提及 stage3-10（可理解为未验收，属可接受）；`README.md:14` 仍用 echo 风格记法 `GET /book/:market`、`DELETE /order/:id`（实际 URL 路径语义未变，但写法已过时） |
| 其他观察 | **观察** | 文档日期均标 `2026-12-24`（`Created At`/`Updated At` 精确时刻 `UNKNOWN`），当前环境时钟为 `2026-12-25`、工作区文件 mtime 为 2026-12-25 16:05～16:06，属跨日/时区口径，文档已注明精确时刻 `UNKNOWN`，不构成实质矛盾；`MANIFEST.md:133-141` 哈希表仅登记 5 个代码/依赖文件，未登记同阶段索引改动与阶段文档（对“变更文件”范围的理解差异，属可选补全）；design `:21` 的 `CVE-2026-55677` 与 `:26`/`CHANGELOG:36` 的 `GHSA-vfp3-v2gw-7wfq` 属不同类型编号，19/15/3 项告警计数未联网独立核实（文档自身已标 Dependabot 状态 `UNKNOWN`） |

---

## 5. 问题分级

### BLOCKING

无（0 项）。

### NON-BLOCKING

#### NB-01（NON-BLOCKING，行为披露与测试覆盖）：context 取消分支删除后的 HTTP 可观察行为变化未明确披露、无测试
- **证据**：
  - 旧实现（`git show HEAD:main.go`）：`writeEngineError(c echo.Context, err error) error` 在 `isContextError(err)` 为真时 `return err`；旧 `httpErrorHandler` 仅 `fmt.Println(err)` 不写响应，echo `ServeHTTP` 在 handler 返回 error 时调用该 handler（模块缓存 `echo.go:593-595`），`httptest.NewRecorder` 默认 `Code: 200`（`recorder.go:51-57`）→ 旧行为为 **200 空响应体 + 打印错误**。
  - 新实现：`main.go:180-183` 的 `writeEngineError(w, err)` 不再判断 context，调用 `errorResponse(err)`；`main.go:156-173` 无 context 分支，落入 `default: return http.StatusBadRequest, err.Error()` → 返回 **400 `{"msg":"context canceled"}` / `{"msg":"context deadline exceeded"}`**。`engine/engine.go:475` 确认 `Wait` 在请求 context 取消时返回 `ctx.Err()`。
  - 文档：design `:16` 写“移除 `httpErrorHandler` 与 `isContextError` 包装”，实施报告 `:19` 写“移除 echo import、`httpErrorHandler`、`isContextError`；`writeEngineError(w, err)` 直接写 JSON”——仅描述代码删除，未写明旧/新状态码与响应体变化；test report `:35-39`「未覆盖」未列此项；现有测试无取消请求 context 的 HTTP 用例。
- **影响**：不影响交易/账务/幂等语义（客户端取消后通常不会读取响应，引擎仍按既有规则处理已入队命令）；但属于真实可观察的 HTTP 响应契约变化，与文档“保持现有 HTTP 接口状态码/JSON 响应契约不变”“行为变化已披露”的表述不完整，且缺少回归测试固定新行为。
- **建议**：在设计/实施/测试报告中明确写出该行为差异（旧 200 空体/仅打印 → 新 400 JSON），并在测试报告「未覆盖」或新增测试中处理：新增一个取消 `req.Context()` 后经 handler 请求的测试断言 400 + `{"msg":"context canceled"}`（或若希望保留旧行为，恢复专门分支并说明理由）。

#### NB-02（NON-BLOCKING，兼容性表述精度）：`writeJSON` 相对 echo `c.JSON` 丢失 `?pretty` 缩进等细节，文档“encoder 行为保持一致”表述过强
- **证据**：
  - echo v3 `context.JSON`（模块缓存 `context.go:437-443`）会检查查询参数 `?pretty`（以及 `echo.Debug`），命中时 `enc.SetIndent("", "  ")` 输出两空格缩进 JSON；`context.json`（`:427-435`）在 `Content-Type` 已存在时不覆盖（`writeContentType` `:210-215`），并返回 `enc.Encode` 错误。
  - 新 `writeJSON`（`main.go:30-34`）始终紧凑编码、始终 `Header().Set` 覆盖 Content-Type、忽略 `_ = json.NewEncoder(w).Encode(payload)` 错误。普通请求（无 `?pretty`、未预设 header）下状态码/JSON 字节/媒体类型（`application/json; charset=UTF-8`，echo 常量见 `echo.go:149,168`）一致。
  - 文档：design `:9,:13,:37` 称“保持现有 HTTP 接口状态码/JSON 响应契约不变”“JSON 响应 `Content-Type: application/json; charset=UTF-8` 与 encoder 行为保持一致”；`main.go:28-29,30` 注释称“same media type and encoder behavior the previous echo handlers produced”；测试报告 `:11` 也称既有 HTTP 契约测试固定通过。
- **影响**：带 `?pretty` 的请求响应体由 echo 的缩进 JSON 变为紧凑 JSON；Encode 失败时不再向 echo 错误处理器上报（当前仅可能发生于写响应失败/连接断开，无业务影响）。不影响业务状态码与 `msg` 语义，但“encoder 行为保持一致”的断言不严格成立，且无测试覆盖 `?pretty`。
- **建议**：在 design/implementation 报告中如实注明 `?pretty`（及 echo Debug 缩进、Encode 错误处理）不再保留，或如需保持兼容在 `writeJSON` 中显式处理；补充断言 Content-Type 与响应 JSON 形态的测试（普通响应已由既有测试间接覆盖）。

#### NB-03（NON-BLOCKING，路由边界文档/测试）：测试未断言 `Allow` 头、未覆盖设计声称的 encoded slash，且 ServeMux 的 HEAD/路径清理行为未披露
- **证据**：
  - 新测试 `main_test.go:118-136` 仅断言 5 个状态码；未检查 405 响应 `Allow` 头（design `:39` 表格声称“405 带 `Allow`”，`:45` 也把 405 作为行为说明）。
  - design `:51` 写“路径匹配细节（encoded slash、trailing slash）与 echo 不完全一致；新增测试固定当前行为”，但新增测试只有 trailing slash（`/book/ETH/`）和嵌套路径，无 encoded slash（如 `/book/ETH%2Ffoo`）用例。
  - Go 1.22+ `ServeMux` 规范：`GET` 模式同时匹配 `HEAD` 请求；旧 echo `router.go` 为各方法独立 `methodHandler`（`head` 字段未注册时走 `checkMethodNotAllowed` → `MethodNotAllowedHandler`）。因此 `HEAD /book/ETH` 由旧“405→自定义 handler 仅打印→200 空体”变为新“执行 `handleGetBook` 返回 200 响应头（真实服务器抑制 body）”，未在文档/测试中说明。
  - `ServeMux` 对未规范路径（如 `//book/ETH`、`/book/./ETH`、`/book/../book/ETH`）会自动 301 重定向到规范路径，旧 echo 路由无此行为；未披露/测试。
- **影响**：核心 3 条路由与 5 个已测边界均真实通过；上述均为边缘路由行为，风险低，但文档声称“测试固定当前行为”覆盖范围比实际广，回归保护不完整。
- **建议**：在测试中补充 `Allow` 头断言（例如 `PUT /order` 期望 `POST`、`POST /book/ETH` 期望 `GET`）与至少 1 个 encoded slash 用例，或在设计文档中收窄“新增测试固定当前行为”的措辞并显式列出 HEAD、clean-path 301 的新行为/差异。

#### NB-04（NON-BLOCKING，文档一致性）：`STAGES.md` 摘要“仅 stage3-7 有 MANIFEST.md”已失真；`README.md` 仍用 echo 路由记法
- **证据**：
  - `STAGES.md:9` 写“仅 stage3-7 有 `MANIFEST.md`（其余历史阶段按用户 2026-12-24 决定不补建）”；但 V7（`:46`）已新增 stage3-10 行并指向 `.project-execution/stages/2026-12-24_http-stdlib-migration/MANIFEST.md`（`:34`），`STAGES.md:32-33` 的 stage3-8/stage3-9 行也已有各自 Manifest 路径。该句为历史遗留，但本次 V7 修改了同一段摘要（仅改目录数 13→14）却未同步修正。
  - `README.md:14` 写“HTTP API：`GET /book/:market`、`POST /order`、`DELETE /order/:id`”，`/book/:market` 为 echo 参数记法；实际路由/客户端 URL 路径形态为 `/book/{market}` 语义（请求 URL 仍是 `/book/ETH` 这类，但文档记法未随迁移更新，易误导后续维护者以为仍是 echo 路由）。
- **影响**：不影响代码与测试；但阶段索引导航/README 与实际状态不一致，降低文档可信度。
- **建议**：将 `STAGES.md:9` 改为反映现行实际情况（例如“Stage 3.7～3.10 及后续治理阶段有各自 `MANIFEST.md`，历史阶段不补建”）；将 `README.md:14` 更新为实际路径和 Go 标准库 ServeMux 路由说明。

---

## 6. 结论

**主结论：`CONDITIONAL PASS`**

- **核心实施结论：PASS（0 BLOCKING）**
  1. 业务 HTTP 行为兼容：3 条路由、`r.PathValue` 参数、请求体严格 JSON 解码（`UseNumber` + 尾随 token 拒绝）、业务状态码/`msg` 响应、`errorResponse` 映射均保持；`writeJSON` 的媒体类型与核心编码行为与 echo v3 一致，差异仅在未披露的边缘细节（NB-02）。
  2. 路由边界：ServeMux 404/405/嵌套/trailing slash 已由真实断言测试覆盖并 PASS；边缘缺口见 NB-03。
  3. 依赖清理彻底：`go.mod` 零第三方 require、`go.sum` 删除、`go list -m all` 仅本项目、`go mod tidy -diff` 无差异、代码无 echo 引用（仅注释）；`server.go`/`main.go` 无残留 echo API。
  4. 范围合规：`Engine`/`Ledger`/`WAL`/`domain`/`matching` 零改动；仅 HTTP 传输层、测试 helper、依赖清单与索引/阶段文档改动；未修改既有断言、测试命名与断言风格合规。
  5. 现场验证：`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race -count=1 ./...`、`gofmt -l`、`git diff --check` 全部退出码 0；`MANIFEST.md` 哈希表与现场 SHA-256 逐项一致；`RETROSPECTIVE DESIGN` 标记诚实；Dependabot 状态如实标 `UNKNOWN`。
- **条件（建议在用户验收/授权 Commit 前完成，均属文档披露与测试补强，不需要改变核心实现方向）**：
  1. 按 **NB-01** 明确披露 context 取消分支的旧/新 HTTP 行为差异，并补测试或列入「未覆盖」；
  2. 按 **NB-02** 修正“encoder 行为一致”的表述（说明 `?pretty` 等差异）或显式兼容；
  3. 按 **NB-03** 补充 `Allow` 头/encoded slash 等断言，或收窄设计文档对测试覆盖范围的表述并列出 HEAD/路径清理差异；
  4. 按 **NB-04** 同步 `STAGES.md:9` 与 `README.md:14` 的陈旧表述。
- **统计**：0 BLOCKING、4 NON-BLOCKING（NB-01～NB-04）；无测试造假、无结果与报告不符、无范围越权、无第三方依赖残留、无 Git 写操作。
- **不能误读**：本结论不构成用户验收/阶段验收，不授权 Commit/Push/合并/部署；Dependabot 告警是否清零仍需推送后由 GitHub 重新扫描确认（`UNKNOWN`）；echo 中间件/绑定/静态文件能力不再可用（当前代码未使用）。

---

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-25 | 新建 Stage 3.10 独立实施审查报告：核对行为兼容性/路由边界/依赖清理/范围规范/文档一致性，独立执行 build/vet/test/race/gofmt/tidy 检查与 SHA-256 复核；记录 4 项 NON-BLOCKING（NB-01～NB-04）并给出 CONDITIONAL PASS 结论 | 任务要求对 Stage 3.10「移除 echo v3、迁移标准库 net/http」做独立只读审查 | 本审查报告文件 | 独立 Reviewer 出具；待用户知悉并决定整改/验收/提交 |
