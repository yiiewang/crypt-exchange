> **文档控制（Stage 2 文档整理副本）**  
> - 文档类型：Stage 2.3.4 专项审查报告。  
> - 证据边界：记录 Engine 持久化接入的审查证据；Replay 应解释为历史事件 Apply，不得解释为重新执行撮合。  
> - 结果口径：文中命令、环境、Commit、文件清单和测试结果属于历史记录；除非有本次重新执行证据，不得表述为当前工作区刚刚验证。PASS 仅表示报告明确列出的测试实际通过。  
> - 故障分类：未执行或无法模拟的故障必须保留 UNKNOWN / NOT COVERED；SIGKILL 不等于 OS 崩溃或真实断电；文件 Rename 成功不等于目录项持久化。  
> - 权威关系：后续专项审查报告用于交叉验证实施报告；Stage 3 六份冻结文档定义当前 Stage 3 设计约束，但不追溯改写 Stage 2 的历史事实。  
> - 阶段流转说明：文中“等待审核/不进入下一步骤”等表述仅记录该报告编写时的历史节点，不代表当前仍停留在该阶段；后续推进状态以文末跨文档定位及后续实施/审查报告为准。  


---

# crypt-exchange 阶段二 · 步骤 2.3.4 专项验收报告

> 日期：2026-12-17  
> 范围：仅对阶段 2.3.4 Engine 持久化接入进行专项代码审查、必要测试补充与文档检查；未进入阶段 2.3.5；未提交、未推送、未部署。  
> 本次验收未修改任何生产代码；仅补充测试并完善文档（见 §8）。

---

## 1. 启动恢复

| 检查项 | 结论 | 代码/测试依据 |
|---|---|---|
| WAL Open 完成后才开始 Replay | **PASS** | `engine/persistence.go:37-51`：`OpenEngineWithMarketSpecs` 先 `wal.Open(path)`，成功后才 `newEngineWithWAL`；`wal.Open` 内部完成锁、格式/CRC/序号扫描与尾部半写处理。 |
| Replay 按 WALSequence 顺序执行 | **PASS** | `engine/persistence.go:82-106`：`replayWAL` 调用 `w.ReadAll()`（按文件顺序且校验 1..N 严格连续），按返回值顺序逐条 `ApplyBatch`；测试 `TestRestartRestoresBookOrdersTradesAndCursors` 校验磁盘 WAL 序号序列 `[1..6]` 与恢复结果。 |
| 不重新运行撮合算法 | **PASS** | Replay 仅调用 `state.ApplyBatch(batch)`，不调用 `buildMarketEvents`/撮合规划；测试中部分成交、Trade、订单簿投影均直接恢复且与关闭前 `StateSnapshot` 深度相等。 |
| 恢复订单、成交、所有 ID 和序号游标 | **PASS** | `ApplyBatch` 恢复 `Orders/Trades/Orderbooks/NextOrderID/NextTradeID/LastPlacementSeq/LastAppliedEventSeq/LastAppliedWALSequence/LastAppliedCommandSequence`；`replayWAL` 额外校验 `LastAppliedWALSequence == w.LastWALSequence()` 且记录数一致（`engine/persistence.go:82-106`）。测试 `TestRestartRestoresBookOrdersTradesAndCursors` 逐字段校验订单状态/数量/版本/PlacementSeq、Trade 全字段、所有游标，以及重启后新订单 `OrderID=5/CommandSeq=6/WALSeq=6/EventSeq=12..13`。 |
| 恢复幂等索引及原始响应 | **PASS** | `StateStore.ApplyBatch` 校验并恢复 `IdempotencyIndex`；`executePlaceOrder`/`executeCancelOrder` 查索引后 `replayReply` 按原始 `ExecutionStatus`/`MatchesSummary`/序号返回。测试 `TestRestartRestoresIdempotencyReplayAndConflict`（`engine/persistence_test.go:377`）校验重启后索引中的 `OriginalResponseSummary`、`MatchesSummary`、`RequestHash`、`OrderID`、`WALSequence/CommandSequence/EventSequenceStart/End` 完整保留；HTTP 测试验证 limit/market/cancel 重启后响应一致。 |
| Replay 失败时 Engine 不进入 Ready | **PASS** | `newEngineWithWAL`（`engine/persistence.go:59-79`）在 `replayWAL` 返回错误时关闭 WAL（错误并入返回）并直接返回，**不创建 goroutine、不返回 Engine**。测试：`TestOpenEngineRejectsSequenceGapAndReplayFailure/wal_sequence_gap`、`/replay_apply_failure`（3 条结构中继合法 WAL，第 2 条 `ApplyBatch` 失败，第 3 条不再应用，`OpenEngine` 返回 nil Engine 且 WAL 锁已释放）；`TestOpenEngineRejectsCorruptedWALAndReleasesLock`；`TestServerStartupFailureDoesNotServeAndReleasesWALLock`（启动失败不监听端口）。 |
| 不存在恢复未完成就提交命令的竞态 | **PASS** | Engine 构造完全同步：`replayWAL` 成功 → 发布恢复后的 StateStore → `go e.run()` → 才把 `*Engine` 返回给调用方；`newEngineWithWAL` 中没有任何命令执行入口在返回前可用。HTTP `runServer` 在 `NewExchangeWithWAL` 完成后才 `net.Listen`；启动失败直接返回。 |

