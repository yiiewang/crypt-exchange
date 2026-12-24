> **文档控制（Stage 2 文档整理副本）**  
> - 文档类型：Stage 2.3.4 Engine 持久化接入实施报告。  
> - 证据边界：记录 Engine 持久化接入的历史实现结果。不得把报告中的进程内执行顺序替代当前冻结提交协议。  
> - 结果口径：文中命令、环境、Commit、文件清单和测试结果属于历史记录；除非有本次重新执行证据，不得表述为当前工作区刚刚验证。PASS 仅表示报告明确列出的测试实际通过。  
> - 故障分类：未执行或无法模拟的故障必须保留 UNKNOWN / NOT COVERED；SIGKILL 不等于 OS 崩溃或真实断电；文件 Rename 成功不等于目录项持久化。  
> - 权威关系：后续专项审查报告用于交叉验证实施报告；Stage 3 六份冻结文档定义当前 Stage 3 设计约束，但不追溯改写 Stage 2 的历史事实。  
> - 阶段流转说明：文中“等待审核/不进入下一步骤”等表述仅记录该报告编写时的历史节点，不代表当前仍停留在该阶段；后续推进状态以文末跨文档定位及后续实施/审查报告为准。  


---

# crypt-exchange 阶段二 · 步骤 2.3.4 实施报告：Engine 持久化接入

> 日期：2026-12-17  
> 范围：将阶段 2.3.3 WAL 正式接入 Engine，完成启动恢复/WAL Replay、写链路持久化顺序、fail-stop、幂等恢复、HTTP 优雅关闭与 WAL 关闭错误处理。  
> 明确未做：未实现 Snapshot、WAL 轮转、Replay 存档/快照分支；未修改 `domain/`、`orderbook/`、`go.mod`、`go.sum` 及 `wal/` 生产代码；未引入第三方依赖；未提交、未推送、未部署；未进入阶段 2.3.5。

---

## 1. 实施前调查结论与文件修改清单

### 1.1 调查结论

| 调查项 | 结论（源码事实） |
|---|---|
| 当前 Engine 命令处理流程 | `engine/engine.go` 由唯一 goroutine `run()` 串行消费 `cmds` 并调用 `exec`/`execute`；`executePlaceOrder`/`executeCancelOrder` 规划并构造 `EventBatch`，此前直接 `applyAndPublish`（ApplyBatch 后 `state.Store`），无 WAL。 |
| EventBatch WALSequence 分配 | 规划阶段从已发布 `StateStore.LastAppliedWALSequence+1` 计算候选 `WALSequence`（`CommandSequence`/`EventSequence` 同理）；仅 `ApplyBatch` 成功后才推进状态游标。 |
| WAL 接口 | `wal.Open(path)`、`(*WAL).Append(batch)`（内部完整写入 + fsync）、`ReadAll()`、`LastWALSequence()`、`Close()`。 |
| StateStore 发布方式 | `StateStore.ApplyBatch` 在深拷贝上应用并校验；Engine 通过 `atomic.Pointer[domain.StateStore].Store(next)` 原子发布，旧状态不可变。 |
| 既有幂等流程 | 下单/撤单前查 `state.LookupIdempotency(clientID, scope, key)`：命中且 `RequestHash` 相同返回原结果；不同返回 `ErrIdempotencyConflict`；`ApplyBatch` 成功后写入新 StateStore 的 `IdempotencyIndex`。 |
| Engine.Close 生命周期 | 关闭 `stop` 后排空队列，等待 `done`，幂等；此前未关闭 WAL。 |
| HTTP 启动/关闭顺序 | `main.go` 此前直接 `NewExchange()` 后 `e.Start(":3000")`，无优雅关闭/WAL 关闭；`errorStatus` 将 `ErrInternalState` 映射 500。 |

### 1.2 文件修改清单

**修改（已跟踪/既有）**

