> **文档控制（Stage 2 文档整理副本）**  
> - 文档类型：Stage 2.3.1 实施报告。  
> - 证据边界：记录领域模型与 ApplyBatch 的历史实施结果。实施结论只对报告所列 Commit、文件版本和测试环境成立。  
> - 结果口径：文中命令、环境、Commit、文件清单和测试结果属于历史记录；除非有本次重新执行证据，不得表述为当前工作区刚刚验证。PASS 仅表示报告明确列出的测试实际通过。  
> - 故障分类：未执行或无法模拟的故障必须保留 UNKNOWN / NOT COVERED；SIGKILL 不等于 OS 崩溃或真实断电；文件 Rename 成功不等于目录项持久化。  
> - 权威关系：后续专项审查报告用于交叉验证实施报告；Stage 3 六份冻结文档定义当前 Stage 3 设计约束，但不追溯改写 Stage 2 的历史事实。  
> - 阶段流转说明：文中“等待审核/不进入下一步骤”等表述仅记录该报告编写时的历史节点，不代表当前仍停留在该阶段；后续推进状态以文末跨文档定位及后续实施/审查报告为准。  


---

# crypt-exchange 阶段二 · 步骤 2.3.1 实施报告

> 日期：2026-12-16  
> 范围：领域模型与事件 Apply 基础设施实现（新增 `domain/` 包及测试）；**未接入 WAL、未实现 fsync/轮转/Snapshot/恢复重放、未改造 HTTP API、未重写撮合算法、未修改现有 Engine/Orderbook/测试/配置/依赖/CHANGELOG**。  
> 依据：`.project-execution/stages/2026-12-16_stage2-2-order-event-model/design/STAGE2-2_DESIGN_ORDER_EVENT_MODEL_V1.md`（含最新评审修订）。  
> 约定：所有新增代码位于新包 `github.com/cloakscn/crypto-exchange/domain`；现有运行路径保持不变。

---

## 1. 原有代码结构调查结果

### 1.1 调查范围与现状

| 模块 | 现状（源码位置） |
|---|---|
| `orderbook/orderbook.go` | `Match{Ask,Bid,SizeFilled,Price}`（`:11-17`）；`Order{Id,Size,Bid,Limit,Timestamp}`（`:20-26`）；`NewOrder` 用 `rand.Intn(1000000)` + `time.Now()`（`:39-48`）；`Limit{Price,Orders,TotalVolume}`（`:68-77`）；`Orderbook{asks,bids,AskLimits,BidLimits,Orders}`（`:229-237`） |
| 限价单 | `PlaceLimitOrder` 只挂入档位和 `Orders`（`orderbook/orderbook.go:296-319`），当前不撮合 |
| 市价单 | `PlaceMarketOrder`（`:251-292`）预检不足 panic，逐档 `Limit.Fill` → 逐个 maker `fillOrder`，原地修改双方 `Size`、`TotalVolume`、满单 `DeleteOrder`、空档 `clearLimit`，taker 成交后 break |
| 撤单 | `CancelOrder` 通过 `o.Limit` 调用 `DeleteOrder` 并删除 `Orders`（`:241-246`）；Engine 侧先校验 `Orders[OrderID]` 与 `Limit != nil`（`engine/engine.go:218-232`） |
| Engine | 单写者 goroutine + buffered `Command` 队列（`engine/engine.go:60-111`）；`CmdPlaceOrder/CmdCancelOrder/CmdGetBook`；`execute` 通用 recover 包装错误（`:154-184`）；`Engine.seq` 仅内存、成功命令递增（含查询，`:145-152`）；`Engine` 持有 `map[Market]*orderbook.Orderbook`（当前仅 ETH） |
| HTTP API | `main.go` 使用 `json.NewDecoder.Decode` 到 `float64` 请求字段（`:59-65`、`:84-89`）；Handler 通过 `Engine.Submit` 提交（`:99-108` 等）；成功响应 JSON 格式保持阶段 1 状态；`DELETE /order/:id` 固定 ETH（`:208-214`） |
| 测试 | `orderbook/orderbook_test.go`（11 个测试）、`engine/engine_test.go`（11 个测试）、`main_test.go`（2 个测试）当前全部通过 |

### 1.2 旧字段复用/替换/新增结论

| 旧模型 | 处理 | 新领域模型对应 |
|---|---|---|
| `Order.Id int64`（随机生成） | **替换**：不可复用随机 ID；新模型使用单调 `OrderID uint64`，由事件携带并由 `StateStore` 维护高水位 | `Order.OrderID` |
| `Order.Size float64` | **替换/拆分**：由定点数量字段与显式状态替代，不再单一 `Size` 表示剩余量 | `OriginalSize/RemainingSize/FilledSize/CanceledSize QtyUnits` |
| `Order.Bid bool` | **替换**：显式方向枚举 | `Side`（`SideBid/SideAsk`） |
| `Order.Timestamp int64` | **拆分**：墙钟时间仅保留为时间字段；FIFO 顺序由单调 `PlacementSeq` 保证 | `CreatedAt/UpdatedAt`、`PlacementSeq` |
| `Order.Limit *orderbook.Limit` | **概念复用，类型新建**：新投影 `domain.Limit` 由 `StateStore` 管理，Apply 显式维护 `order.Limit` 引用 | `Order.Limit *Limit`（domain 投影） |
| `orderbook.Limit.TotalVolume float64` | **替换**：定点整数 + 检查加减 | `Limit.TotalVolume QtyUnits` |
| `orderbook.Match` | **替换**：独立成交记录 + `TradeExecuted` 领域事件；`Trade.Size` 固定映射 `TradeExecuted.Quantity` | `Trade` |
| `Engine.PlaceOrderArgs`（`Price/Size float64`） | **保持不变**（本阶段不改现有 Engine/HTTP）；新 domain 不暴露 float64 字段，后续步骤通过严格十进制解析接入 | 新 domain 订单/事件使用 `PriceTicks/QtyUnits` |
| `Engine.Command/Reply/MatchedOrder/BookSnapshot` | **保持不变**（本阶段不接入新 StateStore；HTTP Handler 不直接访问 StateStore） | `StateStore` 独立存在，待后续步骤桥接 |
| `Engine.seq`（进程内成功命令序号） | **保持不变**（未修改）；新 domain 使用独立的 `EventSequence/WALSequence/CommandSequence/OrderVersion` 校验 | `StateStore` 游标与 `Order.Version` |

