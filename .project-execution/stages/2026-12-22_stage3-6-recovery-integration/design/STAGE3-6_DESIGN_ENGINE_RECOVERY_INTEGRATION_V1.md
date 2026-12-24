# STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V1.md — Stage 3.6 剩余集成设计（Engine / HTTP / Recovery / 管理 Planner / FZ）

> **文档性质**：**PRE-IMPLEMENTATION DESIGN / DESIGN ONLY（事前设计，仅设计）**
>
> - **Task ID / Revision**：`PE-S36-INT-001` / `Rev 1`（仅对本版本输入与授权范围有效；输入或范围变化须由 Maintainer 更新任务后重新审查）。
> - **产物 ID**：`N-D1`（见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §7）。
> - **编写日期**：2026-12-23；授权依据：用户 2026-12-22「重新载入，然后继续任务」「继续 继续」与 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_REMEDIATION_CONTINUE_V1.md`（`DR-STAGE3-6-REM-CONTINUE-2026-12-22`）。
> - **输入 Git 版本**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区（保留原状）。
> - **范围限制**：本轮仅允许只读检查仓库并创建/写入本文件；未修改任何生产代码、测试代码或其他文档；未执行任何 Git 写操作（Commit/Push/Reset/Checkout/Stash/修改索引）；未执行篡改性命令。
> - **授权声明**：**本文档不构成实施、验收、Commit、Push、合并、部署或修改规格的授权。** 所有未来代码改动、测试改动、基线记录与范围外文件处理均须另行获得用户明确授权。
> - **权威输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（下称“规格”）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md`（D3 审查，下称“D3”）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md` / `..._DESIGN_REVIEW.md` / `..._IMPLEMENTATION_REPORT.md` / `..._IMPLEMENTATION_REVIEW.md`（M-D1～M-D5，下称“整改成果”）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`（ADR-022 等）。
> - **诚实性声明**：本文提到的未来测试名、验收证据、命令均为实施后的目标要求，不是已通过结果；当前 FZ 状态仍为 `NOT COVERED`，真实断电/硬件缓存丢失语义仍为 `UNKNOWN`。

---

## 1. 目标、非目标与本文覆盖范围

### 1.1 目标

在既定规格与已通过的整改基线（`MAJOR-01`～`MAJOR-07`、`MINOR-03`，M-D5 `PASS`）之上，为 `BLOCKER-01`～`BLOCKER-06` 产出可实施、可独立审查、可分阶段授权的完整事前设计，覆盖：

| BLOCKER | 本文对应设计章节 |
|---|---|
| `BLOCKER-01` Engine/HTTP/Recovery 迁移 | §5、§6、§7、§10 |
| `BLOCKER-02` 幂等运行时语义 | §5.3、§5.4、§9 |
| `BLOCKER-03` 严格启动恢复与旧路径退场 | §7.1～§7.3、§7.5、§8 |
| `BLOCKER-04` Snapshot 生命周期锁与 Close 语义 | §7.4、§7.6、§9 |
| `BLOCKER-05` FZ-01～FZ-11 与最终验证 | §9、§10 |
| `BLOCKER-06` 管理/模拟入账/资金模式 Planner 与 10 类 CommandType Engine API | §4、§5.2、§5.5 |

同时明确 `MAJOR-08`（范围外文件）保持现状、不修改不追认。

### 1.2 非目标（本文不解决，也不得在实施中顺带解决）

1. 不实现 Stage 3.5 → Stage 3.6 旧 WAL/旧 Snapshot/旧 domain 数据迁移或兼容读取（ADR-022）；旧数据仅识别并拒绝，不删除/截断/覆盖。
2. 不证明真实断电/硬件缓存丢失语义（保持 `UNKNOWN`）；SIGKILL 仅证明进程崩溃。
3. 不新增外部交易业务功能、真实资金接入或新的 HTTP 管理路由（管理命令仅通过 Engine 内部 API）。
4. 不修改 `README.md`、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 删除状态、既有 `docs/*`（除非用户另行逐项书面授权）。
5. 不修改本设计之外的规格文本；若发现规格与代码/整改冲突，在 §11 登记 `UNKNOWN`/待决项，不擅自改规格。
6. 不执行 Commit、Push、合并、部署，不授予实施授权。

---

## 2. 输入基线、实际只读检查结果与现状差距评估

### 2.1 本轮实际执行的只读命令与结果

以下命令由本 Design agent 在 `/data/workspace/crypt-exchange` 实际执行（只读；执行日期 2026-12-23）：

