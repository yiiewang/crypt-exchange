# STAGE3-6_TEST_REPORT_HTTP_SERVER_V1.md — Stage 3.6 P4 HTTP/Server 测试报告

> **文档性质：TEST REPORT / EVIDENCE（P4 测试报告 / Manifest `P4-D3`）**
>
> - **Task ID / Revision**：`PE-S36-INT-P2P4` / `Rev 1`（P2+P4 合并实施；P4 测试证据）。
> - **输入版本**：V2 设计 §3.4 P4/§6/§9.3/§9.4；规格 §5.3/§6；DEC-01/DEC-04/DEC-11；授权 `DR-STAGE3-6-P2P4-2026-12-23`。
> - **执行时间**：2026-12-23；环境：`go version go1.24.13 linux/amd64`；`Linux 5.4.241-1-tlinux4-0017.12 x86_64`；分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区。
> - **诚实性声明**：以下为实际命令输出摘要；未执行/未授权项标 `NOT COVERED`/`UNKNOWN`；不构成验收/Commit/Push。

---

## 1. 基线命令与结果（实际执行）

| 命令 | 退出码 | 实际输出摘要 |
|---|---|---|
| `go test ./...` | 0 | `ok root (cached); domain (cached); engine 2.617s; ledger (cached); matching (cached); wal (cached)` |
| `go test -count=1 ./...` | 0 | `ok root 1.326s; domain 0.005s; engine 2.724s; ledger 0.064s; matching 0.035s; wal 0.474s` |
| `go test -race ./...` | 0 | `ok root (cached); domain (cached); engine 6.722s; ledger (cached); matching (cached); wal (cached)` |
| `go test -race -count=1 ./...` | 0 | `ok root 3.736s; domain 1.029s; engine 6.808s; ledger 1.292s; matching 1.197s; wal 2.917s` |
| `go vet ./...` | 0 | 无输出 |
| `git diff --check` | 0 | 无输出 |
| `go test -count=1 -cover ./engine/ .` | 0 | `root coverage: 87.4% of statements`（观察值）；`engine coverage: 78.5%` |
| `gofmt -l <全部改动生产/测试文件>` | 0 | 无输出 |

- root 包测试函数 21 个；`go test -count=1 ./...` 无 FAIL/SKIP；race 通过。
- root 测试通过 `bootstrapTradingExchange` 使用 Engine 内部管理 API（DEC-01 顺序：SYSTEM/USER 账户、资产、Prepare/Activate、模拟入账）；HTTP 请求均携带新契约元数据；WAL 读取使用 strict helper（`wal.OpenStrict` + `WithSnapshotValidator(ledger.LoadSnapshotFile)` + `ReadAllRecords` + `Close`）。

---

## 2. P4 测试覆盖矩阵

### 2.1 `main_test.go`（HTTP 契约）

| 测试 | 覆盖点 |
|---|---|
| `TestHTTPOrderLifecycleAndBookFormat` | 新元数据下单 LIMIT/MARKET、簿查询、跨账户撮合、撤单/重复撤单 400 `order not found`、响应结构兼容 |
| `TestHTTPErrorsPreserveFormat` | 未知市场 400 `market not found`（GET/POST）、非法 type 417 `invalid order type`、非法 JSON 400、非法 DELETE id 400 `order not found` |
| `TestHTTPPrecisionUsesRawDecimalParsing` | `UseNumber` 原始十进制 1.25/9000.5 合法；超精度/零/负价格/非法数量 400 且不改簿 |
| `TestHTTPIdempotencyReplayAndConflict` | 同 Key/Hash 重放不重复下单/成交；同 Key 不同 Hash 400 `idempotency conflict` 不改状态；市场单响应重放一致、不二次成交 |
| `TestStage36HTTPRequiredMetadataRejected` | 缺/非法 `accountId`（缺失/0/负/小数/指数/字符串/null/溢出）、`clientOrderId`（缺失/空/非法）、三元数据缺失/超长/头体冲突、尾随 JSON；DELETE 缺/非法 `X-Account-ID` 与三元数据全部 400；关闭后 WAL 仅 bootstrap 11 条（零写入） |
| `TestStage36HTTPPlaceAccountAndClientOrderID` | body-only 元数据下单；存储订单 AccountID/ClientOrderID 正确；同 Key 重放不重复；不同 accountId 冲突；不同 Key/ClientOrderID 新订单；WAL = 11+2 |
| `TestStage36HTTPUseNumberPrecisionUsesInstanceBinding` | 自定义 binding（PriceScale/QtyScale=1000）接受 10.501×10.000 并正确解析为 10501/10000；默认 binding 拒绝 3 位小数价格；簿转换正确 |
| `TestStage36HTTPCancelAccountHeaderAndReplay` | `X-Account-ID` 撤单、簿移除、同 Key/Hash 重放 200、不同 Key 重复撤单 400、错误账户撤单 400 `order not found`；WAL = 11+3 |
| `TestStage36HTTPIdempotentReplayAndResponseLoss` | 响应丢失后同 Key/Hash 重试返回首次 matches、无新增 WAL/交易（11+2）；簿/状态不重复 |
| `TestStage36HTTPConflictNoWAL` | HTTP 冲突 400 文案 `idempotency conflict`、不追加 WAL（11+1） |
| `TestStage36HTTPBookSnapshot` | 空簿 JSON `asks:[]`/`bids:[]`/volume 0；下单价量转换与簿字段；Close 后 GET book 503 `engine closed` |
| `TestStage36HTTPCancelOrderIDParseBoundaries` | `/order/0`、`-1`、`+1`、`1.0`、`1e2`、`abc`、溢出 `18446744073709551616`、MaxUint64、合法但不存在 id=1 全部 400 `order not found`；零 WAL 写入（11） |

