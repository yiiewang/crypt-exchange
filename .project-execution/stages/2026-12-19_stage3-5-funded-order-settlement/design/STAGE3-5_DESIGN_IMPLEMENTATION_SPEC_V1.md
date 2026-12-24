# STAGE3-5_DESIGN_IMPLEMENTATION_SPEC_V1.md — Stage 3.5 实施规格（Funded Order / Settlement）

> 文档类型：Stage 3.5 设计与实施规格（`MAINTAINER REVIEW (NOT INDEPENDENT)`）。
> 现行口径：**单一 schema、无版本概念、无旧数据兼容、无数据迁移**。
> 状态说明：首版实现已完成，2026-12-19 经用户最终验收通过并闭合；实际实现与测试状态见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`；本文不构成后续 Commit、Push、合并或部署授权。
> 权威性：字段、类型、枚举、严格 Codec 以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` 为唯一规范来源；架构语义以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` 与 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` 为准。

## 1. 结论摘要

1. Stage 3.5 在 `ledger` 包上实现 Funded Order、Trade、OrderBook 投影与 Settlement Group 的确定性 Apply。
2. 新增 `matching` 包实现确定性 Planner/MatchPlan 事件构造；Planner 只生成 Batch，不修改 StateStore。
3. `PLACE_LIMIT`、`PLACE_MARKET`、`CANCEL` 批次必须满足完整 Funded Order / Settlement / Cancel 生命周期；3.4 的 Reservation-only 过渡载体由完整订单批次规则取代。
4. Apply 独立复算 TradedQuote/Base、BudgetDelta、Reservation mutations、Posting、Order 数量与 Settlement Group，不信任 Planner 输入。
5. 不实现 Engine 在线 `commitBatch` 切换、WAL AppendExpected 集成、Snapshot、IdempotencyIndex 查询/持久化或 HTTP；这些留 Stage 3.6。
6. 本阶段实施、验收、Commit、Push、合并与部署均需另行明确授权。

## 2. 权威来源与裁定原则

| 优先级 | 来源 | 用途 |
|---|---|---|
| 1 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` | 字段、类型、枚举、零值、严格 Codec 的唯一规范来源 |
| 2 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` | Funded Order、Settlement、Precision、Ledger 与 Apply 语义 |
| 3 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` | 测试口径与 FZ 验收边界 |
| 4 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md` | 状态记录与治理决策 |

裁定原则：

- Apply 必须是确定性纯函数，不访问 WAL、文件、HTTP、时钟或随机数；
- Apply 不修改 current；失败时候选与 current 均不产生可见变更；
- Planner 与 Apply 双重校验，同账户自成交在 Planner/Apply 均拒绝；
- 不得信任 Planner 的 Posting/金额/累计数量/Trade 汇总；
- 不得把 3.5 范围外的 FZ 子项标为 PASS。

## 3. 范围边界

### 3.1 允许范围（实施需另行授权）

- 扩展 `ledger` 包：
  - `MarketBinding` 静态市场配置与 `Markets` 状态；
  - `Order`、`Trade`、`TradeSettlement`、`Orderbook` 状态与投影；
  - 完整 `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL` EventBatch Apply；
  - 订单生命周期、Settlement Group 闭合、Reservation mutations、Trade Journal 与 Accuracy/Overflow 复算；
  - OrderBook/Order/Trade/Settlement/Ledger/Reservation 全局不变量；
- 新增 `matching` 包：
  - 确定性 Limit/Market/Cancel Planner；
  - 价格优先、同价 FIFO 的 MatchPlan；
  - 只读 StateStore，输出待提交 EventBatch，不修改状态；
- 独立 Trading/Ledger/Reservation Reference 测试与 3.2～3.4 回归测试。

### 3.2 明确不在 Stage 3.5 范围

- 不切换在线 `engine/execution.go` 的 `commitBatch`；
- 不实现 WAL `AppendExpected` 与 Candidate 发布集成、Engine fail-stop；
- 不实现 Snapshot/Recovery/Replay 启动校验；
- 不实现 IdempotencyIndex 持久化/查询/HTTP 返回原结果（3.5 只校验 Batch 内幂等元数据与事件范围，索引留 3.6）；
- 不实现 HTTP/API/Server 接入、持久化迁移；
- 不修改 `domain/*`、`engine/*`、`wal/*`、`main.go`、`server.go`；
- 不修改 `README.md`、`CHANGELOG.md`；
- 不 Commit、Push、合并、部署或接入真实资金。

