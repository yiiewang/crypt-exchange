> **文档控制（Stage 2 文档整理副本）**  
> - 文档类型：Stage 2.3.6-C Snapshot 边界与崩溃恢复实施报告。  
> - 证据边界：Snapshot 持久化边界的历史测试结果。真实断电、OS/内核崩溃及硬件写缓存丢失不得标记为已验证。  
> - 结果口径：测试计划定义预期，不构成测试已通过的证据；测试结果必须以对应实施报告的实际执行记录为准。  
> - 故障分类：PASS / FAIL / UNKNOWN / NOT COVERED 必须分别使用；SIGKILL 不等于 OS 崩溃或真实断电；Rename 成功不证明目录项已持久化。  
> - 权威关系：后续专项计划与实施报告用于补充或修订早期计划；Stage 3 冻结文档定义当前 Stage 3 约束，不追溯改写 Stage 2 历史记录。  
> - 阶段流转说明：文中“等待审核/不进入下一步骤”等表述仅记录该报告编写时的历史节点，不代表当前仍停留在该阶段；后续推进状态以文末跨文档定位及后续实施/审查报告为准。  


---

# 阶段 2.3.6-C 实施报告：Snapshot 持久化边界与崩溃恢复测试

> 日期：2026-12-17  
> 项目根目录：`/data/workspace/tmp/crypt-exchange`  
> 状态：**阶段 2.3.6-C 实施与收尾修订完成；已执行测试通过，未实际触发的清理异常/超时分支按 NOT COVERED / UNKNOWN 记录；独立架构审查 PASS**。
> 本次未修改生产代码、WAL/Snapshot 格式或 HTTP API；未提交、推送、部署；未进入阶段 D；不代表 Stage 2.3.6-C 自动验收通过，也不代表获得 Stage 3 实施授权。

## 1. 实施结果及 C 阶段完成情况

本阶段按照最终审核通过的 `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/test-plans/STAGE2-3_TEST_PLAN_PHASE2_3_6_C_SNAPSHOT_RECOVERY_V1.md` 完成 C1—C10 专项测试实施：

- Snapshot 保存前、临时 Header/Payload 部分写、fsync 后 rename 前、rename 后目录 fsync 前四个崩溃边界均使用真实子进程 SIGKILL 验证。
- C4 三态恢复模型（新 Snapshot@3、旧 Snapshot@2、Snapshot 缺失并含残留临时文件）使用真实 WAL 与独立 `domain.ApplyBatch` 参考状态验证；C4-b 已补充目录 `fsync` 失败后继续提交 WAL（S=3 → N=7）并分别验证**新 Snapshot@S+WAL tail、旧 Snapshot@S0+WAL tail、Snapshot 缺失+全量 WAL Replay** 三态均等于独立 WAL 参考@N。
- C5 使用结构合法、仅 top-level `commandSequence` 做等长替换并重算 CRC 的旧 WAL 批次，先经导出 WAL API 校验结构，再验证错误 `ApplyBatch` 返回 `domain.ErrInvalidSequence`，最后验证重启仅从 Snapshot 之后 Replay。
- C6 覆盖 Snapshot 游标落后/追平/超前、WAL 断号、Snapshot 后 Replay 语义失败。
- C7 覆盖多市场、同价 FIFO、多档位多笔 Trade、部分成交、完全成交、部分成交后撤单、幂等重放与冲突，以及完整状态在 Snapshot 崩溃边界下的恢复。
- C8 覆盖 CRC、截断/长度、版本/Schema、代表性不变量/结构损坏、临时文件残留与显式移除损坏 Snapshot 后全量 Replay；测试计划 C8-d 已统一两类错误分类口径：结构解码/实体引用结构错误允许 `ErrSnapshotInvalidPayload`，解码成功后状态不变量失败返回 `ErrSnapshotInvalidState`，两类均须启动 fail-fast（nil Engine、文件不被修改）。
- C9 按 F1 清理约定实现单一 `t.Cleanup(cleanupAll)`、LIFO 防护、`sync.Once` gate 释放、有界等待与结果检查、worker panic recover 上报、二次超时保护活跃 worker 目录；既有固定 sleep 并发测试已替换为确定性实现。**正常测试中 cleanupAll 正常流程实际执行并通过；worker panic 分支未实际触发（NOT COVERED）；cleanup 二次超时分支未实际触发（UNKNOWN / NOT COVERED）。**
- C10 复用真实子进程 SIGKILL 基础设施；**helper 子进程在 readiness 前退出的失败清理路径已实际测试通过**；**readiness 10s 超时分支未实际触发（UNKNOWN / NOT COVERED）**。

**未发现需要修改生产代码的持久化一致性缺陷；未触发暂停条件。**

