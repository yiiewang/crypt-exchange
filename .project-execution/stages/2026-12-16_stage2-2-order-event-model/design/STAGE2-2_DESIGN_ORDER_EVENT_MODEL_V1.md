> **文档控制（Stage 2 文档整理副本）**  
> - 文档性质：Stage 2.2 订单事件模型设计记录；属于历史设计基线，不单独构成当前 Event Schema 或 Apply 契约。  
> - 适用边界：本文用于解释 Stage 2 订单生命周期、事件生成与状态 Apply 的演进过程；涉及实际字段、类型、序列化、错误语义及持久化边界时，必须与 Stage 2.3 实施/审查证据交叉核对。  
> - 事实分层：历史源码事实、设计目标、实施后结论必须分开理解；本文中的“建议/计划/待确认”不得视为已实现。  
> - 冲突优先级：当前 Stage 3 冻结协议及其最终架构审查 > Stage 2 后续实施与专项审查证据 > 本文历史设计提案。该优先级不改变 Stage 2 历史记录本身。  
> - 整理约束：保留历史决策上下文，不回填未经证实的实现事实；不将事件 Replay 描述为重新撮合，不混用 EventSequence、WALSequence、CommandSequence、OrderID、TradeID 和 OrderVersion。  
> - 阶段流转说明：文中“等待审核/不进入下一步骤”等表述仅记录该报告编写时的历史节点，不代表当前仍停留在该阶段；后续推进状态以文末跨文档定位及后续实施/审查报告为准。  


---

# crypt-exchange 阶段二 · 步骤 2.2：订单模型与领域事件模型设计（修订版）

> 日期：2026-12-16（评审修订版）  
> 范围：仅调查、设计与编写设计文档，**未修改 `engine/`、`orderbook/`、`main.go`、现有测试、配置、依赖或数据库**；未实现 WAL、Snapshot、Event Sourcing。  
> 基线：`dev` 分支提交 `f742f57`（单写者 Engine）、`ff96fd3`（市价单 taker 成交后停止遍历）；前置设计见 `.project-execution/stages/2026-12-16_stage2-1-order-event-persistence/design/STAGE2-1_DESIGN_ORDER_EVENT_PERSISTENCE_V1.md`。  
> 约定：**【现状】**=当前源码事实；**【建议】**=本次设计建议；**【待确认】**=待评审架构决策。所有路径相对项目根目录 `/data/workspace/tmp/crypt-exchange`。  
> 本次修订重点：统一 `CommandRejected`/`OrderRejected` 语义；完整定义 `IdempotencyResult` 及持久化关系；明确 `ApplyBatch` 克隆状态事务替换语义；为 `TradeExecuted` 增加 `ExpectedTakerVersion`/`ExpectedMakerVersion`；统一候选 ID/序号分配与发布流程；明确 `PriceScale/QtyScale/TickSize/LotSize` 及无静默舍入的定点转换。

---

## 0. 关键问题速答

| # | 问题 | 设计结论摘要 |
|---|---|---|
| 1 | 一个 EventBatch 是否可以保证原子恢复？ | **可以（前提：一个批次对应一条完整 WAL 记录帧）**。帧头带长度与 CRC，整批一次性 Append + fsync；批次内事件带连续 `EventSequence`；崩溃半写只截断整个尾部记录。WAL 前业务校验失败返回错误不写 WAL；WAL 前内部不变量失败、WAL Append/fsync 失败、WAL 成功后原子发布失败均 fail-stop，重启从快照边界整批重放。 |
| 2 | 事件批次如何完整表达订单簿所有状态变化？ | 所有变化有唯一归属事件：`OrderAccepted` 建立正常订单记录（NEW）；`OrderRejected` 建立 REJECTED 终态订单记录；`OrderOpened` 入簿；`TradeExecuted` 更新成交双方剩余/累计数量、成交账本与 maker 档位 `TotalVolume`；`OrderPartiallyFilled/OrderFilled/OrderCanceled` 更新状态、版本与终态移除/空档位清理；查询和纯命令级拒绝（CommandRejected）不产生事件。 |
| 3 | WAL 成功后 Apply 异常如何避免 Engine 继续运行在不一致状态？ | 第一版采用 **克隆 StateStore 上执行完整 EventBatch → 批次结束全量不变量校验 → 成功后原子替换 live StateStore**；不采用 live 上逐条修改 + recover 半更新方案。WAL 前普通业务校验失败返回业务错误、Engine 继续；WAL 前内部不变量失败 fail-stop；WAL Append/fsync 失败必须 fail-stop；WAL 成功后原子发布/幂等索引提交失败必须 fail-stop，不包装为业务错误；重启按 WAL 恢复（详见 §0.1）。 |
| 4 | 如何防止重复事件导致重复扣减订单数量？ | 四层防护：恢复按 `eventSeq > snapshot.lastEventSeq` 过滤；WAL 扫描校验 `walSeq/eventSeq` 连续唯一；Apply 校验 `eventSeq == lastAppliedEventSeq+1`、`TradeExecuted` 的 `ExpectedTakerVersion/ExpectedMakerVersion`、状态事件 `orderVersion == currentVersion+1`、`TradeID/OrderID` 唯一；重复/过期事件返回错误，**在任何数量运算前拒绝**。 |
| 5 | 历史事件在未来撮合算法修改后如何正确重放？ | WAL 保存**领域事件**而非命令；Apply 只消费事件字段做确定性状态转移，**绝不重新调用撮合算法**；事件携带完整 ID、定点价格/数量、版本、序号与必要关联，不依赖随机数、`time.Now`、不稳定排序或当前撮合实现。 |
| 6 | 如何保证订单数量守恒？ | 推荐整数定点 `PriceTicks/QtyUnits`；每个事件 Apply 校验数量不变量（`Original = Filled + Remaining` 或 CANCELED 的 `Original = Filled + CanceledSize`；REJECTED 的 special 语义）、成交 `Size > 0` 且不超过双方剩余、档位 `TotalVolume == Σ RemainingSize`、订单簿总量 == Σ档位总量；不满足立即返回错误，不静默截断/舍入/clamp。 |

**拒绝语义总览（统一后的最终定义，全文一致）：**

- **CommandRejected**：命令级拒绝，**不创建订单记录、不分配 OrderID、不产生 Trade/订单簿变化、不分配 EventSequence/WALSequence**；v1 **不写入 WAL**，仅返回命令错误/HTTP 错误响应（保留现有 HTTP 错误格式；未来若需审计另行评审独立审计记录，不混入 DomainEvent 批次）。
- **OrderRejected**：订单级拒绝，**存在订单记录并进入 REJECTED 终态**（Version=1，保留 requested `OriginalSize`，`FilledSize=0`、`RemainingSize=0`、`CanceledSize=0`），**不产生 Trade/OrderOpened，不入订单簿**；作为领域事件写入 EventBatch/WAL，分配 `WALSequence/EventSequence/OrderID`，若带 IdempotencyKey 则同批次写入 `IdempotencyResult`。
- 市价单流动性不足属于 **OrderRejected**（`INSUFFICIENT_LIQUIDITY`），不是 CommandRejected。
- 参数校验失败、市场不存在、精度/溢出/NaN/Inf、非法请求、撤销不存在/终态/重复请求（无幂等命中时）、幂等冲突属于 **CommandRejected**，不写 WAL。

### 0.1 WAL 前后故障处理边界（统一）

| 故障阶段 | 正确处理 | Engine 后续状态 |
|---|---|---|
| **WAL 前业务校验失败**（命令级参数/类型/市场不存在/精度/溢出/非法值/幂等冲突/撤单不存在/不可撤/重复终态无 key 等 `CommandRejected`；尚未产生持久化 EventBatch） | 不产生订单记录/候选 ID/序号；如已有 working 克隆则丢弃 working 与候选；**不写 WAL**，返回业务错误（CommandRejected/现有 HTTP 错误响应） | **Engine 继续处理后续命令，不得停机** |
| **WAL 前内部不变量破坏**（计划/克隆 `ApplyBatch` 的 Schema、事件序号连续性、版本、状态转换、数量守恒、Trade 关联、内部 panic 等；属于内部故障而非普通业务拒绝） | 丢弃 working 与候选 ID/序号，不写 WAL，不修改 live StateStore，不返回成功 | **fail-stop**（按内部故障策略停止服务并退出进程/进入恢复） |
| **WAL Append / fsync 失败**（候选 EventBatch 写入或同步失败） | 候选 ID/序号不发布，不修改 live，不返回成功 | **Engine 必须 fail-stop**，不得继续处理任何命令 |
| **WAL 成功后原子发布 live StateStore 失败 / panic**（以及紧随其后的幂等索引提交异常） | 不得视为普通业务错误，不得用 recover 包装为业务拒绝；停止服务 | **必须 fail-stop**；重启通过 WAL（+Snapshot）重放恢复 |

> 说明：`OrderRejected`（如市价单流动性不足）是计划阶段确定的**正常订单级领域事件**，不是“WAL 前业务校验失败”：它会进入 EventBatch 并走 WAL 持久化流程；其后的失败按上述阶段规则处理。普通业务校验失败绝不能定义成 Engine 停机；WAL 持久化后的提交故障绝不能被当作普通业务错误处理，也禁止使用 recover 将其包装为普通业务拒绝。

---

## 1. 当前模型问题

### 1.1 Order 模型【现状】

`orderbook/orderbook.go:20-26`：

```go
type Order struct {
    Id        int64
    Size      float64 // 剩余未成交数量（原地修改）
    Bid       bool
    Limit     *Limit
    Timestamp int64
}
```

问题：

1. **缺少业务身份字段**：无 `Market`、`OrderType`、`ClientOrderID`；`Order` 自身不携带价格（价格在 `Limit.Price` 中）；没有明确 `Side` 枚举（仅 `Bid bool`）。
2. **没有原始数量与累计成交量**：只有 `Size` 剩余量，`fillOrder` 直接扣减（`orderbook/orderbook.go:161-169`）；无法区分原始委托 10 成交 3 与原始委托 7，也不能审计部分成交/撤单时的已成交量。
3. **没有状态字段**：仅用 `Size == 0` 判断成交（`IsFilled` `:33-36`）；无法表达 `NEW / OPEN / PARTIALLY_FILLED / FILLED / CANCELED / REJECTED`；撤单删除后订单记录消失。
4. **没有版本号**：无法防止重复/乱序事件重复修改订单，也无法做基于版本的一致性校验。
5. **时间仅用于 FIFO 且排序不确定**：`Timestamp = time.Now().UnixMilli()`（`:39-48`）用于 FIFO；`Orders.Less` 只比较毫秒时间（`:63-66`），`sort.Sort` 非稳定（`:110`），同毫秒并列顺序不确定。
6. **OrderID 不可靠**：`rand.Intn(1000000)`（`:41-42`），非单调、空间小、可能碰撞；碰撞会覆盖 `ob.Orders[o.Id]`（`:316`）。
7. **市价单无持久身份**：Engine 为市价单创建临时 `orderbook.NewOrder` 并调用 `PlaceMarketOrder`（`engine/engine.go:197-212`），taker 从不进入 `ob.Orders`；成交后订单对象被丢弃，无 taker 订单记录。
8. **已成交挂单残留索引**：`Limit.Fill` 通过 `DeleteOrder` 移出档位（`orderbook/orderbook.go:137-139`、`:93-111`），但不会从 `ob.Orders` 删除；已成交订单留下 `Limit == nil` 记录；Engine 撤单仅以 `order.Limit == nil` 判不存在（`engine/engine.go:224-227`）。
9. **输入无合法性校验**：Handler 只校验 JSON 与订单类型（`main.go:84-97`）；Engine/Orderbook 未校验 `Size <= 0`、`Price <= 0`、非有限浮点等。
10. **没有持久化、幂等、事件与序号分层**：当前 `Engine.seq` 是成功命令计数（含查询），重启归零；无 WAL/Snapshot/领域事件（`engine/engine.go:145-152`、`:113-124`）。当前无 CommandRejected/OrderRejected 语义区分。
11. **HTTP 输入经 `float64` 解码丢失原始十进制文本**：`main.go:84-89` 将 JSON 解码到 `PlaceOrderReq` 的 `float64` 字段（`main.go:59-65`），原始数字文本无法保留，可能掩盖客户端超精度输入；目标设计要求实现阶段改用 `json.Decoder.UseNumber()`/原始十进制文本精确解析（见 §2.3.2），本次不修改代码。

### 1.2 Trade 模型【现状】

`orderbook/orderbook.go:11-17` 的 `Match` 只是撮合返回值：

```go
type Match struct {
    Ask        *Order
    Bid        *Order
    SizeFilled float64
    Price      float64
}
```

问题：只有内存指针，没有稳定 `TradeID`、`Market`、`TakerOrderID`、`MakerOrderID`、`EventSequence`、独立 `Timestamp`；Engine 仅将 match 转为 HTTP 摘要 `MatchedOrder{ID, Price, Size}`（`engine/engine.go:197-212`、`main.go:124-135`）；成交事实未持久化；不区分 taker/maker 角色。

### 1.3 Orderbook 结构与撮合行为【现状】

- `Orderbook`（`:229-237`）：`asks`/`bids []*Limit`、`AskLimits`/`BidLimits map[float64]*Limit`、`Orders map[int64]*Order`。
- `Limit`（`:68-77`）：`Price`、`Orders`、`TotalVolume`。
- **限价单**：`PlaceLimitOrder` 只挂入档位和 `Orders`（`:296-319`），**不进行任何撮合**（本事实保持不变，futures 设计不得假定已支持限价立即撮合）。
- **市价单**：`PlaceMarketOrder`（`:251-292`）先检查对手盘总量，不足则 `panic`（`:256-259`、`:274-277`），Engine `execute` 的 recover 统一包装为 `ErrInsufficientLiquidity`（`engine/engine.go:154-163`）；通过后按 `Asks()`/`Bids()` 价格优先逐档 `Limit.Fill`，每档内按 `Limit.Orders` 顺序 `fillOrder`；taker 完全成交后 `break`（阶段 1 修复）；每个 `Match` 对应一次 taker-maker 撮合。
- 每次撮合**立即修改 live Orderbook**：`fillOrder` 改双方 `Size`（`:161-169`）、`Fill` 扣减 `TotalVolume`（`:126`）、满单 `DeleteOrder`（`:137-139`）、空档 `clearLimit`（`:265-268`、`:283-287`、`:323-341`）。
- **原始状态 vs 派生数据**：
  - 原始业务状态应包含：订单身份/方向/类型/市场/价格/原始量/剩余量/累计成交量/状态/版本/时间/同档优先级、成交账本。
  - 派生可重建：`Limit.TotalVolume`、`asks`/`bids` 顺序与集合、`AskLimits`/`BidLimits`、`ob.Orders` 索引、总买卖量。
  - 当前 `ob.Orders` 未清理已成交订单，`TotalVolume` 增量维护；本次设计以订单记录 + 成交账本为权威原始状态，档位/索引为 ApplyBatch 同步维护的投影。

---

## 2. 推荐 Order 模型

### 2.1 字段定义【建议】

