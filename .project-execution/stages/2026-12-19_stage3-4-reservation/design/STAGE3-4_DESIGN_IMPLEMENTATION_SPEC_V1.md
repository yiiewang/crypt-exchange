# STAGE3-4_DESIGN_IMPLEMENTATION_SPEC_V1.md — Stage 3.4 实施规格（Reservation）

> 文档类型：Stage 3.4 设计与实施规格（`MAINTAINER REVIEW (NOT INDEPENDENT)`）。
> 现行口径：**单一 schema、无版本概念、无旧数据兼容、无数据迁移**。
> 状态说明：首版实现已完成，2026-12-19 经用户最终验收通过并闭合；实际实现与测试状态见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`；本文不构成后续 Commit、Push、合并或部署授权。
> 权威性：字段、类型、枚举、严格 Codec 以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` 为唯一规范来源；架构语义以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` 与 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` 为准。

## 1. 结论摘要

1. Stage 3.4 在 `ledger` 包上增加 Reservation 与 ReservationEntry 状态，实现 `ReservationCreated`、`ReservationConsumed`、`ReservationReleased` 的确定性 Apply。
2. `ReservationCreated` 唯一派生 CREATED Entry，且必须与同 Batch 的 `ORDER_FUNDING` Journal 双向闭合。
3. `ReservationConsumed`/`ReservationReleased` 追加 Entry、推进 Reservation Version/Remaining/Consumed/Released，并校验 Journal 引用与来源唯一键。
4. 3.4 不实现订单、撮合、Trade、SettlementGroup 或完整 TradeSettlement Posting 模板；这些留给 Stage 3.5。
5. 3.4 使用现有命令的**最小 Reservation 事件子集**作为批次载体，保持 `ApplyBatch` 单一入口；3.5 扩展为完整 Order/Trade Batch。
6. 本阶段实施、验收、Commit、Push、合并与部署均需另行明确授权。

## 2. 权威来源与裁定原则

| 优先级 | 来源 | 用途 |
|---|---|---|
| 1 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` | 字段、类型、枚举、零值、严格 Codec 的唯一规范来源 |
| 2 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` | Reservation/Entry、Journal 关联、余额约束与 Apply 语义 |
| 3 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` | 测试口径与 FZ 验收边界 |
| 4 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md` | 状态记录与治理决策 |

裁定原则：

- Apply 必须是确定性纯函数，不访问 WAL、文件、HTTP、时钟或随机数；
- Apply 不修改 current；失败时候选与 current 均不产生可见变更；
- 不得信任 Planner 的 Posting/金额；Funding/撤单模板由 Apply 独立复核；
- 不得把 3.4 范围外的 FZ 子项标为 PASS。

## 3. 范围边界

### 3.1 允许范围（实施需另行授权）

- 扩展 `ledger` 包：
  - `Reservation`、`ReservationEntry`、Entry 主键与来源键；
  - `Reservations`、`ReservationEntries`、`ReservationEntrySources` 状态；
  - Reservation 守恒、Entry 链、Journal 关联与 `Balance.Reserved` 汇总不变量；
- 扩展 `ApplyBatch` 支持 Reservation 最小事件子集：
  - Funding：`ORDER_FUNDING` Journal + `ReservationCreated`；
  - Trade 侧消耗/释放：`TRADE_SETTLEMENT` Journal + `ReservationConsumed` 或 `ReservationReleased`；
  - 撤单释放：`ORDER_CANCELLATION` Journal + `ReservationReleased`；
- 校验 Funding/撤单模板、Reservation 状态与 Version/Remaining 链、来源唯一键与 `AccountVersionChanges`；
- 独立 Reservation Reference 测试与现有 3.2/3.3 回归测试。

### 3.2 明确不在 Stage 3.4 范围

- 不实现 `TradeSettled`、`TradeExecuted`、订单事件、Order/OrderBook/Trade 状态；
- 不实现 SettlementGroup 闭合与完整 Trade Settlement 金额/Posting 复算；
- 不实现订单生命周期状态机、撮合或 Cancel 业务规划；
- 不实现 Snapshot 资金状态；
- 不切换在线 `engine/execution.go` 的 `commitBatch`，不移除 Stage 3.1 过渡例外；
- 不修改 `domain/*`、`engine/*`、`wal/*`、`main.go`、`server.go`；
- 不修改 `README.md`、`CHANGELOG.md`；
- 不 Commit、Push、合并、部署或接入真实资金。