### 1.1 收尾结果口径（实际执行 vs 未触发）

| 项目 | 结果 | 依据 |
|---|---|---|
| C4-b 新增续写及三态恢复测试 | **PASS（实际执行）** | `TestStage236C4BParentDirSyncFailureReportsNewSnapshot` 新增子测试 `new_snapshot_at_S_with_wal_tail`、`old_snapshot_at_S0_with_wal_tail`、`missing_snapshot_full_wal_replay` 全部通过；完整比较/无重撮合均断言 |
| C9 正常 cleanup 流程 | **PASS（实际执行）** | C9-1~C9-5 及既有并发测试正常结束后 `cleanupAll` 均执行完成且无 `t.Errorf`；释放→等待→结果检查→临时文件检查→关闭 Engine→删除目录正常路径通过 |
| C9 worker panic 分支 | **NOT COVERED** | worker 已实现 `defer recover()` 与结果上报，但现有测试没有主动触发 worker panic；仅代码存在，未实测该分支 |
| C9 cleanup 二次超时分支 | **UNKNOWN / NOT COVERED** | `cleanupAll` 已实现超时保护活跃 worker 目录、保留 Engine/目录并 `t.Errorf`，但测试未主动构造 worker 超过 5s 未返回；未实际触发 |
| C10 readiness 前退出 | **PASS（实际执行）** | `TestStage236C10HelperEarlyExitCleanupNoHang`（子测试进程 `TestStage236C10HelperFailureChildProcess`）实际执行通过：15s 内非零退出、输出包含 `before readiness`、无挂起、WAL 锁释放、无 snapshot temp |
| C10 readiness timeout 分支 | **UNKNOWN / NOT COVERED** | `runCrashHelper` 10s readiness 超时路径未主动触发；hold pipe 超时分支亦未触发 |
| OS/内核崩溃、真实断电、硬件写缓存丢失、目录项持久性 | **UNKNOWN** | 现有测试仅使用进程 SIGKILL/进程错误，不能证明上述故障模型，不得标记 PASS |

```mermaid
flowchart LR
    A["真实 WAL 1..N"] --> B["独立参考: wal.Open/ReadAll + ApplyBatch"]
    A --> C["Snapshot 保存故障边界 (C1-C4)"]
    A --> D["Snapshot 游标/组合恢复 (C5-C7)"]
    C --> E["SIGKILL 子进程 / 函数错误注入"]
    E --> F["父进程检查真实磁盘文件"]
    F --> G["重新 OpenEngine 从磁盘恢复"]
    B --> H["checkStateGraph / checkStateEqual / checkNoRematch"]
    G --> H
    D --> G
```

## 2. 新增和修改文件清单

### 新增文件

| 文件 | 内容 |
|---|---|
| `engine/snapshot_stage236c_test.go` | 跨平台 C 测试辅助、C4-b、C4-c、C5-a、C6 边界测试 |
| `engine/snapshot_stage236c_matrix_test.go` | C7-a 完整交易状态、C8-a~f 损坏/不变量/临时文件边界测试 |
| `engine/snapshot_stage236c_c9_test.go` | C9-1~C9-5 并发测试、F1 `cleanupAll`/worker/gate 基础设施、既有并发测试确定性 helper |
| `engine/crash_helper_stage236c_unix_test.go` | Unix 平台 C1、C2、C3-a、C4-a、C5-b、C7-b 真实 SIGKILL 测试，C10-b helper 失败清理测试 |
| `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_6_C_SNAPSHOT_CRASH_RECOVERY_V1.md` | 本实施报告 |

### 修改测试文件（仅测试代码）

| 文件 | 修改内容 |
|---|---|
| `engine/crash_helper_unix_test.go` | 新增 `snapshot_before_save`、`snapshot_temp_partial_header`、`snapshot_temp_partial_payload` 三个 crash point 及子进程处理分支（仅测试 helper） |
| `engine/crash_helper_other_test.go` | 新增 `TestStage236CCrashHelperUnsupportedPlatform` 显式 `t.Skipf`，不伪造通过 |
| `engine/snapshot_test.go` | 将既有 `TestConcurrentSaveSnapshotSerializedAndNewestWins` 改为调用确定性 helper，移除原 `time.Sleep(100ms)`；移除了不再使用的 `sync` import |

收尾修订（仅测试/文档）：
- `engine/snapshot_stage236c_test.go`：增强 `TestStage236C4BParentDirSyncFailureReportsNewSnapshot`，增加续写 WAL 与三态恢复验证。
- `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/test-plans/STAGE2-3_TEST_PLAN_PHASE2_3_6_C_SNAPSHOT_RECOVERY_V1.md`：修订 C8-d 两类错误分类验收口径（结构错误 `ErrSnapshotInvalidPayload` / 不变量错误 `ErrSnapshotInvalidState`，两类均 fail-fast）。
- `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_6_C_SNAPSHOT_CRASH_RECOVERY_V1.md`：同步 C4-b、C8-d、C9/C10 实际执行与未覆盖口径。