### 1.3 可能影响现有撮合测试的修改

**本阶段没有修改任何现有代码/测试**，新增 `domain/` 独立包不依赖也不改变 `orderbook.Orderbook`、`engine.Engine`、`main.go`；因此现有撮合、跨档成交、零成交修复、Engine 并发和 HTTP 测试保持原样通过（见 §8）。
`StateStore` 与现有 `Orderbook` 的关系：新 `StateStore` 拥有自己的 `domain.Orderbook` 投影（按市场维护 `Asks/Bids/AskLimits/BidLimits`），**不复用也不修改旧 `orderbook.Orderbook`**；后续步骤 2.3.2 负责撮合计划与事件生成桥接，届时再决定 Engine 如何切换到新 StateStore。

---

## 2. 新旧领域模型映射表

| 旧/现有概念 | 新领域模型 | 说明 |
|---|---|---|
| `orderbook.Order.Id` + `rand.Intn` | `Order.OrderID uint64` | 全局单调唯一；Apply 校验重复/高水位；>0 且不允许 `MaxUint64` 造成游标溢出 |
| `Order.Bid bool` | `Order.Side Side` | `BID/ASK`，校验合法且与订单簿方向一致 |
| Engine 命令类型 LIMIT/MARKET | `Order.OrderType OrderType` | `LIMIT/MARKET`；市价单不可入簿、不可产生 `OrderOpened` |
| 限价参数 `price float64` | `Order.Price PriceTicks` | 定点整数 tick；LIMIT 必须正且为 `TickSize` 整数倍；MARKET 为 0 |
| 下单数量 `size float64` | `Order.OriginalSize/RemainingSize/FilledSize/CanceledSize QtyUnits` | 定点整数 unit；数量守恒精确校验 |
| 隐式“Size==0 成交” | `Order.Status OrderStatus` + `Order.Version uint64` | `NEW/OPEN/PARTIALLY_FILLED/FILLED/CANCELED/REJECTED`；状态事件严格递增 Version；`TradeExecuted` 不改 Version |
| `Order.Timestamp` | `Order.CreatedAt/UpdatedAt int64` + `PlacementSeq uint64` | 时间仅时间信息；挂单 FIFO 使用 `PlacementSeq` |
| `Order.Limit *orderbook.Limit` | `Order.Limit *domain.Limit` | 由 `OrderOpened` 显式设置；`OrderFilled/OrderCanceled` 移出并置 nil；索引关系批次末校验 |
| `orderbook.Match.Ask/Bid` | `TradeExecuted` 的 `takerOrderID/makerOrderID/takerSide/makerSide` + `Trade` | 每对 taker-maker 一条 TradeExecuted/Trade；区分主动/被动 |
| `Match.SizeFilled float64` | **`Trade.Size QtyUnits` ↔ `TradeExecuted.Quantity QtyUnits`** | 严格一一映射；`OrderPartiallyFilled/OrderFilled.FillSize` 必须同时等于二者；与累计量 `CumulativeFilledSize` 区分 |
| `Match.Price float64` | `Trade.Price PriceTicks` ↔ `TradeExecuted.Price` | 当前撮合规则下等于 maker 档位价格 |
| Engine `Seq` | `EventSequence`（`EventMeta.EventSeq`）+ `WALSequence` + `CommandSequence` + `OrderVersion` + `TradeID` | `StateStore` 分别维护 `LastAppliedEventSeq`、`LastAppliedWALSequence`、`LastAppliedCommandSequence`、`NextOrderID/NextTradeID/LastPlacementSeq` |
| `Engine` 错误（recover 包装） | `OrderRejected`（领域事件、创建 REJECTED 订单）/ `CommandRejected`（命令结果类型、非事件、不持久化） | 本阶段实现类型与 Apply 语义；未接入现有 Engine 错误转换 |
| `Engine.Reply.Matches` / HTTP JSON | 保持不变 | 本阶段不改 HTTP API/响应格式；新 domain 不暴露给 Handler |

---

## 3. 修改和新增文件清单

### 新增文件（全部为新包 `domain/` 与实施报告）