```go
type Side uint8        // BID / ASK
type OrderType uint8   // LIMIT / MARKET
type OrderStatus uint8 // NEW / OPEN / PARTIALLY_FILLED / FILLED / CANCELED / REJECTED

type PriceTicks int64 // 定点价格整数（单位最小价格 tick）
type QtyUnits int64   // 定点数量整数（单位最小数量 unit）

type Order struct {
    OrderID       uint64      // 全局单调唯一，持久化分配
    ClientOrderID string      // 可选：客户端订单关联 ID；仅用于关联，不足以单独恢复幂等结果
    Market        string      // 市场标识，如 "ETH"
    Side          Side        // BID / ASK
    OrderType     OrderType   // LIMIT / MARKET
    Price         PriceTicks  // 价格（最小价格 tick）；MARKET=0
    OriginalSize  QtyUnits    // 初始委托量（>0）
    RemainingSize QtyUnits    // 当前仍可成交数量
    FilledSize    QtyUnits    // 累计成交数量
    CanceledSize  QtyUnits    // CANCELED 时的撤销量；其他状态为 0（亦可由 Original-Filled 推导用于校验）
    Status        OrderStatus // 生命周期状态
    Version       uint64      // 订单版本号，新记录为 1，每次状态事件递增 +1
    CreatedAt     int64       // Unix 毫秒墙钟
    UpdatedAt     int64       // 最近一次状态/数量变更 Unix 毫秒墙钟

    // 建议补充字段（当前需求列表之外，但为确定性重放/恢复所必需或强烈建议）
    PlacementSeq  uint64      // 入簿优先级序列（FIFO tie-breaker），挂单时分配
    LastTradeID   uint64      // 可选：最近成交 ID（由事件重建）
    LastEventSeq  uint64      // 可选：最近作用于该订单的 EventSequence（审计/校验）
}
```

字段调整说明：

| 字段 | 说明与调整依据 |
|---|---|
| `OrderID` | 建议 `uint64` 单调递增（当前 `int64` 随机）。HTTP 现有路径参数 `id` 用 `int64` 解析（`main.go:201`），API 映射需统一类型/范围校验（【待确认】）。 |
| `Market` | 当前 `Order` 无市场字段；持久化/重建必须显式携带。 |
| `Side` / `OrderType` | 当前用 `Bid bool` 且 LIMIT/MARKET 仅存在于 `engine.PlaceOrderArgs`；订单记录需固化类型/方向。 |
| `Price` | LIMIT 必须合法正价格 tick 且满足 `TickSize`；MARKET 存 0 并由 `OrderType` 区分（也可考虑可选指针，【待确认】）。 |
| `OriginalSize` / `RemainingSize` / `FilledSize` / `CanceledSize` | 当前只有 `Size`；四字段固化用于数量守恒与审计。`CanceledSize` 可推导，但显式保存便于快照/Apply 校验。 |
| `Status` | 当前无状态；新增显式状态机见 §4。 |
| `Version` | 新增；`OrderAccepted`/`OrderRejected` 创建记录时 Version=1；后续 `OrderOpened`、`OrderPartiallyFilled`、`OrderFilled`、`OrderCanceled` 每次更新 Version+1；`TradeExecuted` **不改变 Version**（见 §5/§6）。 |
| `CreatedAt` / `UpdatedAt` | Unix 毫秒墙钟，仅时间信息；顺序不依赖墙钟（使用 `PlacementSeq`、`EventSequence`）。 |
| `PlacementSeq` | 替代同毫秒 `Timestamp` 作为唯一 FIFO tie-breaker；Engine 在入簿（`OrderOpened`）时分配单调序号，恢复不得重新生成。 |
| `ClientOrderID` | 用于关联与幂等查找；**不得仅凭 `clientOrderID` 恢复完整幂等结果**，完整结果见 §9 `IdempotencyResult` 持久化。（是否所有订单必填见 §12） |
| `LastTradeID` / `LastEventSeq` | 可选审计字段；`Version` 与事件序列为校验依据。 |

### 2.2 状态与数量不变量【建议】

- `NEW`（`OrderAccepted` 创建）：`FilledSize=0`、`RemainingSize=OriginalSize>0`、`CanceledSize=0`、`Version=1`。
- `OPEN`：`FilledSize=0`、`RemainingSize=OriginalSize>0`、`CanceledSize=0`、`Version` 为 Open 后版本。
- `PARTIALLY_FILLED`：`FilledSize>0`、`RemainingSize>0`、`OriginalSize = FilledSize + RemainingSize`、`CanceledSize=0`。
- `FILLED`：`FilledSize=OriginalSize`、`RemainingSize=0`、`CanceledSize=0`。
- `CANCELED`：`RemainingSize=0`、`CanceledSize>0`、`OriginalSize = FilledSize + CanceledSize`（`FilledSize` 可 0）。
- `REJECTED`（由 `OrderRejected` 创建，**存在订单记录**）：`OriginalSize=请求数量>0`、`FilledSize=0`、`RemainingSize=0`、`CanceledSize=0`、`Version=1`；不进入订单簿、不参与在簿总量守恒；`OriginalSize` 保留用于审计/幂等结果追溯。
- 对已进入撮合/挂簿的订单（NEW/OPEN/PARTIALLY_FILLED/FILLED/CANCELED）始终遵守上述对应等式；新订单创建 `Version=1`。

### 2.3 价格与数量精度方案【建议 + 待确认】

| 方案 | 优点 | 缺点 | 适用性 |
|---|---|---|---|
| **整数定点数（推荐）**：`PriceTicks int64`、`QtyUnits int64` + 市场配置 `PriceScale/QtyScale/TickSize/LotSize` | 无浮点舍入；数量守恒可精确校验；排序/比较/摘要/重放完全确定；适合成交与账本 | 需 HTTP 入口严格转换与精度/溢出校验；需确定各市场精度参数；现有 API 输出转换 | 长期推荐；持久化/事件/Apply 核心采用定点 |
| **保留 `float64`** | 与当前 `orderbook`、HTTP JSON 完全兼容、零迁移成本 | 0.1+0.2 等舍入误差；总量守恒需容差；运算顺序可能造成差异；**JSON 解码成 float64 后原始十进制文本已丢失，无法发现客户端原始超精度输入**；不适合作为持久化权威 | **不采用**（目标设计明确不保留 float64 输入兼容路径，统一十进制精确解析，见 §2.3.2） |

#### 2.3.1 四个精度概念的定义【建议】

所有市场精度参数**具体数值尚未确定，列为【待确认】事项，本报告不设定任何交易所规则**。关系与转换定义如下：

| 名称 | 定义 | 转换/约束 |
|---|---|---|
| `PriceScale` | 每 1 个真实价格单位对应的最小价格单位（price tick）数量；正整数（数值待确认） | `priceReal = priceTicks / PriceScale`；`priceTicks = priceReal × PriceScale`（必须精确整数） |
| `QtyScale` | 每 1 个真实数量单位对应的最小数量单位（quantity unit）数量；正整数（数值待确认） | `qtyReal = qtyUnits / QtyScale`；`qtyUnits = qtyReal × QtyScale`（必须精确整数） |
| `TickSize` | 最小可交易价格步长，用 **price tick 数**表示的正整数（即允许的 `PriceTicks` 必须是 `TickSize` 的正整数倍） | 当 `TickSize > 1` 时，价格粒度比 `PriceScale` 更粗；`PriceTicks > 0 && PriceTicks % TickSize == 0`；`tickSizeReal = TickSize / PriceScale` |
| `LotSize` | 最小可交易数量步长，用 **quantity unit 数**表示的正整数（即允许的 `QtyUnits` 必须是 `LotSize` 的正整数倍） | 当 `LotSize > 1` 时，数量粒度比 `QtyScale` 更粗；`QtyUnits > 0 && QtyUnits % LotSize == 0`；`lotSizeReal = LotSize / QtyScale` |

关系总结：`PriceScale`/`QtyScale` 决定存储的分辨率（每真实单位多少整数最小单位）；`TickSize`/`LotSize` 决定业务允许的最小步长（以最小单位计）；二者可相等（如 `TickSize=1`）也可不同。价格/数量运算全部使用 `PriceTicks`/`QtyUnits` 的整数加减乘除（除法仅用于校验/换算输出，不产生内部小数）。

#### 2.3.2 HTTP JSON 十进制精确解析到内部定点（禁止 `float64` 兼容路径）【建议，已锁定原则】

**最终原则：输入是什么十进制数，就按这个十进制数精确校验和转换；不接受任何精度损失；不做四舍五入、截断或静默修正，不提供旧 `float64` 输入兼容分支。**

1. **输入解析（强制）**：
   - HTTP JSON 解码边界**必须**使用 `json.Decoder.UseNumber()`（或等效的原始数字文本解析方式），将 JSON 数字保留为 `json.Number`/原始十进制字符串，**不得先将请求中的价格/数量解码为 `float64` 再转换**。
   - 目标实现阶段必须同步调整 HTTP 请求解析层（`main.go` 当前将请求解码到 `float64` 字段属于【现状】，本设计阶段不修改代码；实现阶段应改为 `UseNumber()`/原始文本路径并构造定点字段，保持对外 JSON 字段名/结构不变）。
   - 明确禁止使用 `strconv.ParseFloat` → `strconv.FormatFloat` → `big.Rat` 的 `float64` 往返路径；该路径只能看到解码后的浮点最短十进制表示，**不能恢复客户端原始提交的十进制文本**，无法发现原始超精度输入（例如 `0.10000000000000001` 解码成 float64 后可能变成 `0.1`），不得将其描述为“严格兼容转换”或“可识别原始精度”。
2. **精确十进制 → 定点整数转换算法**：
   - 从 `json.Number`/原始文本解析十进制数字语法（符号、十进制整数/小数位、可选的 10 的幂指数），保持原始十进制有效数字；不经过任何二进制浮点。
   - 对价格/数量分别计算 `scaled = decimalValue × PriceScale`（数量同理 `× QtyScale`）；通过十进制整数/有理数运算判断结果是否为整数：
     - 若乘法/移位后仍含非零小数位（超出 scale 允许的十进制精度）→ **拒绝（`INVALID_PRECISION`/CommandRejected）**，不做任何舍入/截断；
     - 转换结果为整数后检查 `> 0`（LIMIT 价格必须 >0；数量必须 >0）、不超过该市场允许的最大 ticks/units（防 `int64` 溢出，使用 `big.Int`/checked 运算，溢出即拒绝，不回绕）；
     - 检查 `PriceTicks % TickSize == 0`，否则拒绝（`INVALID_PRICE_STEP`）；检查 `QtyUnits % LotSize == 0`，否则拒绝（`INVALID_LOT_SIZE`）。
   - 语法非法、空/缺失、负值/零值、超出精度、超出步长、溢出、无法解析 → `CommandRejected`，不分配 OrderID、不写 WAL、不修改状态；标准 JSON 已拒绝 NaN/Inf 字面量，若上游有其他文本入口仍需显式拒绝非数字/非有限形式（`NON_FINITE`）。
   - 示例说明（不设定具体市场规则，仅为校验语义）：若某市场 `PriceScale` 允许的小数位数不足，客户端提交 `"0.10000000000000001"` 必须因超出允许精度被拒绝，即使它转成 `float64` 后会显示/舍入成 `0.1`；保留原始十进制是识别该问题的必要条件。
3. **输出转换**：内部定点整数按十进制位移精确格式化（禁止经过 `float64` 造成二次精度损失）；是否以 JSON 字符串/数字输出、具体保留小数格式属【待确认】，本阶段不改变现有 API 字段结构。
4. **具体市场精度配置**：`PriceScale/QtyScale/TickSize/LotSize` 以及每市场最大价格/数量、支持的精度尚未确定，全部列为【待确认】；实现前必须由市场规则配置提供，代码不得硬编码为某个交易所规则。本次仅修订设计，不修改 HTTP API 或代码。

---

## 3. 推荐 Trade 模型

### 3.1 字段定义【建议】

```go
type Trade struct {
    TradeID       uint64 // 全局单调唯一成交 ID
    Market        string
    TakerOrderID  uint64
    MakerOrderID  uint64
    Price         PriceTicks // 成交价（定点）；当前实现取 maker 所在档位价格
    Size          QtyUnits   // 本次成交量（>0）
    EventSequence uint64     // 对应 TradeExecuted 事件的全局事件序号
    Timestamp     int64      // Unix 毫秒墙钟

    // 建议补充字段：角色与版本前置条件审计
    TakerSide            Side   // 主动方方向（BID/ASK）
    MakerSide            Side   // 被动方方向（与 TakerSide 相反）
    TakerVersionBefore   uint64 // 成交前 taker 订单版本（对应 ExpectedTakerVersion）
    MakerVersionBefore   uint64 // 成交前 maker 订单版本（对应 ExpectedMakerVersion）
    CommandSequence      uint64 // 产生该成交的命令序号（可选，关联批次）
}
```

- 必需字段按要求全部保留；`TakerSide/MakerSide` 显式保存方向；`TakerVersionBefore/MakerVersionBefore` 源自 `TradeExecuted.ExpectedTakerVersion/ExpectedMakerVersion`，便于对账/排查（不是版本更新的依据，Apply 依据事件字段校验）。
- `Timestamp` 为 Unix 毫秒；顺序由 `TradeID/EventSequence` 决定，不依赖墙钟。
- `Trade` 是事件/账本投影；权威事件为 `TradeExecuted`（含 `ExpectedTakerVersion/ExpectedMakerVersion`，见 §5）。

**Trade 领域模型字段 ↔ `TradeExecuted` 事件字段映射（固定，不得混用为其他语义）：**

| Trade 领域模型字段（§3.1） | TradeExecuted 事件字段（§5.3） | 一致性要求/说明 |
|---|---|---|
| `Trade.TradeID` | `tradeID` | 同一笔成交的唯一成交 ID；与事件一致 |
| `Trade.Market` | `market`（事件信封） | 必须等于 taker/maker 双方的 `Market` |
| `Trade.TakerOrderID` | `takerOrderID` | 主动方订单 ID |
| `Trade.MakerOrderID` | `makerOrderID` | 被动方（挂单）订单 ID |
| `Trade.Price` | `price` | 成交价（定点）；当前撮合规则下等于 maker 挂单价格/档位价格 |
| **`Trade.Size`** | **`quantity`** | **本次成交量**；`Trade.Size == TradeExecuted.quantity`（事件载荷使用 `quantity`，领域账本记录使用 `Size`，二者是同一数值，下文规则按此映射引用） |
| `Trade.EventSequence` | `eventSeq`（事件信封） | 必须等于产生该 Trade 的 `TradeExecuted` 事件序号 |
| `Trade.Timestamp` | `timestamp`（事件信封） | Unix 毫秒；必须与事件时间一致 |
| `Trade.TakerSide` | `takerSide` | 必须等于 taker 订单 `Side` |
| `Trade.MakerSide` | `makerSide` | 必须等于 maker 订单 `Side`，且与 `TakerSide` 相反 |
| `Trade.TakerVersionBefore` | `expectedTakerVersion` | 成交前 taker 订单 Version；必须等于 Apply 校验时 taker 当前 Version |
| `Trade.MakerVersionBefore` | `expectedMakerVersion` | 成交前 maker 订单 Version；必须等于 Apply 校验时 maker 当前 Version |
| `Trade.CommandSequence` | `commandSequence`/批次关联（可选） | 产生该成交的命令序号（可选审计字段） |