未修改的生产/配置/依赖项：`engine/snapshot.go`、`engine/engine.go`、`engine/persistence.go`、`engine/execution.go`、`wal/` 生产代码、`domain/` 生产代码、HTTP API、Snapshot/WAL 格式、配置、依赖均未修改；C 阶段测试与文档之外未修改其他文件。

## 3. 每项测试对应的计划编号

| 计划编号 | 测试函数 | 状态 |
|---|---|---|
| C1-a / C1-b | `TestStage236C1SnapshotBeforeSaveRealCrash`（`old_snapshot_exists` / `no_snapshot`） | PASS |
| C2-a / C2-b / C2-c | `TestStage236C2SnapshotTempPartialRealCrash`（`header_partial_old_snapshot` / `payload_partial_old_snapshot` / `no_snapshot_temp_ignored_and_full_replay`） | PASS |
| C3-a | `TestStage236C3FsyncBeforeRenameRealCrash` | PASS |
| C3-c | 既有 `TestSnapshotSaveFailureAtomicityAndCleanup`（write/short write/fsync/close/rename/父目录 fsync 错误及临时清理） | PASS |
| C4-a | `TestStage236C4RenameBeforeDirSyncRealCrash` | PASS |
| C4-b | `TestStage236C4BParentDirSyncFailureReportsNewSnapshot`（含续写及三态子测试 `new_snapshot_at_S_with_wal_tail` / `old_snapshot_at_S0_with_wal_tail` / `missing_snapshot_full_wal_replay`）；既有 `TestSnapshotSaveFailureAtomicityAndCleanup/parent_dir_sync_failure` | PASS（收尾增强实际执行通过） |
| C4-c | `TestStage236C4CThreeDiskObservationStatesRestore`（new/old/missing+temp） | PASS |
| C5-a | `TestStage236C5ASemanticUnreplayableOldBatchNotApplied` | PASS |
| C5-b | `TestStage236C5BSnapshotTailCommittedSIGKILL` | PASS |
| C6-a | `TestStage236C6SnapshotWALBoundaries/lag_S_lt_N_full_state_and_idempotency` | PASS |
| C6-b | `TestStage236C6SnapshotWALBoundaries/equal_S_eq_N_with_semantic_mutation` | PASS |
| C6-c | `TestStage236C6SnapshotWALBoundaries/ahead_S_gt_N`；既有 `TestSnapshotWALBoundaryFailures/snapshot_wal_sequence_ahead_of_wal` | PASS |
| C6-d | `TestStage236C6SnapshotWALBoundaries/gap_after_snapshot`；既有 `TestSnapshotWALBoundaryFailures/wal_sequence_gap_after_snapshot` | PASS |
| C6-e | `TestStage236C6SnapshotWALBoundaries/replay_apply_failure_after_snapshot`；既有 `TestSnapshotWALBoundaryFailures/replay_apply_failure_after_snapshot` | PASS |
| C7-a | `TestStage236C7ACompleteMultiMarketStateRestores` | PASS |
| C7-b | `TestStage236C7BCompleteStateAcrossSnapshotCrashBoundaries`（temp_payload_partial / before_rename / after_rename_before_dir_sync） | PASS |
| C8-a | `TestStage236C8SnapshotCorruptionAndTempBoundaries/C8-a_CRC_error`；既有 `TestSnapshotFileValidationErrors` | PASS |
| C8-b | `.../C8-b_truncation_and_length`（4 个子例） | PASS |
| C8-c | `.../C8-c_version_and_schema`（4 个子例） | PASS |
| C8-d | `.../C8-d_invariant_and_structural_mutations`（7 个子例；5 个不变量变异期望 `ErrSnapshotInvalidState`，2 个结构/实体引用错误期望 `ErrSnapshotInvalidPayload`，已与修订后的计划口径一致） | PASS |
| C8-e | `.../C8-e_temp_residue_ignored_and_not_promoted`（3 个子例） | PASS |
| C8-f | `.../C8-f_explicit_remove_corrupt_then_full_replay`；既有 `TestSnapshotCorruptionRecoveryPolicyAndFullReplayFallback` | PASS |
| C9-1 | `TestStage236CC9CloseDuringBlockedSaveSnapshot` | PASS（正常清理流程实际执行通过） |
| C9-2 | `TestStage236CC9SaveSnapshotAfterCloseReturnsClosed`（no_snapshot / old_snapshot） | PASS（正常清理流程实际执行通过） |
| C9-3 | `TestStage236CC9ConcurrentSaveAndCloseRace` | PASS（正常清理流程实际执行通过） |
| C9-4 | `TestStage236CC9SaveSnapshotDoesNotBlockCommands` | PASS（正常清理流程实际执行通过） |
| C9-5 | `TestStage236CC9MultipleConcurrentSavesAndCommands`；既有 `TestConcurrentSaveSnapshotSerializedAndNewestWins` 确定性版本 | PASS（正常清理流程实际执行通过） |
| C9 worker panic 分支 | 无实际触发测试（仅实现 `stage236CC9Worker.start` defer recover 与 cleanup 结果检查） | NOT COVERED |
| C9 cleanup 二次超时分支 | 无实际触发测试（仅实现 worker 5s 未返回时报告 FAIL、保留目录/Engine、不标 PASS） | UNKNOWN / NOT COVERED |
| C10-a | 上述 C1/C2/C3/C4/C5-b/C7-b 真实 SIGKILL 测试；既有 B4/B5/B6 崩溃恢复测试继续通过 | PASS（真实 SIGKILL 正常路径） |
| C10-b readiness 前退出 | `TestStage236C10HelperEarlyExitCleanupNoHang`（子测试 `TestStage236C10HelperFailureChildProcess`） | PASS（实际执行：15s 内非零退出、输出 `before readiness`、无挂起、WAL 锁释放、无 temp） |
| C10-b readiness timeout 分支 | 无实际触发测试（`runCrashHelper` 10s readiness 超时与 hold pipe 超时未触发） | UNKNOWN / NOT COVERED |

