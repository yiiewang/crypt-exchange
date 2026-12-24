# STAGE3-6_TEST_REPORT_ENGINE_CORE_V1.md — Stage 3.6 P2 Engine 核心测试报告

> **文档性质：TEST REPORT / EVIDENCE（P2 测试报告 / Manifest `P2-D3`）**
>
> - **Task ID / Revision**：`PE-S36-INT-P2P4` / `Rev 1`（P2+P4 合并实施；P2 测试证据）。
> - **输入版本**：V2 设计 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`；规格 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`；DEC-01～11 已批准；P2+P4 合并授权 `DR-STAGE3-6-P2P4-2026-12-23`。
> - **执行时间**：2026-12-23。
> - **环境**：`go version go1.24.13 linux/amd64`；`Linux 5.4.241-1-tlinux4-0017.12 x86_64`；分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区。
> - **诚实性声明**：以下为实际命令输出摘要；未执行/未授权项标 `NOT COVERED`/`UNKNOWN`，不声称 FZ 全矩阵 PASS 或真实断电证明；不构成验收/Commit/Push。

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
| `go test -count=1 -cover ./engine/ .` | 0 | `engine coverage: 78.5% of statements`；`root coverage: 87.4% of statements`（观察值） |
| `go test -count=1 -v ./engine/ -run 'TestStage36SubprocessSIGKILL'` | 0 | `TestStage36SubprocessSIGKILLAfterWALBeforePublish PASS (0.12s)`；`TestStage36SubprocessSIGKILLBoundaryRestart PASS (0.11s)` |
| `gofmt -l <全部改动生产/测试文件>` | 0 | 无输出 |

- 本轮全量 `go test -count=1 ./...` 无 FAIL/SKIP 输出；`go test -race -count=1 ./...` 通过。
- 测试函数数量：`engine` 68 个测试函数（另有子测试/helper），root 21 个；`engine` 测试文件 8 个（含 1 个 unix crash helper 与 1 个非 unix stub）。

---

## 2. P2 测试覆盖矩阵（文件/测试 → V2 要求）

### 2.1 Engine 并发/关闭/查询/API（`engine/engine_test.go`）

| 测试 | 覆盖点 |
|---|---|
| `TestEngineConcurrentPlaceLimitOrders` | 单写者并发 16 笔不同价格/账户 Limit 单，全部成功，WAL 游标递增 16，订单 ID 连续，状态不变量通过 |
| `TestEngineSubmitAfterClose` | Close 后写/查询 `ErrEngineClosed`；Enqueue 拒绝 |
| `TestEngineCloseDrainsQueuedCommands` | 通过 `applyFn` gate 阻塞写命令期间入队第二命令，Close 开始后 drain 并完成已入队命令；关闭后状态含两笔订单 |
| `TestEngineClientCancelDoesNotAbortEnqueuedCommand` | Submit ctx 取消后已入队命令仍执行并发布 |
| `TestStage36StateSnapshotIsolation` | `StateSnapshot()` 深拷贝隔离：修改返回 Accounts/Orders/Markets/Control/Index 不影响 published 状态 |
| `TestEngineMarketBindingFor` | 多市场实例绑定查询、未知市场、`MarketSpecFor` 纯值转换 |
| `TestStage36QueryNoStateMutation` | 20 次 GetBook 后状态/Index/Cursor 深相等不变 |
| `TestStage36DeterministicConcurrencyMatrix` | 并发写/查询/SaveSnapshot barrier 矩阵；WAL 游标 = base+8；状态不变量通过 |

### 2.2 提交协议/幂等/管理/订单（`engine/execution_test.go`、`engine/management_test.go`）