**结论：全部 PASS。**

---

## 2. 写入事务边界

| 检查项 | 结论 | 代码/测试依据 |
|---|---|---|
| 严格顺序：候选 EventBatch → WAL Append → fsync → ApplyBatch → `atomic.Pointer.Store` → Reply | **PASS** | `engine/execution.go:220-257`（`commitBatch`）：`validateCandidateBatch` → 校验 WAL/内存序号一致 → `e.wal.Append(batch)`（`wal/wal.go` 内部完整写入后 `file.Sync()`，仅两者成功才返回 nil）→ `e.applyState`（默认 `StateStore.ApplyBatch`）→ `e.state.Store(next)`；`Reply` 在 `commitBatch` 返回后由调用方构造（`executePlaceOrder`/`executeCancelOrder`），matches 转换已在 WAL 前完成。 |
| WAL 失败不发布状态 | **PASS** | Append 失败时 `commitBatch` 直接返回错误，调用方 `e.failStop`，不调用 `ApplyBatch`/`Store`。测试 `TestFailStopOnWALAppendError`、`TestFailStopOnWALFsyncError` 断言 `StateSnapshot` 前后深度相等、WAL 记录未增加、GET /book 仍见旧状态；重启后重新复用未消耗的 ID/序号。 |
| ApplyBatch 失败不发布状态 | **PASS** | `commitBatch` 在 `ApplyBatch` 返回错误时直接返回，不执行 Store。测试 `TestFailStopOnApplyBatchFailureAfterWAL`：注入 applyFn 失败时 `StateSnapshot` 等于失败前，WAL 已有第 2 条记录，重启后可重放恢复；`TestStage232ApplyBatchFailureIsInternalAndDoesNotPublish` 与 HTTP 溢出测试同样验证未发布。 |
| WAL 成功但 Apply 失败后永久 fail-stop | **PASS** | `commitBatch` 返回错误 → `executePlaceOrder`/`executeCancelOrder` 调用 `e.failStop(err)`；`failMu/failErr` 无重置路径。测试断言 `Failure()!=nil`、后续 place/cancel 全部返回 `ErrEngineFailed`、WAL/状态不再变化；重启验证持久化记录。 |
| Reply 成功一定意味着 WAL 已成功 fsync | **PASS** | 写命令只有 `commitBatch` 成功后才构造成功 Reply；`wal.Append` 顺序为 encode → `writeAll` → `syncFn`（`file.Sync`）→ 更新序号 → 返回 nil（`wal/wal.go:137-177`）。测试 `TestFailStopOnApplyBatchFailureAfterWAL` 在 applyFn 中确认 WAL 已持久化（`LastWALSequence()==batch.WALSequence`）；`TestWritePathPersistsBeforePublishAndGetBookWritesNoWAL` 验证成功后 WAL 文件已有完整记录。 |
| 候选 ID 和序号不会在失败时污染正式状态 | **PASS** | ID/序号从已发布 `state` 只读规划为局部候选；只有 `ApplyBatch` 成功产生的 next 状态才会 Store。测试：Append/fsync 失败后 `StateSnapshot` 不变，重启后下一条命令复用原 ID/序号；Apply 失败后状态不变；并发测试中失败/拒绝命令不写 WAL、不改状态。 |

