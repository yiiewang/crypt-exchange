# STAGE3-6_TEST_REPORT_SNAPSHOT_LIFECYCLE_V1.md — Stage 3.6 P3 Snapshot 生命周期与 Close 语义测试报告

> **文档性质：TEST REPORT / EVIDENCE（P3 测试报告 / Manifest `P3-D3`）**
>
> - **Task ID / Revision**：`PE-S36-INT-P3` / `Rev 1`。
> - **输入版本**：V2 设计 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（`PE-S36-INT-002` Rev 1，`N-D2-V2` PASS）；规格 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`；`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`；授权记录 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P3_AUTHORIZATION_V1.md`（`DR-STAGE3-6-P3-2026-12-23`）；已批准 `DEC-03`/`DEC-06`。
> - **执行时间**：2026-12-23。
> - **环境**：`go version go1.24.13 linux/amd64`；`Linux 5.4.241-1-tlinux4-0017.12 x86_64`；分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区。
> - **诚实性声明**：以下均为本轮实际执行命令与输出摘要；未执行/未授权项标 `NOT COVERED`/`UNKNOWN`；故障注入不冒充真实 syscall/磁盘故障；不构成验收/Commit/Push。

---

## 1. 基线命令与结果（实际执行）

| 命令 | 退出码 | 实际输出摘要 |
|---|---|---|
| `go test -count=1 ./...` | 0 | `ok root 1.340s; domain 0.006s; engine 3.113s; ledger 0.165s; matching 0.034s; wal 0.478s` |
| `go test -race -count=1 ./...` | 0 | `ok root 3.698s; domain 1.029s; engine 7.536s; ledger 1.439s; matching 1.210s; wal 2.946s` |
| `go test ./...` | 0 | `ok root 1.308s; domain cached; engine 3.152s; ledger 0.169s; matching 0.037s; wal cached` |
| `go test -race ./...` | 0 | `ok root 3.676s; domain cached; engine 7.421s; ledger 1.452s; matching 1.190s; wal cached` |
| `go vet ./...` | 0 | 无输出 |
| `git diff --check` | 0 | 无输出 |
| `go test -cover -count=1 ./engine/ ./ledger/` | 0 | `engine coverage: 78.7% of statements`；`ledger coverage: 65.9% of statements`（观察值） |
| `gofmt -l engine/engine.go engine/snapshot.go engine/snapshot_test.go engine/recovery_test.go ledger/snapshot.go ledger/snapshot_test.go` | 0 | 无输出 |
| 定向 Engine P3：`go test -count=1 -v ./engine/ -run 'TestStage36Snapshot(EmptyStateRejected\|SaveLoadAndRestart\|FailureKeepsOldSnapshotAndState\|BlockedDoesNotBlockCommands\|SaveAfterCloseReturnsClosed\|SavesLastPublishedAfterFailStop\|NilPersistenceFunctionReturnsInternal\|ConcurrentSavesSerialized\|SaveCloseLinearization\|CloseWaitsInProgressSave\|QueuedSaveAfterCloseReturnsClosed\|ConcurrentSavesNewestWins\|DoesNotBlockCommands\|DirSyncUncertainPropagatesAndDoesNotFailStop\|CloseQueuedCommandsThenWAL\|CloseIdempotentErrorAggregationAndLockRelease\|AfterFailStopRecoversViaWALIncremental)$'` | 0 | 17 个测试函数全部 PASS（含 17 项中既有 P2 测试与新增 P3 测试） |
| 定向 Ledger P3：`go test -count=1 -v ./ledger/ -run 'TestStage36SnapshotFaultInjection\|TestStage36LoadSnapshotStatSizePrecheck\|TestSaveAndLoadSnapshotFile\|TestSnapshotRejectsMissingStartupConfig\|TestSnapshotLegacyFormatRequiresConfigStillClassified'` | 0 | 全部 PASS（含 10 个故障注入子测试与 6 个配置 fail-closed 子测试） |

- 全量测试无 FAIL/SKIP；`-race` 全量通过（含新增 P3 并发/Close/Snapshot 测试）。
- 既有 P2/P4 测试与 root HTTP/Server 测试保持原状并全部通过（P3 未修改 `main.go`/`server.go`/root 测试）。

---

## 2. P3 测试覆盖矩阵（V2 §9.3 / §7.4 / DEC-03 / DEC-06）

### 2.1 Engine 生命周期、Close 与线性化（`engine/snapshot_test.go`）