### 3.3 Reservation 事件载体（3.4 过渡规则）

Stage 3 没有独立的 Reservation CommandType。为保持 `ApplyBatch` 单一入口，3.4 允许以下现有命令携带**仅 Reservation 相关的最小事件子集**（订单/成交事件缺省，3.5 再扩展）：

| CommandType | 3.4 允许的事件集合 | 说明 |
|---|---|---|
| `PLACE_LIMIT` / `PLACE_MARKET` | `ORDER_FUNDING` Journal + `ReservationCreated` | 资金冻结批次；不要求订单事件 |
| `PLACE_LIMIT` / `PLACE_MARKET` | `TRADE_SETTLEMENT` Journal + `ReservationConsumed` 或 `ReservationReleased` | 单个 mutation 批次；完整 Settlement Group 留 3.5 |
| `CANCEL` | `ORDER_CANCELLATION` Journal + `ReservationReleased` | 撤单释放批次；不要求 OrderCanceled |
| `SIMULATED_CREDIT` | 同 Stage 3.3 规则 | 不创建 Reservation/Entry |

约束：

- 事件数组按 `EventSequence` 严格递增且连续；`IdempotencyResult` 范围匹配首/末事件；
- Reservation 相关事件与对应 Journal 事件都必须是 `MARKET`、非空 `market`，且同 Batch 的 `market` 一致；
- 3.4 每个 Reservation 批次只允许 1 个 Journal + 1 个对应事件（`ReservationCreated` 或单个 mutation）；多 Entry 共享 Journal 与多笔成交由 3.5 扩展；
- 3.4 不接受 `Order*`/`Trade*`/`TradeSettled` 事件，遇到即明确拒绝；3.5 再扩展完整 Batch 形态。

## 4. 状态模型

### 4.1 新增类型

```go
type MutationType string

const (
    MutationCreated  MutationType = "CREATED"
    MutationConsumed MutationType = "CONSUMED"
    MutationReleased MutationType = "RELEASED"
)

type Reservation struct {
    ReservationID   uint64
    AccountID       uint64
    OrderID         uint64
    AssetID         string
    InitialAmount   int64
    RemainingAmount int64
    ConsumedAmount  int64
    ReleasedAmount  int64
    Version         uint64
    Status          wal.ReservationStatus
}

type ReservationEntryKey struct {
    ReservationID uint64
    EventSequence uint64
}

type ReservationEntrySourceKey struct {
    ReservationID uint64
    SourceType    wal.ReservationSourceType
    SourceID      uint64
    SourceOrdinal uint32
}

type ReservationEntry struct {
    ReservationID   uint64
    EventSequence   uint64
    CommandSequence uint64
    SourceType      wal.ReservationSourceType
    SourceID        uint64
    SourceOrdinal   uint32
    MutationType    MutationType
    Reason          wal.ReservationReason
    Amount          int64
    RemainingBefore int64
    RemainingAfter  int64
    JournalID       uint64
}

type StateStore struct {
    // 既有字段保留
    Reservations            map[uint64]Reservation
    ReservationEntries      map[ReservationEntryKey]ReservationEntry
    ReservationEntrySources map[ReservationEntrySourceKey]ReservationEntryKey
}
```

### 4.2 Reservation 约束

- `ReservationID`、`AccountID`、`OrderID` 非零且唯一（`ReservationID` 唯一，每 Order 一个 Reservation）；
- 账户必须是已存在 USER 账户，Asset 必须存在；创建时账户与 Asset 均处于 ACTIVE；
- `InitialAmount > 0`，`Consumed/Released >= 0`，`Remaining >= 0`；
- 守恒：`Initial = Remaining + Consumed + Released`；
- `Status` 与 Remaining 一致：
  - `Remaining > 0` ⇒ `ACTIVE`
  - `Remaining == 0` ⇒ `CLOSED`
- 创建时 `Remaining=Initial`、`Consumed=0`、`Released=0`、`Version=1`、`Status=ACTIVE`；
- 每个成功 mutation（Consumed/Released）使 `Version + 1`；溢出拒绝；
- `CLOSED` 或 `Remaining==0` 的 Reservation 不得再 mutation。

### 4.3 Entry 约束