## 4. 故障注入位置及实际验证结果

| 编号 | 实际注入位置 | 实际验证结果 |
|---|---|---|
| C1 | crash helper 子进程 `OpenEngine` 成功、`SaveSnapshot()` 调用前阻塞，父进程收到 readiness 后 SIGKILL | 旧 Snapshot@2 字节/游标不变、无临时文件、WAL 1..3 字节不变；重启=独立 WAL 参考@3；无 Snapshot 变体重启=全量 WAL 参考@3 且不创建 Snapshot |
| C2-a | `snapshot_temp_partial_header`：`hooks.writeFile` 仅写 `<16B`（8B 帧头前缀）后阻塞，SIGKILL | 正式旧 Snapshot@2 不变；临时文件 <16B 且不可被 `loadSnapshot` 接受；WAL 不变；重启旧@2 + Replay WAL3=独立参考@3；临时文件被忽略不自动清理 |
| C2-b | `snapshot_temp_partial_payload`：写完整 16B 头+半 Payload 后阻塞，SIGKILL | 正式旧@2 不变；临时文件 >16B 且 <完整记录长度、`loadSnapshot` 拒绝；重启恢复@3；随后新 `SaveSnapshot` 成功生成正式@3 且其自身临时文件被 rename 消耗，旧崩溃临时残留保留（现有不自动清理策略） |
| C2-c | 同上无正式 Snapshot fixture，SIGKILL | 正式 Snapshot 仍不存在；临时残留被忽略；空状态全量 Replay WAL1..3=独立参考@3；不创建正式 Snapshot |
| C3-a | 现有 crash point `snapshot_before_rename`（覆盖 `snapshotHooks.rename`）：write/fsync/close 完成后、真实 rename 前阻塞，SIGKILL | 正式旧 Snapshot@2 不变；完整临时文件存在、可被 `loadSnapshot` 解析为@3 且状态=独立参考@3，但正式路径未替换；重启加载旧@2+Replay3=独立参考@3，完整 temp 被忽略 |
| C3-c | 现有 `snapshotHooks` 错误注入：createTemp/write/short write/fsync/close/rename/父目录 fsync | 现有测试断言 `errors.Is` 注入错误、旧 Snapshot 保持（除 rename 后目录失败）、无临时文件（close_failure 钩子先实际 close）、Engine 未 fail-stop；本次复跑通过 |
| C4-a | 现有 crash point `snapshot_after_rename_before_dir_sync`（覆盖 `snapshotHooks.syncDir`）：rename 成功后、真实父目录 fsync 前阻塞，SIGKILL | 同机 VFS 下正式 Snapshot 已是完整新@3（`loadSnapshot` 成功、状态=独立参考@3），旧字节已不可见；无临时文件；WAL 不变；重启加载新@3=独立参考@3 |
| C4-b | `hooks.syncDir` 在 rename 后返回注入错误（状态@3=S；旧 Snapshot@2=S0）；`SaveSnapshot` 返回错误后继续提交 WAL 命令 4..7 至 N=7 | `SaveSnapshot` 返回注入错误；正式 Snapshot 已为新@3 完整文件，旧@2 被替换不可回滚；无临时文件；Engine 未 fail-stop；续写命令 4..7 全部成功（OrderID/WALSequence/CommandSequence=4..7，含 Trade2、FIFO bid [3,6]、部分成交后撤单 order1、幂等索引 6 项）；WAL 1..7 字节/序号连续；三态恢复（新@3+WAL tail 4..7、旧@2+WAL tail 3..7、缺失+全量 Replay 1..7）均真实 `OpenEngineWithMarketSpecs` 重启并与独立 WAL 参考@7 做 `checkStateGraph`/`checkStateEqual`/`checkNoRematch` 完整比较通过；显式验证订单/Trade/订单簿 FIFO/幂等/游标；正式 Snapshot 未被后续 WAL 命令修改 |
| C4-c | 确定性磁盘构造：新@3 / 旧@2 / 缺失（缺失目录含不可用临时文件） | 三态 `OpenEngine` 均成功；恢复状态全部=独立 WAL 参考@3；缺失态不加载/不 promote 临时文件、不创建正式 Snapshot；临时文件保持原样；`checkStateGraph`/`checkStateEqual`/`checkNoRematch` 通过 |
| C5-a | 真实 WAL 1..3+Snapshot@3+WAL4..7；将 seq=1 top-level `commandSequence` `"1"` 等长替换为 `"9"` 并重算 CRC32；先用导出 WAL `Open/ReadAll/Scan/ReadFrom` 验证结构，再对 `prefixState@3` 深拷贝和空 State 调用 `ApplyBatch` | 变异 WAL 通过导出 WAL API 全量结构校验并解码出 `CommandSequence=9`；错误 Apply 两处均返回 `errors.Is(err, domain.ErrInvalidSequence)`；重启成功，只 Apply WAL4..7 一次，最终状态=变异前独立参考@7；Snapshot@3 字节不变；无临时文件 |
| C5-b | 预置 Snapshot@3（ETH/BTC 多市场）+ 4 条后续提交（限价/成交/撤单）完成后的 `after_committed_commands` 阻塞，SIGKILL | 正式 Snapshot@3 字节不变；WAL 1..7 完整且序号连续；重启加载 Snapshot@3 + Replay4..7=独立参考@7；全部状态/游标/幂等一致、无重撮合 |
| C6 | 真实 WAL 与 Snapshot 边界构造：lag S=2<N=5；equal S=N=3（旧批次语义变异）；ahead S=3>N=2；WAL 1,2,4 断号；Snapshot@2 后 seq3 `commandSequence` 3→9 语义失败 | lag：Snapshot@2 与独立 prefix@2 一致、`ReadFrom(3)`=[3,4,5]、重启=独立参考@5、幂等重试/冲突不新增 WAL；equal：Snapshot@3 不 Replay 变异旧批次、重启=独立参考@3、下一条命令游标 N+1、幂等重放不变；ahead：拒绝 `ErrSnapshotWALSequenceAhead`、nil Engine、文件不变、锁释放；gap：拒绝 `wal.ErrSequenceGap`、文件不变、锁释放；语义失败：拒绝 `ErrInternalState`+`domain.ErrInvalidSequence`、nil Engine、文件不变、锁释放 |
| C7-a | 真实多市场 WAL 20 条命令（2 条重试/冲突不写 WAL）形成 18 个 WAL 批次，Snapshot@10 + Replay11..18 | 18 个批次 WAL/Command 序号 1..18 连续；Snapshot@10=独立 prefix@10；重启=独立参考@18；6 笔 Trade、多档成交、FIFO（ETH 9000 档仅剩 order6；BTC 110000 档先后 [12,13]）、部分成交后撤单（order5 Filled7/Canceled13）、多市场订单簿与幂等原始响应/冲突全部通过 `checkStateGraph`/`checkStateEqual`/`checkNoRematch`；重试/冲突后 WAL 字节不变 |
| C7-b | 完整多市场状态 WAL1..18 + Snapshot@10，在 `snapshot_temp_partial_payload`/`snapshot_before_rename`/`snapshot_after_rename_before_dir_sync` 三个 crash point 对重新保存@18 触发真实 SIGKILL | temp partial/before_rename：正式旧@10 不变、残留临时文件；after_rename：正式新@18 完整、无 temp；三点重启全部=独立参考@18，订单/Trade/游标/幂等完整，无重撮合；WAL 字节不变 |
| C8 | 文件字节变异/重建 payload+CRC；临时残留组合；显式移除损坏文件 | CRC/截断/长度/版本/Schema/结构损坏/不变量损坏均启动失败、nil Engine、文件不变、锁释放；结构解码/实体引用错误返回 `ErrSnapshotInvalidPayload`，解码后状态不变量错误返回 `ErrSnapshotInvalidState`（与修订后计划口径一致）；损坏正式+有效 temp 不采用 temp；无正式+temp 忽略 temp 全量 Replay；合法正式+temp 用正式+尾部 Replay；显式移除损坏正式后全量 Replay=独立参考@3 且不自动重建 |
| C9-1 | 持久化 `OpenEngine(realPath)`；写 gate 阻塞 SaveSnapshot；随后 CloseWithError；释放 gate 后 Save 完成 | Close 先返回且 WAL 锁已释放，旧基线@1 释放前完整；释放后 Save 返回 nil，正式 Snapshot 必为新@2（不再回退旧@1）；重启=独立参考@2；无 temp；`cleanupAll` 单一清理、`sync.Once`、有界等待检查结果 |
| C9-2 | CloseWithError 完成后再调用 SaveSnapshot（无/有旧 Snapshot） | 返回 `ErrEngineClosed`；WAL/旧 Snapshot 字节不变；无新 Snapshot/无 temp；重启从旧 Snapshot+WAL 或全量 WAL 恢复=独立参考 |
| C9-3 | barrier 同时释放 SaveSnapshot 与 CloseWithError（持久化 Engine、无文件 I/O 错误） | Close 返回 nil；Save 返回 `{nil, ErrEngineClosed}` 之一；若 nil 正式 Snapshot@2 完整无 temp，若拒绝正式 Snapshot 不存在；重启均=独立参考@2；无死锁、无数据竞争 |
| C9-4 | write gate 阻塞 SaveSnapshot；期间单 goroutine 按确定顺序提交 4 条顺序无关命令，全部完成后释放 gate | 命令未被保存阻塞全部成功；Snapshot@2=独立 prefix@2；WAL 1..6 完整；重启=独立参考@6；无 temp；无固定 sleep |
| C9-5 | 第一次 SaveSnapshot 在 writeFile gate 阻塞（捕获@S0=1）；启动其余 2 个 SaveSnapshot 排队并在期间单 goroutine 完成 4 条命令；随后按 `writeEntered_i`/`release_i` 逐次确定性释放 | 3 次 Save 均返回 nil；`maxActive==1`；捕获序列 `[1,5,5]` 单调非递减且每次捕获状态=对应 WAL 前缀独立参考；最终正式 Snapshot=最后一次捕获@5=独立参考@5；无 temp；重启=独立参考@5；无旧覆盖新 |
| C10-a | 复用全部真实 SIGKILL 测试点：`snapshot_before_save`、`snapshot_temp_partial_header`、`snapshot_temp_partial_payload`、`snapshot_before_rename`、`snapshot_after_rename_before_dir_sync`、`after_committed_commands` | 父进程均验证 `WaitStatus.Signaled()==true && Signal()==SIGKILL`；父进程检查真实磁盘字节/临时文件并通过真实 `OpenEngine` 重启恢复；全部=独立参考状态且无重撮合 |
| C10-b | `runCrashHelper` 正常 SIGKILL 路径（全部 crash 测试）+ 子进程在 readiness 前退出（无效 trigger）失败路径 | 正常路径子进程回收、锁释放、临时目录由测试清理；readiness 前退出路径子测试在 15s 内返回非零退出、输出包含 `before readiness`、父进程无挂起、WAL 锁释放、无 Snapshot temp；无残留测试进程；**readiness 10s 超时与 hold pipe 超时分支未实际触发，UNKNOWN / NOT COVERED** |

