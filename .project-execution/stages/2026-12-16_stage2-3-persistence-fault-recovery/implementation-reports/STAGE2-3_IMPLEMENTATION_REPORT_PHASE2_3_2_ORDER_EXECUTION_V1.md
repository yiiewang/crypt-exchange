> **文档控制（Stage 2 文档整理副本）**  
> - 文档类型：Stage 2.3.2 实施报告。  
> - 证据边界：记录事件化订单执行的历史实施结果。不得将报告中的测试结论外推到后续未覆盖的故障场景。  
> - 结果口径：文中命令、环境、Commit、文件清单和测试结果属于历史记录；除非有本次重新执行证据，不得表述为当前工作区刚刚验证。PASS 仅表示报告明确列出的测试实际通过。  
> - 故障分类：未执行或无法模拟的故障必须保留 UNKNOWN / NOT COVERED；SIGKILL 不等于 OS 崩溃或真实断电；文件 Rename 成功不等于目录项持久化。  
> - 权威关系：后续专项审查报告用于交叉验证实施报告；Stage 3 六份冻结文档定义当前 Stage 3 设计约束，但不追溯改写 Stage 2 的历史事实。  
> - 阶段流转说明：文中“等待审核/不进入下一步骤”等表述仅记录该报告编写时的历史节点，不代表当前仍停留在该阶段；后续推进状态以文末跨文档定位及后续实施/审查报告为准。  


---

# crypt-exchange 阶段二 · 步骤 2.3.2 实施报告：事件化订单执行

> 日期：2026-12-16  
> 范围：将 Engine 下单、撤单、撮合与查询执行路径接入 `domain` 领域模型（Engine Command → 事件生成 → EventBatch → ApplyBatch → 新 StateStore），并完成 Engine 命令级幂等（同 Key 同 RequestHash 重放、不同 RequestHash 冲突）。  
> 明确说明：**本阶段未实现 WAL、fsync、Snapshot、WAL Replay 或崩溃持久化**；`WALSequence` 仅作为内存中的候选序号随 EventBatch 校验/保存，尚未写入任何日志文件。  
> 约束遵守：未引入第三方依赖；未修改 `CHANGELOG.md`；未删除/弱化旧测试；未修改 `orderbook/` 旧实现；未提交、未推送、未部署；未进入 2.3.3。

---

## 1. 实施前调查、实施计划与文件修改清单

### 1.1 依据与调查

已阅读并核对：

- `.project-execution/stages/2026-12-16_stage2-1-order-event-persistence/design/STAGE2-1_DESIGN_ORDER_EVENT_PERSISTENCE_V1.md`
- `.project-execution/stages/2026-12-16_stage2-2-order-event-model/design/STAGE2-2_DESIGN_ORDER_EVENT_MODEL_V1.md`
- `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_1_DOMAIN_APPLY_V1.md`
- `domain/` 全部生产代码（`model.go` / `events.go` / `store.go` / `apply.go` / `decimal.go` / `errors.go`）
- `engine/engine.go`、`engine/engine_test.go`、`main.go`、`main_test.go`、`orderbook/orderbook.go`、`orderbook/orderbook_test.go`

关键约束事实：

- `domain.ApplyBatch` 已在克隆 `StateStore` 上完整应用 EventBatch、校验事件级和批次末不变量，并返回独立新状态；接收者不被修改。
- `domain.StateStore` 校验 `SchemaVersion/WALSequence/CommandSequence/EventSequence` 连续性和 `OrderID/TradeID/PlacementSeq/OrderVersion`。
- 原有 Engine 测试通过 `engine.PlaceOrderArgs` 的旧 `float64` 字段构造命令，并断言 `Reply.Sequence`、`Matches`、`BookSnapshot` 和错误类型；旧测试不得删除或弱化。
- 当前 HTTP 请求 JSON 字段为数值 `size/price`，响应为既有 `matches` / 订单簿 JSON 格式；`main_test.go` 断言错误文案与格式不变。
- 当前 `orderbook` 包仅被旧 Engine 使用；新领域包拥有独立的订单簿投影。

### 1.2 实施计划