| 文件 | 说明 |
|---|---|
| `engine/engine.go` | `Engine` 增加 WAL 句柄、fail-stop 状态、关闭错误与测试钩子；`execute` 写命令 fail-stop 检查与 panic fail-stop；`run` 退出时关闭 WAL/清理临时目录；新增 `CloseWithError`，`Close` 兼容并记录关闭错误；新增 `ErrEngineFailed`/`ErrFailStop`、`Failure()`；`NewEngine`/`NewEngineWithMarketSpecs` 改为使用临时 WAL |
| `engine/execution.go` | 写命令统一走 `commitBatch`（候选校验 → WAL Append/fsync → ApplyBatch → 原子发布）；幂等重放/规划内部错误处理；GET /book 明确不写 WAL；普通业务错误与 fail-stop 分流 |
| `main.go` | 新增 `NewExchangeWithWAL`、`Exchange.CloseWithError`，`Close` 记录关闭错误；`errorStatus` 对 `ErrEngineFailed`/`ErrInternalState` 返回 500；`main()` 改为调用持久化优雅服务启动 |
| `engine/stage2_3_2_test.go` | 仅调整 `TestStage232ApplyBatchFailureIsInternalAndDoesNotPublish` 末尾与新 fail-stop 语义冲突的后续断言（测试函数保留，验证 fail-stop 拒绝写命令且不发布状态） |
| `CHANGELOG.md` | 在 `[Unreleased]` 补充阶段 2.3.4 持久化接入条目 |

**新增**

| 文件 | 说明 |
|---|---|
| `engine/persistence.go` | WAL 抽象 `walHandle`、`OpenEngine`/`OpenEngineWithMarketSpecs`/`NewEngineWithWAL`、`replayWAL`、`newEphemeralEngine`、fail-stop 记录/错误包装、候选 EventBatch 校验 |
| `engine/persistence_test.go` | 真实临时目录与真实 WAL 的启动/重启/幂等恢复/损坏/序号断裂/锁/Close 错误测试 |
| `engine/execution_test.go` | 写链路、GET /book 不写 WAL、WAL Append/fsync/ApplyBatch 故障注入 fail-stop、业务拒绝、并发持久化测试 |
| `server.go` | `defaultWALPath`（`WAL_PATH` 环境变量或 `data/wal/wal.log`）、路由注册、`runServer`、`serveListener`（先停止 HTTP 再关 Engine/WAL） |
| `server_test.go` | HTTP 跨重启持久化/幂等、HTTP 500 fail-stop、启动失败不服务、HTTP 关闭与 WAL 关闭顺序、错误映射测试 |
| `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_4_ENGINE_PERSISTENCE_V1.md` | 本报告 |

未修改：`domain/`（含 ApplyBatch/StateStore/事件语义）、`orderbook/`、`go.mod`、`go.sum`、`wal/codec.go`、`wal/wal.go`、`wal/lock_*.go`。

---

## 2. 启动恢复（WAL Replay）

### 2.1 启动流程（`engine/persistence.go`）

1. `OpenEngine` / `OpenEngineWithMarketSpecs` / `NewEngineWithWAL` 先调用 `wal.Open(path)`：
   - 获取单实例文件锁、检查文件格式/CRC/序号连续性，尾部半写恢复（`wal` 阶段已有能力）；
   - 打开失败（损坏、序号断裂、锁冲突等）直接返回错误，不启动 Engine goroutine。
2. `newEngineWithWAL` 调用 `replayWAL`：
   - `w.ReadAll()` 从第一条记录按文件顺序读取并验证所有帧与 WALSequence；
   - 以 `domain.NewStateStore(domainSpecs)` 为初始状态，按记录顺序逐条调用 `state.ApplyBatch(batch)`，**不重新执行撮合算法**，只应用历史事件；
   - `ApplyBatch` 负责恢复订单、成交、订单簿投影、`NextOrderID`、`NextTradeID`、`LastPlacementSeq`、`LastAppliedEventSeq`、`LastAppliedWALSequence`、`LastAppliedCommandSequence`，并将批次中的 `IdempotencyResult` 恢复到 `IdempotencyIndex`；
   - 校验 `state.LastAppliedWALSequence == w.LastWALSequence()` 且 `len(batches) == state.LastAppliedWALSequence`；
   - 任一记录 `ApplyBatch` 失败或校验不一致：关闭 WAL（关闭错误通过 `errors.Join` 一并返回），返回错误，不创建/不启动 Engine，不进入 Ready。