## 5. 专项测试命令与结果

执行环境：`Linux 5.4.241-1-tlinux4-0017.12 x86_64`，`GOOS=linux GOARCH=amd64`。

```text
$ go test -count=1 ./engine/...
ok  	github.com/cloakscn/crypto-exchange/engine	2.199s

$ go test -race -count=1 ./engine/...
ok  	github.com/cloakscn/crypto-exchange/engine	4.306s
```

收尾验证同时覆盖 C4-b 新增子测试：`TestStage236C4BParentDirSyncFailureReportsNewSnapshot` 的 `new_snapshot_at_S_with_wal_tail`、`old_snapshot_at_S0_with_wal_tail`、`missing_snapshot_full_wal_replay` 均实际执行通过（专项 `go test -count=1 ./engine -run TestStage236C4B -v`：PASS，耗时 0.04s）。

说明：非 Unix 平台仅编译并显式 Skip（`TestCrashHelperUnsupportedPlatform`、`TestStage236CCrashHelperUnsupportedPlatform`），未将非 Unix 平台标记为已执行 SIGKILL 测试；本收尾轮未重新执行 Windows 交叉编译，既有审计记录为仅编译成功。

## 6. 全量测试命令与结果

```text
$ go test -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	0.403s
ok  	github.com/cloakscn/crypto-exchange/domain	0.006s
ok  	github.com/cloakscn/crypto-exchange/engine	2.105s
ok  	github.com/cloakscn/crypto-exchange/orderbook	10.031s
ok  	github.com/cloakscn/crypto-exchange/wal	0.244s

$ go test -race -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	1.446s
ok  	github.com/cloakscn/crypto-exchange/domain	1.032s
ok  	github.com/cloakscn/crypto-exchange/engine	4.289s
ok  	github.com/cloakscn/crypto-exchange/orderbook	11.054s
ok  	github.com/cloakscn/crypto-exchange/wal	2.360s

$ go vet ./...
（无输出，退出码 0）
```

