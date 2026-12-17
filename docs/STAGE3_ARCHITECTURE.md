# Stage 3：Account & Ledger 总体架构

> 状态：设计基线候选（CONDITIONAL PASS）
> 基线：dev @ 508ab4eac3b0c723109b27c3b2a45711501ed142

## 1. 目标与非目标

在 Stage 2 Single Writer、Event Sourcing、WAL、Snapshot、Replay 和幂等基础上增加内部托管资金域，使下单冻结、成交结算、撤单释放与订单状态在同一个 EventBatch 原子提交。第一版不实现真实链上充值/提现执行、手续费、冲正、部分撤单、账户 CLOSED、分布式撮合或多节点共识。

## 2. 核心原则

1. Engine 是交易状态唯一写入者。HTTP Handler 不得直接修改 StateStore、Orderbook、Balance、Journal 或 Reservation。
2. EventBatch 是持久化和 Apply 的原子单位。
3. Stage 3 提交顺序：Candidate Apply 完整校验 → WAL Append/fsync → 发布同一个 Candidate。
4. WAL 是已提交状态变化的持久化事实来源；Journal/Posting 是不可变账务事实；Balance、Orderbook、Reservation 生命周期视图均由事件派生。
5. Recovery 只 Apply 历史事件，绝不重新撮合。
6. 价格、数量、金额使用定点整数；禁止 float64 主路径、静默舍入和截断。
7. 幂等结果进入 WAL 和 Snapshot，不依赖进程内缓存。
8. 持久化或状态不确定时 fail-stop。

## 3. 状态域与权威关系

| 状态域 | 内容 | 权威关系 |
|---|---|---|
| Trading | Order、Orderbook、Trade、OrderVersion | 订单/成交事件 |
| Account | Account、Status、AccountSequence | Account 事件 |
| Asset & Balance | Asset、Available、Reserved | Asset 事件、Journal 投影 |
| Ledger | Journal、Posting | 不可变账务事实 |
| Reservation | Reservation、ReservationEntry | Reservation 事件及追加式 Entry |
| Control / Idempotency | Schema、Funds flags、幂等索引、游标 | 控制事件和持久化结果 |

Balance 是 Journal/Posting 的派生投影，不是独立账务事实。Orderbook 是订单投影。Reservation 表示订单资金占用生命周期，不能替代 Journal。ReservationEntry 是不可变审计投影，不是账务事实。

## 4. 核心数据模型

### 4.1 Account

~~~go
type Account struct {
    AccountID uint64
    Type AccountType // USER / SYSTEM
    Status AccountStatus // ACTIVE / FROZEN
    Sequence uint64
    CreatedEventSequence uint64
}
~~~

AccountID 非零且唯一。Account.Sequence 是账户聚合版本，不是 EventSequence。AccountCreated 初始化 Sequence=1。第一版仅 ACTIVE/FROZEN，不开放 CLOSED。

FROZEN 禁止新订单、新模拟入账及新的主动资金操作；已有订单仍可按既定规则成交，允许撤单和释放资金。强制停止已有订单需独立批量撤单/释放流程。

### 4.2 Asset

Asset 包含 AssetID、Scale、Status、CreatedEventSequence。Scale 创建后不可修改；已被 Journal、Balance 或 Market 引用的 Asset 不得删除。停用资产禁止新资金操作和新订单，但不能抹除历史余额和账务。

### 4.3 Balance

~~~go
type Balance struct {
    AccountID uint64
    AssetID string
    Available int64
    Reserved int64
}
~~~

Available、Reserved 均非负，Total=Available+Reserved。用户余额仅由 USER_AVAILABLE / USER_RESERVED 科目派生；系统科目余额单独维护，不混入用户交易余额。

### 4.4 Journal / Posting

~~~go
type Posting struct {
    AccountID uint64
    LedgerAccountCode LedgerAccountCode
    AssetID string
    Direction PostingDirection
    Amount int64
}
~~~

Journal 不可变；未来若支持修正，必须使用冲正 Journal。Posting Amount 必须大于零。AccountType 从 Account 主数据取得，不在 Posting 重复存储。第一版不引入独立 LedgerAccountID。

