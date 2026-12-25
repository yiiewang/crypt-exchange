# STAGE3-2_DESIGN_IMPLEMENTATION_SPEC_V1.md — Stage 3.2 实施规格（Account / Asset / Balance）

> 文档类型：Stage 3.2 设计与实施规格（`MAINTAINER REVIEW (NOT INDEPENDENT)`）。
> 现行口径：**单一 schema、无版本概念、无旧数据兼容、无数据迁移**。
> 状态说明：首版实现已完成，待用户最终验收；实际实现与测试状态见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`；本文不构成 Commit、Push、合并或部署授权。
> 权威性：字段、类型、枚举、严格 Codec 以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` 为唯一规范来源；架构语义以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` 与 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` 为准。

## 1. 结论摘要

1. Stage 3.2 目标是建立独立的 Stage 3 资金状态包 `ledger`，实现 Account、Asset、SystemControl 状态及对应管理事件的确定性 Apply。
2. 新包只依赖 `wal` 中的 Stage 3 schema DTO；不执行 WAL 文件 I/O，不导入旧 `domain`，不修改 Stage 3.1 已闭合的严格 Codec/Core。
3. Balance 在 3.2 只建立空投影容器与不变量入口；Journal/Posting、SimulatedCredit 与 Journal → Balance 推导属于 Stage 3.3。
4. 3.2 不实现 Reservation、Funded Order、Settlement、Snapshot 资金状态、在线 `commitBatch` 切换或过渡例外移除。
5. 本阶段实施、验收、Commit、Push、合并与部署均需另行明确授权。

## 2. 权威来源与裁定原则

| 优先级 | 来源 | 用途 |
|---|---|---|
| 1 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` | 字段、类型、枚举、presence、零值、严格 Codec 的唯一规范来源 |
| 2 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` | Account/Asset/Balance、SystemControl 与 Apply 语义 |
| 3 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` | 测试口径与 FZ 验收边界 |
| 4 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md` | 状态记录与治理决策 |

裁定原则：

- 不得用零值补齐缺失事实；
- Apply 必须是确定性纯函数：不访问 WAL、文件、HTTP、时钟或随机数；
- Apply 不修改 current；失败时候选与 current 均不产生可见变更；
- 源码与设计冲突时先提交差异报告并暂停，不静默改变协议；
- 不得把 3.2 范围外的 FZ 子项标为 PASS。

## 3. 范围边界

### 3.1 允许范围（实施需另行授权）

- 新增 `ledger` 包；
- Account、Asset、SystemControl 状态模型与 `StateStore`；
- `StateStore.Clone`、状态不变量检查与失败原子性；
- `ApplyBatch` 处理以下管理事件：
  - `AccountCreated`
  - `AccountStatusChanged`
  - `AssetCreated`
  - `AssetStatusChanged`
  - `FundsModePrepared`
  - `FundsTradingActivated`
- 上述事件的 `AccountVersionChanges` 精确校验与 `Account.Sequence` 推进；
- Balance 空投影容器与只读不变量入口；
- 上述能力的专项测试和现有回归测试。

### 3.2 明确不在 Stage 3.2 范围

- 不实现 `JournalPosted`、`SimulatedCreditApplied`、Credit、Posting、Ledger Reference；
- 不实现 Journal → Balance 的实际投影、用户/系统科目余额计算；
- 不实现 `ReservationCreated`、`ReservationConsumed`、`ReservationReleased`、ReservationEntry；
- 不实现订单事件、Funded Order、Trade、SettlementGroup、TradeSettled；
- 不实现资金相关 Snapshot 状态与恢复；
- 不切换在线 `engine/execution.go` 的 `commitBatch`；
- 不修改或移除 Stage 3.1 的在线基线过渡例外（旧 `Append`/旧 Codec/`scanFile`）；
- 不修改 `engine/*`、`domain/*`、`wal/*`、`main.go`、`server.go`；
- 不修改 `README.md`、`CHANGELOG.md`；
- 不 Commit、Push、合并、部署或接入真实资金。