说明：以上为 Stage 2.3.6-C 收尾修订完成后的实际执行结果（`go test -count=1` 与 `go test -race -count=1` 均不带缓存执行），全部通过。

## 7. PASS / FAIL / UNKNOWN / NOT COVERED 汇总表

| 范围 | PASS | FAIL | UNKNOWN / NOT COVERED |
|---|---|---|---|
| C1 Snapshot 保存前崩溃 | C1-a、C1-b | 无 | 真实断电/硬件缓存丢失 |
| C2 临时文件部分写崩溃 | C2-a、C2-b、C2-c | 无 | 真实断电/内核中断窗口 |
| C3 fsync 后 rename 前 | C3-a、C3-c | 无 | fsync 后 close 前独立窗口（按计划不冒充覆盖）；真实断电 |
| C4 rename/目录 fsync | C4-a、C4-b（含续写 WAL 与三态恢复）、C4-c | 无 | OS/内核崩溃、真实断电、目录项持久性、硬件写缓存丢失 |
| C5 Snapshot+WAL 语义/崩溃 | C5-a、C5-b | 无 | 真实断电/硬件写缓存丢失 |
| C6 Snapshot/WAL 边界 | C6-a~e | 无 | 真实磁盘损坏底层原因/真实断电 |
| C7 完整交易状态恢复 | C7-a、C7-b | 无 | 真实断电/多市场规格之外组合 |
| C8 Snapshot 损坏与临时文件 | C8-a~f（两类 sentinel 与修订后计划一致） | 无 | 真实磁盘位腐/断电；`remove` 返回错误、`closeFile` 错误且 fd 未关闭、`hooks.remove == nil`、真实 EIO/ENOSPC 未注入验证 |
| C9 正常 cleanup 流程 | C9-1~C9-5 + 既有并发测试确定性版（正常 `cleanupAll` 实际执行并通过） | 无 | worker panic 分支未实际触发：NOT COVERED；`cleanupAll` 二次超时分支未实际触发：UNKNOWN / NOT COVERED；真实慢盘/断电未模拟 |
| C10 崩溃基础设施 | C10-a（真实 SIGKILL）；C10-b 正常清理 + readiness 前退出失败路径（实际执行） | 无 | C10-b readiness 10s 超时与 hold pipe 超时分支未实际触发：UNKNOWN / NOT COVERED；OS/内核崩溃/真实断电未模拟 |