科目权限：
- USER_AVAILABLE、USER_RESERVED 仅允许 USER Account；
- EXCHANGE_CUSTODY、EXTERNAL_CLEARING、FEE_REVENUE 仅允许 SYSTEM Account；
- SYSTEM AccountID 必须显式非零，禁止 0 表示全局系统账户；
- 第一版建议每个系统科目使用专用 SYSTEM Account；
- FEE_REVENUE 不开放业务调用，第一版不收手续费。

每个 Journal 按 Asset 独立平衡：Debit 总额等于 Credit 总额，禁止跨资产抵销。

### 4.5 Reservation

~~~go
type Reservation struct {
    ReservationID uint64
    AccountID uint64
    OrderID uint64
    AssetID string
    InitialAmount int64
    RemainingAmount int64
    ConsumedAmount int64
    ReleasedAmount int64
    Version uint64
    Status ReservationStatus
}
~~~

守恒：InitialAmount=RemainingAmount+ConsumedAmount+ReleasedAmount。金额非负。创建时 Version=1；CREATED Entry 不额外增加版本。之后每条实际金额变化的 CONSUMED/RELEASED Entry 使 Version 恰好 +1。终结 Reservation 不得再次消耗或释放。第一版每个 Funded Order 恰好一个 Reservation。

### 4.6 ReservationEntry

记录 ReservationID、EventSequence、CommandSequence、SourceType、SourceID、SourceOrdinal、MutationType、Reason、Amount、RemainingBefore、RemainingAfter、JournalID。只允许 Apply 追加，禁止更新删除；第一版不设置 TTL。

ReservationEntry SourceType 与 Journal SourceType 是不同 enum/命名空间。ReservationEntry SourceType 第一版：SIMULATED_CREDIT、ORDER_FUNDING、TRADE_SETTLEMENT、ORDER_CANCELLATION。价格改善属于 MutationType/Reason，不创建独立 SourceType。业务来源唯一键为 (SourceType, SourceID, SourceOrdinal)。

## 5. 账务模板

方向约定：DEBIT=1，CREDIT=2。用户 Available/Reserved 是用户负债子账，正常方向为 Credit；系统托管资产通常为 Debit；收入科目通常为 Credit。

| 业务 | Debit | Credit |
|---|---|---|
| 模拟入账 | SYSTEM EXTERNAL_CLEARING | USER USER_AVAILABLE |
| 冻结 | USER USER_AVAILABLE | USER USER_RESERVED |
| 买方支付 Quote | USER USER_RESERVED | SYSTEM EXCHANGE_CUSTODY |
| 卖方交付 Base | SYSTEM EXCHANGE_CUSTODY | USER USER_RESERVED |
| 撤单释放 | USER USER_RESERVED | USER USER_AVAILABLE |

业务模板必须由事件 Schema 固化并由 Apply 独立验证，不能只接受 Planner 提供的任意平衡 Posting。

## 6. 订单资金和金额计算

Market 必须绑定 BaseAsset、QuoteAsset，绑定不可变。配置哈希覆盖 Market、PriceScale、QtyScale、TickSize、LotSize、BaseAsset、QuoteAsset 及 Asset Scale。

- 限价买：按原始限价和原始数量计算 Quote 预算并冻结。
- 限价卖：冻结 OriginalQtyUnits 个 Base。
- 市价卖：冻结原始 Base 数量。
- 市价买：先生成完整 MatchPlan，再冻结所有逐笔 Trade QuoteAmount 之和；流动性不足则拒绝且不冻结。
- 第一版市价单 all-or-nothing。
- 第一版禁止同 Account 自成交；Planner 与 Apply 双重检查。
- 手续费、真实链上提现、部分撤单不在第一版范围。

金额公式：

~~~text
QuoteAmount(P,Q) =
 floor(P * Q * QuoteScale / (PriceScale * QtyScale))
~~~

中间运算使用 math/big 或明确溢出检查。

限价买采用累计预算差分，避免逐笔 floor 残留：

