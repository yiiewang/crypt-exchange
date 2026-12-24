# STAGE3-6_TEST_REPORT_FINAL_FZ_V1.md — Stage 3.6 P6 FZ-01～FZ-11 最终验收测试报告

> **文档性质：TEST REPORT / EVIDENCE（P6 测试报告 / Manifest `P6-D3`）**
>
> - **Task ID / Revision**：`PE-S36-INT-P6` / `Rev 1`。
> - **角色**：Implementer / Tester（实施与测试；独立于 Maintainer、Designer、Reviewer）。
> - **授权依据**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P5_P6_TASK_AUTHORIZATION_V1.md`（Authorization ID `TA-STAGE3-6-P5P6-2026-12-23`，ACTIVE）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_FLEXIBLE_MODE_P5_P6_AUTHORIZATION_V1.md`（Mode Decision `DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23`）；授权层级 L1/L2-DOC、L2-TEST/L2-TEST-REMEDIATE/L2-TEST-EXEC；**未改生产代码**；未使用 L3。
> - **设计/规格输入（权威）**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（§9.1～§9.5、§10）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（§7.3 FZ 矩阵、§7.1/§7.2）；`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`；`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`；`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`；`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`（ADR-022）；DEC-01～DEC-11 批准记录；`/root/.codebuddy/skills/project-execution/references/testing.md`。
> - **执行日期**：2026-12-24（UTC；环境快照 `2026-12-24T02:17:40Z`）。
> - **Git 基线 / DEC-09**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区；`git diff --binary | sha256sum` = `e884e74e966f9ad1c387a26ef260a8d1967250e11cfdd8ad18825dd221990213`；**`Commit=UNVERIFIED_DUE_TO_NO_COMMIT`**（未执行 Commit/Push，未伪造 Commit）。
> - **环境**：`go version go1.24.13 linux/amd64`；`Linux 5.4.241-1-tlinux4-0017.12 x86_64`。
> - **诚实性声明**：以下命令、输出摘要、退出码与结果均为本轮实际执行记录；未执行项/无法证明项明确标注 `NOT COVERED`/`UNKNOWN`；不将 `go test ./...` 整体通过替代逐项 FZ 映射；不将 SIGKILL/故障注入表述为真实断电；测试报告不构成用户验收、阶段验收或 Commit/Push 授权。

---

## 1. 测试范围与结论