### 2.2 `server_test.go`（Server/启动/关闭/持久化）

| 测试 | 覆盖点 |
|---|---|
| `TestHTTPPersistenceAndIdempotencyAcrossRestart` | 重启后簿/订单恢复；LIMIT/MARKET/CANCEL 重放均 200 且 matched 结果一致；冲突 400；重启前后 WAL 均 11+4=15 条 |
| `TestHTTPBusinessRejectionDoesNotWriteWAL` | 未知账户/余额不足业务 400 不写 WAL、不 fail-stop；后续有效订单成功；WAL = 11+1 |
| `TestErrorStatusMapsInternalAndFailStopTo500` | `ErrEngineFailed`/`ErrInternalState`→500 `internal error`；`ErrEngineClosed`→503 `engine closed`；冲突/资源上限/流动性→400 对应文案 |
| `TestServerStartupFailureDoesNotServeAndReleasesWALLock` | 损坏 WAL 启动失败 `ErrCRCMismatch`/`ErrCorruptWAL`；`runServer` 失败；目录条目不变；严格打开观察损坏非 `ErrLocked`（锁释放、无 `.lock`） |
| `TestServeListenerShutdownStopsHTTPThenClosesWAL` | 真实监听启停：HTTP 下单/簿查询成功→stop→HTTP 拒绝新连接→WAL 11+1 条→重启恢复簿 |
| `TestStage36ServerShutdownOrder` | 进行中慢请求阻塞 JSON 读取时关闭：`serveListener` 等待活动 handler、期间 WAL 仍 `ErrLocked`；请求完成后 200 并 WAL 11+1 条 |
| `TestStage36ServerStartupNoSideEffects` | 阶段 A 空 Markets/未知默认市场→不创建目录；阶段 B 旧 `CXSN` Snapshot 目录→`ErrLegacySnapshotFormat`、目录/字节不变、不监听/不创建 WAL |
| `TestStage36ServerStartupListenFailureKeepsCreatedWAL` | 阶段 C 占用端口 + 全新路径：监听失败后 `CloseWithError` 释放 WAL 锁，创建的 WAL 保留且可由 `OpenStrict` 读取 0 条记录，目录仅 `wal.log` |
| `TestDefaultWALPathUsesEnvOrDataDir` | `WAL_PATH` 环境变量与默认 `data/wal/wal.log` 保持 |

### 2.3 旧 root 测试迁移/退役

- `main_stage2_3_2_test.go`：raw decimal 精度与幂等重放/冲突合并到 `main_test.go` 并补齐元数据/账户/客户端订单号；文件退役删除。
- `server_test.go`：旧 `mustCountWALRecords`（旧 `wal.Open`/`ReadAll`）迁移为 strict helper；旧无元数据请求改为新契约；旧「WAL 成功/Apply 失败 500」场景因新实现 Apply 先于 WAL 不再成立，退役改为业务拒绝无 WAL + 状态码/文案映射测试（Engine 层真实 fail-stop 注入由 engine 包测试覆盖）。

---

## 3. 未覆盖项 / UNKNOWN

| 项 | 状态 | 说明 |
|---|---|---|
| Root 包端到端 HTTP fail-stop 响应 | `NOT COVERED` | 未从 main 包注入 Engine 私有故障；仅验证 `errorStatus/errorResponse` 映射和业务拒绝；engine 包已验证真实 fail-stop |
| 真实 TCP/HTTP 并发压测/长连接/慢客户端矩阵 | `NOT COVERED` | 仅覆盖关闭进行中请求与基本监听启停 |
| P3 Snapshot 生命周期与 HTTP 关闭交互语义 | `NOT COVERED`（未授权） | P3 未实现 |
| P5 旧路径生产代码删除/旧 WAL 测试迁移 | `NOT COVERED`（未授权） | 新 HTTP/Server 不调用旧路径，但旧代码仍在 |
| P6 FZ-01～FZ-11 最终验收证据 | `NOT COVERED`（未授权） | 未声明 FZ 全量 PASS；未更新既有 docs/FZ 表 |
| 真实断电/硬件缓存丢失/OS/网络文件系统语义 | `UNKNOWN` | 未证明 |
| 仓库外调用方/部署环境 | `UNKNOWN` | 不属本轮可控范围 |

---

## 4. 声明

本测试报告仅记录本轮实际执行结果，不构成用户验收、不构成 Commit/Push/合并/部署授权；未伪造测试输出或 Commit。