| 文件 | 说明 |
|---|---|
| `domain/errors.go` | 错误哨兵定义（Schema/Sequence/Order/Trade/Version/Conservation/VolumeOverflow/VolumeUnderflow/BookIndex/IncompleteBatch/Idempotency/Precision 等） |
| `domain/decimal.go` | `PriceTicks/QtyUnits/MarketSpec`、精确十进制解析（`ParsePriceTicks/ParseQtyUnits` 及 `json.Number` 入口）；无 float64 路径 |
| `domain/model.go` | `Side/OrderType/OrderStatus/Order/Trade/Limit/Orderbook` 领域模型 |
| `domain/events.go` | 7 类领域事件、`DomainEvent`、`EventBatch`、`IdempotencyResult`/`IdempotencyScope`/`IdempotencyStatus`/`MatchSummary`/`ResponseSummary`、`CommandRejected` |
| `domain/store.go` | `StateStore`、`Clone`、档位/订单簿投影辅助、检查加减、`ValidateInvariants` 完整不变量校验 |
| `domain/apply.go` | `ApplyBatch`、事件级 Apply 校验、Trade 与状态事件顺序完整性、幂等元数据校验与索引写入、Idempotency 处理 |
| `domain/decimal_test.go` | 定点十进制解析、精度/步长/溢出/非法格式、`json.Decoder.UseNumber()` 原始文本测试 |
| `domain/apply_test.go` | 订单/拒绝/撮合/部分成交/跨档/撤销/不完整批次/守恒/溢出下溢/原子性/幂等测试 |
| `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_1_DOMAIN_APPLY_V1.md` | 本报告 |

### 修改的现有文件

**无。** 未修改 `engine/`、`orderbook/`、`main.go`、现有测试、`CHANGELOG.md`、`go.mod`、`go.sum`、其他设计文档。

---

## 4. Order、Trade、DomainEvent、EventBatch、StateStore 设计

### 4.1 Order（`domain/model.go`）

```go
type Order struct {
    OrderID       uint64
    ClientOrderID string
    Market        string
    Side          Side
    OrderType     OrderType
    Price         PriceTicks
    OriginalSize  QtyUnits
    RemainingSize QtyUnits
    FilledSize    QtyUnits
    CanceledSize  QtyUnits
    Status        OrderStatus
    Version       uint64
    CreatedAt     int64
    UpdatedAt     int64
    PlacementSeq  uint64
    Limit         *Limit
    LastTradeID   uint64
    LastEventSeq  uint64
}
```

- 所有价格/数量均为整数定点 `PriceTicks`/`QtyUnits`。
- 状态不变量：
  - `NEW`：Version=1，Filled=0，Remaining=Original>0，Canceled=0，Limit=nil，PlacementSeq=0；
  - `OPEN`：Filled=0，Remaining=Original，Canceled=0，PlacementSeq>0，必须在簿；
  - `PARTIALLY_FILLED`：Filled>0，Remaining>0，Canceled=0，Original=Filled+Remaining；限价单必须在簿，市价 taker 允许不在簿；
  - `FILLED`：Filled=Original，Remaining=0，Canceled=0，Limit=nil；
  - `CANCELED`：Remaining=0，Canceled>0，Original=Filled+Canceled，PlacementSeq>0，Limit=nil；
  - `REJECTED`：Version=1，Filled=Remaining=Canceled=0，Original>0，Limit=nil，PlacementSeq=0，不入簿。
- `Order.Opened` 显式设置 `order.Limit`、`order.PlacementSeq` 并登记对应方向档位；`OrderFilled/OrderCanceled` 移除订单并将 `order.Limit=nil`。

### 4.2 Trade（`domain/model.go`）

```go
type Trade struct {
    TradeID            uint64
    Market             string
    TakerOrderID       uint64
    MakerOrderID       uint64
    Price              PriceTicks
    Size               QtyUnits // == TradeExecuted.Quantity
    EventSequence      uint64
    Timestamp          int64
    TakerSide          Side
    MakerSide          Side
    TakerVersionBefore uint64
    MakerVersionBefore uint64
    CommandSequence    uint64
}
```

- **固定映射**：`Trade.Size == TradeExecuted.Quantity`；`Trade.Price == TradeExecuted.Price`；`Trade.EventSequence == TradeExecuted.EventSeq`；`Trade.TakerOrderID/MakerOrderID/TakerSide/MakerSide/Market/Timestamp` 与事件及双方订单一致；`TakerVersionBefore/MakerVersionBefore` 对应 `ExpectedTakerVersion/ExpectedMakerVersion`；`CommandSequence` 来自批次。
- 每对 `(takerOrderID, makerOrderID)` 的一次撮合成交生成一条 Trade；同一 taker 跨多个 maker 生成多条 Trade/TradeExecuted。

### 4.3 DomainEvent（`domain/events.go`）

实现的 7 类持久化领域事件（均实现 `DomainEvent` 接口，含 `EventMeta{EventSeq, SchemaVersion, Timestamp, Market}`）：