3. 全部恢复成功后创建 Engine、发布恢复后的 `StateStore`、启动唯一命令 goroutine，并设置 `e.seq = state.LastAppliedCommandSequence`。
4. 启动成功后的下一次写命令基于恢复出的游标继续分配 `OrderID/TradeID/PlacementSeq/CommandSequence/WALSequence/EventSequence`，复用 `wal.LastWALSequence()+1`。

### 2.2 启动失败场景

- WAL 损坏（Magic/CRC/Payload 等）→ `wal.Open` 报明确错误，`OpenEngine` 返回错误；WAL 文件不被截断修改，锁被释放。
- WAL 序号断裂（文件内记录 1 → 3 等）→ `wal.Open`/`ReadAll` 返回 `wal.ErrSequenceGap`，不进入 Ready。
- 帧结构合法但业务应用失败（如 CommandSequence 断裂、事件不变量错误）→ `replayWAL` 中 `ApplyBatch` 返回错误并包装 `ErrInternalState`，WAL 被关闭、锁释放、Engine 不 Ready。
- 已有 WAL 文件锁被其他实例持有 → 返回 `wal.ErrLocked`。
- HTTP `runServer` 在 `NewExchangeWithWAL` 失败时直接返回错误，不创建监听器、不接受请求。

---

## 3. 写入链路

所有会产生 `EventBatch` 的命令（下单、撤单、市价单拒绝订单事件）统一通过 `engine/execution.go` 的 `commitBatch`：

1. **构建候选 EventBatch**：从已发布 `StateStore` 只读规划，分配候选 `CommandSequence/WALSequence/EventSequence/OrderID/TradeID/PlacementSeq`，生成完整事件列表与可选同批 `IdempotencyResult`（`attachIdempotency` 将 `WALSequence/CommandSequence/EventSequenceStart/End` 写入结果）。
2. **校验事件和序号**：`validateCandidateBatch` 校验 Schema、非空事件、CommandType、CommandSequence/WALSequence 紧接当前状态游标、事件顺序 `eventSeq` 连续、事件 Schema/Market/Timestamp，以及 Idempotency 元数据与批次序号/Key 一致；不修改状态。
3. **WAL Append**：检查 `wal.LastWALSequence() == state.LastAppliedWALSequence`（已落盘与内存一致），调用 `wal.Append(batch)`；`wal.Append` 内部完成完整写入 + `fsync`，只有两者成功才返回 nil。
4. **确认 fsync 成功**：`wal.Append` 返回 error 时立即 fail-stop，不调用 `ApplyBatch`、不发布状态。
5. **ApplyBatch**：在已发布旧状态上调用 `state.ApplyBatch(batch)` 得到新 `*StateStore`；失败则 fail-stop（不回滚已落盘 WAL，不发布新状态）。
6. **原子发布新 StateStore**：`e.state.Store(next)`。
7. **返回成功 Reply**：在 WAL/Apply 之前预计算 `matchesToReply`，避免发布后再出现可失败的业务转换；订单级拒绝 `OrderRejected` 正常持久化并发布 REJECTED 订单后返回既有 `ErrInsufficientLiquidity`（不 fail-stop，不返回成功）。

`GET /book` 走 `executeGetBook`：只读取已发布 `StateStore` 生成独立快照，不调用 `commitBatch`，不写 WAL，不消耗 `WALSequence/CommandSequence/EventSequence`，不修改状态。

---

## 4. fail-stop 机制

### 4.1 触发条件

以下情况进入 fail-stop（`Engine.failStop` 记录首个错误）：

- WAL `Append` 写入错误（含部分写失败）或 `fsync` 错误；
- WAL 成功但 `ApplyBatch` 返回错误或返回 nil 状态；
- 已落盘 WAL 序列与内存状态 `LastAppliedWALSequence` 不一致（`commitBatch` 前置检查/WAL Replay 校验）；
- 候选 EventBatch 序号/事件/状态不变量内部错误（`validateCandidateBatch`、规划中的 `ErrInternalState`、ID/序号耗尽等）；
- 命令执行 panic（`execute` recover 转为 fail-stop，而非业务拒绝）。

### 4.2 行为