**结论：全部 PASS。**

---

## 3. Fail-stop

| 检查项 | 结论 | 代码/测试依据 |
|---|---|---|
| 所有内部持久化错误进入 fail-stop | **PASS** | WAL Write/fsync 错误、ApplyBatch 失败/返回 nil、WAL 与内存 `LastWALSequence` 不一致、候选校验/序号耗尽、内部 panic 均经 `commitBatch` + `e.failStop` 或 `replyError`（`engine/persistence.go:124-158`、`engine/execution.go`、`engine/engine.go:260-280`）进入 fail-stop；测试覆盖 Append/fsync/Apply 失败、序号不一致启动失败、内部 panic。 |
| fail-stop 后不再执行写命令 | **PASS** | `execute` 在 `CmdPlaceOrder`/`CmdCancelOrder` 入口检查 `Failure()` 并直接返回已存 fail-stop 错误，不进入规划；`TestFailStopOnWALAppendError`、`TestFailStopOnWALFsyncError`、`TestFailStopOnApplyBatchFailureAfterWAL`、`TestInternalPanicFailStopsAndIsNotBusinessError`、`TestHTTPPersistenceFailureReturns500AndFailStops` 均验证后续写命令拒绝。 |
| 不再分配 ID 和序号 | **PASS** | fail-stop 检查发生在候选分配前；已排队命令在 fail-stop 后执行时同样直接拒绝。测试断言后续写入不增加 WAL/状态，重启后下一条命令复用失败时未发布的 ID/序号（`OrderID/CommandSequence/WALSequence/EventSequenceStart/End`）。 |
| GET /book 只能读取最后一个已发布状态 | **PASS** | `executeGetBook` 只读 `e.currentState()`（已发布 `state` 指针）生成独立 BookSnapshot，不写 WAL/不修改状态；fail-stop 前后测试均验证 GET /book 返回最后发布状态（`TestFailStopOnWALAppendError`、`TestFailStopOnApplyBatchFailureAfterWAL`、`TestHTTPPersistenceFailureReturns500AndFailStops`）。 |
| 普通业务拒绝不触发 fail-stop | **PASS** | 参数非法、未知市场、精度/数量错误、撤单不存在/不可撤、幂等冲突均在 WAL 前返回普通错误（未包装 `ErrEngineFailed/ErrInternalState`），不写 WAL。测试 `TestBusinessRejectionsDoNotFailStopOrWriteWAL` 覆盖 7 类业务错误 + 幂等冲突，验证 `Failure()==nil`、状态不变、WAL 记录为 0/仅成功批次，后续有效命令成功。 |
| 并发命令在 fail-stop 发生后不会继续修改状态 | **PASS** | 新增测试 `TestConcurrentCommandsDuringFailStopDoNotModifyState`（`engine/execution_test.go:307`）：注入 `applyFn` 在 WAL 成功后阻塞，期间并发提交 8 个写命令确认全部入队；释放后触发 Apply 失败 fail-stop，8 个排队命令全部返回 `ErrEngineFailed`，状态与失败前深度相等，WAL 记录数保持 2（仅成功批次和被注入失败批次），GET /book 仅返回最后发布状态。 |
| 内部 panic 不会被错误包装成普通业务错误 | **PASS** | `execute` defer recover 调用 `e.failStop(fmt.Errorf("%w: panic: %v", ErrInternalState, r))`；新增测试 `TestInternalPanicFailStopsAndIsNotBusinessError`（`engine/execution_test.go:259`）：在 applyFn 中 panic，断言错误 `errors.Is` `ErrEngineFailed`/`ErrInternalState` 且**不**是 `ErrInvalidCommand`/`ErrInsufficientLiquidity`/`ErrOrderNotFound`/`ErrIdempotencyConflict`，状态未发布、后续写入拒绝、GET /book 可用，重启重放有效 WAL 批次成功。 |

**结论：全部 PASS。**

---

## 4. 幂等恢复

