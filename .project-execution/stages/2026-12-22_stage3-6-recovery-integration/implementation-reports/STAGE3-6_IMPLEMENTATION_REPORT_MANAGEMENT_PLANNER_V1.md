# STAGE3-6_IMPLEMENTATION_REPORT_MANAGEMENT_PLANNER_V1.md — Stage 3.6 P1 管理与资金 Planner 实施报告

> **文档性质：IMPLEMENTATION REPORT（P1 实施报告 / Manifest P1-D2）**
>
> - **Task ID / Revision**：`PE-S36-INT-P1` / `Rev 1`（仅对当前输入版本与授权范围有效）。
> - **阶段 / 产物**：Stage 3.6 剩余集成 P1（管理与资金 Planner）；Manifest §8 `P1-D2`。
> - **设计输入（权威）**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（`PE-S36-INT-002` Rev 1，独立审查 `PASS`），重点 §3.4 P1、§3.5A/B 文件白名单、§4、§8.1、§9.3、§10.1/§10.2、§11。
> - **设计审查输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V2.md`（`PE-S36-INT-DR-002` Rev 1，`PASS`；非阻塞 `INT2-DR-MINOR-01`）。
> - **权威规格与基线输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、既有整改成果 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/*/STAGE3-6_*REMEDIATION_V1.md`。
> - **授权依据**：用户 2026-12-23「批准全部 DEC 推荐方案，授权 P1」；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_DEC_APPROVAL_P1_AUTHORIZATION_V1.md`（`AUTHORIZATION_GRANTED`）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §8（Task `PE-S36-INT-P1` Rev 1）。
> - **实施日期**：2026-12-23。
> - **输入/输出 Git 版本**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556`，未提交脏工作区（未执行任何 Git Commit/Push/Reset/Checkout/Stash/Clean 或索引写操作）。
> - **环境**：Linux amd64，`go version go1.24.13 linux/amd64`。
> - **诚实性声明**：本报告中的命令与结果均为本轮实际执行输出；未执行或被禁止的事项（P2～P6、Engine/HTTP/Recovery/旧路径退场/FZ-01～FZ-11、SIGKILL、真实断电等）按 `NOT COVERED` / `UNKNOWN` 标注，不冒充完成或通过。

---

## 1. 交付摘要

按 V2 §4 实现 7 类非订单命令确定性 GLOBAL Batch Planner 与共享校验，并导出 `ledger.ValidAssetID` 薄封装：

- 新增 `matching/management_planner.go`：`PlanCreateAccount`、`PlanChangeAccountStatus`、`PlanCreateAsset`、`PlanChangeAssetStatus`、`PlanPrepareFundsMode`、`PlanActivateFundsTrading`、`PlanSimulatedCredit`，以及对应 Input 类型、`ErrNoActiveSystemAccount`、元数据/哈希/Cursor/`CreatedAt`/AssetID/业务前置校验、GLOBAL 事件构造、Batch/IdempotencyResult/ManagementResult/AccountVersionChanges 构造、SYSTEM 清算账户最小 AccountID 确定性选择。
- 新增 `matching/management_planner_test.go`：覆盖 V2 §4.4 与 P1 验收要求，所有成功批次均用真实 `ledger.ApplyBatch` 验证应用结果，所有拒绝路径断言零 Batch 与状态深比较不变。
- 修改 `ledger/market.go`：仅新增导出薄封装 `ValidAssetID(value string) bool { return validAssetID(value) }` 与文档注释；未改变既有 Genesis/ConfigHash/`buildMarketBindings`/`validateMarketActive` 等行为。
- 修改 `ledger/market_test.go`：新增 `TestValidAssetIDExported`（含 `strings` import）；既有测试未修改、未弱化。
- 新增本实施报告（P1-D2）与测试报告（P1-D3），见 §6。
- 未修改 `matching/planner.go`、`matching/planner_test.go`、`ledger/state.go`、`ledger/apply.go`、`wal/*`、`engine/*`、`main.go`、`server.go`、`domain/*`、既有 `docs/*`、Manifest、决策记录、CHANGELOG/AGENTS/Makefile/orderbook 等范围外文件；既有未提交 WIP 与整改基线保持原状。

---

## 2. 文件变更清单与白名单核对

### 2.1 本轮允许范围与实际改动