### 3.3 与 Stage 3.4 载体规则的关系

Stage 3.5 完整 Funded Order/Settlement/Cancel Batch 必须满足本规格完整规则；为保留 3.4 回归测试，`ApplyBatch` 对**恰好 2 个事件（JournalPosted + Reservation 事件）**的 3.4 最小 Reservation 载体保留兼容分支，不属于正式订单生命周期；在线 Engine 切换前（Stage 3.6）可移除该过渡分支。

## 4. 状态模型

### 4.1 MarketBinding 与市场配置

```go
type MarketBinding struct {
    Market       string
    BaseAssetID  string
    QuoteAssetID string
    PriceScale   int64
    QtyScale     int64
    TickSize     int64
    LotSize      int64
}
```

嵌入 `StateStore.Markets map[string]MarketBinding`。

约束：

- 静态配置，不是 WAL Event；通过 `NewStateStore(markets ...map[string]MarketBinding)` 提供（无参仍兼容现有调用）；
- `Market` 非空；Base/Quote Asset 存在、不同且 `ACTIVE`，且 Base/Quote 精度与市场配置一致；
- `PriceScale`、`QtyScale`、`TickSize`、`LotSize` 必须为正；
- `ConfigHash` 由 MarketBinding 规范字段确定性计算（SHA-256），不存第二份可变输入；不变量校验配置完整；
- Clone 复制 Markets；不变量验证所有 Market 配置与 Asset 引用。

### 4.2 Order / Trade / OrderBook

```go
type OrderStatus string
const (
    OrderNew             OrderStatus = "NEW"
    OrderOpen            OrderStatus = "OPEN"
    OrderPartiallyFilled OrderStatus = "PARTIALLY_FILLED"
    OrderFilled          OrderStatus = "FILLED"
    OrderCanceled        OrderStatus = "CANCELED"
    OrderRejected        OrderStatus = "REJECTED"
)

type Order struct {
    OrderID       uint64
    ClientOrderID string
    Market        string
    AccountID     uint64
    ReservationID uint64
    Side          wal.Side
    OrderType     wal.OrderType
    Price         int64
    OriginalSize  int64
    RemainingSize int64
    FilledSize    int64
    CanceledSize  int64
    Status        OrderStatus
    Version       uint64
    PlacementSeq  uint64
    LastTradeID   uint64
    LastEventSeq  uint64
}

type Trade struct {
    TradeID        uint64
    Market         string
    TakerOrderID   uint64
    MakerOrderID   uint64
    Price          int64
    Quantity       int64
    TakerSide      wal.Side
    MakerSide      wal.Side
    EventSequence  uint64
    CommandSequence uint64
    Settlement     *TradeSettlement
}

type Orderbook struct {
    Market string
    Bids   []PriceLevel
    Asks   []PriceLevel
}

type PriceLevel struct {
    Price       int64
    OrderIDs    []uint64
    TotalVolume int64
}
```

`StateStore` 扩展：

```go
type StateStore struct {
    // 既有字段保留
    Markets         map[string]MarketBinding
    Orders          map[uint64]Order
    Trades          map[uint64]Trade
    Orderbooks      map[string]*Orderbook
    LastPlacementSeq uint64
}
```

`TradeSettlement` 存储 `TradeSettled` 的完整字段与 JournalID 关联，保证每 Trade 恰好一个 settlement。

### 4.3 Order 数量不变量

- `NEW`: `Original=Remaining`，`Filled=0`，`Canceled=0`；
- `OPEN`: `Original=Remaining+Filled`，`Canceled=0`；
- `PARTIALLY_FILLED`: `Original=Remaining+Filled`，`Remaining>0`；
- `FILLED`: `Original=Filled`，`Remaining=0`，`Canceled=0`；
- `CANCELED`: `Original=Filled+Canceled`，`Remaining=0`；
- `REJECTED`: `Remaining=Filled=Canceled=0`，`ReservationID=0`，不进 OrderBook，无 Reservation/Journal/资金事实。

活跃订单（OPEN/PARTIALLY_FILLED）必须 `ReservationID>=1`、Reservation ACTIVE 且 Remaining>0（FILLED/CANCELED Reservation Remaining=0/CLOSED；REJECTED 无 Reservation）。

### 4.4 OrderBook 投影

