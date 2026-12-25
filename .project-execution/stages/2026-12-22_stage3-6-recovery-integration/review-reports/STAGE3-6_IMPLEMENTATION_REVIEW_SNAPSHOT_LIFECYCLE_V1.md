# STAGE3-6_IMPLEMENTATION_REVIEW_SNAPSHOT_LIFECYCLE_V1.md — Stage 3.6 P3 Snapshot 生命周期与 Close 语义实施独立审查报告

> **文档性质：INDEPENDENT IMPLEMENTATION REVIEW（独立实施审查 / Manifest `P3-D4`）**
>
> - **Task ID / Revision**：`PE-S36-INT-P3-IR-001` / `Rev 1`（仅对当前输入版本与授权范围有效；输入或范围变化须由 Maintainer 更新任务并重新审查）。
> - **独立审查主体 / 方式**：独立 Reviewer agent（`reviewer-p3`）编写。该 agent **未参与** P3 实施（`PE-S36-INT-P3` Rev 1）、**未参与** V2 设计（`PE-S36-INT-002` Rev 1）或 V1 设计、**未参与** 既有 Stage 3.6 未提交实现/测试的编写、**未参与** P1/P2/P4 实现与审查；本次以只读方式独立检查 P3 实施报告/测试报告、V2 权威设计、V2 设计审查、规格、决策/授权记录、Manifest、源码/测试与 Git 状态，并实际执行只读验证命令；**仅创建/写入本报告文件**。
> - **审查对象**：
>   - `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_SNAPSHOT_LIFECYCLE_V1.md`（P3-D2，148 行，SHA-256 `07d1f9ab...ffddbd`）
>   - `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_SNAPSHOT_LIFECYCLE_V1.md`（P3-D3，93 行，SHA-256 `038cb51c...8c2dbabd`）
>   - P3 代码/测试：`engine/engine.go`（SHA-256 `78ae0d4c...e5b09d`）、`engine/snapshot.go`（`1df2ffce...865d8d`）、`ledger/snapshot.go`（`db493cf1...a978aa8`）、`engine/snapshot_test.go`（`058acf83...df2a3e4`）、`engine/recovery_test.go`（`97940c80...574b51`）、`ledger/snapshot_test.go`（`dcfa5ea7...8570d39`）
> - **权威与对照输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（`PE-S36-INT-002` Rev 1，PASS；重点 §3.4 P3、§3.5A/B/C、§7.1～§7.6、§8.1、§9.1/§9.3/§9.4、§10、§11）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V2.md`（PASS，含 `INT2-DR-MINOR-02` 关于 `DEC-03`/`os.Stat` 的说明）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（§6.1～§6.3、§7、§8）；`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`（§11 Snapshot）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §11。
> - **决策/授权依据**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_DEC_APPROVAL_P1_AUTHORIZATION_V1.md`（DEC-03、DEC-06 等已批准）；`..._P2_P4_ACCEPTANCE_V1.md`；`..._P3_AUTHORIZATION_V1.md`（`DR-STAGE3-6-P3-2026-12-23`，`AUTHORIZATION_GRANTED`，明确允许 `ledger/snapshot.go` 的 `ErrSnapshotDirSyncUncertain` 包装、包内文件阶段故障注入点、可选 `os.Stat` 前置大小检查，不改变 CXS3 DTO/校验语义）。
> - **输入 Git 版本**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区（保留既有 WIP/整改/P1/P2/P4 成果）。本审查未执行任何 Git 写操作（无 Commit/Push/Reset/Checkout/Stash/Clean/修改索引）。
> - **环境**：`go version go1.24.13 linux/amd64`；`Linux VM-196-89-tencentos 5.4.241-1-tlinux4-0017.12 x86_64`。
> - **审查日期**：2026-12-23。
> - **审查范围与限制**：只读检查仓库源码/测试/文档/Git 状态/文件 mtime，并只读执行下文列出的验证命令；**仅创建/写入本报告文件**。未修改任何生产/测试代码、P3 报告、设计、V2 设计审查、决策/授权记录、Manifest、CHANGELOG/AGENTS/Makefile/orderbook 或其他文档；未删除/覆盖任何既有文件。
> - **重要声明**：**本报告的 `PASS` 仅表示 P3 实施在当前任务版本与授权范围内符合已批准 V2 设计、DEC-03/DEC-06 与 P3 授权，未发现 BLOCKER/MAJOR 缺陷；不等于 P3-D5 用户验收，不授权 P5/P6、Commit、Push、合并、部署或 Stage 3.6 整体验收。** 真实断电/硬件缓存丢失/文件系统崩溃后可见性仍为 `UNKNOWN`；P5/P6、FZ-01～FZ-11 最终验收矩阵、固定种子 Reference 最终复跑仍为 `NOT COVERED`。

---

## 1. 审查结论

**主结论：`PASS`（实施层通过；非阻塞问题见 §6）。**

统计：**0 项 BLOCKER、0 项 MAJOR、2 项 MINOR、4 项 INFO**（详见 §6）。

具体含义：