### 3.3 包边界与依赖方向

新建包：

```text
ledger/
```

依赖约束：

- `ledger` 可以导入 `github.com/cloakscn/crypto-exchange/wal`，仅使用其中的 Stage 3 schema DTO 与枚举；
- `ledger` 不得调用 `wal` 的 WAL 文件读写 API；
- `ledger` 在 Stage 3.2 不导入旧 `domain` 包，不依赖旧 `domain.EventBatch`/`domain.StateStore`；
- `engine`、`domain`、`wal` 在 Stage 3.2 不导入 `ledger`；
- 后续阶段由 `engine` 组合交易状态与资金状态；3.2 先保持 `ledger` 可独立测试。

## 4. 状态模型

### 4.1 StateStore

建议状态结构：

```go
type StateStore struct {
    Accounts map[uint64]Account
    Assets   map[string]Asset
    Balances map[BalanceKey]Balance
    Control  SystemControl
}
```

`NewStateStore()` 必须初始化全部 map，Account/Asset 初始为空，`Control` 为零值，`Balances` 为空。

### 4.2 Account

```go
type Account struct {
    AccountID            uint64
    Type                 wal.AccountType
    Status               wal.AccountStatus
    Sequence             uint64
    CreatedEventSequence uint64
}
```

约束：

- `AccountID >= 1` 且唯一；
- `Type` 为 `USER` 或 `SYSTEM`；
- `Status` 为 `ACTIVE` 或 `FROZEN`；
- 创建后 `Sequence = 1`，`CreatedEventSequence` 等于创建事件序号；
- 第一版不开放 `CLOSED`；
- 3.2 只维护状态与 Sequence；FROZEN 对订单、模拟入账和资金操作的限制由后续 Apply 阶段执行。

### 4.3 Asset

```go
type Asset struct {
    AssetID              string
    Scale                uint8
    Status               wal.AssetStatus
    CreatedEventSequence uint64
}
```

约束：

- `AssetID` 符合 schema 规范且唯一；
- `Scale` 在 `0..18`，创建后不可修改；
- `Status` 为 `ACTIVE` 或 `DISABLED`；
- `CreatedEventSequence` 等于创建事件序号；
- 3.2 只维护状态；停用资产对后续资金操作和订单的限制由后续 Apply 阶段执行。

### 4.4 SystemControl

```go
type SystemControl struct {
    ControlVersion      uint64
    FundsModeEnabled    bool
    FundsTradingEnabled bool
    ConfigHash          [32]byte
}
```

初始状态：

```text
ControlVersion = 0
FundsModeEnabled = false
FundsTradingEnabled = false
ConfigHash = [32]byte{}
```

状态必须满足：

- `FundsTradingEnabled` 蕴含 `FundsModeEnabled`；
- 单向迁移：`false,false → true,false → true,true`；
- `ControlVersion` 每次成功迁移恰好 `+1`；
- 不允许从 `true,false` 回退到 `false,false`，也不允许直接跳到 `true,true`。

### 4.5 Balance 边界

3.2 定义空投影容器与结构占位：

```go
type BalanceKey struct {
    AccountID uint64
    AssetID   string
}

type Balance struct {
    Available int64
    Reserved  int64
}
```

约束：

- 3.2 没有任何事件可以创建或修改 `Balances` 条目；
- Apply 后 `Balances` 必须保持为空或与 current 相同；
- 用户/系统科目的完整字段、Journal/Posting 推导和独立 Reference 校验在 Stage 3.3 结合 `JournalPosted`、`SimulatedCreditApplied` 实施；
- 不得在 3.2 通过管理事件预写余额或伪造资金事实。

## 5. ApplyBatch 规范

### 5.1 接口

```go
func ApplyBatch(current *StateStore, batch wal.EventBatch, expected uint64) (*StateStore, error)
```

语义：