- **范围**：P6 白名单测试文件（`wal/codec_test.go`、`ledger/batch_validation_test.go`、`ledger/idempotency_test.go`、`ledger/apply_test.go`、`ledger/order_test.go`、`ledger/reservation_test.go`、`ledger/settlement_test.go`、`engine/execution_test.go`、`engine/persistence_test.go`）新增/增强的 FZ-01～FZ-11 目标测试与 §9.3 专项测试；全仓库回归、race、vet、gofmt、diff check、覆盖率观察与逐项 FZ 证据。
- **结论摘要**：
  - FZ-01～FZ-11 全部目标测试名均存在并实际执行 PASS（含 FZ-08 在 wal/ledger 双落位、FZ-04 在 ledger/wal 双落位）；逐项证据见 §3。
  - 新增 §9.3 专项：`TestStage36PlacementSeqInvariant`、`TestStage36SettlementTradeOrderbookCrossInvariant`、`TestStage36FixedSeedModelReference` 实际执行 PASS；其余 §9.3 专项由既有 P2/P3/P4 测试等价覆盖（映射见 §4）。
  - 基线命令：`go test ./...`、`go test -count=1 ./...`、`go test -race ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`git diff --check`、gofmt 全部退出码 0；覆盖率仅观察值。
  - 未发现需修改生产代码才能通过的 FZ 断言；无阻塞；未修改生产代码/范围外文件；未删除/弱化既有测试。
  - 真实断电/硬件缓存丢失/OS/网络文件系统语义保持 `UNKNOWN`；未执行/未声称项见 §6。

---

## 2. 基线命令与结果（实际执行）

以下命令均在 `/data/workspace/crypt-exchange` 实际执行：

| # | 命令 | 退出码 | 实际输出摘要 |
|---|---|---|---|
| 1 | `go test ./...` | 0 | `ok root 1.337s; domain (cached); engine 3.482s; ledger 0.236s; matching 0.036s; wal 0.537s` |
| 2 | `go test -count=1 ./...` | 0 | `ok root 1.383s; domain 0.006s; engine 3.561s; ledger 0.234s; matching 0.034s; wal 0.527s` |
| 3 | `go test -race ./...` | 0 | `ok root 3.649s; domain (cached); engine 8.999s; ledger 1.750s; matching 1.200s; wal 3.490s` |
| 4 | `go test -race -count=1 ./...` | 0 | `ok root 3.779s; domain 1.030s; engine 9.001s; ledger 1.768s; matching 1.198s; wal 3.460s` |
| 5 | `go vet ./...` | 0 | 无输出 |
| 6 | `git diff --check` | 0 | 无输出 |
| 7 | `gofmt -l <全部 P6 白名单测试文件>` | 0 | 无输出（26 个白名单测试文件遍历；P6 改动文件全部格式正确） |
| 8 | `go test -cover -count=1 ./...` | 0 | `root 87.4%; domain 68.5%; engine 78.7%; ledger 77.9%; matching 87.2%; wal 76.8% of statements`（观察值，非门槛） |
| 9 | `go test -count=1 -v ./wal/ -run 'TestStage36FZ'` | 0 | 6 个目标测试 PASS（含子测试），`ok .../wal 0.110s` |
| 10 | `go test -count=1 -v ./ledger/ -run 'TestStage36FZ\|TestStage36PlacementSeqInvariant\|TestStage36SettlementTradeOrderbookCrossInvariant'` | 0 | 17 个顶层 FZ/不变量目标测试 PASS（15 个 FZ 目标函数 + 2 个 §9.3 不变量；含子测试），`ok .../ledger 0.071s` |
| 11 | `go test -count=1 -v ./engine/ -run 'TestStage36FZ\|TestStage36FixedSeedModelReference\|TestStage36SubprocessSIGKILL\|TestStage36PlacementSeqInvariant'` | 0 | 9 个目标/专项测试 PASS（含子测试），`ok .../engine 0.844s` |
| 12 | `go test -count=1 -v ./matching/ -run 'TestStage36PlanManagementCommands\|TestStage36SimulatedCreditPlannerDeterministicSystemAccount\|TestStage36ManagementPlanRejectsNegativeCreatedAt\|TestStage36CreateAssetRejectsInvalidAssetID'` | 0 | 4 个 Planner 支撑测试 PASS（含子测试），`ok .../matching 0.016s` |
| 13 | `go test -count=1 -v ./... -run 'TestStage36\|TestHTTP\|TestStage236'` | 0 | `root 1.160s; domain 0.004s; engine 3.365s; ledger 0.175s; matching 0.035s; wal 0.112s` 全部 `ok`；所有匹配测试 PASS，无 FAIL/SKIP |

**未单独执行/说明**：
- `go test ./...` / `go test -race ./...` 已实际执行（#1/#3），`-count=1` 版本亦已执行（#2/#4）；所有命令均退出码 0。
- 真实断电/OS 崩溃/硬件缓存丢失未执行（`UNKNOWN`）；SIGKILL 仅证明进程崩溃。

---

## 3. FZ-01～FZ-11 逐项目标测试证据矩阵

> 公共工作区指纹（`DEC-09`）：HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556`；`git diff --binary | sha256sum` = `e884e74e966f9ad1c387a26ef260a8d1967250e11cfdd8ad18825dd221990213`；`Commit=UNVERIFIED_DUE_TO_NO_COMMIT`。下表每项沿用该指纹（未逐行重复长指纹处均指此同一快照；新增报告文件为未跟踪文件，不改变 `git diff --binary` 指纹）。
>
> 命令短写对应完整命令：#W = `go test -count=1 -v ./wal/ -run 'TestStage36FZ'`；#L = `go test -count=1 -v ./ledger/ -run 'TestStage36FZ|TestStage36PlacementSeqInvariant|TestStage36SettlementTradeOrderbookCrossInvariant'`；#E = `go test -count=1 -v ./engine/ -run 'TestStage36FZ|TestStage36FixedSeedModelReference|TestStage36SubprocessSIGKILL|TestStage36PlacementSeqInvariant'`；#M = `go test -count=1 -v ./matching/ -run 'TestStage36PlanManagementCommands|TestStage36SimulatedCreditPlannerDeterministicSystemAccount|TestStage36ManagementPlanRejectsNegativeCreatedAt|TestStage36CreateAssetRejectsInvalidAssetID'`；#ALL = `go test -count=1 -v ./... -run 'TestStage36|TestHTTP|TestStage236'`。

