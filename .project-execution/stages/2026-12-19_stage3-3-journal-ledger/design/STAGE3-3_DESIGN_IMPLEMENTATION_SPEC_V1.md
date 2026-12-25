# STAGE3-3_DESIGN_IMPLEMENTATION_SPEC_V1.md — Stage 3.3 实施规格（Journal / Ledger）

> 文档类型：Stage 3.3 设计与实施规格（`MAINTAINER REVIEW (NOT INDEPENDENT)`）。
> 现行口径：**单一 schema、无版本概念、无旧数据兼容、无数据迁移**。
> 状态说明：首版实现已完成，2026-12-19 经用户最终验收通过并闭合；实际实现与测试状态见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`；本文不构成后续 Commit、Push、合并或部署授权。
> 权威性：字段、类型、枚举、严格 Codec 以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` 为唯一规范来源；架构语义以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` 与 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` 为准。

## 1. 结论摘要

1. Stage 3.3 在现有 `ledger` 包上增加 Journal、Posting、Credit、Journal 来源唯一键和余额投影。
2. 本阶段只实现 `SIMULATED_CREDIT` 批次：`SimulatedCreditApplied` + `JournalPosted` 必须成对闭合；其他来源类型的 `JournalPosted` 留到后续阶段。
3. 余额投影从 Journal/Posting 派生：用户 `Available`/`Reserved` 写入 `Balances`，系统科目写入 `SystemBalances`。
4. `FEE_REVENUE` 第一版不开放；`Reservation`、`ReservationEntry`、Funded Order、Settlement、Snapshot 与在线 `commitBatch` 均不在 3.3。
5. 本阶段实施、验收、Commit、Push、合并与部署均需另行明确授权。

## 2. 权威来源与裁定原则

| 优先级 | 来源 | 用途 |
|---|---|---|
| 1 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` | 字段、类型、枚举、零值、严格 Codec 的唯一规范来源 |
| 2 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` | Journal/Posting、Credit、Balance 与 Apply 语义 |
| 3 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` | 测试口径与 FZ 验收边界 |
| 4 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md` | 状态记录与治理决策 |

裁定原则：

- Apply 必须是确定性纯函数，不访问 WAL、文件、HTTP、时钟或随机数；
- Apply 不修改 current；失败时候选与 current 均不产生可见变更；
- 不得信任 Planner 的 Posting/金额；模拟入账模板由 Apply 独立复核；
- 不得把 3.3 范围外的 FZ 子项标为 PASS。

## 3. 范围边界

### 3.1 允许范围（实施需另行授权）

- 扩展 `ledger` 包：
  - `Journal`、`Posting`、`Credit`、`JournalSourceKey`；
  - `Journals`、`JournalSources`、`Credits` 状态；
  - 用户余额 `Balances` 投影与系统余额 `SystemBalances` 投影；
- 扩展 `ApplyBatch` 支持 `SIMULATED_CREDIT` Batch（`SimulatedCreditApplied` + `JournalPosted`）；
- 校验模拟入账 Posting 模板、来源唯一键、借贷平衡、账户/资产状态与科目权限；
- 从 Journal/Posting 推导用户/系统余额并校验不变量；
- 独立 Ledger Reference 测试与现有 3.2 管理事件回归测试。

### 3.2 明确不在 Stage 3.3 范围

- 不实现 `ReservationCreated`/`ReservationConsumed`/`ReservationReleased` 与 ReservationEntry；
- 不实现 `ORDER_FUNDING`、`TRADE_SETTLEMENT`、`ORDER_CANCELLATION` 来源的 Journal 业务；
- 不实现订单事件、Funded Order、Trade、SettlementGroup、TradeSettled；
- 不实现 Snapshot 资金状态；
- 不切换在线 `engine/execution.go` 的 `commitBatch`，不移除 Stage 3.1 过渡例外；
- 不修改 `domain/*`、`engine/*`、`wal/*`、`main.go`、`server.go`；
- 不修改 `README.md`、`CHANGELOG.md`；
- 不 Commit、Push、合并、部署或接入真实资金。

## 4. 状态模型

### 4.1 新增状态