| 文件 | 动作 | 本轮实际改动 |
|---|---|---|
| `matching/management_planner.go` | 新增 | 7 类 Planner、Input 类型、`ErrNoActiveSystemAccount`、共享校验与 Batch 构造（见 §3） |
| `matching/management_planner_test.go` | 新增 | P1 全量正反例、Apply 对齐、确定性/纯函数/深比较/系统账户选择测试（见测试报告） |
| `ledger/market.go` | 最小修改（新增） | 仅新增 `ValidAssetID` 导出薄封装与注释；其余内容保持既有整改基线 |
| `ledger/market_test.go` | 最小修改（新增） | 仅新增 `TestValidAssetIDExported` 与 `strings` import；既有测试保持 |
| `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_MANAGEMENT_PLANNER_V1.md` | 新增 | 本报告（P1-D2） |
| `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_MANAGEMENT_PLANNER_V1.md` | 新增 | P1 测试报告/证据（P1-D3） |

说明：工作区在本任务启动前已含大量未提交 WIP（含 `ledger/market.go`、`ledger/market_test.go`、`matching/planner.go`、`matching/planner_test.go` 等已修改项与多份未跟踪文档/代码）。本轮在 `ledger/market.go` 与 `ledger/market_test.go` 上仅作上述加法，未覆盖或回退既有改动；`matching/planner.go`、`matching/planner_test.go` 等在 `git status` 中显示为 `M` 属于任务前既有 WIP，本轮未写入。

### 2.2 未改动/禁止范围

- 未修改：`matching/planner.go`、`matching/planner_test.go`、`ledger/state.go`、`ledger/apply.go`、`ledger/idempotency.go`、`ledger/journal.go`、`ledger/order.go`、`ledger/batch_validation.go`、`ledger/cursor.go`、`ledger/snapshot.go`、`wal/*`、`engine/*`、`main.go`、`server.go`、`domain/*`、`orderbook/`（保持删除状态）、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、既有 `docs/*`、V1/V2 设计、审查报告、Manifest、决策记录。
- 未执行：任何 Git Commit/Push/Reset/Checkout/Stash/Clean 或索引写操作。
- 未新增 `*_extra_test.go`；新增测试命名符合 `management_planner.go → management_planner_test.go`、`market.go → market_test.go`。

---

## 3. 逐项实现说明（对照 V2 §4）

### 3.1 公共契约与共享校验（`matching/management_planner.go`）

- 复用既有 `matching.CommandMeta`（未修改 `matching/planner.go`）；新增 7 个 Input 类型，均包含 `Meta CommandMeta`、`WALSequence`、`CommandSequence`、`FirstEventSequence`、`CreatedAt int64` 及各自业务字段；`SimulatedCreditInput` 额外包含 `FirstCreditID`、`FirstJournalID`。
- `validateManagementCreatedAt`：所有 7 类 Planner 在任何业务前置前校验 `CreatedAt >= 0`；`CreatedAt < 0` 返回 `matching.ErrInvalidCommandMeta` 包装（关闭 `INT2-DR-MINOR-01` 澄清，不新增未批准导出 sentinel）；`CreatedAt == 0` 合法；`CreatedAt` 仅等值写入事件/幂等结果，不参与算术或 RequestHash。
- `validateManagementCommandMeta`：
  - `Meta.Scope == 对应 CommandType`；
  - `CREATE_ACCOUNT`/`CHANGE_ACCOUNT_STATUS`/`SIMULATED_CREDIT`：`Meta.AccountID >= 1` 且等于目标 `AccountID`；
  - `CREATE_ASSET`/`CHANGE_ASSET_STATUS`/`PREPARE_FUNDS_MODE`/`ACTIVATE_FUNDS_TRADING`：`Meta.AccountID == 0`；
  - 复用 `validateCommandMetaIdentity` 校验 `ClientID`/`IdempotencyKey`/`RequestID` 可见 ASCII 长度上限（64/128/128）；
  - `RequestHash` 非零（零值返回 `ErrInvalidCommandMeta`），不自动回填。