1. 在 `domain` 仅增加只读 `LookupIdempotency` 查询方法（不改变事件模型、Apply 规则与既有测试语义），供 Engine 重放/冲突判断。
2. 将 Engine 的权威状态切换为 Engine 独占发布的 `domain.StateStore`；移除 Engine 对旧 `orderbook.Orderbook` 的运行时依赖；保持单写者 goroutine、命令队列、`Submit/Enqueue/Wait/Close` 生命周期不变。
3. 实现三阶段执行：**只读撮合/撤单规划 → 生成完整 EventBatch（含候选 ID/序号/可选 IdempotencyResult）→ `ApplyBatch` 校验 → 原子发布新 StateStore**。
4. 在 Engine 实现命令级幂等（Scope/RequestHash 规范化、索引查询、同请求重放、不同请求冲突、仅成功批次写入索引），并让 HTTP 支持可选 `Idempotency-Key` 入口但不改变既有请求/响应格式。
5. 改造 HTTP Handler：使用 `json.Decoder.UseNumber()` + `domain.ParsePriceTicksNumber/ParseQtyUnitsNumber` 严格解析十进制；GET /book 从 Engine 返回的领域状态快照输出；保留旧字段名、响应结构与错误语义。
6. 新增 Engine/HTTP/幂等/并发/故障测试，执行 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`，编写实施报告。

### 1.3 文件修改清单

| 文件 | 类型 | 说明 |
|---|---|---|
| `domain/store.go` | 修改 | 新增只读深拷贝查询 `LookupIdempotency(clientID, scope, key)`；未改变事件/Apply/订单簿投影规则 |
| `engine/engine.go` | 修改 | Engine 持有 `atomic.Pointer[domain.StateStore]` 与不可变市场规格；扩展 `PlaceOrderArgs` 定点/客户端订单字段、`Command` 幂等字段、`Reply` 领域序号元数据；保留生命周期、队列、旧公开类型/字段和旧 `Err*`；panic 不再包装为 `ErrInsufficientLiquidity`；新增 `ErrIdempotencyConflict`/`ErrInternalState`/`StateSnapshot`/市场规格辅助 |
| `engine/execution.go` | 新增 | 命令规划、撮合计划、事件生成、EventBatch 构造、ApplyBatch 原子发布、ID/序号候选分配、请求哈希、幂等重放/冲突、领域订单簿快照、旧 float64 参数严格适配 |
| `main.go` | 修改 | HTTP 下单改用 `json.Decoder.UseNumber()` + 领域定点解析；保留路由/JSON 响应格式/错误格式；支持可选幂等 Header/字段；内部错误映射 500；HTTP Handler 不访问 StateStore |
| `main_stage2_3_2_test.go` | 新增 | HTTP 十进制精度/原始文本、幂等重放与冲突测试 |
| `engine/stage2_3_2_test.go` | 新增 | 限价/市价/跨 maker/不足拒绝/撤单/零成交/幂等/序号/查询/并发/关闭/ApplyBatch 失败隔离测试 |
| `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_2_ORDER_EXECUTION_V1.md` | 新增 | 本报告 |

**未修改**：`orderbook/orderbook.go`、`orderbook/orderbook_test.go`、`engine/engine_test.go`、`main_test.go`、`domain` 既有事件/Apply 规则与旧测试、`CHANGELOG.md`、`go.mod`、`go.sum`、其他文档。

---

## 2. 新旧执行路径变化

### 2.1 旧路径（阶段 1）

```mermaid
flowchart TD
  H[HTTP Handler] --> S[Engine.Submit]
  S --> E[Engine.execute]
  E --> O[Legacy Orderbook API]
  O --> M[In-place mutation of legacy orderbook]
  M --> R[Reply: Sequence, Matches, BookSnapshot]

```

旧路径的问题：Engine 与 HTTP 直接依赖旧订单簿、随机 ID、float64、无事件/版本/状态机、无幂等；市价预检 panic 被通用 recover 捕获；查询和写操作混用同一可变状态。

### 2.2 新路径（2.3.2）

```mermaid
flowchart TD
  H[HTTP Handler: exact decimal parsing] --> Q[Engine command queue]
  Q --> E[Single-writer Engine]
  E --> GET{GET book?}
  GET -->|yes| SNAP[Read published StateStore snapshot]
  SNAP --> RESP[Return independent BookSnapshot]
  GET -->|no| CMD{Command type}
  CMD -->|Place| V[Validate and check idempotency]
  V -->|same key and same hash| HIT[Return persisted original result]
  V -->|different hash| CONFLICT[Reject idempotency conflict]
  V -->|new request| PLAN[Build read-only matching plan]
  PLAN -->|Limit| LIMIT[OrderAccepted + OrderOpened]
  PLAN -->|Market insufficient| REJECT[OrderRejected]
  PLAN -->|Market success| MATCH[TradeExecuted + maker/taker state events]
  CMD -->|Cancel| CANCEL[Validate and plan OrderCanceled]
  LIMIT --> BATCH[Build EventBatch]
  REJECT --> BATCH
  MATCH --> BATCH
  CANCEL --> BATCH
  BATCH --> APPLY[ApplyBatch on cloned StateStore]
  APPLY -->|failure| FAIL[Discard candidate; fail-stop on internal error]
  APPLY -->|success| PUB[Atomically publish new StateStore]
  PUB --> IDEM[Publish idempotency index]
  BATCH -.-> N[WALSequence is candidate metadata only; Stage 2.3.2 does not write WAL or fsync]
  IDEM --> RESP2[Return command result]