1. **范围与授权合规**：P3 实施窗口（2026-12-23 12:39:35 授权记录之后）实际被修改的代码/测试/报告文件严格落在 P3 白名单：`engine/engine.go`、`engine/snapshot.go`、`ledger/snapshot.go`、`engine/snapshot_test.go`、`engine/recovery_test.go`、`ledger/snapshot_test.go` 及 P3-D2/P3-D3 报告；未触碰 `main.go`、`server.go`、`engine/execution.go`、`engine/persistence.go`、`engine/management.go`、`engine/recovery.go` 生产、`wal/*`、`domain/*`、`matching/*`、`ledger` 其他文件、既有 docs/V1/V2/决策/审查、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/`。P2/P4 有效测试与功能未回退；未新增 `*_extra_test.go`；未修复 P2 6 项 MINOR。
2. **生命周期/Close 正确性（V2 §7.4、§7.6、规格 §6.2）**：`lifecycleMu` + 原子 `closing` 双重检查、锁内捕获 published Candidate、空状态确定性双 sentinel 拒绝、nil `saveSnapshotFn` 确定性报错、`CloseWithError` 的 `closing/closed/stop → 等待 done 排空已入队命令 → 等待/释放 lifecycleMu → 关闭 WAL → cleanup → 错误聚合` 顺序、幂等与幂等锁释放、`Enqueue` 关闭后拒绝、`run()` defer 不再提前关闭 WAL/cleanup 及 panic recover 均与批准设计一致；锁层级无反转证据，正常路径无死锁/goroutine 泄漏。
3. **ledger DEC-03 正确性（V2 §3.5A/§7.3/§8.1）**：导出 sentinel `ErrSnapshotDirSyncUncertain` 已实现并在 rename 后目录 open/sync/close 失败时包装返回，保留底层错误链、不报成功、不删除已 rename 文件；rename 前失败清理临时文件并保留旧 Snapshot 的语义未破坏；包内注入 vars 默认真实实现、测试 defer 复位且不并行；CXS3 DTO/严格校验/旧 `CXSN` 拒绝/配置 fail-closed 语义未改变；`LoadSnapshotFile` 的 `os.Stat` 前置检查保持配置 fail-closed 在先，且已由 P3 授权与 P3-D2/D3 报告登记。
4. **测试真实性/充分性**：独立复核新增 P3 Engine/Recovery/Ledger 测试，未发现 sleep/随机数决定并发通过、未发现删除/弱化 P2/P4 有效测试、未发现伪造结果；覆盖 V2 §9.3 P3 主要验收项（含空状态拒绝、多 Save 线性化、Save/Close 并发与排队、Close 等待、失败清理与 sentinel、旧 Snapshot 保留、命令不阻塞、关闭排空、错误聚合、锁释放、DEC-06 恢复、ledger 文件阶段注入、stat 预检查）。2 项非阻塞测试强度 MINOR 见 §6。
5. **独立命令实际通过**：`go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`go test -cover -count=1 ./engine/ ./ledger/`（engine 78.7%、ledger 65.9%）、`git diff --check`、`gofmt -l`、定向 P3 测试与 `-race -count=20` 重复运行全部通过，与 P3-D2/D3 报告摘要一致。
6. **诚实性/边界**：P3-D2/D3 正确将 P5/P6、FZ 最终矩阵、真实 syscall/磁盘故障、真实断电/硬件缓存丢失标为 `NOT COVERED`/`UNKNOWN`，未宣称验收/Commit/Push；未将故障注入夸大为真实断电安全。

---

## 2. 审查方式、输入基线与独立执行命令

### 2.1 输入基线（本报告写入前，独立核实）