- 创建 `Trade` 记录时必须严格按本表从 `TradeExecuted` 事件映射并校验上述等式；§6.3/§6.4/§7.3 中凡涉及数量/价格/成交关联校验均以本表映射为准：
  - 事件字段写作 `TradeExecuted.quantity`，领域模型字段写作 `Trade.Size`；
  - `fillSize` 是订单状态事件（`OrderPartiallyFilled/OrderFilled`）的本笔成交量，必须同时等于对应 `TradeExecuted.quantity` 与 `Trade.Size`；
  - 不得把 `Trade.Size` 误解为累计成交量，也不得把 `TradeExecuted.quantity` 当作累计量。

### 3.2 一订单跨多个档位/多个对手方时的 Trade 生成【建议】

- 当前撮合语义：一次 `fillOrder(restingMaker, taker)` 产生一次成交（`orderbook/orderbook.go:146-177`）；taker 跨多档时 `PlaceMarketOrder` 逐档 `Limit.Fill`，每档内逐 maker 产生 `Match`（`:251-292`）。多档只是同一条 taker 连续与多个 maker 成交。
- 建议：**每一对 `(takerOrderID, makerOrderID)` 的单次撮合生成且仅生成一条 `TradeExecuted` 事件与一条 `Trade` 记录**，对应唯一 `TradeID`；同档多个 maker 各自一条 Trade；成交顺序严格：
  1. 价格优先（买单取最低卖价、卖单取最高买价）；
  2. 同档按 `PlacementSeq`（确定性 FIFO）；
  3. 同一 taker 命令内按实际撮合顺序连续分配 `TradeID` 与 `EventSequence`。
- 不合并跨档成交为聚合 Trade；HTTP `matches` 仍按每条成交摘要返回（`main.go:124-135`），内部事实为 N 条 Trade/事件。

---

## 4. 订单状态机（OrderStatus）

### 4.1 状态与合法转换【建议】

```mermaid
stateDiagram-v2
  [*] --> NEW
  NEW --> OPEN: OrderOpened
  NEW --> PARTIALLY_FILLED: TradeExecuted + OrderPartiallyFilled
  NEW --> FILLED: TradeExecuted + OrderFilled
  NEW --> REJECTED: OrderRejected
  OPEN --> PARTIALLY_FILLED: trade
  OPEN --> FILLED: trade
  OPEN --> CANCELED: OrderCanceled
  PARTIALLY_FILLED --> PARTIALLY_FILLED: additional fill / Version++
  PARTIALLY_FILLED --> FILLED: final fill
  PARTIALLY_FILLED --> CANCELED: cancel remainder
  FILLED --> [*]
  CANCELED --> [*]
  REJECTED --> [*]

```

| 当前状态 | 允许目标状态 | 触发事件/条件 | 备注 |
|---|---|---|---|
| `NEW` | `OPEN` | `OrderOpened` | 当前仅 LIMIT 挂单；分配 `PlacementSeq`，入簿；目标版本 Version=当前+1 |
| `NEW` | `PARTIALLY_FILLED` | `TradeExecuted` + `OrderPartiallyFilled` | 市价单多笔成交的中间事件流（taker 首次成交后剩余 >0）；当前市价单最终仍会继续成交至 FILLED |
| `NEW` | `FILLED` | `TradeExecuted` + `OrderFilled` | 单笔完全成交；或市价单批次最后一笔从 PARTIALLY_FILLED → FILLED |
| `NEW` | `REJECTED` | `OrderRejected` | 订单级拒绝（如流动性不足）；**仅产生 OrderRejected 事件并创建 REJECTED 记录，不产生 OrderAccepted**；`NEW` 为命令暂存/候选状态 |
| `OPEN` | `PARTIALLY_FILLED` | `TradeExecuted` + `OrderPartiallyFilled` | 挂单被部分成交，仍在簿中 |
| `OPEN` | `FILLED` | `TradeExecuted` + `OrderFilled` | 挂单一次被完全成交，移出订单簿 |
| `OPEN` | `CANCELED` | `OrderCanceled` | 撤单成功，移出订单簿 |
| `PARTIALLY_FILLED` | `PARTIALLY_FILLED` | `OrderPartiallyFilled` | 合法自转换：再次部分成交，数量增加、Version+1 |
| `PARTIALLY_FILLED` | `FILLED` | `TradeExecuted` + `OrderFilled` | 剩余量全部成交，移出订单簿 |
| `PARTIALLY_FILLED` | `CANCELED` | `OrderCanceled` | 撤销剩余量，保留累计成交，移出订单簿 |
| `FILLED` | — | 无 | **终态**；拒绝后续事件/撤单 |
| `CANCELED` | — | 无 | **终态**；拒绝后续事件/撤单 |
| `REJECTED` | — | 无 | **终态**；从未入簿/无成交；拒绝后续事件 |

**非法转换示例**（Apply 返回错误，不修改状态）：`OPEN → OPEN` 状态事件、`NEW → CANCELED`（本阶段不允许，撤单仅对 OPEN/PARTIALLY_FILLED）、`PARTIALLY_FILLED → OPEN`、`FILLED → CANCELED`、`CANCELED → FILLED`、`REJECTED → OPEN`、`OPEN → FILLED` 无对应 Trade 事件等。

### 4.2 关键规则

1. **允许撤单的状态**：仅 `OPEN` 与 `PARTIALLY_FILLED`。`NEW`（命令暂存/未入簿）不开放撤单；`FILLED`、`CANCELED`、`REJECTED` 终态不允许。当前实现：Engine 查 `ob.Orders[id]` 且 `Limit != nil`（`engine/engine.go:224-227`）；未来应按状态机显式判断终态并返回统一 CommandRejected/幂等结果（【待确认】HTTP 语义）。
2. **终态**：`FILLED`、`CANCELED`、`REJECTED` 为终态，永不再有状态变更事件。
3. **市价单流动性不足**：
   - 【现状】`PlaceMarketOrder` 在循环撮合前检查总对手量，不足 `panic`，Engine recover 转 `ErrInsufficientLiquidity`，不产生任何成交、订单簿不变、Sequence 不增加（`orderbook/orderbook.go:254-259`、`engine/engine.go:154-163`）。
   - 【建议】保持“流动性不足整单不成交”语义；改为在命令通过参数/市场校验并分配 OrderID 后，生成 **`OrderRejected`（`reason=INSUFFICIENT_LIQUIDITY`）**，创建 REJECTED 终态记录（Version=1），不产生 OrderAccepted/Trade/OrderOpened，不改订单簿；写入 WAL（含幂等元数据，如有关键）。不 panic。
4. **市价单状态**：不进入 `OPEN`、不可撤单；成功路径 `NEW → (PARTIALLY_FILLED 中间事件) → FILLED`，流动性不足路径 `NEW → REJECTED`（仅 OrderRejected 事件）。
5. **限价单**：【现状】创建即挂簿，`NEW → OPEN`，当前不支持限价立即撮合；未来若增加交叉撮合，需另行定义事件顺序与剩余状态（本阶段不得视为已有功能）。
6. **重复撤单/终态撤单**：不产生新 Domain Event/WAL；无幂等命中时按 CommandRejected 返回错误（当前 HTTP 400 `order not found`）；带幂等键且同 key 同参数重试返回首次结果；撤单已 CANCELED 是否改为幂等成功见【待确认】。
7. **OrderVersion 与状态机**：`OrderAccepted`/`OrderRejected` 创建记录 Version=1；`OrderOpened`/`OrderPartiallyFilled`/`OrderFilled`/`OrderCanceled` 各自递增 Version+1；`TradeExecuted` 不改 Version/Status，仅通过 `ExpectedTakerVersion/ExpectedMakerVersion` 校验前置版本（§5、§6）。

---

## 5. Domain Event 定义

### 5.1 拒绝语义（全文统一）

| 类别 | 定义 | 是否订单记录 | 是否分配 OrderID | 是否写 WAL/EventBatch | 是否分配 EventSeq/WALSeq | 典型原因 | 返回方式 |
|---|---|---|---|---|---|---|---|
| **CommandRejected** | 命令级拒绝；命令未通过传输/参数/命令域校验或被幂等冲突拦截；无订单状态变化 | **否**（不创建订单记录） | **否** | **否**（v1 不持久化；不进入 DomainEvent 批次） | **否** | JSON/字段非法、无效订单类型、市场不存在、`Size<=0`、LIMIT `Price<=0`、精度超限/非 tick/lot 倍数、溢出、NaN/Inf、幂等冲突、撤单订单不存在/不可撤/重复终态无 key | 命令错误/现有 HTTP 错误响应（格式不变）；可记录非 WAL 的轻量诊断日志（不含敏感正文） |
| **OrderRejected** | 订单级拒绝；已通过命令级校验并分配 OrderID，形成 REJECTED 终态订单记录 | **是**（Status=REJECTED、Version=1、OriginalSize=请求量、Filled/Remaining/Canceled=0，不入簿） | **是** | **是**（作为 `OrderRejected` DomainEvent 写入 EventBatch/WAL；带幂等键则含 IdempotencyResult） | **是** | 市价单流动性不足 `INSUFFICIENT_LIQUIDITY`（以及未来明确的订单级风控拒绝） | 通过 Reply 返回与当前语义等价的错误结果；事件持久化可审计/幂等重试 |

**关于 `CommandRejected` 是否作为事件持久化——评估结论【建议】：**

- 评估：将参数错误/未知市场/幂等冲突写入 WAL 会带来 (1) 无任何状态变化却消耗 WAL/序号；(2) 恶意/错误请求可放大日志体积（WAL DoS）；(3) 需额外记录无效请求原文/参数与审计保留策略；(4) 幂等冲突已由既有幂等记录表达，无需新事件。
- **v1 结论**：`CommandRejected` 作为**命令结果/错误分类**（可在类型系统中定义，不在 `DomainEvent` 联合体与 EventBatch 中，不写入 WAL、不分配序号/OrderID/订单记录）。未来若合规审计需要，可另设独立审计记录类型/采样策略，需单独评审，不得混入业务状态事件。
- **哪些拒绝进入 WAL**：仅 `OrderRejected`（以及带幂等结果的需要持久化的拒绝，与 EventBatch 同记录）；**哪些不写 WAL**：所有 CommandRejected（参数/市场/精度/溢出/幂等冲突/撤单不存在/终态无 key）和查询、幂等命中重试。

### 5.2 事件职责划分【建议】

为避免 `TradeExecuted` 与 `OrderPartiallyFilled/OrderFilled` 重复扣减，固定职责边界：

- `OrderAccepted`：创建正常订单记录（NEW，Version=1，数量初始化）。
- `OrderRejected`：订单级拒绝；Apply 创建 REJECTED 终态订单记录（Version=1），无 Trade/入簿；**与 `OrderAccepted` 不共存于同一订单**（一个订单要么 Accepted 正常流程，要么仅 OrderRejected 终态）。
- `OrderOpened`：挂单入簿（NEW→OPEN，设置 `placementSeq`、档位与 `TotalVolume += remaining`，Version+1）。
- `TradeExecuted`：**唯一修改成交数量与成交账本的事件**：校验双方订单存在/状态可成交/`ExpectedTakerVersion/ExpectedMakerVersion`；扣减双方 `RemainingSize`、增加双方 `FilledSize`、创建 `Trade` 记录、扣减 maker 所在档位 `TotalVolume`；**不改变订单 Status/Version**（留给紧随其后的状态事件）。
- `OrderPartiallyFilled`：校验对应 `TradeExecuted` 已应用、数量一致、订单剩余 >0；更新状态为 `PARTIALLY_FILLED`、Version = 当前+1（若已 PARTIALLY_FILLED 为合法自转换）。
- `OrderFilled`：校验剩余==0、累计成交==OriginalSize；状态→`FILLED`、Version=当前+1；若订单在簿中则移除挂单并清理空档位（不再重复扣减 `TotalVolume`，因 Trade 已扣；仅移除结构）。
- `OrderCanceled`：校验当前 OPEN/PARTIALLY_FILLED、撤销量==当前剩余量；状态→`CANCELED`、Remaining=0、CanceledSize=撤销量、Version=当前+1、扣减/移除档位 `TotalVolume` 与空档位清理。
- `OrderRejected`：创建 REJECTED 记录（Version=1），不入簿、不改档位。

### 5.3 事件清单与字段定义

所有持久化 DomainEvent 共享信封字段（v1）：`eventSeq: uint64`（全局 EventSequence）、`eventType`、`schemaVersion: 1`、`timestamp: int64`（Unix 毫秒）、`market: string`。以下列 payload 必需/可选字段：