- `current == nil` 返回明确错误；
- `expected` 必须 `>= 1` 且等于 `batch.WALSequence`；
- 成功返回新的 Candidate `StateStore`，不得修改 `current`；
- 失败返回错误，`current` 与候选均不产生可见状态变更；
- `ApplyBatch` 不做 Codec 字段解析；完整字段/枚举/整数宽度校验由 Stage 3.1 严格 Codec 负责。

### 5.2 通用步骤

1. 校验 `current`、`expected`、`batch.WALSequence`；
2. 校验 `batch.Events` 恰好包含 1 个事件；
3. 校验 `CommandType` 与事件类型匹配（见 §5.3）；
4. 校验 `IdempotencyResult.EventSequenceStart == EventSequenceEnd == event.EventSequence`；
5. Clone `current`；
6. 按事件类型应用状态变化并收集受影响账户；
7. 校验 `batch.AccountVersionChanges` 与实际受影响账户集合精确一致、按 `accountId` 升序无重复、`newSequence == expectedSequence + 1`；
8. 对需要推进 Sequence 的既有账户写入新 Sequence；
9. 校验 §6 不变量；
10. 返回 Candidate。

### 5.3 事件与命令规则

| CommandType | 允许事件 | 前置条件 | 状态变化 | AccountVersionChanges |
|---|---|---|---|---|
| `CREATE_ACCOUNT` | `AccountCreated` | AccountID 不存在；Status=ACTIVE | 新增 Account，`Sequence=1`，`CreatedEventSequence=eventSequence` | 必须为空数组 |
| `CHANGE_ACCOUNT_STATUS` | `AccountStatusChanged` | 账户存在；当前 Status 等于 expectedStatus；newStatus 与 expectedStatus 不同 | 更新 Status；账户 Sequence 按变更表 +1 | 必须恰好包含该账户一项 |
| `CREATE_ASSET` | `AssetCreated` | AssetID 不存在；Status=ACTIVE | 新增 Asset，`CreatedEventSequence=eventSequence` | 必须为空数组 |
| `CHANGE_ASSET_STATUS` | `AssetStatusChanged` | Asset 存在；当前 Status 等于 expectedStatus；newStatus 与 expectedStatus 不同 | 更新 Status；Scale 不变 | 必须为空数组 |
| `PREPARE_FUNDS_MODE` | `FundsModePrepared` | 当前 flags 为 `{false,false}`；`controlVersion == ControlVersion+1` | 更新 flags 为 `{true,false}`、ControlVersion、ConfigHash | 必须为空数组 |
| `ACTIVATE_FUNDS_TRADING` | `FundsTradingActivated` | 当前 flags 为 `{true,false}`；`controlVersion == ControlVersion+1` | 更新 flags 为 `{true,true}`、ControlVersion、ConfigHash | 必须为空数组 |

补充规则：

- `AccountCreated` 新账户不进入 `AccountVersionChanges`；
- 第一版禁止同 Batch 创建账户后再做其他资金操作；3.2 已由“单事件 Batch”排除；
- 3.2 不接受 `SimulatedCreditApplied`、`JournalPosted`、`Reservation*`、`TradeSettled` 或任何订单事件，必须返回明确的不支持错误；
- 同一 Batch 中出现多个事件、命令与事件不匹配、Scope/Market 不符合 schema 语义时拒绝；
- `AccountVersionChanges` 中出现不存在的账户、缺少受影响账户、包含未受影响账户、顺序错误、重复账户或序列不是 `current+1` 时拒绝。

## 6. 不变量与 Clone

### 6.1 不变量

`validateInvariants()` 至少验证：