| FZ | 测试函数（落位） | 完整命令 | 输出摘要 | 核心断言/证据 | 故障边界/注入级别 | Commit / 工作区指纹 |
|---|---|---|---|---|---|---|
| FZ-01 | `TestStage36FZ01StrictSchemaCodecRoundTrip`（`wal/codec_test.go`） | #W | `--- PASS ... (0.02s)`；子测试 all_19_payload_types / preserves_large_fixed_point / rejects_strict_schema_violations PASS | 19 类 payload+Batch+Envelope 严格 round-trip 与确定编码；>2^53 固定点与永久幂等保留；未知/缺省/null/重复/类型/枚举/溢出/小数/负时间拒绝 | 严格 Codec 拒绝路径；非持久化边界 | DEC-09 同上 |
| FZ-01 | `TestStage36FZ01IdentifierLimitsRejected`（`wal/codec_test.go`） | #W | `--- PASS ... (0.04s)`；3 子测试 PASS | clientId 1..64、requestId/idempotencyKey/key 1..128、clientOrderId 1..64；`!`/`~`/最大长度合法；空/超长/空白/控制/DEL/非 ASCII 编码与解码拒绝 | 严格 Codec 编码/解码拒绝 | DEC-09 同上 |
| FZ-01 | `TestStage36FZ01OldOnlinePathUnreachable`（`wal/open_strict_test.go`） | #W | `--- PASS ... (0.03s)`；legacy 子测试 PASS | AST 静态检查非 domain 生产代码无旧 `wal.Open`/`Append(domain.EventBatch)`/旧 codec/旧 `CXSN` 路径；legacy CXWL/CXSN 被 `OpenStrict` 以专用错误拒绝，SHA-256 与目录条目不变 | 静态源码可达性 + 旧格式只读识别（不修改文件） | DEC-09 同上 |
| FZ-02 | `TestStage36FZ02IdempotencyRetentionPermanent`（`engine/execution_test.go`） | #E | `--- PASS ... (0.04s)` | Index 每条 `expiresAt=null`/`retentionPolicy=permanent`/身份一致；时钟前移后重放原结果不写 WAL；Index 数==WAL seq（无清理路径）；生产代码静态无 `delete(...IdempotencyIndex)` | 真实 WAL/Engine + 函数级 `eng.now` 注入；生产源码静态检查 | DEC-09 同上 |
| FZ-02 | `TestStage36FZ02IdempotencySurvivesSnapshotReplayRestart`（`engine/persistence_test.go`） | #E | `--- PASS ... (0.16s)`；3 重放子测试 PASS | 真实 Snapshot 保存/加载后 Index 深相等；Snapshot+增量与 Full Replay 全 StateStore/Index 深相等；订单/管理/快照后命令重启重放原结果且不写 WAL（记录数 14 不变）；同 Key 不同 Hash 冲突不改写/不复活 | 真实 WAL/Snapshot 文件 + 重启 + Full Replay | DEC-09 同上 |
| FZ-03 | `TestStage36FZ03CommandScopeMatrix`（`engine/execution_test.go`） | #E | `--- PASS ... (0.05s)` | 10 类 CommandType 全部经 Engine 提交，Scope==Key.Scope==CommandType；10 类 ResultKind 精确映射；200/OK 摘要；ORDER/management Union 字段唯一匹配 | Engine 单写者真实提交/Apply/持久化状态；模块集成 | DEC-09 同上 |
| FZ-03 | `TestStage36FZ03RejectUnknownCommandScope`（`ledger/batch_validation_test.go`） | #L | `--- PASS ... (0.00s)`；10 子测试 PASS | 未知 CommandType/Scope/ResultKind、Scope/Kind 不匹配、零 RequestHash 拒绝（`ErrUnsupportedCommand`/`ErrInvalidIdempotency`）且状态不变；Key 未知 Scope/空 client/空 key/空格 key 拒绝 | Apply 枚举/映射校验 | DEC-09 同上 |
| FZ-03 | `TestStage36FZ03RequestHashVectors`（`ledger/idempotency_test.go`） | #L | `--- PASS ... (0.00s)`；11 子测试 PASS | V1/V2 固定向量逐字节一致；10 命令独立 SHA-256 编码复算一致且业务字段敏感性；`!`/`~` Key 边界合法 | 独立测试参考编码器（不复用生产 Hash helper） | DEC-09 同上 |
| FZ-04 | `TestStage36FZ04ResultUnionValidation`（`ledger/batch_validation_test.go`） | #L | `--- PASS ... (0.01s)`；9 个命令基线子测试 PASS | 7 管理命令 + 2 订单基线：ResultKind 唯一分支、管理结果/ORDER 字段缺省或多余拒绝、ManagementResult 值/事件不匹配、ORDER OrderID/MatchesSummary 不匹配拒绝且当前状态不变 | Apply 字段/Union/事件匹配校验 | DEC-09 同上 |
| FZ-04 | `TestStage36FZ04ResultSequenceHashMatch`（`ledger/batch_validation_test.go`） | #L | `--- PASS ... (0.01s)`；9 命令 × 11 篡改子测试 PASS | WAL/Command/Event 序列范围、RequestHash 非零、CreatedAt、ExecutionStatus、ResponseSummary、Retention/Expires、Key 匹配校验；不匹配拒绝且状态不变 | Apply 序号/Hash/时间/保留校验 | DEC-09 同上 |
| FZ-04 | `TestStage36FZ04ResultSequenceHashMatch`（`wal/codec_test.go`） | #W | `--- PASS ... (0.01s)`；8 ResultKind + 编码/解码拒绝子测试 PASS | 8 类 ResultKind Union 分支严格 round-trip；WAL/Command 序号与 RequestHash 保留；序号/Scope/ResultKind 不匹配与注入非适用分支字段编码/解码拒绝 | 严格 Codec 编码/解码拒绝 | DEC-09 同上 |
| FZ-05 | `TestStage36FZ05EnvelopeScopeIsolation`（`ledger/batch_validation_test.go`） | #L | `--- PASS ... (0.00s)`；4 组子测试 PASS | 管理/模拟入账/资金模式（PREPARE_FUNDS_MODE、ACTIVATE_FUNDS_TRADING）要求 GLOBAL+market=""；管理/入账/资金模式事件误用 MARKET 拒绝；订单事件要求 MARKET+市场已配置，使用 GLOBAL/空市场/混合市场/未知市场拒绝且状态不变；合法 GLOBAL 与 MARKET 基线成功 | Apply Scope 校验（真实纯函数） | DEC-09 同上 |
| FZ-05 | `TestStage36FZ05IdempotencyScopeIndependent`（`engine/execution_test.go`） | #E | `--- PASS ... (0.04s)` | 同 ClientID/Key 在 `PLACE_LIMIT` 与 `CREATE_ACCOUNT` 下独立记录、独立 WALSequence、分别重放原结果；Envelope Scope 与幂等 Scope 互不推断 | Engine 真实提交/Index 持久化 | DEC-09 同上 |
| FZ-06 | `TestStage36FZ06SimulatedCreditNoReservation`（`ledger/apply_test.go`） | #L | `--- PASS ... (0.00s)` | 成功批次仅 Credit+Journal：Journal.ReservationID=0、SourceType=SIMULATED_CREDIT、双笔借贷平衡（SYSTEM EXTERNAL_CLEARING ↔ USER USER_AVAILABLE）、CreditID=SourceID、SourceOrdinal=1、无 Reservation/ReservationEntry/Order/Trade；余额与账户序列/不变量通过 | Apply 资金/Reservation 校验 | DEC-09 同上 |
| FZ-06 | `TestStage36FZ06RejectForgedReservationEntry`（`ledger/apply_test.go`） | #L | `--- PASS ... (0.00s)`；11 子测试 PASS | 伪造 ReservationCreated/Consumed 事件、额外 Journal、Journal ReservationID 非零、Credit/Journal SourceType 混用、SourceID/Ordinal/JournalID 非法、错误 Posting 模板与账户类型均拒绝且状态不变 | Apply 资金/Reservation 校验 | DEC-09 同上 |
| FZ-06 支撑 | `TestStage36PlanManagementCommands`、`TestStage36SimulatedCreditPlannerDeterministicSystemAccount`（`matching/management_planner_test.go`）；`TestStage36SimulatedCreditSystemAccountSelection`（`engine/management_test.go`） | #M；#ALL | 4 个 matching 测试 + 7 子测试 PASS；`TestStage36SimulatedCreditSystemAccountSelection` 在 #ALL PASS | Planner 生成与 Apply 对齐；无 SYSTEM/仅 FROZEN/单 ACTIVE/多 ACTIVE 取最小 ID/最小冻结取次小/重复 200 次确定性（DEC-10）；Engine 同结果 | Planner/Engine 集成（无故障注入） | DEC-09 同上 |
| FZ-07 | `TestStage36FZ07FundingCreatedUniqueAndBalanced`（`ledger/order_test.go`） | #L | `--- PASS ... (0.00s)` | ReservationCreated 唯一派生 CREATED Entry：Version=1/SourceOrdinal=1/Amount=Before/After/FundingJournalID/EventSequence/CommandSequence；Funding Journal 与 Reservation 双向闭合、2 Posting 借贷平衡、JournalSources/ReservationEntrySources 索引、余额与不变量通过 | Apply 真实资金/预约状态 | DEC-09 同上 |
| FZ-07 | `TestStage36FZ07RejectDuplicateMissingMisboundFunding`（`ledger/order_test.go`） | #L | `--- PASS ... (0.01s)`；15 子测试 PASS | 重复 ReservationCreated、重复 Funding Journal、重复 Journal 来源键、缺失 ReservationCreated/Funding Journal、错绑 Journal SourceID/ReservationID/Posting 金额/模板、Reservation FundingJournalID/SourceOrdinal/Amount/Asset、状态级重复/缺失 CREATED Entry 均拒绝且状态不变 | Apply 校验 + 状态不变量 | DEC-09 同上 |
| FZ-08 | `TestStage36FZ08ZeroValuePreservation`（`wal/codec_test.go`） | #W | `--- PASS ... (0.00s)`；4 子测试（含 10 拒绝用例）PASS | TradeSettled 的 BuyerReleasedQuote=0/SellerBaseReleased=0、ReservationCreated 的 Consumed/Released=0 显式输出 `0` 并 round-trip；缺省/null/负数/非法非零拒绝；Batch 编码保留显式零 | 严格 Codec presence/零值区分 | DEC-09 同上 |
| FZ-08 | `TestStage36FZ08ZeroValuePreservation`（`ledger/order_test.go`） | #L | `--- PASS ... (0.02s)`；5 子测试 PASS | 真实撮合零费用成交保留 Settlement 零值；所有 Journal Posting/Entry 金额>0；CXS3 Snapshot payload 显式包含 `"buyerReleasedQuote":0`/`"sellerBaseReleased":0`，Decode round-trip 深相等；null/缺失/负数/非零篡改拒绝 | Apply + CXS3 Snapshot 编解码（真实 Encode/Decode） | DEC-09 同上 |
| FZ-08 | `TestStage36FZ08RejectZeroPostingEntryMutation`（`ledger/apply_test.go`） | #L | `--- PASS ... (0.00s)`；6 子测试（含 8 字段用例）PASS | 零 Funding/SimulatedCredit/Cancel Posting、零 ReservationConsumed/Released Entry 金额拒绝且状态不变；Entry 零 amount/journalId/sequence/sourceId/ordinal、空/未知 MutationType 拒绝；Journal 零 Posting 拒绝 | Apply 校验 + 包内字段验证器 | DEC-09 同上 |
| FZ-09 | `TestStage36FZ09FundedOrderFieldsFrozen`（`ledger/order_test.go`） | #L | `--- PASS ... (0.02s)`；39 子测试 PASS | OrderAccepted（AccountID/ReservationID/Side/Type/Price/OriginalSize/Version）、ReservationCreated（Account/Order/Reservation/Status/Version/Consumed/Released）、OrderOpened（OrderID/ClientOrderID/Account/Reservation/Side/Price/Remaining/Version/PlacementSeq）、TradeExecuted（Side/Price/Quantity）、PartiallyFilled/Filled（FillSize/Account/Version）、TradeSettled（Buyer/Seller/Reservation/BaseAmount/SellerBaseReleased）、ReservationConsumed（RemainingAfter）、OrderCanceled（OrderID/Account/Reservation/CanceledSize/Version）逐项篡改拒绝且状态不变 | Apply 订单/结算冻结字段校验 | DEC-09 同上 |
| FZ-09 | `TestStage36FZ09RejectedOrderNoFundingFacts`（`ledger/order_test.go`） | #L | `--- PASS ... (0.00s)`；7 个 t.Run 子测试 PASS | OrderRejected 仅消费 OrderID：ReservationID=0/Price=0/Version=1/PlacementSeq=0；无 Reservation/Entry/Journal/Credit/余额/进簿；伪造 Reservation/Journal 事件与非零字段、非法 Reason 拒绝且状态不变 | Apply 订单/资金事实校验 | DEC-09 同上 |
| FZ-10 | `TestStage36FZ10AppendExpectedConcurrentSingleWinner`（`wal/append_expected_test.go`） | #W | `--- PASS ... (0.01s)` | 24 goroutine channel barrier 并发同 expected：1 成功，其余 `ErrSequence*`；seq=1/records=1/NextSequence=2；文件字节大小为单帧；ReadAllRecords 与严格重开读回唯一 Batch | 并发单写者（WAL 锁内）；goroutine barrier；非真实断电 | DEC-09 同上 |
| FZ-10 | `TestStage36FZ10FailedAppendNoPublish`（`engine/execution_test.go`） | #E | `--- PASS ... (0.03s)` | `instrumentedWAL.failAppend` 注入 Append 失败：返回 `ErrEngineFailed`/`ErrInternalState`、fail-stop、不发布状态、后续写不再 Append、GetBook 只读可用；错误分类不误当业务拒绝 | `instrumentedWAL` 接口级/函数级故障注入 | DEC-09 同上 |
| FZ-10 | `TestStage36FZ10PublishSameCandidate`（`engine/execution_test.go`） | #E | `--- PASS ... (0.03s)` | 发布指针 `eng.state.Load() == ApplyBatch` 返回的 Candidate；发布前后 `EncodeSnapshotPayload` 字节一致；旧状态未被原地修改；存在真实 WAL Append | Engine `applyFn` 捕获（函数级注入）+ 真实 WAL 持久化 | DEC-09 同上 |
| FZ-10 支撑 | `TestStage36FailStopOnSequenceMismatch`、`TestStage36SubprocessSIGKILLAfterWALBeforePublish`、`TestStage36SubprocessSIGKILLBoundaryRestart`（`engine/execution_test.go`/`recovery_test.go`） | #E | 两个 SIGKILL 测试 `--- PASS ... (0.10s)/(0.11s)`；SequenceMismatch 在 #ALL PASS | Append 返回序号不一致 fail-stop 不发布；子进程 WAL fsync 返回后发布前 SIGKILL：WAL 13 条、Snapshot 1 单、重启 Snapshot+增量与 Full Replay 深相等且包含该 Batch | 子进程 SIGKILL 仅证明进程崩溃；非真实断电 | DEC-09 同上 |
| FZ-11 | `TestStage36FZ11SourceTypeUniqueness`（`ledger/reservation_test.go`） | #L | `--- PASS ... (0.00s)`；3 子测试 PASS | JournalSourceType 与 ReservationSourceType 合法集合分离（`SIMULATED_CREDIT` 仅 Journal、OrderFunding 必须 reservationId、Trade/Cancel ordinal/Reservation 约束）；重复 Journal `(sourceType,sourceId,sourceOrdinal)` 来源键 `ErrDuplicateSource`；订单批次禁止 SIMULATED_CREDIT Journal；拒绝后状态不变 | Apply 来源唯一键校验 | DEC-09 同上 |
| FZ-11 | `TestStage36FZ11EntrySourceIncludesReservationID`（`ledger/reservation_test.go`） | #L | `--- PASS ... (0.00s)` | 真实撮合两笔 consumed Entry 具有相同 `(sourceType,sourceId,sourceOrdinal)` 但不同 ReservationID，来源键因含 ReservationID 共存且分别指向正确 EntryKey；同 Reservation 重复来源注入 `ErrInvalidReservation` 且状态不变；状态级 source index 损坏被不变量拒绝 | Apply 来源唯一键 + 状态不变量 | DEC-09 同上 |