```go
type JournalSourceKey struct {
    SourceType    wal.JournalSourceType
    SourceID      uint64
    SourceOrdinal uint32
}

type Journal struct {
    JournalID      uint64
    SourceType     wal.JournalSourceType
    SourceID       uint64
    SourceOrdinal  uint32
    AssetID        string
    ReservationID  uint64
    Postings       []Posting
    EventSequence  uint64
    CommandSequence uint64
}

type Posting struct {
    AccountID         uint64
    LedgerAccountCode wal.LedgerAccountCode
    AssetID           string
    Direction         wal.Direction
    Amount            int64
}

type Credit struct {
    CreditID       uint64
    AccountID      uint64
    AssetID        string
    Amount         int64
    JournalID      uint64
    SourceType     wal.JournalSourceType
    SourceID       uint64
    SourceOrdinal  uint32
    RequestID      string
    EventSequence  uint64
}
```

`StateStore` 扩展：

```go
type StateStore struct {
    Accounts       map[uint64]Account
    Assets         map[string]Asset
    Balances       map[BalanceKey]Balance
    SystemBalances map[SystemBalanceKey]SystemBalance
    Journals       map[uint64]Journal
    JournalSources map[JournalSourceKey]uint64
    Credits        map[uint64]Credit
    Control        SystemControl
}

type SystemBalanceKey struct {
    AccountID         uint64
    AssetID           string
    LedgerAccountCode wal.LedgerAccountCode
}

type SystemBalance struct {
    DebitTotal  int64
    CreditTotal int64
}
```

`BalanceKey` 与 `Balance` 保持 3.2 定义：`Available`/`Reserved` 是用户账户投影。

### 4.2 唯一键与引用

- Journal 主键：`JournalID` 唯一；
- Journal 来源唯一键：`(SourceType, SourceID, SourceOrdinal)`，由 `JournalSources` 索引到 JournalID；
- Credit 主键：`CreditID` 唯一；
- 每个 Credit 的 `JournalID` 必须指向同 Batch 内 Journal；
- Journal 的 `Credit` 反向引用通过 `SimulatedCreditApplied.JournalID` 与来源键闭合；
- Credit 不进入 Reservation/ReservationEntry。

### 4.3 余额投影规则

| Posting 对象 | 科目 | 账户类型 | 投影 |
|---|---|---|---|
| 用户 | `USER_AVAILABLE` | USER | Credit 增加 Available，Debit 减少 Available |
| 用户 | `USER_RESERVED` | USER | Credit 增加 Reserved，Debit 减少 Reserved |
| 系统 | `EXCHANGE_CUSTODY` | SYSTEM | `DebitTotal`/`CreditTotal` 计数，正常余额方向为 DEBIT |
| 系统 | `EXTERNAL_CLEARING` | SYSTEM | `DebitTotal`/`CreditTotal` 计数，正常余额方向为 DEBIT |
| 系统 | `FEE_REVENUE` | SYSTEM | 第一版不开放，出现即拒绝 |

补充约束：

- `USER_AVAILABLE`/`USER_RESERVED` 仅允许 USER；系统科目仅允许 SYSTEM；
- 用户 `Available`/`Reserved` 不得为负；
- 系统科目 `DebitTotal`/`CreditTotal` 使用 checked addition，溢出拒绝；
- 3.3 已开放系统科目（`EXTERNAL_CLEARING`、`EXCHANGE_CUSTODY`）的正常余额（DEBIT 减 CREDIT）不得为负；
- 每个 Journal 仅一个 Asset，所有 Posting 的 `AssetID` 必须等于 Journal.AssetID；
- 同一 Journal 的 Debit 合计必须等于 Credit 合计，合计过程必须检查溢出；
- `Amount` 必须大于 0。

## 5. ApplyBatch 规范

### 5.1 Batch 形态

`ApplyBatch(current, batch, expected)` 保持纯函数语义，并按 `CommandType` 分派：

- 3.2 的 6 个管理命令：仍要求恰好 1 个事件，行为与既有测试保持不变；
- `SIMULATED_CREDIT`：必须恰好包含 1 个 `SimulatedCreditApplied` 和 1 个 `JournalPosted`，两者都使用 `SIMULATED_CREDIT` 来源；
- 事件数组按 `EventSequence` 严格递增且连续；
- `IdempotencyResult.EventSequenceStart`/`EventSequenceEnd` 必须等于首/末事件序号；
- 事件间允许前向引用（`SimulatedCreditApplied` 与 `JournalPosted` 可按任意顺序出现），但 Batch 结束时必须全部闭合；
- Scope 约束：`SimulatedCreditApplied` 为 `GLOBAL` 且 `market=""`；`JournalPosted` 为 `SIMULATED_CREDIT` 时必须 `GLOBAL`、`market=""`、`reservationId=0`。

