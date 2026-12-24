# STAGE3-6_IMPLEMENTATION_REPORT_HTTP_SERVER_V1.md — Stage 3.6 P4 HTTP/Server 适配实施报告

> **文档性质：IMPLEMENTATION REPORT（P4 实施报告 / Manifest `P4-D2`）**
>
> - **Task ID / Revision**：`PE-S36-INT-P2P4` / `Rev 1`（P2+P4 合并实施；本报告覆盖 P4 部分）。
> - **设计输入（权威）**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（`PASS`），重点 §3.4 P4、§3.5B、§6、§9.3/§9.4。
> - **规格输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` §5.3/§5.4/§6/§7/§8；DEC-01/DEC-04/DEC-11（已批准）。
> - **授权依据**：用户 2026-12-23「B」；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P2_P4_MERGE_AUTHORIZATION_V1.md`；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §9/§10。
> - **实施日期**：2026-12-23；Git 基线：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区；未执行任何 Git 写操作。
> - **环境**：`go version go1.24.13 linux/amd64`；`Linux 5.4.241-1-tlinux4-0017.12 x86_64`。
> - **诚实性声明**：命令与结果均为本轮实际执行输出；P3/P5/P6 等未覆盖项按 `NOT COVERED`/`UNKNOWN` 标注；不构成验收/Commit/Push。

---

## 1. 交付摘要

按 V2 §6 与 DEC-04/DEC-11 完成 HTTP / main / server 适配，并适配/重写 root 测试：

- `main.go`：
  - `Exchange` 持有新 Engine 与 `ExchangeConfig{Engine, DefaultMarket}`；新增 `NewExchangeWithConfig`、`NewExchangeWithWALConfig`；`NewExchangeWithWAL` 使用默认配置；`NewExchange` 保持兼容默认。
  - `POST /order` 使用 `json.Decoder.UseNumber()` 原始十进制 + 实例 `MarketBindingFor` 精度解析；严格校验 `accountId`（JSON 整数 token，uint64>=1，拒绝 0/负数/小数/指数/字符串/null/溢出）、`clientOrderId`（`wal.ValidClientOrderID`）、`Idempotency-Key`/`X-Client-ID`/`X-Request-ID`（头/体可选、同名字段冲突 400、缺失/非法 400）；`UseNumber` + `domain.ParseQtyUnitsNumber`/`ParsePriceTicksNumber` 使用实例 binding，不使用全局默认/float64。
  - `DELETE /order/:id` 使用严格十进制 `ParseUint`（拒绝空/正负号/小数/指数/非数字/溢出/0；失败 `400 {"msg":"order not found"}`）；强制 `X-Account-ID`（uint64>=1）与三元数据；使用 `ExchangeConfig.DefaultMarket`。
  - `GET /book/:market` 通过 Engine `CmdGetBook` 查询独立快照；响应 `OrderbookRep` 结构保持；closed 503 `engine closed`；fail-stop 时查询仍可返回只读快照；内部错误映射 500 不泄露细节。
  - 响应兼容：LIMIT `200 {"msg":"limit order placed"}`；MARKET `200 {"matches":[...]}`（重放返回首次匹配）；撤单 `200 {"msg":"order cancelled"}`；无效订单类型保持 `417 {"msg":"invalid order type"}`（DEC-04）；业务/元数据错误 400 `{"msg":...}`；幂等冲突 400 `idempotency conflict`；资源上限 400 `resource limit exceeded`；`OrderRejected` 400 `insufficient liquidity`；closed 503 `engine closed`；fail-stop/内部 500 `internal error`。
  - 未新增 HTTP 管理路由；HTTP 层不执行幂等预检/Lookup，全部入队后由 Engine 单写者处理。
- `server.go`：
  - 移除 `runServer` 中提前 `os.MkdirAll`；新增 `runServerWithConfig`，先做配置校验（阶段 A：无目录/文件/网络副作用），再由 Engine `OpenStrict` 创建/打开 WAL；监听失败按阶段 C 调用 `CloseWithError` 释放锁且不删除已创建 WAL（V2 §6.4 固定语义）。
  - `serveListener` 保持「HTTP `Shutdown`（等待活动 handler）→ `ex.CloseWithError()`」顺序与错误 `errors.Join`。
- root 测试：
  - `main_test.go` 重写并合并原 `main_stage2_3_2_test.go` 覆盖（raw decimal 精度、幂等重放/冲突等）；新增元数据、accountId/clientOrderId、instance binding 精度、重放/响应丢失、冲突无 WAL、撤单头/重放、簿快照、取消 OrderID 解析边界等测试。
  - `server_test.go` 重写并向严格 WAL 读取 helper 迁移（`wal.OpenStrict` + `WithSnapshotValidator(ledger.LoadSnapshotFile)` + `ReadAllRecords` + `Close`）；覆盖重启恢复、业务拒绝不写 WAL、启动失败释放锁、HTTP→Engine 关闭顺序、启动分阶段无副作用、监听失败保留 WAL。
  - `main_stage2_3_2_test.go` 合并/退役删除。