| 事件 | 触发条件 | 必需字段（除信封） | 可选字段 | 关联订单/交易 | 价格与数量 | 顺序/约束 |
|---|---|---|---|---|---|---|
| **OrderAccepted** | 下单通过传输/命令级参数校验与幂等查重，进入正常撮合/挂单流程；创建订单记录 | `orderID`, `side`, `orderType`, `originalSize`, `orderVersion(=1)`；LIMIT 时 `price` | `clientOrderID`, `requestID` | `orderID` | `originalSize > 0`；LIMIT `price > 0`；MARKET `price=0/缺省` | 该订单首个事件；目标状态 NEW，Version=1；不得与 OrderRejected 共存于同一订单 |
| **OrderRejected** | 订单级拒绝：已通过命令级校验并分配 OrderID，但订单不能进入正常撮合/入簿（当前：市价单流动性不足） | `orderID`, `side`, `orderType`, `originalSize`, `reason`（枚举至少 `INSUFFICIENT_LIQUIDITY`）, `orderVersion(=1)`；LIMIT 可需 `price` | `clientOrderID`, `requestID` | `orderID`；无 `tradeID` | 无成交；`originalSize` 保留请求量；LIMIT `price > 0` | 该订单唯一事件（无 OrderAccepted/Trade/Opened）；Apply 创建 REJECTED 记录；在 EventBatch 中持久化；带幂等键同批写 IdempotencyResult |
| **OrderOpened** | 限价单剩余量挂入订单簿（当前所有新限价单创建即触发，无立即撮合） | `orderID`, `side`, `price`, `remainingSize`, `orderVersion`, `placementSeq` | `clientOrderID` | `orderID`；无 `tradeID` | `remainingSize > 0`；`price > 0` 且等于订单 `Price`/档位 `Price` | 在 OrderAccepted 之后；NEW→OPEN；`orderVersion == currentVersion+1`；Apply 显式设置 `order.Limit` 并登记对应方向档位/簿索引（详见 §6.3） |
| **OrderPartiallyFilled** | 一笔成交后该订单 `remainingSize > 0`（状态进入或维持 PARTIALLY_FILLED） | `orderID`, `tradeID`, `fillSize`, `cumulativeFilledSize`, `remainingSize`, `orderVersion` | `clientOrderID`, `executedPrice` | `orderID` + `tradeID` | `fillSize > 0`；**`fillSize == 对应 TradeExecuted.quantity == 对应 Trade.Size`**（本次成交量；字段映射见 §3.1）；**`cumulativeFilledSize == order.FilledSize`**（当前事件时点累计成交量）；`remainingSize == order.RemainingSize`；`OriginalSize == cumulativeFilledSize + remainingSize` | 在对应 `TradeExecuted` 之后；对应订单各产生一条；maker 先于 taker（固定顺序）；`orderVersion == currentVersion+1`；若订单此前已有成交，须按累计/剩余校验（见 §6.3） |
| **OrderFilled** | 一笔成交后该订单 `remainingSize == 0` | `orderID`, `tradeID`, `fillSize`, `cumulativeFilledSize`, `remainingSize(=0)`, `orderVersion` | `clientOrderID`, `executedPrice` | `orderID` + `tradeID` | `fillSize > 0`；**`fillSize == 对应 TradeExecuted.quantity == 对应 Trade.Size`**（映射见 §3.1）；**`cumulativeFilledSize == order.FilledSize == originalSize`**；`remainingSize == order.RemainingSize == 0` | 在对应 `TradeExecuted` 之后；终态 FILLED；若为在簿挂单移除档位/索引/必要时清空档位；`orderVersion == currentVersion+1` |
| **OrderCanceled** | 撤单成功，当前状态 OPEN/PARTIALLY_FILLED | `orderID`, `canceledSize`, `cumulativeFilledSize`, `remainingSize(=0)`, `orderVersion` | `reason`, `clientOrderID`, `requestID` | `orderID`（无 tradeID） | `canceledSize > 0`；`canceledSize == 撤单前 remainingSize`；`originalSize == cumulativeFilledSize + canceledSize` | 每订单最多一条；终态 CANCELED；移出档位并扣减档位 Volume/清理空档位；`orderVersion == currentVersion+1` |
| **TradeExecuted** | 撮合产生一对 taker-maker 成交（当前每个 `fillOrder` 一次） | `tradeID`, `takerOrderID`, `makerOrderID`, `price`, `quantity`, `takerSide`, `makerSide`, **`expectedTakerVersion`**, **`expectedMakerVersion`** | `commandID`/`requestID`, 双方 `clientOrderID` | `tradeID` + `takerOrderID` + `makerOrderID` | `quantity > 0`；`price > 0`（按定点/市场规则）；`quantity <=` 双方 remaining；`price == maker.Price == maker.Limit.Price`；`event.market == taker.Market == maker.Market`；`takerSide == taker.Side`、`makerSide == maker.Side`、`taker.Side != maker.Side`；`maker` 方向与订单簿一致（taker BID→maker ASK 且位于卖盘；taker ASK→maker BID 且位于买盘）；`Trade` 字段映射见 §3.1 | **唯一经济成交事件**；按价格优先+FIFO 顺序；先于对应订单状态事件；Apply 在修改数量前必须校验双方当前 Version 等于 `expectedTakerVersion`/`expectedMakerVersion` 及上述市场/方向/簿索引/金额规则；**TradeExecuted 不改变双方 Version**；每笔产生唯一 TradeID；校验失败丢弃 working（§6.3） |

**`CommandRejected`（命令结果类型，非持久化 DomainEvent）**：

```go
type CommandRejected struct {
    CommandType string // PLACE_LIMIT / PLACE_MARKET / CANCEL / ...
    Reason      string // INVALID_JSON / INVALID_ORDER_TYPE / MARKET_NOT_FOUND / INVALID_SIZE /
                       // INVALID_PRICE / INVALID_PRECISION / INVALID_PRICE_STEP /
                       // INVALID_LOT_SIZE / OVERFLOW / NON_FINITE /
                       // IDEMPOTENCY_CONFLICT / ORDER_NOT_FOUND / ORDER_NOT_CANCELABLE
    RequestID   string // 可选传输关联
    // 无 OrderID、无 EventSequence/WALSequence、不进入 EventBatch/WAL、不创建订单记录
}
```

- 返回给客户端保持现有 HTTP 错误格式（如 417/400/503 及现有 `msg` 文案；不新增必填字段）。是否在未来输出更细拒绝原因属于 API 演进【待确认】。
- `CommandRejected` 不写入 WAL，不能成为幂等索引记录；若客户端带幂等键但命令级失败（含幂等冲突/参数错误），不创建幂等记录；若命令通过命令级校验但订单级拒绝则走 OrderRejected 并记录幂等结果（如带 key）。

### 5.4 事件产生顺序规则【建议】

- **限价单（当前实现）**：`OrderAccepted → OrderOpened`。
- **市价单成功**：`OrderAccepted → (TradeExecuted → maker 状态事件 → taker 状态事件)* → taker 最终 OrderFilled`。每笔 Trade 后 maker 按剩余是否 >0 发 `OrderPartiallyFilled`/`OrderFilled`，taker 同理；当前预检保证批次末尾 taker 为 FILLED。顺序固定为 maker 先、taker 后。
- **市价单流动性不足**：仅 `OrderRejected`（无 OrderAccepted/Trade/Opened）。
- **撤单成功**：`OrderCanceled`；撤单失败/不存在/终态/重复无幂等命中：CommandRejected，无事件/WAL。
- **挂单被后续 taker 成交**：成交命令产生 `TradeExecuted` + 该挂单填充状态事件；挂单不重复产生 `OrderAccepted`。
- **查询**：不产生事件、不写 WAL、不分配持久化序号。
- 同一命令内事件按“价格优先、同档 FIFO、最优 maker 在前、每条 Trade 后 maker 状态先于 taker 状态”生成；批次内 `EventSequence` 连续。

### 5.5 EventBatch 定义

```go
type EventBatch struct {
    SchemaVersion uint8         // 批次/事件 schema 版本（v1）
    WALSequence   uint64        // WAL 记录级序号，一条记录唯一（候选值写入记录头与载荷）
    CommandSequence uint64      // 持久化命令序号（v1 与 WALSequence 1:1）
    CommandType   string        // PLACE_LIMIT / PLACE_MARKET / CANCEL
    RequestID     string        // 可选关联（HTTP 请求 ID）
    Events        []DomainEvent // 有序事件列表，eventSeq 连续
    Idempotency   *IdempotencyResult // 可选：仅当请求带有效幂等键时存在；与批次同一 WAL 记录持久化
    CreatedAt     int64         // Unix 毫秒
}
```

- **EventBatch 是 WAL 的最小持久化与原子 Apply 单位**；一个状态变更命令产生一个有序事件批次；`WALSequence` 每条记录单调连续；`EventSequence` 在批次内全局连续；`CommandSequence` 与 WAL 记录 1:1（v1）。
- **空事件批次禁止持久化**：
  - 查询 `CmdGetBook`：不生成 EventBatch、不写 WAL、不分配 `WALSequence/EventSequence/CommandSequence`；不进入 Apply。
  - 传输/命令级拒绝（`CommandRejected`）、幂等命中重试、无状态变化的重复撤单：不生成批次、不写 WAL、不分配持久化序号；直接返回错误/历史结果/当前状态（按幂等策略）。
  - 状态变更但无事件不可能正常发生；若实现出现空批次视为内部错误，不写入 WAL。
- 带幂等键的持久化批次（`OrderAccepted/OrderOpened/...` 或 `OrderRejected`）必须把 `Idempotency` 元数据放在同一 EventBatch 载荷中，与事件共享同一 WAL 记录帧和 CRC；不另拆独立物理记录。

---

## 6. Event Apply 规则（重点）

### 6.1 核心接口与职责【建议】

```go
// ApplyBatch 在克隆的 StateStore 上完整执行一批事件；
// 全部成功并通过批次末不变量校验后返回新状态；任何错误返回 error 且不修改原 StateStore。
func (s *StateStore) ApplyBatch(batch EventBatch) (*StateStore, error)
```

- `StateStore` 至少包含：各市场订单表、成交账本（`Trade` 索引）、订单簿投影/档位索引、`LastAppliedEventSeq`、`LastAppliedWALSequence`、ID/序号分配器状态。具体类型实现可在后续步骤确定。
- **Apply 是独立、确定性的状态转移机制**：只消费事件字段与当前克隆状态；**禁止调用撮合算法**（`PlaceMarketOrder`/`Limit.Fill`/`fillOrder` 等），禁止 `time.Now`、随机数、请求上下文、外部 I/O 或依赖当前撮合实现；不根据事件重新撮合，只应用事件中已确定的数量/价格/ID/版本。
- 职责边界固定：`TradeExecuted` 只更新数量（双方 Remaining/Filled）、成交账本、maker 档位 `TotalVolume`；`OrderPartiallyFilled/OrderFilled` 只更新状态与 `OrderVersion`（以及 Filled 时移除在簿挂单/清理空档位）；`OrderOpened` 入簿与 Volume 增加；`OrderCanceled` 状态/Version/移除与 Volume 抵扣；`OrderRejected` 创建终态记录；`TradeExecuted` 不改订单 Version/Status。

### 6.2 ApplyBatch 事务语义（第一版明确采用）【建议】

**采用克隆 StateStore 事务，不采用 live 上逐条修改 + recover 处理半更新：**

1. **克隆**：复制 live `StateStore` 得到 `working`（订单记录深拷贝、档位/索引、成交账本、计数/序号游标）。单写者下只有 Engine goroutine 访问，可在命令间隙安全克隆；实现可先做完整克隆（个人项目状态规模适用）。
2. **完整执行整个 EventBatch**：按顺序在 `working` 上应用 `batch.Events`，允许批次内部出现临时中间状态（见 §6.3），逐事件执行字段/前置版本/状态/数量等校验。
3. **批次结束执行完整不变量校验**：校验全部订单数量守恒/状态一致性、订单簿档位与总量、成交账本、无重复 ID、无悬空索引、所有 `TradeExecuted` 都有对应状态事件且无未完成中间状态（§6.4）、`EventSequence` 连续性/版本最终一致等。
4. **全部成功**：`ApplyBatch` 返回 `working`；在 WAL Append+fsync 成功后，用 `working` **原子替换 live StateStore 指针**。**任何时刻 live StateStore 都不被就地部分修改**。
5. **错误与故障分级处理（统一边界，见 §0.1）**：
   - **WAL 前业务校验失败**（命令级参数/市场/精度/幂等冲突等，发生在进入 EventBatch 持久化前，CommandRejected）：不产生 working 提交/不写 WAL，返回业务错误，**Engine 继续处理后续命令**；
   - **WAL 前内部不变量破坏**（克隆上 `ApplyBatch` 的 Schema/序号/版本/状态转换/数量守恒/Trade 关联错误或 panic）：丢弃 `working` 与候选 ID/序号，live StateStore 完全不变，不写 WAL，不返回成功；按内部故障策略 **fail-stop**；
   - **WAL Append / fsync 失败**：候选不发布，live 不变，不返回成功，**Engine 必须 fail-stop**；
   - **WAL 成功后原子发布 live StateStore 失败/panic 或幂等索引提交异常**：**必须 fail-stop**（不得当作业务错误，不得用 recover 包装），重启从快照+WAL 重放恢复；
   - 恢复阶段 Apply 失败立即中止恢复、不进入 Ready；绝不继续在不一致状态运行。
6. **中间状态不可见**：批次内临时状态只存在于克隆 `working` 中；Engine 单写者串行，查询命令也排在当前命令之后；快照只在命令边界生成；批次结束前不更新幂等索引、不返回 HTTP 响应、不对外暴露任何中间视图。
7. **禁止依赖 recover 做半更新修复**：第一版不采用“在 live StateStore 上逐条修改，遇错靠 recover 回收/忽略”的方案；不得沿用当前 `engine.execute` 的通用 recover 将 Apply 错误包装成普通业务错误（`ErrInsufficientLiquidity`）继续处理命令。

### 6.3 批次内允许的临时状态与事件级校验【建议】

批次内按事件顺序允许存在短暂中间状态，但每个事件仍必须通过自身前置校验：

- `OrderAccepted`：`OrderID` 不存在；创建 `NEW`，`Version=1`，检查 `OriginalSize>0`、LIMIT `Price>0` 且满足定点规则。
- `OrderRejected`：`OrderID` 不存在（正常流程无 OrderAccepted），创建 `REJECTED` 记录，`OriginalSize=请求量>0`，Filled/Remaining/Canceled=0，Version=1，不进入订单簿；若 ID 已存在直接错误。
- `OrderOpened`：
  - 订单存在且 `Status` 允许 NEW、`Version == orderVersion-1`；`remainingSize == order.RemainingSize > 0`；`event.side == order.Side`；`event.price == order.Price`、`order.Price > 0` 且满足 LIMIT 定点/`TickSize` 规则（MARKET 订单不可产生 OrderOpened）；
  - **方向与档位一致性**：`order.Side == BID` 必须使用买盘 `bids`/`BidLimits`；`order.Side == ASK` 必须使用卖盘 `asks`/`AskLimits`；禁止把订单挂入相反方向档位/切片/映射；同一 `Limit` 指针只能归属一个方向；
  - **查找或创建档位 Limit**：按 `(market, side, price)` 在对应方向映射查找；若已存在 `limit = map[price]`，必须满足 `limit.Price == event.price == order.Price`、`limit` 存在于该方向档位切片且切片中的指针与映射一致；若不存在，创建 `Limit{Price: event.price}` 并同步加入对应方向映射与该方向档位切片；禁止悬空引用、重复加入或错指档位；
  - **显式设置 `order.Limit = limit`**：入簿前订单不得已属于任何有效档位或在簿集合中；将 `order` 加入 `limit.Orders`（按 `placementSeq` 维护 FIFO，禁止重复加入/`PlacementSeq` 冲突）；校验 `order.Limit == limit`、`limit.Price == order.Price == event.price`、对应方向 `map[limit.Price] == limit`、`limit` 属于对应方向档位切片、`limit.Orders` 包含该订单及订单方向/档位方向一致；
  - **体积更新**：使用带溢出检查的加法执行 `limit.TotalVolume += remainingSize`（见下方“Limit.TotalVolume 运算统一规则”）；`Status → OPEN`、`Version = orderVersion`；任何校验/运算失败返回错误并丢弃整个 working 克隆（live StateStore 不变，按 §6.2/§0.1 处理）。