- 每类 Planner 调用对应 `ledger.*RequestHash`（`CreateAccountRequestHash`、`ChangeAccountStatusRequestHash`、`CreateAssetRequestHash`、`ChangeAssetStatusRequestHash`、`SimulatedCreditRequestHash`、`PrepareFundsModeRequestHash`、`ActivateFundsTradingRequestHash`）校验非零 Hash 与字段复算值一致；不匹配返回 `ErrRequestHashMismatch`。
- 每类 Planner 调用既有 `validateBaseCursorInputs(state, WALSequence, CommandSequence, FirstEventSequence)`（内部校验 `Cursors.ValidateState` 与相邻序列），失败映射 `ErrCursorMismatch`。
- 资产 ID 校验统一调用 `ledger.ValidAssetID`（单一来源，不复制规则）；非法 `AssetID` 返回 `ErrInvalidCommandMeta` 包装（关闭 `INT2-DR-MINOR-01`）。涉及 AssetID 的 Planner：`PlanCreateAsset`、`PlanChangeAssetStatus`、`PlanSimulatedCredit`。
- 业务前置错误使用既有可 `errors.Is` 判定 sentinel：`ledger.ErrAccountExists` / `ErrAccountNotFound` / `ErrAssetExists` / `ErrAssetNotFound` / `ErrInvalidTransition` / `ErrInvalidBatch` / `ErrFundsModeDisabled` / `ErrAccountVersionMismatch` / `ErrInvalidState`；`SIMULATED_CREDIT` 无可用清算账户返回新增导出 `matching.ErrNoActiveSystemAccount`（错误信息包含 `type=SYSTEM status=ACTIVE` 筛选条件与原因）。
- `globalEventBuilder`：统一生成 `Scope=GLOBAL`、`Market=""`、`Timestamp=CreatedAt`、连续 `EventSequence`、`Event.Type == Envelope.EventType` 的事件。
- `buildManagementBatch`：
  - 完整生成 Batch 字段：`WALSequence`、`CommandSequence`、`CommandType`、`RequestID`、`IdempotencyKey: &key`（非 nil）、`Events`、`CreatedAt`、`IdempotencyResult`、`AccountVersionChanges`（非 nil，空变化使用非 nil 空切片）；
  - `IdempotencyResult`：`ClientID/Key/Scope/RequestHash` 来自 Meta；`ExecutionStatus=SUCCEEDED`；`OriginalResponseSummary={200,"OK",""}`；`ResultKind` 按 CommandType 映射；`ManagementResult` 仅含该分支字段；`OrderID=nil`、`MatchesSummary=nil`、`ExpiresAt=nil`、`RetentionPolicy=permanent`；`WALSequence/CommandSequence/EventSequenceStart/EventSequenceEnd/CreatedAt` 与 Batch 一致；
  - 拷贝事件切片与 `AccountVersionChanges` 切片，Payload/Result 指针每次调用新分配，不引用 state map/slice/指针。
- `accountVersionSequence` 检查：相关账户 `Sequence == math.MaxUint64` 返回 `ErrAccountVersionMismatch` 包装；`SIMULATED_CREDIT` 受影响账户 ID 去重并按升序排序（符合 Apply 精确集合/升序校验）。

### 3.2 7 类 Planner 对照（V2 §4.2）

