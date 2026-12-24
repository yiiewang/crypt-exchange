# STAGE3-6_IMPLEMENTATION_REPORT_ENGINE_CORE_V1.md — Stage 3.6 P2 Engine 核心迁移与严格恢复实施报告

> **文档性质：IMPLEMENTATION REPORT（P2 实施报告 / Manifest `P2-D2`）**
>
> - **Task ID / Revision**：`PE-S36-INT-P2P4` / `Rev 1`（P2 `PE-S36-INT-P2` + P4 合并实施；本报告覆盖 P2 部分）。
> - **设计输入（权威）**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（`PE-S36-INT-002` Rev 1，独立审查 `PASS`），重点 §3.4 P2、§3.5A/B、§5、§7、§8、§9.3/§9.4、§10。
> - **规格与整改输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/*/STAGE3-6_*REMEDIATION_V1.md`、P1 实施/审查报告（不得回退基线）。
> - **授权依据**：用户 2026-12-23 选择「B」；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P2_P4_MERGE_AUTHORIZATION_V1.md`（`AUTHORIZATION_GRANTED`，`DR-STAGE3-6-P2P4-2026-12-23`）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §9/§10；DEC-01～DEC-11 推荐方案已由用户批准（`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_DEC_APPROVAL_P1_AUTHORIZATION_V1.md`）。
> - **实施日期**：2026-12-23。
> - **Git 基线**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区（保留既有 WIP/整改/P1 成果）。本轮未执行任何 Git Commit/Push/Reset/Checkout/Stash/Clean。
> - **环境**：`go version go1.24.13 linux/amd64`；`Linux 5.4.241-1-tlinux4-0017.12 x86_64`。
> - **诚实性声明**：本报告命令与结果均为本轮实际执行输出。P3/P5/P6 与真实断电等未覆盖项按 `NOT COVERED` / `UNKNOWN` 标注，不构成验收、Commit 或 Push。

---

## 1. 交付摘要

按 V2 P2 范围完成 Engine 核心迁移与严格恢复（合并授权下同时完成 P4 HTTP/Server 适配，见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_HTTP_SERVER_V1.md`）：

- 在线状态由旧 `domain.StateStore` 迁移为 `*ledger.StateStore`；Engine 成为单写者，所有 10 类 `wal.CommandType` 经 `matching` 确定性 Planner → `ledger.ApplyBatch` Candidate → `wal.AppendExpected` → 返回序号核对 → 原子发布同一 Candidate。
- 新增 `EngineConfig`、`OpenEngineWithConfig`、`NewEngineWithConfig`、`EngineConfig.Validate`、`Engine.MarketBindingFor`；保留 `OpenEngine`/`NewEngine` 默认配置兼容包装；移除旧 `domain.MarketSpec` 配置入口（`OpenEngineWithMarketSpecs`/`NewEngineWithMarketSpecs`）。
- 在单写者循环内实现幂等 Lookup/同 Key+Hash 重放/冲突拒绝/容量准入（`ledger.ErrResourceLimit`）/永久保留；Index 直接只读 `current.IdempotencyIndex`，未修改 `ledger/idempotency.go` 或 `ledger/state.go`。
- 实现 fail-stop（WAL append/fsync 失败、返回序号不一致、内部 Apply 不变量失败、内部 panic、状态/WAL 序号背离）；查询 `GetBook` 保持只读，不触发 fail-stop。
- 新增 7 类管理命令内部 API（`engine/management.go`），支持 `ManagementResult`、`OriginalResponseSummary`、`MatchesSummary` 扩展 `Reply`；`CancelOrderArgs.OrderID uint64`（DEC-11）。
- 新增 `engine/recovery.go`：启动唯一入口 `wal.OpenStrict` + 持锁 `SnapshotValidator`/`LoadSnapshotFile` + 同实例持锁 `ReadAllRecords`；严格校验 WAL 前缀连续性、Snapshot 记录 S 边界（`CommandSequence`/末尾 `EventSequence`）、S≤WAL 尾部、增量首条 S+1；无 Snapshot 走 Genesis+Full Replay；旧数据拒绝且不改字节。
- `engine/snapshot.go` 仅实现 P2 最小 `SaveSnapshot`/`saveSnapshotFn` 注入层（CXS3 via `ledger.SaveSnapshotFile`、空状态拒绝），删除旧 `CXSN` 编解码；未实现 P3 的 `lifecycleMu`/`closing`/Close 等待状态机。
- 迁移/重写/退役旧 engine 测试；新增 `management_test.go`、`recovery_test.go`；全量测试、race、vet、`git diff --check` 实际通过。

---

## 2. 文件变更清单与白名单核对

### 2.1 本轮实际改动（P2 生产代码）

| 文件 | 动作 | 内容摘要 |
|---|---|---|
| `engine/engine.go` | 修改 | `*ledger.StateStore` 状态、`EngineConfig`/默认配置、`MarketBindingFor`、10 类 CommandType、管理参数指针字段、`Reply` 扩展、`CancelOrderArgs.OrderID uint64`、`PlaceOrderArgs.AccountID`、`ErrSnapshotEmptyState`/独立 `ErrIdempotencyConflict`、`now`/`applyFn`/`saveSnapshotFn` 包内字段、`StateSnapshot` 返回 `Clone` |
| `engine/execution.go` | 重写 | 单写者写路径：元数据校验/RequestHash（`ledger.*RequestHash`）→ Lookup/重放/冲突 → 状态/WAL/NextSequence 前置与容量 → Planner 输入（订单/撤单）→ Engine Batch 契约校验 → `ApplyBatch` Candidate → 候选 Index 校验/Reply 构造 → `AppendExpected` → 序号核对 → 原子发布；fail-stop 与错误分类；只读 `GetBook` |
| `engine/management.go` | 新增 | 7 类管理参数结构、`cloneManagementResult`、`executeCreateAccount`/`ChangeAccountStatus`/`CreateAsset`/`ChangeAssetStatus`/`SimulatedCredit`/`PrepareFundsMode`/`ActivateFundsTrading`（共享单写者提交流程） |
| `engine/persistence.go` | 重写 | 严格 `walHandle` 接口（`AppendExpected`/`NextSequence`/`LastWALSequence`/`ReadAllRecords`/`Close`）、`OpenEngine`/`NewEngineWithWAL` 兼容包装、`NewEngineWithConfig`（临时目录；配置先校验）、`failStop`/`Failure`；删除旧 domain WAL/回放 helpers |
| `engine/recovery.go` | 新增 | `EngineConfig.Validate` 无副作用校验、`openEngineWithConfig`（`wal.OpenStrict` + SnapshotValidator 捕获状态 + `afterOpenStrictHook`）、`newEngineFromWAL`、启动失败关闭/清理、`recoverState`（Snapshot+Incremental / Genesis+Full Replay、S 边界/前缀/增量 S+1、Cursors==WAL tail） |
| `engine/snapshot.go` | 重写（P2 最小） | `SnapshotPathForWAL`、`Engine.SnapshotPath`、`SaveSnapshot`（P2 最小：`snapshotMu` + closed 检查 + 空状态拒绝 + `saveSnapshotFn` 默认 `ledger.SaveSnapshotFile`）；删除旧 `CXSN` 编解码/旧常量/旧 hooks |

### 2.2 本轮实际改动（engine 测试）

| 文件 | 动作 | 说明 |
|---|---|---|
| `engine/engine_test.go` | 重写 | 并发下单、关闭排空、客户端取消不中止已入队命令、StateSnapshot 隔离、MarketBindingFor、查询不改状态、确定性并发矩阵 |
| `engine/execution_test.go` | 重写 | 幂等重放/冲突/Scope 独立/FZ-02/FZ-03/FZ-05、OrderRejected 持久化、命令拒绝不持久化、容量准入、同 Key 并发单 WAL/不同 Hash、Apply 先于 WAL、FZ-10 失败不发布/序号不一致/发布同一 Candidate、内部 panic、命令边界、订单生命周期/多 maker/PlacementSeq、GetBook after fail-stop、确定性序列 |
| `engine/management_test.go` | 新增 | Engine 管理命令全链路、幂等重放/深拷贝、拒绝路径无 WAL、负 CreatedAt、SYSTEM 账户选择（无/多/冻结）、CancelOrderID 边界、测试 bootstrap helper |
| `engine/persistence_test.go` | 重写 | 全新 Genesis、配置校验无副作用、重启恢复、幂等持久化、损坏/截断 WAL 拒绝且不改字节/释放锁、单实例锁、未知目录条目、ReadAllRecords 失败关闭、CloseWithError 错误传播 |
| `engine/recovery_test.go` | 新增 | Snapshot+Incremental vs Full Replay 深相等、recompute 一致性、S 边界不匹配、前缀缺口、增量首部缺口（合成记录）、Snapshot 超前/无 WAL、配置不匹配、旧 CXSN/CXWL 数据不变、Snapshot 篡改、运行期 cursor/WAL 背离 fail-stop、双扫描持锁、SIGKILL 子进程边界重启 |
| `engine/snapshot_test.go` | 重写 | 空状态拒绝、CXS3 保存/加载/重启、失败保留旧 Snapshot/状态、阻塞保存不阻塞命令（线性化捕获点）、Close 后 closed、fail-stop 后保存（DEC-06）、nil `saveSnapshotFn`、并发保存串行化 |
| `engine/crash_helper_unix_test.go` | 重写 | 新 SIGKILL 子进程 helper（`AppendExpected` fsync 后、Engine 发布前 SIGKILL） |
| `engine/crash_helper_other_test.go` | 重写 | 非 Unix 平台显式 unsupported stub/skip |
| `engine/snapshot_stage236c_c9_test.go` | 退役删除 | 旧「Close must not wait for SaveSnapshot」断言与规格 §6.2 冲突；P3 生命周期测试留待 P3 |
| `engine/snapshot_stage236c_test.go` | 退役删除 | 旧 CXSN/domain 快照测试；CXS3/恢复覆盖迁移至 `snapshot_test.go`/`recovery_test.go` |
| `engine/snapshot_stage236c_matrix_test.go` | 退役删除 | 旧 CXSN 矩阵/多市场测试；多市场/恢复核心断言由新测试覆盖 |
| `engine/stage2_3_2_test.go` | 退役删除 | 旧 domain 状态投影/幂等测试；业务场景迁移至 `execution_test.go`/`engine_test.go`/`management_test.go` |
| `engine/state_assert_test.go` | 退役删除 | 旧 domain 深比较断言；由 `reflect.DeepEqual` ledger `StateStore`/`EncodeSnapshotPayload` 不变量与新恢复测试取代 |
| `engine/crash_helper_stage236c_unix_test.go` | 退役删除 | 旧 CXSN 崩溃 helper；新 SIGKILL helper 取代 |

### 2.3 范围核对

- 本轮仅写入上述 P2 白名单文件、P4 白名单文件（见 P4 报告）与 4 份报告文件；未修改 `wal/*` 生产代码、`domain/*`、`matching/*` 既有生产代码、P1 文件、`ledger/*`、既有 `docs/*`、V1/V2 设计、审查/决策/Manifest、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 状态等。工作区中这些既有 `M/D/??` 为任务前 WIP，本轮未触碰。
- 未新增 `*_extra_test.go`；新增文件命名符合 `management.go → management_test.go`、`recovery.go → recovery_test.go`。
- `ledger/idempotency.go`/`ledger/state.go` 未修改；Engine 直接只读 `current.IdempotencyIndex`，不需要 `LookupIdempotency` 辅助。
- 未执行 Git 写操作。

---

## 3. 实现对照（V2 §5/§7 P2）

### 3.1 状态、配置与公开类型（§5.1）

- `Engine.state atomic.Pointer[ledger.StateStore]`；`StateSnapshot()` 返回 `Clone()`。
- `EngineConfig{Markets []ledger.MarketBinding; MaxIdempotencyEntries uint64}`；`Validate()` 委托 `validateEngineConfig`（非空/结构/唯一 + `ledger.NewGenesisState`），在 `wal.OpenStrict` 之前调用，无文件副作用。
- DEC-01 默认 binding：`Market="ETH", Base="ETH", Quote="USDT", PriceScale=100, QtyScale=100, TickSize=1, LotSize=1`；默认上限 `ledger.DefaultMaxIdempotencyEntries`。
- `OpenEngineWithConfig`/`OpenEngine`/`NewEngineWithConfig`/`NewEngine`/`NewEngineWithWAL`；旧 specs 入口移除；`MarketBindingFor` 为实例唯一配置查询，`MarketSpecFor` 仅作纯值转换。
- 包内注入字段：`now`（默认 `time.Now().UnixMilli`）、`applyFn`（默认 `ledger.ApplyBatch`）、`saveSnapshotFn`（默认 `ledger.SaveSnapshotFile`）；测试仅包内替换并恢复、不并行。

### 3.2 10 类 CommandType 与 Reply（§5.2/§5.5）

- 内部常量：`CmdPlaceOrder`、`CmdCancelOrder`、`CmdGetBook` + 7 个管理/资金命令；管理参数结构 `CreateAccountArgs` 等位于 `management.go`，`Command` 增加对应指针字段；nil 参数返回 `ErrInvalidCommand`。
- `PlaceOrderArgs` 增加 `AccountID`（>=1）；`CancelOrderArgs` 增加 `AccountID` 与 `OrderID uint64`（0 命令级拒绝 `ErrOrderNotFound`，无 WAL/Index）；`ClientOrderID` 使用 `wal.ValidClientOrderID`。
- `Reply` 扩展 `ManagementResult`（深拷贝）、`OriginalResponseSummary`（副本）、`MatchesSummary`（新切片）；市场单 `Matches` 由 `MatchesSummary` 按当前 binding 精度转换；`OrderRejected` 首次与重放均返回 `ErrInsufficientLiquidity` 与 `{400,"REJECTED","INSUFFICIENT_LIQUIDITY"}`、空非 nil `MatchesSummary`；管理重放返回持久化结果并 `IdempotentReplay=true`。
- `GetBook` 独立只读语义：不写 WAL、不改 Index/Cursors/state、不触发 fail-stop；fail-stop 后仍返回最后 published 快照；closed 后 `Enqueue/Submit` 返回 `ErrEngineClosed`（`closing` 状态机属 P3，未实现）。

### 3.3 单写者提交流程与幂等运行时（§5.3/§5.4）

固定顺序实现于 `execution.go:commitPrepared`：

1. fail-stop 检查（写命令）；命令输入/元数据/市场/精度/ID 等无状态校验；`CommandMeta` 由 Engine 构造，RequestHash 调用 `ledger.*RequestHash`（未复用旧 `hashPlaceRequest`）。
2. 单写者 Lookup（`current.IdempotencyIndex`）：同 Key 同 Hash → `buildReplyFromRecord(..., replay=true)`，不进入 Planner/Apply/WAL；Key 同 Hash 不同 → `ErrIdempotencyConflict`；内部记录损坏 → fail-stop。
3. 前置不变量：`current.Cursors.LastAppliedWALSequence == e.wal.LastWALSequence()`、`expected = +1`、`e.wal.NextSequence()==expected`；背离/溢出即 fail-stop，不进入 Planner。
4. 容量准入：`len(current.IdempotencyIndex) >= current.MaxIdempotencyEntries` → 包装 `ledger.ErrResourceLimit` 的命令级拒绝（不 fail-stop；Lookup 已优先）。
5. Planner（只读）：订单 `matching.PlanLimit`/`PlanMarket`，撤单 `PlanCancel`，管理 7 类 `matching.Plan*`；输入 Cursors/ID/CreatedAt/CommandMeta；规划错误命令级拒绝。
6. Engine 契约校验 `validatePlannedBatch`：WAL/CommandSequence/Scope/RequestID/Key/Meta/Result 序列/Hash/CreatedAt/Retention/事件连续/起始 EventSequence/非 nil VersionChanges；失败 fail-stop。
7. `ledger.ApplyBatch(current, batch, expected)`：内部错误（`ErrInvalidState`/`ErrInvalidBatch`/`ErrInvalidIdempotency`/`ErrNilState`/`ErrUnsupported*`/`ErrInvalidOrder`/`Journal`/`Reservation`/`ErrAccountVersionMismatch`）→ fail-stop；业务错误命令级拒绝；不写 WAL。
8. 校验 Candidate 已含本批 Index 记录并构造 Reply（避免发布后失败）。
9. `wal.AppendExpected(expected, batch)`：任何 error → fail-stop，不发布；`seq != expected` → fail-stop，不发布。
10. `e.state.Store(candidate)` 原子发布同一 Candidate。

- `append/fsync` 失败注入、返回序号不一致、内部 panic、状态/WAL 背离均 fail-stop 且不发布，后续写命令返回同一错误。
- Candidate 不得被 Planner/Encoder/Reply/查询修改：`ApplyBatch` 仅作用于 Clone；Reply/查询深拷贝；测试以包内 `applyFn` 捕获 Candidate、比较发布前后 `EncodeSnapshotPayload` 字节与指针等价性。

### 3.4 管理 API（§4.3/§5.5）

- `management.go` 7 类 execute 函数共享 `commitPrepared`；`AccountID` 语义按 V2 §4.1 填充（`CREATE_ACCOUNT`/`CHANGE_ACCOUNT_STATUS`/`SIMULATED_CREDIT` 为 args.AccountID；其余为 0）。
- `ManagementResult` 深拷贝；`OriginalResponseSummary` 来自持久化结果；无 SYSTEM+ACTIVE 账户返回 `matching.ErrNoActiveSystemAccount` 命令级拒绝；补齐/冻结 SYSTEM 后的重试与最小 AccountID 选择由测试断言。
- 管理命令仅为 Engine 内部 API，未新增 HTTP 管理路由。

### 3.5 严格恢复（§7.1/§7.2）

`OpenEngineWithConfig` 流程：

1. `validateEngineConfig`（无副作用）。
2. `wal.OpenStrict(absPath, wal.WithSnapshotValidator(validator))`；`validator` 在持排他锁期间调用 `ledger.LoadSnapshotFile(snapshotPath, cfg.Markets, cfg.MaxIdempotencyEntries)`，结果保存为 `snapshotState`；旧 CXSN/旧 WAL/未知条目/损坏/残尾由 `OpenStrict` 按既有错误分类拒绝。
3. `newEngineFromWAL` 对同一 `*wal.WAL` 实例持锁调用 `ReadAllRecords()`（不关闭/不重开/不释放锁）；失败关闭 WAL、清理 ephemeral（若适用）。
4. `recoverState`：
   - 断言 `LastWALSequence()==len(records)`、每条 `WALSequence==i+1` 且与 `Batch.WALSequence` 一致；
   - 有 Snapshot：`S = Cursors.LastAppliedWALSequence`（Decode 已保证 `S==SnapshotWALSequence>=1`）；`S<=lastWAL`；`recordS=records[S-1]` 存在且 `Batch.CommandSequence==Cursors.LastAppliedCommandSequence`、末尾 `EventSequence==Cursors.LastAppliedEventSequence`；增量从 `records[S:]` 开始，首条必须 `S+1` 且连续；逐条 `ledger.ApplyBatch`；
   - 无 Snapshot：`ledger.NewGenesisState(cfg.Markets, cfg.MaxIdempotencyEntries)`；空 WAL 直接启动；非空从序列 1 起 Full Replay；
   - 恢复后断言 `state.Cursors.LastAppliedWALSequence == w.LastWALSequence()`；
   - 失败关闭 WAL、不启动 goroutine、不发布状态；不 fallback 忽略 Snapshot。
5. 成功后构造 Engine（markets map、`saveSnapshotFn=ledger.SaveSnapshotFile`、`now` 等），`state.Store`，启动 `run()`。

### 3.6 Snapshot（P2 最小，§7.3）

- `engine/snapshot.go`：`SnapshotPathForWAL(walPath)=walPath+".snapshot"`、`Engine.SnapshotPath`、`SaveSnapshot`。
- `SaveSnapshot` 获取 `snapshotMu` 后检查 closed；`state==nil` 或 `Cursors.LastAppliedWALSequence<1` 返回 `ErrSnapshotEmptyState` 包装 `ledger.ErrSnapshotInvalidState` 且不建文件；调用 `saveSnapshotFn`（默认 `ledger.SaveSnapshotFile`）；nil fn 返回 `ErrInternalState`。
- fail-stop 后允许保存最后 published 状态（DEC-06），不清除 fail-stop。
- 删除旧 `CXSN` 编解码/旧 `snapshotHooks`/旧快照常量/旧加载逻辑。
- **未实现 P3**：`lifecycleMu`、`closing atomic.Bool`、Close 等待/双重检查/排队 Save 返回 closed/多 Save 在 Close 下线性化与最新覆盖规则、`ledger/snapshot.go` 目录 fsync sentinel/注入点；旧 c9 断言文件已退役。

### 3.7 旧路径不可达（§7.5 P2 范围）

- 生产代码 grep 验证 `engine/*.go`、`main.go`、`server.go` 不含 `domain.StateStore`/`domain.EventBatch`/`domain.NewStateStore`/`wal.Open(` / `ReadAll()`/`ReadFrom(`/`Scan(` 引用（仅 `persistence.go` 注释说明 legacy API 不在接口内）。
- `wal/*` 旧生产代码与 `wal/append_expected_test.go` 未修改（P5 范围）。
- `main`/`server` 仅使用新 Engine 命令与实例 `MarketBindingFor`；`domain` 仅用于 decimal 解析工具。

---

## 4. 关键行为说明 / 风险点

1. **`GetBook` 的 `Timestamp`**：ledger `Order` 持久化模型不含每订单时间戳字段（旧 domain 有 `CreatedAt`），因此 `OrderSnapshot.Timestamp` 当前为 `0`。所有价格/数量/买卖方向/ID 与账本状态一致；若后续规格要求保留订单时间戳，需要扩展 ledger schema/Snapshot/WAL，属范围外变更。
2. **P3 生命周期未实现**：`SaveSnapshot` 保留既有 `snapshotMu` 串行化与 `closed` 检查（可保证已发布状态线性化捕获及并发保存串行），但 Close 不等待进行中保存、无 `closing` 原子双重检查；P3 前不将此行为视为最终规格。
3. **测试钩子**：`applyFn`、`saveSnapshotFn`、`now`、`afterOpenStrictHook` 均为包内未导出字段/变量，默认生产行为明确；测试恢复且不并行。
4. **旧数据**：恢复仅识别并拒绝旧 CXSN/旧 domain WAL，未迁移/未删除/未改字节；ADR-022 保持。
5. **HTTP 根包端到端 fail-stop 注入**：root 包测试覆盖 `errorStatus/errorResponse` 映射 500/503/400；Engine 包覆盖真实 fail-stop；root 未对 Engine 内部注入点做端到端 HTTP fail-stop 注入（范围/接口边界所限），报告如实标注。

---

## 5. 实际验证结果摘要

以下命令均由本轮实际执行（完整证据见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_ENGINE_CORE_V1.md`）：

| 命令 | 结果 |
|---|---|
| `go test ./...` | PASS（root/domain/engine/ledger/matching/wal 全部 ok） |
| `go test -count=1 ./...` | PASS（root 1.326s、domain 0.005s、engine 2.724s、ledger 0.064s、matching 0.035s、wal 0.474s） |
| `go test -race ./...` | PASS |
| `go test -race -count=1 ./...` | PASS（root 3.736s、domain 1.029s、engine 6.808s、ledger 1.292s、matching 1.197s、wal 2.917s） |
| `go vet ./...` | PASS（无输出，exit 0） |
| `git diff --check` | PASS（无输出，exit 0） |
| `go test -count=1 -cover ./engine/ .` | ENGINE coverage: 78.5% of statements；root coverage: 87.4% of statements（观察值，非门槛） |
| `go test -count=1 -v ./engine/ -run 'TestStage36SubprocessSIGKILL'` | PASS（2 个 SIGKILL 子进程测试实际执行，未跳过） |

- engine 测试函数 68 个（含表驱动子测试）；root 测试函数 21 个；`gofmt -l` 对全部改动文件无输出。

---

## 6. 未覆盖项与 UNKNOWN（不得标 PASS）

| 项 | 状态 | 说明 |
|---|---|---|
| P3 完整 Snapshot 生命周期（`lifecycleMu`/`closing`/Close 等待/排队 Save 返回 closed/多 Save 与 Close 线性化/`ledger/snapshot.go` 注入点与 `ErrSnapshotDirSyncUncertain`） | `NOT COVERED`（未授权） | 仅保留 P2 最小 `SaveSnapshot`/`snapshotMu`；未修改 `ledger/snapshot.go` |
| P5 旧路径生产代码移除（`wal.Open`、`Append(domain.EventBatch)`、旧 codec、`scanFile` 截断、旧 `wal` 测试迁移/`wal/append_expected_test.go`） | `NOT COVERED`（未授权） | 新 engine/main/server 不调用旧路径；`wal/*` 生产代码未改 |
| P6 FZ-01～FZ-11 最终逐项验收证据与完整独立固定种子 Reference | `NOT COVERED`（未授权） | 本轮仅落位 P2/P4 相关 Engine/HTTP 用例与部分 FZ 命名测试（FZ-02/03/05/10 子集）；未声称为 FZ 全矩阵 PASS；未修改 `docs/IMPLEMENTATION_STATUS.md`/FZ 证据表 |
| 真实断电/硬件缓存丢失/OS 崩溃语义 | `UNKNOWN` | SIGKILL 仅证明进程崩溃后 WAL 重放；不证明断电安全 |
| 仓库外调用方依赖已移除/变更的 Go API（旧 `OpenEngineWithMarketSpecs`、`CancelOrderArgs.OrderID` 等） | `UNKNOWN` | 仓库内已迁移；仓库外无法核实 |
| 固定种子模型全量独立 Reference（Trading/Ledger/Reservation/Idempotency 独立重建） | `NOT COVERED` | 当前仅有确定性命令序列与不变量检查；完整 Reference 属 P6/后续 |
| HTTP root 端到端 fail-stop 注入 | `NOT COVERED` | Engine 层已注入验证；root 仅验证状态码映射与业务拒绝不写 WAL |

---

## 7. 声明

- 本报告不构成用户验收、不构成 P2/P4 最终验收、不构成 Commit/Push/合并/部署授权。
- 依赖 P3/P5/P6 的未实施能力未在代码或报告中冒充完成；既有 P1/整改基线未被回退。