- `Accounts`、`Assets`、`Balances` 非 nil；
- map key 与 AccountID/AssetID 一致；
- AccountID/AssetID 非零且有效；
- `Account.Sequence >= 1`，`Asset.Scale <= 18`；
- `Asset.CreatedEventSequence >= 1`，`Account.CreatedEventSequence >= 1`；
- `FundsTradingEnabled` 不得在 `FundsModeEnabled=false` 时为 true；
- `ControlVersion == 0` 时 flags 必须为 `{false,false}`；
- 3.2 中 `Balances` 不得出现新条目；
- 若未来出现 Balance 条目，不得存在负的 Available/Reserved（为 3.3 预留）。

### 6.2 Clone

- Clone 深拷贝 `Accounts`、`Assets`、`Balances` 与 `Control`；
- Clone 后对副本的修改不得影响原 StateStore；
- `ApplyBatch` 失败时不得污染 current；
- Candidate 发布后不再修改。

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

- AccountCreated：成功创建、重复 ID 拒绝、Sequence=1、CreatedEventSequence 正确、accountVersionChanges 为空；
- AccountStatusChanged：ACTIVE↔FROZEN 合法迁移、expectedStatus 不匹配拒绝、账户不存在拒绝、变更表缺失/多余/乱序/重复/序列错误拒绝；
- AssetCreated：成功创建、重复 ID 拒绝、Scale/AssetID 边界、CreatedEventSequence 正确；
- AssetStatusChanged：ACTIVE↔DISABLED 合法迁移、expectedStatus 不匹配拒绝、Scale 不变、变更表为空；
- FundsModePrepared / FundsTradingActivated：单向 flags、controlVersion 递增、越级/回退/重复拒绝、ConfigHash 保存；
- 不支持事件（Journal/SimulatedCredit/Reservation/Order/TradeSettled）明确拒绝；
- 多事件 Batch、命令和事件不匹配、WAL expected 不匹配、事件序号与幂等序号不一致拒绝；
- Clone 深拷贝、失败原子性、current 不被修改；
- Balance 容器保持为空，不产生伪造余额；
- 现有 `domain`、`wal`、`engine` 回归测试不降级。

### 7.3 不在 3.2 验收

- Journal/Posting 平衡、Credit、SimulatedCreditApplied；
- Journal → Balance 投影、独立 Ledger Reference；
- Reservation、TradeSettlement、Funded Order、Cancel；
- Snapshot 资金状态、WAL/Engine 在线提交切换；
- 完整 FZ-01～FZ-11 矩阵（仍保持完整 Stage 3 口径，不因 3.2 标记为全量 PASS）。

## 8. 文件清单（实施时）

| 文件 | 3.2 允许动作 |
|---|---|
| `ledger/state.go` | StateStore、Account、Asset、Balance、SystemControl、Clone、不变量 |
| `ledger/apply.go` | `ApplyBatch` 与管理事件 Apply |
| `ledger/state_test.go` | 状态、Clone、不变量测试 |
| `ledger/apply_test.go` | 事件 Apply、拒绝用例、AccountVersionChanges 测试 |
| `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`、`AGENTS.md` | 同步 3.2 实施状态（实施后） |

## 9. 风险与控制

| 风险 | 控制 |
|---|---|
| 3.2 提前写 Balance 伪造资金事实 | Balance 只留空容器；Journal 投影留 3.3 |
| 新包反向依赖旧 domain 造成耦合/循环 | 3.2 禁止 `ledger` 导入 `domain`；只复用 `wal` schema DTO |
| 提前实现订单/Reservation 语义 | 明确拒绝范围外事件与命令 |
| AccountVersionChanges 与实际变更不一致 | 从事件推导实际受影响账户，再精确比对 |
| 设计未冻结即进入实现 | 本文件先确认；实施、验收、Commit/Push/合并均需用户明确授权 |

## 10. 结论

本文件定义 Stage 3.2 的首版范围：在独立 `ledger` 包中实现 Account、Asset、SystemControl 状态和对应管理事件 Apply；Balance 只建立空投影容器，Journal/Posting 与余额派生留到 Stage 3.3。首版实现状态与测试证据见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`；本文不授予 Commit、Push、合并或部署权限。最终验收权归用户。