| Planner | 实现要点 |
|---|---|
| `PlanCreateAccount(CreateAccountInput)` | 校验 `CreatedAt>=0`、Meta（`AccountID>=1` 且等于目标）、`AccountType∈{USER,SYSTEM}`、Hash、Cursor、账户不存在；生成单事件 `AccountCreated{accountID, accountType, status:"ACTIVE", createdAt=CreatedAt}`；`ResultKind=ACCOUNT_CREATED`；`ManagementResult{accountId, accountType}`；`AccountVersionChanges=[]`（非 nil）；不消耗 Next*ID |
| `PlanChangeAccountStatus(ChangeAccountStatusInput)` | 校验 `CreatedAt>=0`、Meta（必填且等于目标）、`ExpectedStatus/NewStatus∈{ACTIVE,FROZEN}` 且不同、`Reason!=""`、`Actor∈{CLIENT,SYSTEM}`、Hash、Cursor、账户存在且当前状态等于 `ExpectedStatus`、账户 `Sequence!=MaxUint64`；生成 `AccountStatusChanged{accountId, expectedStatus, newStatus, reason, actor}`；`ResultKind=ACCOUNT_STATUS_CHANGED`；`ManagementResult{accountId, previousStatus=ExpectedStatus, newStatus}`；`AccountVersionChanges=[{id, seq, seq+1}]`；不消耗 Next*ID |
| `PlanCreateAsset(CreateAssetInput)` | 校验 `CreatedAt>=0`、Meta（`AccountID==0`）、`ledger.ValidAssetID(AssetID)`、`Scale<=18`、Hash、Cursor、资产不存在；生成 `AssetCreated{assetId, scale, status:"ACTIVE", createdAt=CreatedAt}`；`ResultKind=ASSET_CREATED`；`ManagementResult{assetId, scale}`；`AccountVersionChanges=[]`；不消耗 Next*ID |
| `PlanChangeAssetStatus(ChangeAssetStatusInput)` | 校验 `CreatedAt>=0`、Meta（`AccountID==0`）、`ledger.ValidAssetID(AssetID)`、状态枚举 `ACTIVE/DISABLED` 且不同、`Reason!=""`、Hash、Cursor、资产存在且当前状态等于 `ExpectedStatus`；生成 `AssetStatusChanged{assetId, expectedStatus, newStatus, reason}`；`ResultKind=ASSET_STATUS_CHANGED`；`ManagementResult{assetId, previousStatus=ExpectedStatus, newStatus}`；`AccountVersionChanges=[]`；不消耗 Next*ID |
| `PlanPrepareFundsMode(PrepareFundsModeInput)` | 校验 `CreatedAt>=0`、Meta（`AccountID==0`）、`Reason!=""`、`Actor∈{CLIENT,SYSTEM}`、Hash、Cursor、`Control.ConfigHash==ledger.MarketsConfigHash(state.Markets)`、当前 flags 为 `{false,false}`、`ControlVersion!=MaxUint64`；生成 `FundsModePrepared{controlVersion=current+1, expectedPreviousFlags={false,false}, newFlags={true,false}, configHash=Control.ConfigHash, reason, actor}`；`ResultKind=FUNDS_MODE_PREPARED`；`ManagementResult{controlVersion, configHash, fundsModeEnabled=true, fundsTradingEnabled=false}`；`AccountVersionChanges=[]` |
| `PlanActivateFundsTrading(ActivateFundsTradingInput)` | 校验 `CreatedAt>=0`、Meta（`AccountID==0`）、`Reason!=""`、`Actor∈{CLIENT,SYSTEM}`、Hash、Cursor、`Control.ConfigHash==ledger.MarketsConfigHash(state.Markets)`、当前 flags 为 `{true,false}`、`ControlVersion!=MaxUint64`；生成 `FundsTradingActivated{controlVersion=current+1, expectedPreviousFlags={true,false}, newFlags={true,true}, configHash=Control.ConfigHash, reason, actor}`；`ResultKind=FUNDS_TRADING_ACTIVATED`；`ManagementResult{controlVersion, configHash, fundsModeEnabled=true, fundsTradingEnabled=true}`；`AccountVersionChanges=[]` |
| `PlanSimulatedCredit(SimulatedCreditInput)` | 校验 `CreatedAt>=0`、Meta（必填且等于目标账户）、`ledger.ValidAssetID(AssetID)`、`Amount>0`、Hash、Cursor（`validateBaseCursorInputs` + `FirstCreditID==NextCreditID`、`FirstJournalID==NextJournalID`，均非 0/非 MaxUint64，`FirstEventSequence!=MaxUint64`）、`Control.FundsModeEnabled`（不要求 `FundsTradingEnabled`）、目标账户存在且 `USER+ACTIVE`、资产存在且 `ACTIVE`；扫描全部账户选择 `Type=SYSTEM && Status=ACTIVE` 中最小 `AccountID`（无则 `ErrNoActiveSystemAccount`；不依赖 map 顺序、不提前 return）；生成 2 事件：① `SimulatedCreditApplied{creditId=FirstCreditID, accountId, assetId, amount, journalId=FirstJournalID, sourceType=SIMULATED_CREDIT, sourceId=FirstCreditID, sourceOrdinal=1, requestId=Meta.RequestID}`；② `JournalPosted{journalId=FirstJournalID, sourceType=SIMULATED_CREDIT, sourceId=FirstCreditID, sourceOrdinal=1, assetId, reservationId=0, postings=[SYSTEM EXTERNAL_CLEARING Debit amount, USER USER_AVAILABLE Credit amount]}`；`ResultKind=CREDIT_APPLIED`；`ManagementResult{creditId, journalId, accountId, assetId, amount}`；`AccountVersionChanges` 为 `{AccountID, systemAccountID}` 按 AccountID 升序去重后的 `{id, seq, seq+1}`（检查溢出）；消耗 CreditID/JournalID |

### 3.3 `ledger/market.go` 导出薄封装

```go
// ValidAssetID reports whether value is a canonical asset identifier:
// length 1..32 bytes using only A-Z, 0-9, '_', '-', '.'.
// It delegates to the single internal validAssetID implementation used by
// state, apply, and journal validation.
func ValidAssetID(value string) bool { return validAssetID(value) }
```