| 命令 | 实际结果 |
|---|---|
| `git branch --show-current` / `git rev-parse HEAD` | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556` |
| `git status --short` | 44 项：23 个已跟踪 `M` + 2 个已跟踪删除 `D`（`orderbook/orderbook.go`、`orderbook/orderbook_test.go`）+ 19 个未跟踪条目（含 8 个既有 `docs/STAGE3_6_*` 文档、`docs/stages/` 决策记录、`ledger/{batch_validation,batch_validation_test,cursor,idempotency,idempotency_test,snapshot,snapshot_test}.go`、`wal/{open_strict,open_strict_test}.go`）。本表为创建本文档之前的时点；创建本文后新增本文件这一未跟踪项，未修改其他文件。 |
| `git diff --stat` | `25 files changed, 2451 insertions(+), 2293 deletions(-)`（含实施前既有未提交 WIP 与整改成果，非单一任务增量口径） |
| `git diff --check` | 无输出，exit 0 |
| `go test -count=1 ./...` | exit 0；`ok`：root `0.418s`、`domain 0.006s`、`engine 2.011s`、`ledger 0.066s`、`matching 0.013s`、`wal 0.415s`（当前旧在线路径与低层新代码并存状态下的既有测试通过） |
| `go vet ./...` | 无输出，exit 0 |
| `grep -rn 'TestStage36FZ' --include='*.go' .` | 无匹配（FZ-01～FZ-11 目标测试不存在） |

**本轮未执行、未声称执行**：`go test -race -count=1 ./...`、覆盖率、`gofmt`、FZ-01～FZ-11 目标测试、SIGKILL 子进程测试、故障注入测试、固定种子模型测试、真实断电/OS/磁盘故障测试、任何 Git 写操作、任何代码修改。D3/M-D5 报告中的历史测试结果仅作为历史证据引用。

### 2.2 当前实际代码现状与差距（基于源码，不依赖文档转述）

| 维度 | 当前事实 | 关键证据 | 与规格目标差距 |
|---|---|---|---|
| 在线 Engine 状态 | 仍为 `domain.StateStore`（`Engine.state atomic.Pointer[domain.StateStore]`）；查询/下单/撤单仍走旧 domain 事件模型 | `engine/engine.go:135-145,206-220,264-296`、`engine/execution.go:294-426,704-787,789-859` | 规格 §5.1 要求在线状态 `*ledger.StateStore`、全部 10 类 CommandType 经单 schema Planner/Apply；未实现 |
| Engine 持久化/提交 | `walHandle` 仍要求 `Append(domain.EventBatch)`；`openEngineWithMarketSpecs` 调 `wal.Open`；`commitBatch` 先 `wal.Append(batch)` 再 `Apply` 再发布 | `engine/persistence.go:15-21,49`、`engine/execution.go:218-242` | 规格 §5.2 要求 `OpenStrict`、Planner→`ledger.ApplyBatch` Candidate→`AppendExpected`→核对序号→原子发布同一 Candidate；当前旧路径顺序违反“先 Apply 后 WAL”和 fail-stop 语义 |
| 旧 Snapshot | `SnapshotMagic = "CXSN"`；旧 `snapshotPayload` 仅保存订单/成交/簿/idempotency 等 domain 子集；`SaveSnapshot` 使用 `snapshotMu`；无 `lifecycleMu`/`closing` | `engine/snapshot.go:17-33,52-118,169-189,382-634`、`engine/engine.go:145` | 规格 §6.1/§6.2 要求 `CXS3` 全量 ledger Snapshot、生命周期锁、Close 等待/线性化；未实现 |
| 启动恢复 | 旧 `loadStartupState` 加载 CXSN + `replayWALFrom` 用 `domain.StateStore.ApplyBatch`；无 `OpenStrict`/`CXS3`/WAL 记录 S 边界/前缀缺口/增量 S+1/Full Replay 对比 | `engine/persistence.go:98-152` | 规格 §6.3 严格恢复编排未实现 |
| 幂等运行时 | 旧 Engine 在 `domain.StateStore.LocalIdempotency` 读写旧 hash；无单写者新 Index Lookup/重放/冲突协议；旧 `hashPlaceRequest` 与规格 §4.2 RequestHash 编码不同 | `engine/execution.go:148-205,326-338,712-727` | 规格 §4.2/§5.2 的永久 IdempotencyIndex、同 Key/Hash 重放、冲突拒绝、并发同 Key 单 WAL/单 Apply 未实现；`ledger.ApplyBatch` 对已有 Key 一律拒绝（`ledger/batch_validation.go:70-76`）是无 Engine Lookup 时的现状 |
| 管理/模拟入账/资金模式 Planner | `matching` 仅 `PlanLimit`/`PlanMarket`/`PlanCancel`（`matching/planner.go:912-997`），无 7 类非订单 Planner | `matching/planner.go` 导出清单 | `BLOCKER-06` 未实现 |
| HTTP/Server | `main.go` 使用 `domain.*`、`engine.MarketSpecFor`、旧 `engine.Command`；无 `accountId`/`clientOrderId`/`X-Account-ID`/`X-Client-ID`/`X-Request-ID`/`Idempotency-Key` 必填校验；`runServer` 先 `MkdirAll` 再打开 WAL | `main.go:12-13,52-58,73-84,122-205,269-300`、`server.go:31-54,59-88` | 规格 §5.3 新契约与 400 前置拒绝未实现 |
| 旧路径退场 | `wal.Open`（旧 `.lock`+数据 fd 锁过渡入口）、`wal.Append(domain.EventBatch)`、旧 `encodePayload`/`decodePayload`、旧 `scanFile` 截断路径、旧 `engine` CXSN 代码全部仍存在且被旧 Engine/测试调用 | `wal/wal.go:67-176,441-536`、`wal/codec.go:2875-...`、`engine/persistence.go:49`、`engine/snapshot.go:433-634` | 规格 §5.2/§6.3/§6.4 要求旧在线路径/Runtime 不再可达并移除或隔离；未实现 |
| 已整改低层能力（可用基线） | `Cursors`、`IdempotencyIndex`、10 类 RequestHash、`NewGenesisState`（显式 markets/max）、`CXS3` 严格编解码/fail-closed 配置校验、`ApplyBatch` 信封/游标/结果/Index 持久化、`OpenStrict` 同 fd 锁/严格扫描/错误分类/失败清理/SnapshotValidator、`CommandMeta`/Cursors 只读校验、`clientOrderId` 全链路校验、旧 Reservation 载体拒绝 | `ledger/cursor.go:10-130`、`ledger/idempotency.go:125-239`、`ledger/market.go:45-66`、`ledger/apply.go:12-82`、`ledger/batch_validation.go:11-466`、`ledger/snapshot.go:302,998,2503,2548,2601`、`wal/open_strict.go:73-237`、`wal/wal.go:538-625`、`matching/planner.go:23-167,344-410`、`ledger/order.go:57-62,15` | 主体完成并获 M-D5 `PASS`；但无生产调用方，仍为“孤岛” |

### 2.3 已审查整改成果（必须遵循、不得回退）

以下决议已由 M-D2/M-D5 审查通过，本设计以及未来实施**不得违反或放宽**：

1. **`MAJOR-01` 锁目标**：`OpenStrict` 保持同数据 fd 排他锁/同 fd 扫描/同 fd 追加且不创建 `.lock`；旧 `wal.Open` 在保留 `.lock` 的同时额外锁数据 fd。两者当前互斥；但在 Stage 3.6 完成后旧入口须退场（§7.5），不得新增旧入口调用方。
2. **`MAJOR-02` `clientOrderId`**：统一 1..64 字节 ASCII 可见字符 `0x21..0x7E`，严格 Codec、Apply、Order 静态记录与 Snapshot/Replay 同步校验；实现 `wal.ValidClientOrderID` 为唯一字符集来源。
3. **`MAJOR-03` Snapshot 配置 fail-closed**：`DecodeSnapshotPayload`/`DecodeSnapshotRecord`/`LoadSnapshotFile` 必须显式传入非空 `expectedMarkets` 与非零 `expectedMaxIdempotencyEntries`，缺失/非法返回 `ErrSnapshotInvalidConfig`；禁止恢复 nil/0 跳过分支。
4. **`MAJOR-04` Planner 元数据契约**：`matching.CommandMeta` 是订单命令唯一元数据来源；Planner 拒绝零/不匹配 `RequestHash`（`ErrInvalidCommandMeta`/`ErrRequestHashMismatch`），只读校验 `state.Cursors.ValidateState` 与输入序列/ID（`ErrCursorMismatch`），不修改状态、不自动回填 Hash；`OriginalResponseSummary` 按规格确定性派生。
5. **`MAJOR-05` Genesis/市场**：`NewGenesisState(markets []MarketBinding, maxIdempotencyEntries uint64)` 为唯一公开市场构造入口；`AddMarket` 已移除；结构校验与运行时资产 ACTIVE 校验保持拆分；发布后禁止市场配置变更；WAL 中不得有市场变更事件。
6. **`MAJOR-06` 旧 Reservation 载体**：旧两事件（`JournalPosted` + `Reservation*`）载体的拒绝由 `ErrLegacyReservationCarrier`（包装 `ErrInvalidBatch`）在事件集合前置校验触发；不得重新引入兼容分支。
7. **`MAJOR-07`/`MINOR-03` 严格 WAL 打开**：`OpenStrict` 错误分类矩阵（`ErrLegacyWALFormat`/`ErrUnsupportedWALFormat`/`ErrCorruptWAL`/`ErrLegacySnapshotFormat`/`ErrUnsupportedSnapshotFormat`/`ErrUnexpectedDataDirEntry`/`ErrSnapshotValidationRequired` 等）、失败路径目录/字节不变（除已记录的 `ErrLocked` 并发例外）、严格扫描无 `allowTruncate`/截断分支、`SnapshotValidator` 在持 WAL 锁期间调用。
8. **Snapshot 键顺序裁定（`INFO-REM-02`）**：编码确定性强制；解码接受任意合法对象键顺序但拒绝重复 key/未知字段/缺字段/类型/排序/尾随 token；重新编码必须输出规范确定性字节。

### 2.4 `BLOCKER` 与 `MAJOR-08` 状态判定

| 编号 | 当前状态（本设计开始前） | 证据 | N-D1 设计关闭方式 |
|---|---|---|---|
| `BLOCKER-01` | 开放（未实现） | 见 §2.2 前四行 | §5、§6、§7 |
| `BLOCKER-02` | 开放（未实现） | 见 §2.2 幂等运行时 | §5.3、§5.4 |
| `BLOCKER-03` | 开放（部分低层已整改；编排未实现） | §2.2 启动恢复/旧路径 | §7.1～§7.3、§7.5 |
| `BLOCKER-04` | 开放（未实现） | §2.2 旧 Snapshot 生命周期 | §7.4、§7.6 |
| `BLOCKER-05` | 开放（全部 `NOT COVERED`） | grep 无 `TestStage36FZ` | §9、§10 |
| `BLOCKER-06` | 开放（未实现） | `matching/planner.go` 仅 3 个公开 Plan 函数 | §4、§5.2、§5.5 |
| `MAJOR-08` | 未决（保留现状，待用户逐项确认授权） | 44 项脏工作区含范围外文件；D4 决定保留现状 | 本设计不修改、不追认；§3.5 明确禁止列表 |

### 2.5 需要显式登记的设计冲突、风险与解释点（不擅自改规格）

1. **旧 Engine 测试与规格目标冲突**：现有 `engine/*_test.go`、`main_test.go`、`main_stage2_3_2_test.go`、`server_test.go` 大量直接依赖 `domain.StateStore`、`domain.EventBatch`、`CXSN`、`SnapshotMagic`、`Close must not wait for SaveSnapshot`（`engine/snapshot_stage236c_c9_test.go:294-305`）、空状态 `SaveSnapshot` 成功（`engine/snapshot_test.go:117`）以及无需账户/资产/资金模式即可下单。规格 §5.1/§5.2/§6.2/§6.3 与这些旧断言直接冲突；本设计按规格要求制定测试重写/退役策略（§3.5、§9.4），**不保留旧断言**。
2. **`SnapshotValidator` 签名边界**：现整改成果的 `wal.SnapshotValidator` 只接收 `(snapshotPath string, walLastSequence uint64)`（`wal/open_strict.go:29-44`），无法在回调内看到 WAL 记录 S 的 `CommandSequence`/末尾 `EventSequence`。本设计不擅自修改该签名（保持 M-D5 已验证的 API 与测试），改为：回调内调用 `ledger.LoadSnapshotFile` 完成 Snapshot 自身严格校验并捕获状态；`OpenStrict` 返回后、Engine 启动循环之前，仍在该 WAL 实例持有排他锁期间读取 `ReadAllRecords()` 完成 S 边界/前缀/增量校验。执行顺序仍满足规格 §6.3“恢复期间持有排他锁”，且不破坏 M-D5 测试。
3. **默认市场与业务开通语义**：规格要求 Genesis 初始化为空 Accounts/Assets，订单/模拟入账/资金模式依赖已创建且 ACTIVE 的账户/资产与 Funds 模式开启；而现有 `main.go` 以默认 `ETH` 市场直接接受 HTTP 下单。规格 §5.1 明确管理类命令只通过 Engine 内部 API，不新增 HTTP 路由。因此全新数据目录启动后，HTTP 下单在未通过内部 API 完成账户/资产/资金模式初始化前将确定性拒绝（400）。默认 `MarketBinding`（如 `ETH` 的 Base/Quote AssetID）与生产运营开通流程需用户决定（§3.3 `DEC-01`）。
4. **规格 §8 文件清单与新文件**：实现管理 Planner、Engine 管理分支、恢复编排时，若新增 `matching/management_planner.go`、`engine/management.go`、`engine/recovery.go` 等文件，属于规格 §8 清单的扩展。本设计在 §3.5 显式列出并标为需 N-D2/用户批准的白名单扩展；不批准则必须压缩进规格列出的既有文件（`matching/planner.go`、`engine/execution.go`、`engine/persistence.go`）。设计推荐独立文件以保持可审查性，但不将其视为已授权。
5. **旧路径“移除”与整改测试的过渡**：M-D5 的 `TestOpenStrictRejectsLegacyOpenLock` 等测试依赖旧 `wal.Open` 仍存在（整改设计 §4.1 明确旧入口过渡保留）。Stage 3.6 目标要求旧在线路径退场；若采用“移除”而非“仅隔离”，这些测试必须同步移除/改写为旧格式 fixture 测试（§7.5、§9.4）。这属于 BLOCKER-03 的既定收口，不与整改设计冲突，但必须记录。
6. **当前工作区已含旧 Engine 行为与整改成果并行**；按 D4/M-D5 不执行 Git 回退，不修改既有 WIP；实施时必须先完成新 Engine/测试迁移再移除旧路径，避免中间状态破坏引用。
7. **`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` §8 列有 `wal/schema.go`**，但当前 schema DTO 字段与规格一致，无需新增字段/枚举；本设计预计不改 `wal/schema.go`，若实施发现必须改 schema 字段须停止并报告。

---

## 3. 范围、待决项、实施阶段与文件白名单

### 3.1 目标范围（未来实施，须另行授权）

- `matching`：新增 7 类非订单命令确定性 Planner（Account/Asset/FundsMode/SimulatedCredit），共享 `CommandMeta`/Cursor/RequestHash 校验；不修改 Ledger 规则为 Planner 服务。
- `engine`：在线状态切换为 `*ledger.StateStore`；单写者 10 类 CommandType + GetBook 查询；幂等 Lookup/Replay/Conflict/永久保留/容量准入；Planner→Candidate Apply→AppendExpected→序号核对→原子发布；fail-stop；管理命令内部 API；只读查询快照；`lifecycleMu`/`closing` Snapshot 生命周期；严格启动恢复；旧路径退场。
- `main.go`/`server.go`：适配新 Engine、MarketBinding 精度、新必填元数据与 400 前置拒绝；保持路由、成功/错误响应结构兼容；启动/关闭流程。
- `wal`：`OpenStrict`/`AppendExpected`/`NextSequence`/`ReadAllRecords` 成为唯一在线/启动 WAL 路径；旧 `Open`/`Append(domain.EventBatch)`/旧 Codec/旧 `scanFile` 截断路径退场（移除或隔离，推荐移除导出在线入口）；严格错误分类与失败语义不回退。
- `ledger`：在已整改基线上做最小 API 增强（若需要导出只读 Lookup/恢复辅助与 Snapshot 故障注入点，须在白名单说明）；不改变 schema、持久化字段、Apply 纯函数语义。
- 测试：FZ-01～FZ-11 目标测试、Engine/HTTP/Recovery/Snapshot 生命周期/并发/子进程/故障注入/固定种子模型/Reference 测试；重写/迁移旧 Engine/HTTP/CXSN/domain 依赖测试；移除 `*_extra_test.go`（当前仓库无该命名，未来不得新增）。

### 3.2 明确非目标

遵照 §1.2；另不实现：多市场 HTTP 路由扩展、管理 HTTP 路由、账户/资产 HTTP 查询、真实运营部署编排、外部数据库或分布式共识。

### 3.3 需用户决定事项（本设计不代替决定）

| 编号 | 待决问题 | 推荐选项（供审查/用户选择） | 影响 |
|---|---|---|---|
| `DEC-01` | `main.go`/HTTP 的默认 Genesis 市场与账户/资产开通流程 | 推荐：默认配置 `Market="ETH", BaseAssetID="ETH", QuoteAssetID="USDT", PriceScale=100, QtyScale=100, TickSize=1, LotSize=1`；`EngineConfig{Markets, MaxIdempotencyEntries}` 显式配置；生产/测试通过 Engine 内部 API 依次 `CREATE_ACCOUNT`/`CREATE_ASSET`/`PREPARE_FUNDS_MODE`/`ACTIVATE_FUNDS_TRADING`/`SIMULATED_CREDIT` 完成开通；不新增 HTTP 管理路由、不在启动时自动写入业务事件 | 决定 HTTP 测试夹具、`main` 默认行为、运维启动前置步骤；无此决定则 HTTP 下单在空 Genesis 下必然业务拒绝 |
| `DEC-02` | 旧路径退场形态 | 推荐：从生产代码移除 `wal.Open`、`wal.Append(domain.EventBatch)`、`wal.ReadAll`/`ReadFrom`/`Scan`、旧 `encodePayload`/`decodePayload`、旧 `scanFile` 截断路径、旧 `engine` CXSN 编解码；保留 `domain` 包（含 decimal 工具）但禁止在线路径引用其 `StateStore`/`EventBatch`；旧 WAL fixture 仅在 `_test.go` 构造 | 决定 `wal/wal_test.go`、`wal/open_strict_test.go`、`wal/codec_test.go` 与旧 lock 互斥测试的迁移/删除范围 |
| `DEC-03` | `Snapshot` 目录 fsync 失败报告语义 | 推荐：`ledger` 增加可识别 sentinel/包装错误（如 `ErrSnapshotDirSyncUncertain`），`SaveSnapshot` 返回错误且不报成功；不清理已 rename 文件；启动可加载新或旧文件（UNKNOWN） | 决定错误类型断言与测试表达；不改变真实断电 UNKNOWN |
| `DEC-04` | HTTP 元数据优先级与旧错误状态兼容 | 推荐：POST 头与 body 同时提供且不同 → 400；仅头或仅 body 合法则采用；保留既有 `invalid order type` 417 与 `order not found` 400 错误结构；`accountId`/`clientOrderId`/幂等元数据缺失或非法统一 400；DELETE 的 `market` 使用首选/默认市场配置（当前 `ETH`），不为旧路由新增参数 | 决定旧 HTTP 客户端兼容测试与 400 映射表 |
| `DEC-05` | `OpenEngine(path)` 兼容默认配置 | 推荐：保留 `OpenEngine(path)` 作为显式默认配置包装（使用 `DEC-01` 默认 binding + `ledger.DefaultMaxIdempotencyEntries`）；新增 `OpenEngineWithConfig(path, EngineConfig)` 为规范入口，要求显式非空 `Markets` 与 `MaxIdempotencyEntries>=1`；不提供 nil/0 回退 | 决定公开 API 兼容面与 Genesis 配置可审计性 |
| `DEC-06` | 是否允许 fail-stop 后 `SaveSnapshot` 保存最后已发布状态 | 推荐：允许（只读捕获 published Candidate，不影响失败语义）；若要求 fail-stop 后拒绝保存，需明确错误 | 影响快照运维与测试 |
| `DEC-07` | 分阶段实施授权方式 | 推荐按 §3.4 P1→P6 分阶段分别授权/审查；用户也可一次性授权全部 P1～P6，但仍须独立审查与阶段验收 | 决定后续任务拆分与风险暴露 |
| `DEC-08` | 新增源文件白名单扩展 | 推荐批准 §3.5 中 `matching/management_planner.go`、`engine/management.go`、`engine/recovery.go` 及对应 `_test.go`；否则须并入规格 §8 原有文件 | 影响实现组织与审查粒度 |
| `DEC-09` | FZ 证据的 Commit 字段在未提交状态下如何记录 | 推荐：若用户未授权 Commit，证据表记录 `HEAD` + 工作区 diff 指纹（如 `git diff --binary | sha256sum`）并明确标 “Commit=UNVERIFIED_DUE_TO_NO_COMMIT”；不得伪造 Commit；若授权 Commit 后，在提交后补充 Commit SHA 并复跑基线 | 满足规格 §7.3 证据字段要求且不伪造 |

### 3.4 分阶段实施顺序与任务拆分（供授权，不授予授权）

每个阶段必须可单独审查/授权，不得一次性扩大风险；阶段完成后更新状态/证据（由后续授权任务允许）。

| 阶段 | 任务 ID 建议（Maintainer 分配） | 范围与交付 | 依赖 | 可独立验收标准 |
|---|---|---|---|---|
| P0 | 设计审查 | N-D1 本文件 → N-D2 独立审查 → 用户决定（含 §3.3） → 决策记录 | 本文 | 无 BLOCKER；决定记录 |
| P1 | `PE-S36-INT-P1` 管理与资金 Planner | `matching/management_planner.go`（新）+ `matching/management_planner_test.go`（新）；7 类命令确定性 GLOBAL Batch、`ManagementResult`、`AccountVersionChanges`、`RequestHash`/Cursors 校验；不接触 Engine/HTTP | P0 | 纯函数测试、状态不变、Apply 与 Planner 输出逐字段一致、无生产调用方回退 |
| P2 | `PE-S36-INT-P2` Engine 核心迁移与严格恢复 | `engine/engine.go`、`execution.go`、`management.go`（新）、`persistence.go`、`recovery.go`（新）、`snapshot.go`（最小 SaveSnapshot 接口/路径）；`ledger` 最小只读/恢复辅助（如需要）；对应 `engine/*_test.go` 重写；旧 Engine 测试迁移第一步 | P1 + P0 决定 | 单写者 10 类命令、Lookup/Replay、提交协议、严格启动恢复、管理 API；无旧 domain 在线状态；FZ-10/FZ-02/03/04/05/06/07/08/09/11 的 Engine 相关用例可运行 |
| P3 | `PE-S36-INT-P3` Snapshot 生命周期与 Close 语义 | `engine/snapshot.go`、`engine/engine.go`（`lifecycleMu`/`closing`/Close 顺序）、`engine/snapshot_test.go`、`engine/recovery_test.go`（快照/恢复交互）；`ledger/snapshot.go` 仅允许经批准的故障注入/错误标识增强 | P2 | 生命周期状态机、Close 等待进行中 Snapshot、等待中 Save 返回 closed、多 Save 线性化、空状态拒绝、CXS3 保存/加载、故障注入/清理 |
| P4 | `PE-S36-INT-P4` HTTP/Server 适配 | `main.go`、`server.go`、`main_test.go`、`server_test.go`；合并/重写 `main_stage2_3_2_test.go`; 新契约、UseNumber、400 前置、响应兼容、启动/关闭 | P2、P3 | HTTP 新契约与兼容边界、无幂等预检、响应丢失重试、关闭顺序 |
| P5 | `PE-S36-INT-P5` 旧路径退场与测试收口 | 若 `DEC-02` 选移除：`wal/wal.go`、`wal/codec.go`、`wal/open_strict.go`（仅注释/导出边界调整）、`wal/wal_test.go`、`wal/codec_test.go`、`wal/open_strict_test.go`；`engine` 旧 CXSN 测试文件退役/合并；`domain` 旧代码仅保留且不在线引用 | P2、P4 | FZ-01 旧在线路径不可达；无旧 `Open`/`Append(domain.EventBatch)`/`CXSN` 可达；旧格式仍识别拒绝且字节不变；全量测试 PASS |
| P6 | `PE-S36-INT-P6` FZ-01～FZ-11 最终验收与证据 | 各包目标测试集中总检、SIGKILL 子进程、故障注入分级、固定种子 Reference、race/vet/基线命令；证据记录（不修改既有 docs 除非授权，可由状态/验收任务授权） | P1～P5 | §10 验收标准逐项满足；未覆盖项如实标注 |

说明：FZ 目标测试的实现随相关阶段落位（例如 FZ-01 codec 在 P5 收口，FZ-10 在 P2/P3，FZ-06/07 在 P1/P2），P6 负责最终逐项复跑与证据矩阵，不允许以整体 `go test ./...` 替代逐项映射。

### 3.5 文件范围白名单、禁止列表与测试迁移

#### A. 未来实施允许修改/新增/删除的文件（扩展项须经 N-D2 与用户批准）

| 文件 | 动作 | 阶段 | 内容 |
|---|---|---|---|
| `matching/management_planner.go` | 新增 | P1 | 7 类非订单 Planner 与共享校验（具体 API 见 §4） |
| `matching/management_planner_test.go` | 新增 | P1 | Planner 正反例、确定性、状态不变、Hash/Cursor、Apply 对齐 |
| `engine/engine.go` | 修改 | P2/P3 | `*ledger.StateStore` 状态、`EngineConfig`、10 类 Command 类型/Args/Reply、`lifecycleMu`/`closing`、Close/Save 协调、查询快照 |
| `engine/execution.go` | 重写 | P2 | 单写者命令处理、幂等 Lookup/Replay、提交协议、order 命令调用 Planner、错误映射；删除旧 domain event builders/hash/attach |
| `engine/management.go` | 新增 | P2 | 7 类管理命令参数构造、调用管理 Planner、结果/回复转换 |
| `engine/persistence.go` | 重写 | P2 | `OpenEngineWithConfig`/`OpenEngine`、WAL handle 仅 strict API、启动恢复调用、fail-stop、ephemeral cleanup |
| `engine/recovery.go` | 新增 | P2 | 严格恢复编排（OpenStrict + SnapshotValidator 捕获 + WAL 记录 S/前缀/增量 S+1 + Full/Incremental 测试辅助） |
| `engine/snapshot.go` | 重写 | P2/P3 | CXS3 `SaveSnapshot`（`lifecycleMu`/`closing`）与 SnapshotPath；删除旧 CXSN 编解码；保留最小测试注入钩子（包内） |
| `main.go` | 修改 | P4 | 新 Engine 配置/实例精度、UseNumber、400 前置、响应兼容、启动关闭 |
| `server.go` | 修改 | P4 | 启动（不提前 `MkdirAll` 破坏无副作用失败）、关闭顺序、路由保持 |
| `wal/wal.go` | 修改 | P5 | `AppendExpected`/`NextSequence`/`ReadAllRecords`/`Close` 最终语义确认；按 `DEC-02` 移除旧 `Open`/`Append`/`ReadAll`/`ReadFrom`/`Scan`/`scanFile` 截断路径（或隔离，见 §7.5） |
| `wal/codec.go` | 修改 | P5（按 `DEC-02`） | 移除/隔离旧 `encodePayload`/`decodePayload` 旧 domain Codec；保留 strict Codec、`ValidClientOrderID`、`looksLikeLegacyDomainPayload` 所需只读识别（不调用旧 decoder） |
| `wal/open_strict.go` | 修改（有限） | P5 | 仅清理过渡注释/旧入口互斥注释；不改严格状态机、错误分类、`SnapshotValidator` 签名，除非 N-D2/用户明确批准 |
| `ledger/snapshot.go` | 修改（最小，需批准） | P3 | 仅当 `DEC-03` 要求：增加 `ErrSnapshotDirSyncUncertain` 包装、包内可注入失败测试点；不改变 CXS3 DTO/校验语义 |
| `ledger/idempotency.go` / `ledger/state.go` | 修改（最小，需批准） | P2 | 仅当需要：导出只读 `LookupIdempotency` 或恢复辅助；不得改变持久化字段/Clone 语义/校验规则 |
| `wal/schema.go` | 不改（除非列出并批准） | — | 当前 schema 已满足规格；若需变更即停止并报告 |
| `ledger/apply.go`、`ledger/order.go`、`ledger/batch_validation.go`、`ledger/market.go`、`ledger/cursor.go`、`ledger/journal.go`、`ledger/reservation.go`、`ledger/settlement.go`、`ledger/orderbook.go` | 原则上不改 | — | 整改基线不得回退；若发现必须修复的缺陷须单独报告并获扩围批准 |

#### B. 测试文件白名单与旧测试迁移策略（必须遵守 `a.go→a_test.go` 命名，不得新增 `*_extra_test.go`）

| 测试文件 | 动作 | 说明 |
|---|---|---|
| `wal/codec_test.go` | 修改 | FZ-01/FZ-03 strict codec、标识符限制、Result Union、10 命令 RequestHash 矩阵；删除/迁移旧 domain codec 测试 |
| `wal/wal_test.go` | 重写/迁移 | 仅 strict WAL 行为；若 `DEC-02` 移除旧 `Open`，删除旧 `.lock`/旧格式截断测试，保留旧格式拒绝测试（fixture 由测试代码构造） |
| `wal/open_strict_test.go` | 修改 | 保留整改成果全部严格测试；旧 `Open` 互斥测试按 `DEC-02` 改为仅旧格式 fixture 拒绝/移除；补空文件/锁/目录不变/旧入口不可达相关断言 |
| `ledger/idempotency_test.go` | 修改 | RequestHash 10 命令独立复算；永久保留/无过期/容量语义辅助测试 |
| `ledger/batch_validation_test.go` | 修改 | FZ-03/04/05 与结果/Scope/Key/容量校验 |
| `ledger/apply_test.go`、`ledger/order_test.go`、`ledger/reservation_test.go`、`ledger/journal_test.go`、`ledger/state_test.go` | 修改（最小） | FZ-06/07/08/09/11 目标用例；保持已整改旧载体拒绝测试；不弱化既有断言 |
| `ledger/snapshot_test.go` | 修改 | CXS3 配置 fail-closed、边界/游标、故障注入（`DEC-03`）、全 DTO 边界、重放/对比辅助（若放 ledger） |
| `ledger/market_test.go`、`ledger/settlement_test.go`、`ledger/orderbook_test.go` | 保持/按需 | 已有基线保持；不因本任务删弱 |
| `matching/planner_test.go` | 保持 + 适配 | 现有订单 Planner 测试保持；不 reset Hash；为 Engine 集成提供夹具 |
| `matching/management_planner_test.go` | 新增 | P1 管理与资金 Planner 全量正反例 |
| `engine/engine_test.go` | 重写 | 新 Engine 并发/关闭/查询快照/生命周期 API 测试 |
| `engine/execution_test.go` | 重写 | 提交协议、幂等运行时、fail-stop、FZ-10/FZ-02/等、候选不可变 |
| `engine/management_test.go` | 新增 | 10 类 CommandType 内部 API/Reply/ManagementResult/幂等重放 |
| `engine/persistence_test.go` | 重写 | OpenEngine 配置、严格 WAL 启动、锁/损坏/回放失败、重启 |
| `engine/recovery_test.go` | 新增 | Snapshot+Incremental vs Full Replay、S 边界/前缀缺口/增量 S+1、旧数据拒绝、SIGKILL 子进程、模型测试载体 |
| `engine/snapshot_test.go` | 重写 | CXS3 SaveSnapshot、空状态拒绝、生命周期线性化、故障注入、Close 并发；**不保留旧 `Close must not wait` 断言** |
| `engine/snapshot_stage236c_c9_test.go` | 重写/退役 | 其中 Close 语义已被规格 §6.2 取代；将有效并发断言迁移到 `engine/snapshot_test.go` 后删除该旧断言文件或改名并入（不得保留旧断言） |
| `engine/snapshot_stage236c_test.go`、`engine/snapshot_stage236c_matrix_test.go`、`engine/stage2_3_2_test.go`、`engine/state_assert_test.go` | 退役/合并迁移 | 旧 CXSN/domain/C9 语义测试；仅迁移仍适用的状态/恢复断言到规范命名文件后移除，避免测试引用已删除旧路径 |
| `engine/crash_helper_unix_test.go`、`engine/crash_helper_stage236c_unix_test.go`、`engine/crash_helper_other_test.go` | 重写/合并 | 旧 domain/CXSN 崩溃断言不适用；新的 SIGKILL 子进程辅助放入 `engine/recovery_test.go`（必要时平台构建约束文件，不得以 `_extra_test.go` 命名） |
| `main_test.go`、`server_test.go` | 重写/修改 | 新 HTTP 契约、兼容错误结构、启动关闭、无 WAL/Index 副作用 |
| `main_stage2_3_2_test.go` | 合并/退役 | 内容合并进 `main_test.go` 并适配新契约 |
| `domain/*_test.go` | 不改 | `domain` 包本身不在 Stage 3.6 在线路径；若未来决定删除 domain 旧代码需另行授权 |

#### C. 明确禁止修改/回退的文件（`MAJOR-08` 与范围外）

`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/orderbook.go`、`orderbook/orderbook_test.go`（保持已删除状态，不恢复）、`README.md`、既有 `docs/STAGE3_6_IMPLEMENTATION_SPEC.md`、`docs/STAGE3_6_RETROSPECTIVE_DESIGN.md`、`docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md`、`docs/STAGE3_6_DESIGN_REVIEW.md`、`docs/STAGE3_6_REMEDIATION_*`、`docs/ARCHITECTURE_DECISIONS.md`、`docs/STAGE3_EVENT_SCHEMA.md`、`docs/STAGE3_TEST_PLAN.md`、`docs/IMPLEMENTATION_STATUS.md`、`docs/STAGE3_ARCHITECTURE.md`、`docs/STAGE3_APPLY_DESIGN.md`（后续状态/验收记录由独立授权任务允许）；`domain/*`（除未来单独授权）。

---

## 4. 具体设计 A：管理/模拟入账/资金模式确定性 Planner

### 4.1 设计目标与公共契约

7 类非订单命令：`CREATE_ACCOUNT`、`CHANGE_ACCOUNT_STATUS`、`CREATE_ASSET`、`CHANGE_ASSET_STATUS`、`SIMULATED_CREDIT`、`PREPARE_FUNDS_MODE`、`ACTIVATE_FUNDS_TRADING`，全部生成 GLOBAL Batch（`Scope=GLOBAL, market=""`），遵循规格 §5.1/§4.1/§4.2 与 Schema §4～§7。

公共类型（复用既有 `matching.CommandMeta`，`matching/planner.go:23-30`；新增管理 Planner 不修改其字段）：

- `CommandMeta{ClientID, IdempotencyKey, Scope, RequestID, RequestHash, AccountID}`：
  - Engine 在单写者循环内 Lookup 之后构造；`Scope` 必须等于该命令的 `wal.CommandType`；`ClientID`/`IdempotencyKey`/`RequestID` 必须满足 `ledger.ValidVisibleASCII` 长度上限（64/128/128）；
  - `AccountID` 语义：仅对 `CREATE_ACCOUNT`、`CHANGE_ACCOUNT_STATUS`、`SIMULATED_CREDIT` 为必填 `>=1`；对 `CREATE_ASSET`、`CHANGE_ASSET_STATUS`、`PREPARE_FUNDS_MODE`、`ACTIVATE_FUNDS_TRADING` 必须为 `0`（避免把无关账户混入 RequestHash 语义；管理校验函数显式断言）；
  - `RequestHash` 必须非零，且必须等于用 `ledger.*RequestHash` 复算值；Planner 拒绝零 Hash（`ErrInvalidCommandMeta`）和不匹配（`ErrRequestHashMismatch`），不得自动填充。
- 所有输入结构包含 `Meta CommandMeta`、`WALSequence`、`CommandSequence`、`FirstEventSequence`、`CreatedAt int64`；模拟入账额外包含 `FirstCreditID`、`FirstJournalID`。Planner 先调用 `validateBaseCursorInputs(state, WALSequence, CommandSequence, FirstEventSequence)`（`matching/planner.go:118-138`，失败包装 `ErrCursorMismatch`），并校验对应 ID 等于 `state.Cursors.Next*ID`，然后只读检查业务前置条件。
- Planner 不修改 `state`、不访问 WAL/文件/时钟/随机数；`CreatedAt` 来自输入；`OriginalResponseSummary` 固定 `{200,"OK",""}`（管理/模拟入账成功）；`ExpiresAt` 必须 nil；`RetentionPolicy=permanent`。
- Batch 统一构造：
  - `WALSequence`、`CommandSequence`、`CommandType`、`RequestID`、`IdempotencyKey: &key`（非 nil）、`CreatedAt`、`IdempotencyResult`（含完整字段）、`AccountVersionChanges`（非 nil；无账户变化时为 `[]wal.AccountVersionChange{}`）。
  - 单个事件（模拟入账 2 个事件）：`Event.Type == Envelope.EventType == 对应 EventType`；`EventSequence` 连续；`Scope=GLOBAL`、`Market=""`、`Timestamp=CreatedAt`；`Event.Type`/payload 严格匹配。
  - `IdempotencyResult`：`ClientID/Key/Scope/RequestHash` 来自 Meta；`ExecutionStatus=SUCCEEDED`；`OriginalResponseSummary` 固定；`ResultKind` 按 CommandType 映射；`ManagementResult` 只包含该分支字段（非适用字段 nil）；`WALSequence/CommandSequence/EventSequenceStart/EventSequenceEnd/CreatedAt` 与 Batch 一致；`OrderID=nil`、`MatchesSummary=nil`。
- 错误语义：`ErrInvalidCommandMeta`（元数据/Scope/Hash 零值/非法字段）、`ErrRequestHashMismatch`、`ErrCursorMismatch`、以及确定性业务错误（如 `ledger.ErrAccountExists`/`ErrAccountNotFound`/`ErrAssetExists`/`ErrAssetNotFound`/`ErrInvalidTransition`/`ErrInvalidBatch`；包装为可 `errors.Is` 判定的错误）。Planner 失败不返回 Batch、不写 WAL、不持久化 Index；Engine 将其映射为命令级拒绝。

### 4.2 7 类 Planner 逐项字段与规则

| CommandType（Scope） | Planner API / 输入 | EventType / Payload 字段（GLOBAL, market=""） | 前置校验（只读） | IdempotencyResult / ManagementResult | AccountVersionChanges / Cursor |
|---|---|---|---|---|---|
| `CREATE_ACCOUNT` | `PlanCreateAccount(state, CreateAccountInput{Meta, WALSequence, CommandSequence, FirstEventSequence, CreatedAt, AccountID, AccountType})` | `AccountCreated{accountId=AccountID, accountType, status:"ACTIVE", createdAt=CreatedAt}` | `AccountID>=1`；`AccountType∈{USER,SYSTEM}`；`state.Accounts[AccountID]` 不存在；Meta.AccountID==AccountID；Hash=`CreateAccountRequestHash` | ResultKind `ACCOUNT_CREATED`；ManagementResult `{accountId, accountType}` | `AccountVersionChanges=[]`；不消耗 Next*ID |
| `CHANGE_ACCOUNT_STATUS` | `PlanChangeAccountStatus(... AccountID, ExpectedStatus, NewStatus, Reason, Actor)` | `AccountStatusChanged{accountId, expectedStatus, newStatus, reason, actor}` | 账户存在；`state.Accounts[id].Status == ExpectedStatus`；`ExpectedStatus/NewStatus∈{ACTIVE,FROZEN}` 且不同；`Reason != ""`；`Actor∈{CLIENT,SYSTEM}`；Meta.AccountID==AccountID；Hash=`ChangeAccountStatusRequestHash` | ResultKind `ACCOUNT_STATUS_CHANGED`；ManagementResult `{accountId, previousStatus=ExpectedStatus, newStatus}` | `AccountVersionChanges=[{AccountID, account.Sequence, account.Sequence+1}]`，检查 `Sequence != MaxUint64`（Apply 校验精确集合/升序）；不消耗 Next*ID |
| `CREATE_ASSET` | `PlanCreateAsset(... AssetID, Scale)` | `AssetCreated{assetId, scale, status:"ACTIVE", createdAt=CreatedAt}` | `ledger.ValidAssetID`（1..32 大写规范字符）；`Scale<=18`；资产不存在；Meta.AccountID==0；Hash=`CreateAssetRequestHash` | ResultKind `ASSET_CREATED`；ManagementResult `{assetId, scale}` | `AccountVersionChanges=[]`；不消耗 Next*ID |
| `CHANGE_ASSET_STATUS` | `PlanChangeAssetStatus(... AssetID, ExpectedStatus, NewStatus, Reason)` | `AssetStatusChanged{assetId, expectedStatus, newStatus, reason}` | 资产存在；当前状态==ExpectedStatus；状态∈{ACTIVE,DISABLED} 且不同；`Reason != ""`；Meta.AccountID==0；Hash=`ChangeAssetStatusRequestHash` | ResultKind `ASSET_STATUS_CHANGED`；ManagementResult `{assetId, previousStatus=ExpectedStatus, newStatus}` | `AccountVersionChanges=[]`；不消耗 Next*ID |
| `PREPARE_FUNDS_MODE` | `PlanPrepareFundsMode(... Reason, Actor)` | `FundsModePrepared{controlVersion=state.Control.ControlVersion+1, expectedPreviousFlags={false,false}, newFlags={true,false}, configHash=state.Control.ConfigHash, reason, actor}` | `state.Control.FundsModeEnabled==false && FundsTradingEnabled==false`；`ControlVersion != MaxUint64`；`Reason != ""`；`Actor∈{CLIENT,SYSTEM}`；`Control.ConfigHash == ledger.MarketsConfigHash(state.Markets)`（状态不变量前置由 Engine/ValidateState 保证）；Meta.AccountID==0；Hash=`PrepareFundsModeRequestHash` | ResultKind `FUNDS_MODE_PREPARED`；ManagementResult `{controlVersion, configHash=Control.ConfigHash, fundsModeEnabled=true, fundsTradingEnabled=false}` | `AccountVersionChanges=[]`；不消耗 Next*ID |
| `ACTIVATE_FUNDS_TRADING` | `PlanActivateFundsTrading(... Reason, Actor)` | `FundsTradingActivated{controlVersion=ControlVersion+1, expectedPreviousFlags={true,false}, newFlags={true,true}, configHash=Control.ConfigHash, reason, actor}` | `FundsModeEnabled==true && FundsTradingEnabled==false`；`ControlVersion != MaxUint64`；`Reason != ""`；`Actor∈{CLIENT,SYSTEM}`；Meta.AccountID==0；Hash=`ActivateFundsTradingRequestHash` | ResultKind `FUNDS_TRADING_ACTIVATED`；ManagementResult `{controlVersion, configHash, fundsModeEnabled=true, fundsTradingEnabled=true}` | `AccountVersionChanges=[]`；不消耗 Next*ID |
| `SIMULATED_CREDIT` | `PlanSimulatedCredit(... AccountID, AssetID, Amount, FirstCreditID, FirstJournalID)` | 2 个事件：① `SimulatedCreditApplied{creditId=FirstCreditID, accountId, assetId, amount, journalId=FirstJournalID, sourceType="SIMULATED_CREDIT", sourceId=FirstCreditID, sourceOrdinal=1, requestId=Meta.RequestID}`（EventSequence=FirstEventSequence）；② `JournalPosted{journalId=FirstJournalID, sourceType="SIMULATED_CREDIT", sourceId=FirstCreditID, sourceOrdinal=1, assetId, reservationId=0, postings=[SYSTEM EXTERNAL_CLEARING Debit amount, USER USER_AVAILABLE Credit amount]}`（EventSequence=FirstEventSequence+1） | `state.Control.FundsModeEnabled==true`（Apply `applySimulatedCreditBatch` 现要求，`ledger/apply.go:174-176`）；账户存在且 `Type=USER, Status=ACTIVE`；资产存在且 `Status=ACTIVE`；`Amount>0`；`FirstCreditID==state.Cursors.NextCreditID`、`FirstJournalID==state.Cursors.NextJournalID`、均>=1 且非溢出；系统清算账户确定性选择：在 `state.Accounts` 中筛选 `Type=SYSTEM && Status=ACTIVE`，取 `AccountID` 最小者（若不存在则拒绝；多个时选择规则确定并写入错误信息）；Meta.AccountID==AccountID；Hash=`SimulatedCreditRequestHash`；`FirstEventSequence != MaxUint64` | ResultKind `CREDIT_APPLIED`；ManagementResult `{creditId, journalId, accountId, assetId, amount}` | 受影响账户 = `{AccountID, systemAccountID}` 按 AccountID 升序去重；`AccountVersionChanges=[{id, seq, seq+1}]`（检查 `seq != MaxUint64`；与 Apply `ledger/apply.go:270-277,518-557` 精确一致）；消耗 `CreditID=FirstCreditID`、`JournalID=FirstJournalID`（Apply 校验连续推进） |

补充约束：

- `SIMULATED_CREDIT` 的 Journal 必须严格两笔 Posting 且先 Debit 后 Credit；`validateSimulatedCreditJournal`（`ledger/journal.go:264-316`）要求 Debit 为 `SYSTEM EXTERNAL_CLEARING`、Credit 为 `USER USER_AVAILABLE` 且 `posting.AccountID == credit.AccountID`、金额相等、无零金额；Planner 输出必须满足。
- 管理事件 Apply 的 `affected` 返回：`AccountStatusChanged` 返回 `{accountID: existing sequence}`（`ledger/apply.go:360-391`），`AccountCreated`/`AssetCreated`/`AssetStatusChanged`/`Funds*` 返回空 map；因此 Planner 的 `AccountVersionChanges` 必须分别为单元素列表/空数组，不得错位或省略。
- 所有管理 Planner 均需校验 `state.Cursors.ValidateState(state)`（`validateBaseCursorInputs` 内部已做）；若状态不变量失败返回 `ErrCursorMismatch`，不得 Panic；`Plan*` 不修改 `state`，不缓存指针切片（Batch 中 Payload 新分配）。
- 信用/资金/管理命令不需要 `state.Control.FundsTradingEnabled`（`PREPARE_FUNDS_MODE` 用于从 false→true 前；`SIMULATED_CREDIT` 仅要求 `FundsModeEnabled`，与现有 Apply 一致）；`CREATE_ACCOUNT`/`CREATE_ASSET` 无 Funds 模式前置（Apply 允许初始创建）；订单 Planner 仍要求 `FundsTradingEnabled`（已有）。
- 多账户系统清算选择：若仓库未来要求固定清算账户 ID，须在 Genesis 配置新增字段（规格未定义）→ 当前按确定性最小 `SYSTEM+ACTIVE` 账户选择并在 `DEC-UNKNOWN` 记录；测试必须覆盖无系统账户/多系统账户的确定性行为。

### 4.3 Engine 管理命令内部 API 参数

`engine/management.go`（或并入 `execution.go`，取决于 `DEC-08`）定义：

```go
type CreateAccountArgs struct { AccountID uint64; AccountType wal.AccountType }
type ChangeAccountStatusArgs struct { AccountID uint64; ExpectedStatus, NewStatus string; Reason string; Actor wal.Actor }
type CreateAssetArgs struct { AssetID string; Scale uint8 }
type ChangeAssetStatusArgs struct { AssetID string; ExpectedStatus, NewStatus, Reason string }
type SimulatedCreditArgs struct { AccountID uint64; AssetID string; Amount int64 }
type PrepareFundsModeArgs struct { Reason string; Actor wal.Actor }
type ActivateFundsTradingArgs struct { Reason string; Actor wal.Actor }
```

`Command` 增加对应指针字段；`CommandType` 枚举新增 7 个值（见 §5.1）；管理命令不新增 HTTP 路由，仅通过 `Engine.Submit/Enqueue` 使用。Engine 构造 `matching.CommandMeta` 时，`AccountID` 按 §4.1 规则填充，`RequestHash` 调用对应 `ledger.*RequestHash`（`RequestHashMeta{ClientID, IdempotencyKey, RequestID}`），不得由 Planner 自行计算或回填。

### 4.4 Planner 错误分类与测试要求

- 所有非法输入必须返回确定性错误且不返回部分 Batch；`errors.Is` 可判定 `ErrInvalidCommandMeta`/`ErrRequestHashMismatch`/`ErrCursorMismatch` 或对应 ledger sentinel；禁止使用 panic/日志代替错误。
- 测试：`matching/management_planner_test.go` 覆盖 7 类 Planner ×（合法成功、零/错配 Hash、非法元数据、Cursor 偏移/溢出、业务前置失败、状态深比较不变、生成 Batch 通过 `ledger.ApplyBatch` 后状态与期望一致、ManagementResult 与事件逐字段一致、SIMULATED_CREDIT 系统账户选择与双事件/双账户版本变化）；必须使用独立 RequestHash 复算或直接调用 `ledger.*RequestHash`（不放宽校验）。

---

## 5. 具体设计 B：Engine 集成

### 5.1 Engine 状态、配置与公开类型

- 状态：`Engine.state atomic.Pointer[ledger.StateStore]`；`Engine` 仅由单写者 goroutine 修改状态（提交发布）；查询读取原子指针构造独立值；`StateSnapshot()` 返回 `*ledger.StateStore` 的 `Clone()`（深拷贝，含 Cursors/IdempotencyIndex 嵌套指针），禁止返回 `current` 或 map/slice 引用。
- 配置：

```go
type EngineConfig struct {
    Markets               []ledger.MarketBinding // 必须非空、结构合法、唯一，作为 Genesis 不可变配置
    MaxIdempotencyEntries uint64                 // 必须 >=1
}
```

  - `Validate()` 不产生文件副作用：先调用 `ledger.NewGenesisState(cfg.Markets, cfg.MaxIdempotencyEntries)` 或等价校验验证配置，再打开 WAL（避免 `OpenStrict` 创建新 WAL/目录后才发现配置非法，违反目录无副作用）。
  - `OpenEngineWithConfig(path string, cfg EngineConfig) (*Engine, error)`、`NewEngineWithConfig(cfg EngineConfig) (*Engine, error)`（临时 WAL 目录，Close 清理）为规范入口；`OpenEngine(path)`/`NewEngine()` 保留为兼容默认配置包装（使用 `dec-01`/`dec-05` 默认 binding 与 `ledger.DefaultMaxIdempotencyEntries`）；不再接受 `domain.MarketSpec` 作为唯一市场配置来源。
- 市场查询：

```go
func (e *Engine) MarketBindingFor(market Market) (ledger.MarketBinding, bool)
```

  - HTTP 与 Engine 内部精度解析均使用实例 `MarketBindingFor`；不得使用包级默认 `engine.MarketSpecFor` 作为全局配置。若要保留旧 `MarketSpecFor`/`domain.MarketSpec` 适配，仅作为纯值转换兼容包装，内部数据源必须是实例 `ledger.MarketBinding`；新代码优先使用 `MarketBindingFor`。
- 时间/测试注入：`Engine.now func() int64`（默认 `time.Now().UnixMilli`），单写者每命令仅取一次 `ts`；测试可通过包内配置替换（不新增导出生产 API）。`CreatedAt` 写入 Batch、Event timestamp、IdempotencyResult，并与 Replay 原样保留；业务 Hash 不包含 `CreatedAt`。

### 5.2 10 类 CommandType 与 Reply 扩展

内部 `CommandType`（engine 包）枚举对应用户输入：

| 内部 Command.Type | 对应 `wal.CommandType` | 参数结构 | 结果 |
|---|---|---|---|
| `CmdPlaceOrder`（`Place.Type==LIMIT\|MARKET`） | `PLACE_LIMIT` / `PLACE_MARKET` | `PlaceOrderArgs{Type,Bid,Market,UseFixedPoint,PriceTicks,QtyUnits,Price,Size,AccountID,ClientOrderID}` | `OrderID`/`Matches`/`OrderRejected` 错误 |
| `CmdCancelOrder` | `CANCEL` | `CancelOrderArgs{Market,OrderID uint64/int64?,AccountID}` | `OrderID`（被撤订单） |
| `CmdCreateAccount` | `CREATE_ACCOUNT` | `CreateAccountArgs` | `ManagementResult` |
| `CmdChangeAccountStatus` | `CHANGE_ACCOUNT_STATUS` | `ChangeAccountStatusArgs` | `ManagementResult` |
| `CmdCreateAsset` | `CREATE_ASSET` | `CreateAssetArgs` | `ManagementResult` |
| `CmdChangeAssetStatus` | `CHANGE_ASSET_STATUS` | `ChangeAssetStatusArgs` | `ManagementResult` |
| `CmdSimulatedCredit` | `SIMULATED_CREDIT` | `SimulatedCreditArgs` | `ManagementResult` |
| `CmdPrepareFundsMode` | `PREPARE_FUNDS_MODE` | `PrepareFundsModeArgs` | `ManagementResult` |
| `CmdActivateFundsTrading` | `ACTIVATE_FUNDS_TRADING` | `ActivateFundsTradingArgs` | `ManagementResult` |
| `CmdGetBook` | （查询，非 CommandType，不写 WAL/幂等/ID/游标） | `GetBookArgs{Market}` | `BookSnapshot` |

- 参数兼容：`PlaceOrderArgs` 增加 `AccountID uint64`（必须 `>=1`）和既有 `ClientOrderID`（必须 `ValidClientOrderID`）；`CancelOrderArgs` 增加 `AccountID uint64`（必须 `>=1`），`OrderID` 使用 `uint64` 或保留 `int64` 但显式拒绝 `<=0` 并检查上界；推荐改用 `uint64`（公开 API 变更列入 §8）。`PlaceOrderArgs` 的 `PriceTicks`/`QtyUnits` 可使用 `domain.PriceTicks`/`domain.QtyUnits` 以保留既有调用语法，Engine 转为 `int64` 传给 `matching`；HTTP 解析必须使用 `domain.Parse*Number` + 实例 binding 转换后的 `domain.MarketSpec`，不得 float64。
- `Command` 顶层幂等字段：`IdempotencyKey`、`ClientID`、`RequestID` 对所有写命令必须非空且合法；缺失/非法为命令级拒绝，不入队执行写入（HTTP 在入队前 400；Engine 同样拒绝并返回明确错误）。`CommandMeta` 由 Engine 构造（见 §5.3），不复制到 `Command` 之外由调用方伪造 Hash。
- `Reply` 扩展（保留既有字段并对齐规格 §5.1）：

```go
type Reply struct {
    Sequence           uint64 // 兼容旧执行序号（每个非重放已执行命令递增）；不替代 CommandSequence
    Matches            []MatchedOrder // 兼容 HTTP 市场单响应（由 MatchSummary + 当前 binding 转换）
    Book               *BookSnapshot
    Err                error

    CommandSequence    uint64
    WALSequence        uint64
    EventSequenceStart uint64
    EventSequenceEnd   uint64
    OrderID            uint64
    IdempotentReplay   bool

    ManagementResult        *wal.ManagementResult // 深拷贝/只读副本；适用时返回
    OriginalResponseSummary *wal.ResponseSummary  // 原始持久化摘要；成功/OrderRejected/重放均返回
    MatchesSummary          []wal.MatchSummary     // 持久化匹配摘要副本（适用时）
}
```

  - 成功写命令：字段来自已发布 Candidate 的 `IdempotencyResult`；`OriginalResponseSummary` 为其副本；`ManagementResult` 深拷贝；`MatchesSummary` 为新切片；`Matches` 从 `MatchesSummary` 按 binding 精度转换（仅市场单用于 HTTP 兼容；限价/撤单可为空）。
  - 幂等重放：`IdempotentReplay=true`，其余字段与首次持久化结果一致；不得再次执行 Planner/Apply/WAL；不改变 `Sequence`（旧 `exec` 只在 `!IdempotentReplay` 时递增，保留）。
  - `OrderRejected`（首次与重放）：`Err = ErrInsufficientLiquidity`（`errors.Is`），同时返回 `OriginalResponseSummary{400,"REJECTED","INSUFFICIENT_LIQUIDITY"}` 与 `OrderID`；`MatchesSummary` 为空切片（不为 nil，需区分）。
  - 命令级拒绝（如余额不足、账户不存在、基金未激活、订单不可撤、幂等冲突、资源上限）：`Err` 为对应业务错误；`IdempotentReplay=false`；不写 WAL/Index；`WALSequence`/`CommandSequence` 等为零，不递增 `Sequence`。
  - 查询（GetBook）：返回独立 `BookSnapshot`，`Err` 或 `Book`；不触碰 WAL/游标/幂等；fail-stop 后查询按 `DEC-06` 以外的只读语义返回最后发布快照（不修改状态）；查询内部不得返回 `ledger.Order`/map 引用。

### 5.3 单写者命令处理与幂等运行时（`BLOCKER-02`）

所有写命令在 Engine 单写者 goroutine（`run()` 读取 `cmds` channel）中串行执行；HTTP 层不做 Lookup/去重/预检（仅做无状态格式校验与入队）。单写者处理上下文内，某写命令的完整步骤如下（顺序固定，作为验收断言）：

1. **fail-stop / closed 检查**：`e.Failure()!=nil` 返回持久化的 fail-stop 错误；`closed`/`closing` 的入队已由 `Enqueue` 拒绝；处理期间不得修改状态。
2. **命令级无状态校验**：校验 `Command` 非空/类型合法、元数据字段非空长度/字符集（`ClientID` 1..64、`IdempotencyKey`/`RequestID` 1..128、`clientOrderId` 1..64，均 `0x21..0x7E`）、订单参数/市场存在/精度 tick/lot/正数/金额溢出等纯输入约束；校验 Scope 与 CommandType 对应；构造 `CommandMeta`（`Scope=CommandType`、`AccountID` 按命令）并生成 `RequestHash`（调用 `ledger.*RequestHash` 按规格 §4.2 规范编码）。任一失败返回命令级拒绝（无 WAL/Index/游标变化）。
3. **单写者幂等 Lookup**：`current := e.state.Load()`；`key := ledger.IdempotencyKey{ClientID: cmd.ClientID, Scope: commandType, Key: cmd.IdempotencyKey}`；在 `current.IdempotencyIndex` 直接只读查找：
   - 命中且 `record.RequestHash == cmdMeta.RequestHash`：直接构造 `Reply` 从持久化 `record.Result` 返回（§5.2）；`IdempotentReplay=true`；**不进入 Planner/Apply/WAL**；不改变任何状态/序号；验证记录与 `record.Result` 一致性由 Apply/不变量保证，但重放构建不得调用 `failStop` 除非内部数据损坏（若发现 `Result` 与 `record.RequestHash` 不一致或字段不可解释，属内部不变量错误 → fail-stop，不返回伪造结果）。
   - 命中且 `record.RequestHash != cmdMeta.RequestHash`：返回 `ErrIdempotencyConflict`（命令级拒绝，不写 WAL/Index、不 fail-stop）。注意 Scope 属于 Key 一部分，同 `Idempotency-Key` 不同 Scope 相互独立（FZ-05）。
   - 未命中：继续。
4. **提交前置条件与序号预期**（fail-stop 边界）：
   - `current.Cursors.LastAppliedWALSequence == e.wal.LastWALSequence()` 必须成立；
   - `expected = current.Cursors.LastAppliedWALSequence + 1`（溢出检查）；读取 `wal.NextSequence()` 必须等于 `expected`；
   - 任一不满足：调用 `e.failStop(...)`，返回 `ErrEngineFailed`/包装错误，**不进入 Planner**、不写 WAL、不发布。
5. **容量准入**（命令级拒绝，不 fail-stop）：
   - 若 `uint64(len(current.IdempotencyIndex)) >= current.MaxIdempotencyEntries`，返回包装 `ledger.ErrResourceLimit` 的错误；不写 WAL、不改变状态、不进入 Planner/Apply。已存在 Key 的 Lookup 已在步骤 3 返回原结果或冲突，不受容量限制（规格 §4.2）。容量在 Candidate Apply 内仍会再次校验（纵深防御）。
6. **Planner（只读）**：基于 `current`（不可变）与 Cursors 构造只读输入：
   - 订单：`matching.PlaceInput`/`CancelInput` 填 `Meta=CommandMeta`、`WALSequence=expected`、`CommandSequence=current.LastAppliedCommandSequence+1`、`FirstEventSequence=current.LastAppliedEventSequence+1`、`OrderID=NextOrderID`、`ReservationID=NextReservationID`、`FirstTradeID=NextTradeID`、`FirstJournalID=NextJournalID`（按适用）、`CreatedAt=ts`；调用 `matching.PlanLimit/PlanMarket/PlanCancel`。
   - 管理/模拟入账/资金模式：填充对应 `Management*Input`（`Meta`、序列、`FirstCreditID=NextCreditID`、`FirstJournalID=NextJournalID` 按适用、业务字段、`CreatedAt=ts`）；调用 §4 Planner。
   - Planner 返回错误：命令级拒绝（映射错误语义，不写 WAL/不发布）；Planner 返回 Batch 后再做 Engine 侧契约校验（batch.WALSequence==expected、CommandType==Scope、Meta/Result 一致、事件非空、Cursor 起始符合；不满足按内部错误 fail-stop，避免非法 Batch 进入 WAL）。
7. **Candidate Apply**：`candidate, err := ledger.ApplyBatch(current, batch, expected)`；
   - 失败：命令级拒绝（若为业务校验失败，如账户/资产/余额/状态前置在 Planner 与 Apply 之间有竞争——单写者下不应发生，仍按确定性拒绝处理；若为内部不变量/克隆失败等 `ErrInvalidState`/`ErrInvalidBatch` 类意外错误，按 fail-stop 处理，避免带病运行；具体映射表见 §5.7）；**不写 WAL、不发布**，返回错误。
   - 成功：Candidate 已包含 Cursors 推进、IdempotencyIndex 新记录（`finishApply`，`ledger/batch_validation.go:423-466`），且深度独立于 `current`；确保之后不再修改 Candidate 任何字段/map/slice/嵌套指针。
8. **WAL AppendExpected**：`seq, err := e.wal.AppendExpected(expected, batch)`；
   - 任何 error（包括序号竞争、写入失败、fsync 失败/不确定、编码失败、`ErrExpectedSequenceMismatch`）：调用 `e.failStop(fmt.Errorf("wal append/fsync: %w", err))`，**不发布 Candidate**，返回 fail-stop 错误；WAL 内部 `failed` 状态保持（`wal/wal.go:267-277`）后续 `AppendExpected` 返回 `ErrUnusable`；不得把底层错误包装为业务拒绝。特别地：真实 `AppendExpected` 失败可能已部分写入/完整写入但 fsync 不确定，启动恢复可能看到该 Batch（进程崩溃/重启路径）；Engine 运行期必须 fail-stop 且不发布，重启时由 Replay 读取 WAL 中完整记录并重建（规格 §5.2）。
9. **核对返回序号**：若 `seq != expected`：调用 `failStop`，不发布 Candidate，返回 fail-stop 错误（即使 WAL 已写，绝不发布不同 Candidate）。
10. **原子发布同一 Candidate**：`e.state.Store(candidate)`（不可失败、无后续 Apply/字段修改）；构造 `Reply` 从 `candidate` 的 `IdempotencyResult` 返回（首次提交 `IdempotentReplay=false`）；递增兼容 `e.seq`（若保留）。
11. **后续命令**：fail-stop 后所有写命令在步骤 1 立即返回同一 fail-stop 错误，不修改状态/WAL；查询可按只读快照返回（`DEC-06` 相关仅影响 SaveSnapshot）。

**幂等并发屏障**：单写者 goroutine 加有界 `cmds` channel 是唯一序列化点；两个并发同 Key/Hash 写命令按照 channel 入队顺序逐个执行：先到者完成步骤 1～10 并发布 Candidate（Index 随同一 Candidate 原子发布，`ledger/batch_validation.go:456-461`）；后到者必然在步骤 3 观察到已发布 Index 并重放，整个系统仅产生 1 条 WAL 与 1 次 `ApplyBatch`。禁止 HTTP 层或 `Enqueue` 之前做 Lookup；禁止在 WAL 成功后/发布后单独更新 Index。测试使用确定性屏障（包内测试钩子/信号 channel）保证两命令均先排队，不依赖 sleep/随机时序。

**永久保留与容量**：Index 无过期过滤/清理路径；`ExpiresAt` 必须 nil、`RetentionPolicy` 必须 permanent（`ledger/idempotency.go:314-388`）；容量上限在步骤 5 及 Apply 双重校验；超限时已有 Key 重放仍可返回原结果。Snapshot 全量保存/恢复 Index（`ledger/snapshot.go`）；Replay 逐 Batch 重建同一 Index。

### 5.4 提交协议与 Candidate 不可变性（`BLOCKER-01` 核心）

- **严格顺序**：`Lookup → 前置检查/容量 → Planner（只读）→ ledger.ApplyBatch（Candidate）→ wal.AppendExpected → seq==expected 核对 → atomic Store(Candidate)`。不得在 WAL 成功后执行任何可能失败的 Apply；不得用 Planner 读取的旧 expected 取消 WAL 锁内校验；不得在发布前修改 Candidate。
- **Candidate 所有权**：`ApplyBatch` 仅在 `current.Clone()` 的 `working` 上修改（`ledger/apply.go:41-81`、`finishApply` 写 Cursors/Index）；`StateStore.Clone` 深拷贝 Cursors/IdempotencyIndex 及其嵌套 `OrderID`/`MatchesSummary`/`ManagementResult`/`ExpiresAt` 指针（`ledger/state.go:104-193`、`ledger/cursor.go:132-217`）；Engine 发布后只读；Planner/WAL Encoder/Reply/查询不得持有/修改内嵌 map/slice 引用；WAL `AppendExpected` 接收 Batch 值并用严格编码（不修改传入 batch 的内部引用；实现需使用值拷贝/只读编码；测试验证编码前后 Candidate 序列化摘要不变）。
- **查询只读快照**：`StateSnapshot()` 返回 `Clone()`；`GetBook` 从 published state 只读构造新 `BookSnapshot`/切片，不返回内部 `ledger.Order`/map/slice；`Reply.ManagementResult` 深拷贝；HTTP 只接收转换后的 DTO。测试验证获取查询快照后修改结果切片/结构不影响已发布状态、后续命令结果不变。
- **发布后禁止配置变更**：`ledger.AddMarket` 已移除（`ledger/market.go`），Engine 不提供市场修改命令；WAL 无市场变更事件（schema 无该 EventType）；启动配置与 Genesis Markets 不可变；Snapshot 仅作启动配置校验副本，不构成第二配置源（`ValidateMarketsConfig` fail-closed）。
- **fail-stop 状态**：`Engine.failMu/failErr` 保存首个致命错误（`ErrEngineFailed`/`ErrInternalState` 包装原错误）；后续写命令返回同一错误；不得复位；`Close` 仍可执行（关闭 WAL/清理资源），`SaveSnapshot` 按 `DEC-06` 处理。

### 5.5 管理命令内部 API 行为

- `Engine.Submit/Enqueue` 接受 §5.2 表中 7 类新 `Command.Type` 与参数指针；nil 参数返回 `ErrInvalidCommand`（命令级）。
- 与订单命令共享同一单写者流程（Lookup/容量/前置/Planner/Apply/AppendExpected/发布/Reply），唯一区别：Planner 调用 §4 管理 Planner，Reply 的 `OrderID=0`、`ManagementResult` 深拷贝返回、`OriginalResponseSummary` 返回，`Matches` 为 nil。
- 管理命令的幂等结果持久化、重放、冲突、容量、Snapshot/Replay 与订单完全一致；`CREATE_ACCOUNT`/`CREATE_ASSET` 等命令级重复提交（不同 Key、相同业务字段）在 Planner/Apply 阶段因已存在而拒绝（命令级，不写 WAL），同 Key/Hash 重放则返回原结果（即使账户已存在也不报错，因为 Lookup 在 Planner 之前）。
- 管理命令不修改交易订单/资金（除 `SIMULATED_CREDIT` 修改 Credit/Journal/Balance 与系统/用户 Account.Sequence；`CHANGE_ACCOUNT_STATUS` 修改 Account.Status/Sequence），不消耗 Order/Trade/Reservation/Journal（除 `SIMULATED_CREDIT` 消耗 Credit/Journal，规格 §4.1）。

### 5.6 错误分类与映射总表（Engine 内部）

| 类别 | 示例 | Engine 行为 | HTTP 映射（建议，须 `DEC-04` 确认） |
|---|---|---|---|
| 元数据/输入非法 | 缺 clientId/key/requestId、非法字符/长度、非法 market/binding、tick/lot 非整、非法枚举、非法 clientOrderId、accountId=0 | 命令级拒绝，无 WAL/Index | 400 `{"msg": ...}`（不泄露内部堆栈） |
| 幂等冲突 | 同 Key/Scope 不同 RequestHash | 命令级拒绝 `ErrIdempotencyConflict` | 400/409？兼容现状：现有测试只要求 `>=400`；推荐 400 `{"msg":"idempotency conflict"}`（或保留 400 以匹配现有 `errorStatus`） |
| 业务拒绝 | 账户/资产不存在/非 ACTIVE、Funds 未开启、余额不足、自成交、订单不存在/不可撤、管理前置不满足 | 命令级拒绝，无 WAL/Index | 400 `{"msg": ...}` |
| 资源上限 | 新 Key 达 `MaxIdempotencyEntries` | 命令级拒绝包装 `ledger.ErrResourceLimit`，不 fail-stop | 400 `{"msg": "resource limit exceeded"}` 或 429（推荐 400 保持兼容） |
| 订单流动性拒绝 | `PLACE_MARKET` 流动性不足 → `OrderRejected` | **持久化** WAL + Index，返回 `ErrInsufficientLiquidity` + `Reply.OriginalResponseSummary` | 400 `{"msg": "insufficient liquidity"}`（保持旧结构） |
| 引擎关闭 | closing/closed 入队、等待中未收到回复 | `ErrEngineClosed` | 503 `{"msg":"engine closed"}`（保持 errorStatus） |
| fail-stop/内部错误 | WAL append/fsync 失败、返回序号不一致、内部 panic、状态不变量失败、Snapshot 内部不变量异常 | `failStop` 持久错误包装 `ErrEngineFailed`/`ErrInternalState`；写命令拒绝，不发布 | 500 `{"msg": ...}`（不暴露内部堆栈/状态细节） |

（注：具体 HTTP 状态码/文案最终由 `DEC-04` 确认；原则是保留既有错误响应结构 `{"msg": string}` 与 503/500/400 语义边界，规格强制的元数据错误必须 400。）

### 5.7 管理/查询与 Candidate 测试断言

- Engine 内部测试需验证发布 Candidate 指针等价性：使用包内测试钩子记录 `ApplyBatch` 返回的 `candidate`，发布后 `e.state.Load() == candidate`；对发布后的 `candidate` 再序列化（例如 `ledger.EncodeSnapshotPayload`/`EncodeSnapshotRecord`）与发布前摘要一致；对 `current` 深比较确认未被修改；对查询快照修改不影响后续状态。
- 禁止测试直接访问 `Engine.state` 以外的生产字段修改状态；测试钩子默认 nil，仅包内测试设置并在 defer 复位，禁止并行测试污染。

---

## 6. 具体设计 C：HTTP / main / server 契约

### 6.1 路由与外部兼容边界

- 保留且仅保留路由：`POST /order`、`DELETE /order/:id`、`GET /book/:market`（`server.go:25-29`）；不新增 HTTP 管理命令路由。
- 成功/错误响应 JSON 结构保持旧结构（`{"msg": ...}`、市场单 `{"matches":[...]}`、簿 `{totalBidVolume,totalAskVolume,asks,bids}`）；错误处理统一 `{"msg": string}`；状态码兼容边界见 §5.6/§6.3。
- 旧客户端兼容边界（规格 §5.3 强制）：所有下单/撤单必须提供 `accountId`（POST body 整数）或 `X-Account-ID`（DELETE header）、`clientOrderId`（POST）、`Idempotency-Key`、`X-Client-ID`、`X-Request-ID`（或 POST body 对应字段）；缺失/非法在入队前返回确定性 400，不写 WAL、不持久化 Index；旧客户端必须补齐。此变化属于规格强制，不视为需兼容的旧行为。

### 6.2 请求字段与校验（使用 `json.Decoder.UseNumber`）

**POST /order**

- Body 字段：`type`（`LIMIT|MARKET`，其他保持旧 `417 {"msg":"invalid order type"}` 或按 `DEC-04` 决定）、`bid`（bool）、`market`（string）、`size`（json.Number，原始十进制按实例 MarketBinding.QtyScale/LotSize 解析）、`price`（LIMIT 必填，按 PriceScale/TickSize 解析；MARKET 可缺省/0）、`accountId`（**必须存在**，严格 JSON 整数 token，uint64>=1；拒绝小数/指数/字符串/null/负数/溢出/0；用 `dec.UseNumber()` 读取 `json.Number` 后 `strconv.ParseUint` 或严格整数解析）、`clientOrderId`（非空 string，`wal.ValidClientOrderID`）、可选 body 元数据 `idempotencyKey`/`clientId`/`requestId`（string）。
- Headers：`Idempotency-Key`、`X-Client-ID`、`X-Request-ID`；与 body 同名字段同时存在且不相同 → 400（`DEC-04` 推荐；若用户选择 header 优先则调整，但必须确定性并测试）；仅任一提供且合法即可；全部必须满足 `ledger.ValidVisibleASCII` 长度上限（key/requestId 1..128；clientId 1..64）。
- 解析错误/缺失/多余尾随 JSON token/未知字段策略：JSON 解码一次后需确认无尾随非空白 token（否则 400）；未知字段保持忽略以兼容旧客户端（或按 `DEC-04` 决定严格拒绝；推荐保持忽略避免非规格破坏）。缺少必填新字段/非法值一律 400 且不提交 Engine。
- 精度解析：`binding, ok := ex.engine.MarketBindingFor(market)`；若不存在返回 400 `{"msg":"market not found"}`；用 `domain.MarketSpec{PriceScale: binding.PriceScale, QtyScale: binding.QtyScale, TickSize: domain.PriceTicks(binding.TickSize), LotSize: domain.QtyUnits(binding.LotSize)}` 调用 `domain.ParseQtyUnitsNumber/ParsePriceTicksNumber`；禁止全局默认精度、float64、`ParseFloat`、隐式舍入/溢出。
- 构造 `engine.Command{Type: CmdPlaceOrder, Place:&PlaceOrderArgs{..., AccountID, ClientOrderID, UseFixedPoint:true, PriceTicks, QtyUnits}, IdempotencyKey, ClientID, RequestID}`；HTTP 不做 Lookup/去重，提交后等待 Engine Reply。
- 响应：
  - `LIMIT` 成功/重放：200 `{"msg":"limit order placed"}`（保持旧结构）。
  - `MARKET` 成功/重放：200 `{"matches":[{"id": makerOrderID, "price": floatPrice, "size": floatSize}, ...]}`；重放使用持久化 `MatchesSummary` 按同一 binding 转换，确保与首次逐字段一致；无匹配时为 `[]`（保持旧行为，非 null）。
  - `OrderRejected`/`ErrInsufficientLiquidity`：400 `{"msg":"insufficient liquidity"}`（或按既有 `err.Error()` 文本，保持旧结构；持久化摘要仍为 `INSUFFICIENT_LIQUIDITY`）。
  - 其他业务/元数据错误：按 §5.6 映射；fail-stop 500；closed 503。

**DELETE /order/:id**

- 路径 `id`：解析为 uint64 严格十进制（拒绝非数字/负数/0/溢出）；现有 `not-a-number` 返回 400 `{"msg":"order not found"}` 保持不变（`main_test.go:124-176` 兼容）。
- 必填 headers：`X-Account-ID`（十进制 uint64>=1，缺失/非法 400）、`Idempotency-Key`、`X-Client-ID`、`X-Request-ID`（缺失/非法 400，入队前拒绝，无 WAL/Index）。
- `market`：使用 Exchange 配置的首选/默认市场 `MarketETH`（`DEC-04`；多市场配置下由 `EngineConfig` 的首选市场或显式 `ExchangeConfig.DefaultMarket` 决定，不得在 Handler 中全局硬编码其他市场）；将 `CancelOrderArgs{Market, OrderID:id, AccountID}` 提交；若订单不属于该市场，Engine 返回订单不存在（命令级拒绝，无 WAL）。
- 成功/重放：200 `{"msg":"order cancelled"}`；错误按 §5.6；重复撤单 400 `{"msg":"order not found"}` 保持旧结构（注意同 Key/Hash 重复撤单在幂等重放时返回原 200 结果，而不同 Key 第二次撤单因订单已终态返回 400；测试覆盖两者）。

**GET /book/:market**

- 路由不变；调用 `Engine` 查询命令（单写者或只读快照）返回 `BookSnapshot`；从 `MarketBindingFor` 转换价格/数量；未知市场 400 `{"msg":"market not found"}`；响应结构 `OrderbookRep` 不变（`main.go:207-267`）；订单 ID 从 uint64 安全转 int64（越界按内部错误 500，不得静默截断）。
- 查询不写 WAL、不分配 ID、不消耗游标、不进入幂等 Index。

### 6.3 HTTP 错误状态兼容表（`DEC-04` 待确认）

| 场景 | 旧状态/响应 | 新设计 |
|---|---|---|
| 下单/撤单缺少 `accountId`/`clientOrderId`/`X-Account-ID`/`Idempotency-Key`/`X-Client-ID`/`X-Request-ID` 或非法 | 无此校验（旧请求可能成功/业务失败） | **400** `{"msg":...}`（入队前；规格强制） |
| body JSON 解析失败 | 417 空 body | 400 `{"msg":"invalid request"}`（或按 `DEC-04` 保留 417；推荐 400 以满足格式错误前置拒绝） |
| `type` 非 LIMIT/MARKET | 417 `{"msg":"invalid order type"}` | 保持 417（兼容现有测试）或 `DEC-04` 决定 |
| size/price 精度非法/<=0/溢出 | 400/417（现主路径 417 解析错误或 400） | 400 `{"msg":...}`（新契约明确确定性 400；不写 WAL） |
| 未知市场 | 400 `{"msg":"market not found"}` | 保持 |
| 订单不存在/不可撤/重复撤单（不同 Key） | 400 `{"msg":"order not found"}` | 保持（不同 Key）；同 Key/Hash 按幂等重放返回原结果 |
| 幂等冲突 | 400 `{"msg":"idempotency conflict"}` | 保持 400 同结构 |
| 内部/ fail-stop | 500 | 保持 500 同结构（不泄露内部细节） |
| Engine closed | 503 | 保持 503 |

### 6.4 main/server 启动与关闭

- `runServer`：
  1. 解析配置（`WAL_PATH` 默认不变；`EngineConfig` 来自配置/默认包装；见 `DEC-01`），先校验配置（无文件副作用）。
  2. 删除 `runServer` 中先 `os.MkdirAll` 的逻辑（`server.go:31-36`）；由 `OpenStrict` 在配置校验通过后创建缺失目录/WAL，避免配置错误留下空目录/文件（并遵守 `OpenStrict` 全新目录只读预检与清理规则）。
  3. `NewExchangeWithWAL` → `openEngineWithConfig`（`NewExchangeWithConfig` 可扩展）；启动失败直接返回，不监听端口；已创建的临时/新 WAL 按 OpenStrict 语义处理（失败清理/释放锁）。
  4. 监听失败：`ex.CloseWithError()` 关闭 Engine/WAL 并聚合错误（现有语义保持）。
- `serveListener`（`server.go:59-88`）：收到停止信号先 `srv.Shutdown(ctx)`（停止接收新请求并等待活动 handler），再 `ex.CloseWithError()`；保持“HTTP 先关、Engine/WAL 后关”顺序；关闭错误与 HTTP 错误 `errors.Join`。新增测试验证关闭期间进行中的 HTTP 请求可完成、关闭后新请求/命令返回 503/closed、无 WAL 损坏。
- 启动后 Engine 运行期间，HTTP 层不得直接访问 `Engine.state` 或 WAL；所有写通过 `Submit`，查询通过 `CmdGetBook`。

---

## 7. 具体设计 D：Recovery / Snapshot 生命周期（`BLOCKER-03`/`BLOCKER-04`）

### 7.1 严格启动入口与恢复编排（`OpenStrict` 唯一入口）

`OpenEngineWithConfig(path, cfg)` 流程（唯一启动路径）：

1. **配置前置校验**：`cfg` 非空 Markets/结构合法/唯一、`MaxIdempotencyEntries>=1`（调用与 `ledger.NewGenesisState` 相同的校验，失败直接返回，不创建文件/目录；不调用 `OpenStrict`）。
2. **调用 `wal.OpenStrict(absPath, wal.WithSnapshotValidator(validator))`**（`wal/open_strict.go:73-237`）：
   - 唯一 WAL 打开入口；不得调用旧 `wal.Open`；不创建 `.lock`；目录只读预检、同 fd 锁+扫描、失败分类与无副作用语义保持 M-D5 成果。
   - `validator` 捕获：若 Snapshot 存在，`ledger.LoadSnapshotFile(snapshotPath, cfg.Markets, cfg.MaxIdempotencyEntries)`（fail-closed 配置校验 + CXS3 头部/长度/CRC/严格 DTO/不变量校验）结果存入局部 `snapshotState`；返回错误原样传播（`OpenStrict` 包装 `wal: validate snapshot: %w` 并释放锁/关闭 fd）。若 Snapshot 不存在，`snapshotState=nil`。
   - 若存在旧 `CXSN`/未知 magic/旧 WAL/目录未知条目/残尾等：由 `OpenStrict` 按既有错误分类拒绝，启动失败；原文件/目录条目/哈希保持不变，不创建/删除/截断/覆盖（ADR-022）。
   - 注意：`OpenStrict` 仅触发 SnapshotValidator 当目录预检识别到 `CXS3` Snapshot；无 Snapshot 时不调用 validator（合法，走 Genesis+Full Replay）。
3. **WAL 记录读取与 Snapshot 边界校验**（仍在同一个返回的 `*wal.WAL` 实例持有排他锁期间、Engine 启动循环之前执行；不写入 WAL）：
   - `records, err := w.ReadAllRecords()`（`wal/wal.go:323-341`；严格全前缀扫描；若失败关闭 WAL 返回错误，不修改文件）。
   - 校验全前缀连续：`len(records)` 与 `w.LastWALSequence()` 一致；`records[i].WALSequence == uint64(i+1)`（严格扫描已保证，显式断言用于防御与错误分类）。
   - **有 Snapshot**（`snapshotState != nil`）：
     - `S := snapshotState.Cursors.LastAppliedWALSequence`；`ledger.DecodeSnapshotPayload` 已校验 `S == snapshotWALSequence >= 1`；再断言 `S <= w.LastWALSequence()` 且 `S <= len(records)`；否则启动失败（例如 Snapshot 游标 > WAL 尾部）。
     - 必须存在 `recordS := records[S-1]`（索引对应 WALSequence S；若 `len(records) < S` 或记录缺失 → 启动失败；前缀缺口由全前缀扫描/连续断言拒绝，`1..S` 全部存在连续）。
     - 校验记录 S 与 Snapshot Cursors 边界一致：`recordS.WALSequence == S`；`recordS.Batch.CommandSequence == snapshotState.Cursors.LastAppliedCommandSequence`；`len(recordS.Batch.Events)>0`；`recordS.Batch.Events[len-1].Data.EventSequence == snapshotState.Cursors.LastAppliedEventSequence`；`recordS.Batch.CommandType`/事件合法已由 strict decode/Apply 语义；任一不匹配 → 启动失败，不自动修复/回退忽略 Snapshot。
     - 增量 Replay：从 `snapshotState` 开始；对 `records[S:]`（即 WALSequence 从 `S+1` 开始）：
       - 首条必须严格 `WALSequence == S+1`；逐条 `WALSequence == 上一条+1`（如果有跳跃/重复/乱序 → 启动失败；禁止跳过或重复应用 `<=S` 的记录）；
       - 对每条调用 `ledger.ApplyBatch(state, record.Batch, record.WALSequence)`（纯函数，不调用 Planner/MatchPlan/重新撮合/重新分配 ID）；错误则启动失败并关闭 WAL，状态不发布。
     - 恢复结束后断言 `state.Cursors.LastAppliedWALSequence == w.LastWALSequence()`；不满足 → 启动失败。
   - **无 Snapshot**（`snapshotState == nil`）：
     - 调用 `ledger.NewGenesisState(cfg.Markets, cfg.MaxIdempotencyEntries)` 构造 Genesis（Accounts/Assets 为空、Cursors 全 0/Next*=1、Markets/空 Orderbooks、Control.ConfigHash=MarketsConfigHash）；验证不变量（已由构造函数校验）。
     - 若 WAL 为空（`w.LastWALSequence()==0`）：直接使用 Genesis 启动（空 WAL 合法）；若 WAL 非空：从 WALSequence 1 起 Full Replay `records[0:]`：断言首条 `WALSequence==1`、逐条连续；逐条 `ledger.ApplyBatch(state, batch, batch.WALSequence)`；任一失败启动失败；结束后断言 `state.Cursors.LastAppliedWALSequence == w.LastWALSequence()`。
     - WAL 中不得出现市场创建/修改/删除事件：schema 无此类 EventType；严格解码未知 EventType 拒绝；补充断言检查每个 Batch 的 Event.Type 属于 §5 白名单（strict decode 已保证）且不存在修改 `Markets` 字段的事件；若未来 schema 引入则规格变更，不在此处理。
   - **无 Snapshot 与有 Snapshot 互斥**：有 Snapshot 路径不得先做 Full Replay；无 Snapshot 路径不得加载旧数据；Snapshot 加载失败不得 fallback 到 Full Replay（规格 §6.3 禁止回退忽略 Snapshot）。
   - **正式启动不做 Full Replay 对比**：上述仅做 Snapshot+Incremental（或 Full Replay 单独路径）；`Snapshot+Incremental` vs `WAL Full Replay` 深相等比较由测试/可选验证模式执行（§9；通过包内恢复辅助/复制临时目录分别运行两路径）。
4. **启动失败处理**：任意步骤失败 → `w.Close()`（释放锁、关闭 fd；对新建 WAL 按 `OpenStrict` 已清理规则处理；对既有 WAL 不写入/不截断/不改字节）、清理 ephemeral 临时目录（若适用）、返回包装错误；不得启动 goroutine、不得接受命令、不得发布状态。启动错误分别可 `errors.Is` 识别（`wal` 错误 sentinel、`ledger` snapshot sentinel、`ErrEngineClosed` 不用于启动）。
5. **成功启动**：构造 `Engine{markets: copy of bindings, wal: w, snapshotPath: ..., state: atomic store recovered state, ...}`，起 `run()` goroutine；此时 `state.Cursors.LastAppliedWALSequence == w.LastWALSequence()` 成立，后续每批提交前再次断言（§5.3）。

### 7.2 Snapshot 边界不变量与错误语义汇总

| 检查项 | 预期 | 错误/行为 |
|---|---|---|
| `snapshotWalSequence == cursors.lastAppliedWALSequence >= 1` | 已在 `DecodeSnapshotPayload` 校验（`ledger/snapshot.go:998-1191`） | `ledger.ErrSnapshotInvalidState` / `ErrSnapshotInvalidPayload`；启动失败 |
| Snapshot 存在但 WAL 尾部 < S | `S > lastSeq` | 启动失败（拒绝；不截断 WAL、不修改 Snapshot） |
| WAL 缺少记录 S 或 `1..S` 前缀缺口（如 1..98,100,101 且 Snapshot@100） | 前缀扫描/显式连续性失败 | 启动失败（`wal.ErrSequenceGap`/`ErrCorruptWAL` 或恢复错误）；禁止跳过/回退 |
| 记录 S 的 `CommandSequence`/末尾 `EventSequence` 与 Snapshot Cursors 不一致 | 不匹配 | 启动失败 |
| 增量首条 WALSequence != S+1 | 不匹配 | 启动失败 |
| Snapshot Markets/ConfigHash/MaxIdempotencyEntries 与启动配置不一致 | `ValidateMarketsConfig`/上限比较 | `ErrSnapshotInvalidState`/`ErrSnapshotInvalidPayload`（配置缺失/非法 `ErrSnapshotInvalidConfig`） |
| Snapshot 文件损坏/截断/CRC/未知字段/重复 key/非法 clientOrderId/不变量失败 | 严格解码/校验 | 对应 `ledger.ErrSnapshot*`；启动失败；原文件不变 |
| 旧 `CXSN` Snapshot / 旧 `CXWL` WAL / 未知 magic/版本/类型/flags/残尾 | 严格拒绝 | `wal` 错误分类（M-D5 矩阵）；原文件与目录条目/哈希不变 |
| 目录含非白名单条目/无 WAL 有 Snapshot | 拒绝 | `ErrUnexpectedDataDirEntry`；不创建文件/锁 |
| `SnapshotWALSequence==0` 保存或加载 | 拒绝 | `SaveSnapshot` 返回确定性错误不创建文件；加载 `ErrSnapshotInvalidState` |
| 恢复后 `Cursors.LastAppliedWALSequence != WAL.LastWALSequence()` | 不一致 | 启动失败；运行期下次写命令 fail-stop |
| 旧数据/旧目录 | 不迁移、不删除、不覆盖 | 启动失败并保留原目录/字节（ADR-022） |

### 7.3 CXS3 Snapshot 保存/加载实现边界

- 持久化函数复用 `ledger.EncodeSnapshotRecord`/`SaveSnapshotFile`/`LoadSnapshotFile`（`ledger/snapshot.go:672,2548,2601`）：
  - `SaveSnapshotFile` 已实现临时文件（同目录）→ write → fsync → close → rename → 目录 fsync，失败清理临时文件；不改变旧 Snapshot 与在线状态。`EncodeSnapshotRecord` 校验 `snapshotWalSequence>=1`、市场非空、配置哈希、Cursor/不变量。
  - `LoadSnapshotFile` 入口 fail-closed expected 配置校验；大小上限 64 MiB payload；严格解码/不变量；旧 `CXSN` 返回 `ErrSnapshotLegacyFormat`。注意当前 `LoadSnapshotFile` 先 `os.ReadFile` 再检查大小（D3 `R-09` 已知残余：超大文件先占内存再拒绝）；本设计不改变字段/格式，但建议在实施中（若获授权改 `ledger/snapshot.go`）先 `os.Stat` 检查 `MaxSnapshotFileSize` 再读取，作为低风险加固并在测试中验证；不改变错误语义。
  - 目录 fsync 失败（`DEC-03`）：`SaveSnapshot` 必须返回错误，不得报告成功；建议 `ledger/snapshot.go` 将 rename 后目录 fsync/close 失败包装为可识别 `ErrSnapshotDirSyncUncertain`（不删除已 rename 文件；不清理旧文件），Engine 原样包装返回；文档/测试明确“新快照是否持久化可见”为 UNKNOWN（取决于文件系统崩溃语义）；不宣称断电安全。
- `engine.SnapshotPathForWAL(walPath)` 保持 `walPath + ".snapshot"`（与 `wal.OpenStrict` 白名单 `<walPath>.snapshot` 对齐；`engine/snapshot.go:46-49` 保留函数名/语义）；删除旧 `SnapshotMagic/"CXSN"` 常量和旧 `encodeSnapshotPayload`/`buildSnapshotRecord`/`loadSnapshot`/`decodeSnapshotPayload` 逻辑（由 `ledger` 取代；测试改用 `ledger` 常量或引擎包装测试辅助）。

### 7.4 Snapshot 生命周期锁、Close 与线性化（`BLOCKER-04`）

**字段与锁层级**（Engine 结构）：

- `state atomic.Pointer[ledger.StateStore]`（published immutable Candidate）
- `lifecycleMu sync.Mutex`（替代/取代旧 `snapshotMu`；不再单独使用 `snapshotMu`，除非作为内部别名且不双重锁）
- `closing atomic.Bool`（原子读取，不依赖 `mu`）
- `mu sync.RWMutex` + `closed bool`/`closeOnce`/`closeErr`（用于 Enqueue/close 状态与等待；Close 不得在持 `mu` 时等待 `done`/`lifecycleMu`）
- `done chan struct{}`（单写者循环退出信号）
- `failMu/failErr`（fail-stop）
- `wal` 接口/句柄（仅单写者提交写、Close 时关闭）

**锁层级与禁止反转**：

- `lifecycleMu` 为内层锁；持有 `lifecycleMu` 期间**不得**获取 Engine 命令队列/channel 发送锁、`wal.mu`、WAL 文件锁、`e.mu`、`failMu` 或其他可能阻塞单写者/Close 的锁；只读取 published 原子指针并执行 Snapshot 文件写入（以及调用 `ledger.SaveSnapshotFile`，后者仅文件系统 I/O，不接触 Engine 锁）。
- 单写者循环（`run/execute`）永不获取 `lifecycleMu`；`SaveSnapshot` 永不等待单写者循环/命令 channel；`Cleanup`（临时文件）仅由持锁的 `SaveSnapshot` 或启动失败路径/ledger 内部负责。
- `closing` 只原子读写；`Enqueue` 通过 `mu.RLock` 检查 `closed`（并检查 `closing` 或 `closed`，保证 Close 开始后新命令拒绝）；`SaveSnapshot` 入口不使用 `mu`，使用 `closing.Load()` + `lifecycleMu`。

**`SaveSnapshot` 状态机**：

1. `if e.closing.Load() { return ErrEngineClosed }`
2. `e.lifecycleMu.Lock(); defer e.lifecycleMu.Unlock()`
3. 取锁后再次检查 `if e.closing.Load() { return ErrEngineClosed }`（覆盖在锁等待期间 Close 已开始；不创建任何文件）。
4. 读取 `state := e.state.Load()`；若 `state == nil` 或 `state.Cursors.LastAppliedWALSequence < 1`（空 Genesis/尚未有 WAL 批）：返回确定性错误（例如 `ErrSnapshotEmptyState`/包装 `ledger.ErrSnapshotInvalidState`），不创建文件、不改旧 Snapshot。
5. 线性化点：此 `state` 是当前 published Candidate（原子指针；不可变）；`SnapshotWALSequence` 必须等于该 `state.Cursors.LastAppliedWALSequence`（同一点取得，不得读取更新的 WAL 序号配对旧状态）。
6. 调用 `ledger.SaveSnapshotFile(e.snapshotPath, state)`（可能阻塞于文件 I/O，仍持 `lifecycleMu`；测试通过包内钩子在不持其他锁的前提下阻塞）；
   - 失败：返回包装错误（包装 `ledger` 错误链）；旧 Snapshot 保持（若失败在 rename 前）；不清理/不改变已发布 Candidate；不影响在线写命令；若为 rename 后目录 fsync 失败，返回错误且不报成功（UNKNOWN 语义，`DEC-03`）。
7. 返回成功/错误并释放 `lifecycleMu`。

**`CloseWithError`/`Close` 状态机**：

1. 由 `closeOnce.Do` 串行化（幂等）；获取 `e.mu.Lock()`，设置 `e.closed = true`，`e.closing.Store(true)`，关闭 `stop` channel，`e.mu.Unlock()`。此后 `Enqueue` 在 `mu.RLock` 下看到 `closed` 返回 `ErrEngineClosed`；新 `SaveSnapshot` 见 `closing=true` 立即返回 `ErrEngineClosed`。
2. 等待单写者循环退出：`<-e.done`。单写者 `run` 收到 `stop` 后按既有语义排空已入队命令（`engine/engine.go:238-252`）并执行，完成它们的提交/回复，然后退出并关闭 `done`；不在此处关闭 WAL（见步骤 4）。
3. 获取并释放 `lifecycleMu`：`e.lifecycleMu.Lock(); e.lifecycleMu.Unlock()`。若此时有 SaveSnapshot 正持锁执行，等待其完整结束（含临时文件清理或 rename/失败清理）；若已有多个 SaveSnapshot 在等锁：Close 设置 `closing=true` 后，它们获锁后复查 `closing.Load()` 返回 `ErrEngineClosed` 且不写文件（不论它们与 Close 谁先获得锁，均不会在 Close 开始后创建新文件；最多等待一个正在执行的保存）。
4. 释放 `lifecycleMu` 后关闭 WAL（`e.wal.Close()`，错误加入 `closeErr`）并执行 `cleanup`（ephemeral 临时目录删除，错误加入）；顺序保证进行中 Snapshot 不依赖 WAL、Wait/close 不会在 Snapshot 写文件期间关闭/删除底层目录。
5. 关闭完成后 `done` 已关闭、WAL fd 锁已释放；不得再开始新的 Snapshot 保存（closing 永远 true）。
6. 注意：`run()` 的 defer 不得提前关闭 WAL/cleanup；只在 `CloseWithError` 内关闭/清理（或由 `Close` 调用同一路径），确保 `BLOCKER-04` 顺序。若 `run` 因未预期 panic 退出，仍需保证 `done` 关闭与后续 Close 可完成（设计顶层 recover/统一退出）。

**线性化与多 SaveSnapshot**：

- 多个并发 `SaveSnapshot` 按取得 `lifecycleMu` 顺序串行化、依次完成；每次在持锁后读取 published 状态，因此后完成者对应更晚或相同发布状态；旧状态不可能覆盖新状态（不允许在锁外捕获状态导致乱序）。
- SaveSnapshot 不阻塞命令提交（单写者不取 `lifecycleMu`；`state.Store` 无锁）；并发测试：阻塞一次保存期间提交若干命令并发布新 Candidate，随后释放保存并启动另一次保存，断言旧保存不会覆盖新保存、最终 Snapshot 对应最新发布状态（或相等序列），Snapshots 均通过 CXS3 校验且与对应 WAL 前缀一致。
- 失败 Snapshot 不破坏旧 Snapshot/在线状态：临时文件清理；旧 Snapshot 字节不变；后续写命令正常。

**旧测试语义取代**：

- `engine/snapshot_stage236c_c9_test.go:294-305` 的 “Close must not wait for SaveSnapshot” 断言与规格 §6.2 冲突。重写为：**Close 必须等待进行中的 SaveSnapshot 完成（含 rename/清理）后才关闭 WAL/删除资源**；在 Close 开始前/期间排队的 SaveSnapshot 获锁后复查 `closing` 返回 `ErrEngineClosed` 且不写文件；Close 完成后 SaveSnapshot 立即返回 `ErrEngineClosed`。不得保留旧断言文件/旧语义。`TestStage236CC9CloseDuringBlockedSaveSnapshot` 等需按新语义改名为 `engine/snapshot_test.go` 中的新测试（或重写保留语义）；`TestSnapshotEmptyStateSaveAndLoad` 改为断言空状态保存被拒绝（规格 §4.1/§6.1）。

### 7.5 旧路径退场、兼容与 ADR-022

按规格 §5.2/§6.3/§6.4 与 `DEC-02` 推荐执行：

1. **在线/启动路径禁用**：`engine`、`main.go`、`server.go`、`engine/snapshot.go` 不得调用 `wal.Open`、`wal.Append(domain.EventBatch)`、`wal.ReadAll`/`ReadFrom`/`Scan`、旧 `engine` CXSN 编解码、`domain.StateStore`/`domain.EventBatch`（`main` 仅可使用 `domain` 的纯 decimal 工具，或改为等价本地解析 helper，不引用旧状态/事件）。Engine WAL handle 接口限定为 `{AppendExpected, NextSequence, LastWALSequence, ReadAllRecords, Close}`（具体接口按 P2 实现；不包含旧 `Append`/旧 `ReadAll`）。
2. **移除或隔离旧 API**：推荐移除生产导出 `wal.Open`、`wal.Append(domain.EventBatch)`、`wal.ReadAll`、`wal.ReadFrom`、`wal.Scan`、`wal.TailTruncatedBytes` 及旧 `scanFile` 截断实现；移除旧 `encodePayload`/`decodePayload` 及仅旧路径使用的旧 domain codec（保留 `looksLikeLegacyDomainPayload` 只读识别与严格的 `decodeStrictEventBatch`）。旧 WAL 测试 fixture 必须在 `_test.go` 构造旧格式帧（含旧 `CXWL` v1 头、CRC 与旧 domain JSON 字段），用于验证 `OpenStrict` 返回 `ErrLegacyWALFormat` 且文件字节不变。若用户选择“隔离”而非移除，则旧代码必须移入不可被 `engine`/`main`/`server` 引用的内部隔离位置（例如仅测试文件/明确不复用），并满足 FZ-01 不可达静态检查；不得产生新调用方。
3. **`domain` 包**：保留既有 `domain` 包（含 `decimal.go` 解析工具与其测试）但不再被在线状态/事件/WAL/Snapshot 路径使用；不在本任务删除 `domain` 文件（除非用户另行授权）。FZ-01 静态检查仅禁止 `domain.StateStore`/`domain.EventBatch`/`domain.NewStateStore`/`domain.EventBatch` 在非 `domain` 包生产代码中的引用，允许 `domain` 纯 decimal 工具引用。
4. **旧数据兼容（ADR-022）**：不迁移、不读取旧格式数据；启动时 `OpenStrict` 识别旧 Snapshot `CXSN`（`ErrLegacySnapshotFormat`）、未知/损坏 Snapshot（`ErrUnsupportedSnapshotFormat`）、旧 WAL payload/旧 domain 事件（`ErrLegacyWALFormat`）、不支持的 magic/version/recordType（`ErrUnsupportedWALFormat`）、损坏/残尾/序列（`ErrCorruptWAL`）、未知目录条目（`ErrUnexpectedDataDirEntry`）；拒绝前不创建任何文件/锁、不删除/截断/覆盖，测试断言目录条目列表与原文件 SHA-256 不变。全新数据目录才允许创建 WAL/后续 Snapshot；运维需显式切换到全新目录（文档不自动迁移）。
5. **旧 `wal.Open` 锁互斥测试迁移**：M-D5 的旧/新互斥测试（`TestOpenStrictRejectsLegacyOpenLock` 等）在旧 `Open` 移除后不再适用；迁移为：① 旧格式 WAL/Snapshot 识别拒绝且字节不变；② `OpenStrict` 并发唯一胜出/锁互斥/失败清理（保留）；③ 旧 `Open` 不存在/不可达静态断言（FZ-01）。若 `DEC-02` 选“隔离”则保留互斥测试，但不得有生产调用方。
6. **兼容影响**：旧 Stage 3.5 数据目录无法由 Stage 3.6 恢复（ADR-022）；旧 HTTP 客户端必须补齐新元数据（§6）；旧 Go 调用方 `OpenEngineWithMarketSpecs`/`PlaceOrderArgs`/`CancelOrderArgs`/`StateSnapshot` 返回类型等需要按 §8 迁移；仓库外调用方状态 `UNKNOWN`。

### 7.6 WAL/State 一致性运行期约束

- 启动恢复后、每批提交前：`state.Cursors.LastAppliedWALSequence == wal.LastWALSequence()` 且 `expected == state.Cursors.LastAppliedWALSequence+1 == wal.NextSequence()`；不一致即 fail-stop（§5.3 步骤 4）。
- 任何组件不得绕过 Engine 直接写 WAL 或修改 `ledger.StateStore`；`wal.OpenStrict` 只由 Engine 启动路径调用；测试可直接调用 `wal`/`ledger` 低层 API 做单元/恢复构造。
- Replay 只调用 `ledger.ApplyBatch`，不调用 Planner/MatchPlan，不重新撮合、不重新分配业务 ID、不修改 Batch；同一事件 Apply 语义与 Live Commit 一致（`ledger/apply.go` 纯函数）。
- `StateStore` 不变量/静态 Cursor 不变量由 `ledger.ApplyBatch`/`NewGenesisState`/Snapshot 校验强制；Engine 不缓存派生余额/订单簿替代 ledger 状态。

---

## 8. 接口与行为变更清单

### 8.1 导出 API 变更（引擎/HTTP/WAL/Ledger/Matching）

| 包/符号 | 变更 | 兼容性/说明 |
|---|---|---|
| `engine.Engine.state` / `StateSnapshot()` | 状态类型 `domain.StateStore` → `ledger.StateStore`；`StateSnapshot()` 返回 `*ledger.StateStore` 深拷贝 | Go API 破坏；所有旧引擎测试/调用方迁移；不暴露内部指针 |
| `engine.EngineConfig` / `OpenEngineWithConfig` / `NewEngineWithConfig` | 新增（`Markets []ledger.MarketBinding`, `MaxIdempotencyEntries uint64`）；配置校验无副作用 | 新规范入口；`DEC-05` |
| `engine.OpenEngine` / `NewEngine` / `NewEngineWithMarketSpecs` / `OpenEngineWithMarketSpecs` | 保留兼容包装（默认配置/显式配置）；旧 `domain.MarketSpec` 参数入口移除或改为显式 `EngineConfig` 包装（推荐移除旧签名，避免双配置源） | 仓库内调用方迁移；仓库外 `UNKNOWN` |
| `engine.MarketBindingFor(market)` | 新增；实例唯一市场配置查询 | HTTP 必须使用实例 binding；`MarketSpecFor` 仅可保留纯格式转换兼容 |
| `engine.CommandType` | 保留 `CmdPlaceOrder`/`CmdCancelOrder`/`CmdGetBook`，新增 7 个管理/模拟入账/资金模式常量 | 内部 API；无 HTTP 管理路由 |
| `engine.Command` / `PlaceOrderArgs` / `CancelOrderArgs` | `PlaceOrderArgs` 增 `AccountID`；`CancelOrderArgs` 增 `AccountID`（`OrderID` 类型对齐 uint64 或显式 >0 校验）；`Command` 新增管理参数指针字段；顶层元数据保持/强制 | Go API 变更；旧调用方须补齐 |
| `engine.Reply` | 增 `ManagementResult *wal.ManagementResult`、`OriginalResponseSummary *wal.ResponseSummary`、`MatchesSummary []wal.MatchSummary`；保留 `Matches`/`Book`/序号字段 | 扩展；`IdempotentReplay`/`OrderID`/序号语义按 §5.2 |
| `engine` 错误 | 复用/新增 sentinel：`ErrIdempotencyConflict`（现为 `domain.ErrIdempotencyConflict` 别名，改为 engine/ledger 独立 sentinel 或保持 errors.Is 兼容）、`ErrResourceLimit` 包装、`ErrEngineClosed`/`ErrEngineFailed`/`ErrInternalState`、`ErrSnapshotEmptyState`/`ErrSnapshotDirSyncUncertain` 按 `DEC-03`；`ErrInvalidCommand`/`ErrMarketNotFound`/`ErrOrderNotFound`/`ErrInsufficientLiquidity` 保持 | 错误语义表 §5.6；HTTP 不泄露内部状态 |
| `engine.SaveSnapshot()` | 使用 `lifecycleMu`/`closing`；空状态确定性错误；调用 `ledger.SaveSnapshotFile`；目录 fsync 失败 UNKNOWN/错误 | 行为变更（规格 §6.2）；旧空状态保存成功测试作废 |
| `engine.Close()/CloseWithError()` | 先 closing/停止入队/drain，再等待 `lifecycleMu` 进行中 Snapshot，后关闭 WAL/cleanup | 行为变更（规格 §6.2）；旧 c9 断言作废 |
| `engine` 旧导出快照常量/函数（`SnapshotMagic`, `MaxSnapshotPayloadSize`, 旧 `loadSnapshot` 等） | 移除/替换为 `ledger` CXS3 常量与函数；保留 `SnapshotPathForWAL`/`Engine.SnapshotPath` | 旧测试迁移；外部调用方 `UNKNOWN` |
| `matching` | 新增 7 类 `Plan*` 与对应 Input；既有 `CommandMeta`/`PlaceInput`/`CancelInput` 保持整改定稿；不删除/放宽校验 | 订单 Planner 测试保持；新 Planner 纯函数 |
| `ledger` | 原则上不改；若批准最小增强：`LookupIdempotency` 只读 helper、`ErrSnapshotDirSyncUncertain`、包内 Snapshot 故障注入点、`LoadSnapshotFile` 先 stat 限大小 | 不改变 CXS3 DTO/严格校验/不变量/Clone/Apply 语义；`NewGenesisState`/`ValidateMarketsConfig`/`ErrSnapshotInvalidConfig` 等整改成果不变 |
| `wal` | 在线唯一入口 `OpenStrict`；`AppendExpected`/`NextSequence`/`ReadAllRecords`/`Close` 保持；旧 `Open`/`Append(domain.EventBatch)`/`ReadAll`/`ReadFrom`/`Scan` 等按 `DEC-02` 退场 | 错误分类/fail-closed 语义不变；旧测试迁移 |
| `main.go` / `server.go` | `Exchange` 使用新 Engine；`NewExchangeWithWAL` 适配新配置（新增配置入口）；请求/响应契约按 §6；`runServer` 不再提前 `MkdirAll` | 旧客户端需补齐元数据（规格强制）；成功/错误 JSON 结构保持 |

### 8.2 错误语义变更（不可误用）

- `ErrInsufficientLiquidity`：`PLACE_MARKET` 被拒（`OrderRejected`）时首次与重放均返回；属于**已持久化业务结果**，不是 fail-stop；`Reply.OriginalResponseSummary` 保留 `{400,"REJECTED","INSUFFICIENT_LIQUIDITY"}`；HTTP 400 结构不变。
- 幂等冲突（`ErrIdempotencyConflict`）/资源上限（包装 `ErrResourceLimit`）/业务拒绝：不写 WAL、不持久化 Index、不 fail-stop；后续命令可继续。
- WAL append/fsync 失败、返回序号不一致、内部不变量/panic、状态/WAL 序号背离：fail-stop 持久错误，后续写命令全部同一错误；不得降级为业务拒绝。
- 旧 `domain.ErrIdempotencyConflict` 引用移除（若外部兼容需要可保留 alias，但设计推荐独立 engine sentinel 并测试 `errors.Is`）。
- `ledger.ErrSnapshotInvalidConfig`（fail-closed）、`wal.ErrLegacySnapshotFormat`/`ErrLegacyWALFormat`/`ErrUnsupported*`/`ErrCorruptWAL`/`ErrSnapshotValidationRequired`、`ledger.ErrLegacyReservationCarrier`、`matching.ErrInvalidCommandMeta/ErrRequestHashMismatch/ErrCursorMismatch`、`wal.ValidClientOrderID` 等整改 API 保持语义不变。

### 8.3 不得违反的整改决议核对表（实施/审查检查项）

- [x] Snapshot 配置 fail-closed（无 nil/0 跳过）；- [x] `clientOrderId` 统一校验（Codec/Apply/静态/Snapshot）；- [x] `CommandMeta` 唯一元数据、零/错配 Hash 拒绝、只读 Cursors 校验；- [x] `AddMarket` 已移除、Genesis 显式配置、静态/运行时资产边界；- [x] 旧 Reservation 载体返回 `ErrLegacyReservationCarrier` 且非 `ErrInvalidIdempotency`；- [x] `OpenStrict` 错误分类/失败无副作用/无截断/锁语义/`SnapshotValidator` 持锁；- [x] `scanStrictFile` 无截断分支、Snapshot 编码确定性/解码严格；- [x] 旧路径不进入在线/启动路径。
- 未来实施不得为方便 Engine 集成恢复 `nil/0` Snapshot 配置、放宽 `CommandMeta` 校验、重新允许旧 Reservation 载体、恢复 `AddMarket`、绕过 `OpenStrict` 调旧 `wal.Open` 或把 `fail-stop` 错误包装为业务错误。

---

## 9. 测试设计（单元 / 集成 / HTTP / 子进程 / 故障注入 / 并发 / Reference）

### 9.1 测试文件命名与通用规则

- 遵循 `a.go → a_test.go`（如 `engine/management.go` → `engine/management_test.go`，`engine/recovery.go` → `engine/recovery_test.go`）；不得新增 `*_extra_test.go`；无对应生产文件的旧场景测试文件按 §3.5 合并/退役。
- 每个 FZ 目标测试名必须按规格 §7.3 精确落位；测试函数必须真实断言对应验收点，不得仅检查“无错误”。
- 故障注入必须标明级别：**函数变量级注入**（包内可替换函数/字段，默认真实实现，测试 defer 复位、不并行）、**接口/fake 边界注入**（测试 WAL/文件系统接口）、**真实 syscall/OS 边界**（本设计未声称执行；若后续执行需明确）、**子进程 SIGKILL**（仅进程崩溃）、**真实断电/硬件缓存丢失**（`UNKNOWN`，不可用 SIGKILL 冒充）。
- 测试串行化：涉及包内全局注入变量/钩子的测试不得 `t.Parallel()`，必须 defer 恢复；`-race` 必跑。
- 禁止 sleep/随机时序决定并发测试通过；使用 channel/WaitGroup/gate 同步；随机模型固定 seed 并输出最小复现。
- 不删除/弱化已整改有效断言；旧领域/旧路径测试迁移时保留等价覆盖或明确记录退役理由。

### 9.2 FZ-01～FZ-11 目标测试与验收矩阵

| FZ | 目标测试名（规格 §7.3） | 建议落位文件 | 核心断言/场景 | 故障边界/注入 | 目标状态 |
|---|---|---|---|---|---|
| FZ-01 单一 schema 严格 Codec | `TestStage36FZ01StrictSchemaCodecRoundTrip`、`TestStage36FZ01OldOnlinePathUnreachable`、`TestStage36FZ01IdentifierLimitsRejected` | `wal/codec_test.go`、`wal/open_strict_test.go`（或 `engine/recovery_test.go` 静态可达性） | 19 类 payload + Batch + Envelope 严格 round-trip 与未知/缺省/null/重复/类型/枚举/宽度拒绝；标识符限制（clientId 1..64、key/idempotencyKey/requestId 1..128、clientOrderId 1..64，ASCII `0x21..0x7E`，边界 `!`/`~` 合法，空格/控制/非 ASCII 拒绝）；静态/编译检查旧 `wal.Open`/`Append(domain.EventBatch)`/`domain.StateStore`/`CXSN` 不在生产在线路径；旧 WAL/Snapshot 被严格入口拒绝 | 严格 Codec 拒绝路径；静态源码/编译可达性；旧格式识别（不修改文件） | `NOT COVERED`（实施后目标 PASS） |
| FZ-02 幂等永久保留 | `TestStage36FZ02IdempotencyRetentionPermanent`、`TestStage36FZ02IdempotencySurvivesSnapshotReplayRestart` | `engine/execution_test.go`、`engine/recovery_test.go`/`persistence_test.go` | Index 记录 `expiresAt=null`、`retentionPolicy=permanent`；Lookup 不做过期过滤；无清理路径；同 Key/Hash 重放返回原结果不增 WAL/Index；Snapshot+增量/Full Replay/重启后 Index 全量深相等并重放原结果；重复 Key 不覆盖/不复活 | 永久保留断言；Snapshot/Replay/重启路径；静态无清理入口 | `NOT COVERED` |
| FZ-03 Command/Scope | `TestStage36FZ03CommandScopeMatrix`、`TestStage36FZ03RejectUnknownCommandScope`、`TestStage36FZ03RequestHashVectors` | `ledger/batch_validation_test.go`、`ledger/idempotency_test.go`、`engine/management_test.go` | 10 类 CommandType 与 Scope/ResultKind/ManagementResult/事件集合法映射矩阵；未知 CommandType/Scope/ResultKind 拒绝；V1/V2 固定向量逐字节精确；10 命令 RequestHash 独立复算与非空 `requestId`/`clientId`/`idempotencyKey`/成对元数据 | Codec+Apply 枚举/映射校验；固定向量；独立复算参考 | `NOT COVERED` |
| FZ-04 Result Union | `TestStage36FZ04ResultUnionValidation`、`TestStage36FZ04ResultSequenceHashMatch` | `ledger/batch_validation_test.go`、`wal/codec_test.go` | 所有 ResultKind Union 字段唯一匹配；不适用字段必须缺省（`OrderID=nil`/`MatchesSummary=nil`/`ManagementResult=nil`）；ORDER 的 OrderID/MatchesSummary 与事件逐项匹配；ManagementResult 与事件 payload 逐项匹配；WAL/Command/Event 序列范围、Hash 非零、CreatedAt 匹配；非法/伪造拒绝且状态不变 | Apply 字段/Union/序号/Hash 校验；严格 Codec 解码 | `NOT COVERED` |
| FZ-05 Envelope Scope | `TestStage36FZ05EnvelopeScopeIsolation`、`TestStage36FZ05IdempotencyScopeIndependent` | `ledger/batch_validation_test.go`、`ledger/apply_test.go` | GLOBAL 事件要求 `market=""`，MARKET 事件要求市场非空且存在；管理/资金/账户事件误用 MARKET、订单事件误用 GLOBAL 拒绝；幂等 Scope 与 Envelope Scope 相互独立（不可推断/复用）；同 Idempotency-Key 不同 Scope 独立记录/重放，不冲突；同 Scope 不同 Hash 冲突 | Codec+Apply Scope 校验；Key 复合身份 | `NOT COVERED` |
| FZ-06 模拟入账 | `TestStage36FZ06SimulatedCreditNoReservation`、`TestStage36FZ06RejectForgedReservationEntry` | `ledger/apply_test.go`、`matching/management_planner_test.go`、`engine/management_test.go` | 成功批次仅 Credit + Journal：Journal.ReservationID=0、SourceType=SIMULATED_CREDIT、Posting 双笔平衡、`CreditID=SourceID`、`SourceOrdinal=1`、无 Reservation/ReservationEntry；伪造含 ReservationCreated/ReservationEntry 的批次拒绝且状态不变；Planner 生成与 Apply 对齐 | Apply 资金/Reservation 校验；Planner 生成 | `NOT COVERED` |
| FZ-07 Funding CREATED | `TestStage36FZ07FundingCreatedUniqueAndBalanced`、`TestStage36FZ07RejectDuplicateMissingMisboundFunding` | `ledger/apply_test.go`、`ledger/order_test.go`、`engine/execution_test.go` | ReservationCreated 唯一派生 CREATED Entry（字段/Version=1/SourceOrdinal=1/Amount/Before/After/FundingJournalID）；Funding Journal 与 Reservation 双向闭合、借贷平衡；重复/缺失/错绑拒绝且状态不变 | Apply Reservation/Journal 校验；Engine order flow | `NOT COVERED` |
| FZ-08 零值 | `TestStage36FZ08ZeroValuePreservation`、`TestStage36FZ08RejectZeroPostingEntryMutation` | `wal/codec_test.go`、`ledger/apply_test.go`、`ledger/snapshot_test.go` | `BuyerReleasedQuote=0` 显式保留且不创建零金额 Entry/Posting；零 Posting/Entry/Mutation 拒绝；缺省/null/0 区分在严格 Codec 与 Snapshot 编解码中保持；`SellerBaseReleased=0` 固定 | 严格 Codec presence/零值；Apply 拒绝 | `NOT COVERED` |
| FZ-09 Funded Order | `TestStage36FZ09FundedOrderFieldsFrozen`、`TestStage36FZ09RejectedOrderNoFundingFacts` | `ledger/order_test.go`、`ledger/apply_test.go`、`engine/execution_test.go` | 每种 Order 事件 AccountID/ReservationID/Side/Type/Price/Size/Version/PlacementSeq 等冻结字段逐项校验；OrderRejected 仅 OrderID、无 Reservation/Journal/Entry/资金/进簿；篡改字段拒绝且状态不变 | Apply 订单/结算校验；Engine 订单执行 | `NOT COVERED` |
| FZ-10 AppendExpected | `TestStage36FZ10AppendExpectedConcurrentSingleWinner`、`TestStage36FZ10FailedAppendNoPublish`、`TestStage36FZ10PublishSameCandidate` | `wal/append_expected_test.go`、`engine/execution_test.go`、`engine/recovery_test.go` | WAL 锁内同 expected 并发仅一个成功，其余 `ErrSequence*` 且不写；Engine 注入 Append/fsync 错误/返回序号不一致/序号竞争 → fail-stop、不发布、状态不变、后续写命令拒绝；成功提交发布同一 Candidate（指针/内容一致，无 WAL 成功后再 Apply）；重启后完整记录被 Replay；WAL 成功后发布前 SIGKILL 重启包含该 Batch | 并发同 expected（goroutine barrier）；函数级/接口级失败注入；子进程 SIGKILL（仅进程崩溃） | `NOT COVERED` |
| FZ-11 来源唯一键 | `TestStage36FZ11SourceTypeUniqueness`、`TestStage36FZ11EntrySourceIncludesReservationID` | `ledger/reservation_test.go`、`ledger/apply_test.go`、`ledger/journal_test.go` | Journal SourceType 与 ReservationEntry SourceType 分离校验；Journal 唯一键 `(sourceType,sourceId,sourceOrdinal)` 重复拒绝；Entry 主键 `(reservationId,eventSequence)` 与来源键 `(reservationId,sourceType,sourceId,sourceOrdinal)` 含 reservationId 隔离；不同 Reservation 同来源不误冲突、同 Reservation 重复来源拒绝；状态不变 | Apply 来源唯一键校验 | `NOT COVERED` |

**目标测试执行命令（实施后逐项执行并记录；当前未执行）**：

```bash
go test -count=1 -v ./wal/ -run 'TestStage36FZ0[1-9]|TestStage36FZ1[01]'
go test -count=1 -v ./ledger/ -run 'TestStage36FZ0[1-9]|TestStage36FZ1[01]'
go test -count=1 -v ./matching/ -run 'TestStage36FZ0[1-9]|TestStage36FZ1[01]|TestPlan'
go test -count=1 -v ./engine/ -run 'TestStage36FZ0[1-9]|TestStage36FZ1[01]|TestStage36'
go test -count=1 -v ./... -run 'TestStage36|TestHTTP|TestStage236'
```

（实际命令按测试落位选择；证据必须逐项列出 FZ 编号、测试函数名、完整命令、输出摘要、Commit/工作区指纹、故障边界级别；不得用 `go test ./...` 整体结果替代逐项表。）

### 9.3 其他必需测试（规格 §7.2/§7.3 非 FZ 目标名）

| 测试领域 | 测试函数建议（落位） | 断言重点 |
|---|---|---|
| Engine 提交与幂等运行时 | `TestStage36IdempotencyReplayNoWAL`、`TestStage36IdempotencyConflictRejected`、`TestStage36ConcurrentSameKeySingleWAL`、`TestStage36ConcurrentSameKeyDifferentHash`、`TestStage36OrderRejectedIdempotencyPersisted`、`TestStage36CommandRejectionNotPersisted`、`TestStage36CapacityLimitAdmission`、`TestStage36FailStopAfterWALFailure`、`TestStage36ApplyBeforeWAL`、`TestStage36PublishSameCandidate`（`engine/execution_test.go`） | 单写者 Lookup 在循环内；并发同 Key 仅 1 WAL/1 Apply；冲突/业务拒绝不持久化；`OrderRejected` 持久化；容量拒绝不 fail-stop、已有 Key 重放成功；Append 失败/序号不一致 fail-stop 且不发布；Candidate 指针/内容/不可变；无 WAL 成功后 Apply |
| 管理/模拟入账/资金模式 | `TestStage36PlanManagementCommands`、`TestStage36EngineManagementCommands`、`TestStage36ManagementIdempotentReplay`、`TestStage36SimulatedCreditPlannerDeterministicSystemAccount`（`matching/management_planner_test.go`、`engine/management_test.go`） | 7 类 Planner 逐字段、确定性、状态不变、RequestHash/Cursor 校验、Apply 对齐；Engine 10 类 API 返回 ManagementResult/OriginalResponseSummary/ManagementResult 深拷贝；管理批次不消耗错误 ID；Credit 消耗 CreditID/JournalID 与双账户版本 |
| Recovery / 严格启动 | `TestStage36OpenEngineFreshGenesis`、`TestStage36RecoverySnapshotIncrementalEqualsFullReplay`、`TestStage36RecoveryRejectsBoundaryMismatch`、`TestStage36RecoveryRejectsPrefixGap`、`TestStage36RecoveryRejectsIncrementalFirstGap`、`TestStage36RecoveryRejectsSnapshotConfigMismatch`、`TestStage36RecoveryRejectsLegacyDataUnchanged`、`TestStage36RecoveryEmptyWALAndSnapshot`、`TestStage36RecoveryRejectsInvalidWAL`、`TestStage36RuntimeCursorWALDivergenceFailStop`（`engine/recovery_test.go`、`engine/persistence_test.go`） | `OpenStrict` 唯一入口；Snapshot+增量与 Full Replay 深相等（完整 StateStore/Cursors/Control/Markets/Index）；WAL 记录 S 边界（CommandSequence/末尾 EventSequence）、前缀缺口（1..98,100,101+Snapshot@100）、S>尾部、增量首条≠S+1、Snapshot 游标不一致、配置不匹配、旧 CXSN/CXWL/未知目录/损坏/残尾均启动失败且文件/目录字节不变；空 WAL Genesis 合法；恢复后 Cursors==WAL tail；`SnapshotWALSequence==0` 保存/加载拒绝 |
| Snapshot 生命周期/Close | `TestStage36SnapshotEmptyStateRejected`、`TestStage36SnapshotSaveCloseLinearization`、`TestStage36SnapshotCloseWaitsInProgressSave`、`TestStage36SnapshotQueuedSaveAfterCloseReturnsClosed`、`TestStage36SnapshotConcurrentSavesNewestWins`、`TestStage36SnapshotDoesNotBlockCommands`、`TestStage36SnapshotFailureKeepsOldSnapshotAndState`、`TestStage36SnapshotCloseQueuedCommandsThenWAL`（`engine/snapshot_test.go`、`engine/engine_test.go`）；`TestStage36SnapshotFaultInjection`（`ledger/snapshot_test.go`） | 空状态 Save 返回确定性错误且不建文件；Close 等待进行中 Save 完成；等待中 Save 获锁复查 closing 返回 `ErrEngineClosed` 且不写文件；Close 完成后 Save 返回 closed；多 Save 串行且后完成状态不早于先完成；Save 不阻塞写命令；失败不破坏旧 Snapshot/在线状态；临时文件清理；临时创建/写/fsync/close/rename/目录 fsync 失败注入（函数级/接口级）；目录 fsync 失败返回错误不报成功（UNKNOWN 语义）；Close 排空已入队命令后等待 Snapshot 再关闭 WAL |
| HTTP/Server | `TestStage36HTTPRequiredMetadataRejected`、`TestStage36HTTPPlaceAccountAndClientOrderID`、`TestStage36HTTPUseNumberPrecisionUsesInstanceBinding`、`TestStage36HTTPIdempotentReplayAndResponseLoss`、`TestStage36HTTPConflictNoWAL`、`TestStage36HTTPCancelAccountHeaderAndReplay`、`TestStage36HTTPBookSnapshot`、`TestStage36ServerStartupNoSideEffects`、`TestStage36ServerShutdownOrder`（`main_test.go`、`server_test.go`） | 缺/非法 `accountId`/`clientOrderId`/`X-Account-ID`/`Idempotency-Key`/`X-Client-ID`/`X-Request-ID` → 400 且不写 WAL/Index；UseNumber 原十进制与实例绑定精度；响应丢失后同 Key/Hash 重试不新增 WAL/Index；同 Key 不同 Hash 拒绝；撤单账户/头/重放/重复不同 Key；簿响应结构/独立快照；启动失败不监听且无文件副作用；关闭先 HTTP 后 Engine/WAL、进行中请求完成 |
| 子进程 SIGKILL | `TestStage36SubprocessSIGKILLAfterWALBeforePublish`、`TestStage36SubprocessSIGKILLBoundaryRestart`（`engine/recovery_test.go` + 需平台构建约束的辅助，命名规范） | 子进程在确定性边界暂停/WAL 成功后发布前被 SIGKILL；重启恢复包含已写 WAL Batch；比较 Snapshot+Incremental 与 Full Replay 深相等；仅证明进程崩溃，不称断电 |
| 固定种子模型与 Reference | `TestStage36FixedSeedModelReference`（`engine/execution_test.go` 或 `engine/recovery_test.go`；独立 Reference 在 `_test.go`） | 固定 seed 生成合法命令序列（管理/入账/订单/撤单/查询），独立 Trading/Ledger/Reservation/Idempotency Reference 重建并逐字段比较（订单/成交/簿/余额/Reservation/Journal/Cursor/Index）；失败输出 seed 与最小复现；不复用生产 Planner/Apply helper |
| 并发/Race | `TestStage36DeterministicConcurrencyMatrix`（`engine/engine_test.go`/`execution_test.go`） | 同步 barrier 覆盖多 Submit、查询与写、Snapshot 与命令、多 Snapshot、Save 与 Close、WAL Close、HTTP cancel 与已入队命令、同 Key 并发；使用 `go test -race -count=1 ./...` 实际执行记录 |

### 9.4 旧测试迁移/退役明细（与 §3.5 一致）

- `engine/snapshot_stage236c_c9_test.go`：删除/重写 “Close must not wait for SaveSnapshot” 断言；其并发/Save 阻塞测试以新语义迁移到 `engine/snapshot_test.go`；旧 `loadSnapshot`/domain 断言替换为 `ledger.LoadSnapshotFile`/`ledger.StateStore` 断言。
- `engine/snapshot_stage236c_test.go` / `snapshot_stage236c_matrix_test.go` / `crash_helper_*`：旧 CXSN 头、旧 domain WAL、旧 Apply/replay 参考语义全部退役；保留的崩溃/边界场景改写为新 CXS3/严格 WAL/ledger 状态；旧 `readWALBatchesForTest` 改为 `w.ReadAllRecords()` + `record.Batch`。
- `engine/stage2_3_2_test.go` / `engine/state_assert_test.go`：domain 断言迁移为 ledger 断言（账户/资产/资金模式开通 bootstrap helper、Order/Trade/Reservation/Journal 字段）；不再依赖 `domain.StateStore`。
- `engine/persistence_test.go` / `engine/execution_test.go` / `engine/engine_test.go`：重写为 §9.3；旧 `faultWAL` 接口迁移为 strict walHandle（`AppendExpected` 等）；旧 `testWithIdem` 等 helper 补 `AccountID`/`ClientOrderID`/`RequestID` 并先 bootstrap 账户/资产/Funds 模式；保留覆盖等价业务场景（并发下单/撤单/关闭/幂等/失败注入）。
- `main_test.go` / `main_stage2_3_2_test.go` / `server_test.go`：旧无元数据下单请求改为先断言 400 的兼容测试 + 补齐新元数据的成功路径测试；`server_test.go` 的 WAL 计数辅助从旧 `wal.Open`/`ReadAll` 迁移到 `wal.OpenStrict`/`ReadAllRecords`（注意可测试性：应使用独立只读打开？`OpenStrict` 需锁与 SnapshotValidator；测试关闭 Engine 后用 `OpenStrict` 读取；若无 Snapshot 可无 validator；有 Snapshot 需传 validator/或测试专用读取函数；设计建议测试使用与生产一致的 `OpenStrict` + `WithSnapshotValidator` 读取）。
- `wal/wal_test.go` / `wal/open_strict_test.go` / `wal/codec_test.go`：按 `DEC-02` 删除旧 `Open`/`Append`/旧 codec 测试或改用旧格式 fixture；保留 M-D5 严格错误分类/失败清理/矩阵断言及 `ValidClientOrderID` 等；不得保留 `allowTruncate` 旧入口对严格路径的误用测试。
- 不保留任何 `*_extra_test.go`。

### 9.5 最终基线命令（实施后必须实际执行并记录）

```bash
go test ./...
go test -count=1 ./...
go test -race ./...
go test -race -count=1 ./...
go vet ./...
git diff --check
# 逐项 FZ 证据命令（§9.2）与专项测试（§9.3）；按实际测试名落位执行
```

记录要求：每条命令记录时间、环境（OS/Go 版本）、实际输出摘要、退出码；未执行/环境不可执行标 `UNKNOWN`/`NOT COVERED`；覆盖率仅观察值；FZ 逐项记录测试名/命令/输出/Commit（或 `DEC-09` 工作区指纹）/故障边界；不得以整体测试替代 FZ 逐项；不得把真实断电/硬件缓存丢失标 PASS（保持 `UNKNOWN`）。

---

## 10. 验收标准（逐项对应 BLOCKER-01～06 / 规格 §7.3 FZ）

> 以下均为未来实施后的验收条件；当前全部未满足（设计阶段）。每项须有真实测试/命令/文件证据；未经执行不得标 PASS。

### 10.1 BLOCKER 验收

- **`BLOCKER-01`（Engine/HTTP/Recovery 迁移）**
  - Engine 在线状态为 `*ledger.StateStore`；所有写命令经单写者 Planner→`ledger.ApplyBatch`→`wal.AppendExpected`→序号核对→原子发布同一 Candidate；查询只读快照；无旧 `domain.StateStore`/旧 `domain.EventBatch`/旧 `wal.Open`/旧 `Append`/CXSN 在线路径（静态/编译/测试证明）。
  - `main.go`/`server.go` 使用新 Engine、实例 `MarketBinding` 精度、UseNumber、必填元数据 400 前置、成功/错误响应结构兼容；启动/关闭顺序与失败无副作用；HTTP 重放/冲突/丢失响应测试通过。
  - `matching` 7 类非订单 Planner + 10 类内部 Command API 可用且结果/事件/ManagementResult 一致。
  - 证据：§9.2 FZ-01/02/03/04/05/06/07/08/09/11 相关 Engine/HTTP/Recovery 测试 + §9.3 全量专项 + `go test -race -count=1 ./...`、`go vet ./...`、`git diff --check` 实际输出。

- **`BLOCKER-02`（幂等运行时）**
  - Lookup/Same Key/Hash 重放/不同 Hash 冲突/永久保留/容量准入全部在单写者循环内实现；重放不调用 Planner/Apply/WAL、不写 WAL、不改变状态；Index 随 Candidate 原子发布且随 Snapshot/Replay 保留。
  - 并发同 Key/Hash：确定性屏障测试证明整个系统仅 1 条 WAL、1 次 Apply、后到者返回同一原结果；同 Key 不同 Hash 冲突；`OrderRejected` 持久化、命令级拒绝不持久化；`MaxIdempotencyEntries` 新 Key 准入拒绝不 fail-stop、已有 Key 重放成功。
  - 证据：FZ-02/03/04/05 + `engine/execution_test.go` 幂等并发/重放/冲突/容量测试实际输出。

- **`BLOCKER-03`（Recovery/旧路径退场）**
  - `wal.OpenStrict` 为唯一在线/启动 WAL 入口；启动严格恢复编排完成（CXS3 严格加载、WAL 全前缀连续、Snapshot 记录 S 边界 `CommandSequence`/末尾 `EventSequence`、S≤尾部、前缀缺口拒绝、增量首条严格 S+1、无 Snapshot 走 Genesis+Full Replay、恢复后 Cursors==WAL tail）；损坏/非法/旧格式/配置不匹配/旧数据拒绝启动且原文件/目录字节不变。
  - 旧 `wal.Open`/`Append(domain.EventBatch)`/旧 Codec/旧 `scanFile` 截断/CXSN 不再被在线/启动路径调用（按 `DEC-02` 移除或隔离并满足 FZ-01 不可达）；ADR-022 无迁移/无 fallback；旧路径测试迁移完成。
  - 证据：`engine/recovery_test.go`、`engine/persistence_test.go`、FZ-01 旧路径不可达、`wal/open_strict_test.go` 严格错误/无副作用测试实际输出。

- **`BLOCKER-04`（Snapshot 生命周期）**
  - `lifecycleMu` + `closing` 状态机实现；SaveSnapshot 双重 closing 检查、空状态拒绝、捕获同一 published 状态、临时文件→fsync→close→rename→目录 fsync、失败清理；Close 先 closing/停止入队/drain，再等待进行中 Save（含 rename/清理），等待中 Save 获锁复查 closing 返回 closed 不写文件，最后关闭 WAL/cleanup。
  - 旧 `engine/snapshot_stage236c_c9_test.go` “Close must not wait” 断言已重写/替换；多 Save 线性化（旧不覆盖新）、Save 不阻塞命令、失败不影响在线状态/旧 Snapshot、目录 fsync 失败不误报成功；CXS3 往返/边界/损坏/旧 CXSN 拒绝通过。
  - 证据：`engine/snapshot_test.go`、`engine/recovery_test.go`、`ledger/snapshot_test.go` 及 §9.3 生命周期/Fault 注入测试实际输出。

- **`BLOCKER-05`（FZ-01～FZ-11 与最终验证）**
  - 规格 §7.3 每个 FZ 目标测试名均存在、实际执行、记录逐项证据（FZ 编号、测试函数、命令、输出摘要、Commit/指纹、故障边界）；所有目标项达到 `PASS` 或如实标 `NOT COVERED`/`UNKNOWN`（不得冒充）。
  - SIGKILL 子进程边界、固定种子独立 Reference、race、vet、diff check 均执行并记录；真实断电/硬件缓存丢失仍 `UNKNOWN`；故障注入不冒充真实 syscall/OS 故障。
  - 证据：§9.2 FZ 表逐项 + §9.3 专项 + §9.5 基线命令实际输出。

- **`BLOCKER-06`（管理/模拟入账/资金模式 Planner + 10 类 Command API）**
  - 7 类非订单 Planner 全部存在、确定性、只读、GLOBAL Batch、字段/ManagementResult/AccountVersionChanges/RequestHash/Cursor 校验、与 Apply 逐项一致；Engine 内部 API 支持全部 10 类 CommandType，返回 `ManagementResult`/序号/`OriginalResponseSummary`/`IdempotentReplay`；管理命令不新增 HTTP 路由。
  - 证据：`matching/management_planner_test.go`、`engine/management_test.go`、FZ-03/04/05/06 相关测试实际输出。

### 10.2 通用验收（范围/无回退/诚实性）

- [ ] 仅修改经批准白名单文件；未触碰 `MAJOR-08` 禁止列表（`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/`、既有 docs 等保持现状）；未执行 Git Commit/Push/Reset/Checkout/Stash（除非另行授权）。
- [ ] 整改成果不回退：`MAJOR-01`～`MAJOR-07`、`MINOR-03` 全部既有测试仍 PASS；§8.3 核对表全部为真；新增导出 API/行为变更均已记录并由审查/用户接受。
- [ ] 所有未执行/无法证明项如实标 `NOT COVERED`/`UNKNOWN`；未把 `go test ./...` 整体通过替代逐项 FZ；未伪造测试输出/Commit/时间线。
- [ ] 设计/实施/验收权限分离：只有对应授权后才可改代码；最终用户验收保留。

---

## 11. 风险、未决项、UNKNOWN 与回滚/范围边界

### 11.1 主要风险与控制

| 风险 | 影响 | 控制/验证 |
|---|---|---|
| 单写者实现疏漏导致 Lookup 不在循环内/重放重复写 WAL | 重复交易/幂等失效 | 代码审查 + 同 Key 并发屏障测试 + `FZ-02`/`TestStage36ConcurrentSameKeySingleWAL`；禁止 HTTP 预检 |
| WAL 成功后才 Apply/发布不同 Candidate | 状态与 WAL 背离 | 严格顺序断言 + 失败注入不发布 + 发布同一 Candidate 指针测试 + 启动 Replay 对比 |
| `lifecycleMu`/Close 顺序错误导致死锁/关闭后写文件/旧覆盖新 | 关闭挂起/快照损坏 | 锁层级禁止反转；Close 等待进行中 Save、重排 `done`/`lifecycleMu`/WAL close；多 Save 线性化；表驱动确定性并发测试 |
| `SnapshotValidator` 边界校验不足（仅 magic/自身校验） | Snapshot 与 WAL 记录 S/前缀不匹配被接受 | 恢复编排显式读取 WAL records 校验 S/CommandSeq/EventSeq/首条 S+1；前缀缺口测试；不修改已验证的 `SnapshotValidator` 签名 |
| 旧路径移除导致旧测试/调用方编译失败或覆盖面丢失 | 回归或构建失败 | 分阶段 P5 + §9.4 迁移；先迁移引擎/HTTP 测试；旧格式 fixture 测试保留识别拒绝覆盖；不删弱有效断言 |
| 默认市场/账户资产开通缺失导致 HTTP 空 Genesis 全部拒绝 | 业务不可用/测试误解 | `DEC-01` 用户决定；测试 bootstrap 显式管理命令；文档披露启动前置 |
| `SIMULATED_CREDIT` 系统清算账户选择不确定 | Planner/Apply 结果不稳定/找不到账户 | 固定规则（最小 AccountID 的 SYSTEM+ACTIVE）；无系统账户明确拒绝；测试多系统/无系统场景 |
| 目录 fsync 失败语义不确定 | 误报保存成功/运维误判 | `DEC-03` 明确错误 sentinel/不报成功；断电语义保持 UNKNOWN；测试故障注入 |
| 范围外文件被误改/误回退 | 违反 D4/MAJOR-08 | 白名单/禁止列表；实施前 `git status` 基线；逐文件 diff 审查；不得 Git reset/checkout |
| 仓库外调用方依赖旧 Go API/旧数据 | 外部破坏/无法确认 | `UNKNOWN`；记录兼容性变更清单；ADR-022 不迁移；需外部调用方自行迁移 |
| 测试故障注入级别被夸大 | 过度宣称可靠性 | 每项注明注入级别；真实断电/OS 故障保持 UNKNOWN；SIGKILL 仅进程崩溃 |
| 旧 `domain` 包保留被误认为在线路径 | 审计歧义/可达性 | FZ-01 静态检查禁止非 domain 生产代码引用 `domain.StateStore`/`EventBatch`；`domain` 仅纯 decimal 工具可用；如用户要求可另行授权删除旧 domain 代码 |

### 11.2 未决项与 `UNKNOWN`

1. **`UNKNOWN`**：仓库外是否存在调用 `engine.OpenEngineWithMarketSpecs`/旧 `wal.Open`/`ledger.NewGenesisState`/`matching.Plan*`/`domain` 旧类型的外部模块；仓库内已核实，仓库外无法确认。
2. **`UNKNOWN`**：真实断电、硬件缓存丢失、OS 崩溃后的文件系统持久化语义；本设计所有 SIGKILL/故障注入不证明断电安全，保持 `UNKNOWN`。
3. **`UNKNOWN`**：网络/共享文件系统上 `flock`/inode/rename 目录 fsync 的真实语义；本地测试不能证明。
4. **`UNKNOWN`**：Stage 3.5 旧数据目录在用户环境中的实际分布与运维备份流程；ADR-022 不迁移，需运维显式切换全新目录。
5. **待用户决定**：§3.3 `DEC-01`～`DEC-09`（默认市场/开通流程、旧路径移除形态、目录 fsync 错误、HTTP 状态/优先级、默认配置、fail-stop 后保存、分阶段授权、新文件白名单、FZ Commit 证据）。
6. **实现细节待 N-D2/用户确认**：`SIMULATED_CREDIT` 多 SYSTEM 账户选择规则（当前设计为最小 AccountID；规格未指定）；HTTP 头/body 元数据冲突拒绝是否影响旧客户端；`CancelOrderArgs.OrderID` 类型变更；`engine.OpenEngine` 兼容包装的默认配置是否符合预期；`SaveSnapshot` 在 fail-stop 下是否允许。
7. **未执行验证**：本轮 design 阶段未执行任何新实现/FZ/SIGKILL/race；当前工作区 `go test -count=1 ./...` 通过仅代表旧+低层基线，不代表 Stage 3.6 完成。

### 11.3 回滚与范围边界

- **本设计阶段**：唯一写入文件为本文件 `docs/stages/stage3/stage3-6/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V1.md`；未修改其他文件，未执行 Git 写操作。回滚仅需由用户/授权 Maintainer 移除本文件，不得由 agent 执行 `git reset/checkout/stash/clean` 或删除既有文件。
- **未来实施阶段（须另行授权）**：改动严格限制在批准的 §3.5 白名单（含 `DEC-02`/`DEC-08` 批准项）；回滚边界为各阶段白名单文件的本次 diff/新增文件，**不得**以 Git 全局 reset/checkout 回滚既有未提交 WIP 或范围外文件；因工作区含大量既有未提交改动，必须按文件/补丁审核回退。若实施需要范围外文件修改、规格变更或旧数据迁移，应停止并报告用户，不得自行扩围。
- **范围边界不变**：`MAJOR-08` 范围外文件保持现状；不迁移旧数据；不承诺真实断电；不修改既有规格/状态文档（除后续授权任务）；不 Commit/Push/部署。

---

## 12. 交付声明与章节索引

- 本文件为 `PE-S36-INT-001` Rev 1 的 `N-D1` 唯一交付物；未修改任何生产/测试代码或其他文档；未执行任何 Git 写操作。
- 本文件**不授予实施授权**；实现、测试、验收、状态更新、Commit、Push、合并、部署均须按流程另行获得明确授权；现有未提交 WIP 与整改成果保持原状。
- 待决事项集中在 §3.3（`DEC-01`～`DEC-09`）；冲突/解释点见 §2.5；风险/UNKNOWN 见 §11。
- 章节索引：§1 目标/非目标 → §2 现状与差距 → §3 范围/阶段/文件白名单 → §4 管理 Planner → §5 Engine 集成 → §6 HTTP → §7 Recovery/Snapshot 生命周期 → §8 接口变更 → §9 测试设计 → §10 验收标准 → §11 风险/待决/UNKNOWN/回滚。
- **本设计不改变**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` 的权威性；`MAJOR-01`～`MAJOR-07`/`MINOR-03` 已审查整改决议；`MAJOR-08` 范围外文件现状；FZ 当前 `NOT COVERED` 与真实断电 `UNKNOWN` 状态。