- `TradeExecuted`（必须按 §3.1 字段映射创建 Trade）：
  - 两个订单存在（`takerOrderID`/`makerOrderID`）且不是同一订单；**双方属于同一 Market**：`event.market == taker.Market == maker.Market`；**买卖方向相反**：`taker.Side != maker.Side`，且 `event.takerSide == taker.Side`、`event.makerSide == maker.Side`；
  - 版本前置：`ExpectedTakerVersion == taker.Version` 且 `ExpectedMakerVersion == maker.Version`（**修改任何数量之前校验**）；
  - 状态/订单簿：taker 状态允许 `NEW`/`PARTIALLY_FILLED`（市价 taker 不在簿）；maker 必须在簿且状态为 `OPEN`/`PARTIALLY_FILLED`（或未来定义的挂单状态）、`maker.Limit != nil`；**maker 方向与订单簿一致**：
    - `maker.Side == ASK`（此时 `taker.Side == BID`）：maker 必须位于卖盘 `asks`/`AskLimits`，`AskLimits[event.price] == maker.Limit`、`maker.Limit.Price == event.price == maker.Price`、`maker.Limit.Orders` 包含 maker；
    - `maker.Side == BID`（此时 `taker.Side == ASK`）：maker 必须位于买盘 `bids`/`BidLimits`，`BidLimits[event.price] == maker.Limit`、`maker.Limit.Price == event.price == maker.Price`、`maker.Limit.Orders` 包含 maker；
    - 禁止 maker 方向与所在簿/索引/切片方向不一致（如 ASK 挂单出现在买盘）或档位价格与 `maker.Price`/`event.price` 不一致；taker 若处于挂单状态/在簿（未来支持时）也需方向与订单簿一致（当前限价单只挂单不撮合，当前成交 taker 为市价单，不入簿）；
  - 价格与数量：`quantity > 0`、`price > 0` 且满足市场定点/步长规则；`quantity <= taker.RemainingSize` 且 `<= maker.RemainingSize`；当前撮合规则下 `price == maker.Limit.Price == maker.Price`；
  - **Trade 字段与订单一致性**：按 §3.1 映射校验并创建唯一 `TradeID` 的 Trade 记录（若 `TradeID` 已存在 → 错误）：`trade.TradeID == event.tradeID`、`trade.Market == event.market == taker.Market == maker.Market`、`trade.TakerOrderID == takerOrderID`、`trade.MakerOrderID == makerOrderID`、`trade.Price == event.price == maker.Price`、`trade.Size == event.quantity`、`trade.TakerSide == taker.Side`、`trade.MakerSide == maker.Side`、`trade.EventSequence == event.eventSeq`、`trade.Timestamp == event.timestamp`、`trade.TakerVersionBefore == expectedTakerVersion`、`trade.MakerVersionBefore == expectedMakerVersion`；
  - 数量与档位：扣减双方 `RemainingSize`、增加双方 `FilledSize`（带检查整数运算，溢出/负值检查）；`maker.Limit.TotalVolume -= quantity` 必须执行下溢检查（先检查 `TotalVolume >= quantity`，见下方统一规则，不修改 `Limit.Orders` 集合，留待状态事件处理 Filled 移除）；
  - **不改变双方 Status 和 Version**（taker/maker 仍保持交易前状态和版本，直到后续对应状态事件更新；这是批次内部允许的临时中间状态）；任一校验失败立即返回错误并丢弃整个 working 克隆。
- `OrderPartiallyFilled`：
  - 订单存在、对应 `tradeID` 存在且与 `TradeExecuted` 匹配（**`trade.Size == TradeExecuted.quantity == fillSize`**）、`Version == orderVersion-1`、当前状态允许进入/维持 PARTIALLY_FILLED（NEW/OPEN/PARTIALLY_FILLED，按 §4）；
  - **数量校验（已修正；fillSize 为本次成交量，不是累计量）**：
    - `fillSize == 对应 TradeExecuted.quantity == 对应 Trade.Size`（本次单笔成交量，`>0`；按 §3.1 映射）；
    - `cumulativeFilledSize == order.FilledSize`（TradeExecuted 已更新后的当前事件时点累计成交量）；
    - `remainingSize == order.RemainingSize`（且 `order.RemainingSize > 0`）；
    - `OriginalSize == cumulativeFilledSize + remainingSize`；
  - 多笔部分成交示例：原始量 10，此前已成交 3（剩余 7）；本次 `TradeExecuted` 成交量 2 后，订单 `FilledSize=5/RemainingSize=5`；紧随的 `OrderPartiallyFilled` 必须满足 `fillSize=2`、`cumulativeFilledSize=5`、`remainingSize=5`、`10=5+5`；`fillSize=2` 不应等于 `order.FilledSize=5`；第三次成交时同理按本次 Trade 数量与更新后累计/剩余校验；
  - 仅更新 Status→PARTIALLY_FILLED、Version=orderVersion（不改数量）。
- `OrderFilled`：
  - 订单存在、`tradeID` 存在匹配（**`trade.Size == TradeExecuted.quantity == fillSize`**）、当前状态允许（NEW/OPEN/PARTIALLY_FILLED）、`Version==orderVersion-1`；
  - **数量校验**：`fillSize == 对应 TradeExecuted.quantity == 对应 Trade.Size`（`>0`）；`cumulativeFilledSize == order.FilledSize == order.OriginalSize`；`remainingSize == order.RemainingSize == 0`；`OriginalSize == cumulativeFilledSize`；订单此前可已有多次部分成交，本次成交使累计量达到 OriginalSize；
  - 更新 Status→FILLED、Version=orderVersion；若订单在簿中（`Limit != nil`）从档位/索引移除（并置 `order.Limit = nil`，不重复修改 TotalVolume）；若档位 Orders 为空清除档位/价格映射；若订单不在簿（市价 taker）仅更新状态。
- `OrderCanceled`：
  - 订单存在且状态为 OPEN/PARTIALLY_FILLED、`Version==orderVersion-1`；`canceledSize == order.RemainingSize > 0`、`cumulativeFilledSize==order.FilledSize`、`OriginalSize == cumulativeFilledSize + canceledSize`；
  - 更新 Status→CANCELED、RemainingSize=0、CanceledSize=canceledSize、Version=orderVersion；从簿中移除该订单并置 `order.Limit = nil`，将对应档位 `TotalVolume -= canceledSize`（必须按下方统一规则执行下溢检查并扣减，必要时清理空档位）。
- **Limit.TotalVolume 增减操作统一检查规则**（所有事件共用）：
  - `Limit.TotalVolume` 必须使用与非负 `QtyUnits` 相同的定点整数类型/语义，始终保持 `>= 0` 且不超过该类型/市场最大允许值；
  - **增加**（`OrderOpened`：`TotalVolume += remainingSize`）：先校验 `remainingSize > 0`，并以检查运算验证 `oldTotalVolume <= MaxQtyUnits - remainingSize`（防止整数上溢）；溢出返回 `ErrVolumeOverflow`；
  - **减少**（`TradeExecuted` 扣减 maker 档位 `quantity`；`OrderCanceled` 扣减 `canceledSize`）：先校验 `amount > 0` 且 `oldTotalVolume >= amount`（防止整数下溢/产生负值）；否则返回 `ErrVolumeUnderflow`；`OrderFilled` 只移除订单/档位结构，绝不再次扣减 `TotalVolume`；
  - **失败处理**：任何 `Limit.TotalVolume` 上溢、下溢或相关不变量错误都必须立即终止事件/批次应用：**丢弃整个 working 克隆，不修改 live StateStore**；该错误属于内部不变量/数据一致性故障，按 §0.1 内部故障策略 fail-stop（不得当作普通业务拒绝，不得用 recover 包装；未写 WAL，不返回成功）；启动恢复阶段出现则中止恢复不进入 Ready；
  - 批次结束时再次校验每个 `Limit.TotalVolume >= 0` 且 `Limit.TotalVolume == Σ Limit.Orders[i].RemainingSize`（§6.4）。
- 批次结束必须确认没有遗留中间状态：任何已应用 `TradeExecuted` 涉及的双方订单必须在本批次内有相应的 `OrderPartiallyFilled`/`OrderFilled` 状态事件并满足最终数量/状态/Version（当前生成规则保证，若缺失则 ApplyBatch 报错丢弃）；没有订单在界面上呈现“数量已变但状态/Version 未更新”的最终状态；如果未来允许同一交易跨批次中间态（不推荐/不支持），必须另行设计，v1 批次必须自洽完整。

### 6.4 批次结束完整不变量校验【建议】

`ApplyBatch` 在全部事件应用后必须校验（任何一项失败即返回错误、丢弃克隆）：

1. 所有订单：
   - `NEW/OPEN/PARTIALLY_FILLED`：`OriginalSize == FilledSize + RemainingSize`，`FilledSize>=0`、`RemainingSize>0`；`PARTIALLY_FILLED` 时 `FilledSize>0`；
   - `FILLED`：`FilledSize == OriginalSize`、`RemainingSize==0`；`CANCELED`：`OriginalSize == FilledSize + CanceledSize`、`RemainingSize==0`、`CanceledSize>0`；
   - `REJECTED`：`FilledSize==RemainingSize==CanceledSize==0`、`OriginalSize>0`，且不在任何档位/簿索引；
   - `Version` 单调且与当前状态匹配（≥1）；终态订单不在订单簿且 `order.Limit == nil`；在簿订单状态仅 `OPEN/PARTIALLY_FILLED` 且 `order.Limit` 指向正确档位、`RemainingSize>0`。
2. 订单簿投影：
   - 每个 `Limit.TotalVolume == Σ Limit.Orders[i].RemainingSize`，且 `Limit.TotalVolume >= 0`（无上溢/下溢残留）；
   - 每个市场买卖双方总量 == Σ对应档位 `TotalVolume`；
   - **档位价格、订单价格与索引关系**：每个在簿订单 `order.Limit` 必须非 nil，且 `order.Limit.Price == order.Price`、订单方向与档位方向一致（BID 订单在买盘 `bids`/`BidLimits`，ASK 订单在卖盘 `asks`/`AskLimits`）；对应方向映射 `map[limit.Price] == order.Limit`，该 `Limit` 属于对应方向档位切片且 `limit.Orders` 包含该订单；档位 `Limit.Price` 与其中的订单价格、档位侧别一致；同一 `Limit` 指针不同时归属两个方向/重复加入切片；禁止悬空 `order.Limit` 或错误方向索引；
   - 无空档位残留；无重复订单/索引引用；`PlacementSeq` 唯一且排序按（价格优先级，PlacementSeq）确定。
3. 成交账本、事件与最终状态关联（**严格按 §3.1 映射统一命名；严格区分“事件执行时点”与“批次结束时点”的时间语义**）：
   - `TradeID` 唯一，每条 Trade 对应存在的 `TradeExecuted` 且 `Trade.EventSequence == TradeExecuted.eventSeq` 匹配；Trade 领域字段与事件严格按 §3.1 映射一致：`Trade.Market == event.market == taker.Market == maker.Market`、`Trade.TakerOrderID == event.takerOrderID`、`Trade.MakerOrderID == event.makerOrderID`、`Trade.Price == event.price == maker.Price`、**`Trade.Size == event.quantity`**、`Trade.TakerSide == event.takerSide == taker.Side`、`Trade.MakerSide == event.makerSide == maker.Side`、`Trade.TakerVersionBefore == event.expectedTakerVersion`、`Trade.MakerVersionBefore == event.expectedMakerVersion`、`Trade.Timestamp == event.timestamp`；
   - 每个 `TradeExecuted` 双方订单数量变化一致；双方属于同一 Market、Side 相反，maker 位于与自身方向一致的订单簿档位/索引（§6.3）；无未配对状态事件；
   - **每条 `OrderPartiallyFilled`/`OrderFilled` 的 `fillSize == 对应 TradeExecuted.quantity == 对应 Trade.Size`**（本笔成交量；按 §3.1 映射）；逐事件时刻的 `cumulativeFilledSize == 当前事件执行时 order.FilledSize`、`remainingSize == 当前事件执行时 order.RemainingSize`、`OriginalSize == cumulativeFilledSize + remainingSize` 由 §6.3 在对应事件应用时校验，批次末**不得**直接用批次结束时的最终 `order.FilledSize`（或最终 `RemainingSize`）去比较批次中较早事件的 `cumulativeFilledSize`/`remainingSize`（例如同一订单在批次内先部分成交后继续成交/完全成交时，最终 `FilledSize` 一定大于较早事件的累计量，直接比较会误判合法事件不一致）；
   - **批次末最终校验**：每个最终订单自身满足数量守恒（见第 1 项）；每个订单的最终 `Order.FilledSize` 必须等于该订单关联的全部 **`Trade.Size` 之和**（即对应 `TradeExecuted.quantity` 之和；maker 与 taker 角色均计入，按 `TradeID`/订单关联关系汇总，确保每笔成交只计一次且订单累计量无遗漏/无重复）；
   - **如需在批次末再次验证每条事件的累计量/剩余量**：必须按批次内事件顺序和对应 Trade 重建该事件发生时的值，以订单在本批次开始前（或首次相关事件前）的已成交量/剩余量为初值，按事件顺序对每个事件累加其关联 `Trade.Size`（即对应 `TradeExecuted.quantity`）得到 `expectedCumulativeAtEvent` 与 `expectedRemainingAtEvent = OriginalSize - expectedCumulativeAtEvent`（对部分/完全成交事件），要求事件的 `cumulativeFilledSize == expectedCumulativeAtEvent`、`remainingSize == expectedRemainingAtEvent`；重建出的批次末累计量应与最终 `Order.FilledSize` 及全量 `Trade.Size` 汇总一致。**禁止**把最终状态值直接作用到所有历史事件上做比较；`fillSize` 永远是本次成交量，绝不按累计量校验。
4. 序列与版本：
   - 批次 `EventSequence` 连续且 `batch.Events[0].eventSeq == state.LastAppliedEventSeq+1`；事件结束时 `LastAppliedEventSeq` 更新到批次最后一条；`OrderVersion` 全部符合逐事件结果；
   - `OrderID/TradeID/PlacementSeq` 无重复、单调分配与状态元数据一致。
5. 后续 `EventSequence`/`WALSequence`/ID 分配器与已应用事件最大值一致（防止重放后重号/跳号）。

### 6.5 重复 Apply、订单不存在、非法转换、数量不守恒的处理

- **重复/过期事件**：若事件 `eventSeq` 不等于 `LastAppliedEventSeq+1`（或 `<=`）、订单 `orderVersion` 不等于事件预期（`Expected*Version`/`orderVersion-1`）、`OrderID/TradeID` 已存在等 → 返回错误（`ErrDuplicateOrStaleEvent`/`ErrVersionMismatch`/`ErrDuplicateID`）；**在任何数量修改之前校验并拒绝**，不执行扣减。恢复层通过 `eventSeq > snapshot.lastEventSeq` 过滤快照已含事件，WAL 扫描拒绝重复/跳跃；Apply 对非法重复严格报错不静默忽略。
- **订单不存在**：`OrderOpened/OrderPartiallyFilled/OrderFilled/OrderCanceled/TradeExecuted` 引用的订单不存在 → `ErrOrderNotFound`；不自动创建/补齐（`OrderAccepted`/`OrderRejected` 才允许创建记录，且要求 OrderID 未被占用）。
- **非法状态转换**：按 §4 表判定，如终态后事件、PARTIALLY_FILLED→OPEN、无对应 Trade 的 Filled 等 → `ErrIllegalTransition`，状态不变（克隆上）。
- **数量不守恒/负值/溢出**：任何扣减出现负数、成交 `<=0`、`quantity > RemainingSize`、累计/剩余与 Original 不等、订单簿总量不匹配、`Trade.Size != TradeExecuted.quantity`、双方 Market 不同/方向不相反/方向与订单簿不一致 → `ErrConservationViolation`/`ErrInvalidQuantity`/`ErrTradeValidation`；全部整数定点运算，溢出报错不 wrap。
- **Limit.TotalVolume 上溢/下溢**：任何增加/减少违反 §6.3 统一检查规则时返回 `ErrVolumeOverflow`/`ErrVolumeUnderflow`；立即丢弃整个 working 克隆、live StateStore 不变，按 §0.1 内部故障策略 fail-stop（不得当作普通业务拒绝，不得 recover 包装）。
- **Apply 失败后果**：克隆丢弃，原 live StateStore 不变；WAL 前 `ApplyBatch` 内部不变量失败按内部故障策略 fail-stop（不是普通业务拒绝，不得用 recover 包装）；WAL 持久化后发布/提交失败必须 fail-stop（§6.2、§7、§0.1）。恢复中 Apply 失败中止恢复，不进入 Ready。普通业务校验失败在更早的命令级校验阶段返回 CommandRejected，Engine 不应因此停机。