- 每个 Market 一个 book；Bids 按价格降序，Asks 按价格升序；
- 同价位 OrderIDs 按 `PlacementSeq` 升序（FIFO），`TotalVolume` 为该价位所有订单 `RemainingSize` 之和；
- book 仅包含 `OPEN`/`PARTIALLY_FILLED` 的 Limit Order，且订单市场/价格/方向与价位一致；
- `PlacementSeq` 全局单调递增，`OrderOpened` 分配；`LastPlacementSeq` 与最大值一致；
- FILLED/CANCELED/REJECTED 订单不得在 book；书内不得重复 OrderID；
- Apply 修改订单状态后同步更新 book（`OrderOpened` 插入/更新，`OrderFilled`/`OrderCanceled` 移除，`OrderPartiallyFilled` 更新剩余量）。

## 5. 数值精度与资金预算

所有计算使用 `math/big` 或 checked arithmetic；禁止 `float64` 主路径。

- `QuoteScale = 10^QuoteAsset.Scale`（Asset.Scale 0..18）；
- `F(P,Q) = floor(P * Q * QuoteScale / (PriceScale * QtyScale))`；
- 限价买冻结：`ReservedInitial = F(limitPrice, originalSize)`；
- 每次限价买成交：
  - `TradeQuote = F(tradePrice, tradeQty)`
  - `Q_before`/`Q_after` 为成交前后 taker remaining size（仅 taker buy 成交以 limit 计算预算差分）；
  - `BudgetDelta = F(limitPrice, Q_after) - F(limitPrice, Q_before)`；
  - `BuyerConsumedQuote = TradeQuote`；
  - `BuyerReleasedQuote = BudgetDelta - TradeQuote`，必须 `>=0`；
  - `BuyerReleasedQuote==0` 时不创建 Released Entry，但 `TradeSettled` 保留 0；
- 限价卖/市价卖冻结 Base：`ReservedInitial = originalSize`；
- 市价买：先完成完整 MatchPlan，再冻结所有成交 `TradeQuote` 之和；流动性不足拒绝且不冻结、不产生任何资金事实；
- 每笔 `TradeQuote>0`；零/负/溢出/精度非法/超 Tick/Lot 拒绝；
- 完全成交后 Reservation remaining=0/CLOSED；限价买预算守恒与累计差分必须成立；卖方 Base 无 Released。

## 6. ApplyBatch 规范

### 6.1 命令分派

- 管理/SIMULATED_CREDIT 命令保持 3.2/3.3；
- `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL` 使用完整 Funded Order/Settlement/Cancel 规则；
- 其他命令拒绝；订单/成交事件必须 MARKET 且同 Batch `market` 一致、非空。

### 6.2 PLACE_LIMIT

允许两种结果：

1. **未成交/挂单**：
   - `OrderAccepted`（Version=1, NEW, ReservationID>=1）；
   - `ReservationCreated` + `JournalPosted(ORDER_FUNDING)` 双向闭合；
     - BID：Asset=QuoteAsset，Amount=F(limit, originalSize)，Posting=USER_AVAILABLE Debit / USER_RESERVED Credit；
     - ASK：Asset=BaseAsset，Amount=originalSize，Posting=同上；
   - `OrderOpened`（Version=2, Remaining=Original, PlacementSeq 递增），进入 OrderBook；
2. **成交**：
   - `OrderAccepted` + ReservationCreated/Funding Journal；
   - 一个或多个完整 Trade Settlement Group（见 §6.4），按成交顺序推进 taker/maker 数量与 Version；
   - 若 taker 剩余>0，末尾 `OrderOpened` 插入剩余数量到 book（状态 PARTIALLY_FILLED 或 NEW→OPEN，Version+1）；若剩余=0，不得出现 OrderOpened；
   - 不得出现 OrderRejected；资金不足/账户冻结/资产停用/自成交/非法 price/qty 由 Apply 拒绝整批。

### 6.3 PLACE_MARKET

- 第一版 all-or-nothing；
- **拒绝路径**：`OrderRejected` 单个订单事件，Reason=INSUFFICIENT_LIQUIDITY，ReservationID=0，Version=1，Store 为 REJECTED；不得出现 Reservation/Journal/Orderbook/AccountVersionChanges；不得产生任何资金事实；
- **成交路径**（必须全部成交）：
  - `OrderAccepted`（Price=0, NEW, ReservationID>=1）；
  - BID：ReservationCreated + Funding Journal，Asset=QuoteAsset，Amount=所有计划成交 `TradeQuote` 之和；ASK：Asset=BaseAsset，Amount=originalSize；
  - 一个或多个完整 Settlement Group，taker 最终 Remaining=0、Status=FILLED；
  - 不得出现 OrderOpened/OrderRejected/部分成交剩余。