**FZ 目标测试名存在性核对**：上述全部 V2 §9.2/规格 §7.3 目标测试名均在对应包实际存在并 PASS；其中 `TestStage36FZ08ZeroValuePreservation` 同时在 `wal/codec_test.go` 与 `ledger/order_test.go` 执行 PASS，`TestStage36FZ04ResultSequenceHashMatch` 同时在 `ledger/batch_validation_test.go` 与 `wal/codec_test.go` 执行 PASS；其余目标测试各一处。未用整体测试结果替代逐项映射。

---

## 4. §9.3 其他专项测试核对

| V2 §9.3 专项 | 本轮执行/落位 | 结果与断言摘要 |
|---|---|---|
| `TestStage36PlacementSeqInvariant` | 新增于 `ledger/order_test.go`，命令 #L | PASS：Genesis=0；首次/第二次 OrderOpened 仅+1 且 `placementSeq=prev+1`；管理/撤单/拒绝不递增；越界 placementSeq 拒绝状态不变；篡改 LastPlacementSeq/Order.PlacementSeq 被 `validateInvariants` 拒绝 |
| `TestStage36SettlementTradeOrderbookCrossInvariant` | 新增于 `ledger/settlement_test.go`，命令 #L | PASS：Trade/SettlementGroup/Buyer/Seller/Reservation/Asset/金额闭合、Quote/Base Journal 存在与借贷平衡、Orderbook 价格档/FIFO/总量正例；26 项篡改（Settlement/Journal/Orderbook）均 `ErrInvalidState` |
| `TestStage36SnapshotReplayRecomputeConsistency` | 既有 `engine/recovery_test.go`（#ALL 通过） | PASS：Snapshot+增量与 Full Replay 完整 StateStore/Index/Cursors/Orderbooks 深相等与 payload 字节一致 |
| `TestStage36FixedSeedModelReference` | 新增于 `engine/execution_test.go`，命令 #E | PASS：固定 seed=20261224 生成 48 步管理/入账/限价/市价/撤单/查询序列；测试内独立 Reference 从 WAL records 重建（不复用生产 Planner/Apply helper），逐字段比较 Accounts/Assets/Balances/SystemBalances/Journals/Sources/Credits/Reservations/Entries/Sources/Orders/Trades/LastPlacementSeq/Control/Cursors/IdempotencyIndex/Orderbooks/Markets/MaxEntries；独立 RequestHash/ConfigHash 向量与 DEC-10 SYSTEM 最小 ACTIVE 账户复算；失败输出 seed+操作序列 |
| Engine 提交/幂等运行时专项（`TestStage36IdempotencyReplayNoWAL`～`TestStage36ApplyBeforeWAL` 等） | 既有 `engine/execution_test.go`、`engine/recovery_test.go`（#ALL 通过） | PASS；`TestStage36FailStopAfterWALFailure` 由 `TestStage36FZ10FailedAppendNoPublish`+`TestStage36FailStopOnSequenceMismatch`+`TestStage36RuntimeCursorWALDivergenceFailStop` 覆盖；`TestStage36PublishSameCandidate` 由 `TestStage36FZ10PublishSameCandidate` 覆盖 |
| 管理/模拟入账/资金模式专项（`TestStage36PlanManagementCommands`、`TestStage36EngineManagementCommands`、`TestStage36ManagementIdempotentReplay`、`TestStage36SimulatedCreditPlannerDeterministicSystemAccount`、`TestStage36ManagementPlanRejectsNegativeCreatedAt`、`TestStage36CreateAssetRejectsInvalidAssetID`、`TestStage36CancelOrderIDBoundaries`） | 既有 `matching/management_planner_test.go`、`engine/management_test.go`（#M 与 #ALL 通过） | PASS（含 7 类 Planner、负 CreatedAt、AssetID 正反例、SYSTEM 选择、重放/管理 API、CancelOrderID=0 边界） |
| Recovery 严格启动专项（`TestStage36OpenEngineFreshGenesis`、`...RecoverySnapshotIncrementalEqualsFullReplay`、`...BoundaryMismatch`、`...PrefixGap`、`...IncrementalFirstGap`、`...SnapshotConfigMismatch`、`...LegacyDataUnchanged`、`...EmptyWALAndSnapshot`、`...RuntimeCursorWALDivergenceFailStop`、`...SnapshotOperatorMutation`、`...PreservesLockDuringReadAllRecords`） | 既有 `engine/recovery_test.go`、`engine/persistence_test.go`（#ALL 通过） | PASS；`TestStage36RecoveryRejectsInvalidWAL` 由 `TestStage36OpenEngineRejectsCorruptedWALAndReleasesLock`/`TestStage36OpenEngineRejectsTruncatedWALTailNoTruncate`/`Engine reject corrupted WAL` 及 `wal/open_strict_test.go` 错误矩阵覆盖 |
| Snapshot 生命周期/Close/故障注入专项（`TestStage36SnapshotEmptyStateRejected`～`TestStage36SnapshotCloseQueuedCommandsThenWAL`、`TestStage36SnapshotFaultInjection`） | 既有 `engine/snapshot_test.go`、`ledger/snapshot_test.go`（#ALL 通过） | PASS（含 `saveSnapshotFn`/ledger 包内文件阶段注入、Close 等待/排队/多 Save 线性化、目录 fsync `ErrSnapshotDirSyncUncertain`） |
| GetBook 语义（`TestStage36GetBookReadOnlySnapshot`、`TestStage36GetBookAfterFailStop`、`TestStage36GetBookAfterClose`） | 既有等价覆盖 `TestStage36QueryNoStateMutation`、`TestStage36GetBookAfterFailStop`、`TestEngineSubmitAfterClose`（`engine/engine_test.go`/`execution_test.go`，#ALL 通过） | PASS：查询不写 WAL/不改 Index/不消耗 Cursor、返回独立快照；fail-stop 后返回最后 published 快照；关闭后返回 `ErrEngineClosed`（未另造重复命名测试） |
| HTTP/Server 专项（`TestStage36HTTP*`、`TestStage36Server*`、`TestStage36DefaultWAL*`） | 既有 `main_test.go`、`server_test.go`（#ALL 通过） | PASS：必填元数据 400 前置、UseNumber/实例 binding、响应丢失重放/冲突无 WAL、撤单头/OrderID 边界、启动分阶段无副作用、关闭顺序与监听失败保留 WAL |
| 并发/Race（`TestStage36DeterministicConcurrencyMatrix`） | 既有 `engine/engine_test.go` + `go test -race -count=1 ./...` | PASS：barrier 并发写/查询/SaveSnapshot 矩阵；全仓库 race 通过 |
| 固定种子 Reference 独立重算 | 见上 `TestStage36FixedSeedModelReference` | PASS |