### 5.2 模拟入账必需闭合

一个 `SIMULATED_CREDIT` Batch 必须满足：

- Credit 的 `CreditID`、`JournalID` 未在 current 中存在；
- Journal 的 `JournalID` 与来源键 `(SIMULATED_CREDIT, sourceId, 1)` 未在 current 与同 Batch 中重复；
- Credit 的 `AccountID` 是已存在 USER 账户且 `ACTIVE`；
- Credit 的 `AssetID` 已存在且 `ACTIVE`；
- `Batch.RequestID` 必须非空且等于 `SimulatedCreditApplied.RequestID`；
- `SystemControl.FundsModeEnabled` 必须为 `true`（允许 `FundsTradingEnabled` 为 true 或 false，但未开启 FundsMode 时拒绝模拟入账）；
- Credit 的 `Amount > 0`，且 `JournalPosted` 中恰好有两条 Posting：
  - 一条 `SYSTEM EXTERNAL_CLEARING` 的 `DEBIT`，金额等于 Credit.Amount；
  - 一条 `USER USER_AVAILABLE` 的 `CREDIT`，账户等于 Credit.AccountID，金额等于 Credit.Amount；
- 系统账户必须已存在、类型为 SYSTEM、状态 ACTIVE、AccountID 非零；
- Journal.AssetID 与 Credit.AssetID 及两条 Posting 的 AssetID 相同；
- Journal.ReservationID 必须为 0；
- Credit 与 Journal 通过 `JournalID`、`SourceType`、`SourceID`、`SourceOrdinal` 双向匹配；
- 不得创建 Reservation/ReservationEntry 或任何订单/结算事实。

任何不平衡、模板不匹配、跨资产、错账户类型、错科目、零/负金额、重复来源、Journal/Credit 缺失或相互不匹配均拒绝。

### 5.3 AccountVersionChanges

- `SIMULATED_CREDIT` 的影响账户集合为 Posting 涉及的全部账户（系统清算账户 + 用户账户）；
- `AccountVersionChanges` 必须与受影响账户集合精确相等、按 `accountId` 严格升序无重复；
- 每个受影响账户 `ExpectedSequence == current.Sequence`，`NewSequence == ExpectedSequence + 1`，溢出拒绝；
- 3.2 管理事件沿用既有规则：`AccountCreated` 不在变更表，`AccountStatusChanged` 恰好包含该账户。

### 5.4 失败原子性

- 事件应用、引用闭合、余额投影、`AccountVersionChanges` 或不变量检查任一失败，均丢弃 Candidate；
- 失败不得修改 current，也不得留下部分 Journal/Credit/Balance 状态；
- 成功后返回的新 Candidate 必须内部一致，且同一 Batch 只能应用一次。

## 6. 不变量与 Clone

### 6.1 不变量

在 3.2 不变量基础上增加：

- `Journals`、`JournalSources`、`Credits`、`SystemBalances` 非 nil；
- `Journal` map key 等于 `Journal.JournalID`；`Credit` map key 等于 `Credit.CreditID`；
- `Journal.Postings` 非空、所有 Posting 同 Asset、Debit 合计等于 Credit 合计、Amount > 0；
- `JournalSources` 的 key 与 Journal 来源字段一致，value 指向存在且来源一致的 Journal；
- 每个 Credit 指向存在 Journal，且来源字段与 Journal 一致；
- 所有 Journal 的 `ReservationID` 在 3.3 必须为 0，来源类型必须为 `SIMULATED_CREDIT`；
- `Balances` 与 `SystemBalances` 必须与 `Journals` 中全部 Posting 的独立重算结果一致；
- 用户余额不得为负；系统余额 totals 不得为负，已开放系统科目正常余额不得为负；
- 所有 AccountVersion 与账户/资产引用必须有效。

### 6.2 Clone

- 深拷贝 `Journals` 的 `Postings` slice 与 map，避免与原 StateStore 共享底层数组；
- 深拷贝 `JournalSources`、`Credits`、`Balances`、`SystemBalances`；
- Apply 失败不得污染 current；Candidate 发布后不可变。