---

## 2. 文件变更清单与白名单核对

| 文件 | 动作 | 说明 |
|---|---|---|
| `main.go` | 修改 | Exchange 配置/默认市场、新 Engine 调用、元数据校验、UseNumber/实例精度、严格 accountId/OrderID、响应与错误映射、未新增路由 |
| `server.go` | 修改 | 移除提前 MkdirAll、`runServerWithConfig` 分阶段启动、关闭顺序保持 |
| `main_test.go` | 重写/合并 | 新HTTP契约、兼容错误、精度、幂等/冲突/重放、元数据、账户/客户端订单号、instance binding、簿、OrderID 边界；合并原 stage2_3_2 覆盖 |
| `server_test.go` | 重写 | strict WAL helper、bootstrap helper、重启/关闭/启动副作用/监听失败/状态映射测试 |
| `main_stage2_3_2_test.go` | 退役删除 | 内容迁移合并到 `main_test.go` |
| `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_HTTP_SERVER_V1.md` | 新增 | 本报告（P4-D2） |
| `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_HTTP_SERVER_V1.md` | 新增 | P4 测试报告（P4-D3） |

范围核对：

- 仅修改 P4 白名单文件（`main.go`、`server.go`、`main_test.go`、`server_test.go`、`main_stage2_3_2_test.go` 合并/退役）与 P2 白名单（见 P2 报告）及 4 份报告；未修改 `wal/*`、`domain/*`、`matching/*`、`ledger/*`、既有 docs、Manifest/决策/审查、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 状态。
- 未新增 HTTP 管理路由；未新增外部交易功能；未执行 Git 写操作。

---

## 3. 契约与行为对照（V2 §6 / DEC-04 / DEC-11）

### 3.1 路由与响应（§6.1/§6.3）

- 仅保留 `POST /order`、`DELETE /order/:id`、`GET /book/:market`。
- 成功/错误结构保持：`{"msg": ...}`、市场单 `{"matches":[...]}`、簿 `{totalBidVolume,totalAskVolume,asks,bids}`。
- 错误映射表落地：元数据/输入非法 400；JSON 解析/尾随 token 400 `{"msg":"invalid request"}`（DEC-04）；无效订单类型 417 `invalid order type`（保留兼容）；未知市场 400 `market not found`；订单不存在/不可撤/重复撤单（不同 Key）400 `order not found`；幂等冲突 400 `idempotency conflict`；资源上限 400 `resource limit exceeded`；`OrderRejected` 400 `insufficient liquidity`；关闭 503 `engine closed`；内部/fail-stop 500 `internal error`（不泄露堆栈/内部状态）。

### 3.2 请求字段与校验（§6.2）

- POST /order：
  - `UseNumber` 解码，拒绝解析失败与尾随 JSON token；未知字段忽略（兼容旧客户端）。
  - `accountId` 以 `json.RawMessage` 捕获并严格校验为纯十进制数字 token，调用 `strconv.ParseUint(...,10,64)` 且 `>=1`；拒绝缺失/null/字符串/负数/小数/指数/溢出/0。
  - `clientOrderId` 使用 `wal.ValidClientOrderID`（1..64 可见 ASCII）。
  - 元数据字段 `Idempotency-Key`/`X-Client-ID`/`X-Request-ID` 与 body `idempotencyKey`/`clientId`/`requestId` 遵循 DEC-04：同时提供且不同 → 400；仅任一侧合法采用；最终必须满足 `ledger.ValidVisibleASCII` 长度上限（64/128/128），否则 400。
  - 校验顺序：JSON/格式/type → 必填元数据与 `accountId`/`clientOrderId` → `MarketBindingFor` 市场存在 → 精度解析 → 构造 Command 入队；不执行 Lookup。
  - 精度解析使用 `domain.MarketSpec` 从实例 `ledger.MarketBinding` 转换后调用 `ParseQtyUnitsNumber`/`ParsePriceTicksNumber`。
- DELETE /order/:id：
  - 路径 id 严格十进制 `ParseUint` + `>0`；失败统一 400 `{"msg":"order not found"}`。
  - 必填 `X-Account-ID`（严格十进制 uint64>=1）、`Idempotency-Key`、`X-Client-ID`、`X-Request-ID`；缺失/非法 400。
  - 使用 `ExchangeConfig.DefaultMarket`；同 Key/Hash 幂等重放返回原 200；不同 Key 重复撤单 400 `order not found`。
- GET /book/:market：
  - 调用 `CmdGetBook` 只读快照；未知市场 400 `market not found`；closed 503；fail-stop 下仍可返回最后发布簿；响应结构不变。

### 3.3 启动与关闭（§6.4）