| 检查项 | 结论 | 测试/依据 |
|---|---|---|
| 下单成功后重启，相同 Key 和 Hash 返回原结果 | **PASS** | `TestRestartRestoresIdempotencyReplayAndConflict`（limit/market 两个作用域）、`TestHTTPPersistenceAndIdempotencyAcrossRestart`；重启后同请求 `IdempotentReplay=true`，OrderID/CommandSequence/WALSequence/EventSequenceStart/End/Matches 与首次一致，WAL 无新增记录。 |
| 撤单成功后重启，相同 Key 和 Hash 返回原结果 | **PASS** | 同上（cancel 作用域，`OrderID=2`、原响应元数据一致）；HTTP 测试重启后 DELETE 幂等重放返回 `200 {"msg":"order cancelled"}`。 |
| 相同 Key 不同 Hash 返回冲突 | **PASS** | 同上：limit（价格变化）、market（数量变化）、cancel（目标订单号变化）全部返回 `ErrIdempotencyConflict`，状态/WAL 不变；HTTP 返回 400。 |
| 重试不产生额外 Trade | **PASS** | 重启后幂等重放前后 `StateSnapshot` 深度相等，且显式断言 `len(after.Trades)==1`；WAL 原始记录字节完全一致（未追加），HTTP 重放后订单簿不变。 |
| 原始 Matches 和响应元数据完整保留 | **PASS** | `engine/persistence_test.go:377` 显式校验恢复后索引中三作用域的 `OriginalResponseSummary{HTTPStatus,Outcome,Message}`、`MatchesSummary`（market 含 makerID/price/size）、`RequestHash`、`OrderID`、`WALSequence/CommandSequence/EventSequenceStart/End`；`replayReply` 使用 `MatchesSummary`/`ExecutionStatus`/序号返回原始结果；HTTP 测试验证重放 `matches` 与首次完全相等。 |

**结论：全部 PASS。**

---

## 5. HTTP 生命周期

关闭顺序代码路径（`server.go:59-88`、`engine/engine.go:218-250,368-378`）：

1. `serveListener` 收到 `stop` → `srv.Shutdown(ctx)`（停止接收新 HTTP 请求并等待活动请求完成，超时 5s）；
2. `Serve` 返回 `ErrServerClosed` 后 → `ex.CloseWithError()`；
3. Engine.Close 关闭命令入口 → `run` 排空已入队命令并等待 goroutine 退出；
4. `run` defer 调用 `wal.Close()`（错误记录到 `closeErr`）；
5. `serveListener` 返回 `errors.Join(serveErr, walCloseErr)`；`main` 输出错误并以非零退出码退出，WAL.Close 错误不被静默忽略。

| 检查项 | 结论 | 测试/依据 |
|---|---|---|
| 关闭顺序：停止接收 HTTP → 等待活动请求 → Engine 排空 → WAL.Close → 返回/记录错误 | **PASS** | 代码路径如上；新增测试 `TestServeListenerWaitsForInFlightRequestBeforeClosingWAL`（`server_test.go:358`）：通过 `io.Pipe` 分两段发送请求体使 HTTP handler 阻塞在 JSON 解码；调用关闭后 150ms 内 `serveListener` 未返回，期间 `wal.Open(path)` 返回 `wal.ErrLocked`（证明 WAL 未提前关闭）；补全请求体后该请求仍收到 200 `limit order placed`，随后关闭返回 nil、WAL 锁释放、记录可读；原 `TestServeListenerShutdownStopsHTTPThenClosesWAL` 验证空闲关闭后 HTTP 拒绝新请求、WAL 锁定释放并可重启恢复。 |
| 关闭过程中已接受请求不丢失成功响应、WAL 不被提前关闭 | **PASS** | 上述在途请求测试验证响应完整返回且 WAL 在响应完成前保持锁定；`TestServeListenerShutdownStopsHTTPThenClosesWAL` 验证关闭后数据持久化可重启恢复。 |

**结论：全部 PASS。**（备注：超过 5 秒的在途请求会触发 `Shutdown` 超时错误并继续关闭流程，此行为在报告中列明，错误不会被静默忽略。）

---

## 6. 故障注入覆盖

所有故障注入均通过包内可控钩子/包装器或确定性原始 WAL 记录构造，不依赖偶然磁盘故障：

