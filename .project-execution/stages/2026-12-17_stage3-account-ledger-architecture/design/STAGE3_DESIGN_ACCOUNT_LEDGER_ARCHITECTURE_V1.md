# Stage 3：Account & Ledger 总体架构

> 文档类型：Stage 3 现行设计契约。
> 现行口径：**单一 schema、无版本概念、无旧数据兼容、无数据迁移**。
> 状态说明：本文描述的是设计目标态；实际代码与测试完成状态见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`。

## 1. 目标与边界

在 Stage 2 Single Writer、Event Sourcing、WAL、Snapshot、Replay 和幂等基础上，增加内部托管账务域，使账户、资产、余额、Reservation、Journal、订单和成交结算在同一个 `EventBatch` 中原子提交。

第一版不实现：真实链上充值/提现执行、手续费、冲正、部分撤单、账户 CLOSED、多 Reservation/Order、分布式撮合或多节点共识。

## 2. 核心原则

1. Engine 是交易状态唯一写入者；HTTP Handler 不得直接修改 StateStore、Orderbook、Balance、Journal 或 Reservation。
2. 所有状态变更经 Engine 命令队列；查询读取不可变快照。
3. `EventBatch` 是 WAL 持久化和 Apply 的唯一原子单位。
4. 提交顺序：构造 Batch → 观察 `WALSequence` → Candidate Apply/完整校验 → WAL 原子追加/fsync → 核对实际序号 → 原子发布同一 Candidate → 返回。
5. WAL 是已提交状态变化事实；Journal/Posting 是不可变账务事实；Balance、Orderbook、Reservation 是派生投影。
6. Replay 只应用历史事件，不重新撮合、不重新规划、不重算命令结果。
7. 价格、数量、金额使用定点整数；禁止 float64 主路径、静默舍入和截断。
8. 持久化或提交结果不确定时 fail-stop。

## 3. 状态域和权威关系

Trading（Order/OrderBook/Trade）由订单成交事件驱动；Account 由账户事件驱动；Asset 由资产事件驱动；Ledger 的 Journal/Posting 是不可变事实；Balance 是 Journal/Posting 派生投影；Reservation 是订单资金占用状态；ReservationEntry 是追加式资金占用审计；Idempotency 保存复合身份和原始结果；System Control 保存资金 flags 与游标。

用户 Available/Reserved 分别来自 `USER_AVAILABLE`/`USER_RESERVED` 科目。用户负债子账 Credit 增加余额、Debit 减少余额。系统科目按各自正常余额方向独立投影，不套用用户余额公式。必须满足：

- `Balance.Reserved(account,asset)` = 该账户资产所有 `Reservation.RemainingAmount` 之和；
- `Total = Available + Reserved`；用户余额非负；
- 每个 Journal 每种 Asset 独立平衡；
- Reservation 不能替代 Journal，Journal 不能替代 Reservation。

## 4. Account、Asset、Posting

Account：`AccountID uint64` 非零唯一；`Type=USER|SYSTEM`；`Status=ACTIVE|FROZEN`；Sequence；CreatedEventSequence。创建 Sequence=1；第一版不开放 CLOSED。FROZEN 禁止新订单、新模拟入账和主动资金操作；已有订单仍可成交或撤单释放。

Asset：`AssetID`、Scale、Status、CreatedEventSequence。Scale 创建后不可修改；被 Journal、Balance 或 Market 引用后不得删除。停用资产禁止新资金操作和新订单，但历史事实保留。

Posting：`AccountID`、`LedgerAccountCode`、`AssetID`、`Direction`、`Amount`。AccountType 从 Account 主数据读取；第一版不引入 `LedgerAccountID`。`USER_AVAILABLE`/`USER_RESERVED` 仅 USER；`EXCHANGE_CUSTODY`/`EXTERNAL_CLEARING`/`FEE_REVENUE` 仅 SYSTEM；SYSTEM AccountID 必须明确非零。每个 Journal 仅一个 Asset，`Posting.AssetID` 必须相同，`Amount>0`，Debit=Credit。`FEE_REVENUE` 第一版不开放。

## 5. 账务方向与模板

普通内部成交是用户账户之间的资产转移，**不经过 EXCHANGE_CUSTODY**。EXCHANGE_CUSTODY 仅用于系统真实托管资产的独立资金业务。

| 业务 | Debit | Credit |
|---|---|---|
| 模拟入账 | SYSTEM EXTERNAL_CLEARING | USER USER_AVAILABLE |
| 订单冻结 | USER USER_AVAILABLE | USER USER_RESERVED |
| 买方支付 Quote | BUYER USER_RESERVED | SELLER USER_AVAILABLE |
| 买方价格改善释放 | BUYER USER_RESERVED | BUYER USER_AVAILABLE |
| 卖方交付 Base | SELLER USER_RESERVED | BUYER USER_AVAILABLE |
| 撤单释放 | USER USER_RESERVED | USER USER_AVAILABLE |

每笔 Funded Trade 有 Quote/Base 两个分别平衡的 Journal。Apply 必须从 Trade/Order/Reservation 独立复算 Posting，不能接受任意平衡分录。

## 6. Reservation

Reservation 字段：ReservationID、AccountID、OrderID、AssetID、InitialAmount、RemainingAmount、ConsumedAmount、ReleasedAmount、Version、Status。守恒：`Initial = Remaining + Consumed + Released`。每个 Funded Order 恰好一个 Reservation。

ReservationEntry 字段：ReservationID、EventSequence、CommandSequence、SourceType、SourceID、SourceOrdinal、MutationType、Reason、Amount、RemainingBefore/After、JournalID。只追加不修改删除。`SourceType`：`ORDER_FUNDING`、`TRADE_SETTLEMENT`、`ORDER_CANCELLATION`（`SIMULATED_CREDIT` 仅是 Journal/Credit 来源，不是 ReservationEntry 来源）；`PRICE_IMPROVEMENT` 是 Reason/MutationType。

唯一键：

- Entry 主键：`(ReservationID, EventSequence)`；
- Entry 来源键：`(ReservationID, SourceType, SourceID, SourceOrdinal)`；
- Journal 来源键：`(JournalSourceType, SourceID, SourceOrdinal)`。

每条 Entry 必须引用一个 Journal；Journal 最多关联一个 Reservation；一个 Journal 可对应同一 Reservation 多条 Entry。CREATED：`Before=0`、`After=Amount`、`Version=1`；后续金额变化 Entry 使 Version+1；Entry 链连续且末值等于 `Reservation.RemainingAmount`。

## 7. 数值精度与资金预算

JSON 边界使用 UseNumber/原始十进制文本；精度、tick/lot、正数和溢出非法必须拒绝。

`QuoteAmount = floor(PriceTicks * QtyUnits * QuoteScale / (PriceScale * QtyScale))`，中间使用 `math/big` 或 checked arithmetic。

限价买冻结原始限价/数量预算：

- `F(P,Q) = floor(P*Q*QuoteScale/(PriceScale*QtyScale))`；
- `BudgetDelta = F(limit,Q_after) - F(limit,Q_before)`；
- `TradeQuote = F(tradePrice,tradeQty)`；
- `ReservedConsumed = TradeQuote`；
- `ReservedReleased = BudgetDelta - TradeQuote`。

成交价不高于限价时 `Released>=0`；完全成交预算等于初始冻结，Reservation 归零。每笔 `TradeQuote>0`。Limit Buy 冻结 Quote；Limit Sell/Market Sell 冻结 Base。Market Buy 先完成完整 MatchPlan，再冻结逐笔 Quote 总和；流动性不足拒绝且不冻结。第一版市价单 all-or-nothing；禁止同账户自成交，Planner/Apply 双重检查。

## 8. Funded Order

所有订单均为 Funded 订单：

- 正常订单必须有 `AccountID>=1`、`ReservationID>=1`；
- `OrderRejected` 分配 OrderID 并持久化结果，但 `ReservationID=0`，无资金事实；
- 禁止从零值推断订单来源或资金事实；
- FundsModeEnabled/FundsTradingEnabled 单向 `false,false → true,false → true,true`；Trading 必须蕴含 Mode。

## 9. Account.Sequence 与幂等

AccountCreated 初始化 Sequence=1。每个成功 Batch 中，每个至少发生一次账户/资金领域变化的账户恰好 +1；同一账户多事件/资产/Trade 仍只加一次。`ApplyContext` 收集 AffectedAccounts；`AccountVersionChanges` 必须与实际集合完全相同、排序无重复，New=Expected+1。新账户同 Batch 初始化 1，不进入变更列表；第一版禁止同 Batch 创建账户后再普通资金操作。

幂等身份固定为 `(ClientID, Scope, Key)`。持久化 RequestHash、`ResultKind` 判别 Union 的完整结果、WAL/Event/Command 序号和时间策略。保留 OrderID、ExecutionStatus、OriginalResponseSummary、MatchesSummary 等字段；OriginalResponseSummary 是结构化摘要，不是 HTTP 原始响应字节。相同身份/Hash 返回持久化原结果且不写 WAL；Hash 不同冲突。命令级前置拒绝不持久化幂等记录；执行后 OrderRejected 持久化原结果。幂等数据永久保留，不做过期过滤或清理。

## 10. 订单数量不变量（按状态）

- NEW：`Original=Remaining`，`Filled=0`，`Canceled=0`；
- OPEN：`Original=Remaining+Filled`，`Canceled=0`；
- PARTIALLY_FILLED：`Original=Remaining+Filled`，`Remaining>0`；
- FILLED：`Original=Filled`，`Remaining=0`，`Canceled=0`；
- CANCELED：`Original=Filled+Canceled`，`Remaining=0`；
- REJECTED：`Remaining=Filled=Canceled=0`，不进 OrderBook，不得有 Reservation/Journal/资金事实。

Funded 订单的 Reservation 约束：活跃订单要求 Reservation ACTIVE 且 Remaining>0；FILLED/CANCELED 的 Remaining=0；REJECTED 无资金事实。

## 11. 全局不变量

Trade 汇总与 FilledSize 一致；Orderbook 与活跃订单一致、价格优先同价 FIFO；Journal 每资产 Debit=Credit；Balance 从 Journal/Posting 派生且非负；`Balance.Reserved = Reservation Remaining` 汇总；Reservation 守恒且 Entry 连续；每笔 Funded Trade 有完整 Settlement Group；所有 ID/Sequence/Version 各自独立；IdempotencyIndex 与原始结果一致。

## 12. 实施边界

设计批准不等于 Stage 3.1 实施授权。实施前完成源码差异核对、Schema 定稿和分阶段测试；源码与设计冲突时先提交差异报告，不得静默改变协议。Stage 3.1 不实现 Account/Asset/Ledger 业务 Apply，不切换在线 `commitBatch`。

## 13. 契约补充

ReservationEntry.SourceType 封闭为 `ORDER_FUNDING`、`TRADE_SETTLEMENT`、`ORDER_CANCELLATION`；`SIMULATED_CREDIT` 不属于 ReservationEntry.SourceType。模拟入账只产生 Credit 事实与 JournalPosted，Journal.ReservationID=0，不创建 Reservation 或 ReservationEntry。

ReservationCreated 唯一派生 CREATED Entry：`EventSequence=ReservationCreated.EventSequence`、`CommandSequence=Batch.CommandSequence`、`SourceType=ORDER_FUNDING`、`SourceID=OrderID`、`SourceOrdinal=1`、`MutationType=CREATED`、`Reason=ORDER_FUNDING`、`Amount=InitialAmount`、`RemainingBefore=0`、`RemainingAfter=InitialAmount`、`JournalID=FundingJournalID`、`Version=1`。不得另写重复 CREATED 事件。

Entry 来源唯一键为 `(ReservationID,SourceType,SourceID,SourceOrdinal)`，避免跨 Reservation 的相同业务来源互相冲突；Entry 主唯一键为 `(ReservationID,EventSequence)`。Journal 来源唯一键仍为 `(JournalSourceType,SourceID,SourceOrdinal)`，两个 SourceType enum 不可混用。

## 14. 设计结论

本架构文档与 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` 的规范性条款共同构成 Stage 3 单一 schema 目标态设计基线。核心决策：

- 内部 Trade 是用户子账间直接转移，不经过 EXCHANGE_CUSTODY；
- 模拟入账只有 Credit + Journal；Reservation 只表示订单资金占用；
- ReservationCreated 唯一派生 CREATED Entry；Funding Journal 和 Reservation 在同 Batch 闭合；
- Account.Sequence 由 Apply 根据实际受影响账户集合计算，每 Batch 每账户最多增加一次；新账户初始为 1；
- 幂等永久保留语义延续到 Stage 3；命令结果通过 ResultKind 判别 Union；
- 所有在线订单均为 Funded，订单事件显式携带并校验 AccountID/ReservationID；
- Candidate Apply → WAL expected 原子校验/Append/fsync → 发布同一 Candidate；结果不确定时 fail-stop。

该结论是设计协议层结论，不表示生产代码完成或测试通过。