## 8. 发现的生产代码问题及是否暂停

**未发现生产代码缺陷，未暂停。**

- `engine/snapshot.go` 的原子保存顺序、错误清理、rename 后目录 fsync 失败返回新文件、启动 fail-fast、WAL 锁释放行为均符合测试计划预期；已执行测试均通过，未实际触发的 C9 worker panic/二次超时分支与 C10 超时分支按 §7/§9 标为 NOT COVERED / UNKNOWN。
- 生产代码未作任何修改。

### 测试计划与源码实际行为的说明（非生产缺陷）

- C8-d 两类错误分类已与修订后的测试计划统一：Snapshot **结构解码或实体引用结构错误**（重复 OrderID/重复实体、订单簿引用缺失订单、重复价格档位、重复幂等键等）返回 `errors.Is(err, ErrSnapshotInvalidPayload)`；**解码成功但状态不变量不成立**（NextOrderID/Limit.TotalVolume/FilledSize-Trade/FIFO/幂等序列等）返回 `errors.Is(err, ErrSnapshotInvalidState)`。两类均必须启动 fail-fast、nil Engine、正式 Snapshot/WAL 文件字节不被修改；不修改生产代码以统一单一 sentinel。

## 9. 未解决问题和风险

1. **OS/内核崩溃、真实断电、硬件写缓存丢失、目录项持久性**：仍为 UNKNOWN / NOT COVERED；C4-a/C4-c/C10 的 SIGKILL 仅模拟进程强制终止，不能证明上述故障模型。
2. **Snapshot 临时文件错误清理边界**：默认 `closeFile`/`remove` 成功时临时文件清理已由现有错误注入测试及 C3-c 覆盖；`remove` 返回错误、`closeFile` 返回错误且 fd 未关闭、`hooks.remove == nil`、真实 EIO/ENOSPC 下可能残留临时文件，未新增故障注入验证，标 UNKNOWN / NOT COVERED（遵循计划 F1，不假设生产会自动清理）。
3. **C9 清理器 worker panic 分支**：`cleanupAll`/worker 已实现 `defer recover()`、panic 结果记录与 cleanup `t.Errorf` 上报，但现有测试未主动触发 worker panic；该分支标 **NOT COVERED**，不将代码存在视为测试通过。
4. **C9 清理器二次超时/worker 长期阻塞**：`cleanupAll` 已实现单一清理、LIFO 防护、`sync.Once`、有界等待、超时保护活跃 worker 目录、保留 Engine/目录不删除、错误收集（`t.Errorf`，不中途 `t.Fatal`）；但正常测试未主动构造 worker 超过 5s 未返回的场景，该分支标 **UNKNOWN / NOT COVERED**（非正常 C9 失败）。正常 cleanup 流程已实际执行并通过。
5. **C10-b 超时分支**：正常 SIGKILL 清理与子进程 readiness 前退出失败路径已实际测试通过；helper 10s readiness 超时分支与 hold pipe/系统级超时分支未主动触发，标 **UNKNOWN / NOT COVERED**。
6. **非 Unix 平台**：Windows 仅完成 engine 测试包交叉编译验证，未运行；SIGKILL/WAL flock 依赖 Unix，非支持平台显式 Skip，不宣称已执行。
7. **阶段 D 范围**：HTTP 响应前崩溃、完整 HTTP 幂等重试端到端等仍留待阶段 D，未覆盖。