- 错误包装：首次失败记录 `fmt.Errorf("%w: %w: %w", ErrEngineFailed, ErrInternalState, cause)`，同时 `errors.Is` 可识别 `ErrEngineFailed`/`ErrFailStop`、`ErrInternalState` 及底层 WAL/领域错误；不归类为 `ErrInvalidCommand/ErrInsufficientLiquidity/ErrOrderNotFound` 等业务错误。
- 后续命令：`execute` 在 `CmdPlaceOrder`/`CmdCancelOrder` 入口检查 `Failure()`，fail-stop 后全部返回同一 fail-stop 错误；不进入规划、不分配 ID/序号、不写 WAL、不修改状态、不返回成功。
- 安全查询：`CmdGetBook` 在 fail-stop 后仍允许，读取最后已发布状态，不修改状态/WAL。
- 状态快照：fail-stop 不改变已发布 `StateStore`（`StateSnapshot` 仍可读取），但写命令永久失败。
- 关闭与恢复：`CloseWithError` 排空队列后关闭 WAL（`Close` 兼容记录错误）；进程重启通过 `OpenEngine` 重放 WAL；若 WAL 中已落盘记录导致 Apply 失败则启动拒绝，符合“不进入 Ready”。
- 普通业务拒绝（参数非法、未知市场、精度/数量错误、撤单不存在/不可撤、幂等冲突）：在 WAL 前返回，不触发 fail-stop，不写 WAL、不消耗 ID/序号，Engine 继续正常运行。

---

## 5. 幂等恢复

- 幂等记录与对应 `EventBatch` 位于同一 WAL 记录（`EventBatch.IdempotencyResult` 随 payload 同帧/同 CRC 持久化）。
- 启动 Replay 时 `StateStore.ApplyBatch` 校验并重建 `IdempotencyIndex`；重放过程使用事件中已保存的原始 `IdempotencyResult`（含 `RequestHash/MatchesSummary/ResponseSummary/WALSequence/CommandSequence/EventSequenceStart/End` 等）。
- 重启后同 Key、同 RequestHash：返回保存的原始结果（`IdempotentReplay=true`，OrderID/序号/matches 与首次一致；`REJECTED` 返回原拒绝结果），不新增 WAL 记录、不重复成交、不消耗 ID/序号。
- 重启后同 Key、不同 RequestHash：返回 `ErrIdempotencyConflict`，不覆盖原记录、不写 WAL、不修改状态。
- 客户端超时后重试：命令入队后不随 ctx 取消；带同 Key 重试命中幂等索引返回首次结果；服务重启后索引由 WAL 恢复，仍可防重复执行。

---

## 6. HTTP 与生命周期

- 保持现有路由 `POST /order`、`DELETE /order/:id`、`GET /book/:market`、请求字段和响应/错误格式不变；新增构造函数 `NewExchangeWithWAL(path)`，旧 `NewExchange()` 保留并基于临时 WAL 目录（兼容既有测试）。
- `main()` 使用 `runServer(":3000", defaultWALPath())`：`defaultWALPath` 优先 `WAL_PATH` 环境变量，否则 `data/wal/wal.log`；启动时创建父目录。
- 启动顺序：`runServer` 创建目录 → `NewExchangeWithWAL`（打开 WAL + Replay 完成）→ 监听端口 → 注册路由并 `Serve`；恢复失败不会监听端口。
- 关闭顺序（`serveListener`）：收到停止信号 → `srv.Shutdown(ctx)`（停止接收新连接并等待活动请求，5 秒超时）→ 等待 `Serve` 返回 → `ex.CloseWithError()`（Engine 排空队列、关闭 WAL）→ 返回 `errors.Join(serveErr, closeErr)`；`main` 打印错误并以非零退出码退出，**WAL.Close 错误不被静默忽略**。
- 错误映射：`errorStatus` 对 `engine.ErrEngineClosed` 返回 503，对 `engine.ErrEngineFailed`/`engine.ErrInternalState` 返回 500，其余业务错误保持 400；fail-stop 后 HTTP 写命令返回 500，GET /book 仍返回 200。
- `Engine.Close()` 兼容旧调用（`defer`/`t.Cleanup`），内部调用 `CloseWithError` 并在出错时输出到 stderr；`Exchange.Close()` 同理，`CloseWithError()` 返回错误供服务优雅关闭使用。

---

## 7. 故障注入方法

不使用偶然磁盘故障，全部可控：