---

## 5. 覆盖率观察

```text
go test -cover -count=1 ./...
ok  github.com/cloakscn/crypto-exchange          1.335s  coverage: 87.4% of statements
ok  github.com/cloakscn/crypto-exchange/domain   0.013s  coverage: 68.5% of statements
ok  github.com/cloakscn/crypto-exchange/engine   3.559s  coverage: 78.7% of statements
ok  github.com/cloakscn/crypto-exchange/ledger   0.226s  coverage: 77.9% of statements
ok  github.com/cloakscn/crypto-exchange/matching 0.041s  coverage: 87.2% of statements
ok  github.com/cloakscn/crypto-exchange/wal      0.484s  coverage: 76.8% of statements
```

- 覆盖率仅记录观察值，不作为验收门槛；未以覆盖率替代逐项 FZ 断言证据。

---

## 6. 未覆盖、UNKNOWN 与测试缺陷

| 项 | 状态 | 说明 |
|---|---|---|
| 真实断电、硬件缓存丢失、OS 崩溃后的文件系统持久化语义 | `UNKNOWN` | 本报告中的 SIGKILL 仅证明进程崩溃后可重放；故障注入为函数/字段/接口级模拟，不证明断电/缓存丢失 |
| 网络/共享文件系统 `flock`/inode/rename 目录 fsync 真实语义 | `UNKNOWN` | 本地文件系统测试不能证明 |
| 仓库外调用方依赖旧 Go API/旧数据目录与运维备份流程 | `UNKNOWN` | 不属本轮可控范围 |
| 真实 OS/syscall 故障注入 | `NOT COVERED` | V2 §9.1 设计未声称执行；本轮未将模拟错误冒充真实 syscall 故障 |
| §9.3 中与既有测试不同命名的若干专项（`TestStage36GetBookReadOnlySnapshot`、`TestStage36GetBookAfterClose`、`TestStage36FailStopAfterWALFailure`、`TestStage36PublishSameCandidate`、`TestStage36RecoveryRejectsInvalidWAL`） | `NOT COVERED`（不另造重复测试） | 已在 §4 映射既有等价覆盖测试且均 PASS；未改变既有测试名/意图 |
| `go test -count=1 -v ./matching/ -run 'TestPlan'` 中全部 Plan* 测试 | 已由 #2/#4/#13 全量包含 | #13 匹配 `TestStage36`#M; 全量 `go test -count=1 ./...` 与 race 已覆盖 `matching` 全部测试且 PASS |