- Entry 只追加，不修改、不删除；
- 主键 `(ReservationID, EventSequence)` 唯一；
- 来源键 `(ReservationID, SourceType, SourceID, SourceOrdinal)` 唯一；
- `ReservationEntrySourceKey` 只允许 `wal.ReservationSourceType`：`ORDER_FUNDING`、`TRADE_SETTLEMENT`、`ORDER_CANCELLATION`；`SIMULATED_CREDIT` 不得出现；
- 每条 Entry 的 `JournalID` 必须指向同 Batch 或已存在的 Journal；
- Journal 与 Entry 关系：
  - Journal.ReservationID 必须等于 Entry.ReservationID；
  - Journal.AssetID 必须等于 Reservation.AssetID；
  - Journal.SourceType 必须等于 Entry.SourceType；
  - Journal.SourceID 必须等于 Entry.SourceID；
  - 一个 Journal 只能关联一个 Reservation；可被同一 Reservation 的多条 Entry 共享（3.4 单 mutation 批次只出现一条）；
- Entry 链：
  - 每个 Reservation 第一条 Entry 必须为 `MutationType=CREATED`，`RemainingBefore=0`，`RemainingAfter=Amount=InitialAmount`，`Version=1`；
  - 后续 Entry 的 `RemainingBefore` 必须等于上一条 Entry 的 `RemainingAfter`；
  - 每条 mutation Entry 使 Reservation.Version 递增，且 `RemainingAfter = RemainingBefore - Amount`；
  - 最后一条 Entry 的 `RemainingAfter` 必须等于 Reservation.RemainingAmount；
  - `CREATED` 只能由 `ReservationCreated` 派生一次，不得接受独立 CREATED Entry 事件。

## 5. ApplyBatch 规范

### 5.1 分派

`ApplyBatch(current, batch, expected)` 在现有 3.2/3.3 分支基础上分派：

- 管理命令：保持 3.2 行为；
- `SIMULATED_CREDIT`：保持 3.3 行为；
- `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL`：仅接受 §3.3 的最小 Reservation 批次集合（3.4）；
- 其他命令或事件组合拒绝。

### 5.2 ReservationCreated + ORDER_FUNDING Journal

Batch 必须闭合：

- `ReservationID` 未在 current 中存在；
- 账户存在、USER、ACTIVE；Asset 存在、ACTIVE；
- Funding Journal 在同 Batch 中存在，且：
  - `JournalID == ReservationCreated.fundingJournalId`；
  - `SourceType == ORDER_FUNDING`、`SourceID == OrderID`、`SourceOrdinal == 1`；
  - `ReservationID == ReservationID`、`AssetID == AssetID`；
  - 两条 Posting 精确匹配：
    - 该用户 `USER_AVAILABLE` `DEBIT` `initialAmount`；
    - 该用户 `USER_RESERVED` `CREDIT` `initialAmount`；
  - 不得出现 FEE_REVENUE、其他账户、其他资产或额外 Posting；
- `ReservationCreated` 字段满足 schema：`remainingAmount == initialAmount`、`consumedAmount=0`、`releasedAmount=0`、`version=1`、`status=ACTIVE`、`sourceOrdinal=1`；
- 派生唯一 CREATED Entry：
  - `EventSequence=ReservationCreated.EventSequence`
  - `CommandSequence=Batch.CommandSequence`
  - `SourceType=ORDER_FUNDING`
  - `SourceID=OrderID`
  - `SourceOrdinal=1`
  - `MutationType=CREATED`
  - `Reason=ORDER_FUNDING`
  - `Amount=InitialAmount`
  - `RemainingBefore=0`
  - `RemainingAfter=InitialAmount`
  - `JournalID=FundingJournalID`
- Journal 来源键 `(ORDER_FUNDING, OrderID, 1)` 必须唯一；
- 账户版本变更：受影响账户为 Funding Journal 的 Posting 账户（即 Reservation.AccountID），`AccountVersionChanges` 必须恰好包含该账户一项；
- 该 Batch 不创建 Credit；Funding Journal 无 Credit。

### 5.3 ReservationConsumed / ReservationReleased + Journal

Batch 必须闭合：