| 注入目标 | 方法 | 位置 |
|---|---|---|
| WAL Append 失败 | 包内测试用 `faultWAL` 包装真实 `*wal.WAL`（实现 `walHandle`），将 `Append` 替换为返回包装 `wal.ErrWriteFailed` 的错误；底层真实 WAL 不写入 | `engine/execution_test.go:TestFailStopOnWALAppendError` |
| WAL fsync 失败 | 同上，`Append` 返回包装 `wal.ErrSyncFailed` 的错误，模拟写+fsync 链路失败 | `engine/execution_test.go:TestFailStopOnWALFsyncError` |
| WAL 成功但 ApplyBatch 失败 | 在 Engine 上设置包内 `applyFn` 钩子（默认 `state.ApplyBatch`），在 WAL 已持久化（校验 `wal.LastWALSequence()==batch.WALSequence`）后返回注入错误；另通过超大批量溢出场景验证真实 ApplyBatch 失败 | `engine/execution_test.go:TestFailStopOnApplyBatchFailureAfterWAL`、`engine/stage2_3_2_test.go` 溢出场景、`server_test.go` HTTP 溢出 |
| WAL Close 失败 | `faultWAL.closeFn` 在真实 `Close` 之后注入错误，验证 `CloseWithError` 返回且底层锁已释放 | `engine/persistence_test.go:TestCloseWithErrorPropagatesWALCloseError` |
| WAL 损坏启动失败 | 真实 WAL 写入后篡改 Magic/CRC 字节 | `engine/persistence_test.go:TestOpenEngineRejectsCorruptedWALAndReleasesLock`、`server_test.go:TestServerStartupFailureDoesNotServeAndReleasesWALLock` |
| WAL 序号断裂启动失败 | 读取真实 WAL 原始记录，修改第 2 条帧头 `WALSequence` 与 JSON payload `walSequence`（2→3）并重算 CRC | `engine/persistence_test.go:TestOpenEngineRejectsSequenceGapAndReplayFailure/wal_sequence_gap` |
| Replay Apply 失败 | 真实 WAL 记录保留合法帧/CRC，仅修改 payload `commandSequence`（2→5），使 WAL 结构合法但 `ApplyBatch` 失败 | `engine/persistence_test.go:TestOpenEngineRejectsSequenceGapAndReplayFailure/replay_apply_failure` |

---

## 8. 测试覆盖与结果

### 8.1 需求 20 项测试对应

