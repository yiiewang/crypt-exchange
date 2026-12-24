# STAGE3-6_IMPLEMENTATION_REPORT_SNAPSHOT_LIFECYCLE_V1.md — Stage 3.6 P3 Snapshot 生命周期与 Close 语义实施报告

> **文档性质：IMPLEMENTATION REPORT（P3 实施报告 / Manifest `P3-D2`）**
>
> - **Task ID / Revision**：`PE-S36-INT-P3` / `Rev 1`。
> - **设计输入（权威）**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（`PE-S36-INT-002` Rev 1，独立审查 `N-D2-V2` PASS），重点 §3.4 P3、§3.5A/B/C、§7.1～§7.6、§8.1、§9.1/§9.3/§9.4、§10、§11。
> - **审查输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V2.md`（PASS；含 `INT2-DR-MINOR-02` 关于 `DEC-03` 授权范围说明）。
> - **规格输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（§6.1～§6.3、§7、§8）、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`（§11 Snapshot）。
> - **决策/授权依据**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P3_AUTHORIZATION_V1.md`（`DR-STAGE3-6-P3-2026-12-23`，`AUTHORIZATION_GRANTED`）；已批准 `DEC-03`（目录 fsync sentinel + 包内注入点）、`DEC-06`（fail-stop 后 `SaveSnapshot` 策略）及 `DEC-01`/`DEC-05` 等；Manifest §11 `PE-S36-INT-P3` Rev 1。
> - **实施日期**：2026-12-23。
> - **Git 基线**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区（保留既有 WIP/整改/P1/P2/P4 成果）。本轮未执行任何 Git Commit/Push/Reset/Checkout/Stash/Clean 操作。
> - **环境**：`go version go1.24.13 linux/amd64`；`Linux 5.4.241-1-tlinux4-0017.12 x86_64`。
> - **诚实性声明**：本报告所列命令与结果均为本轮实际执行输出；P5/P6、FZ-01～FZ-11 最终逐项验收、真实断电/硬件缓存丢失等未覆盖项按 `NOT COVERED`/`UNKNOWN` 标注；本文件不构成验收、Commit 或 Push。
> - **范围声明（`DEC-03` 可选 precheck）**：按 V2 §3.5A/§7.3 与 `INT2-DR-MINOR-02` 的说明，本轮在 `LoadSnapshotFile` 增加了 `os.Stat` 大小前置检查（保持既有 `ErrSnapshotTooLarge`/64MiB 上限与配置 fail-closed 先后顺序），并已在测试报告与本报告中明确登记；未改变 CXS3 DTO、严格解码/校验语义、旧 `CXSN` 拒绝行为与既有失败分类。

---

## 1. 交付摘要

按 V2 P3 范围实现 Snapshot 生命周期与 Close 语义，并保持 P2/P4 既有功能与测试不回退：

- **Engine 生命周期锁**：以 `lifecycleMu sync.Mutex` + 原子 `closing atomic.Bool` 取代 P2 的 `snapshotMu`；`SaveSnapshot` 采用双重 `closing` 检查（加锁前后各一次）、持锁后捕获当前 published `*ledger.StateStore` 原子指针作为线性化点、空状态确定性拒绝、经 `saveSnapshotFn` 持久化（默认 `ledger.SaveSnapshotFile`；nil 返回 `ErrInternalState`）。
- **Close 语义**：`CloseWithError` 在 `closeOnce`/`mu` 下先设置 `closed=true`、`closing=true` 并关闭 `stop`；等待单写者循环排空已入队命令后退出（`<-done`）；随后获取/释放 `lifecycleMu` 等待进行中的 Snapshot 保存完整结束；最后才关闭 WAL 与执行 `cleanup`，错误汇总到 `closeErr`；`CloseWithError` 幂等。`run()` 不再提前关闭 WAL/cleanup，仅负责排空退出、panic 防御 recover 与关闭 `done`。
- **入队/关闭后行为**：`Enqueue` 在 `mu.RLock` 下同时检查 `closed` 与 `closing`，关闭开始后的新写命令/查询返回 `ErrEngineClosed`；已入队命令按既有 drain 语义完成；关后 `SaveSnapshot` 返回 `ErrEngineClosed` 且不创建文件。
- **ledger DEC-03**：新增导出 sentinel `ErrSnapshotDirSyncUncertain`；`SaveSnapshotFile` rename 后目录 open/sync/close 失败包装返回该 sentinel（保留底层 OS 错误链），不删除已 rename 文件、不报成功；新增包内文件阶段故障注入 vars（`snapshotCreateTemp`/`snapshotWrite`/`snapshotSyncFile`/`snapshotCloseFile`/`snapshotRename`/`snapshotOpenDir`/`snapshotSyncDir`/`snapshotCloseDir`/`snapshotRemove`，默认真实实现）；rename 前失败坚持清理临时文件并保留旧 Snapshot。
- **可选 `os.Stat` 预检查**：`LoadSnapshotFile` 保持配置 fail-closed 校验在最前，随后先 `os.Stat` 检查 `MaxSnapshotFileSize` 再读取，保留读取后长度复核与既有错误语义。
- **测试**：保留 P2/P4 既有有效测试；补充 Engine 侧 `saveSnapshotFn` 阻塞/失败注入、Close 等待/排队 Save/多 Save 线性化/并发命令/关闭排空/错误聚合/锁释放、DEC-06 fail-stop 后快照恢复交互，以及 ledger 包内文件阶段故障注入与目录 fsync sentinel 测试；全量测试、race、vet、`git diff --check`、覆盖率与定向测试实际通过。

---

## 2. 文件变更清单与白名单核对

### 2.1 本轮实际改动（生产代码）

| 文件 | 动作 | 内容摘要 |
|---|---|---|
| `engine/engine.go` | 修改（仅 P3 生命周期/Close 相关） | 移除 `snapshotMu`；新增 `lifecycleMu sync.Mutex`、`closing atomic.Bool`；`run()` defer 改为 panic 防御 recover + `close(e.done)`，不再关闭 WAL/cleanup；`Enqueue` 增加 `closing` 检查；`CloseWithError` 实现 `closed/closing/stop` → `<-done` → `lifecycleMu` 等待 → 关闭 WAL/cleanup → `closeErr` 聚合顺序 |
| `engine/snapshot.go` | 修改 | `SaveSnapshot` 实现双重 `closing` 检查、`lifecycleMu` 串行化、持锁捕获 published Candidate、空状态确定性拒绝（`ErrSnapshotEmptyState` + `ledger.ErrSnapshotInvalidState` 双可判定包装）、nil `saveSnapshotFn` 返回 `ErrInternalState`、错误链包装 |
| `ledger/snapshot.go` | 修改（仅 DEC-03 批准改动 + 可选 `os.Stat` 预检查） | 新增 `ErrSnapshotDirSyncUncertain`；新增包内文件阶段故障注入 vars（含目录 open/sync/close 与 remove）；`SaveSnapshotFile` 接入注入点、rename 后目录失败返回 sentinel 且不删除已 rename 文件；`LoadSnapshotFile` 增加 `os.Stat` 大小预检查并保留读取后复核；未改动 CXS3 DTO/严格校验/旧 `CXSN` 拒绝/既有错误 sentinel 语义 |

### 2.2 本轮实际改动（测试与报告）

| 文件 | 动作 | 说明 |
|---|---|---|
| `engine/snapshot_test.go` | 修改（追加 P3 测试，保留原 P2 测试） | 新增 `TestStage36SnapshotSaveCloseLinearization`、`TestStage36SnapshotCloseWaitsInProgressSave`、`TestStage36SnapshotQueuedSaveAfterCloseReturnsClosed`、`TestStage36SnapshotConcurrentSavesNewestWins`、`TestStage36SnapshotDoesNotBlockCommands`、`TestStage36SnapshotDirSyncUncertainPropagatesAndDoesNotFailStop`、`TestStage36SnapshotCloseQueuedCommandsThenWAL`、`TestStage36SnapshotCloseIdempotentErrorAggregationAndLockRelease`；新增测试包装 `snapshotProbeWAL`/`openSnapshotProbeEngine`（`engine/snapshot_test.go` 内，用于观察 WAL close 顺序与 cleanup 调用） |
| `engine/recovery_test.go` | 修改（仅追加 P3 快照/恢复交互测试） | 新增 `TestStage36SnapshotAfterFailStopRecoversViaWALIncremental`（DEC-06：fail-stop 后保存已发布状态，重启 Snapshot+Incremental 补齐已写 WAL 记录） |
| `ledger/snapshot_test.go` | 修改（追加 P3 测试） | 新增 `TestStage36SnapshotFaultInjection`（create/write/syncFile/closeFile/rename/remove + dir open/sync/close + sync/close 聚合）与 `TestStage36LoadSnapshotStatSizePrecheck`；保留既有 CXS3 往返/拒绝/配置 fail-closed/旧格式分类测试 |
| `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_SNAPSHOT_LIFECYCLE_V1.md` | 新增 | 本实施报告（P3-D2） |
| `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_SNAPSHOT_LIFECYCLE_V1.md` | 新增 | P3 测试报告（P3-D3） |

### 2.3 白名单与禁止项核对

- 本轮实际写入仅限 P3 白名单：生产 `engine/engine.go`、`engine/snapshot.go`、`ledger/snapshot.go`；测试 `engine/snapshot_test.go`、`engine/recovery_test.go`、`ledger/snapshot_test.go`；报告 2 份。
- 未修改：`main.go`、`server.go`、`engine/execution.go`、`engine/persistence.go`、`engine/management.go`、`engine/recovery.go`（生产）、`wal/*`、`domain/*`、`matching/*`、`ledger` 其他文件、P1/P2/P4 既有生产文件、既有 docs、V1/V2/Manifest/决策/审查报告、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/`、`engine/execution_test.go`、`engine/engine_test.go`、`engine/persistence_test.go`、`engine/crash_helper_*_test.go` 等。
- 未新增 `*_extra_test.go`；P3 测试均落在已授权 `a.go → a_test.go` 对应文件。
- 未删除/弱化 P2/P4 既有有效测试；旧 `snapshot_stage236c_c9_test.go` 的「Close must not wait for SaveSnapshot」断言在 P2 已退役删除，本轮未恢复。
- 未修复 P2/P4 的 6 项非阻塞 MINOR；未触碰 P5/P6 范围。
- 未执行任何 Git 写操作（Commit/Push/Reset/Checkout/Stash/Clean）；工作区其他既有 `M/D/??` 均为任务前 WIP，保持原状。

---

## 3. 实现对照（V2 §3.4 P3 / §7.3 / §7.4 / §7.6 / §8 / §10）

### 3.1 锁层级与无反转（V2 §7.4）

- `lifecycleMu` 为内层锁；`SaveSnapshot` 持锁期间只读取 `e.closing`（原子）、`e.state.Load()`（原子指针）与 `e.saveSnapshotFn`，然后调用持久化函数（默认 `ledger.SaveSnapshotFile` 仅文件 I/O），**不获取** `e.mu`、`failMu`、命令队列/channel 发送锁、WAL 锁或单写者循环。
- 单写者循环 `run()/execute()` 从不获取 `lifecycleMu`；写入/查询提交在 `saveSnapshotFn` 阻塞期间可继续（测试验证）。
- `CloseWithError` 不在持 `e.mu` 时等待 `done` 或 `lifecycleMu`；先释放 `mu`，再等待 `done`，最后获取并立即释放 `lifecycleMu`，然后关闭 WAL/cleanup。

### 3.2 `SaveSnapshot` 状态机（V2 §7.4 步骤 1～7）

1. 入口 `if e.closing.Load() { return ErrEngineClosed }`；
2. 获取 `lifecycleMu`；获取后再次 `if e.closing.Load() { return ErrEngineClosed }`（覆盖在锁等待期间 Close 已开始，不创建任何文件）；
3. 读取 published Candidate `state := e.state.Load()`；若 `state == nil` 或 `state.Cursors.LastAppliedWALSequence < 1` 返回 `fmt.Errorf("%w: %w", ErrSnapshotEmptyState, ledger.ErrSnapshotInvalidState)`（`errors.Is` 可判定双 sentinel），不创建文件、不改旧 Snapshot；
4. 线性化点即该原子指针；`SaveSnapshotFile` 编码时 `SnapshotWALSequence = state.Cursors.LastAppliedWALSequence`，不会读取更新的 WAL 序号配对旧状态；
5. 读取 `e.saveSnapshotFn`：若为 nil 返回 `fmt.Errorf("%w: ...", ErrInternalState)`（不静默回退）；否则调用 `fn(e.snapshotPath, state)`；
6. 成功返回 nil；失败返回 `fmt.Errorf("engine: save snapshot: %w", err)` 保留 ledger 错误链（含 `ErrSnapshotDirSyncUncertain`）；不改 published Candidate、不触发 fail-stop、不影响在线写命令；旧 Snapshot 在 rename 前失败时保留；
7. 返回并释放 `lifecycleMu`。

多并发 `SaveSnapshot` 按取得 `lifecycleMu` 顺序串行化，因此后完成者对应不早于先完成者的 published 状态；测试 `TestStage36SnapshotConcurrentSavesNewestWins` 验证保存序列与最终快照为最新状态且无并发重入。

### 3.3 `Close`/`CloseWithError` 状态机（V2 §7.4 Close 步骤 1～6）

1. `closeOnce.Do` 串行化幂等；`mu.Lock` 下置 `closed=true`、`closing.Store(true)`、关闭 `stop`，释放 `mu`；此后 `Enqueue` 在 `mu.RLock` 下见 `closed || closing` 返回 `ErrEngineClosed`（写命令与查询一致）；新的 `SaveSnapshot` 入口见 `closing=true` 立即返回 `ErrEngineClosed`。
2. 等待 `<-e.done`：`run()` 收到 `stop` 后按既有语义排空 `e.cmds` 中已入队命令（含查询与写命令）并完成回复，然后退出并关闭 `done`。
3. 获取并释放 `lifecycleMu`：若存在进行中 `SaveSnapshot` 则等待其完整结束（含临时文件清理或 rename/目录 fsync）；已在锁上排队的 `SaveSnapshot` 获锁后复查 `closing=true` 返回 `ErrEngineClosed` 且不写文件；不论与 Close 谁先获得锁都不会在 Close 开始后创建新文件。
4. 释放 `lifecycleMu` 后调用 `e.wal.Close()`（错误包装 `engine: close WAL: %w` 加入 `closeErr`），再调用 `e.cleanup()`（错误包装 `engine: cleanup WAL: %w` 加入 `closeErr`），`e.closeErr = errors.Join(errs...)`。
5. 关闭完成后 `closing` 永为 true；`SaveSnapshot` 始终返回 `ErrEngineClosed`；WAL 独占锁已释放（测试验证可重新 `wal.OpenStrict`）。
6. `run()` 的 defer 不再关闭 WAL/cleanup；新增顶层 `recover()` 将未预期 panic 转为 fail-stop 并确保 `done` 关闭，使后续 Close 可完成；正常命令 panic 仍由 `execute()` 的既有 recover 处理。

### 3.4 `ledger/snapshot.go` DEC-03 实现（V2 §7.3、§8.1）

- 新 sentinel：`ErrSnapshotDirSyncUncertain = errors.New("ledger snapshot: directory sync failed; persisted snapshot visibility uncertain")`。
- 包内注入点（unexported vars，默认真实 os 实现，测试非并行 + defer 复位）：
  - `snapshotCreateTemp = os.CreateTemp`
  - `snapshotWrite = func(*os.File, []byte) (int, error)`
  - `snapshotSyncFile = func(*os.File) error`
  - `snapshotCloseFile = func(*os.File) error`
  - `snapshotRename = os.Rename`
  - `snapshotOpenDir = os.Open`
  - `snapshotSyncDir = func(*os.File) error`
  - `snapshotCloseDir = func(*os.File) error`
  - `snapshotRemove = os.Remove`
- `SaveSnapshotFile` 流程保持：同目录临时文件 → write → fsync file → close → rename → 目录 open → sync → close。
  - rename 前任一阶段失败（create/write/sync/close/rename）调用 `snapshotRemove(tmpPath)` 清理临时文件并返回对应包装错误；不触碰旧 Snapshot。
  - rename 后目录 open 失败返回 `fmt.Errorf("%w: open dir: %w", ErrSnapshotDirSyncUncertain, err)`；目录 sync/close 失败（含两者同时失败）返回包裹 `ErrSnapshotDirSyncUncertain` 与 join 后的底层错误链；不删除已 rename 文件、不返回 nil/成功；新/旧 Snapshot 在真实崩溃后的可见性保持 `UNKNOWN`（文档与报告明确，不宣称断电安全）。
- `LoadSnapshotFile`：保持 `validateExpectedSnapshotConfig` 在最前（配置缺失/非法仍先返回 `ErrSnapshotInvalidConfig`）；随后 `os.Stat` 检查 `info.Size() > int64(MaxSnapshotFileSize)` 返回既有 `ErrSnapshotTooLarge`；读取后保留 `len(data) > MaxSnapshotFileSize` 复核；其余调用 `DecodeSnapshotRecord` 逻辑不变。

### 3.5 运行期约束与 DEC-06

- `SaveSnapshot` 不改变 published Candidate、不清理 fail 错误、不恢复写命令（DEC-06 允许在 fail-stop 后保存最后已发布状态）；新增 `TestStage36SnapshotSavesLastPublishedAfterFailStop` 既有测试保持通过，并新增 `TestStage36SnapshotAfterFailStopRecoversViaWALIncremental` 验证已写未发布 WAL 记录在重启时由 Snapshot+Incremental 补齐。
- `ErrSnapshotDirSyncUncertain` 经 `Engine.SaveSnapshot` 包装后仍可 `errors.Is`；不触发 Engine fail-stop，不影响在线提交（`TestStage36SnapshotDirSyncUncertainPropagatesAndDoesNotFailStop`）。

---

## 4. 实际执行的验证命令与结果

详见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_SNAPSHOT_LIFECYCLE_V1.md`，摘要如下：

| 命令 | 退出码 | 输出摘要 |
|---|---|---|
| `go test -count=1 ./...` | 0 | `ok` 全 6 包（root 1.340s、domain 0.006s、engine 3.113s、ledger 0.165s、matching 0.034s、wal 0.478s） |
| `go test -race -count=1 ./...` | 0 | `ok` 全 6 包（root 3.698s、domain 1.029s、engine 7.536s、ledger 1.439s、matching 1.210s、wal 2.946s） |
| `go test ./...` | 0 | 全包 PASS（部分 `(cached)`） |
| `go test -race ./...` | 0 | 全包 PASS（部分 `(cached)`） |
| `go vet ./...` | 0 | 无输出 |
| `git diff --check` | 0 | 无输出 |
| `go test -cover -count=1 ./engine/ ./ledger/` | 0 | `engine coverage: 78.7% of statements`；`ledger coverage: 65.9% of statements`（观察值） |
| `gofmt -l <P3 6 个代码/测试文件>` | 0 | 无输出 |
| 定向 P3 Engine 测试（`go test -count=1 -v ./engine/ -run 'TestStage36Snapshot...'`） | 0 | 全部 PASS（含新 P3 生命周期/Close 测试与既有 P2 测试） |
| 定向 P3 Ledger 测试（`go test -count=1 -v ./ledger/ -run 'TestStage36SnapshotFaultInjection\|TestStage36LoadSnapshotStatSizePrecheck\|...'`） | 0 | 全部 PASS（含 10 个故障注入子测试） |

---

## 5. 未覆盖项、风险与 `UNKNOWN`

- **未覆盖（`NOT COVERED`）**：P5 旧路径退场/旧 WAL 生产代码删除与测试迁移；P6 FZ-01～FZ-11 最终验收矩阵逐项证据、固定种子 Reference 最终复跑；`main.go`/`server.go` HTTP 行为未在 P3 修改（仅全量既有 root 测试通过）。
- **故障注入级别**：本轮测试使用 (a) Engine 实例字段 `saveSnapshotFn` 阻塞/错误注入；(b) `ledger` 包内文件阶段 vars 注入；(c) 测试包装 `snapshotProbeWAL` 观察 Close/cleanup 顺序；(d) 真实 OS 稀疏文件验证 `os.Stat` 大小预检查。以上均为函数变量/包内字段/测试包装级注入，不冒充真实 syscall 故障、内核错误或磁盘错误。
- **`UNKNOWN`**：真实断电、硬件缓存丢失、OS/文件系统崩溃后的 Snapshot/WAL 持久化可见性；网络/共享文件系统上的 `flock`/rename/目录 fsync 语义；`ErrSnapshotDirSyncUncertain` 后启动时加载到新文件或旧文件取决于真实文件系统崩溃语义，测试仅验证正常运行时已 rename 文件保留且错误可判定。
- **风险与控制**：`lifecycleMu` 与 `mu`/`done`/WAL 锁层级已在源码注释与测试固定，避免反转；`run()` panic 防御确保 `done` 关闭；`CloseWithError` 等待进行中 Snapshot 后才关闭 WAL/cleanup，避免保存期间释放 WAL 锁或删除目录；P2/P4 的 6 项非阻塞 MINOR 仍未处理（本轮授权明确排除，且 P3 测试不需要）。
- **既有 WIP**：工作区存在大量任务前未提交修改/未跟踪文件（`git status --short --untracked-files=all` 约 89 项，含本轮 2 份报告）；本轮仅按白名单写入上述文件，未回退任何既有改动。

---

## 6. 交付声明

- 本报告（`P3-D2`）与测试报告（`P3-D3`）仅记录 P3 实际实施与测试结果，**不构成用户验收、Independent Implementation Review 结论、Commit 或 Push**。
- 下一阶段（`P3-D4` 独立实施审查、`P3-D5` 用户验收与后续授权）不在本轮范围。