## 10. Git 分支及完整工作区状态

- 分支：`dev`
- 分支状态：`## dev...origin/dev [ahead 2]`
- 最近提交：`ff96fd3 fix: stop market matching after taker is filled`

```text
## dev...origin/dev [ahead 2]
 M CHANGELOG.md
 M engine/engine.go
 M main.go
?? AGENT.md
?? docs/
?? domain/
?? engine/crash_helper_other_test.go
?? engine/crash_helper_stage236c_unix_test.go
?? engine/crash_helper_unix_test.go
?? engine/execution.go
?? engine/execution_test.go
?? engine/persistence.go
?? engine/persistence_test.go
?? engine/snapshot.go
?? engine/snapshot_stage236c_c9_test.go
?? engine/snapshot_stage236c_matrix_test.go
?? engine/snapshot_stage236c_test.go
?? engine/snapshot_test.go
?? engine/stage2_3_2_test.go
?? engine/state_assert_test.go
?? main_stage2_3_2_test.go
?? server.go
?? server_test.go
?? wal/
```
> [迁移注记 2026-12-24] 以上为迁移前真实命令输出原文，保留旧 `docs/` 路径；旧→新路径映射见 `.project-execution/stages/2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` §3.2 与 `DM-06`。

说明：已跟踪文件 `CHANGELOG.md`、`engine/engine.go`、`main.go` 的 `M` 为阶段 2.3.2—2.3.5 既有基线改动，本次 C 阶段未修改它们；`docs/`、`engine/`、`wal/`、`domain/` 等未跟踪目录/文件亦为既有基线，本次在其下新增/修改的 C 阶段测试与报告已在 §2 列明。未执行 `git add`。

## 11. 本次是否修改生产代码及原因

**否，生产代码零修改。** 原因：所有 C 阶段测试均通过测试 helper、测试 hook、文件状态构造和现有公开/包内接口实现，无需变更生产逻辑、WAL/Snapshot 格式或 HTTP API。

## 12. 是否提交、推送或部署

**均未执行。** 未运行 C 阶段以外的额外部署操作，未提交、未推送、未部署；等待独立架构审查。


---

## 文档整理后的阶段定位

C 阶段结果必须按报告中的实际执行表区分 PASS、FAIL、UNKNOWN、NOT COVERED。目录 fsync 失败后继续提交 WAL 的行为及恢复参考状态按对应 C4-b 证据理解；不得把测试 helper 存在等同于真实断电验证。

**证据边界：**本节仅为跨文档导航，不增加新的测试结果，不改变原报告记录的 Commit、测试命令、执行环境或历史 Git 状态。计划定义预期，只有实施报告记录实际执行结果。