## 7. 测试与验收

### 7.1 基线命令（实施完成后必须真实执行）

```bash
go test ./...
go test -count=1 ./...
go test -race ./...
go test -race -count=1 ./...
go vet ./...
git diff --check
```

### 7.2 专项断言

- 合法模拟入账 Batch：Credit+Journal 写入、ReservationID=0、用户 Available 增加、系统 EXTERNAL_CLEARING 的 DebitTotal 增加；
- FundsMode 未开启时模拟入账拒绝；`SimulatedCreditApplied.RequestID` 与 `Batch.RequestID` 不一致拒绝；
- Credit 与 Journal 两种事件顺序均能闭合，且结果一致；
- 重复 CreditID、重复 JournalID、重复来源键、缺失 Credit/Journal、相互不匹配均拒绝；
- Posting 模板错误：方向互换、科目错误、账户类型错误、账户/资产不存在、账户冻结、资产停用、金额不等、跨资产、多条/少于两条 Posting、零/负金额、借贷不平衡均拒绝；
- FEE_REVENUE 或非 SIMULATED_CREDIT 来源 Journal 在 3.3 拒绝；
- 溢出与负余额拒绝；
- AccountVersionChanges 缺失、多余、乱序、重复、Expected/New 序列错误拒绝；
- 多事件 EventSequence 不连续、幂等事件范围不匹配、Scope/Market/ReservationID 违规拒绝；
- 独立 Ledger Reference 从全部 Journal/Posting 重建用户与系统余额，并逐项比较 Live Balances；
- 失败原子性：失败后 current 深层状态及引用不变；
- 3.2 管理事件测试与既有 `wal`/`domain`/`engine` 回归测试不降级。

### 7.3 FZ 边界

- 3.3 可覆盖 FZ-06 的 Credit+Journal、Journal.ReservationID=0、无 Reservation/Entry 生成与伪造来源拒绝中适用于 3.3 的部分；
- FZ-11 的 Journal 来源唯一键在 3.3 覆盖，ReservationEntry 来源键留 3.4；
- FZ-08 的 Posting 零金额/负金额与平衡校验在 3.3 覆盖，其他账务零值语义按后续阶段验收；
- 完整 FZ-01～FZ-11 矩阵仍不因 3.3 标为全量 PASS，后续 Reservation/Settlement/Order 阶段继续验收。

## 8. 文件清单（实施时）

| 文件 | 3.3 允许动作 |
|---|---|
| `ledger/journal.go` | Journal、Posting、Credit、来源键、余额类型与校验辅助 |
| `ledger/state.go` | 扩展 StateStore 字段、Clone、不变量与 Journal 来源索引 |
| `ledger/apply.go` | 扩展 ApplyBatch 处理模拟入账 Batch、余额投影与引用闭合 |
| `ledger/journal_test.go` | Journal/Posting/Credit、来源唯一键、独立 Ledger Reference 测试 |
| `ledger/state_test.go` | 扩展 Clone/不变量/余额投影测试 |
| `ledger/apply_test.go` | 扩展模拟入账 Apply、拒绝用例与失败原子性测试 |

## 9. 风险与控制

| 风险 | 控制 |
|---|---|
| 信任 Planner 任意 Posting | 按 SIMULATED_CREDIT 模板独立复核完整两条 Posting |
| 提前实现 Reservation/Order 账务 | 3.3 只接受 SIMULATED_CREDIT 来源 Journal，其他来源明确拒绝 |
| 余额与 Journal 漂移 | 不变量从全部 Journal/Posting 独立重算并比较 |
| 余额更新溢出或负值 | checked arithmetic；用户/系统余额非负校验 |
| 失败留下部分账务 | 全程在 Candidate 上执行；失败丢弃 Candidate，current 不变 |
| 设计未冻结即实现 | 本文件先确认；实施、验收、Commit/Push/合并均需用户明确授权 |

## 10. 结论

本文件定义 Stage 3.3 的首版范围：在 `ledger` 包中实现 Journal/Posting/Credit、Journal 来源唯一键、模拟入账 Batch 和用户/系统余额投影，并提供独立 Ledger Reference 测试。Reservation/Entry、其他来源 Journal、Funded Order、Settlement、Snapshot 与在线切换留到后续阶段。实际实现与测试状态见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`。最终验收权归用户。