| 故障场景 | 测试与注入方法 | 结果 |
|---|---|---|
| Append 失败 | `TestFailStopOnWALAppendError`（`engine/execution_test.go:76`）：`faultWAL` 包装真实 `*wal.WAL`，`Append` 返回包装 `wal.ErrWriteFailed` 的错误；底层 WAL 不写入 | PASS（fail-stop、无状态发布、无新增 WAL、后续拒绝、重启复用序号） |
| fsync 失败 | `TestFailStopOnWALFsyncError`（`engine/execution_test.go:154`）：`faultWAL.Append` 在 WAL 写入/fsync 边界返回包装 `wal.ErrSyncFailed` 的错误，Engine 按链路错误 fail-stop；真实 WAL 实例的 `syncFn` 失败路径另由 `wal/wal_test.go:TestAppendFailureMakesInstanceUnusable/fsync_failure` 验证 | PASS（`ErrSyncFailed` 可识别、无状态发布、无 WAL 记录、后续拒绝、重启序号从 1 开始） |
| ApplyBatch 失败 | `TestFailStopOnApplyBatchFailureAfterWAL`（`engine/execution_test.go:197`）：WAL 成功后 `applyFn` 钩子返回注入错误，且在钩子中确认 `wal.LastWALSequence()==batch.WALSequence`；另有真实溢出批次与 HTTP 溢出场景 | PASS（WAL 已持久化、状态未发布、永久 fail-stop、重启可重放合法批次） |
| 内部 panic | `TestInternalPanicFailStopsAndIsNotBusinessError`（`engine/execution_test.go:259`）：`applyFn` 中 `panic("injected panic")` | PASS（recover 转 fail-stop，非业务错误，状态不变，后续拒绝，重启恢复） |
| Replay 中途失败 | `TestOpenEngineRejectsSequenceGapAndReplayFailure/replay_apply_failure`（`engine/persistence_test.go:604`）：3 条 WAL 记录中修改第 2 条 payload `commandSequence`（2→5）并重算 CRC，保持帧/序号结构合法 | PASS（第 1 条已应用后第 2 条 Apply 失败，返回 nil Engine、WAL 锁释放、第 3 条不会生效） |
| WAL.Close 失败 | `TestCloseWithErrorPropagatesWALCloseError`（`engine/persistence_test.go:661`）：`faultWAL.closeFn` 在真实 Close 后注入错误 | PASS（`CloseWithError` 返回注入错误（重复调用仍返回），底层 WAL 已关闭、锁已释放、数据可读） |
| 并发命令期间 fail-stop | `TestConcurrentCommandsDuringFailStopDoNotModifyState`（`engine/execution_test.go:307`）：WAL 成功后阻塞 applyFn，8 个并发写命令入队后释放触发 fail-stop | PASS（全部排队命令返回 `ErrEngineFailed`，状态/后续 WAL 不变，安全查询可用） |
| HTTP 请求处理期间关闭服务 | `TestServeListenerWaitsForInFlightRequestBeforeClosingWAL`（`server_test.go:358`）：分块请求体使 handler 阻塞在解码，期间发起 shutdown | PASS（请求成功响应未丢失，WAL 保持锁定直到请求完成，随后关闭释放锁并可恢复数据） |

**结论：全部 PASS。**  
补充：WAL 损坏/序号断裂启动失败由 `engine/persistence_test.go:519,570` 与 `server_test.go:221` 覆盖。

---

## 7. 文档与测试验收

| 检查项 | 结论 | 依据 |
|---|---|---|
| 实施报告包含架构图、执行流程图、关闭时序图，全部使用 Mermaid | **PASS**（本次补齐） | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_4_ENGINE_PERSISTENCE_V1.md`：新增“§11 架构图、执行流程图与关闭时序图（Mermaid）”，含 3 个 ` ```mermaid ` 代码块（`flowchart TD` 架构图、`flowchart TD` 执行流程图、`sequenceDiagram` 关闭时序图）；本机无 `mmdc`，已按 Mermaid 标准语法人工核对。 |
| 全量验收命令 | **PASS** | 见下方命令输出。 |

```
$ go test -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	0.414s
ok  	github.com/cloakscn/crypto-exchange/domain	0.006s
ok  	github.com/cloakscn/crypto-exchange/engine	1.051s
ok  	github.com/cloakscn/crypto-exchange/orderbook	10.032s
ok  	github.com/cloakscn/crypto-exchange/wal	0.217s

$ go test -race -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	1.453s
ok  	github.com/cloakscn/crypto-exchange/domain	1.030s
ok  	github.com/cloakscn/crypto-exchange/engine	2.379s
ok  	github.com/cloakscn/crypto-exchange/orderbook	11.055s
ok  	github.com/cloakscn/crypto-exchange/wal	2.354s

$ go vet ./...
（无输出，退出码 0）
```