| 测试 | 覆盖点 |
|---|---|
| `TestStage36IdempotencyReplayNoWAL` | 同 Key/Hash 重放 `IdempotentReplay=true`、字段一致、无新增 WAL/状态不变；永久保留字段 |
| `TestStage36IdempotencyConflictRejected` | 同 Key 不同 Hash `ErrIdempotencyConflict`，无 WAL、无 fail-stop、状态不变 |
| `TestStage36FZ05IdempotencyScopeIndependent` | 相同 client/key 下 PLACE_LIMIT 与 CREATE_ACCOUNT 独立记录/重放 |
| `TestStage36FZ02IdempotencyRetentionPermanent` | `expiresAt=null`、`permanent`、时钟前移后仍可重放且不写 WAL |
| `TestStage36FZ03CommandScopeMatrix` | 10 类 CommandType 的 Index Scope/ResultKind/ResponseSummary 映射矩阵 |
| `TestStage36OrderRejectedIdempotencyPersisted` | 流动性不足 `OrderRejected` 持久化（WAL+Index）、返回摘要/空 MatchesSummary、仅推进 OrderID、重放一致 |
| `TestStage36CommandRejectionNotPersisted` | 未知账户/余额不足/元数据缺失等命令拒绝不写 WAL/不改状态/不 fail-stop |
| `TestStage36CapacityLimitAdmission` | `MaxIdempotencyEntries=12`（11 bootstrap+1 order）达上限后新 Key 返回 `ledger.ErrResourceLimit` 不 fail-stop，已有 Key 重放成功 |
| `TestStage36ConcurrentSameKeySingleWAL` | barrier 并发同 Key/Hash：仅 1 次 Append、1 条 WAL、一个重放；状态仅 1 单 |
| `TestStage36ConcurrentSameKeyDifferentHash` | 并发同 Key 不同 Hash：1 成功 + 1 冲突，仅 1 条 WAL |
| `TestStage36ApplyBeforeWAL` | `applyFn` 返回内部错误 → fail-stop，无 WAL Append，不发布 |
| `TestStage36FZ10FailedAppendNoPublish` | 注入 Append 失败 → fail-stop、不发布、后续写拒绝、查询只读可用 |
| `TestStage36FailStopOnSequenceMismatch` | 注入 Append 返回序号不一致 → fail-stop、不发布 |
| `TestStage36FZ10PublishSameCandidate` | `applyFn` 捕获 Candidate：发布状态指针 == Candidate；发布前后 `EncodeSnapshotPayload` 字节一致；旧状态未被 Apply 修改 |
| `TestStage36InternalPanicFailStop` | 注入 panic → fail-stop、无 WAL、不发布 |
| `TestStage36PlaceOrderCommandBoundaries` | nil args、非法 type/market/account/clientOrderId、缺 metadata、负价格/零数量命令级拒绝且状态不变 |
| `TestStage36OrderLifecycleAndBookState` | Limit 挂单→Market 部分成交→Trade/Settlement/PlacementSeq→GetBook 独立→Cancel 释放；状态不变量验证 |
| `TestStage36MarketOrderZeroFillRejectedDoesNotIncrementPlacementSeq` | 零成交拒绝不推进 `LastPlacementSeq` |
| `TestStage36MarketOrderCrossesMultipleMakers` | 市价单跨多 maker 成交、Matches/MatchesSummary/Trades/簿状态/不变量 |
| `TestStage36GetBookAfterFailStop` | fail-stop 后 GetBook 返回最后 published 簿、不改状态 |
| `TestStage36DeterministicCommandSequenceWithFixedSeed` | 固定确定性命令序列检查 WAL/Command 序列、游标推进与不变量 |
| `TestStage36EngineManagementCommands` | 7 类管理命令 + 3 类订单/cancel 内部 API；ManagementResult/ResponseSummary；Credit/Journal/Postings/无 Reservation；游标 |
| `TestStage36ManagementIdempotentReplay` | 管理命令重放、ManagementResult 深拷贝隔离、冲突、CreateAccount 账户已存在仍重放原结果 |
| `TestStage36ManagementRejectionsNoWAL` | 重复账户/非法 AssetID/重复 Prepare/缺元数据/nil args/负 CreatedAt 命令拒绝且状态不变 |
| `TestStage36SimulatedCreditSystemAccountSelection` | 无 SYSTEM → `ErrNoActiveSystemAccount` 不写 WAL；补 SYSTEM 后同 Key 成功；多 SYSTEM 取最小；冻结最小取次小 |
| `TestStage36CancelOrderIDBoundaries` | OrderID=0/错误账户/重复撤单 `ErrOrderNotFound` 无状态变化；有效 uint64 撤单与同 Key/Hash 重放 |

### 2.3 持久化与启动（`engine/persistence_test.go`）