- **测试缺陷**：本轮未发现需修改生产代码或删除/弱化既有断言才能解决的测试缺陷；独立审查指出少量非阻塞精度差异（测试意图注释/子用例命名与断言范围不完全对应：MINOR-01/03/04），已于 2026-12-24 整改中补充断言/收窄注释并同步 §3/§6 描述（见 `## 变更记录`）。

---

## 7. DEC-09 未提交证据口径与文件指纹

- **分支**：`stage3-design`
- **HEAD**：`dde668f5dc97990a0eec374cf320f4d44f5cf556`
- **Commit**：`UNVERIFIED_DUE_TO_NO_COMMIT`（本轮未授权且未执行任何 Git Commit/Push）
- **工作区 diff 指纹**：`git diff --binary | sha256sum` = `e884e74e966f9ad1c387a26ef260a8d1967250e11cfdd8ad18825dd221990213`（快照时间 2026-12-24T02:17:40Z；两份 P6 报告为新增未跟踪文件，不改变该 `git diff --binary` 指纹）
- **P6 改动/新增测试文件内容 SHA-256（快照）**：
  - `wal/codec_test.go`：`ee14c8f40e093eb3f22774f35b9c539cd30b3f2b1aaf733fdd20d96945dbcaca`
  - `ledger/batch_validation_test.go`：`989c58de7762534dceec542241f933b145dc1d36c1715afb4742f07bdd468b5a`
  - `ledger/idempotency_test.go`：`33ff864fbcc956bf07c5fa52c993e9304a88ba22aceb9e381a4f367352a488cd`
  - `ledger/apply_test.go`：`6577b0ac159cf116a14036f0aa70fb1c62858168520f2180900571d25351eeaa`
  - `ledger/order_test.go`：`e8d8edc0246159a8eab79b5738d20df01a6c5c9016a8a3eed8cc242f728cd24d`
  - `ledger/reservation_test.go`：`b3fe94d04af4a2d8d96a758b5912778217f06b7855c0308150a0229d7f29ba8a`
  - `ledger/settlement_test.go`：`06b79fa308ea329d1df5637745c4c8d6a56c3a518298b14e884ad89ff25ca4c6`
  - `engine/execution_test.go`：`bbdda6df1bda6cee2b2492d537ecca308f2d538dd37adf8b9d93aaa2d0526a01`
  - `engine/persistence_test.go`：`65c34427d375067cc7431243d03677456c4641ea0cd22756a1c763e020db735b`