### 6.4 Settlement Group 与 Order 状态

每笔 Trade 必须有且只有一个完整 Settlement Group（按 ID 关联，不依赖物理相邻）：

- 一个 `TradeExecuted`；
- 一个 `TradeSettled`（第一版 `settlementGroupId == tradeId`）；
- 一个 Quote Journal `(TRADE_SETTLEMENT, tradeId, 1)` 与一个 Base Journal `(TRADE_SETTLEMENT, tradeId, 2)`；
- 买卖双方各一条 Reservation mutation 集合：
  - Buyer Quote：Consumed = TradeQuote；Released = BudgetDelta - TradeQuote（限价买）；市价买 Released=0；
  - Seller Base：Consumed = tradeQty；Released=0；
- Maker/Taker 的 `OrderPartiallyFilled` 或 `OrderFilled` 各一条；
- TradeExecuted/OrderFill/TradeSettled/ReservationMutation 的 Order/Account/Reservation/Asset/Amount/Version 必须一致；
- Quote Journal：Buyer USER_RESERVED Debit = BuyerConsumedQuote + BuyerReleasedQuote；Seller USER_AVAILABLE Credit = TradeQuote；Buyer 价格改善时 USER_AVAILABLE Credit = BuyerReleasedQuote；不得出现 EXCHANGE_CUSTODY；
- Base Journal：Seller USER_RESERVED Debit = SellerConsumedBase；Buyer USER_AVAILABLE Credit = BaseAmount；
- Journal 必须由 Apply 从 Trade/Order/Market/Reservation 独立复算 Posting 与金额；
- 所有 Source 唯一键（Journal/ReservationEntry）不得重复；同一账户多 Trade 只产生一次 AccountVersionChanges。

### 6.5 CANCEL

- 仅允许 `OPEN`/`PARTIALLY_FILLED` 的 Limit Order；
- 必须闭合：`OrderCanceled` + `JournalPosted(ORDER_CANCELLATION)` + `ReservationReleased`；
- Reservation Released = 当前 Remaining；Journal 精确 USER_RESERVED Debit / USER_AVAILABLE Credit 同额；
- Reservation 归零 CLOSED；Order Remaining=0、CanceledSize=累计未成交、Version+1、状态 CANCELED；从 OrderBook 移除；
- 不得撤 FILLED/CANCELED/REJECTED/未知订单；不得撤销后重复释放；不得零金额释放。

### 6.6 通用 Apply 校验

- EventSequence 连续；IdempotencyResult 事件范围首/末一致；
- 所有订单/成交/Reservation/Journal/Trade 引用必须闭合；
- Order 事件显式 AccountID/ReservationID；订单归属（Account/Reservation）不可变；
- 同账户自成交 Planner 与 Apply 双重拒绝；
- `AccountVersionChanges` 从实际 Journal/余额变化账户集合精确计算：每受影响账户 +1（同账户多事件仍只加一次），排序无重复；
- Apply 不修改 current；失败丢弃 Candidate。

## 7. 不变量与 Clone

### 7.1 不变量

在 3.4 基础上增加：

- Markets 配置合法、Asset 存在且 ACTIVE；
- Orders map key 与 OrderID 一致；Order 数量/状态/Reservation 约束一致；
- OrderBook 与活跃 Limit Order 精确一致（价格序、FIFO、TotalVolume、Level 无重复/无失效订单）；
- Trades map key 与 TradeID 一致；Trade 数量汇总与 Order FilledSize 一致；
- 每 Trade 恰好一个 TradeSettlement；Settlement Group 字段与 Journal/Reservation mutations 完全一致；
- Journal 来源键唯一、TradeSettlement Quote/Base 模板与金额复算一致；
- 所有 AccountVersion/Reservation/Order/Trade/Market 引用有效；
- Balance、Reserved、Reservation 守恒与 Entry 链继续成立。

### 7.2 Clone

- 深拷贝 Markets、Orders、Trades、Orderbooks、PriceLevel.OrderIDs/TotalVolume；
- Trade.Settlement 指针深拷贝或不共享；
- 保留 OrderBook 与 Order 的映射拓扑但不共享可变集合；
- Apply 失败不得污染 current；Candidate 发布后不可变。

## 8. 测试与验收

### 8.1 基线命令

```bash
go test ./...
go test -count=1 ./...
go test -race ./...
go test -race -count=1 ./...
go vet ./...
git diff --check
```

### 8.2 专项断言