| 测试 | 覆盖点 |
|---|---|
| `TestStage36OpenEngineFreshGenesis` | 默认配置新 WAL：空账户/资产、默认 binding、Cursors 0/Next=1、Control.ConfigHash、空 Orderbook；空 WAL 重启合法 |
| `TestStage36OpenEngineConfigValidationNoSideEffects` | 空 Markets/max=0/重复市场/非法 binding 等配置错误不创建目录/文件 |
| `TestStage36RestartRestoresBookOrdersTradesAndCursors` | 重启后完整 StateStore 深相等、Book 可用、WAL 14 条 |
| `TestStage36RestartRestoresIdempotencyReplayAndConflict` | 重启后重放/冲突正常，重放与冲突不追加 WAL（12 条） |
| `TestStage36OpenEngineRejectsCorruptedWALAndReleasesLock` | CRC 损坏拒绝、字节/目录条目不变、锁释放且无 `.lock` |
| `TestStage36OpenEngineRejectsTruncatedWALTailNoTruncate` | 截断尾帧拒绝、不自动截断/修复、字节哈希不变 |
| `TestStage36OpenEngineSingleInstanceLock` | 单实例锁 `ErrLocked`，关闭后可重开且 binding 正确 |
| `TestStage36OpenEngineRejectsUnexpectedDirEntry` | 未知目录条目 `ErrUnexpectedDataDirEntry`、目录与内容不变、不创建 WAL |
| `TestStage36StartupFailureClosesWALOnReadError` | `ReadAllRecords` 失败关闭 WAL、执行 cleanup、错误链保留 |
| `TestStage36CloseWithErrorPropagatesWALCloseError` | Close 错误传播 |

### 2.4 严格恢复/Snapshot/子进程（`engine/recovery_test.go`、`engine/snapshot_test.go`）

| 测试 | 覆盖点 |
|---|---|
| `TestStage36RecoverySnapshotIncrementalEqualsFullReplay` / `TestStage36SnapshotReplayRecomputeConsistency` | 同一份 WAL：Snapshot+Incremental 与 Full Replay 完整 StateStore 深相等，Orders/Trades/Settlement/Orderbooks/LastPlacementSeq/Cursors/Index/Control/Markets 字段一致，`EncodeSnapshotPayload` 字节一致 |
| `TestStage36RecoveryRejectsBoundaryMismatch` | 篡改 Snapshot Cursors `LastAppliedCommandSequence` / `LastAppliedEventSequence` → `errRecoveryBoundary`，文件字节不变 |
| `TestStage36RecoveryRejectsPrefixGap` | 删除 WAL 中间帧（1..5,7..13 + Snapshot@13）→ `wal.ErrCorruptWAL`/`ErrSequenceGap`，字节不变 |
| `TestStage36RecoveryRejectsIncrementalFirstGap` | `recoverState` 合成首增量缺口记录 → `errRecoveryBoundary`；连续记录可恢复 |
| `TestStage36RecoveryRejectsSnapshotAheadOfWAL` | Snapshot S=13 + 3 条 WAL → `errRecoveryBoundary`，字节不变，锁释放 |
| `TestStage36RecoveryRejectsSnapshotConfigMismatch` | maxIdempotencyEntries / Market binding 不一致 → `ErrSnapshotInvalidPayload` / `ErrSnapshotInvalidState`，字节不变 |
| `TestStage36RecoveryRejectsLegacyDataUnchanged` | 旧 `CXSN` Snapshot → `ErrLegacySnapshotFormat`；旧 domain WAL 帧 → `ErrLegacyWALFormat`；目录条目/字节不变、不创建新文件 |
| `TestStage36RecoveryEmptyWALAndSnapshot` | 空 WAL + Snapshot S=12 → `errRecoveryBoundary`，字节不变；空 WAL 无 Snapshot Genesis 由 persistence 测试覆盖 |
| `TestStage36RecoveryRejectsSnapshotOperatorMutation` | Snapshot 末字节篡改 → `ledger.ErrSnapshotCRCMismatch`，字节不变、无 fallback |
| `TestStage36RuntimeCursorWALDivergenceFailStop` | 注入 NextSequence 偏离与 WAL LastSequence 偏离 → fail-stop、不写 WAL、不发布 |
| `TestStage36RecoveryPreservesLockDuringReadAllRecords` | `afterOpenStrictHook` 在 OpenStrict 返回后、ReadAllRecords 前探测同路径 OpenStrict → `wal.ErrLocked`；目录无 `.lock` |
| `TestStage36SubprocessSIGKILLAfterWALBeforePublish` / `TestStage36SubprocessSIGKILLBoundaryRestart` | 子进程在 SaveSnapshot 后、下一命令 `AppendExpected` fsync 成功返回前被 SIGKILL；父进程验证 WAL 13 条、Snapshot 1 单、重启增量/Full Replay 深相等且订单 2 存在 |
| `TestStage36SnapshotEmptyStateRejected` | 空状态 SaveSnapshot 返回 `ErrSnapshotEmptyState`+`ledger.ErrSnapshotInvalidState`，不建文件 |
| `TestStage36SnapshotSaveLoadAndRestart` | CXS3 保存/加载与 published 状态深相等，重启恢复 |
| `TestStage36SnapshotFailureKeepsOldSnapshotAndState` | 注入保存失败：旧 Snapshot 字节不变、状态不变、在线命令继续、后续保存成功 |
| `TestStage36SnapshotBlockedDoesNotBlockCommands` | gate 阻塞保存期间写命令完成；保存线性化捕获点在并发命令之前（Snapshot 1 单且 WAL 游标 12） |
| `TestStage36SnapshotSaveAfterCloseReturnsClosed` | Close 后保存 `ErrEngineClosed`、不建文件 |
| `TestStage36SnapshotSavesLastPublishedAfterFailStop` | fail-stop 后保存最后 published 状态（DEC-06），不清除 fail-stop |
| `TestStage36SnapshotNilPersistenceFunctionReturnsInternal` | `saveSnapshotFn=nil` → `ErrInternalState`，不建文件 |
| `TestStage36SnapshotConcurrentSavesSerialized` | 并发两次保存串行化（`maxActive=1`） |