| 测试 | 覆盖点 | 注入/边界 |
|---|---|---|
| `TestStage36SnapshotSaveCloseLinearization` | `SaveSnapshot` 持 `lifecycleMu` 捕获 published S1 后并发命令发布 S2；Close 开始后新 `SaveSnapshot`/`Submit` 返回 `ErrEngineClosed`；`saveSnapshotFn` 仍为 1 次；Close 不提前返回/不提前关 WAL；释放后保存成功并保持 S1 线性化；Close 顺序 WAL→cleanup；快照加载等于 S1；无 fail-stop | Engine 实例字段 `saveSnapshotFn` gate + `snapshotProbeWAL` 包装观察 WAL/cleanup 顺序（channel/stop 同步，无 sleep/随机） |
| `TestStage36SnapshotCloseWaitsInProgressSave` | Close 在 SaveSnapshot 阻塞期间等待；阻塞回调内校验 WAL 未 close；释放后 Save 成功、Close 返回、WAL 关闭 1 次、cleanup 1 次；快照可加载且等于捕获状态 | `saveSnapshotFn` gate + `snapshotProbeWAL` |
| `TestStage36SnapshotQueuedSaveAfterCloseReturnsClosed` | 第一个 Save 持锁阻塞，第二个 Save 排队；Close 设置 closing 后释放第一个；第一个成功写入，排队 Save 返回 `ErrEngineClosed` 且不调用持久化；快照有效；关闭目录无临时残留 | `saveSnapshotFn` gate + `runtime.Gosched` 重排（既有并发测试同模式） |
| `TestStage36SnapshotConcurrentSavesNewestWins` | 多并发 Save 串行（`maxActive==1`、calls==2）；保存序列严格 `[S1, S2]`（旧不覆盖新）；最终 Snapshot 等于最新 published S2 且通过 CXS3 不变量编码 | `saveSnapshotFn` 记录 + gate |
| `TestStage36SnapshotDoesNotBlockCommands` | Save 阻塞期间查询与写命令均完成；Save 未返回；释放后快照等于线性化前状态 | `saveSnapshotFn` gate |
| `TestStage36SnapshotDirSyncUncertainPropagatesAndDoesNotFailStop` | `SaveSnapshot` 保留 `ledger.ErrSnapshotDirSyncUncertain` 错误链；不触发 fail-stop；后续在线命令成功 | 返回包装 sentinel 的 `saveSnapshotFn` |
| `TestStage36SnapshotCloseQueuedCommandsThenWAL` | Close 停止入队后先 drain 已入队查询与写命令（在 Snapshot 仍阻塞时完成回复并发布写结果）；Close 不提前关闭 WAL/cleanup；释放 Save 后 Close 才 WAL→cleanup；快照为写命令前状态；WAL 记录数与恢复状态游标一致（strict 读取） | `saveSnapshotFn` gate + Enqueue reply channel + `snapshotProbeWAL` + cleanup 计数 |
| `TestStage36SnapshotCloseIdempotentErrorAggregationAndLockRelease` | `CloseWithError` 幂等返回同一 `errors.Join`（WAL close error + cleanup error 均可 `errors.Is`）；WAL close/cleanup 各调用 1 次；关闭后 WAL 锁已释放可重新 `wal.OpenStrict`；关闭后 Save 返回 `ErrEngineClosed` 且不建文件 | `snapshotProbeWAL.closeErr` + cleanup error 注入 |
| `TestStage36SnapshotEmptyStateRejected`（既有） | 空状态 Save 返回 `ErrSnapshotEmptyState` + `ledger.ErrSnapshotInvalidState`，不创建文件 | 真实文件系统断言 |
| `TestStage36SnapshotSaveLoadAndRestart`（既有） | CXS3 保存/加载/重启状态与 GetBook 一致 | 真实文件系统 + `OpenEngineWithConfig` |
| `TestStage36SnapshotFailureKeepsOldSnapshotAndState`（既有） | 保存失败保留旧 Snapshot 字节与 published 状态；后续写命令与保存成功 | `saveSnapshotFn` 返回错误 |
| `TestStage36SnapshotBlockedDoesNotBlockCommands`（既有） | 保存阻塞期间命令进度与保存前状态线性化 | `saveSnapshotFn` gate |
| `TestStage36SnapshotSaveAfterCloseReturnsClosed`（既有） | 关闭后 Save 立即 `ErrEngineClosed` 不建文件 | 真实文件系统断言 |
| `TestStage36SnapshotSavesLastPublishedAfterFailStop`（既有） | DEC-06：fail-stop 后 Save 保存最后发布状态且不清除 fail-stop | `instrumentedWAL.failAppend` |
| `TestStage36SnapshotNilPersistenceFunctionReturnsInternal`（既有） | `saveSnapshotFn=nil` 返回 `ErrInternalState` 不建文件 | 字段置 nil |
| `TestStage36SnapshotConcurrentSavesSerialized`（既有） | 两个并发 Save 串行（`maxActive==1`、calls==2） | `saveSnapshotFn` gate |

### 2.2 快照/恢复交互（`engine/recovery_test.go`）

| 测试 | 覆盖点 | 注入/边界 |
|---|---|---|
| `TestStage36SnapshotAfterFailStopRecoversViaWALIncremental` | AppendExpected 已写 WAL 但返回错序号导致 fail-stop 不发布；DEC-06 Save 保存旧 published 状态；重启后 Snapshot+Incremental 补齐 WAL 中已写记录，恢复游标与订单状态正确 | `instrumentedWAL.appendSeqDiff`（接口包装级注入）+ 真实严格 WAL/Snapshot 重启 |

### 2.3 Ledger 文件阶段故障注入与 `os.Stat` 预检查（`ledger/snapshot_test.go`）