| # | 要求 | 测试 |
|---|---|---|
| 1 | 新 WAL 首次启动 | `engine/persistence_test.go:TestOpenEngineCreatesNewWALAndEmptyState`、`server_test.go:TestServeListenerShutdownStopsHTTPThenClosesWAL` 首次启动 |
| 2 | 下单后关闭并重启 | `TestRestartRestoresBookOrdersTradesAndCursors`、`server_test.go:TestHTTPPersistenceAndIdempotencyAcrossRestart` |
| 3 | 重启后订单簿恢复 | `TestRestartRestoresBookOrdersTradesAndCursors`、`TestHTTPPersistenceAndIdempotencyAcrossRestart` |
| 4 | 重启后订单状态恢复 | `TestRestartRestoresBookOrdersTradesAndCursors`（PARTIALLY_FILLED/FILLED/OPEN/CANCELED） |
| 5 | 重启后 Trade 恢复 | `TestRestartRestoresBookOrdersTradesAndCursors`（Trade 全字段+EventSequence） |
| 6 | 重启后 ID 和序号连续 | 同上（重启后新订单 OrderID/CommandSequence/WALSequence/EventSequence/PlacementSeq 连续）、`TestConcurrentCommandsPersistAndRecover` |
| 7 | 重启后同 Key 同请求返回原结果 | `TestRestartRestoresIdempotencyReplayAndConflict`（limit/market/cancel 三作用域）、`TestHTTPPersistenceAndIdempotencyAcrossRestart` |
| 8 | 重启后同 Key 不同请求拒绝 | `TestRestartRestoresIdempotencyReplayAndConflict`、`TestHTTPPersistenceAndIdempotencyAcrossRestart` |
| 9 | WAL Append 失败后 fail-stop | `TestFailStopOnWALAppendError` |
| 10 | fsync 失败后 fail-stop | `TestFailStopOnWALFsyncError` |
| 11 | WAL 成功但 ApplyBatch 失败后 fail-stop | `TestFailStopOnApplyBatchFailureAfterWAL`、`TestStage232ApplyBatchFailureIsInternalAndDoesNotPublish`（更新子断言）、`server_test.go` 中 HTTP 溢出场景 |
| 12 | fail-stop 后新写命令全部拒绝 | `TestFailStopOnWALAppendError`、`TestFailStopOnWALFsyncError`、`TestFailStopOnApplyBatchFailureAfterWAL`（后续 place/cancel 均拒绝且不写 WAL/不分配 ID 序号）、`TestHTTPPersistenceFailureReturns500AndFailStops` |
| 13 | 普通业务拒绝不导致 Engine 停机 | `TestBusinessRejectionsDoNotFailStopOrWriteWAL`（含幂等冲突） |
| 14 | GET /book 不增加 WAL 记录 | `TestWritePathPersistsBeforePublishAndGetBookWritesNoWAL`（对比 WAL 字节与状态深度相等） |
| 15 | 并发下单与撤单 | `TestConcurrentCommandsPersistAndRecover`（20 预置 + 并发撤单/下单/查询 + 重启比对）、原有 `engine_test.go` 并发测试 |
| 16 | 重启后部分成交状态正确 | `TestRestartRestoresBookOrdersTradesAndCursors`（maker 部分成交 4/10、taker FILLED） |
| 17 | 重启后撤单状态正确 | `TestRestartRestoresBookOrdersTradesAndCursors`（订单 4 CANCELED，不在订单簿） |
| 18 | WAL 损坏导致启动失败 | `TestOpenEngineRejectsCorruptedWALAndReleasesLock`、`TestServerStartupFailureDoesNotServeAndReleasesWALLock` |
| 19 | WAL 序号断裂导致启动失败 | `TestOpenEngineRejectsSequenceGapAndReplayFailure/wal_sequence_gap`、`/replay_apply_failure` |
| 20 | HTTP 关闭与 WAL 关闭顺序正确 | `server_test.go:TestServeListenerShutdownStopsHTTPThenClosesWAL`（关闭后 HTTP 拒绝新请求、WAL 锁释放、重启恢复） |

补充测试：`TestOpenEngineSingleInstanceLock`、`TestCloseWithErrorPropagatesWALCloseError`、`TestErrorStatusMapsInternalAndFailStopTo500`、`TestDefaultWALPathUsesEnvOrDataDir`、`TestStage232CloseDrainsEventBatches` 等原有回归测试全部保留通过。

### 8.2 验收命令结果

```
$ go test -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	0.089s
ok  	github.com/cloakscn/crypto-exchange/domain	0.007s
ok  	github.com/cloakscn/crypto-exchange/engine	1.015s
ok  	github.com/cloakscn/crypto-exchange/orderbook	10.031s
ok  	github.com/cloakscn/crypto-exchange/wal	0.209s

$ go test -race -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	1.111s
ok  	github.com/cloakscn/crypto-exchange/domain	1.031s
ok  	github.com/cloakscn/crypto-exchange/engine	2.246s
ok  	github.com/cloakscn/crypto-exchange/orderbook	11.053s
ok  	github.com/cloakscn/crypto-exchange/wal	2.329s

$ go vet ./...
（无输出，退出码 0）
```

---

## 9. Git 状态

```
## dev
 M CHANGELOG.md
 M engine/engine.go
 M main.go
?? docs/
?? domain/
?? engine/execution.go
?? engine/execution_test.go
?? engine/persistence.go
?? engine/persistence_test.go
?? engine/stage2_3_2_test.go
?? main_stage2_3_2_test.go
?? server.go
?? server_test.go
?? wal/
```
> [迁移注记 2026-12-24] 以上为迁移前真实命令输出原文，保留旧 `docs/` 路径；旧→新路径映射见 `.project-execution/stages/2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` §3.2 与 `DM-06`。