### 6.6 重放确定性

1. 事件包含所有状态字段与 ID（定点价格/数量、方向、类型、市场、版本、序号、时间）；
2. Apply 不调用撮合算法、不读随机/当前时间/外部配置、不依赖 Go map 遍历顺序或不稳定排序；FIFO 顺序由 `PlacementSeq`/事件顺序固定；
3. 定点整数运算精确；浮点不进入持久化/Apply 核心；
4. Event schema 带版本号，Apply 按 `schemaVersion` 支持旧事件或通过离线迁移；历史事件在未来撮合算法修改后仍按事件内容重放（仅生成新事件时使用新算法）。

---

## 7. 撮合与事件生成流程

### 7.1 当前行为事实【现状（不变）】

- `PlaceLimitOrder` 只挂单不撮合（`orderbook/orderbook.go:296-319`）；当前限价单不产生 `TradeExecuted`。
- `PlaceMarketOrder`（`:251-292`）：预检对手盘总量不足 `panic`（`:256-259`、`:274-277`），Engine recover 转为错误（`engine/engine.go:154-163`）；通过后价格优先逐档 `Limit.Fill`，档内 FIFO `fillOrder`，原地改双方 `Size`、扣 `TotalVolume`、满单 `DeleteOrder`、空档 `clearLimit`；taker 完全成交后 break；返回 `[]Match` 由 Engine 转 makerID/price/size 摘要（`engine/engine.go:197-212`）。
- 每笔成交立即修改 live Orderbook；当前无输入校验/无事件生成/无 WAL。

### 7.2 【建议】统一撮合、事件生成与持久化流程

严格采用以下顺序（与候选 ID/序号、WAL、ApplyBatch、幂等提交一致）：

```mermaid
flowchart TD
  H[Decode request with UseNumber and validate exact decimals] --> V[Command validation and idempotency lookup]
  V -->|Invalid request| CR[CommandRejected; no OrderID or WAL]
  V -->|Same key and same hash| HIT[Return persisted original result; no new WAL]
  V -->|Same key and different hash| CONFLICT[CommandRejected: idempotency conflict]
  V -->|Valid new command| P[Build deterministic matching plan without mutating live state]
  P -->|Insufficient market liquidity| OR[Plan OrderRejected]
  P -->|Limit order| LIMIT[Plan OrderAccepted and OrderOpened]
  P -->|Market match| MATCH[Plan TradeExecuted and maker/taker transitions]
  P -->|Cancel missing or terminal order| CR
  OR --> B[Build complete EventBatch]
  LIMIT --> B
  MATCH --> B
  B --> C[ApplyBatch to cloned StateStore]
  C -->|Apply failure| STOP[Discard candidate; fail-stop on internal error]
  C -->|Apply success| WAL[WAL Append and fsync]
  WAL -->|failure| STOP
  WAL -->|success| PUB[Atomically publish candidate StateStore]
  PUB --> IDX[Publish idempotency result]
  IDX --> R[Return HTTP result]

```

- **查询命令 `CmdGetBook`**：不进入上述持久化/撮合/Apply/WAL/幂等流程，直接基于当前已提交 live StateStore 构造只读快照返回（不产生 EventBatch/不消耗 WALSequence/EventSequence/CommandSequence）；其快照与当前已提交状态一致，看不到其他命令的批次内临时状态。
- **候选 ID/序号发布规则**：候选值在 WAL Append+fsync 成功前只是尝试值，不推进 live `nextOrderID/nextTradeID/nextEventSeq/lastWALSeq/lastAppliedEventSeq`，不向客户端返回；丢弃候选后重启/下一条命令从已提交高水位继续。WAL/fsync 失败必须 fail-stop（本次不得继续处理后续命令）；WAL 中已完整记录即成为已发布事实，恢复时以事件中的 ID/序号为准。
- **幂等元数据**：若请求带幂等键且产生持久化批次（成功或 OrderRejected），`IdempotencyResult` 放在同一 EventBatch/WAL 记录中；无键或 CommandRejected 无批次/无幂等条目。
- **OrderRejected 策略**：市价单流动性不足在命令级校验通过后，由计划阶段判定为订单级拒绝；候选分配阶段为其分配 OrderID；生成仅含 `OrderRejected` 的 EventBatch（使用候选 OrderID/序号），无 `OrderAccepted`/Trade/Open；Apply 创建 REJECTED 记录；WAL 持久化；HTTP 返回现等价错误结果（400 msg）。

### 7.3 跨多个 maker 的完整事件序列示例

场景：市场 `ETH`；卖盘 `makerA`（orderID=77，ASK）剩余 1 @ 10000、`makerB`（orderID=78，ASK）剩余 2 @ 11000（同档按 `PlacementSeq`）；市价买 `takerT`（orderID=101，BID）请求 2.5；当前算法成交 A 1、B 1.5，taker 完全成交。

假设此前已提交 `EventSequence=40`、`TradeID=18`、订单 A/B 已 OPEN 后 Version=2（M1=77(A), M2=78(B)），T 尚不存在；候选 `OrderID=101(taker)`、`WALSeq=21`、`CommandSeq=21`。

| Batch 内序 | EventSequence | WALSequence | 事件 | 关键字段 | Apply 后状态摘要（working 内；批次末才对外生效） |
|---|---|---|---|---|---|
| 1 | 41 | 21 | `OrderAccepted` | orderID=101, market=ETH, side=BID, type=MARKET, originalSize=2.5, orderVersion=1, ts | T: NEW, filled0, remaining2.5, v=1 |
| 2 | 42 | 21 | `TradeExecuted` | tradeID=19, market=ETH, price=10000, quantity=1, taker=101(BID), maker=77(ASK, 卖盘 AskLimits[10000]), takerSide=BID, makerSide=ASK, **expectedTakerVersion=1**, **expectedMakerVersion=2** | 校验 T.v=1/A.v=2、同市场 ETH、方向相反、A 位于卖盘档位且价格一致；按 §3.1 创建 `Trade#19{Size:1, Price:10000, Market:ETH, Taker:101, Maker:77, TakerSide:BID, MakerSide:ASK, EventSequence:42, TakerVersionBefore:1, MakerVersionBefore:2}`（`Size==quantity==1`）；T remaining1.5/filled1（v 仍=1）；A remaining0/filled1（v 仍=2）；A 档位 TotalVolume 检查 `1-1=0` |
| 3 | 43 | 21 | `OrderFilled` | orderID=77, tradeID=19, fillSize=1（== Trade#19.Size == 事件 seq42 quantity）, cumulative=1, remaining=0, orderVersion=3 | A: FILLED v=3；从 10000 档位移除并清空空档位（不再扣 TotalVolume） |
| 4 | 44 | 21 | `OrderPartiallyFilled` | orderID=101, tradeID=19, fillSize=1（== Trade#19.Size == 事件 seq42 quantity）, cumulative=1, remaining=1.5, orderVersion=2 | T: PARTIALLY_FILLED v=2（T v 1→2） |
| 5 | 45 | 21 | `TradeExecuted` | tradeID=20, market=ETH, price=11000, quantity=1.5, taker=101(BID), maker=78(ASK, 卖盘 AskLimits[11000]), takerSide=BID, makerSide=ASK, **expectedTakerVersion=2**, **expectedMakerVersion=2** | 校验 T.v=2/B.v=2、同市场 ETH、方向相反、B 位于卖盘档位且价格一致；按 §3.1 创建 `Trade#20{Size:1.5, Price:11000, Market:ETH, Taker:101, Maker:78, TakerSide:BID, MakerSide:ASK, EventSequence:45, TakerVersionBefore:2, MakerVersionBefore:2}`（`Size==quantity==1.5`）；T remaining0/filled2.5（v 仍=2）；B remaining0.5/filled1.5（v 仍=2）；11000 档位 TotalVolume 检查 `2-1.5=0.5` |
| 6 | 46 | 21 | `OrderPartiallyFilled` | orderID=78, tradeID=20, fillSize=1.5（== Trade#20.Size == 事件 seq45 quantity）, cumulative=1.5, remaining=0.5, orderVersion=3 | B: PARTIALLY_FILLED v=3（B v 2→3）；仍在簿 remaining0.5 |
| 7 | 47 | 21 | `OrderFilled` | orderID=101, tradeID=20, fillSize=1.5（== Trade#20.Size == 事件 seq45 quantity）, cumulative=2.5, remaining=0, orderVersion=3 | T: FILLED v=3（T v 2→3）；不入簿无需移除 |

- 整批 `EventSequence` 41–47 连续，共享 `WALSequence=21`；整批写入同一条 WAL 记录，崩溃半写整批截断；`ApplyBatch` 在克隆上顺序执行并在批次末校验：最终 T FILLED v3、A FILLED v3、B PARTIALLY_FILLED v3 rem0.5、档位/总量正确；批次内第 2 条刚执行完时订单状态/版本尚为旧值属于允许的临时状态，对外不可见。
- **Trade 字段映射核对（§3.1）**：本示例中 `Trade#19.Size=1` 对应事件 seq42 `TradeExecuted.quantity=1`，并被事件 seq43/seq44 的 `OrderPartiallyFilled`/`OrderFilled.fillSize=1` 引用；`Trade#20.Size=1.5` 对应事件 seq45 `TradeExecuted.quantity=1.5`，被事件 seq46/seq47 `fillSize=1.5` 引用；两条 Trade 的 `Market=ETH`、`TakerOrderID=101(BID)`、`MakerOrderID=77/78(ASK)`、`Price=10000/11000`、`TakerSide=BID`、`MakerSide=ASK`、`EventSequence=42/45`、`Timestamp`、`TakerVersionBefore/MakerVersionBefore` 均与对应事件及双方订单一致；A/B 均位于卖盘对应价格档位且 `Limit.Price == order.Price == event.price`，订单 `order.Limit` 指向正确档位与索引。
- **批次末累计量一致性核对（§6.4 时间语义）**：T 在第 4 条事件（EventSeq 44）时点的 `cumulativeFilledSize=1`、`remainingSize=1.5` 是事件执行时值，在最终第 7 条事件后 T 的最终 `FilledSize=2.5`、`RemainingSize=0`；§6.4 不会用最终 `2.5` 直接比较第 4 条的累计量 `1`（也不会用最终剩余 `0` 直接比较第 4 条剩余 `1.5`）。按批次内事件顺序与 Trade 重建：事件 44 时累计 = 初始 0 + `Trade#19.Size`（对应 `TradeExecuted.quantity=1`）= `1`、剩余 = `2.5 - 1 = 1.5`；事件 47 时累计 = `1 + Trade#20.Size`（对应 `TradeExecuted.quantity=1.5`）= `2.5`、剩余 = `2.5 - 2.5 = 0`；最终 `T.FilledSize=2.5` == 关联 `Trade.Size` 汇总 `1 + 1.5 = 2.5`；A 最终 `FilledSize=1` == `Trade#19.Size=1`；B 最终 `FilledSize=1.5` == `Trade#20.Size=1.5`，全部通过且不会误判不一致。
- **Limit.TotalVolume 检查示例**：A 档位初始 1，事件 seq42 扣减 `Trade#19.Size/quantity=1` 校验 `1 >= 1` 后得 `0`，seq43 OrderFilled 仅移除订单/空档位不重复扣减；B 档位初始 2，事件 seq45 扣减 1.5 校验 `2 >= 1.5` 后得 `0.5`；最终各档位 `TotalVolume >=0` 且等于 `Σ RemainingSize`。
- HTTP `matches` 仍为 2 条 maker 摘要（A/B），不暴露内部事件结构。

### 7.4 撤单事件示例

订单 `O=88` 状态 `PARTIALLY_FILLED`，`OriginalSize=10`、`FilledSize=3`、`RemainingSize=7`、Version=4：

```text
OrderCanceled{orderID:88, canceledSize:7, cumulativeFilledSize:3, remainingSize:0, orderVersion:5, timestamp}
```

Apply：校验 7==order.RemainingSize、3==order.FilledSize、Original 10==3+7 → 状态 CANCELED、RemainingSize=0、CanceledSize=7、Version=5；从档位移除并扣减 `TotalVolume -= 7`、清空空档位；不产生 Trade。重复撤单无 key → CommandRejected（无 WAL）；带同 key 重试 → 返回原 IdempotencyResult（无新事件/WAL）。

### 7.5 市价单流动性不足示例

卖盘合计 3 ETH（1@10000 + 2@11000），市价买 3.5 ETH：

- 命令级校验通过（Market/类型/数量/精度合法）；
- 计划阶段预检 3.5 > 3 → 判定订单级拒绝（`reason=INSUFFICIENT_LIQUIDITY`），此行不分配 OrderID；
- 候选分配阶段分配候选 `OrderID=102`、`WALSeq/CommandSeq/EventSeq` 范围；生成单事件批次：`OrderRejected{orderID:102, side:BID, orderType:MARKET, originalSize:3.5, reason:INSUFFICIENT_LIQUIDITY, orderVersion:1, ...}`；
- 无 `OrderAccepted`、无 TradeExecuted、无 OrderOpened、无订单簿变化；若带幂等键则同记录写入 `IdempotencyResult{ExecutionStatus:REJECTED, OrderID:102, OriginalResponseSummary:...}`；
- 克隆 ApplyBatch 创建 REJECTED 记录（Version=1，Remaining=0/Filled=0/Canceled=0，不入簿）；WAL 记录 `WALSeq/EventSeq`；原子替换 live 并提交幂等索引；返回错误响应（400 msg 等现有格式），OrderID/序号自此正式发布。
- 参数非法/市场不存在/精度超限则属于 CommandRejected：不分配 102、不写 WAL、无记录，返回错误。

---

## 8. ID 与 Sequence 设计

### 8.1 各标识定义与规则【建议】