| 事件 | 主要载荷字段 |
|---|---|
| `OrderAccepted` | `OrderID`, `Side`, `OrderType`, `Price`, `OriginalSize`, `OrderVersion`, `ClientOrderID`, `RequestID` |
| `OrderRejected` | `OrderID`, `Side`, `OrderType`, `Price`, `OriginalSize`, `Reason`, `OrderVersion`, `ClientOrderID`, `RequestID` |
| `OrderOpened` | `OrderID`, `Side`, `Price`, `RemainingSize`, `OrderVersion`, `PlacementSeq`, `ClientOrderID` |
| `TradeExecuted` | `TradeID`, `TakerOrderID`, `MakerOrderID`, `Price`, `Quantity`, `TakerSide`, `MakerSide`, `ExpectedTakerVersion`, `ExpectedMakerVersion`, 可选 `CommandSequence/RequestID/客户端订单关联` |
| `OrderPartiallyFilled` | `OrderID`, `TradeID`, `FillSize`, `CumulativeFilledSize`, `RemainingSize`, `OrderVersion`, `ClientOrderID`, `ExecutedPrice` |
| `OrderFilled` | 同 `OrderPartiallyFilled` 字段（`RemainingSize=0`） |
| `OrderCanceled` | `OrderID`, `CanceledSize`, `CumulativeFilledSize`, `RemainingSize(=0)`, `OrderVersion`, `Reason`, `ClientOrderID`, `RequestID` |

- `CommandRejected{CommandType, Reason, RequestID}` 是独立命令结果类型，**不是** `DomainEvent`，无 OrderID/EventSeq/WALSeq，不创建订单记录。
- `OrderRejected` 是唯一持久化拒绝事件，创建 REJECTED 订单记录；不与 OrderAccepted 共存。
- 未增加任何未经批准的新事件类型。

### 4.4 EventBatch（`domain/events.go`）

```go
type EventBatch struct {
    SchemaVersion     uint8
    WALSequence       uint64
    CommandSequence   uint64
    CommandType       string
    RequestID         string
    IdempotencyKey    string
    Events            []DomainEvent
    CreatedAt         int64
    IdempotencyResult *IdempotencyResult
}
```

- 包含 `IdempotencyKey` 与完整 `IdempotencyResult`（对应设计文档 §5.5/§9.1 的幂等元数据）：
  - `ClientID/Key/Scope/RequestHash/ExecutionStatus/OrderID/OriginalResponseSummary/MatchesSummary/WALSequence/EventSequenceStart/EventSequenceEnd/CommandSequence/CreatedAt/ExpiresAt/RetentionPolicy/SchemaVersion`。
- v1 基本校验：SchemaVersion=1；Events 非空；CommandSequence/WALSequence 从 1 起严格连续；EventSeq 从状态 `LastAppliedEventSeq+1` 起批次内连续；事件 Schema/Market/Timestamp 合法；`IdempotencyKey` 与 `IdempotencyResult` 必须配套且 Key 一致；幂等结果序列范围/批序号/OrderID 一致。
- 空批次、查询、CommandRejected、幂等命中不产生 EventBatch（本阶段无 WAL 写入）。

### 4.5 StateStore（`domain/store.go`）

```go
type StateStore struct {
    MarketSpecs      map[string]MarketSpec
    Orderbooks       map[string]*Orderbook
    Orders           map[uint64]*Order
    Trades           map[uint64]*Trade
    IdempotencyIndex map[IdempotencyIndexKey]IdempotencyResult

    LastAppliedEventSeq       uint64
    LastAppliedWALSequence    uint64
    LastAppliedCommandSequence uint64
    NextOrderID               uint64
    NextTradeID               uint64
    LastPlacementSeq          uint64
}
```

- `Orderbook` 投影：`Asks/Bids []*Limit` + `AskLimits/BidLimits map[PriceTicks]*Limit`；`Limit{Price, Side, Orders, TotalVolume}`。
- 档位按 Asks 价格升序、Bids 价格降序维护；同档 `limit.Orders` 按 `PlacementSeq` 升序维护；`Order.Opened` 插入档位并显式设置 `order.Limit`。
- `Clone()` 深拷贝订单、成交、两方向档位/映射/订单列表（重建 `order.Limit` 指针指向克隆档位）、幂等索引与全部游标；原状态与克隆完全独立。
- `ValidateInvariants()` 可独立校验完整状态（批次结束 ApplyBatch 自动调用）。

---

## 5. ApplyBatch 原子性实现说明

设计 API 按 `.project-execution/stages/2026-12-16_stage2-2-order-event-model/design/STAGE2-2_DESIGN_ORDER_EVENT_MODEL_V1.md` §6.1：

```go
func (s *StateStore) ApplyBatch(batch EventBatch) (*StateStore, error)
```

实现流程（`domain/apply.go`）：

1. **批前结构/序号校验**：`prepareApplyContext` 校验 SchemaVersion、非空事件、CommandType、CommandSequence/WALSequence 连续性、事件具体类型/非 nil、EventSeq 连续、事件 SchemaVersion、Market 存在、Timestamp、幂等键/结果配套等；不满足直接返回错误，未创建克隆。
2. **克隆当前状态**：`working := s.Clone()` 完整深拷贝；之后所有事件修改只作用于 `working`。
3. **按序 Apply 事件**：逐条调用 `applyEvent`，执行各自前置条件与字段校验；事件顺序强制约束（TradeExecuted 后必须紧跟 maker 状态事件、再 taker 状态事件，见 §6）。
4. **Trade 完整性**：`pendingTradeID/pendingStage` 机制要求每个 `TradeExecuted` 在本批次内立即由对应 maker、taker 的 `OrderPartiallyFilled/OrderFilled` 完成；批次结束若仍有 pending trade → `ErrIncompleteBatch` 并丢弃克隆；无 Trade 的孤立状态事件也拒绝。
5. **更新批次游标**：仅在 working 上更新 `LastAppliedEventSeq/LastAppliedWALSequence/LastAppliedCommandSequence`。
6. **幂等元数据校验与索引写入**：校验 `IdempotencyResult`（Key/Scope/Status/Schema、WAL/Command/EventSeq 范围、引用 OrderID、MatchesSummary 基础字段），检查索引 Key 冲突后写入 working 的 `IdempotencyIndex`。
7. **批次末完整不变量校验**：`working.ValidateInvariants()` 校验所有订单/数量/状态/档位/索引/成交账本/订单簿总量/序号/ID 游标/幂等索引。
8. **原子返回新状态**：全部成功时返回完全独立的 `working *StateStore`；原 `s` 从未被修改（即便中途失败也保持原值）。单写者调用方以指针替换方式发布新状态（原子切换）；本阶段不接入 WAL/Engine，故仅实现返回新状态的事务边界。
9. **错误处理**：任何校验/Apply 错误立即返回 `nil, err` 并丢弃克隆；不使用 recover 将错误包装成普通业务成功/拒绝；不修改 receiver。