```

旧的 `orderbook` 包在本阶段已不在 Engine/HTTP 运行路径中；它仅作为历史包保留给原有 `orderbook` 单元测试，运行时不再存在新旧两套状态被分别修改的问题。领域 `StateStore` 的订单簿投影是唯一权威订单簿。

---

## 3. Engine 与 StateStore 的所有权关系

- **Engine 是唯一写者**：只有 Engine 单写者 goroutine 调用 `ApplyBatch` 并通过 `e.state.Store(next)` 发布新状态。外部无法通过 Engine API 修改内部状态。
- **StateStore 由 Engine 独占发布**：`Engine.state` 为 `atomic.Pointer[domain.StateStore]`；初始化 `domain.NewStateStore(domainSpecs)`；每次成功批次发布新的不可变状态指针。
- **已发布状态视为不可变快照**：`ApplyBatch` 克隆 receiver 后只修改 working；旧状态永远不被原地修改。因此并发读取/克隆旧指针无数据竞争（`go test -race` 通过）。
- **HTTP Handler 不访问 StateStore**：`main.go` 仅调用 `engine.Engine.Submit`、`engine.MarketSpecFor` 和 `domain.ParsePriceTicksNumber/ParseQtyUnitsNumber`（解析输入，不读取/修改状态）；GET /book 通过 Engine 返回独立 `BookSnapshot` 值对象。
- **查询独立快照**：`executeGetBook` 每次新建 `BookSnapshot`、`[]OrderSnapshot`；修改返回快照不影响 StateStore（原 `TestEngineSnapshotIsolation` 继续通过）。另提供 `Engine.StateSnapshot()` 返回深拷贝用于检查/测试，明确不供 HTTP 使用。
- **克隆隔离**：`ApplyBatch` 失败（业务预校验/事件校验/批次末不变量/内部溢出）时原 `StateStore` 完全不变；`TestStage232ApplyBatchFailureIsInternalAndDoesNotPublish` 验证失败批次不发布、不写幂等索引、不消耗 ID/序号。

---

## 4. 事件生成流程

所有事件均使用既定的 7 类领域事件与 `EventMeta{EventSeq, SchemaVersion:1, Timestamp, Market}`，不新增事件类型；时间由 Engine 生成时取 `time.Now().UnixMilli()`（每批一次），Apply 不读墙钟。

### 4.1 限价单

事件顺序固定：

```mermaid
sequenceDiagram
  participant E as EventBatch
  participant O as Order
  E->>O: OrderAccepted (EventSequence N)
  E->>O: OrderOpened (EventSequence N+1)
  Note over E,O: OrderAccepted precedes OrderOpened in the same command batch

```

- `OrderAccepted`：候选 `OrderID=state.NextOrderID`，`Side` 来自 `Bid`，`OrderType=LIMIT`，`Price=PriceTicks`，`OriginalSize=QtyUnits`，`OrderVersion=1`，`Market`、`ClientOrderID`、`RequestID`。
- `OrderOpened`：`RemainingSize=OriginalSize`，`OrderVersion=2`，`PlacementSeq=state.LastPlacementSeq+1`。
- 批量 `SchemaVersion=1`，`CommandType=PLACE_LIMIT`，`CommandSequence=state.LastAppliedCommandSequence+1`，`WALSequence=state.LastAppliedWALSequence+1`（当前 v1 同步递增但为独立字段/校验）。
- 不进行任何撮合（保持阶段 1 限价单只挂单事实）。

### 4.2 市价单——成功

固定顺序：

```mermaid
sequenceDiagram
  participant T as Taker Order
  participant M as Maker Order
  participant B as EventBatch
  B->>B: TradeExecuted
  B->>M: OrderPartiallyFilled or OrderFilled
  B->>T: OrderPartiallyFilled or OrderFilled
  Note over B,T: Repeat this ordered event group for each planned maker match