- Reservation 存在、`Status=ACTIVE`、`RemainingAmount>0`；
- `RemainingBefore == Reservation.RemainingAmount`；
- `Amount > 0`，`RemainingAfter == RemainingBefore - Amount >= 0`；
- `ReservationConsumed`：
  - `SourceType` 必须为 `TRADE_SETTLEMENT`，`Reason` 必须为 `TRADE_SETTLEMENT`；
  - `MutationType=CONSUMED`；
  - Reservation.ConsumedAmount += Amount（checked add），Remaining 减少；
- `ReservationReleased`：
  - `SourceType` 为 `TRADE_SETTLEMENT` 或 `ORDER_CANCELLATION`；
  - `SourceType=ORDER_CANCELLATION` 时 `Reason=ORDER_CANCELLATION`；
  - `SourceType=TRADE_SETTLEMENT` 时 `Reason=PRICE_IMPROVEMENT`；
  - `MutationType=RELEASED`；
  - Reservation.ReleasedAmount += Amount（checked add），Remaining 减少；
- `Version + 1`（溢出拒绝）；`RemainingAfter==0` ⇒ Status=CLOSED，否则 ACTIVE；
- Journal 必须在同 Batch 中存在，且：
  - `JournalID` 匹配；
  - `SourceType == payload.SourceType`、`SourceID == payload.SourceID`；
  - `ReservationID == ReservationID`、`AssetID == Reservation.AssetID`；
  - `ORDER_CANCELLATION` Journal 必须精确为两条 Posting：
    - 该用户 `USER_RESERVED` `DEBIT` `Amount`；
    - 该用户 `USER_AVAILABLE` `CREDIT` `Amount`；
  - `TRADE_SETTLEMENT` Journal 在 3.4 只校验通用 Ledger 字段、平衡与 Reservation 关联，并必须包含该用户 `USER_RESERVED` `DEBIT` `Amount`；完整 Trade 结算模板、对手方金额与共享 Journal 多 Entry 由 3.5 复核；
- Entry 主键与来源键插入前必须检查唯一；
- Entry 追加到 ReservationEntry 集合，链连续性满足；
- `AccountVersionChanges` 必须与 Journal Posting 涉及的全部账户精确一致；
- `JournalSources` 来源键唯一；
- 3.4 不修改 Credit；Consumed/Released 不创建 Credit。

### 5.4 失败原子性

- 引用闭合、模板、Entry 唯一键、守恒、余额或 `AccountVersionChanges` 任一失败，丢弃 Candidate；
- 失败不得修改 current 或留下部分 Reservation/Entry/Journal/Balance 状态。

## 6. 不变量与 Clone

### 6.1 不变量

在 3.3 基础上增加：

- `Reservations`、`ReservationEntries`、`ReservationEntrySources` 非 nil；
- Reservation map key 与 `ReservationID` 一致；Entry 主键/来源键与 Entry 字段一致；
- Reservation 守恒、Status/Remaining 一致、Version 有效；
- Entry 链从 CREATED 开始、Before/After 连续、末值等于 Reservation.RemainingAmount；
- 每条 Entry 的 Journal 存在且 ReservationID/AssetID/SourceType/SourceID 关联一致；
- Journal 来源键与 Journal 字段一致；非 SIMULATED_CREDIT Journal 的来源键不能被 Entry 以外的路径伪造；
- `Balance.Reserved(account,asset) == sum(Reservation.RemainingAmount)`；
- `Balance`、`SystemBalances` 继续由全部 Journal/Posting 重算一致；
- 所有 AccountVersion 与账户/资产/Reservation 引用有效；
- 3.3 的 Credit 仅允许关联 SIMULATED_CREDIT Journal；非模拟 Journal 不得有 Credit 反向关联（3.4 不创建 Credit）。

### 6.2 Clone

- 深拷贝 Reservation map 与 Entry map；
- Entry source index 深拷贝，不能与原件共享；
- 失败 Apply 不污染 current；Candidate 发布后不可变。

## 7. 测试与验收

### 7.1 基线命令

```bash
go test ./...
go test -count=1 ./...
go test -race ./...
go test -race -count=1 ./...
go vet ./...
git diff --check
```

### 7.2 专项断言