测试 `TestApplyBatchMidwayFailureLeavesOriginalUnchanged`（第一事件成功、第二事件失败，原状态完整不变）、`TestApplyBatchAtomicPublication`（成功返回新状态、原状态不变、修改新状态不影响原状态）验证上述语义；`applyFail` 在多数失败测试中通过深度比较确认 receiver 不变。

---

## 6. 事件级校验与批次末校验说明

### 6.1 事件级校验（`domain/apply.go` / `domain/store.go`）

- **OrderAccepted**：OrderID >0 非 MaxUint64 且不存在；Market 已配置且 spec 合法；Side/OrderType 合法；OrderVersion=1；OriginalSize>0 且符合 `LotSize`；LIMIT Price 符合 `TickSize`/正数；MARKET Price=0；创建 NEW（Remaining=Original，Version=1，Limit=nil，PlacementSeq=0），推进 NextOrderID 高水位。
- **OrderRejected**：同上 ID/字段校验 + Reason 非空；创建 REJECTED（Original=请求量，Filled=Remaining=Canceled=0，Version=1，Limit=nil，PlacementSeq=0），不入簿、无 Trade；推进 NextOrderID。
- **OrderOpened**：订单存在、Status=NEW、OrderType=LIMIT、Market/Side/Price 匹配、Version 匹配 `current+1`；RemainingSize 等于订单 Remaining 且 >0/符合 `LotSize`；`PlacementSeq>0` 且严格大于 `LastPlacementSeq`；订单尚未在簿（Limit/PlacementSeq 为空）；在正确方向（BID→`bids/BidLimits`，ASK→`asks/AskLimits`）查找/创建档位并校验档位指针/价格/切片/映射一致；**显式设置 `order.Limit=limit`**、加入 `limit.Orders`（按 PlacementSeq 排序），检查 `Limit.TotalVolume += RemainingSize` 溢出（`ErrVolumeOverflow`）；更新 OPEN/Version/UpdatedAt/LastEventSeq/LastPlacementSeq。
- **TradeExecuted**：
  - TradeID >0 非 MaxUint64 且全局不存在；taker/maker 存在、不同、双方同 Market 且等于事件 Market；Side 相反且事件 TakerSide/MakerSide 等于双方订单；
  - **在修改任何数量之前**校验 `ExpectedTakerVersion == taker.Version`、`ExpectedMakerVersion == maker.Version`；
  - taker 状态 NEW/PARTIALLY_FILLED 且不在簿（Limit=nil）；maker 状态 OPEN/PARTIALLY_FILLED、在簿且方向与订单簿一致（ASK 在卖盘 `AskLimits[price]/Asks`，BID 在买盘 `BidLimits[price]/Bids`），`maker.Limit.Price == maker.Price == event.Price`；
  - `Quantity>0`、Price>0 且符合 spec；`Quantity <=` 双方 Remaining；`CommandSequence`（若提供）等于批次；可选 ClientOrderID 匹配；
  - 扣减双方 Remaining、增加 Filled（checked int64 溢出检查），精确校验双方 `Filled == 原 Filled + Quantity` 且 `Filled + Remaining == Original`；`maker.Limit.TotalVolume -= Quantity` 使用 `checkedSubQty`（不足报 `ErrVolumeUnderflow`，先检查再修改）；
  - 按映射创建 `Trade`（`Size = Quantity` 等全部字段）；**不修改双方 Status 和 Version**；设置 pending 为 maker 状态事件。
- **OrderPartiallyFilled/OrderFilled**：
  - 必须处于对应 Trade 的 pending 顺序（maker 先、taker 后）；Trade 存在且已应用；`fillSize == TradeExecuted.Quantity == Trade.Size >0`；
  - 订单存在、Market 匹配、属于该 Trade 一方；Version 匹配 `current+1`；状态非终态；
  - Partially：`CumulativeFilledSize == order.FilledSize`（**事件执行时**）、`RemainingSize == order.RemainingSize >0`、`Original == Cumulative + Remaining`；更新 Status=PARTIALLY_FILLED、Version；
  - Filled：`CumulativeFilledSize == order.FilledSize == OriginalSize`、`RemainingSize == order.RemainingSize == 0`；更新 Status=FILLED、Version；若订单在簿中，校验 `order.Limit` 簿索引后将其从档位/索引移除并置 nil，若档位空且 `TotalVolume==0` 则清除空档位；**不重复扣减 TotalVolume**；
  - `ExecutedPrice`（非 0 时）等于 Trade.Price。