### 2.5 故障注入级别说明

- **函数/包内字段级注入**：`Engine.applyFn`、`Engine.saveSnapshotFn`、`Engine.now`、`instrumentedWAL` 包装接口、`afterOpenStrictHook`；测试 `defer` 恢复/独立实例，不使用 `t.Parallel`。
- **子进程 SIGKILL**：`TestCrashHelperProcessSIGKILL` 子进程在 WAL `AppendExpected` fsync 返回后、Engine 发布前被 `SIGKILL`；**仅证明进程崩溃后 WAL 重放**，不证明真实断电/硬件缓存丢失（`UNKNOWN`）。
- **未使用**：真实 syscall/OS 故障注入、真实断电；未冒充。

---

## 3. FZ 相关 Engine 用例映射（仅 P2/P4 子集）

| FZ | 本轮 Engine 相关测试 | 状态 |
|---|---|---|
| FZ-02 幂等永久保留 | `TestStage36FZ02IdempotencyRetentionPermanent`、`TestStage36IdempotencyReplayNoWAL`、重启恢复测试 | 已执行 PASS（子集；P6 总检未做） |
| FZ-03 Command/Scope | `TestStage36FZ03CommandScopeMatrix`（Engine 10 类型）；ledger/wal 既有测试 | 已执行 PASS（Engine 子集） |
| FZ-05 Envelope Scope / 幂等 Scope 独立 | `TestStage36FZ05IdempotencyScopeIndependent`；ledger/wal 既有测试 | 已执行 PASS（Engine 子集） |
| FZ-10 AppendExpected | `TestStage36FZ10FailedAppendNoPublish`、`TestStage36FZ10PublishSameCandidate`、`TestStage36FailStopOnSequenceMismatch`、SIGKILL 恢复测试；`wal/append_expected_test.go` 迁移属 P5 | Engine 子集 PASS；WAL 并发单胜者 P5 `NOT COVERED` |
| 其他 FZ（01/04/06/07/08/09/11） | Engine 子集含模拟入账无 Reservation、订单结算/PlacementSeq 等断言；wal/ledger 既有测试仍通过；完整逐项 FZ 证据属 P6 | `NOT COVERED`（最终逐项验收） |

**明确未覆盖**：P3 生命周期测试、P5 旧路径移除与旧 WAL/Codec 测试迁移、P6 FZ-01～FZ-11 完整矩阵/证据、独立固定种子 Reference、真断电/OS/磁盘故障、`TestStage36HTTP...` 外的生产外部调用方场景。

---

## 4. 未执行/未覆盖项

- P3：`lifecycleMu`/`closing`/Close 等待/排队 Save/多 Save 线性化（含与 Close 并发）测试 `NOT COVERED`；`ledger/snapshot.go` 文件阶段故障注入/`ErrSnapshotDirSyncUncertain` 未修改未测试。
- P5：旧 `wal.Open`/旧 Codec/旧 `scanFile` 截断/`domain.StateStore` 删除与旧测试迁移（含 `wal/append_expected_test.go`）`NOT COVERED`。
- P6：FZ 全矩阵、固定种子独立 Reference、全量验收证据 `NOT COVERED`；`docs/IMPLEMENTATION_STATUS.md`/FZ 证据表未更新（禁止修改既有 docs）。
- 真实断电/硬件缓存/网络文件系统语义 `UNKNOWN`。

---

## 5. 声明

本测试报告仅记录本轮实际执行结果，不构成用户验收、不构成 Commit/Push/合并/部署授权；未伪造测试输出或 Commit。