- ReservationCreated：合法 Funding Journal 闭合、CREATED Entry 字段完整、Balance Available 减少/Reserved 增加、AccountVersionChanges 正确；
- 重复 ReservationID、重复 JournalID、重复来源键、错误 fundingJournalId、错误冻结模板、FROZEN 账户、DISABLED 资产、非 USER 账户拒绝；
- ReservationConsumed：剩余减少/Consumed 增加/Version+1，RemainingAfter=0 时 CLOSED；错误 Before/After、金额超剩余、溢出、CLOSED 再变更拒绝；
- ReservationReleased：ORDER_CANCELLATION 精确模板与 Reason 校验；TRADE_SETTLEMENT + PRICE_IMPROVEMENT 通用校验；重复来源键/错误来源类型/错误 Reason 拒绝；
- Entry 主键与来源键唯一；跨 Reservation 相同 SourceType/SourceID/SourceOrdinal 不冲突；
- Entry 链连续性、 CREATED 唯一性、独立 CREATED 事件拒绝（无对应事件类型入口）；
- Journal/Reservation/Asset/SourceType/SourceID 关联不一致拒绝；
- Balance.Reserved 等于所有 Reservation Remaining 汇总；
- 独立 Reservation Reference 重建 Entry 链/守恒/余额汇总并逐项比较；
- 失败原子性：失败后 current 深层状态与引用不变；
- 3.2/3.3 现有测试与 `wal`/`domain`/`engine` 回归不降级。

### 7.3 FZ 边界

- 3.4 完整覆盖 FZ-07 的 ReservationCreated 唯一 CREATED 派生、字段完整、Funding Journal 双向闭合、重复/缺失/错绑拒绝；
- 3.4 覆盖 FZ-11 的 ReservationEntry 来源唯一键与 SourceType 分离；
- FZ-07 中与 TradeSettlement/Cancel 订单业务组合的部分、完整 Settlement Posting 复算与 FZ-10 Engine 接入留 Stage 3.5/后续阶段；
- 完整 FZ-01～FZ-11 矩阵仍不因 3.4 标为全量 PASS，后续 Stage 3.5/3.6 继续验收。

## 8. 文件清单（实施时）

| 文件 | 3.4 允许动作 |
|---|---|
| `ledger/reservation.go` | Reservation、ReservationEntry、主键/来源键、模板与链校验辅助 |
| `ledger/state.go` | 扩展 StateStore、Clone、不变量与余额/Reservation 汇总 |
| `ledger/journal.go` | 扩展 Journal 校验以支持 ORDER_FUNDING/TRADE_SETTLEMENT/ORDER_CANCELLATION 与无 Credit Journal |
| `ledger/apply.go` | 扩展 ApplyBatch 处理 Reservation 最小事件子集、Entry 派生与账户版本变更 |
| `ledger/reservation_test.go` | Reservation/Entry、Funding 闭合、Consumed/Released、独立 Reservation Reference 测试 |
| `ledger/journal_test.go` | 扩展非模拟 Journal/模板校验测试 |
| `ledger/state_test.go` | 扩展 Clone/不变量/Reserved 汇总测试 |
| `ledger/apply_test.go` | 扩展 Reservation Apply、拒绝用例与失败原子性测试 |

## 9. 风险与控制

| 风险 | 控制 |
|---|---|
| 3.4 提前实现订单/成交语义 | 只接受 Reservation 最小事件子集，订单/成交事件明确拒绝 |
| 任意平衡 Posting 伪造冻结/释放 | Funding 与 ORDER_CANCELLATION 精确模板复核；Trade 侧 3.5 补完整模板 |
| Entry 链或来源键漂移 | 从 Entry 与 Journal 独立重算 Reservation 守恒、Version 与余额汇总 |
| 余额 Reserved 与 Reservation 不一致 | 不变量强制 `Balance.Reserved == sum(RemainingAmount)` |
| 失败留下部分 Reservation/Entry | 全程 Candidate；失败丢弃，current 不变 |
| 设计未冻结即实现 | 本文件先确认；实施、验收、Commit/Push/合并均需用户明确授权 |

## 10. 结论

本文件定义 Stage 3.4 的首版范围：在 `ledger` 包中实现 Reservation/ReservationEntry、CREATED 唯一派生、Consumed/Released 状态机、来源唯一键与余额 Reserved 汇总；3.4 使用现有命令的最小事件载体，不实现订单、成交和完整 SettlementGroup。完整 Trade Settlement 模板与订单/成交集成留 Stage 3.5。实际实现与测试状态见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`。最终验收权归用户。