- **OrderCanceled**：订单存在、Market 匹配、仅 OPEN/PARTIALLY_FILLED 且 LIMIT；Version 匹配 `current+1`；`CanceledSize == order.RemainingSize >0`、`CumulativeFilledSize == order.FilledSize`、`RemainingSize==0`、`Original == Cumulative + CanceledSize`；订单必须在簿且索引一致；`Limit.TotalVolume` 以 `checkedSubQty` 下溢检查后扣减并移除订单/置 `Limit=nil`，空档位在 TotalVolume==0 时清除；更新 CANCELED/Remaining=0/CanceledSize/Version。
- **Limit.TotalVolume 统一检查**：所有增加走 `checkedAddQty`（`ErrVolumeOverflow`），所有减少走 `checkedSubQty`（不足报 `ErrVolumeUnderflow`）；任何失败返回错误并丢弃整个 working 克隆，原 StateStore 不变。

### 6.2 批次末完整不变量（`ValidateInvariants`）

1. **订单**：每个订单 Market/Side/Type/Original 合法且定点精度/步长合法；各状态数量守恒（NEW/OPEN/PARTIAL/FILLED/CANCELED/REJECTED 规则）；Version>0、状态合法；非终态/在簿约束；`PlacementSeq` 仅已打开订单非零、全局唯一、<= `LastPlacementSeq` 且超集等于 `LastPlacementSeq`；`LastEventSeq <= LastAppliedEventSeq`。
2. **订单簿投影**：每市场 `Orderbooks` 与 `MarketSpecs` 匹配；Asks 价格严格升序、Bids 严格降序；同侧无重复价格；每个 `Limit` 指针在同侧切片/映射各出现恰好一次、不同时归属两侧；非空；`Limit.Side/Price` 合法且与档位一致；每个 `limit.Orders` 订单指针唯一、`order.Limit==limit`、`Market/Side/Price` 匹配、`Status` 为 OPEN/PARTIAL、Remaining>0、按 PlacementSeq 升序、由 `StateStore.Orders` 持有；`Limit.TotalVolume == Σ RemainingSize` 且 >=0；无空档位/悬空或重复引用。
3. **成交账本与最终订单**：TradeID 唯一、字段合法且定点精度/步长；taker/maker 存在且不同、同 Market、Side 相反且与 Trade 一致、Price==maker.Price；`TakerVersionBefore/MakerVersionBefore` <= 当前 Version；每个 `Order.FilledSize == 归属该订单的全部 Trade.Size 之和`；所有 Trade.EventSequence/CommandSequence 不超游标。
4. **序列与版本**：`EventSequence` 批次连续且从 `LastAppliedEventSeq+1` 起；`OrderVersion` 符合事件递增结果；`LastApplied` 游标与批一致。
5. **ID/分配器**：`OrderID/TradeID/PlacementSeq` 无重复；`NextOrderID > maxOrderID`、`NextTradeID > maxTradeID`；`LastPlacementSeq == maxPlacementSeq`。
6. **幂等索引**：索引 Key 与结果字段一致；Scope/Status/Schema 合法；WAL/Command/EventSequence 范围在游标内；引用 OrderID（非 0）存在；MatchSummary 字段为正。

### 6.3 事件执行时点 vs 批次末时点

`OrderPartiallyFilled/OrderFilled` 的 `CumulativeFilledSize`/`RemainingSize` 在事件 Apply 时与**当时**的 `order.FilledSize`/`order.RemainingSize` 比较（已由 TradeExecuted 更新数量）；批次末只校验最终 `Order.FilledSize == 全部关联 Trade.Size 之和`，不把最终累计量回比早期事件。`TestApplyCrossMultipleMakersCompleteBatch` 中 taker 事件 seq8 累计 100/剩余 150、最终 seq11 累计 250/剩余 0，按事件时点校验通过，批次末 FilledSize 250 == Trade.Size 100+150。

---

## 7. 定点数精度处理说明

- `MarketSpec{PriceScale, QtyScale, TickSize, LotSize}`：
  - `PriceScale`：每 1 真实价格单位对应 price tick 数；
  - `QtyScale`：每 1 真实数量单位对应 quantity unit 数；
  - `TickSize`：最小价格步长（以 price tick 计，`PriceTicks % TickSize == 0`）；
  - `LotSize`：最小数量步长（以 quantity unit 计，`QtyUnits % LotSize == 0`）。
  - 所有参数必须 >0；具体市场数值未在代码中硬编码/设定，由调用方通过 `StateStore` 配置（测试使用专用测试 spec），生产参数待确认。
- 解析 API（`domain/decimal.go`）：
  - `ParsePriceTicks(string, MarketSpec)` / `ParseQtyUnits(string, MarketSpec)`；
  - `ParsePriceTicksNumber(json.Number, MarketSpec)` / `ParseQtyUnitsNumber(json.Number, MarketSpec)`。
- 严格十进制解析流程：
  - 仅接受 JSON 风格十进制语法：可选负号（负值/零最终拒绝）、整数位、可选小数位、可选 `e/E±digits` 指数；拒绝空串、前后空格、`+`、`.5`、`1.`、前导零、`NaN/Inf`、非法字符/指数；
  - 使用 `math/big.Int` 对原始十进制数字与 scale 做精确整数/十进制移位运算；放大后仍有余数即 `ErrInvalidPrecision`；**不做浮点、不做四舍五入/截断/修正**；
  - 非正数（0、负数、`-0`）→ `ErrNonPositive`；
  - 超出 `int64`/指数过大 → `ErrOverflow`；
  - 非 `TickSize` 整数倍 → `ErrInvalidPriceStep`；非 `LotSize` 整数倍 → `ErrInvalidLotSize`。