```

- taker `OrderAccepted`：`OrderType=MARKET`、`Price=0`、`OriginalSize=QtyUnits`、`OrderVersion=1`；不产生 `OrderOpened`，不进入订单簿。
- 每笔 `TradeExecuted`：
  - `TradeID` 从 `state.NextTradeID` 开始连续分配；
  - `TakerOrderID` 为本次新订单候选 ID，`MakerOrderID` 为撮合到的挂单 ID；
  - `Price=maker限价`，`Quantity=本次成交量`；
  - `TakerSide=MakerSide反向`，`ExpectedTakerVersion`/`ExpectedMakerVersion` 为成交前版本；
  - `CommandSequence` 写入批次命令序号。
- 每笔 Trade 后立即生成 maker 状态事件与 taker 状态事件：
  - maker：`FillSize=Quantity`、`CumulativeFilledSize=maker.FilledSize前值+Quantity`、`RemainingSize=maker剩余后值`、`OrderVersion=maker.Version+1`；剩余为 0 时 `OrderFilled`，否则 `OrderPartiallyFilled`；
  - taker：使用当前计划累计量/剩余量/版本，同理生成 `OrderPartiallyFilled/OrderFilled`。
- 计划器跟踪 taker 版本（每次状态事件后 +1），保证同一 taker 连续与多个 maker 成交时 `ExpectedTakerVersion` 正确递增；`TradeExecuted` 本身不改变订单状态/版本，只由状态事件递增。
- 整单流动性预检通过后，最终 taker 必须完全成交（`RemainingSize=0`），无零数量成交；若计划异常则返回 `ErrInternalState` 并不发布任何状态。

### 4.3 市价单——流动性不足（OrderRejected）

- 保留阶段 1 “整单预检、不足整单不成交”语义：预检对手盘总量（按 `RemainingSize` 精确整数求和）不足时生成**单个** `OrderRejected` 事件：
  - `EventSeq=state.LastAppliedEventSeq+1`；
  - `OrderID=state.NextOrderID`（订单级拒绝按设计分配 ID 与序号）；
  - `Side`、`OrderType=MARKET`、`Price=0`、`OriginalSize`、`Reason=INSUFFICIENT_LIQUIDITY`、`OrderVersion=1`。
- 无 `OrderAccepted`、`TradeExecuted`、`OrderOpened`，不改订单簿；ApplyBatch 创建 `REJECTED` 终态订单记录（Version=1、Filled/Remaining/Canceled=0，不入簿）。
- Engine 返回既有 `ErrInsufficientLiquidity`（`errors.Is` 兼容；HTTP 返回 400 `{"msg":"insufficient liquidity"}`）；`Reply.Matches` 为空、旧 `Reply.Sequence=0`。该订单拒绝事件批次按设计正常提交，因此消耗 `OrderID/CommandSequence/WALSequence/EventSequence`，但订单簿和撮合结果不变、无任何部分成交。

### 4.4 撤单

- 仅当目标订单存在、属于目标 Market、状态为 `OPEN/PARTIALLY_FILLED` 且 `Limit != nil` 时生成 `OrderCanceled`；否则返回 `ErrOrderNotFound`（与旧行为一致：不存在/已成交/已撤销/终态均报 `order not found`），不生成事件、不消耗序号、不写幂等记录。
- `OrderCanceled` 字段：`OrderID`、`CanceledSize=当前 RemainingSize`、`CumulativeFilledSize=当前 FilledSize`、`RemainingSize=0`、`OrderVersion=order.Version+1`、Market/ClientOrderID/RequestID/Reason。
- ApplyBatch：校验状态、版本、数量守恒，扣减档位 `TotalVolume`（checked 下溢检查），移除订单并置 `Limit=nil`，必要时清理空档位并更新索引。
- 重复撤单因订单已 `CANCELED` 返回 `ErrOrderNotFound`，不会生成第二条成功 `OrderCanceled`（`TestStage232CancelPartialAndDuplicate`、旧 `TestEngineDuplicateCancel`、HTTP 重复撤单测试通过）。

### 4.5 撮合计划生成方式

- 规划器只读已发布 `StateStore`，不修改订单、档位或映射。
- 选取对手盘：买单读取 `book.Asks`（价格升序），卖单读取 `book.Bids`（价格降序）；每档内按 `Limit.Orders` 的 `PlacementSeq` 升序（FIFO）。这些顺序由领域 `Orderbook` 投影维护并受批次末不变量校验。
- 每遇到一笔 maker：`matchQty = min(takerRemaining, maker.RemainingSize)`，保证 `matchQty > 0`；生成计划后更新本地计划变量（takerRemaining/累计量/版本）；taker 剩余为 0 立即停止遍历，不产生零成交量成交（对买卖两侧均适用）。
- 整单预检：先累加对手盘所有挂单 `RemainingSize`，不足则整单生成 `OrderRejected`；足够则规划至 taker 剩余为 0；若结束仍剩余或总匹配量为 0，作为内部计划错误返回 `ErrInternalState`，不发布任何状态。
- 每对 `(takerOrderID, makerOrderID)` 一次撮合生成一条 `TradeExecuted` 及双方状态事件；支持跨多个 maker、多档位、部分成交；不合并成交。
- 事件生成不调用撮合算法重算历史；ApplyBatch 只消费事件。

---

## 5. 序号与 ID 分配策略

| 标识 | 分配来源/本阶段行为 | 发布/失败语义 |
|---|---|---|
| `OrderID` | Engine 从当前已发布状态 `NextOrderID` 取候选；用于 `OrderAccepted` 或 `OrderRejected`；`OrderRejected` 也分配并按设计创建 REJECTED 记录 | 仅在 ApplyBatch 成功返回的新状态中推进 `NextOrderID`；失败批次不发布、不消耗；订单级拒绝按设计消耗 ID |
| `TradeID` | 从 `NextTradeID` 按计划撮合顺序连续分配；一笔撮合一个 ID | 仅成功批次推进；零成交不分配 TradeID；失败不消耗 |
| `PlacementSeq` | 限价单入簿时从 `LastPlacementSeq+1` 取候选；事件携带，Apply 校验严格大于游标并全局唯一 | 仅成功 `OrderOpened` 批次推进；市价单/拒绝单不分配 |
| `OrderVersion` | `OrderAccepted/OrderRejected=1`；`OrderOpened=2`；每次 `OrderPartiallyFilled/OrderFilled/OrderCanceled` 在事件中携带 `current+1`；`TradeExecuted` 不改 Version | 逐事件 Apply 校验；失败批次全部丢弃 |
| `EventSequence` | 批次首事件从 `state.LastAppliedEventSeq+1` 开始，批次内连续分配；ID/状态事件按固定顺序占用 | 仅 `ApplyBatch` 成功发布后推进 `LastAppliedEventSeq`；GET /book 不分配不消耗 |
| `CommandSequence` | 每个会生成 EventBatch 的命令从 `LastAppliedCommandSequence+1` 取候选 | 仅成功批次推进；GET /book、业务拒绝、幂等重放不消耗 |
| `WALSequence` | 从 `LastAppliedWALSequence+1` 取候选，与 CommandSequence 在 v1 同步递增但独立保存/校验 | 本阶段**不写 WAL**，仅保存在 EventBatch/StateStore 游标中；失败批次不发布不消耗 |
| 旧 `Engine.seq` / `Reply.Sequence` | 保留阶段 1 的进程内成功命令计数语义（成功查询、成功写命令递增；失败不递增） | 非持久化序列；幂等重放不递增（`Reply.Sequence=0`、`IdempotentReplay=true`，领域序号元数据为原批次值） |

- 查询 `GET /book` 不生成 EventBatch、不修改领域状态、不消耗 `EventSequence/CommandSequence/WALSequence/OrderID/TradeID/PlacementSeq`（`TestStage232GetBookDoesNotMutateStateOrConsumeEvents`）。
- 业务校验失败（非法类型/参数/未知市场/撤单不存在等）在规划前返回，不取候选、不生成批次、不修改状态（`TestStage232FailedCommandsDoNotConsumeIDsSequences` 后继续执行有效命令验证 ID/序号从原起点开始）。
- `ApplyBatch` 失败（如档位总量溢出）不发布新状态、不写幂等索引、不消耗 ID/序号（`TestStage232ApplyBatchFailureIsInternalAndDoesNotPublish` 验证后续有效命令复用原候选 ID/序号）。

---

## 6. 幂等实现

### 6.1 入口与作用域

- Engine `Command` 新增可选字段：`IdempotencyKey`、`ClientID`、`RequestID`；`PlaceOrderArgs` 新增 `ClientOrderID`（参与下单请求语义哈希，并写入事件/订单）。
- 作用域（`domain.IdempotencyScope`）：
  - LIMIT 下单 → `PLACE_LIMIT`
  - MARKET 下单 → `PLACE_MARKET`
  - 撤单 → `CANCEL`
- 索引键为 `(ClientID, Scope, Key)`；空 Key 表示不启用命令级幂等。
- HTTP 可选入口：请求头 `Idempotency-Key`、`X-Client-ID`、`X-Request-ID`；下单请求体也接受可选 JSON 字段 `idempotencyKey`、`clientId`、`clientOrderId`、`requestId`（旧请求格式不需要这些字段，响应格式完全不变）。撤单使用请求头；不提供这些字段时行为与旧 API 完全一致。

### 6.2 RequestHash 规范化

- Place（LIMIT/MARKET）：`SHA-256("v1|place|scope|market|side|orderType|priceTicks|qtyUnits|clientOrderID")`
- Cancel：`SHA-256("v1|cancel|scope|market|orderID")`
- 使用解析/转换后的定点整数语义值，不包含 `RequestID`、时间戳、JSON 空白/字段顺序或 Key 本身；同一请求重试（即使 `RequestID` 不同）哈希一致；价格/数量/方向/类型/市场/目标订单任一语义变化则哈希不同。
- `RequestHash [32]byte` 与完整 `IdempotencyResult` 同存于 EventBatch，经 `ApplyBatch` 校验后写入 `StateStore.IdempotencyIndex`。

### 6.3 查重、重放与冲突

在规划之前、Engine 单写者 goroutine 内按当前已发布状态查询 `state.LookupIdempotency(clientID, scope, key)`：

1. **未命中**：正常规划并生成 EventBatch；若 Key 非空，在批次上附带 `IdempotencyKey` 与完整 `IdempotencyResult`（`ClientID/Key/Scope/RequestHash/ExecutionStatus/OrderID/OriginalResponseSummary/MatchesSummary/WALSequence/EventSequenceStart/End/CommandSequence/CreatedAt/RetentionPolicy="permanent"/SchemaVersion=1`），由 `ApplyBatch` 与事件批次同克隆原子校验并写入新 `StateStore` 的幂等索引，再发布。`ExecutionStatus`：成功下单/撤单为 `SUCCEEDED`；市价不足的 `OrderRejected` 为 `REJECTED`（与 OrderRejected 同批存储）。
2. **命中且 RequestHash 相同**：直接构造原结果响应，不生成 EventBatch、不调用 ApplyBatch、不分配 OrderID/TradeID/EventSequence/WALSequence/CommandSequence、不写新幂等记录；`Reply.IdempotentReplay=true`，`OrderID/CommandSequence/WALSequence/EventSequenceStart/End` 取自保存结果；市价成功从 `MatchesSummary` 重建 `Matches`；撤单/限价成功返回原成功结果；`REJECTED` 幂等记录重放返回 `ErrInsufficientLiquidity`。
3. **命中且 RequestHash 不同**：返回 `ErrIdempotencyConflict`（并导出为 `engine.ErrIdempotencyConflict` / `domain.ErrIdempotencyConflict`），不修改状态、不写幂等记录、不生成事件。
4. **失败批次/业务拒绝**：业务校验失败、撤单不可撤、ApplyBatch 失败都不写幂等记录；`TestStage232ApplyBatchFailureIsInternalAndDoesNotPublish` 验证失败批次不污染幂等索引。
5. **并发**：所有命令由单写者串行处理；并发携带相同 Key/相同 Request 的请求中恰好一个首次执行，其余观察到索引后重放（`TestStage232ConcurrentPlaceAndCancelAndIdempotency` 验证 10 个并发同 Key 请求仅 1 个产生新订单）。

---

## 7. 故障处理与 API 兼容性

### 7.1 故障处理

- **业务拒绝**（非法订单类型、无效定点价格/数量、未知市场、撤单不存在/不可撤、幂等冲突等）：返回 `Reply.Err`（HTTP 400 或其他既有格式），不修改状态、不消耗领域 ID/序号、不写幂等记录、**Engine 继续运行**（测试验证失败后下一条有效命令复用原 ID/序号并成功）。
- **市价流动性不足**：按设计生成 `OrderRejected` 领域事件批次并创建 `REJECTED` 记录，但返回 `ErrInsufficientLiquidity` 业务错误；订单簿不变、无部分成交、无 OrderAccepted/Trade；旧 `Reply.Sequence=0`。
- **ApplyBatch 失败 / 内部不变量错误**：包在 `ErrInternalState`（`engine.ErrInternalState`）中返回，不包装为 `ErrInvalidCommand`/`ErrInsufficientLiquidity` 等普通业务拒绝；HTTP 映射 500；`state` 不发布新指针、不写幂等索引、不消耗候选 ID/序号。`execute` 的 panic recover 也改为 `ErrInternalState`（旧实现会包装为 `ErrInsufficientLiquidity`）。
- **无 WAL 声明**：本阶段没有任何 WAL 文件读写、fsync、Snapshot、Replay；进程崩溃/重启后内存 `StateStore` 与幂等索引全部丢失，**不具备崩溃持久化能力**。`WALSequence` 仅用于保持 EventBatch/StateStore 的既有序号契约，绝不对外宣称已持久化。

### 7.2 API 兼容性

- 保留路由：`POST /order`、`DELETE /order/:id`、`GET /book/:market`。
- 保留请求字段名与类型语义：`type/bid/size/price/market`；响应格式：
  - 限价成功：`200 {"msg":"limit order placed"}`；
  - 市价成功：`200 {"matches":[{"id":...,"price":...,"size":...}]}`（maker 订单 ID/价格/数量顺序与旧一致）；
  - 撤单成功：`200 {"msg":"order cancelled"}`；
  - 订单簿：`200 {"totalBidVolume":...,"totalAskVolume":...,"asks":[...],"bids":[...]}`，`Order` JSON 字段 `id/price/size/bid/timestamp` 不变；
  - 错误：`400 {"msg":"market not found"}`、`400 {"msg":"order not found"}`、`417 {"msg":"invalid order type"}`、非法 JSON `417 null`、`503` 关闭等保持；内部故障新增 `500`。
- **输入精度**：HTTP 改用 `json.Decoder.UseNumber()` 保留原始 JSON 数字文本，使用 `domain.ParseQtyUnitsNumber/ParsePriceTicksNumber` 按市场 `MarketSpec` 转为 `domain.QtyUnits/PriceTicks` 后以 `UseFixedPoint:true` 提交 Engine；超精度、非步长、非正数、溢出等直接拒绝，不做舍入/截断，不先经过 `float64`（`TestHTTPPrecisionUsesRawDecimalParsing` 验证 `0.10000000000000001` 与超过 2 位小数的输入被拒绝）。
- **默认市场规格**：`engine.DefaultMarketSpec()` 为 ETH 集成兼容配置 `PriceScale=100, QtyScale=100, TickSize=1, LotSize=1`（支持 2 位小数与旧 API 数值表示）；生产市场精度参数仍待配置确认；`NewEngineWithMarketSpecs` 支持显式传入规格。HTTP 使用 `engine.MarketSpecFor`。
- **旧 Engine Go API 兼容**：保留 `PlaceOrderArgs` 的 `Price/Size float64` 字段与旧类型/错误；旧测试不改动仍通过。旧 `float64` 参数通过精确二进制有理数乘 scale 转换（不经过 `FormatFloat/ParseFloat`、不舍入，不能精确表示时拒绝），仅用于旧 Go API 兼容；新调用方/HTTP 使用固定点字段 `UseFixedPoint/PriceTicks/QtyUnits`。
- **输出**：内部状态全部定点整数；为保持既有 JSON 数值格式和旧测试/客户端兼容，HTTP/Engine 旧响应字段通过 `PriceTicks/PriceScale`、`QtyUnits/QtyScale` 转为 `float64` 数值输出（对当前两位小数范围精确；未来输出十进制格式化规则仍待设计确认）。
- **查询无副作用**：`GET /book` 只读已发布 StateStore 生成独立快照，不产生领域事件、不消耗领域序号，不改变状态；沿用旧 `Reply.Sequence` 行为（该兼容计数器非持久化）。
- 旧 Engine `Sequence`、`BookSnapshot`/`MatchedOrder`/`OrderSnapshot` 字段、`Close`/`Submit`/`Enqueue`/`Wait` 语义保持不变；新增 `Reply.CommandSequence/WALSequence/EventSequenceStart/EventSequenceEnd/OrderID/IdempotentReplay` 以及 `Engine.StateSnapshot()`（仅供检查，不供 HTTP）。

---

## 8. 新增与回归测试结果

### 8.1 新增测试清单（覆盖要求对应关系）

| 要求 | 测试 |
|---|---|
| 1 限价单创建与挂单 | `TestStage232LimitOrderAndStateProjection` |
| 2 市价单正常成交 | `TestStage232MarketOrderSuccess` |
| 3 市价单跨多个 maker 成交 | `TestStage232MarketOrderCrossMultipleMakers`、`TestStage232MarketSellCrossMultipleMakers` |
| 4 市价单流动性不足整单拒绝 | `TestStage232MarketOrderInsufficientLiquidityOrderRejected` |
| 5 撤单成功 | `TestStage232CancelPartialAndDuplicate`、旧 HTTP/Engine 测试 |
| 6 重复撤单拒绝 | `TestStage232CancelPartialAndDuplicate`、旧 `TestEngineDuplicateCancel`、旧 HTTP 重复撤单 |
| 7 部分成交后撤单 | `TestStage232CancelPartialAndDuplicate`、旧 `TestHTTPOrderLifecycleAndBookFormat` |
| 8 零成交量防护 | `TestStage232ZeroVolumePrevention`、`TestStage232MarketOrderCrossMultipleMakers`（所有 matches>0） |
| 9 同 Key 同请求返回原结果 | `TestStage232IdempotencyReplaySuccessAndRejected`（limit/market/rejected/cancel）、`TestHTTPIdempotencyReplayAndConflict`、并发同 Key 测试 |
| 10 同 Key 不同请求拒绝 | `TestStage232IdempotencyConflictDifferentRequest`、`TestHTTPIdempotencyReplayAndConflict` |
| 11 失败命令不消耗 ID 和序号 | `TestStage232FailedCommandsDoNotConsumeIDsSequences`、`TestStage232ApplyBatchFailureIsInternalAndDoesNotPublish`、重复撤单状态不变 |
| 12 GET /book 不产生领域事件 | `TestStage232GetBookDoesNotMutateStateOrConsumeEvents`（含空簿与有订单簿、状态深度相等校验） |
| 13 并发下单与撤单 | `TestStage232ConcurrentPlaceAndCancelAndIdempotency`、旧并发测试全部通过 |
| 14 Engine 关闭行为 | `TestStage232CloseDrainsEventBatches`、旧 `TestEngineSubmitAfterClose/CloseDrainsQueuedCommands/ConcurrentSubmitAndClose` |
| 15 HTTP 请求和响应兼容 | 旧 `TestHTTPOrderLifecycleAndBookFormat`、`TestHTTPErrorsPreserveFormat`、新增 `TestHTTPPrecisionUsesRawDecimalParsing`、`TestHTTPIdempotencyReplayAndConflict` |
| 16 原有阶段 1 测试全部通过 | 全部旧 `engine`/`orderbook`/`main`/`domain` 测试未修改并通过 |

新增 Engine 测试中的补充验证：apply panic/内部错误不被包装为业务拒绝（`TestStage232ApplyBatchFailureIsInternalAndDoesNotPublish` 断言 `ErrInternalState` 且不是 `ErrInvalidCommand/ErrInsufficientLiquidity`）、失败批次不写幂等索引且后续 ID/序号复用、5 类幂等重放与跨作用域隔离、并发同 Key 仅执行一次、关闭前队列中事件批次全部排空且状态不变量成立。

### 8.2 验收命令结果

```
$ go test -count=1 ./...
ok  github.com/cloakscn/crypto-exchange            0.008s
ok  github.com/cloakscn/crypto-exchange/domain     0.007s
ok  github.com/cloakscn/crypto-exchange/engine     0.020s
ok  github.com/cloakscn/crypto-exchange/orderbook  10.032s