- 委托 `ledger/state.go:396` 既有 `validAssetID`，未复制规则、未改 `ledger/state.go`。
- 不改动 `MarketBinding.ConfigHash`、`buildMarketBindings`、`validateMarketActive`、`validatePriceQty` 或 Genesis 逻辑。
- `ledger/market_test.go` 新增 `TestValidAssetIDExported`，正反例与 `validAssetID` 逐项一致性断言，覆盖空、小写、`/`、空格、控制字符、非 ASCII、33/64 字节及 1/32 字节边界与 `_-.'` 字符。

### 3.4 DEC 与审查澄清落实

| 项 | 落实情况 |
|---|---|
| `DEC-01`（SYSTEM 开通流程） | P1 测试夹具按 `CREATE_ACCOUNT(SYSTEM) → CREATE_ACCOUNT(USER) → CREATE_ASSET → PREPARE_FUNDS_MODE → ACTIVATE_FUNDS_TRADING → SIMULATED_CREDIT` 顺序构建状态；协议本身不强制固定账户 ID（测试使用 1/2/3 等明确 ID）；不新增 HTTP 路由或自动 bootstrap |
| `DEC-08`（新增文件白名单） | 新增 `matching/management_planner.go`、`matching/management_planner_test.go`；`ledger/market.go`、`ledger/market_test.go` 仅最小加法 |
| `DEC-10`（系统清算账户选择） | 扫描全部 `SYSTEM+ACTIVE` 账户取最小 `AccountID`；无则 `ErrNoActiveSystemAccount`；多个取最小不拒绝；测试覆盖无 SYSTEM/仅 USER、仅 FROZEN SYSTEM、单 ACTIVE、多 ACTIVE 取最小、最小冻结后取次小、重复 200 次确定性、用户 ID 小于系统 ID 时 `AccountVersionChanges` 排序 |
| `INT2-DR-MINOR-01`（sentinel 唯一化） | `CreatedAt < 0` 与非法 `AssetID` 统一包裹 `matching.ErrInvalidCommandMeta`；未新增 `ErrInvalidAssetID` 等未批准导出 API；业务前置错误使用既有 ledger sentinel 与新增 `ErrNoActiveSystemAccount` |
| `DEC-11` / Engine / HTTP / Recovery / FZ | 不在 P1 实施范围；未实现、未修改相关文件、未声称 PASS |

---

## 4. 纯函数与 Apply 对齐验证

- Planner 仅读取 `state`（Accounts/Assets/Control/Markets/Cursors），不访问 WAL、文件、时钟、随机数，不修改 `state`；测试在成功与所有拒绝路径均做 `state.Clone()` 后 `reflect.DeepEqual` 深比较不变。
- 所有合法生成 Batch 在测试中均通过真实 `ledger.ApplyBatch(state, batch, batch.WALSequence)` 应用成功，并逐字段断言：
  - 账户/资产创建与状态变更；
  - `ControlVersion`、`FundsModeEnabled`、`FundsTradingEnabled`、`ConfigHash`；
  - `SIMULATED_CREDIT` 用户余额、系统 `EXTERNAL_CLEARING` 借方累计、`Credits`、`Journals`、`JournalSources`、无 Reservation/ReservationEntry、Cursors 推进（含连续第二次 Credit 使用 `NextCreditID/NextJournalID` 递增）；
  - `AccountVersionChanges` 与账户 `Sequence` 实际推进一致；
  - `ApplyBatch` 后 `IdempotencyIndex` 记录 `RequestHash`/`Result` 与 Batch `IdempotencyResult` 深相等；
  - `ApplyBatch` 不修改输入 `current`。
- 确定性/独立性测试：同类 Planner 重复调用输出 `reflect.DeepEqual` 相同；两次调用 Payload、`IdempotencyResult`、`ManagementResult`、`IdempotencyKey` 指针不共享；修改返回 Batch 不影响下一次输出或 `state`。

---

## 5. 实际执行命令与结果（摘要）