| 测试/子测试 | 覆盖点 | 注入/边界 |
|---|---|---|
| `TestStage36SnapshotFaultInjection/create_temp_failure` | createTemp 失败返回注入错误、无 post-rename sentinel、目录仅旧 Snapshot、旧字节不变 | 包内 var `snapshotCreateTemp` |
| `TestStage36SnapshotFaultInjection/write_failure` | write 失败清理临时文件、旧 Snapshot 字节不变且可加载 | `snapshotWrite` |
| `TestStage36SnapshotFaultInjection/sync_file_failure` | fsync file 失败清理临时文件、旧 Snapshot 保留 | `snapshotSyncFile` |
| `TestStage36SnapshotFaultInjection/close_file_failure` | close file 失败清理临时文件、旧 Snapshot 保留 | `snapshotCloseFile` |
| `TestStage36SnapshotFaultInjection/rename_failure` | rename 失败清理临时文件、旧 Snapshot 保留且可加载 | `snapshotRename` |
| `TestStage36SnapshotFaultInjection/cleanup_remove_failure_preserves_primary_error` | Remove 失败时仍返回主 write 错误、remove 被调用、旧 Snapshot 不变、遗留临时文件（best-effort 清理语义） | `snapshotWrite` + `snapshotRemove` |
| `TestStage36SnapshotFaultInjection/dir_open_failure` | rename 后目录 open 失败返回 `ErrSnapshotDirSyncUncertain` + 底层错误；不删除已 rename 文件；无临时残留；正常加载到新状态 | `snapshotOpenDir` |
| `TestStage36SnapshotFaultInjection/dir_sync_failure` | rename 后目录 sync 失败返回 sentinel + 底层错误；新文件保留且可加载；无临时残留 | `snapshotSyncDir` |
| `TestStage36SnapshotFaultInjection/dir_close_failure` | rename 后目录 close 失败返回 sentinel + 底层错误；新文件保留且可加载；无临时残留 | `snapshotCloseDir` |
| `TestStage36SnapshotFaultInjection/dir_sync_and_close_failure_joined` | 目录 sync+close 同时失败时错误链同时含 sentinel 与两个底层错误；新文件保留 | `snapshotSyncDir` + `snapshotCloseDir` |
| `TestStage36LoadSnapshotStatSizePrecheck` | 稀疏文件 `MaxSnapshotFileSize+1` 由 `os.Stat` 预检查返回 `ErrSnapshotTooLarge`；配置 fail-closed 仍先于 stat；缺失文件保留 `os.ErrNotExist` | 真实 OS 稀疏文件（`Truncate`，不分配 64MiB） |
| 既有 `TestSaveAndLoadSnapshotFile` / `TestSnapshotRejectsMissingStartupConfig` / `TestSnapshotLegacyFormatRequiresConfigStillClassified` 等 | CXS3 往返、配置 fail-closed（nil/empty/zero max/duplicate/invalid binding，覆盖 Payload/Record/Load）、旧 `CXSN` 分类、不变量等回归全部 PASS | 真实文件系统+用例 |

### 2.4 注入级别声明（V2 §9.1）

- **Engine 实例字段注入**：`Engine.saveSnapshotFn`（阻塞 gate / 返回错误 / nil / 包装 sentinel）；测试不并行，替换后 `defer` 恢复原值（`saveSnapshotFn` 相关测试均在 `engine/snapshot_test.go`，未使用 `t.Parallel`）。
- **Ledger 包内注入 vars**：`snapshotCreateTemp`/`snapshotWrite`/`snapshotSyncFile`/`snapshotCloseFile`/`snapshotRename`/`snapshotOpenDir`/`snapshotSyncDir`/`snapshotCloseDir`/`snapshotRemove`；测试不并行，逐个 `defer` 复位。
- **接口/测试包装边界**：`snapshotProbeWAL` 包装真实 `*wal.WAL` 观察 Close 调用与顺序（仍是真实 WAL 文件/锁）；`instrumentedWAL.appendSeqDiff` 为既有接口包装注入（P2 提供，本轮仅使用）。
- **真实 OS 边界**：`os.Stat` 稀疏超大文件预检查、真实临时目录文件/rename/load 往返。
- **未执行/未声称**：真实 syscall 失败注入、真实磁盘/硬件错误、真实断电/崩溃后文件系统可见性（`UNKNOWN`）。

---

## 3. 未覆盖项与 `UNKNOWN`

- **`NOT COVERED`**：P5 旧路径退场与旧 WAL/测试收口；P6 FZ-01～FZ-11 最终逐项证据矩阵、固定种子 Reference 最终复跑；HTTP/Server 新 P3 相关端到端关闭顺序（P4 既有 root 测试已通过，但 P3 未改 root）。
- **`UNKNOWN`**：真实断电/硬件缓存丢失后 `rename` 与目录 `fsync` 失败场景下启动实际加载到新文件还是旧文件；文件系统/网络文件系统语义；Go 调度下更多未枚举并发交错（已用确定性 barrier/gate/stop channel 覆盖关键路径，但无法穷举）。
- **不构成验收/Commit/Push**：本报告仅为 P3-D3 测试证据，P3-D4 独立实施审查与 P3-D5 用户验收另行进行。