- **无 float64 路径**：domain 代码没有 `float64` 字段，不使用 `strconv.ParseFloat`/`strconv.FormatFloat`/`big.Rat` 的浮点往返链；`json.Number` 直接以原始文本解析（测试使用 `json.Decoder.UseNumber()` 验证 `0.10000000000000001` 会被识别为超精度拒绝，即便 float64 会近似成 `0.1`）。
- 事件 Apply 使用定点整数运算：`checkedAddInt64`/`checkedAddQty`/`checkedSubQty` 做溢出/下溢检查；订单/档位数量与 Trade 数量均为整数精确守恒。
- **本阶段未修改 HTTP 请求解析层**（`main.go` 仍按现状解码 float64，遵循“不改造 HTTP API”限制）；`domain` 已提供严格十进制解析入口，后续接入 HTTP 时需按设计文档使用 `json.Decoder.UseNumber()`/原始文本并完成输入输出转换。

---

## 8. 新增测试及测试结果

### 8.1 必须覆盖项与测试对应表

| # | 必须覆盖场景 | 测试 |
|---|---|---|
| 1 | OrderAccepted 创建订单 | `TestApplyOrderAcceptedCreatesOrder` |
| 2 | OrderRejected 创建 REJECTED 订单 | `TestApplyOrderRejectedCreatesRejectedOrder` |
| 3 | 重复 OrderID 被拒绝 | `TestApplyDuplicateOrderIDRejected` |
| 4 | TradeExecuted 正常更新双方数量 | `TestApplyTradeExecutedAndPartialFill`（验证 Trade 映射、数量/版本/档位；版本仅由状态事件递增） |
| 5 | ExpectedTakerVersion 不匹配 | `TestApplyTradeVersionPreconditions/taker_version_mismatch` |
| 6 | ExpectedMakerVersion 不匹配 | `TestApplyTradeVersionPreconditions/maker_version_mismatch` |
| 7 | 重复 TradeID | `TestApplyDuplicateTradeIDRejected` |
| 8 | OrderPartiallyFilled 更新状态与版本 | `TestApplyTradeExecutedAndPartialFill`、`TestApplyMultiplePartialFillsCumulative` |
| 9 | OrderFilled 移除订单 | `TestApplyOrderFilledRemovesOrder` |
| 10 | OrderCanceled 扣减档位总量 | `TestApplyOrderCanceledUpdatesBookTotalVolume`（部分成交后撤单 + 同档保留其他订单） |
| 11 | 多笔成交累计量校验 | `TestApplyMultiplePartialFillsCumulative`、`TestApplyPartialFillQuantityConservation` |
| 12 | 跨多个 maker 的完整 EventBatch | `TestApplyCrossMultipleMakersCompleteBatch`（对应设计 §7.3，数量按定点 unit 缩放：100/150/250） |
| 13 | 事件缺失导致批次不完整 | `TestApplyIncompleteBatchRejected`（缺 taker 状态事件、无状态事件、taker/maker 顺序错误、孤立状态事件） |
| 14 | 批次末数量守恒检查 | `TestApplyPartialFillQuantityConservation`、`TestApplyBookAndOrderInvariantsDetection/order_conservation_corruption` |
| 15 | 订单簿 TotalVolume 一致性 | `TestApplyBookAndOrderInvariantsDetection/total_volume_corruption`、各正常/撤销/跨档测试断言 |
| 16 | 档位总量整数溢出/下溢 | `TestApplyLimitTotalVolumeOverflowAndUnderflow`（overflow/underflow/checked helper） |
| 17 | ApplyBatch 中途失败原始状态不变 | `TestApplyBatchMidwayFailureLeavesOriginalUnchanged`、各 `applyFail` 校验 |
| 18 | 成功批次原子发布 | `TestApplyBatchAtomicPublication`（新状态独立、原状态不变） |
| 19 | 重复订单簿索引引用 | `TestApplyBookAndOrderInvariantsDetection/duplicate_limit_index_reference`、`duplicate_order_in_limit`、`dangling_order_limit_pointer` |
| 20 | Trade 数量汇总与最终 FilledSize 一致 | `TestApplyTradeSumMatchesFinalFilledSize`、`TestApplyBookAndOrderInvariantsDetection/trade_sum_vs_filled_size` |

附加测试：
- `TestApplyOrderOpenedSetsLimitAndValidatesBook`：验证 `order.Limit` 显式设置、档位索引/映射一致、价格不匹配拒绝；
- `TestApplyBatchRejectsMalformedBatch`：空批次、Schema、事件/命令/WAL 序号、Illegal CommandType；
- `TestApplyIdempotencyResultPersistedWithBatch`：EventBatch 幂等元数据写入/索引、重复 key 冲突拒绝且原状态不变；
- `TestParsePriceTicksExactDecimal`、`TestParseQtyUnitsExactDecimal`、`TestParseJSONNumberPreservesRawDecimalText`、`TestMarketSpecValidation`：定点解析精度/步长/溢出/非法值及 `UseNumber` 原始文本语义。

### 8.2 测试执行结果