重复稳定性验证（新增关键测试 `-count=5`）均通过。

---

## 8. 本次验收修改内容

- **生产代码：未修改**（`engine/persistence.go`、`engine/engine.go`、`engine/execution.go`、`main.go`、`server.go`、`wal/` 生产代码、`domain/`、`orderbook/`、`go.mod`、`CHANGELOG.md` 均保持 2.3.4 交付状态）。
- 测试补充：
  - `engine/execution_test.go`：新增 `TestInternalPanicFailStopsAndIsNotBusinessError`、`TestConcurrentCommandsDuringFailStopDoNotModifyState`；
  - `engine/persistence_test.go`：`replay_apply_failure` 增强为 3 条记录中间失败；`TestRestartRestoresIdempotencyReplayAndConflict` 增加重启后完整幂等元数据/原始响应/trade 数断言；
  - `server_test.go`：新增 `TestServeListenerWaitsForInFlightRequestBeforeClosingWAL`。
- 文档：
  - `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_4_ENGINE_PERSISTENCE_V1.md`：补充 Mermaid 架构图、执行流程图、关闭时序图；
  - 新增 `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/review-reports/STAGE2-3_IMPLEMENTATION_REVIEW_PHASE2_3_4_ENGINE_PERSISTENCE_AUDIT_V1.md`（本报告）。

---

## 9. 未解决风险与说明

1. **Engine 层 fsync 故障注入边界**：`faultWAL.Append` 在 WAL 写入/fsync 边界返回包装 `wal.ErrSyncFailed` 的错误，未跨包触发真实 `wal.WAL` 内部 `syncFn`（`wal` 内部钩子未导出）；真实 WAL fsync 失败路径已由 `wal/wal_test.go` 单独覆盖，Engine 侧错误传播路径一致。
2. **HTTP 优雅关闭超时**：`srv.Shutdown` 超时 5 秒；超时后仍会关闭 Engine/WAL 并返回 `errors.Join` 错误，超过 5 秒的长请求可能被中断；正常请求（含测试中的在途请求）等待完成且响应不丢失。
3. **确定性坏批次重启不可恢复**：WAL 成功但 ApplyBatch 因事件本身违反领域不变量失败（如溢出）时，重启 Replay 会再次 Apply 失败并拒绝 Ready；需人工修复/运维处理，这是“Replay 失败不得 Ready”的预期行为。
4. **无 Snapshot/WAL 轮转**：启动全量 Replay，WAL 持续增长（按阶段限制未实现）。
5. **旧关闭签名**：`Engine.Close()`/`Exchange.Close()` 无返回值，仅记录错误到 stderr；服务主路径使用 `CloseWithError()` 返回错误并由 `main` 处理。
6. **Mermaid 渲染工具缺失**：本机未安装 `mmdc`，3 个 Mermaid 图通过语法人工检查；GitHub/支持 Mermaid 的 Markdown 查看器可渲染。

---

## 10. Git 状态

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

- `CHANGELOG.md`、`engine/engine.go`、`main.go` 为已跟踪文件修改（含阶段 2.3.4 交付内容）；`docs/` 等目录为未跟踪内容；本次验收仅修改测试文件与文档（`engine/execution_test.go`、`engine/persistence_test.go`、`server_test.go`、`docs/STAGE2_3_4_IMPLEMENTATION_REPORT.md`）并新增本报告。
- 未提交、未推送、未部署。

**专项验收完成，等待审核；不进入阶段 2.3.5。**


---

## 文档整理后的阶段定位

本报告审查 Engine 持久化接入，不覆盖后续 Snapshot 文件持久化边界。2.3.5 实施及审查报告、2.3.6 A/B/C 证据分别补充 Snapshot 和崩溃恢复测试。

**证据边界：**本节仅为跨文档导航，不增加新的测试结果，不改变原报告记录的 Commit、测试命令、执行环境或历史 Git 状态。Stage 3 冻结文档定义后续设计，不证明 Stage 2 已实现资金账本能力。