- MarketBinding：Base/Quote 存在且不同、精度/Tick/Lot 校验、ConfigHash 复算、Clone；
- Limit Buy：原始预算冻结、无成交挂单、部分成交预算差分、价格改善释放、完全成交归零；
- Limit Sell/Market Sell：Base 冻结、成交消耗、剩余撤单释放；
- Market Buy：完整 MatchPlan 后再冻结；流动性不足 OrderRejected 且无资金/Reservation/Orderbook 事实；全部成交；
- 价格优先、同价 FIFO、PlacementSeq 单调；OrderBook 投影与活跃订单一致；
- 多笔 Trade Settlement Group：Quote/Base Journal、Reservation mutations、Entry 链、Order Fill 版本与汇总一致；
- 禁止同账户自成交（Planner/Apply）；非法 Tick/Lot/Zero Quote/溢出/负释放拒绝；
- CANCEL：部分成交后撤单释放剩余、FILLED/CANCELED 拒绝、重复释放拒绝；
- 独立 Trading/Ledger/Reservation Reference 重建并比较 Order/OrderBook/Trade/Balance/Reserved；
- 失败原子性：失败后 current 深层状态及引用不变；
- 3.2～3.4 回归测试迁移后不降级。

### 8.3 FZ 边界

- 3.5 覆盖 FZ-08 零值（BuyerReleasedQuote=0 无零 Entry）、FZ-09 Funded Order 全部订单事件与 Funded REJECTED 无资金事实、Settlement 相关零值/来源唯一键；
- FZ-10 AppendExpected/Candidate 发布、FZ-02 IdempotencyIndex 持久化/查询、Snapshot/Recovery 仍留 Stage 3.6；
- 完整 FZ-01～FZ-11 矩阵仍不因 3.5 标为全量 PASS，Stage 3.6 完成最终验证后再统一验收。

## 9. 文件清单（实施时）

| 文件 | 3.5 允许动作 |
|---|---|
| `ledger/market.go` | MarketBinding、Market 配置校验/ConfigHash |
| `ledger/order.go` | Order/OrderStatus、数量/状态校验 |
| `ledger/orderbook.go` | Orderbook/PriceLevel 投影与书不变量 |
| `ledger/settlement.go` | Trade/TradeSettlement 与 Settlement Group/金额复算 |
| `ledger/apply.go` | 扩展 ApplyBatch 完整 Funded Order/Settlement/Cancel |
| `ledger/state.go` | 扩展 StateStore/Clone/不变量/Markets/Orders/Trades/Orderbooks |
| `ledger/journal.go`、`ledger/reservation.go` | 扩展 TradeSettlement Journal 与 Reservation mutation 校验 |
| `ledger/market_test.go`、`order_test.go`、`orderbook_test.go`、`settlement_test.go` | 对应生产文件专项测试；同步扩展 `state_test.go`/`apply_test.go`/`journal_test.go`/`reservation_test.go` |
| `matching/planner.go` | 确定性 Limit/Market/Cancel Planner 与 MatchPlan |
| `matching/planner_test.go` | Planner/撮合/自成交拒绝/预算与批量事件测试 |

## 10. 风险与控制

| 风险 | 控制 |
|---|---|
| Planner 篡改金额/Posting/Trade | Apply 从 Trade/Order/Market/Reservation 独立复算并比较 |
| 订单/成交/账务不闭合 | 按 ID 关联 Settlement Group，Batch 末尾强制闭合 |
| 余额/Reservation 与 Trade 漂移 | 全局不变量重建 OrderBook、FilledSize、Reservation、Balance 独立比较 |
| 市价买先冻结后失败 | Planner 完整 MatchPlan 后冻结；流动性不足只产生 OrderRejected |
| 预算差分/精度/溢出 | math/big 或 checked arithmetic；Tick/Lot/零 Quote/负释放拒绝 |
| 失败留下部分交易事实 | 全程 Candidate；失败丢弃，current 不变 |
| 设计未冻结即实现 | 本文件先确认；实施、验收、Commit/Push/合并均需用户明确授权 |

## 11. 结论

本文件定义 Stage 3.5 的首版范围：在 `ledger` 包实现 Funded Order、Trade、OrderBook 与 Settlement Group Apply，新增 `matching` 包实现确定性 Planner/MatchPlan；覆盖 Limit/Market/Cancel、Reservation/Journal/Trade 闭合与独立 Reference。Engine 切换、IdempotencyIndex、Snapshot/Recovery 与最终验证留 Stage 3.6。实际实现与测试状态见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`。最终验收权归用户。