```
$ go test -count=1 ./...
ok  github.com/cloakscn/crypto-exchange            0.005s
ok  github.com/cloakscn/crypto-exchange/domain     0.005s
ok  github.com/cloakscn/crypto-exchange/engine     0.008s
ok  github.com/cloakscn/crypto-exchange/orderbook  10.032s

$ go test -race -count=1 ./...
ok  github.com/cloakscn/crypto-exchange            1.029s
ok  github.com/cloakscn/crypto-exchange/domain     1.034s
ok  github.com/cloakscn/crypto-exchange/engine     1.041s
ok  github.com/cloakscn/crypto-exchange/orderbook  11.055s

$ go vet ./...
(无输出，通过)
```

原有 `orderbook`/`engine`/`main` 测试全部保留并通过，未删除/跳过/弱化任何旧测试。

---

## 9. 尚未解决的问题与技术风险

1. **未接入现有运行时**：新 `domain.StateStore`/`ApplyBatch` 尚未接入 `engine.Engine`、现有 `orderbook`、HTTP Handler；现有服务仍使用旧的内存撮合路径，Handler 不直接访问 StateStore。下一阶段（2.3.2，未开始）需要撮合计划与事件生成适配。
2. **无持久化/恢复**：本阶段未写 WAL/fsync，`EventSequence/WALSequence/CommandSequence` 仅做批内与 StateStore 内一致性校验；重启恢复/Snapshot/Replay 未实现。新鲜状态下严格从 1 开始检查序号；未来接 WAL/Snapshot 需以快照游标初始化。
3. **HTTP 输入仍为旧 float64 路径**：按“不改造现有 HTTP API”约束未修改 `main.go`；新解析器已提供且测试覆盖 `json.Decoder.UseNumber()`/原始文本，后续接入 HTTP 时必须改造请求解析并确保输出格式兼容，否则新领域接口无法从现有 HTTP 入口使用。
4. **生产市场精度参数未定**：`PriceScale/QtyScale/TickSize/LotSize` 具体值待产品/市场规则确认；测试使用专用配置，不应被视为交易所规则。
5. **输出十进制格式化未实现**：目前只实现十进制文本 → 定点整数解析；定点整数 → API/外部十进制表示尚待实现。
6. **状态/内存规模**：`StateStore` 保留全部历史订单与成交账本用于审计/校验，尚无 Snapshot/压缩/清理；`Clone` 为全量深拷贝，个人项目规模可接受，后续大数据量可优化为写时复制/增量快照。
7. **严格事件顺序约束**：`ApplyBatch` 要求每个 `TradeExecuted` 后紧跟 maker、taker 状态事件（同一批次、严格顺序）；若未来支持跨批次中间态或不同事件排列，需要重新评审事件契约与 Apply 规则。`ApplyBatch` 允许批次末保留 `NEW` 订单（用于 OrderAccepted 单事件测试/未来流程）以及市价单 `PARTIALLY_FILLED` 状态（由未来事件生成/预检验证整单策略）；接入撮合生成器时需确保批次完整符合业务命令模式。
8. **`OrderRejected`/`CommandRejected` 接入**：新 domain 已实现类型与 Apply 语义，但现有 Engine 仍把流动性不足等 panic 转 `ErrInsufficientLiquidity`；后续改造 Engine 时需改为显式生成 `OrderRejected` 事件/`CommandRejected` 结果，并保持现有 HTTP 错误响应兼容。
9. **幂等查找 API 未实现**：本阶段实现 `IdempotencyResult` 存储结构与索引校验；尚无命令查重/原始响应重放 API，幂等索引保留策略与 HTTP 字段尚未接入（设计 §12 待确认项）。
10. **现有旧模型缺陷仍在**：旧 `orderbook` 的随机 ID 碰撞、成交后 `Orders` 残留、float64 精度、限价不撮合、固定 ETH 撤单等未修改（阶段禁止改动旧业务代码）；报告仅记录，待后续集成阶段处理。

---

## 10. Git 状态

```
## dev...origin/dev [ahead 2]
?? docs/
?? domain/
```
> [迁移注记 2026-12-24] 以上为迁移前真实命令输出原文，保留旧 `docs/` 路径；旧→新路径映射见 `.project-execution/stages/2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` §3.2 与 `DM-06`。

- 已跟踪文件无 diff（`git diff --stat` 为空）；`domain/` 与 `docs/` 为未跟踪新增目录。
- 本次仅新增 `domain/` 源文件/测试与 `docs/STAGE2_3_1_IMPLEMENTATION_REPORT.md`，未修改 `engine/`、`orderbook/`、`main.go`、现有测试、配置、依赖或 CHANGELOG；未提交、未推送、未部署。
- `docs/` 中已存在前序设计文档（`STAGE2_DESIGN_REPORT.md`、`STAGE2_2_ORDER_EVENT_MODEL.md`），本次未修改它们。

**完成，等待审核；不进入步骤 2.3.2。**


---

## 文档整理后的阶段定位

2.3.1 只建立 domain 模型与 ApplyBatch，不接入 WAL/Engine 持久化；2.3.2 才负责事件化执行桥接。后续阅读顺序：2.3.2 → 2.3.3 → 2.3.4 → 2.3.5。Stage 3 V2 Envelope/资金账本字段不是本阶段实现。

**证据边界：**本节仅为跨文档导航，不增加新的测试结果，不改变原报告记录的 Commit、测试命令、执行环境或历史 Git 状态。