- `engine/engine.go`、`main.go`、`CHANGELOG.md` 为已跟踪文件的修改；`engine/execution.go`、`engine/stage2_3_2_test.go`、`main_stage2_3_2_test.go` 为前序阶段已存在但尚未跟踪的文件（本阶段修改了 `execution.go` 并在 `stage2_3_2_test.go` 做上述最小断言调整）；`domain/`、`wal/`、`docs/` 为前序阶段/本阶段未跟踪内容；本阶段新增 `engine/persistence.go`、`engine/persistence_test.go`、`engine/execution_test.go`、`server.go`、`server_test.go`、`docs/STAGE2_3_4_IMPLEMENTATION_REPORT.md`。
- 未修改 `domain/`、`orderbook/`、`go.mod`、`go.sum`、`wal/` 生产代码；未提交、未推送、未部署。

---

## 10. 尚未解决的问题与边界说明

1. **未实现 Snapshot/WAL 轮转**：每次启动全量重放 WAL，WAL 持续增长；后续需按设计引入 Snapshot 与分段轮转。
2. **旧构造函数兼容路径**：`engine.NewEngine()` / `main.NewExchange()` 为保持既有测试/调用签名，使用真实临时目录 WAL 并在 `Close` 时清理；生产服务启动使用 `OpenEngine` / `NewExchangeWithWAL` 与持久路径 `WAL_PATH`（默认 `data/wal/wal.log`）。
3. **WAL 成功但 ApplyBatch 失败后的确定性回放失败**：该批次已持久化；若失败由持久化事件本身违反领域不变量导致（如溢出批事件），重启 Replay 仍会 Apply 失败，服务拒绝进入 Ready（符合“Replay 任何记录 Apply 失败不得 Ready”），需要人工修复/更换状态后才能启动；测试用注入钩子失败的合法批次可在重启成功恢复。
4. **`Close()` 遗留签名**：`Engine.Close()`/`Exchange.Close()` 保持无返回值以兼容旧测试；其内部调用 `CloseWithError` 并在错误时输出 stderr，服务启动路径使用 `CloseWithError()` 并向 `main` 返回/非零退出。若需要所有调用方强制处理错误，后续可迁移为返回 error。
5. **HTTP 优雅关闭超时**：`Shutdown` 使用 5 秒超时；超时错误与 `Serve`/WAL 关闭错误一起返回，不会静默丢弃；若活动请求长时间阻塞可能触发超时后继续关闭 Engine/WAL。
6. **`server.go` 的信号 goroutine**：`runServer` 在主进程生命周期内等待 `SIGINT/SIGTERM`；仅用于 `main()`，测试直接使用 `serveListener`。
7. **幂等记录保留策略**：沿用 `RetentionPolicy="permanent"`，未实现 TTL/清理；Snapshot 阶段需纳入保留策略。
8. **`engine/stage2_3_2_test.go` 语义更新**：原测试期望 ApplyBatch 失败后 Engine 继续并可复用序号，与 2.3.4 “WAL 成功但 ApplyBatch 失败 must fail-stop”冲突；测试函数未删除，已将末尾断言更新为 fail-stop 语义，并在报告中明确说明。

---

## 11. 架构图、执行流程图与关闭时序图（Mermaid）

### 11.1 架构图

```mermaid
flowchart TD
    HTTP["HTTP Handlers<br/>POST /order, DELETE /order/:id, GET /book/:market"] --> EX["Exchange<br/>NewExchangeWithWAL / NewExchange"]
    EX --> ENG["Engine 单写者 goroutine<br/>Command 队列串行执行"]
    ENG --> PLAN["候选 EventBatch 构建<br/>只读 StateStore 规划"]
    ENG --> WAL["WAL 包<br/>Open / Append(write+fsync) / ReadAll / Close"]
    ENG --> APPLY["domain.StateStore.ApplyBatch<br/>深拷贝 + 事件与批次末不变量校验"]
    APPLY --> STORE["atomic.Pointer Store<br/>已发布状态"]
    STORE --> QUERY["GET /book 安全只读查询"]
    WAL --> FILE[("wal.log<br/>32B 帧头 + JSON EventBatch + CRC32")]
    START["启动: OpenEngine(path)"] --> WALOPEN["wal.Open(path)<br/>文件锁 + 格式/CRC/序号校验 + 尾部半写恢复"]
    WALOPEN --> REPLAY["replayWAL: ReadAll 按 WALSequence 顺序<br/>逐条 ApplyBatch 重放历史事件"]
    REPLAY --> APPLY
    WALOPEN -->|"打开/校验失败"| NOTREADY["返回错误并关闭 WAL<br/>Engine 不进入 Ready"]
    REPLAY -->|"任一记录 Apply 失败"| NOTREADY
```