| 项目 | 独立核实结果 |
|---|---|
| 分支 / HEAD | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556`（`git rev-parse HEAD`） |
| `git status --short --untracked-files=all` | 89 行：**37 `M` + 9 `D` + 43 `??`**（含既有 WIP、整改/P1/P2/P4、P3-D2/D3；与本报告写入前一致） |
| `git diff --stat` | `46 files changed, 6272 insertions(+), 13390 deletions(-)`（相对 HEAD 的累计口径，含既有 WIP、整改、P1/P2/P4；P3 部分无法仅靠 HEAD diff 分离，因 `ledger/snapshot.go` 等为未跟踪文件和既有脏工作区） |
| `git diff --check` | 无输出，exit 0 |
| `git log` / `git reflog` | HEAD 为 `dde668f`（2026-12-19）；reflog 最近条目为 2026-12-19 提交，无本日 Git 写操作证据；`git stash list` 仅 1 条既有 `stash@{2026-12-17 19:46:57}`（早于本任务） |
| 文件 mtime 窗口（`find ... -newermt '2026-12-23 12:37:00'`） | P3 授权记录 12:39:35；P3 写入仅 `engine/engine.go`（12:42:15）、`engine/snapshot.go`（12:42:15）、`ledger/snapshot.go`（12:42:22）、`ledger/snapshot_test.go`（12:42:40）、`engine/snapshot_test.go`（12:43:11）、`engine/recovery_test.go`（12:43:22）、P3-D2（12:45:00）、P3-D3（12:45:04）；另 `docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md` 为 12:45:27（见 §6 INFO-3） |
| P2/P4 相关生产/测试 mtime | `engine/execution.go`/`engine/management.go`/`engine/persistence.go`/`engine/recovery.go` 均为 11:12；`main.go`/`server.go`/`matching/*`/`wal/*` 等均早于 12:39 授权；未被 P3 窗口修改 |
| 权威设计 SHA / 状态 | V2 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md` 独立审查 `PASS`（`N-D2-V2`）；P3 授权记录 `AUTHORIZATION_GRANTED` |

### 2.2 本次实际执行并独立记录的命令与结果（均在 `/data/workspace/crypt-exchange` 执行）

| 命令 | 退出码 | 实际结果摘要 |
|---|---|---|
| `go version` / `uname -a` | 0 | `go1.24.13 linux/amd64`；`Linux ... 5.4.241-1-tlinux4-0017.12 x86_64`（与 P3-D2/D3 环境声明一致） |
| `git status --short --untracked-files=all` | 0 | 89 行 = 37 M + 9 D + 43 ??（本报告写入前；P3-D2 称“约 89 项”一致） |
| `git diff --stat` | 0 | `46 files changed, 6272 insertions(+), 13390 deletions(-)`（累计工作区口径，非单独 P3 diff） |
| `git diff --check` | 0 | 无输出 |
| `gofmt -l engine/engine.go engine/snapshot.go engine/snapshot_test.go engine/recovery_test.go ledger/snapshot.go ledger/snapshot_test.go` | 0 | 无输出 |
| `go test -count=1 ./...` | 0 | `ok root 1.376s; domain 0.006s; engine 3.246s; ledger 0.179s; matching 0.037s; wal 0.479s`；无 FAIL/SKIP |
| `go test -race -count=1 ./...` | 0 | `ok root 3.737s; domain 1.034s; engine 7.532s; ledger 1.456s; matching 1.200s; wal 2.981s`；无 FAIL/SKIP |
| `go vet ./...` | 0 | 无输出 |
| `go test -cover -count=1 ./engine/ ./ledger/` | 0 | `engine 78.7% of statements`；`ledger 65.9% of statements`（观察值，与 P3-D3 一致） |
| 定向 Engine P3（与 P3-D3 相同的 17 项正则：`go test -count=1 -v ./engine/ -run 'TestStage36Snapshot(EmptyStateRejected\|...\|AfterFailStopRecoversViaWALIncremental)$'`） | 0 | 17 个 `--- PASS`（16 项在 `engine/snapshot_test.go`，1 项在 `engine/recovery_test.go`），无 FAIL |
| 定向 Recovery P3：`go test -count=1 -v ./engine/ -run 'TestStage36SnapshotAfterFailStopRecoversViaWALIncremental$'` | 0 | PASS |
| 定向 Ledger P3：`go test -count=1 -v ./ledger/ -run 'TestStage36SnapshotFaultInjection\|TestStage36LoadSnapshotStatSizePrecheck\|TestSaveAndLoadSnapshotFile\|TestSnapshotRejectsMissingStartupConfig\|TestSnapshotLegacyFormatRequiresConfigStillClassified'` | 0 | 全部 PASS：10 个故障注入子测试、6 个配置 fail-closed 子测试、既有往返/旧格式分类测试均通过 |
| 重复/竞态验证：`go test -race -count=20 ./engine/ -run 'TestStage36Snapshot'`；`go test -race -count=20 ./ledger/ -run 'TestStage36SnapshotFaultInjection\|TestStage36LoadSnapshotStatSizePrecheck'` | 0 / 0 | `ok engine 34.331s`；`ok ledger 3.835s`（未观察 flake 或 data race） |
| `grep -n 't.Parallel\|time.Sleep\|rand\.' engine/snapshot_test.go engine/recovery_test.go ledger/snapshot_test.go` | 0 | 无 `t.Parallel`、无 `time.Sleep`、无 `rand.`；存在少量 `runtime.Gosched` 循环（见 §6 MINOR-1） |
| 既有 P2/P4 测试回归 | 0 | 全量 `go test -count=1 ./...` 与 `-race` 全部 PASS；`TestEngineCloseDrainsQueuedCommands`、`TestEngineSubmitAfterClose`、`TestStage36StartupFailureClosesWALOnReadError`、`TestStage36CloseWithErrorPropagatesWALCloseError` 等均保持通过 |
| P5/P6/FZ 最终矩阵/真实断电/真实 syscall 故障 | 未执行 / 不声称 | 本轮只审查 P3 范围，不将全量测试替代逐项 FZ；保持 `NOT COVERED`/`UNKNOWN` |

**执行命令说明**：以上命令均为只读检查或只读测试；未执行任何 Git 写操作。测试可能写入 `/tmp` 临时文件或 Go 构建缓存，不修改仓库源文件；唯一写入文件为本审查报告。

---

## 3. 文件范围与白名单核对

### 3.1 P3 窗口实际修改文件（按 mtime 与内容核实）

| 文件 | 动作 | 内容核对 | 授权判定 |
|---|---|---|---|
| `engine/engine.go` | 修改（P3 相关） | 新增 `lifecycleMu`/`closing`（engine.go:210-217），替换 P2 `snapshotMu`；`run()` defer 改为 panic 防御 recover + `close(e.done)`，不再关闭 WAL/cleanup（299-324）；`Enqueue` 检查 `closed \|\| closing`（442-460）；`CloseWithError` 顺序与错误聚合（505-534） | 符合 V2 §3.5A `engine/engine.go`（P2/P3）与 P3 授权 |
| `engine/snapshot.go` | 修改 | `SaveSnapshot` 双重 closing 检查、持 `lifecycleMu` 捕获 published Candidate、空状态双 sentinel 拒绝、nil `saveSnapshotFn` 返回 `ErrInternalState`、错误包装（26-48）；保留 `SnapshotPathForWAL`/`SnapshotPath` | 符合 V2 §3.5A/§7.4 与 P3 授权 |
| `ledger/snapshot.go` | 修改（DEC-03 + 可选 stat） | 导出 `ErrSnapshotDirSyncUncertain`（41-47）；包内文件阶段注入 vars（2553-2566）；`SaveSnapshotFile` rename 后目录失败 sentinel、不删除已 rename 文件、rename 前清理（2575-2622）；`LoadSnapshotFile` 配置校验 → `os.Stat` → read → 复核（2632-2650） | 符合 `DEC-03`、`INT2-DR-MINOR-02` 说明、P3 授权；详见 §4.3 |
| `engine/snapshot_test.go` | 修改（追加 P3） | 新增 8 个 P3 测试 + `snapshotProbeWAL`/`openSnapshotProbeEngine`；保留既有 P2 8 个 Snapshot 测试（grep 19-879 核对） | 符合 §3.5B 白名单 |
| `engine/recovery_test.go` | 修改（追加 P3） | 新增 `TestStage36SnapshotAfterFailStopRecoversViaWALIncremental`（638-694）；既有恢复测试未删除 | 符合 §3.5B 白名单 |
| `ledger/snapshot_test.go` | 修改（追加 P3） | 新增 `TestStage36SnapshotFaultInjection`（398-638，10 子测试）与 `TestStage36LoadSnapshotStatSizePrecheck`（640-666）；既有 CXS3/配置/旧格式/determinism/invariant 测试保留 | 符合 §3.5B 白名单 |
| `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_SNAPSHOT_LIFECYCLE_V1.md` | 新增 | P3-D2 实施报告；内容与现场核对一致（§5） | 符合 Manifest §11 |
| `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_SNAPSHOT_LIFECYCLE_V1.md` | 新增 | P3-D3 测试报告；命令/结果/覆盖率/未覆盖项与独立复跑一致（§5） | 符合 Manifest §11 |

### 3.2 禁止/范围外文件核对

- **P3 窗口未修改**：`main.go`、`server.go`、`engine/execution.go`、`engine/persistence.go`、`engine/management.go`、`engine/recovery.go`（生产）、`wal/*`、`domain/*`、`matching/*`、`ledger` 其他文件、`engine/execution_test.go`、`engine/engine_test.go`、`engine/persistence_test.go`、`engine/management_test.go`、`engine/crash_helper_*_test.go`、`main_test.go`、`server_test.go`、既有 docs、V1/V2/决策/审查记录、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/`（保持删除状态）。
- **既有 WIP 区分**：工作区大量 `M/D/??` 为任务前既有 WIP/整改/P1/P2/P4 成果；mtime 显示其修改早于 P3 授权时间（12:39:35）。P3 未回退任何既有改动。因 P3 在未提交脏工作区上叠加且 `ledger/snapshot.go`、`ledger/snapshot_test.go`、`engine/recovery_test.go` 为未跟踪文件，**无法仅凭 `git diff HEAD` 精确分离 P2→P3 逐行补丁**；本审查依据授权后 mtime 窗口 + 源码内容 + 报告交叉核对确认 P3 修改仅限白名单相关函数/测试。此为审查方法限制（`UNKNOWN`：P3 之前未留下的中间快照不可逐字节 diff），不影响对当前正确性的判断。
- **未新增 `*_extra_test.go`**：`find . -name '*_extra_test.go'` 无输出；所有测试落在对应 `a.go→a_test.go` 文件。
- **未修复 P2 6 项 MINOR**：P3 窗口未触碰相关 P2 文件；P3-D2 明确声明未修复，符合授权排除项。
- **Manifest 12:45:27 更新**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` 在 P3-D2/D3 写入之后被更新（§11 显示 P3-D4 `IN_PROGRESS`），属于 P3 实施白名单外的元数据更新；其时间晚于实施报告写入且内容为 P3-D4 审查任务启动标记，推断为 Maintainer/team-lead 状态更新（**author=UNKNOWN**，不能由文件系统确认），非 P3 实现者代码/报告写入范围的一部分，记录为 INFO-3。

---

## 4. 逐项设计/功能/并发/失败符合性核对

### 4.1 Engine 生命周期与 `SaveSnapshot`（V2 §7.4、§7.6、§8.1）

| 检查项 | 独立源码/测试核实 | 判定 |
|---|---|---|
| `lifecycleMu` 替代/取代 `snapshotMu`，`closing` 原子 | `engine/engine.go:210-217` 定义 `lifecycleMu sync.Mutex`、`closing atomic.Bool`；`grep snapshotMu` 在 engine 生产文件无匹配 | 符合 |
| `SaveSnapshot` 入口与持锁后双重 `closing` 检查 | `engine/snapshot.go:27-34` 先 `closing.Load()`，再 `lifecycleMu.Lock`，再 `closing.Load()`；关闭后返回 `ErrEngineClosed` 不创建文件 | 符合 |
| 持锁捕获 published Candidate（线性化点） | `engine/snapshot.go:36` 在持锁后 `e.state.Load()`；传给 `saveSnapshotFn` 的 `state` 为同一原子指针；`SaveSnapshotFile` 编码 `SnapshotWALSequence = state.Cursors.LastAppliedWALSequence`（`ledger/snapshot.go:660`），不读取更新的 WAL 序号 | 符合 |
| 空状态拒绝与双 sentinel 可判定 | `engine/snapshot.go:37-39` 对 `state == nil \|\| LastAppliedWALSequence < 1` 返回 `fmt.Errorf("%w: %w", ErrSnapshotEmptyState, ledger.ErrSnapshotInvalidState)`；`TestStage36SnapshotEmptyStateRejected` 断言双 `errors.Is` 且无文件 | 符合 |
| nil `saveSnapshotFn` 不静默 | `engine/snapshot.go:40-43` 返回 `ErrInternalState`；`TestStage36SnapshotNilPersistenceFunctionReturnsInternal` 断言无文件 | 符合 |
| 默认持久化边界与错误链 | 构造初始化 `saveSnapshotFn: ledger.SaveSnapshotFile`（`engine/recovery.go:111`，P2 既有、P3 未改）；调用失败包装 `engine: save snapshot: %w`（snapshot.go:44-46）保留 sentinel（`TestStage36SnapshotDirSyncUncertainPropagatesAndDoesNotFailStop`） | 符合 |
| 锁层级与无反转 | 持 `lifecycleMu` 期间只读原子 `e.closing`/`e.state.Load()`/`e.saveSnapshotFn`，不获取 `e.mu`、`failMu`、命令 channel、WAL 锁；`run()/execute` 不获取 `lifecycleMu`；`CloseWithError` 不在持 `e.mu` 时等待 `done`/`lifecycleMu`（先释放 `mu` 再 `<-done`） | 符合 |
| 多 Save 串行与旧不覆盖新 | `lifecycleMu` 串行化；`TestStage36SnapshotConcurrentSavesNewestWins` 断言 `maxActive==1`、calls==2、保存序列 `[S1,S2]`、最终 Snapshot 等于最新 published S2；`TestStage36SnapshotConcurrentSavesSerialized` 保持通过 | 符合（测试确定性见 MINOR-1） |
| Save 不阻塞命令 | `engine/snapshot_test.go:651-700`（阻塞 gate 下 query+write 完成、save 未返回、快照为线性化前状态）；`TestStage36SnapshotBlockedDoesNotBlockCommands` 保持 | 符合 |
| 失败不破坏旧 Snapshot/在线状态 | `TestStage36SnapshotFailureKeepsOldSnapshotAndState`（`saveSnapshotFn` 错误后旧字节不变、状态不变、后续写/保存成功）；`TestStage36SnapshotDoesNotBlockCommands` | 符合 |
| DEC-06 fail-stop 后保存与恢复交互 | `TestStage36SnapshotSavesLastPublishedAfterFailStop` 保持；新增 `TestStage36SnapshotAfterFailStopRecoversViaWALIncremental`（`engine/recovery_test.go:638-694`）注入 `appendSeqDiff` 使 WAL 已写但未发布，Save 保存最后 published，重启 Snapshot+Incremental 补齐，恢复游标/订单正确；不清理 fail-stop | 符合 |

### 4.2 `Close`/`CloseWithError`/`run`/`Enqueue`（V2 §7.4、§7.6、规格 §6.2）

| 检查项 | 独立源码/测试核实 | 判定 |
|---|---|---|
| 关闭入口置 `closed`/`closing`/关闭 `stop`，幂等 | `engine.go:505-511` `closeOnce.Do` 内 `mu.Lock` 设置 `closed=true`、`closing.Store(true)`、`close(stop)` 后释放 `mu`；`TestStage36SnapshotCloseIdempotentErrorAggregationAndLockRelease` 验证两次调用同错误、WAL close/cleanup 各 1 次 | 符合 |
| Close 停止新入队（写/查询一致） | `engine.go:442-460` `Enqueue` 在 `mu.RLock` 下检查 `closed \|\| closing`，返回 `ErrEngineClosed`；`TestStage36SnapshotSaveCloseLinearization` 验证 Close 开始后 `Submit(GetBook)` 返回 `ErrEngineClosed`；既有 `TestEngineSubmitAfterClose` 通过 | 符合 |
| Close 先排空已入队命令（含查询/写） | `run()`（engine.go:299-324）收到 `stop` 后在 drain 循环执行 `e.exec(cmd)` 直至空并关闭 `done`；`TestStage36SnapshotCloseQueuedCommandsThenWAL` 在 Save 阻塞期间入队查询+写命令，Close 后两者均收到回复且状态发布，随后才关闭 WAL/cleanup；既有 `TestEngineCloseDrainsQueuedCommands` 通过 | 符合 |
| Close 等待进行中 Save 完成后才关 WAL/cleanup | `CloseWithError` 先 `<-e.done`，再 `lifecycleMu.Lock/Unlock`，之后 `wal.Close()`、`cleanup()`（engine.go:512-531）；`TestStage36SnapshotCloseWaitsInProgressSave` 在阻塞回调内验证 WAL 未关闭、cleanup 未执行，释放后 Save 成功、Close 返回、快照可加载且等于捕获状态；`TestStage36SnapshotSaveCloseLinearization` 验证 Close 顺序 `[wal cleanup]` | 符合 |
| 排队 Save 在 Close 后返回 closed 不写文件 | `SaveSnapshot` 持锁后复查 `closing`（snapshot.go:30-34）；`TestStage36SnapshotQueuedSaveAfterCloseReturnsClosed` 验证第一个 Save（持锁）成功、排队 Save 返回 `ErrEngineClosed`、持久化 calls==1、最终 Snapshot 有效、目录无临时残留 | 符合（排队时序确定性见 MINOR-1） |
| Close 幂等/错误聚合/锁释放 | `errors.Join(errs...)` 聚合 WAL close 与 cleanup 错误；`closeErr` 在 `closeOnce.Do` 内赋值后后续调用返回同一 `closeErr`；`TestStage36SnapshotCloseIdempotentErrorAggregationAndLockRelease` 验证 `errors.Is` 两个注入错误、WAL/cleanup 各 1 次、`wal.OpenStrict` 可重新获取锁、关闭后 Save 返回 `ErrEngineClosed` 且不建文件；既有 `TestStage36CloseWithErrorPropagatesWALCloseError` 保持通过 | 符合 |
| `run()` defer 不再提前关闭 WAL/cleanup；panic 防御与 `done` 关闭 | `engine.go:299-308` defer 仅 recover → `failStop` → `close(e.done)`；WAL/cleanup 仅由 `CloseWithError` 执行（以及启动失败路径 `startupFailure`，P2 既有）；正常命令 panic 由 `execute()` 既有 recover 处理（`engine.go:335-341`）；未预期 panic 时 `failStop` 后关闭 `done` 使后续 Close 可完成 | 符合（边界观察见 INFO-4） |
| 无 goroutine 泄漏/双重关闭 | `run()` 唯一由构造启动、`done` 仅由 `run` defer 关闭一次；`stop` 仅由 `CloseWithError` 的 `closeOnce.Do` 关闭一次；WAL/cleanup 仅调用一次（幂等测试验证）；全量 `-race` 与重复 20 次通过 | 符合 |
| GetBook/已入队查询语义 | `executeGetBook` 只读 `e.state.Load()` 返回独立快照；`Enqueue` 关闭后返回 `ErrEngineClosed`；已入队查询按 drain 完成（`TestStage36SnapshotCloseQueuedCommandsThenWAL`）；fail-stop 仅写命令检查 `Failure()`（`engine.go:344-348` 查询分支不检查 fail-stop） | 符合（P2 既有行为，P3 未回退） |

### 4.3 `ledger/snapshot.go` DEC-03 与 `os.Stat`（V2 §3.5A/§7.3、DEC-03、授权记录）

| 检查项 | 独立源码/测试核实 | 判定 |
|---|---|---|
| 导出 `ErrSnapshotDirSyncUncertain` | `ledger/snapshot.go:41-47` 导出并文档化（rename 后目录 open/sync/close 失败；不报成功；新文件保留；崩溃后可见性 UNKNOWN；保留底层错误链） | 符合 |
| rename 后目录 open 失败包装 sentinel | `ledger/snapshot.go:2608-2611` 返回 `fmt.Errorf("%w: open dir: %w", ErrSnapshotDirSyncUncertain, err)`；`TestStage36SnapshotFaultInjection/dir_open_failure` 断言双 `errors.Is`、已 rename 文件保留可加载、无临时残留 | 符合 |
| 目录 sync/close 失败包装与聚合 | `ledger/snapshot.go:2612-2620` 依次 sync、close 并 `errors.Join` 包装；`dir_sync_failure`/`dir_close_failure`/`dir_sync_and_close_failure_joined` 验证 sentinel + 单个/两个底层错误均可判定、新文件保留可加载 | 符合 |
| rename 前失败清理临时文件/保留旧 Snapshot | `ledger/snapshot.go:2584-2607` create/write/sync/close/rename 失败路径调用 `cleanup()`（`snapshotRemove(tmpPath)`，best-effort）并返回原错误；`create_temp_failure`、`write_failure`、`sync_file_failure`、`close_file_failure`、`rename_failure` 验证旧字节不变且可加载、目录仅剩旧 Snapshot、非 sentinel；`cleanup_remove_failure_preserves_primary_error` 验证 remove 失败仍返回主错误且旧 Snapshot 不变（遗留临时文件符合 best-effort 语义） | 符合 |
| 注入 vars 默认真实实现、测试复位/不并行 | `ledger/snapshot.go:2553-2566` 9 个 unexported vars 均为真实 os 操作（`snapshotOpenDir`/`snapshotCloseDir` 为扩展，见 INFO-2）；`ledger/snapshot_test.go` 每个子测试 defer 恢复、无 `t.Parallel`、无 sleep/rand；20 次 `-race` 通过 | 符合 |
| 不改变 CXS3 DTO/严格校验/旧 CXSN 拒绝/配置 fail-closed | 当前 `SaveSnapshotFile` 仅替换 os 调用点为 vars、新增 rename 后 sentinel 返回；`EncodeSnapshotRecord`（679）、`DecodeSnapshotRecord`（2510）、`validateExpectedSnapshotConfig`（993）与既有拒绝/配置测试全部通过；`TestSaveAndLoadSnapshotFile`、`TestSnapshotRejectsMissingStartupConfig`（6 子测试）、`TestSnapshotLegacyFormatRequiresConfigStillClassified`、`TestSnapshotCXS3RoundTripAndDeterminism`、`TestSnapshotCXS3Rejections` 通过 | 符合 |
| `LoadSnapshotFile` `os.Stat` 预检查 | `ledger/snapshot.go:2632-2650`：`validateExpectedSnapshotConfig` 在最前（2633-2635），然后 `os.Stat`（2636-2639）并检查 `info.Size() > MaxSnapshotFileSize`（2640-2642，`ErrSnapshotTooLarge`），再 `os.ReadFile` 并保留 `len(data) > MaxSnapshotFileSize` 复核（2643-2649）；`TestStage36LoadSnapshotStatSizePrecheck` 验证稀疏 Max+1 返回 `ErrSnapshotTooLarge`、非法配置先于 stat 返回 `ErrSnapshotInvalidConfig`、缺失文件仍 `os.ErrNotExist`；授权记录明确将 `os.Stat` 列为可选批准项且 P3-D2/D3 已登记 | 符合（测试强度见 MINOR-2） |
| 既有 `ErrSnapshot*` 分类/测试保持 | 旧 `ErrSnapshotLegacyFormat`/`ErrSnapshotTooLarge`/`ErrSnapshotInvalidConfig` 等 sentinel 未变；既有测试通过；`LoadSnapshotFile` 缺失文件错误由 `os.ReadFile` 前移为 `os.Stat` 的 `*PathError`（Op=stat），仍可由 `errors.Is(os.ErrNotExist)` 判定，错误文本前缀 `stat` 属可观察细节但不改分类语义 | 符合 |

### 4.4 V2 §9.3 P3 测试覆盖对照

| V2 §9.3 测试项（Snapshot 生命周期/Close） | 独立核实测试 | 覆盖判定 |
|---|---|---|
| 空状态 Save 返回 `ErrSnapshotEmptyState`/`ledger.ErrSnapshotInvalidState` 且不建文件 | `TestStage36SnapshotEmptyStateRejected`（snapshot_test.go:19-32） | PASS |
| Close 等待进行中 Save（Engine `saveSnapshotFn` gate 阻塞） | `TestStage36SnapshotCloseWaitsInProgressSave`（422-487） | PASS |
| 等待中 Save 获锁复查 closing 返回 `ErrEngineClosed` 且不写文件 | `TestStage36SnapshotQueuedSaveAfterCloseReturnsClosed`（489-557）+ `SaveSnapshot` 双重检查 | PASS（时序确定性 MINOR-1） |
| Close 完成后 Save 返回 closed | `TestStage36SnapshotSaveAfterCloseReturnsClosed`（165-180）、`TestStage36SnapshotCloseIdempotentErrorAggregationAndLockRelease`（872-879） | PASS |
| 多 Save 串行且后完成状态不早于先完成 | `TestStage36SnapshotConcurrentSavesSerialized`（219-273）、`TestStage36SnapshotConcurrentSavesNewestWins`（559-649） | PASS |
| Save 不阻塞写命令 | `TestStage36SnapshotBlockedDoesNotBlockCommands`（114-163）、`TestStage36SnapshotDoesNotBlockCommands`（651-700） | PASS |
| 失败不破坏旧 Snapshot/在线状态 | `TestStage36SnapshotFailureKeepsOldSnapshotAndState`（66-112） | PASS |
| 临时文件清理 / rename 前旧 Snapshot 字节不变 / rename 后目录 fsync 失败 sentinel 且不删新文件 | `TestStage36SnapshotFaultInjection` 10 子测试（ledger/snapshot_test.go:398-638） | PASS |
| Engine 注入：替换 `e.saveSnapshotFn`、持 `lifecycleMu` 期间不持 `mu`/命令锁、defer 恢复、不并行 | 测试注入各用例均 defer 恢复；`TestStage36SnapshotDoesNotBlockCommands`/`Close` 测试证明 Save 阻塞期间命令与 Close 的 `mu` 路径可进展；无 `t.Parallel` | PASS |
| Close 排空已入队命令（含查询）后等待 Snapshot 再关闭 WAL | `TestStage36SnapshotCloseQueuedCommandsThenWAL`（727-837） | PASS |
| 旧 c9 “Close must not wait” 断言不保留 | 仓库无该断言文件；`TestStage36SnapshotCloseWaitsInProgressSave` 断言相反语义 | PASS |
| DEC-06 fail-stop 后 Save 与恢复 | `TestStage36SnapshotSavesLastPublishedAfterFailStop` + `TestStage36SnapshotAfterFailStopRecoversViaWALIncremental` | PASS |
| `ErrSnapshotDirSyncUncertain` 经 Engine 包装可判定且不 fail-stop | `TestStage36SnapshotDirSyncUncertainPropagatesAndDoesNotFailStop`（702-725） | PASS |
| `LoadSnapshotFile` `os.Stat` 预检查 | `TestStage36LoadSnapshotStatSizePrecheck`（ledger/snapshot_test.go:640-666） | PASS（测试强度 MINOR-2） |
| Close 幂等/错误聚合/WAL 锁释放 | `TestStage36SnapshotCloseIdempotentErrorAggregationAndLockRelease`（839-879） | PASS |
| 既有 CXS3 往返/边界/拒绝/配置/旧格式回归 | 既有 ledger snapshot 测试全量通过 | PASS |

---

## 5. P3-D2/D3 报告一致性与诚实性核查

- **P3-D2 实施报告**：实现描述与源码逐项对应（`lifecycleMu`/`closing`、双重检查、空状态双 sentinel、nil 函数、Close 顺序、run defer、DEC-03 sentinel/注入、stat 预检查均可在源码定位）；文件清单与 mtime 窗口一致；未声称已验收/Commit/Push；未声称 P5/P6/FZ 完成；未修复 P2 6 项 MINOR。
- **P3-D3 测试报告**：独立复跑 `go test -count=1 ./...`、`-race -count=1`、`go vet`、覆盖率、定向 17 项 Engine P3 测试、定向 Ledger P3 测试结果与其记录一致（耗时略有正常波动）；覆盖率 78.7%/65.9% 一致；未观察到 FAIL/SKIP；正确标注故障注入级别（Engine 实例字段 / ledger 包内 vars / 测试包装 WAL / 真实 OS 稀疏文件），明确不冒充真实 syscall/磁盘/断电故障；P5/P6/FZ/断电/网络文件系统 `UNKNOWN` 标注完整。
- **独立补充**：除 P3-D3 报告所列命令外，本次额外执行 `-race -count=20` 重复运行 P3 测试，全部通过；未发现测试伪造/跳过/弱化既有有效断言的证据。
- **报告表述轻微瑕疵（非阻塞，INFO-1）**：P3-D2“约 89 项”与实测写入前 89 项一致；P3-D2/§3.4 描述 `SaveSnapshotFile` “rename 前失败清理临时文件”在 `snapshotRemove` 自身失败时临时文件会保留（`cleanup_remove_failure_preserves_primary_error` 已明确覆盖并接受 best-effort），属措辞可更精确而非实现缺陷。

---

## 6. 问题清单

### 6.1 BLOCKER / MAJOR

**无（0 BLOCKER / 0 MAJOR）。** 未发现正确性、并发/锁顺序、持久化、安全、范围越权或测试造假级缺陷。

### 6.2 MINOR（非阻塞，建议后续改进）

| 编号 | 严重度 | 问题 | 证据 | 影响 | 建议 |
|---|---|---|---|---|---|
| `PE-S36-INT-P3-IR-MINOR-01` | MINOR | 两个并发测试依赖 `runtime.Gosched` 循环让步而非确定性 barrier，无法严格保证第二个 goroutine 在 Close 置位/首次 Save 释放前已阻塞在 `lifecycleMu`；特别在 `TestStage36SnapshotQueuedSaveAfterCloseReturnsClosed` 中，若调度延迟，第二个 Save 会在入口第一次 `closing.Load()` 即返回 `ErrEngineClosed`，测试仍通过但未覆盖“获锁后复查 closing 返回 closed”的关键分支 | `engine/snapshot_test.go:513-527`（save2Started + 1000 次 `runtime.Gosched`）、`:608-619`（并发 Save 测试同样使用 `runtime.Gosched`）；`engine/snapshot.go:27-34` 双重检查 | 当前代码正确且 `-race -count=20` 稳定通过；但未来重构可能使该测试失去对排队 Save 复查分支的约束力（非 sleep/随机，未违反 V2 §9.1 明文） | 后续可在不改变生产接口的前提下增加可观测同步点/包装（例如用可控包装捕获进入入口）或补充确定性测试；本阶段不阻塞验收 |
| `PE-S36-INT-P3-IR-MINOR-02` | MINOR | `TestStage36LoadSnapshotStatSizePrecheck` 仅断言稀疏 `MaxSnapshotFileSize+1` 文件返回 `ErrSnapshotTooLarge`；即使缺少 `os.Stat` 预检查、仅由读取后的长度复核返回同样 sentinel，该测试也会通过，因此测试本身不能证明“先 stat 拒绝、不读入内存” | `ledger/snapshot_test.go:640-666`；源码实际顺序确认 `ledger/snapshot.go:2633-2650`（配置校验→`os.Stat`→读→长度复核） | 实现正确（源码顺序明确）；测试对 V2 §7.3“先拒绝且不读入内存”的证明力弱于表述 | 后续若需强证明，可增加包内读函数注入点或对超大文件配合不可读权限/特殊夹具区分 stat 与 read 路径；属测试增强，非代码缺陷 |

### 6.3 INFO（观察/说明，不阻塞）

| 编号 | 严重度 | 事项 | 证据/说明 |
|---|---|---|---|
| `PE-S36-INT-P3-IR-INFO-01` | INFO | P3-D2 对清理语义的措辞可更精确（`snapshotRemove` 失败时临时文件残留，返回主错误） | `ledger/snapshot.go:2589-2607` 中 `cleanup` 忽略 remove 错误；`ledger/snapshot_test.go:515-550` 明确验证并接受 best-effort 清理；不违反 V2/DEC-03 |
| `PE-S36-INT-P3-IR-INFO-02` | INFO | 注入 vars 比 V2 §7.3 列举项多出 `snapshotOpenDir`/`snapshotCloseDir`（Unexported） | `ledger/snapshot.go:2553-2566`；用于覆盖 DEC-03 要求的 rename 后目录 open/close 失败；均默认真实 `os.Open`/`(*os.File).Close`，P3 授权“包内文件阶段故障注入点”覆盖，P3-D2/D3 已明确登记；无导出 API 变化 |
| `PE-S36-INT-P3-IR-INFO-03` | INFO | `docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md` 在 12:45:27 被更新（P3-D4 `IN_PROGRESS`），时间晚于 P3-D2/D3 且位于实施白名单外 | 文件 mtime 12:45:27；内容为 P3-D4 审查任务启动标记；author=UNKNOWN（文件系统无法确认），推断由 Maintainer/team-lead 进行；未发现 P3 实现者对 Manifest 的写入证据；记录为方法限制，不影响 P3 代码/报告结论 |
| `PE-S36-INT-P3-IR-INFO-04` | INFO | 防御性边界观察：若调用方违反约定传入已关闭的 `Reply` channel，`deliver` 发送会 panic 触发 `run()` 顶层 recover 退出且 `done` 关闭；此后若在 Close 前把 1024 缓冲 `cmds` 填满，`Enqueue` 持 `mu.RLock` 阻塞在发送，`CloseWithError` 等待 `mu.Lock` 可能无法关闭 `stop`（需先于 Close 发生大量非法调用） | `engine/engine.go:536-544`（`deliver`）、`:299-308`（run recover）、`:442-460`（Enqueue 持 RLock）、`:115`（`cmds` 缓冲 1024）；正常 `Submit` 自行创建缓冲 channel，生产 HTTP 路径不传外部关闭 channel；属既有架构边界、非 P3 新增路径，且不在 V2 P3 验收项；记录供未来防御性加固参考（例如在 run defer 中同时关闭 stop/置 closed），不影响本阶段结论 |

---

## 7. 测试与未覆盖项分类

| 类别 | 状态 | 说明 |
|---|---|---|
| P3 生命周期/Close/并发/失败/恢复/DEC-03 定向测试 | **PASS** | 独立执行并通过（见 §2.2）；含 17 项 Engine 目标测试、Recovery 交互测试、10 项 ledger 故障注入子测试、stat 预检查、6 项配置 fail-closed 子测试 |
| 全量测试（`-count=1`）与竞态（`-race -count=1`） | **PASS** | root/domain/engine/ledger/matching/wal 全包 ok，无 FAIL/SKIP；`-race -count=20` 定向重复通过 |
| `go vet` / `gofmt` / `git diff --check` | **PASS** | 均 exit 0，无输出 |
| 覆盖率观察值 | **PASS（观察值）** | engine 78.7%、ledger 65.9%；仅作参考，不等价于 FZ 验收 |
| `DEC-03` sentinel 与目录 open/sync/close 失败 | **PASS（函数变量注入级别）** | 仅证明函数变量级注入下错误链/保留文件/不报成功；不证明真实 syscall/文件系统/磁盘错误 |
| `DEC-06` fail-stop 后保存与重启增量恢复 | **PASS（接口包装级注入 + 真实严格 WAL/Snapshot 重启）** | `instrumentedWAL.appendSeqDiff` 包装注入；不证明真实断电 |
| P5（旧路径退场/旧 WAL 删除与测试迁移） | **NOT COVERED** | 不在 P3 授权范围；P3 未执行 |
| P6（FZ-01～FZ-11 最终验收矩阵/固定种子 Reference 最终复跑） | **NOT COVERED** | 不在 P3 授权范围；整体 `go test ./...` 不替代逐项 FZ 证据 |
| HTTP/Server 新 P3 端到端关闭顺序 | **NOT COVERED（P3）** | P3 未修改 `main.go`/`server.go`；既有 root P4 测试全量通过，但 P3 未新增 HTTP 级关闭测试 |
| 真实 syscall 错误/磁盘错误/硬件缓存丢失/真实断电/OS 崩溃持久化可见性 | **UNKNOWN** | 故障注入/重命名/目录 fsync 失败测试不证明断电安全；新/旧 Snapshot 在真实崩溃后可见性取决于文件系统，保持 `UNKNOWN` |
| 网络/共享文件系统 `flock`/rename/目录 fsync 语义 | **UNKNOWN** | 本地测试无法证明 |
| Go 调度下穷举并发交错 | **UNKNOWN** | 已用 gate/channel/stop 同步覆盖关键路径并做 20 次 race 重复；无法穷举所有交错 |

---

## 8. 独立性、限制与最终声明

- **独立性**：本审查由未参与 P3 实施、V2/V1 设计、P1/P2/P4 实现与审查的独立 Reviewer agent（`reviewer-p3`）完成；仅依据授权范围内的只读输入与独立执行的命令形成结论。未接受实现者对结论的预设。
- **限制**：
  1. 工作区为未提交脏工作区且 P3 在既有 P2 成果上叠加，`ledger/snapshot.go`/`ledger/snapshot_test.go`/`engine/recovery_test.go` 为未跟踪文件，无法用 Git 获得 P2→P3 逐行补丁；P3 范围判定依赖授权后 mtime 窗口、源码内容与报告交叉核对（结论仍可由当前源码与测试直接验证）。
  2. 文件系统 mtime 不能证明写入者身份；Manifest 12:45:27 更新归因标记为 `UNKNOWN`（推断 Maintainer）。
  3. 测试使用包内/实例字段/接口包装级故障注入，不等价于真实 syscall/磁盘/断电故障；真实断电与文件系统崩溃可见性保持 `UNKNOWN`。
  4. 未执行 P5/P6/FZ 最终逐项验证、未执行 HTTP 新 P3 端到端测试、未执行真实断电或 SIGKILL 新增 P3 测试（P3 范围不要求）。
- **交付声明**：本报告是 `PE-S36-INT-P3-IR-001` Rev 1 的唯一交付物；仅创建/写入本文件，未修改任何生产/测试/报告/设计/决策/Manifest 文件，未执行 Git 写操作，未删除/覆盖任何既有文件。本报告 `PASS` **不构成 P3-D5 用户验收，不授权 P5/P6，不构成 Commit/Push/合并/部署或 Stage 3.6 整体验收**；下一步须由用户按流程决定是否验收 P3 及是否授权后续阶段。