> 说明：若后续授权 Commit，应按 DEC-09 在提交后补充 Commit SHA 并复跑基线命令；当前未提交状态仅以 HEAD + diff 指纹作为证据锚点。

---

## 8. 测试资产保护与声明

- 未删除、合并或改变既有测试意图/语义；对既有测试的修改仅为补充测试意图注释与增强断言（`TestStage36FZ02IdempotencyRetentionPermanent`、`TestStage36FZ03CommandScopeMatrix`），未降低断言标准。
- 未使用 Mock 替代真实 WAL/Snapshot/文件系统/子进程边界；故障注入明确区分函数/字段/接口级与子进程 SIGKILL；真实断电保持 `UNKNOWN`。
- 未执行 Git Commit/Push/Reset/Checkout/Stash/Clean；未修改生产代码或白名单外文件。
- 本报告为 `PE-S36-INT-P6` Rev 1 的 P6-D3 测试报告，仅描述本轮实际执行与结果，不构成用户验收、阶段验收、Commit/Push/合并/部署授权；未伪造测试输出、Commit 或时间线。

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1（原报告） | 2026-12-24 | P6 测试报告初稿（§7 指纹为当次快照） | P6 测试执行证据 | 本文档 | 历史记录 |
| V2（MINOR/INFO 整改） | 2026-12-24 | 修正计数口径（#10 为 17 个顶层测试；FZ-09 为 7 个 t.Run 子测试；Settlement 为 26 项篡改）；FZ-05 增补资金模式 Scope 子组；§6 测试缺陷表述改为如实记录非阻塞精度问题；追加本变更记录；§7 指纹保留为 V1 快照，整改后受影响测试文件新 SHA-256：`ledger/batch_validation_test.go` `b847e86846c67e768c2582b0b0f2a87a93b44e1dd00e3b8dafea60ff694d93ab`、`ledger/idempotency_test.go` `197ff51635470e35746ac5fb5cd84cf1e46d3ab6ab9a5770010031a86dbdf9be`、`engine/execution_test.go` `79e254584aa8d33bf9639d7b16f90d171c7b8b34792a4aa16f95564eb83fe748`；整改后 `go test ./... -count=1` 全 PASS | 独立审查 MINOR-01～05 与 INFO-01（用户 2026-12-24 授权修复全部遗留项） | 本文档计数/表述与测试精度整改说明 | 用户授权修复；待独立复审 |