~~~text
F(P,Q) = floor(P * Q * QuoteScale / (PriceScale * QtyScale))
BudgetDelta = F(limitPrice, qtyAfter) - F(limitPrice, qtyBefore)
TradeQuote = F(tradePrice, tradeQty)
ReservedConsumed = TradeQuote
ReservedReleased = BudgetDelta - TradeQuote
~~~

成交价不高于限价时 ReservedReleased 必须非负。完全成交累计预算等于初始冻结，Reservation 归零。每笔 TradeQuote 必须大于零；MarketSpec 启用校验最小合法价格×最小合法数量可产生至少一个 Quote 最小单位，并在 MatchPlan 和 Apply 二次校验。禁止通过舍入补足。

## 7. Legacy / Funded 隔离

Order 增加不可变 Origin：LEGACY / FUNDED。Legacy 历史订单不要求 Account、Reservation、TradeSettled 或 Ledger。Funded 订单必须有 AccountID、Reservation；每笔 Funded Trade 必须完整结算。

第一版禁止 Legacy 与 Funded 跨 Origin 撮合。激活资金交易前必须停止新 Legacy 订单，处理或撤销全部活跃 Legacy 订单，并证明活跃 Legacy 订单数为零。激活后只允许 Funded 命令。

FundsModeEnabled 表示资金域已准备；FundsTradingEnabled 表示允许 Funded 交易，必须满足 TradingEnabled => ModeEnabled。状态单向：
- Legacy(false,false)
- Prepared(true,false)
- Trading(true,true)

禁止自动降级。SchemaVersion 只代表持久化格式版本，不代表资金模式。

## 8. Account.Sequence

AccountCreated 初始化 Sequence=1。每个已提交 EventBatch 中，账户只要至少发生一次成功账户/资金领域状态变化，Sequence 恰好 +1；同一账户无论该 Batch 中有多少事件、资产或 Trade，只增加一次。无变化不增加。USER 和 SYSTEM 均适用。纯 Legacy 订单事件不影响 Account.Sequence。

ApplyContext 收集 AffectedAccounts，Batch 结束统一递增。AccountVersionChanges 必须与实际受影响账户集合完全一致：

~~~go
type AccountVersionChange struct {
    AccountID uint64
    ExpectedSequence uint64
    NewSequence uint64
}
~~~

AccountID 唯一且排序；New=Expected+1。新建账户同 Batch 初始化为 1，不进入 VersionChanges；第一版禁止同 Batch 创建账户后再对其执行普通资金操作。

## 9. 拒绝与幂等

- CommandRejected：参数/Market/Account/Asset/权限等前置条件不满足；不分配 OrderID、不写 WAL、不保存持久化幂等结果。
- OrderRejected：进入订单执行但余额不足或流动性不足；分配 OrderID，持久化拒绝事件和原始结果，不得留下部分 Reservation/Journal。
- 相同 Key + 相同 RequestHash：返回持久化原始结果，不写 WAL。
- 相同 Key + 不同 RequestHash：冲突。
- 命令级拒绝不成为永久幂等结果；状态变化后同 Key 可重新提交。
- 幂等记录进入 WAL 和 Snapshot。

## 10. 核心不变量

- Order：OriginalSize=RemainingSize+FilledSize+CanceledSize。
- Trade Ledger 与 Order.FilledSize 一致。
- Orderbook 投影与活跃订单一致，价格优先、同价 PlacementSeq FIFO。
- Balance：Total=Available+Reserved，均非负。
- Balance.Reserved(account,asset)=该账户资产所有 Reservation.RemainingAmount 之和。
- Reservation：Initial=Remaining+Consumed+Released。
- Journal 每资产 Debit=Credit。
- ReservationEntry 前后金额连续，末值等于 Reservation 当前值。
- Funded 终态订单 Reservation.RemainingAmount=0。
- 各类 ID 和 Sequence 独立。

## 11. 实施边界

本文件是设计基线候选，不构成 Stage 3.1 实施授权。实施前必须完成源码核对、Schema 定稿和测试拆分。