> 完整命令/输出摘要/覆盖率见同目录测试报告 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_MANAGEMENT_PLANNER_V1.md`。以下为本轮在 `/data/workspace/crypt-exchange` 实际执行结果（2026-12-23，Go 1.24.13 linux/amd64）。

| 命令 | 实际结果 |
|---|---|
| `go test -count=1 ./...` | exit 0；`root 0.425s`、`domain 0.006s`、`engine 2.225s`、`ledger 0.070s`、`matching 0.039s`、`wal 0.438s` 全部 `ok` |
| `go test -race -count=1 ./...` | exit 0；`root 1.440s`、`domain 1.029s`、`engine 4.400s`、`ledger 1.281s`、`matching 1.190s`、`wal 2.896s` 全部 `ok` |
| `go vet ./...` | 无输出，exit 0 |
| `go test -cover -count=1 ./matching/ ./ledger/` | exit 0；`matching` coverage `87.2% of statements`；`ledger` coverage `65.3% of statements`；按 coverprofile 统计 `matching/management_planner.go` 为 298/316 statements（94.3%），`ledger/market.go` 中 `ValidAssetID` 为 100% |
| `git diff --check` | 无输出，exit 0 |
| 定向测试 `go test -count=1 -v ./matching/ -run 'TestStage36(...)|TestManagementPlanner'` | 7 类 Planner 成功/负时间/元数据与 Hash/Cursor/业务前置/系统账户确定性/AssetID 正反例/纯函数等全部子测试 PASS（详见测试报告） |
| 定向测试 `go test -count=1 -v ./ledger/ -run 'TestValidAssetID\|TestMarketBindingConfigHashAndGenesis\|TestNewGenesisStateRequiresExplicitNonEmptyConfig'` | `TestValidAssetIDExported`、`TestValidAssetID`、Genesis/ConfigHash 既有测试全部 PASS |

---

## 6. 报告路径

- P1-D2（本文件）：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_MANAGEMENT_PLANNER_V1.md`
- P1-D3：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_MANAGEMENT_PLANNER_V1.md`

---

## 7. 未覆盖项、风险与 UNKNOWN

### 7.1 未覆盖 / 未实施（如实标注）

- P2～P6 全部不在本任务授权范围：未实现 Engine 单写者命令循环/幂等运行时/管理内部 API、HTTP/Server 适配、严格 Recovery/Snapshot 生命周期、旧路径退场、FZ-01～FZ-11 目标测试与证据矩阵。
- 未新增/未修改 `engine/*`、`main.go`、`server.go`、`wal/*`、`ledger/{apply,state,idempotency,journal,order,batch_validation,cursor,snapshot}.go`、`matching/planner.go`。
- 未验证真实断电/硬件缓存丢失语义（保持 `UNKNOWN`）；未执行 SIGKILL 子进程测试（属后续阶段）。
- P1 新 Planner 目前仅有测试调用方，无生产调用方（符合 P1“不接触 Engine/HTTP”边界）；Engine 错误映射（命令级拒绝、不写 WAL、不 fail-stop）与 `ManagementResult` 回复构造待 P2 实现与验证。
- `matching/management_planner.go` 覆盖率 94.3%（按 statements）；未覆盖主要为防御性分支（`buildManagementBatch` 的空事件/缺 `ManagementResult`、`globalEventBuilder` 的 0 序列、`simulatedCreditVersionChanges` 的账户缺失等，正常调用路径在 Planner 前置校验后不可达）。
- `ledger` 包整体覆盖率 65.3% 为既有代码基线观察值，并非 P1 目标指标；新增 `ValidAssetID` 函数覆盖 100%。

### 7.2 风险 / UNKNOWN

- 仓库外是否存在依赖本次新增导出 API（`matching.ErrNoActiveSystemAccount`、7 类 Input/Plan、`ledger.ValidAssetID`）的调用方：`UNKNOWN`（仓库内已核实无除测试外调用方）。
- 设计/规格未要求在 P1 中固定系统清算账户 ID；按 `DEC-10` 采用最小 `SYSTEM+ACTIVE AccountID` 规则；若未来要求固定清算账户 ID 需规格/配置扩展与另行授权（`UNKNOWN`，不在 P1 扩展）。
- 未执行 Git Commit；按 `DEC-09`，未提交状态下证据 Commit 字段应标 `UNVERIFIED_DUE_TO_NO_COMMIT`（见测试报告）。

---

## 8. 交付确认

- 7 类 Planner 与 `ledger.ValidAssetID` 已按 V2 §4 实现；P1 必需测试已编写并实际执行通过；`go test ./...`、`go test -race -count=1 ./...`、`go vet ./...`、覆盖率命令、`git diff --check` 均实际通过（见 §5 与测试报告）。
- 本轮仅修改/新增白名单内文件；既有未提交 WIP、整改基线与范围外文件保持原状；未执行 Commit/Push。
- 本报告不构成用户验收；P1 独立实施审查（P1-D4）与用户验收（P1-D5）待后续任务执行。