| 标识 | 类型/范围 | 唯一性/递增规则 | 分配/发布时机 | 重启恢复规则 |
|---|---|---|---|---|
| **OrderID** | `uint64`（API 映射需兼容现有 int64 解析）；全局唯一，不按市场重置 | 单 Engine goroutine 单调 +1；从 1 开始；不复用已 WAL 持久化 ID；禁止随机/时间戳 | `OrderRejected/OrderAccepted` 需要订单标识时先产生候选；**WAL fsync 成功后才正式发布**；`OrderRejected` 也分配 OrderID（存在 REJECTED 记录）；`CommandRejected` 不分配 | Snapshot 存 `nextOrderID`；恢复取 `max(snapshot.nextOrderID, max(事件订单ID)+1)` 并校验；候选未持久化不推进 |
| **TradeID** | `uint64` 全局唯一 | 每笔 `TradeExecuted` 单调 +1；跨重启不复用 | 生成 TradeExecuted 前候选分配；随批次 WAL fsync 发布 | Snapshot 存 `nextTradeID`；恢复取 max(snapshot, Trade 事件 ID)+1；重放校验唯一连续 |
| **CommandSequence** | `uint64` | 仅对进入 WAL 的持久化命令批次分配（v1 与 WAL 记录 1:1）；单调 +1；查询/CommandRejected/幂等命中不分配 | 候选分配；WAL fsync 成功发布 | Snapshot 存 `nextCommandSeq`/last；WAL 记录校验连续；恢复 max+1 |
| **WALSequence** | `uint64` | 每条 WAL 记录（EventBatch）唯一、单调 +1、无空洞；记录头保存；空批次不分配 | 候选分配并写入记录头与载荷；fsync 成功发布；**Append/fsync 失败 fail-stop，不继续** | Snapshot 存 `lastWALSeq`；扫描要求严格连续；末尾截断后从最后有效记录续接；下一 `last+1` |
| **EventSequence** | `uint64` | 每条持久化 DomainEvent 全局唯一、单调 +1、批次内连续、无空洞 | 候选分配为批次连续区间；WAL fsync 成功发布 | Snapshot 存 `lastEventSeq`；恢复仅重放 `eventSeq > snapshot.lastEventSeq`；校验 WAL 事件连续；下一 max+1；重复/跳跃报错 |
| **OrderVersion** | `uint64`（每订单独立） | 订单首次记录（Accepted 或 Rejected）Version=1；`OrderOpened/OrderPartiallyFilled/OrderFilled/OrderCanceled` 各自 +1；`TradeExecuted` **不改变 Version**；不全局唯一 | 随对应状态事件生成，事件携带目标 Version；WAL fsync 后与批次一起生效 | 快照保存各订单当前 Version；重放事件逐条校验 `orderVersion == current+1`；禁止重新编号 |

### 8.2 现有 `Engine.seq` 处理【现状 vs 建议】

- 【现状】`Engine.exec` 仅 `reply.Err == nil` 时 `e.seq++` 写 `Reply.Sequence`（`engine/engine.go:145-152`）；成功查询也消耗；失败为 0；进程内重启归零；客户端取消等待不影响执行/成功序号消耗（调用方可能收不到）。当前实现保持不变（本阶段不改代码）。
- 【建议】保留 `Reply.Sequence`/`Engine.seq` 为**进程内兼容调试序号**（是否继续让查询/失败消耗属兼容选择【待确认】）；新增持久化 `CommandSequence/WALSequence/EventSequence/OrderVersion` 用于事件、恢复、幂等；查询不产生事件、不消耗任何持久化序号。
- 所有候选 ID/序号仅 WAL fsync 成功后发布；恢复以已持久化 Snapshot/WAL 的 max+1 为下一候选；不允许重复/倒退/跳号。

---

## 9. 幂等设计（含完整 `IdempotencyResult`）

### 9.1 完整结构【建议】

```go
type IdempotencyScope string // "PLACE_LIMIT" | "PLACE_MARKET" | "CANCEL"（或统一 "PLACE"/"CANCEL" 见待确认）
type IdempotencyStatus string // "SUCCEEDED" | "REJECTED"（订单级/最终执行状态）

type MatchSummary struct {
    MakerOrderID uint64 // 对应 HTTP matches 中的 maker 订单 ID（当前阶段 API 语义）
    Price        PriceTicks
    Size         QtyUnits
}

type ResponseSummary struct {
    HTTPStatus int    // 与首次返回客户端一致的 HTTP 状态码
    Outcome    string // 如 LIMIT_PLACED / MARKET_MATCHED / CANCELED / ORDER_REJECTED
    Message    string // 现有 API 的 msg 文案（如 "limit order placed"/"order cancelled"/拒绝原因摘要；不含敏感正文）
}

type IdempotencyResult struct {
    ClientID              string            // 客户端/组织标识；当前无认证时为空串（作用域待确认）
    Key                   string            // 客户端幂等键
    Scope                 IdempotencyScope  // 操作类型，防止跨操作复用
    RequestHash           [32]byte          // 规范化请求参数 SHA-256（不含原始 body/时间戳；语义字段：市场/方向/类型/定点价格/定点数量/目标订单等）
    ExecutionStatus       IdempotencyStatus // SUCCEEDED / REJECTED（OrderRejected）
    OrderID               uint64            // 适用时：本次新订单或撤单目标订单 ID；0 表示不适用（v1 持久化 PLACE/CANCEL 均有 OrderID）
    OriginalResponseSummary ResponseSummary // 首次执行返回结果摘要（状态码/结果类别/msg）
    MatchesSummary        []MatchSummary    // 适用时（市价单等）：按首次 matches 顺序保存的 makerID/价格/数量摘要；否则为空
    WALSequence           uint64            // 所属 EventBatch 的 WALSequence
    EventSequenceStart    uint64            // 批次首个事件 EventSequence（无事件不持久化；幂等结果总与至少1个事件批次同存）
    EventSequenceEnd      uint64            // 批次末事件 EventSequence（含）
    CommandSequence       uint64            // 所属持久化命令序号（与批次一致）
    CreatedAt             int64             // 创建 Unix 毫秒
    ExpiresAt             *int64            // 可选：过期时间（保留策略；v1 可为 nil 永久保留）
    RetentionPolicy       string            // 保留策略标识/类别（如 "permanent"；供快照清理/未来 TTL 使用）
    SchemaVersion         uint8             // 幂等结构版本（v1=1）
}
```

- **必须与 EventBatch 在同一 WAL 记录中持久化**：`EventBatch.Idempotency = &IdempotencyResult{...}` 位于 payload 中，与事件共享记录帧头、CRC、`WALSequence`；写入成功后同批生效。不得将幂等元数据放到独立未原子关联的文件/记录中。
- **不能仅凭 `clientOrderID` 恢复幂等结果**：`clientOrderID` 只能关联订单；要重现首次响应（HTTP 状态/msg/matches 摘要/结果状态、WAL/EventSeq 范围、拒绝结果）必须持久化完整 `IdempotencyResult`。特别地，快照清理/终态订单压缩后，仅凭订单记录或 Trade 事件无法复原原响应格式与拒绝原因，因此 Snapshot/WAL 必须保存 `IdempotencyResult`。
- `MatchesSummary` 明确保存当前 HTTP 语义的成交摘要（maker 订单 ID/价格/数量，当前 `main.go:124-131`），不声称可从 `clientOrderID`/OrderID 推导；若首次成功是限价单/撤单则 matches 为空。
- `RequestHash` 语义字段规范化（定点化后的价格/数量、市场、方向、类型、Scope；`CANCEL` 含目标 OrderID/Market）；不含请求时间戳、JSON 空白/字段顺序；哈希冲突按不同请求冲突处理（不伪造匹配）。
- 保留字段：`CreatedAt`、`ExpiresAt`、`RetentionPolicy`、`SchemaVersion`；快照需保存仍被保留的幂等索引并据此清理/恢复。

### 9.2 持久化、重建与 Snapshot

- **WAL 同记录**：带有效幂等键且产生持久化 EventBatch（成功或 `OrderRejected`）的命令，`IdempotencyResult` 与事件同 WAL 记录、同 CRC；无键、CommandRejected、查询、幂等命中不写 WAL。
- **WAL 重放重建**：启动恢复按 WAL 记录的 `IdempotencyResult`（同批写入）完整重建幂等索引；校验 `Key/ClientID/Scope` 唯一性、`WALSequence/CommandSequence/EventSequenceStart/End` 与所属 EventBatch 一致、`OrderID/MatchesSummary/ResponseSummary` 与事件投影一致；若元数据缺失/损坏/重复冲突 → 恢复错误。
- **Snapshot 保存幂等索引**：Snapshot 包含 `idempotencyIndex: []IdempotencyResult`（按 key 索引，包含仍保留的 `ResponseSummary/MatchesSummary/WALSeq/EventSeq 范围/CreatedAt/ExpiresAt/RetentionPolicy`）；加载快照后恢复索引，再按 `eventSeq > snapshot.lastEventSeq` 重放后续 WAL 中的幂等元数据。保留策略清理时需确保快照视图一致（v1 建议永久保留/不清理，若未来 TTL/容量上限必须定义确定性清理规则/清理事件，避免重放复活或漏项【待确认】）。
- **重复请求不生成新 Trade/Event/WAL 批次**：命中幂等索引后直接按 `OriginalResponseSummary`/`MatchesSummary` 构造响应，不进入计划/候选 ID 分配/Apply/WAL，不消耗任何序号。

### 9.3 重复与冲突行为

| 场景 | 处理 |
|---|---|
| 同 `(ClientID, Scope, Key)` + 相同 `RequestHash` 且索引存在 | 返回保存的 `OriginalResponseSummary`/`MatchesSummary`（原始响应结果）；不分配 OrderID/TradeID/序号，不写 WAL，不产生事件/成交；若首次是 OrderRejected 返回相同拒绝结果；若首次是撤单成功返回原撤单结果 |
| 同 Key + 不同 `RequestHash` | **幂等冲突** → CommandRejected（`IDEMPOTENCY_CONFLICT`）；不执行、不覆盖原幂等记录、不写 WAL、不产生事件/订单；HTTP 返回冲突错误（状态码/文案待确认，可复用 409/400 现有风格） |
| 首次请求没有 key | 不生成幂等记录；重复提交按新命令执行（文档明确告知调用方无幂等保护） |
| 首次请求有 key 但 CommandRejected（参数/市场不存在/精度/幂等冲突） | 不产生幂等记录、不写 WAL；重复发送同样命令继续按 CommandRejected 返回（不进入幂等索引）；只有产生持久化 EventBatch 的 OrderRejected/成功才写 IdempotencyResult |
| 首次 OrderRejected（如流动性不足）带 key | 记录 `IdempotencyResult{ExecutionStatus:REJECTED, OrderID, OriginalResponseSummary}` 与 OrderRejected 同批持久化；同 key 同参数重试返回原 REJECTED 结果，不重复创建 OrderID/事件/WAL |
| HTTP 超时/断开但 Engine 已执行成功 | 命令入队后不随 ctx 取消（现状 `engine/engine.go:275-286`）；客户端带同 key 重试 → 命中索引返回原结果；若首次在 WAL 前崩溃未提交则索引不存在，重试执行一次（候选未发布）；无 key 无法去重 |
| Engine 重启后重试 | Snapshot+WAL 恢复幂等索引后同样返回原结果；索引不含该 key 则正常新执行 |
| 重复撤单 | 有 key 且同请求参数命中 → 返回原撤单结果，无新事件/WAL；无 key 或不同 key 且订单已 CANCELED/不存在 → CommandRejected（无状态变更/无 WAL，当前 400 `order not found` 风格）；已 CANCELED 无 key 是否改为幂等成功【待确认】 |
| 幂等记录与事件原子性 | 同 WAL 记录持久化；WAL fsync 成功前不提交内存幂等索引；fsync 成功后先原子替换 live StateStore 再提交内存索引；若在提交前崩溃重启会由 WAL 重建；恢复后校验索引与事件/快照一致；重复 key 持久化冲突视为错误 |

### 9.4 现有 `ClientOrderID` 关系说明

- 订单可携带 `ClientOrderID` 仅作为关联/展示/查询辅助；幂等判定键为 `(ClientID, Scope, Key)`，完整结果来自 `IdempotencyResult`；`ClientOrderID` 不替代幂等键，也不足以单独重建结果/响应/成交摘要。
- 无认证阶段 `ClientID` 为空时按全局 `(Scope, Key)` 隔离；未来接入认证按 `ClientID/组织` 隔离并校验权限，避免跨用户碰撞/信息泄露（待确认）。

---

## 10. 测试方案（后续实施阶段，本阶段不编写代码）

| 类别 | 测试场景 | 关键断言 |
|---|---|---|
| **拒绝语义** | 参数非法（非法类型/Size<=0/Price<=0/精度/非 tick lot/NaN/Inf/溢出）、市场不存在、幂等冲突、撤单不存在/终态/重复无 key → CommandRejected；市价流动性不足 → OrderRejected | CommandRejected 无 OrderID/无订单记录/无 Event/WAL/序号，仅错误响应；OrderRejected 有 REJECTED 订单记录（Version=1/Filled=0/Remaining=0/Original>0）、有 WAL/EventSequence/WALSequence、无 OrderAccepted/Trade/Open、无订单簿变化；带 key 时同批有 IdempotencyResult；重复请求不重复建单 |
| **Order 模型/定点精度** | `PriceScale/QtyScale/TickSize/LotSize` 转换与校验；`json.Decoder.UseNumber()`/原始十进制文本精确解析；超精度输入（如 `0.10000000000000001` 在允许精度不足时必须拒绝，即使 float64 会表示成 0.1）；溢出/NaN/Inf/负零值/超大值/边界 int64；禁止静默舍入、截断、`ParseFloat`/float64 中转 | 仅在原始十进制精确转换为整数 tick/unit 且为 TickSize/LotSize 整数倍时接受；任何超精度/非精确值被 CommandRejected；HTTP 请求解析层不经过 float64；数量守恒精确等式；输出十进制格式化无精度损失 |
| **状态机** | 合法/非法转换全覆盖（NEW→OPEN/PARTIAL/FILLED/REJECTED；OPEN→PARTIAL/FILLED/CANCELED；PARTIAL→PARTIAL/FILLED/CANCELED；终态拒绝；OPEN 无 Trade 不可 Filled 等） | 非法转换返回错误且状态不变；终态无新事件；允许撤单仅 OPEN/PARTIALLY_FILLED；OrderRejected 终态不入簿 |
| **Trade/事件生成** | 买卖两侧跨档、部分/完全成交、同档多 maker、单 maker 跨命令多次部分成交、零成交禁止、流动性不足整单拒绝 | 每对 taker-maker 一条 Trade；价格优先/FIFO（PlacementSeq）正确；`quantity>0`；TradeExecuted 含 `ExpectedTakerVersion/ExpectedMakerVersion` 且不改变 Version；状态事件逐笔递增 Version；**同一订单多次部分成交**（如 Original=10、前次累计3、本次成交2）：校验 `fillSize=2 == Trade.Size == TradeExecuted.quantity`、`cumulativeFilledSize=5 == order.FilledSize`、`remainingSize=5 == order.RemainingSize`、`10=5+5`，不误用 `fillSize == order.FilledSize` |
| **EventBatch/序号流程** | 候选 ID/序号分配→生成批次→克隆 ApplyBatch→WAL fsync→替换 live→提交幂等→响应；空批次/查询/CommandRejected/幂等命中不写 WAL；WAL 前业务校验失败继续服务 vs 内部不变量破坏/WAL失败/发布失败 fail-stop | 候选在 WAL 前不推进 live 计数器；WAL 成功后 ID/序号正式发布；WAL 前 CommandRejected 返回业务错误且 Engine 继续处理后续命令；WAL 前内部不变量/WAL Append/fsync/发布失败 fail-stop、无成功响应、不继续处理；重启从持久化 max+1 续接；EventSeq 连续、WALSeq/CommandSeq 1:1 |
| **ApplyBatch 事务** | 克隆状态执行完整批次、批次内临时状态、批次末不变量、错误/panic 丢弃克隆、live 指针仅在成功后替换；重复 eventSeq/orderVersion/TradeID、订单不存在、非法转换、数量不守恒、金额溢出；多笔部分成交下的 fillSize/cumulative/remaining 校验 | 任何错误 live StateStore 完全不变；批次内临时状态不对外可见；重复事件在任何数量运算前拒绝无重复扣减；Trade 数量/账本/档位与 Order 状态事件职责不重叠；批次末所有订单/档位/总量/Trade 关联校验通过；内部不变量错误按 §0.1 fail-stop，普通业务校验失败不停机 |
| **版本校验** | TradeExecuted ExpectedTaker/MakerVersion 不匹配（重复/乱序/过期）、状态事件 orderVersion 非 +1、Trade 不改 Version、后续状态事件分别递增 | 不匹配在数量修改前报错；Trade 不改 Version；状态事件更新后版本/数量/状态正确；重复 Trade/事件失败 |
| **重放确定性** | 相同 WAL 事件独立状态多次重放；模拟后续撮合算法变更；不同 map/排序环境；旧 schemaVersion | Apply 结果完全一致；不调用撮合算法；不依赖时间/随机/map 顺序；事件内容决定所有状态 |
| **幂等** | 同 key 同参数重复提交、同 key 不同参数冲突、OrderRejected 带 key 重试、撤单重复（有/无 key）、HTTP 超时重试、并发同 key 串行、重启后重试、WAL 重放/Snapshot 重建索引 | 同键同参返回原始 `ResponseSummary`/`MatchesSummary` 且无新 Trade/Event/WAL/OrderID；不同参数冲突不覆盖；WAL 批内元数据完整；Snapshot/WAL 恢复后索引结果一致；不声称仅凭 clientOrderID 可恢复 |
| **WAL/恢复（后续实现）** | 帧编码/CRC、截断尾记录、中间损坏、fsync 失败 fail-stop、半写、快照+WAL 恢复、重复段、多市场顺序、幂等元数据同记录校验 | 尾截断恢复；中间损坏拒绝启动；已确认成功事件不丢；快照跳过旧事件；索引完整重建；无重复/漏事件；混入损坏幂等元数据拒绝 |
| **故障注入** | ① WAL 前命令级业务校验失败；② WAL 前克隆 ApplyBatch 内部不变量/Schema/版本/数量错误或 panic；③ WAL Append/fsync 错误；④ WAL 成功后 live 替换/索引提交失败或崩溃 | ① 丢弃 working、返回 CommandRejected/业务错误、不写 WAL，**Engine 继续处理后续命令不停机**；② 丢弃 working/候选、不写 WAL、live 不变、**fail-stop**；③ **必须 fail-stop**、无成功响应、不继续处理；④ **必须 fail-stop**、不用 recover 包装为业务错误、重启从 WAL 重放恢复一致 |
| **回归** | 现有 `orderbook` 撮合/零成交修复、Engine 并发/关闭/查询隔离、HTTP 生命周期/错误格式测试 | 阶段 1/修复测试全部通过；API 格式兼容（实施阶段执行 `go test -count=1 ./...`、`-race`、`go vet`） |