$ go test -race -count=1 ./...
ok  github.com/cloakscn/crypto-exchange            1.027s
ok  github.com/cloakscn/crypto-exchange/domain     1.032s
ok  github.com/cloakscn/crypto-exchange/engine     1.080s
ok  github.com/cloakscn/crypto-exchange/orderbook  11.053s

$ go vet ./...
（无输出，通过）
```

原有 `orderbook` 测试（含 `TestProgress` 10 秒测试）、阶段 1 Engine/HTTP/domain 测试全部保留并通过，未删除或弱化旧测试。

---

## 9. 未解决问题与技术风险

1. **明确未实现 WAL 持久化**：没有 WAL 文件读写、fsync、轮转、Snapshot、WAL Replay 或启动恢复；进程重启后订单、成交、幂等索引和全部序号游标均丢失。`WALSequence` 目前只是内存候选/校验字段，不得据此声称崩溃可恢复。
2. **内部故障 fail-stop 策略**：本阶段内部不变量错误返回 `ErrInternalState`（HTTP 500）、不发布状态、不写幂等记录，且 `execute` 不再把 panic 包装为 `ErrInsufficientLiquidity`；但尚未实现进程级 fail-stop/退出恢复机制（设计要求在 WAL 前后故障边界中进一步处理），当前 Engine 在返回内部错误后仍可处理后续命令。需在 WAL 阶段统一确定并测试。
3. **幂等索引仅内存保存**：`IdempotencyIndex` 随 `StateStore` 克隆/发布并可通过未来 WAL/Snapshot 重建，但目前无磁盘持久化，也无 TTL/清理策略；`RetentionPolicy` 暂固定 `"permanent"`。幂等 Key 的 HTTP 入口目前为可选 Header/字段，具体 API 规范与错误码仍待确认。
4. **默认市场精度配置**：`PriceScale=100/QtyScale=100/TickSize=1/LotSize=1` 是为兼容阶段 1 数值 API/测试提供的集成默认值，生产市场精度参数仍待产品/规则确认；`NewEngineWithMarketSpecs` 已提供配置入口。
5. **旧 float64 Go API 适配限制**：为不改动阶段 1 Engine 测试/调用方，保留旧 `Price/Size float64` 字段，并通过精确二进制有理数乘法严格转换，仅接受在该 scale 下能精确表示的值（不做十进制格式化/舍入）；例如直接以 legacy float64 传 `0.1` 可能因二进制不可精确表示而被拒绝，HTTP/固定点接口不受此限制。后续移除旧 API 时建议统一固定点字段。
6. **HTTP/Engine 输出仍为 float64 兼容值**：内部状态全部为定点整数，但为了保持旧 HTTP JSON 数值响应格式，输出通过定点除以 scale 转为 `float64`；当前 scale=100 且测试值可精确表示，未来若需要任意精度输出应改为十进制精确格式化并确认 API 字段类型/格式。
7. **旧 `orderbook` 包保留**：`orderbook/` 仍在仓库中且其旧测试通过，但已不在 Engine/HTTP 运行路径中；后续可标记弃用/清理，避免误用两套订单簿。测试中旧 orderbook 测试仍运行，故本阶段未删除。
8. **OrderRejected 与“失败不消耗序号”的边界**：订单级拒绝 `OrderRejected` 是设计规定的有效领域事件批次，按设计消耗候选 `OrderID/CommandSequence/WALSequence/EventSequence` 并创建 REJECTED 订单记录（旧 `Reply.Sequence=0`、HTTP 返回 400、订单簿不变）；命令级拒绝和 ApplyBatch 失败才是不消耗任何 ID/序号的失败。此区别已在实现和测试中明确，后续 UI/调用方需知悉。
9. **旧 `Reply.Sequence` 兼容计数器**：保留进程内成功命令计数语义（查询会消耗、失败不消耗；幂等重放不递增并返回 `Sequence=0`），与持久化领域序号（Command/WAL/EventSequence）不同；后续接入 WAL 时需确认是否保留/废弃。
10. **市价单错误文案**：`ErrInsufficientLiquidity` 的 `errors.Is` 语义与旧测试兼容，但旧实现中带具体数量和盘口总量的 panic 包装文案已简化为 `"insufficient liquidity"`（HTTP 400 msg 同步简化）；若客户端依赖旧详细文案需另行兼容。
11. **旧 Engine recover 语义变更**：原 `execute` 对所有 panic 统一包装为 `ErrInsufficientLiquidity`；现改为 `ErrInternalState`，符合“内部故障不包装为普通业务拒绝”，但若有外部调用方依赖旧 panic 归类需注意。
12. **规划器/领域状态**：当前仅支持 ETH 默认配置与现有整单预检市价语义；限价单仍不撮合（保持现状）；未来若支持限价立即撮合、市价部分成交或更多市场，需扩展规划器并重新校验事件契约。

---

## 10. Git 状态

```
## dev...origin/dev [ahead 2]
 M engine/engine.go
 M main.go