- `runServer` 不再 `os.MkdirAll`，改为 `runServerWithConfig(addr, walPath, DefaultExchangeConfig())`。
- `runServerWithConfig`：
  1. 阶段 A：`validateExchangeConfig`（`EngineConfig.Validate` + 默认市场存在）在任何文件/监听动作前返回错误，不创建目录/文件。
  2. `NewExchangeWithWALConfig` → `OpenEngineWithConfig` → `wal.OpenStrict`；阶段 B 旧格式/损坏/未知目录条目失败保持原目录与字节不变。
  3. 阶段 C：`OpenStrict` 成功创建 WAL 后 `net.Listen` 失败 → `ex.CloseWithError()` 释放 WAL 锁并 `errors.Join` 错误；不删除已创建 WAL（V2 固定口径）。
- `serveListener` 保持 HTTP `Shutdown` 先于 Engine/WAL `CloseWithError`；进行中请求完成、关闭后新请求拒绝/命令返回 closed。
- root 测试读取 WAL 使用与生产一致的 `wal.OpenStrict`；存在 Snapshot 时通过 `WithSnapshotValidator` 回调 `ledger.LoadSnapshotFile`，随后 `ReadAllRecords()` 并 `Close()`；未引入测试专用导出 API，不调用旧 `wal.Open`/`ReadAll`。

---

## 4. 旧 root 测试迁移/退役说明

| 文件 | 处理 | 迁移/退役说明 |
|---|---|---|
| `main_test.go` | 重写 | 旧无元数据请求改为新契约断言；旧错误测试保留 `invalid order type` 417 与 `order not found` 400 结构，并补 JSON 解析 400；新增 required metadata、accountId/clientOrderId、UseNumber 实例精度、幂等 replay/response-loss/conflict、cancel 头/重放、book snapshot、OrderID 解析边界 |
| `main_stage2_3_2_test.go` | 合并/退役删除 | raw decimal 精度与 HTTP 幂等重放/冲突等内容合并进 `main_test.go` 并按新契约补齐元数据/账户/客户端订单号 |
| `server_test.go` | 重写 | 旧 `mustCountWALRecords` 使用旧 `wal.Open`/`ReadAll` 改为 strict helper；旧无元数据请求补齐；旧「WAL 成功后 Apply 失败 500」场景因新协议 Apply 先于 WAL 不再成立，退役改为业务拒绝不写 WAL + 状态码映射（500/503/400）测试；新增启动分阶段副作用/监听失败保留 WAL 测试；关闭顺序测试适配新契约 |

---

## 5. 实际验证结果摘要

完整证据见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_HTTP_SERVER_V1.md`：

| 命令 | 结果 |
|---|---|
| `go test ./...` | PASS（全包，含 root） |
| `go test -count=1 ./...` | PASS（root 1.326s 等） |
| `go test -race ./...` | PASS |
| `go test -race -count=1 ./...` | PASS（root 3.736s 等） |
| `go vet ./...` | PASS（无输出） |
| `git diff --check` | PASS（无输出） |
| `go test -count=1 -cover ./engine/ .` | root coverage 87.4% of statements（观察值） |
| `gofmt -l` 对改动文件 | 无输出 |

---

## 6. 未覆盖项与 UNKNOWN

| 项 | 状态 | 说明 |
|---|---|---|
| Root HTTP 端到端 fail-stop 注入 | `NOT COVERED` | Engine fail-stop 在 `engine` 包内真实注入验证；root 仅验证 `errorStatus/errorResponse` 500/503/400 映射及业务拒绝无 WAL；未通过 main 包访问 Engine 私有注入点 |
| P3 Snapshot 生命周期/Close 等待与 HTTP 关闭交互的 P3 语义 | `NOT COVERED`（未授权） | 关闭顺序（HTTP 先于 Engine/WAL）已测试；P3 `lifecycleMu`/`closing` 语义未实现 |
| P5 旧 WAL 路径生产代码删除/旧测试迁移（含 `wal/append_expected_test.go`） | `NOT COVERED`（未授权） | 新 HTTP/Server 路径不调用旧 `wal.Open`/`Append(domain.EventBatch)`；旧代码未删除 |
| P6 FZ-01～FZ-11 最终验收与逐项证据 | `NOT COVERED`（未授权） | 未声明 FZ 全矩阵 PASS；未更新既有状态/FZ 文档 |
| 真实断电/硬件缓存丢失/网络/共享文件系统语义 | `UNKNOWN` | 本轮 SIGKILL 仅进程崩溃验证 |
| 旧 HTTP 客户端兼容性变化 | 规格强制变更（非缺陷） | 旧客户端必须补齐 `accountId`/`clientOrderId`/`X-Account-ID` 与三元数据；错误响应结构保持 |
| 外部调用方/部署环境 | `UNKNOWN` | 仓库外调用方与部署不受本轮控制 |

---

## 7. 声明

本报告不构成用户验收、不构成 P4 最终验收、不构成 Commit/Push/合并/部署授权；全部改动与测试仅在工作区，未执行 Git 写操作。