属性/模糊测试：固定 seed 随机生成合法/非法命令序列，对比事件流 Apply 与不变量；验证数量守恒、无重复 ID/序号、无静默舍入、批次原子性、V1 不含限价撮合。

---

## 11. 与当前实现的边界确认

- 本文件仅为步骤 2.2 修订版设计文档；**未实现** Order 新字段、Trade 存储、状态机、Event、CommandRejected/OrderRejected 类型、EventBatch、Apply/ApplyBatch、IdempotencyResult、WAL、Snapshot、Event Sourcing；未修改任何业务代码/测试/配置/依赖/数据库。
- 当前实现事实不变：限价单只挂单不撮合；市价单为唯一撮合路径且流动性不足当前 panic（由 Engine recover）；HTTP 请求当前通过 `json.NewDecoder(c.Request().Body).Decode(&placeOrderReq)` 解码到 `float64` 字段（`main.go:59-65`、`:84-89`），**目标设计要求实现阶段改用 `json.Decoder.UseNumber()`/原始十进制文本按 §2.3.2 精确解析并禁止 float64 中转**（本次只修订设计，不改 HTTP API 或代码）；现有 HTTP JSON 响应结构未变；`Engine.seq` 仍为未持久化成功命令计数；Orderbook/Order/Limit/Match 结构未变。

---

## 12. 尚待确认的架构决策

1. **OrderRejected 语义已锁定**：订单级拒绝仅产生 OrderRejected 事件（无 OrderAccepted）并创建 REJECTED 记录、分配 OrderID、写 WAL；未来扩展的订单级风控拒绝原因枚举范围与是否保留全部拒绝记录待后续阶段确认。
2. **CommandRejected 未来是否审计持久化**：本版结论 v1 不写 WAL/不建记录；若合规需审计，是否单独审计记录类型/采样/保留策略（不得混入 DomainEvent 批次）。
3. **幂等键 API 落地**：`ClientOrderID`/`IdempotencyKey` 字段如何进入请求（当前不改 API）、是否必填、`ClientID` 作用域（当前无认证）、`Scope` 取值、`RequestHash` 规范化规则、冲突 HTTP 状态码、`ResponseSummary` 文案/结构、幂等索引保留期限与 Snapshot 清理策略（v1 建议永久保留；TTL 需确定性清理规则）。
4. **撤单重复/终态语义**：无 key 重复撤单维持当前 400 `order not found` 还是对已 CANCELED 幂等成功；有 key 同参返回首次结果已定。
5. **精度参数**：各市场 `PriceScale/QtyScale/TickSize/LotSize` 具体值、最大价格/数量/溢出边界、输出是否改为字符串及格式、拒绝错误的 HTTP 状态码/文案。**输入解析方式已锁定**：HTTP JSON 必须使用 `json.Decoder.UseNumber()`/原始十进制文本精确解析，不保留 float64 兼容路径（实现阶段需同步调整请求解析层，本次不改代码）。
6. **Order 附加字段**：`PlacementSeq`（推荐必需）、`CanceledSize`（推导或显式）、`ClientOrderID`（必填/可选）、`LastTradeID/LastEventSeq` 是否纳入正式 Schema。
7. **Sequence 兼容**：现有 `Engine.seq` 是否保留为兼容字段及查询/失败是否继续消耗；`CommandSequence` 是否独立字段或与 `WALSequence` 合并；HTTP 是否暴露持久化序号（当前不暴露）。
8. **ApplyBatch 实现细节**：StateStore/订单簿投影的数据结构、克隆成本优化（后续可并发快照/写时复制）、禁止 recover 的范围；是否后续增加批量组提交（v1 保持逐命令 fsync）。
9. **限价单立即撮合与市价单部分成交**：当前限价不撮合、市价不足整单拒绝；未来若支持，需重新定义状态/事件序列与剩余量处理（本阶段不实现不假设）。
10. **WAL/Snapshot 参数**（前置报告已列）：记录编码（JSON/二进制）、CRC 算法、单 WAL 多市场、目录/文件锁、轮转/快照阈值、保留快照份数、尾截断日志治理。
11. **Snapshot 中幂等索引与保留策略**：幂等记录永久保留 vs TTL/容量上限；若清理，采用清理事件还是快照边界语义，需保证重放不复活/不漏项。
12. **事件字段细节**：`OrderPartiallyFilled/OrderFilled` 是否全带 `fillSize/cumulativeFilledSize/remainingSize`（本报告建议全带）；`TradeExecuted` 是否带 `CommandSequence/requestID/clientOrderID`；`OrderRejected` 的 `reason` 枚举集合；`Trade` 是否保存 `TakerVersionBefore/MakerVersionBefore`。

---

**修订交付：仅修改 `docs/STAGE2_2_ORDER_EVENT_MODEL.md`，未修改任何业务代码、测试、配置、依赖或其他文档，未提交、未推送、未部署。等待审核；不进入步骤 2.3。**


---

## 13. 设计提案的后续实施状态

本节关闭历史提案的状态语义，不改写原始设计内容。实际字段和边界以 Stage 2 实施/审查报告为证；Stage 3 冻结文档只约束后续 V2 扩展。

- 订单状态与数量守恒：已在 2.3.1 领域模型与 ApplyBatch 中实现，2.3.2 连接事件化执行；本文建议字段不等同于当前完整 Schema。
- 定点数：Stage 2 已采用 PriceTicks/QtyUnits 定点整数与精确十进制解析，float64 不是价格/数量主路径。
- EventBatch/ApplyBatch：2.3.1 建立模型与事务式 Apply，2.3.2 接入 Engine 事件生成。Stage 3 V2 的 accountVersionChanges、Envelope Scope 等字段不属于 Stage 2 V1。
- 拒绝语义：OrderRejected 是持久化领域事件；CommandRejected 是同步命令结果，不是 DomainEvent，不进入 WAL，也不分配 OrderID/EventSequence/WALSequence。
- 幂等：Stage 2 V1 Scope 只有 PLACE_LIMIT、PLACE_MARKET、CANCEL；Stage 3 管理命令 Scope 不得回写为 Stage 2 已实现。
- WAL/恢复：2.3.3 建立 WAL 帧与 Append/fsync；2.3.4 接入 Engine，Replay 只 Apply 历史事件、不重新撮合；2.3.5 实现 Snapshot 与启动恢复。
- 本文末尾历史待确认项：凡由上述实施报告或 Stage 3 冻结协议明确者，属于后续已有决策；超出 Stage 2 证据或属于 Stage 3 新能力者，标记为 Stage 2 未实现。

### 文档阅读顺序

2.3.1 → 2.3.2 → 2.3.3/2.3.4/2.3.5 实施与专项审查 → 2.3.6 A/B/C 计划及实施报告。Stage 3 协议字段以 .project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md 为准，但不能据此推断 Stage 2 已具备相同字段。


### Stage 2 实际提交顺序与本设计提案的差异

本文描述的 Candidate Apply 先于 WAL 的流程属于当时的设计方案。Stage 2.3.4 最终实现并非该顺序：Engine 先校验候选 EventBatch，再执行 WAL Append（含 fsync），随后调用 ApplyBatch，最后原子发布新 StateStore；WAL 成功而 Apply 失败时进入 fail-stop。V1 WAL 只有 Append(batch)，没有 AppendExpected。Stage 3 冻结的 Candidate Apply → AppendExpected/fsync → 发布同一 Candidate 是后续 V2 的新提交协议，不得回写为 Stage 2 已实现。

### 13.1 §12 历史待确认项逐项处置

下表按 Stage 2.3 实施代码与报告关闭历史待确认项。标注“已实现”仅表示 Stage 2 V1 当前历史基线；“未实现/后续”不得当作已验收能力。

| 原待确认项 | Stage 2 后续状态 | 当前边界 |
|---|---|---|
| OrderRejected 语义 | **已锁定并实现**：订单级拒绝生成 OrderRejected、分配 OrderID、创建 REJECTED 订单并持久化；不伴随 OrderAccepted/Trade/Open | 未来新增拒绝原因枚举仍可扩展，但必须版本化审查 |
| CommandRejected 是否审计持久化 | **已锁定**：V1 不写 WAL、不建订单、不分配 OrderID/EventSequence/WALSequence、不建幂等结果 | 若未来需要审计，须新增独立审计机制，不能混入现有 DomainEvent |
| 幂等 API 与身份 | **已实现**：PlaceOrder 支持 JSON IdempotencyKey/ClientID 及 Idempotency-Key/X-Client-ID Header；Header 优先；ClientID 可为空；ClientOrderID 不替代幂等身份 | 当前无认证体系；HTTP 错误映射对幂等冲突返回 400；不应把当前行为描述成 409 |
| 重复撤单 | **已实现**：同 ClientID/Scope/Key 且 RequestHash 相同，返回首次持久化结果；无 Key 或不同 Key 对已撤/不存在订单返回 OrderNotFound（HTTP 400） | 不承诺无 Key 重复撤单幂等成功 |
| 精度参数与输入 | **已实现主路径**：HTTP 使用 Decoder.UseNumber 和 json.Number 精确解析，再转 PriceTicks/QtyUnits；拒绝非法精度、tick/lot 和溢出 | MarketSpec 由 Engine 配置；Engine.PlaceOrderArgs 仍保留 UseFixedPoint=false 的 float64 兼容入口，不能称为代码层完全不存在 float64 路径；HTTP 主路径不使用该入口。响应展示层仍有 float64 格式化字段 |
| Order 附加字段 | **已实现**：Order 包含 PlacementSeq、CanceledSize、ClientOrderID、LastTradeID、LastEventSeq 等字段 | 以 domain/model.go 实际定义为准，不以本历史建议表替代 DTO |
| Sequence 兼容 | **已区分持久化序号**：EventSequence、WALSequence、CommandSequence 独立；OrderID/TradeID/OrderVersion/PlacementSeq 各自独立 | Engine.seq/Reply.Sequence 是兼容响应字段，不得当作 WAL 或 CommandSequence；HTTP 不暴露完整持久化游标 |
| ApplyBatch 实现 | **已实现**：深拷贝 StateStore、逐事件 Apply、批末不变量校验、失败不修改原状态 | Stage 2 commitBatch 的顺序是校验批次 → WAL Append/fsync → ApplyBatch → 原子发布；不是 Candidate Apply → WAL。Stage 3 才冻结 Candidate-before-WAL + AppendExpected |
| 限价撮合/市价部分成交 | **Stage 2 行为已明确**：限价单只挂单；市价单按现有价格优先/FIFO，流动性不足整单 OrderRejected，不把部分成交作为可接受终态 | 未来改变撮合策略需重新定义事件与状态转换 |
| WAL/Snapshot 参数 | **已实现的 V1 固定事实**：WAL 帧为 32-byte header + JSON EventBatch，CRC32 IEEE；单 WAL 文件；Append 写后 fsync；Snapshot 单一正式文件 | 未实现 WAL 轮转、自动 Snapshot 调度、多代快照与自动清理；不能写成已验收 |
| 幂等索引 Snapshot 保留 | **已实现永久保留路径**：完整 IdempotencyResult 进入 WAL EventBatch 和 Snapshot；ExpiresAt=nil、RetentionPolicy=permanent；Lookup 不做过期过滤 | V1 没有 TTL/自动清理 |
| 事件字段细节 | **已实现**：TradeExecuted 携带预期双方 OrderVersion；Trade 记录 Taker/Maker VersionBefore 与 CommandSequence；部分/完全成交事件包含 FillSize、CumulativeFilledSize、RemainingSize、OrderVersion；OrderRejected 原因字段存在 | 以 domain/events.go、domain/model.go 为最终 V1 DTO 证据；未来字段扩展须保持 V1 解码兼容 |

### 13.2 Stage 2 与 Stage 3 提交协议不可混淆

Stage 2 V1 commitBatch 的实际顺序是：候选批次结构/序号校验 → WAL.Append（WAL 内部锁校验 batch.WALSequence=lastSeq+1，写入并 fsync）→ ApplyBatch → atomic StateStore publish。V1 WAL 只有 Append(batch)，没有 AppendExpected(expected,batch)。WAL 成功后 Apply 失败会 fail-stop。

Stage 3 冻结协议要求先生成 Candidate，再由 WAL.AppendExpected 在 WAL 自身锁内验证 expected 并 fsync，最后发布同一 Candidate。这是 Stage 3 新提交协议，不能描述成 Stage 2 已实现。