?? docs/
?? domain/
?? engine/execution.go
?? engine/stage2_3_2_test.go
?? main_stage2_3_2_test.go
```
> [迁移注记 2026-12-24] 以上为迁移前真实命令输出原文，保留旧 `docs/` 路径；旧→新路径映射见 `.project-execution/stages/2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` §3.2 与 `DM-06`。

已跟踪修改统计：

```
 engine/engine.go | 223 ++++++++++++++++++++++++++++---------------------------
 main.go          |  84 ++++++++++++++++++---
 2 files changed, 186 insertions(+), 121 deletions(-)
```

- 修改的已跟踪文件仅 `engine/engine.go`、`main.go`；新增未跟踪文件为 `engine/execution.go`、`engine/stage2_3_2_test.go`、`main_stage2_3_2_test.go`；`domain/`、`docs/` 目录中的其余文件为前序步骤已存在但尚未跟踪的内容（含本报告 `docs/STAGE2_3_2_IMPLEMENTATION_REPORT.md`）。
- 未修改 `orderbook/`、既有测试、`CHANGELOG.md`、`go.mod`、`go.sum` 或其他文档；未提交、未推送、未部署。

**本阶段完成，等待审核；不进入步骤 2.3.3。**


---

## 文档整理后的阶段定位

本阶段接通 Engine 事件化执行与幂等处理；持久化事实须继续阅读 2.3.3 WAL、2.3.4 Engine 持久化接入及专项审查。CommandRejected 与持久化 OrderRejected 必须区分；Replay 不重新撮合。

**证据边界：**本节仅为跨文档导航，不增加新的测试结果，不改变原报告记录的 Commit、测试命令、执行环境或历史 Git 状态。Stage 3 冻结文档定义后续设计，不证明 Stage 2 已实现资金账本能力。