### 11.2 执行流程图

```mermaid
flowchart TD
    CMD["收到写命令<br/>PlaceOrder / CancelOrder"] --> FAILCHK{"Engine 已 fail-stop?"}
    FAILCHK -->|"是"| REJECT["返回 fail-stop 错误<br/>不分配 ID/序号, 不写 WAL, 不改状态"]
    FAILCHK -->|"否"| BIZCHK{"普通业务校验"}
    BIZCHK -->|"失败: 参数/市场/精度/幂等冲突/订单不存在"| BIZERR["返回业务错误<br/>不写 WAL, 不 fail-stop"]
    BIZCHK -->|"通过"| BUILD["构建候选 EventBatch<br/>候选 Command/WAL/Event 序号与 Order/Trade/Placement ID"]
    BUILD --> VALIDATE["validateCandidateBatch<br/>Schema + 事件顺序 + 序号连续性 + Idempotency 元数据"]
    VALIDATE -->|"内部错误"| FS["fail-stop<br/>记录 ErrEngineFailed 并永久拒绝后续写命令"]
    VALIDATE -->|"通过"| WALCHK["校验 wal.LastWALSequence == state.LastAppliedWALSequence"]
    WALCHK -->|"不一致"| FS
    WALCHK -->|"一致"| APPEND["WAL.Append(batch)<br/>编码帧头+payload, 完整写入"]
    APPEND -->|"写入错误"| FS
    APPEND --> FSYNC["file.Sync() fsync"]
    FSYNC -->|"fsync 错误"| FS
    FSYNC -->|"成功"| APPLYB["StateStore.ApplyBatch(batch)<br/>克隆上应用并校验, 返回 next"]
    APPLYB -->|"失败"| FS
    APPLYB -->|"成功"| PUBLISH["atomic.Pointer.Store(next)<br/>原子发布新 StateStore"]
    PUBLISH --> REPLY["返回成功 Reply<br/>WAL 已 durable"]
    BIZERR --> DONE["命令结束"]
    REJECT --> DONE
    FS --> DONE
    REPLY --> DONE
    GET["GET /book"] --> QUERYONLY["读取最后已发布 StateStore 生成快照<br/>不写 WAL, 不消耗领域序号"]
    QUERYONLY --> DONE
```

### 11.3 关闭时序图

```mermaid
sequenceDiagram
    participant SIG as Signal / Main
    participant HTTP as HTTP Server (serveListener)
    participant ENG as Exchange / Engine
    participant WAL as WAL

    SIG->>HTTP: 触发停止 (SIGINT/SIGTERM 或 stop 关闭)
    HTTP->>HTTP: srv.Shutdown(ctx)
    Note over HTTP: 停止接收新 HTTP 请求<br/>等待正在处理的请求完成 (超时 5s)
    HTTP-->>SIG: Serve 返回 ErrServerClosed / timeout
    SIG->>ENG: ex.CloseWithError()
    ENG->>ENG: 拒绝新命令<br/>排空已入队命令并等待 Engine goroutine 退出
    ENG->>WAL: WAL.Close()
    WAL-->>ENG: 关闭结果 / error
    ENG-->>SIG: 返回 errors.Join(serveErr, walCloseErr)
    Note over SIG: main 输出错误并以非零退出码退出<br/>WAL.Close 错误不被静默忽略
```

**本阶段完成，等待审核；不进入阶段 2.3.5。**


---

## 文档整理后的阶段定位

本阶段将 WAL 接入 Engine；提交链路与 fail-stop 结论须同时参照 2.3.4 专项审查。Replay 只 Apply 已持久化历史事件，不重新执行撮合；Snapshot 并发/文件边界在 2.3.5 阶段继续处理。

**证据边界：**本节仅为跨文档导航，不增加新的测试结果，不改变原报告记录的 Commit、测试命令、执行环境或历史 Git 状态。Stage 3 冻结文档定义后续设计，不证明 Stage 2 已实现资金账本能力。
