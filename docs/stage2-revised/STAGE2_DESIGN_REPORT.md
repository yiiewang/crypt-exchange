> **文档控制（Stage 2 文档整理副本）**  
> - 文档性质：Stage 2.1 历史架构设计报告；记录当时源码现状、设计提案与待决策事项，不作为当前系统实现契约。  
> - 历史基线：原文记载的 `dev` 提交 `f742f57` / `ff96fd3`，仅代表本报告编写时的调查基线；不得据此推断当前 `stage3-design` 分支源码状态。  
> - 状态判定：本文中【现状】仅对其标注的历史基线成立；【设计建议】与【待确认】均为历史提案。后续 Stage 2 实施报告、专项审查报告及 Stage 3 冻结文档优先用于判断后续演进与当前约束。  
> - 阅读规则：不得将本文中的早期建议（例如 float64、事件字段、WAL 轮转、失败命令持久化等）直接当作已实现行为或当前协议；发生冲突时，以对应后续实施证据及已冻结的 Stage 3 文档为准。  
> - 整理原则：保留原始章节和历史语义；本副本的修订不得改写历史测试结果，不把 SIGKILL 描述为断电，也不把未覆盖故障标记为 PASS。  

---

# crypt-exchange 阶段二 · 步骤 2.1：订单事件与持久化架构设计报告

> 日期：2026-12-16  
> 范围：仅代码调查与设计，**未修改任何业务代码、测试、配置、依赖或数据库**；未实现 WAL/Snapshot/Event Sourcing。  
> 基线：本地 `dev` 分支，提交 `f742f57`（引入单写者 Engine）、`ff96fd3`（停止市价单 taker 成交后的继续遍历）。  
> 说明：文中明确区分 **【现状】**（源码事实）、**【设计建议】**、**【待确认】**；文件路径均相对项目根目录 `/data/workspace/tmp/crypt-exchange`。

---

## 0. 结论速览（对应开篇 7 个问题）

1. **订单状态如何变化？**  
   【现状】没有状态字段，仅用 `Order.Size` 是否归零判断成交；限价单只挂单不撮合，市价单为一次性 taker 且不入簿。  
   【设计建议】引入显式状态 `NEW → OPEN / PARTIALLY_FILLED / FILLED / CANCELED / REJECTED`，并增加 `originalSize`、`filledSize`、`version`、`clientOrderID` 等订单元数据。

2. **一笔交易如何产生多个成交记录？**  
   【现状】`Limit.Fill` 在每个档位内逐笔产生 `Match`，`PlaceMarketOrder` 跨多档聚合为 `[]Match`，HTTP 返回 maker 侧订单 ID、价格、成交量（`engine/engine.go:197-212`、`main.go:124-131`）。  
   【设计建议】每笔 taker-maker 撮合产生一条 `TradeExecuted`（含唯一 `tradeID`、takerOrderID、makerOrderID、price、quantity），随后按确定性顺序产生双方状态事件。

3. **如何保证订单簿状态和成交事件一致？**  
   【设计建议】单一 Engine goroutine 串行执行；先基于当前状态计算确定性事件批次，**WAL 追加并 fsync 成功后再 Apply 到内存订单簿**，最后回复 HTTP；崩溃恢复按事件重放，状态只由事件/快照推导。

4. **如何保证进程崩溃后能够恢复？**  
   【设计建议】Snapshot（某一 `EventSequence` 的完整状态）+ 后续 WAL 事件重放；启动时校验快照和日志校验和，截断不完整尾记录，重建订单簿与索引。

5. **如何保证已向客户端确认成功的订单不会丢失？**  
   【设计建议】成功响应前必须完成该命令事件批次写入 WAL 并 `fsync`；fsync 失败 fail-stop，不返回成功；恢复时重放已持久化事件。

6. **如何避免重复执行订单？**  
   【设计建议】引入可选 `ClientOrderID`/幂等键与持久化结果索引；命令在分配订单 ID 前查重，重复键直接返回首次结果；配合 WAL 事件序号/幂等 Apply 防止重放重复施加状态。

7. **如何通过 Snapshot + WAL 快速恢复交易状态？**  
   【设计建议】快照保存 `lastEventSeq`、`lastWALSeq`、ID 分配器、存活挂单（OPEN/PARTIALLY_FILLED）与幂等索引；加载后仅重放 `eventSeq > snapshot.lastEventSeq` 的事件，重新计算档位/总量索引，最后通过一致性校验后进入 Ready。

---

## 1. 当前架构与数据流

### 1.1 进程与模块结构

```text
main.go (Echo HTTP :3000)
  POST /order        → Exchange.handlePlaceOrder ─┐
  DELETE /order/:id  → Exchange.cancelOrder      ├─ Submit(ctx, Command) ─→ Engine.cmds (chan, cap 1024)
  GET /book/:market  → Exchange.handleGetBook    ┘                              │
                                                                                ▼
                                                              唯一 Engine goroutine (Engine.run)
                                                                  ├─ CmdPlaceOrder
                                                                  ├─ CmdCancelOrder
                                                                  └─ CmdGetBook
                                                                        │
                                                                        ▼
                                                          orderbook.Orderbook (内存，无锁，单写者独占)
                                                          asks/bids/AskLimits/BidLimits/Orders
                                                                        │
                                                                        ▼
                                                             Reply (chan cap 1) → HTTP JSON 响应
```

【现状】代码文件与职责：

| 文件 | 职责 | 关键位置 |
|---|---|---|
| `main.go` | HTTP 路由、请求解析与校验、向 Engine 提交命令、格式化响应 | 路由 `main.go:20-23`；下单 `:84-136`；查询 `:153-198`；撤单 `:200-227` |
| `engine/engine.go` | 单写者命令队列、执行、Sequence、生命周期、快照查询 | `Engine` `:100-111`；`Command` `:60-68`；`Reply` `:91-96` |
| `orderbook/orderbook.go` | 订单、档位、匹配、撮合算法 | `Order` `:20-26`；`Limit` `:68-77`；`PlaceMarketOrder` `:251-292`；`PlaceLimitOrder` `:296-319`；`CancelOrder` `:241-246` |
| `engine/engine_test.go` | 并发、关闭、查询隔离、市价单等 Engine 测试 | 11 个测试函数 |
| `main_test.go` | HTTP 生命周期/错误格式测试 | `:36-176` |
| `orderbook/orderbook_test.go` | 订单簿撮合、跨档、零成交修复等测试 | `:21-489` |
| `docs/STAGE2_DESIGN_REPORT.md` | 本设计报告 | 本次新增 |

【现状】当前无 `docs/` 目录、无持久化层、无 WAL/Snapshot/事件模型。

### 1.2 Engine 每条命令的完整执行顺序

```text
HTTP Handler 解析/校验请求
  → Engine.Submit(ctx, cmd)                         engine/engine.go:275-286
      ├─ ctx 为 nil 用 Background
      ├─ cmd.Reply 为 nil 时创建 cap=1 channel
      ├─ Enqueue(cmd)                              engine/engine.go:289-307
      │    ├─ 校验 Reply channel 非 nil 且 cap>=1
      │    ├─ 获取 RLock，若 closed 返回 ErrEngineClosed
      │    └─ 将 cmd 发送到 cmds channel（可选响应 stop）
      └─ Wait(ctx, cmd.Reply)                      engine/engine.go:310-334
           ├─ 收到 Reply：有 Err 返回 res+err，否则返回 res,nil
           ├─ ctx.Done()：返回空 Reply 与 ctx.Err()（命令仍在队列/执行）
           └─ Engine done：再非阻塞尝试读一次 Reply，否则 ErrEngineClosed
  → Engine.run()                                   engine/engine.go:126-143
      ├─ select cmds / stop
      ├─ 每条命令调用 exec(cmd)
      └─ stop 关闭后排空 cmds 中已入队命令再退出
  → Engine.exec(cmd)                               engine/engine.go:145-152
      ├─ reply := execute(cmd)                     engine/engine.go:154-184
      ├─ 若 reply.Err == nil：e.seq++; reply.Sequence = e.seq
      └─ deliver(cmd.Reply, reply)                 engine/engine.go:348-356（非阻塞发送）
  → execute(cmd)                                   engine/engine.go:154-184
      ├─ defer recover：任意 panic 包装为 ErrInsufficientLiquidity
      ├─ CmdPlaceOrder：placeOrder(args)           :186-216
      ├─ CmdCancelOrder：cancelOrder(args)         :218-232
      ├─ CmdGetBook：getBook(args)                 :234-271
      └─ nil 参数/未知命令类型返回 ErrInvalidCommand
```

各命令在 Orderbook 上的行为【现状】：

- **CmdPlaceOrder / LIMIT**（`:193-196`）：`NewOrder` 后调用 `PlaceLimitOrder`，只插入档位与 `ob.Orders` 索引，**不主动撮合**（`orderbook/orderbook.go:296-319`）。
- **CmdPlaceOrder / MARKET**（`:197-212`）：`NewOrder` 后调用 `PlaceMarketOrder`（`orderbook/orderbook.go:251-292`），taker 不加入 `ob.Orders`；返回按档位优先级产生的 `Match` 列表，Engine 将对手方（maker）ID、价格、成交量转换成 `[]MatchedOrder`。
- **CmdCancelOrder**（`:218-232`）：先按 `ob.Orders[OrderID]` 查订单，且要求 `order.Limit != nil`；再调用 `ob.CancelOrder` 从档位与 `Orders` 删除。
- **CmdGetBook**（`:234-271`）：读取总买卖量，遍历 `Asks()`/`Bids()` 构造 `OrderSnapshot` 值拷贝；`Asks()/Bids()` 会原地排序底层档位切片（`orderbook/orderbook.go:364-373`）。
- **Engine.Close**（`:338-346`）：写锁置 `closed=true`、关闭 `stop`，等待 `done`；幂等。`Enqueue` 的 RLock 与 Close 的写锁互斥，命令不会在关闭过程中丢失或重复提交。

### 1.3 Orderbook 数据结构与原始/派生数据

【现状】核心类型（`orderbook/orderbook.go`）：

- `Order`（`:20-26`）：`Id int64`（随机 `rand.Intn(1000000)`，`:39-48`）、`Size float64`（剩余数量，原地修改）、`Bid bool`、`Limit *Limit`、`Timestamp int64`。
- `Limit`（`:68-77`）：`Price float64`、`Orders Orders`、`TotalVolume float64`。
- `Orderbook`（`:229-237`）：`asks []*Limit`、`bids []*Limit`、`AskLimits map[float64]*Limit`、`BidLimits map[float64]*Limit`、`Orders map[int64]*Order`。
- `Match`（`:11-17`）：`Ask *Order`、`Bid *Order`、`SizeFilled float64`、`Price float64`。

| 数据 | 性质 | 说明 |
|---|---|---|
| 挂单的 `Id`、`Bid`、`Timestamp`、所属价格、剩余 `Size`、同档先后顺序 | **原始业务状态** | 但当前缺原始委托量、累计成交量、状态、订单版本、类型、客户端幂等键 |
| 已成交/已撤单的终态记录 | **原始业务事实（当前内存中缺失/不完整）** | 当前成交只存在临时 `Match` 返回值；已成交挂单仍可能留在 `ob.Orders` 且 `Limit == nil` |
| `Limit.Orders` 中的排列顺序 | **原始状态（FIFO 优先级）** | 依赖 `Timestamp` 升序且使用 `sort.Sort`（非稳定排序，同毫秒存在并列风险） |
| `Limit.TotalVolume` | **派生数据** | 可由该档位 `Orders` 的剩余 `Size` 求和得到，但当前增量维护（`:84-88`、`:93-111`、`:123-139`） |
| `ob.asks` / `ob.bids` 切片顺序 | **派生数据** | 可由 `AskLimits`/`BidLimits` 重建；`Asks()/Bids()` 原地排序 |
| `AskLimits` / `BidLimits` / `Orders` 映射 | **派生索引** | 可由存活订单/档位重建；但当前 `Orders` 不在成交后清理（见风险） |
| 总买量/总卖量 | **派生数据** | 遍历档位 `TotalVolume` 求和（`:344-361`） |

【现状】`Match` 仅作为撮合返回值，不是持久化事实；`PlaceLimitOrder` 无类型区分；`PlaceMarketOrder` 的 taker 订单对象在完成后丢弃（不在 `Orders` 中）。`Limit.DeleteOrder`（`:93-111`）在成交移除挂单时只从档位删除，**不会从 `ob.Orders` 删除**，导致已成交挂单残留 `Limit == nil` 的记录；撤单时从 `Orders` 删除（`orderbook/orderbook.go:241-246`）。`Engine.cancelOrder` 对 `order.Limit == nil` 返回 `ErrOrderNotFound`（`engine/engine.go:224-227`），避免了空指针 panic，但 map 残留问题仍在。

### 1.4 HTTP API 与 Engine 执行/客户端取消的关系

【现状】接口（`main.go`）：

| API | 请求 | 成功响应 | 错误响应 |
|---|---|---|---|
| `POST /order` LIMIT | `{"type":"LIMIT","bid","size","price","market"}` | `200 {"msg":"limit order placed"}`（`:118-122`） | JSON 解析失败/类型非法：`417`；未知 market/流动性不足：`400 {"msg": "..."}`；Engine 关闭：`503` |
| `POST /order` MARKET | 同上 `type=MARKET` | `200 {"matches":[{"id","price","size"},...]}`（`:124-135`） | 同上；流动性不足由 Engine recover 转为 `ErrInsufficientLiquidity` |
| `DELETE /order/:id` | 路径订单 ID | `200 {"msg":"order cancelled"}`（`:224-226`） | 非法 ID/订单不存在：`400 {"msg":"order not found"}`（`:201-206`、`:219-221`）；**market 固定为 ETH**（`:211`） |
| `GET /book/:market` | 路径 market | `200 {"totalBidVolume","totalAskVolume","asks":[...],"bids":[...]}`（`:169-197`） | 未知 market：`400 {"msg":"market not found"}` |

关键时序事实：

- Handler 调用 `ex.engine.Submit(c.Request().Context(), cmd)`（`main.go:99-108`、`:156-159`、`:208-214`），只有 `Submit` 返回成功 Reply 后才写 HTTP 成功响应（`:118-135`、`:197`、`:224-226`）。**当前没有 WAL，成功响应只代表内存状态已修改，不代表已持久化。**
- `Submit` 先 `Enqueue` 再 `Wait`，`ctx` 未参与入队（`engine/engine.go:275-286`）；客户端请求取消/超时只会让 `Wait` 返回 `ctx.Err()`（`:321-322`），**已入队命令仍会执行**并消耗 Sequence（若成功）并写入容量 1 的 Reply channel；Handler 对 context 错误直接 `return err`（`main.go:110-112`、`:161-163`、`:216-218`）。
- `httpErrorHandler` 仅 `fmt.Println(err)`，不写响应体（`main.go:30-32`）；无自定义请求超时处理；HTTP 当前无 `accept` 重试幂等键。
- **失败响应语义**：未知市场、流动性不足、非法订单/撤单 ID 当前均被转为 400/503；这些异常修复已存在于阶段 1 提交中（`CHANGELOG.md`）。

### 1.5 现有测试总结

【现状】测试清单：

| 测试文件 | 测试 | 已覆盖行为 |
|---|---|---|
| `orderbook/orderbook_test.go` | `TestLimit`、`TestPlaceLimitOrder`、`TestPlaceMarketOrder`、`TestPlaceMarketOrderMultiFill`、`TestPlaceMarketOrderStopsWhenTakerFilled`、`TestOrderMethods`、`TestLimitFill`、`TestOrderbookTotals`、`TestOrderSorting`、`TestCancelOrder`、`TestProgress` | 档位增删、限价挂单、市价部分成交、跨档成交、撤回、零成交修复（买卖两侧多场景）、排序、总量 |
| `engine/engine_test.go` | 11 个测试：并发下单/撤单、重复撤单、撤单与新单并发顺序、并发查询、关闭后提交、快照隔离、并发提交与关闭、关闭排空、客户端取消等待、引擎层跨档成交 | 单写者串行、Sequence 连续性、快照隔离、关闭生命周期、竞态安全 |
| `main_test.go` | `TestHTTPOrderLifecycleAndBookFormat`、`TestHTTPErrorsPreserveFormat` | HTTP 成功/失败响应格式、订单生命周期、部分成交、重复撤单、未知市场/非法类型错误 |

**缺少的测试（后续阶段需补）**：

- 当前无持久化实现，因此没有 WAL 追加/截断/校验和/断电恢复测试；
- 无订单状态字段、状态转换、OrderID 唯一性、OrderVersion 测试；
- 无 ClientOrderID/幂等重试、HTTP 超时后重试、Engine 重启再次提交测试；
- 无 Snapshot 生成/原子替换/与 WAL 衔接/损坏回退测试；
- 无多市场（仅 ETH）、多命令批次原子性、日志损坏人工介入流程测试；
- 无负数量/零数量/负价格、Limit 立即撮合（当前未实现）、并发多市场恢复测试；
- 无基于真实文件系统的 `fsync`/进程崩溃模拟测试（现有全部为内存测试）。

---

## 2. 订单生命周期设计

### 2.1 现状（无显式状态机）

【现状】：

- `Order` 无 `Status`、`OriginalSize`、`FilledSize`、`Version`、`ClientOrderID`、`OrderType` 字段（`orderbook/orderbook.go:20-26`）。
- 订单是否成交仅由 `Size == 0` 推断（`IsFilled`，`:33-36`）；`fillOrder` 原地扣减 `Size`（`:161-169`）。
- 限价单：`PlaceLimitOrder` 直接放入订单簿并登记 `Orders`（`:296-319`），没有“创建→撮合→挂单”流程，也不检查价格、数量合法性；限价单当前永远不成交（没有 limit 撮合）。
- 市价单：`placeOrder` 创建临时 `Order` 后调用 `PlaceMarketOrder`（`engine/engine.go:197-212`）；taker 不进入 `ob.Orders`；`PlaceMarketOrder` 撮合前检查总对手量，不足直接 panic（`orderbook/orderbook.go:256-259`、`:274-277`），由 Engine recover 转为错误；成交后 taker 丢弃，不记录历史订单。
- 部分成交：挂单 `Size` 减少，`Limit.TotalVolume` 减少；挂单 `Limit` 保持，直到 `Size==0` 被 `DeleteOrder` 移出档位（`orderbook/orderbook.go:116-142`）；但未记录原始数量/累计成交量/部分成交状态。
- 撤单：`CancelOrder` 只移除 `o.Limit` 所属档位并从 `ob.Orders` 删除（`:241-246`）；对已成交（`Limit==nil`）或不存在订单由 Engine 返回 `ErrOrderNotFound`（`engine/engine.go:224-227`）；重复撤单第二次返回 400 `order not found`。
- 市价单流动性不足：precheck panic 发生在任何撮合/状态修改前（`:254-277`），Engine recover 返回错误 Reply，Sequence 不增加。
- 订单 ID：`NewOrder` 使用 `rand.Intn(1000000)`（`orderbook/orderbook.go:41-42`），仅 100 万空间，非单调、可能碰撞；碰撞会覆盖 `ob.Orders[o.Id]`（`:316`）。
- 无订单版本号；无幂等键；无 Tick/Trade ID；Order 时间戳取 `time.Now().UnixMilli()`（`:46`）。

### 2.2 【设计建议】订单状态机

引入持久化订单记录（可独立于撮合数据结构，不要求重写 Orderbook 内部算法）：

```text
                 ┌─────────────┐
                 │    NEW      │  已通过基础校验/分配 OrderID（瞬时）
                 └──┬───────┬──┘
       限价单挂单/ │       │ 市价单撮合 / 校验失败
       剩余量入簿   │       ├──────────────────────────┐
                    ▼       ▼                          ▼
                 ┌─────┐  ┌────────────────────┐   ┌──────────┐
                 │ OPEN│  │ PARTIALLY_FILLED   │   │ REJECTED │
                 └─┬─┬─┘  └───────┬──────┬─────┘   └──────────┘
                   │ │            │      │
          撤单     │ │ 成交        │ 成交 │ 撤单
                   │ ▼            ▼      │
                   │ ┌──────┐  ┌────────┐│
                   └▶│CANCELED│  │ FILLED ││
                     └──────┘  └────────┘│
                                        │
                       PARTIALLY_FILLED ─┘── 撤单 → CANCELED
```

状态定义【设计建议】：

| 状态 | 定义 | 终态 |
|---|---|---|
| `NEW` | 订单已创建/校验并分配 ID，尚未挂入订单簿；用于事件流起点与瞬时处理阶段 | 否 |
| `OPEN` | 限价单剩余量已挂入订单簿，可被后续 taker 撮合或撤单 | 否 |
| `PARTIALLY_FILLED` | 至少有一笔成交且剩余量 `remainingSize > 0`；挂单仍在簿中可继续成交或撤单 | 否 |
| `FILLED` | 累计成交量 == 原始委托量，`remainingSize == 0`，不可再撤单/成交 | 是 |
| `CANCELED` | 用户撤销了剩余量（可能在 OPEN 或 PARTIALLY_FILLED 后），`remainingSize == 0`，累计已成交量保留 | 是 |
| `REJECTED` | 订单在进入撮合/入簿前被拒绝（非法参数、市场不存在、流动性不足、幂等冲突等），无成交、未入簿 | 是 |

针对要求逐项回答：

1. **限价单创建后何时进入 OPEN？**  
   【现状】创建即挂入订单簿（无撮合逻辑）；【设计建议】`OrderAccepted` 后，若当前版本不做立即撮合则直接 `OrderOpened`（状态 OPEN）；若未来开启限价立即撮合，则先在 NEW 阶段撮合，剩余量再 `OrderOpened`。
2. **限价单立即成交时如何处理？**  
   【现状】**当前实现不存在限价立即成交**（`PlaceLimitOrder` 只挂单）；设计状态机为未来保留：NEW → 逐笔 `TradeExecuted`/`OrderPartiallyFilled`/`OrderFilled`；若全部成交则终止于 FILLED，不进入 OPEN；若部分成交且剩余量挂簿则转入 OPEN（或保持 PARTIALLY_FILLED 并挂簿，设计建议统一：先成交事件，剩余量入簿时发 `OrderOpened`，状态映射为 OPEN/PARTIALLY_FILLED 需固定一个语义，见风险待确认）。
3. **部分成交后剩余数量如何记录？**  
   建议订单记录同时保留 `originalSize`、`filledSize`、`remainingSize`（`originalSize = filledSize + remainingSize`，撤单后 `originalSize = filledSize + canceledSize`）；每次成交通过 `TradeExecuted` 与订单状态事件更新并递增 `orderVersion`；不再仅依赖 `Order.Size` 推断。
4. **完全成交后是否允许撤单？**  
   不允许。订单进入 FILLED（`remainingSize=0`）后撤单返回明确错误/无操作（【现状】已成交挂单残留 `ob.Orders` 会因 `Limit==nil` 被 Engine 判为 `ErrOrderNotFound`，行为等价“不允许”，但依赖内存残留；【设计】应显式按状态判断并返回统一终态错误/幂等响应）。
5. **部分成交订单撤单后如何记录已成交和剩余数量？**  
   发 `OrderCanceled`：`canceledSize = remainingSize`（撤单时剩余量），保留 `filledSize`（累计已成交）、`remainingSize=0`，状态 CANCELED，`originalSize = filledSize + canceledSize`；此前每笔 `TradeExecuted` 仍保留在 WAL 中可审计。
6. **市价单是否需要独立的订单状态？**  
   需要（至少记录为订单实体以便成交追溯和幂等），但市价单**永不处于 OPEN/挂簿**；【现状】taker 完全在内存临时对象中完成，不进入 `Orders`/无历史。设计建议市价单走 `NEW → (PARTIALLY_FILLED) → FILLED` 或 `NEW → REJECTED`；v1 可保持“流动性检查通过后全量成交/否则整单拒绝”的语义，不再直接 panic。
7. **流动性不足时订单状态如何处理？**  
   【现状】`PlaceMarketOrder` 在撮合前 panic；Engine recover 返回错误 Reply，Seq 不分配，订单簿不变，无订单记录。设计建议：记录/返回 `REJECTED`（原因 `INSUFFICIENT_LIQUIDITY`），不发 Trade 事件，订单状态终态拒绝；若未来支持部分成交市价单，则成交部分落事件、剩余部分按明确策略（取消/拒绝/剩余挂簿）处理——v1 建议保留当前“整单拒绝、不部分成交”语义以避免行为变化。
8. **订单 ID 如何保证唯一？**  
   【现状】随机数不可靠；【设计建议】由单写者 Engine 维护持久化单调递增 `nextOrderID`（int64/uint64 从 1 递增），在 WAL/快照中保存；事件和快照携带实际 ID，重放不重新生成；同理 `nextTradeID`、`nextEventSeq`、`nextWALSeq`。建议不要使用时间戳或随机数。
9. **订单状态变化是否需要独立版本号？**  
   建议需要 `orderVersion uint64`：订单每次状态/数量变化递增，事件携带产生变化后的版本；用于幂等校验、快照恢复校验、客户端查询乐观并发与防止旧事件重复应用；与全局 `EventSequence` 分离。

---

## 3. 领域事件模型设计

### 3.1 四类概念严格区分

| 概念 | 定义 | 当前代码位置/示例 | 是否持久化 |
|---|---|---|---|
| **Command** | 客户端/内部请求的意图，可能失败，不是事实 | `engine.Command`：`CmdPlaceOrder`、`CmdCancelOrder`、`CmdGetBook`（`engine/engine.go:37-68`）；`PlaceOrderArgs`、`CancelOrderArgs` | 不直接作为 WAL 唯一内容（见 §4.1 对比） |
| **Domain Event** | 已发生的不可变业务事实，是 WAL/重放的核心 | 本次新增设计的 `OrderAccepted`、`TradeExecuted` 等 | **是（WAL 主记录）** |
| **State** | 当前内存订单簿与订单记录，可由事件/快照重建 | `orderbook.Orderbook`、`Order`、`Limit`；Engine `orderbooks`（`engine/engine.go:100-101`） | Snapshot 保存；WAL 重放恢复 |
| **Response** | 给客户端的传输结果，可投影/格式化，不等于事件 | `main.go` JSON：`matches`（maker ID/price/size）、`msg`、`BookSnapshot`；`engine.Reply`（`engine/engine.go:91-96`） | 不持久化（幂等结果可持久化/重算） |

**正交关系说明**：Command 触发 0..N 个 Domain Event；事件按顺序 Apply 产生 State；HTTP Response 由命令执行结果/事件投影得到；查询命令 `CmdGetBook` 不产生领域事件，也不应写入 WAL。

### 3.2 事件通用信封（建议）

```ts
interface DomainEventEnvelope {
  eventSeq: number        // 全局单调递增、持久化、无空洞；WAL 事件序号
  eventType: string       // 枚举：OrderAccepted / OrderRejected / ...
  schemaVersion: number   // 事件结构版本，v1=1
  timestamp: number       // Unix 毫秒墙钟（仅作时间标识）
  market: string          // 如 "ETH"
  payload: object         // 事件特有字段
}
```

- `eventSeq` 由单写者 Engine 在写入 WAL 前分配（同一命令批次内连续递增），恢复时从 Snapshot/WAL 的 `lastEventSeq` 继续，**禁止重启后从头复用**。
- 事件内所有时间戳为 Unix 毫秒；耗时/顺序判定使用 `eventSeq`/单调时钟，不依赖墙钟排序（与 Activity 设计无关，本项目仅用 Unix 毫秒作为事件时间信息）。
- 版本号 `schemaVersion` 用于未来日志格式升级。

### 3.3 事件定义清单

| 事件名称 | 触发条件 | 必需字段 | 可选字段 | 事件顺序/关联 | 价格/数量 | 时间字段 | 序号/ID |
|---|---|---|---|---|---|---|---|
| `OrderAccepted` | 命令通过基础校验、幂等检查，分配 `orderID` 后（订单进入 NEW） | `eventSeq`, `time`, `market`, `orderID`, `side(BID/ASK)`, `orderType(LIMIT/MARKET)`, `originalSize` | `clientOrderID`, `requestID`, `limitPrice`（市价单无，LIMIT 必需建议必填） | 每订单/命令的首个事件（被拒绝且无订单实体时除外） | `originalSize > 0`；LIMIT 价需合法 | Unix ms | `eventSeq`；关联 `orderID` |
| `OrderRejected` | 校验失败/市场不存在/流动性不足/幂等冲突；订单无法进入撮合或入簿 | `eventSeq`, `time`, `reason`, `orderType`, `side`（若可解析）, `requestedSize` | `orderID`（若已分配）, `clientOrderID`, `requestID`, `limitPrice` | 取代 Accepted/Opened 的终态事件；或 Accepted 后的拒绝事件（取决于“先接受后域校验”策略，见 §3.5） | 无成交；`requestedSize` 原值 | Unix ms | `eventSeq` |
| `OrderOpened` | 限价单剩余量写入订单簿成为可撮合挂单（当前实现新限价单创建后立即） | `eventSeq`, `time`, `market`, `orderID`, `side`, `price`, `remainingSize`, `orderVersion` | `clientOrderID` | 发生在 `OrderAccepted` 之后；同档 FIFO 位置由事件顺序/下单序号确定 | `remainingSize > 0` | Unix ms | `eventSeq`；关联 `orderID` |
| `OrderPartiallyFilled` | 一笔或多笔成交后订单剩余量 `remainingSize > 0`（至少一笔成交）；按每笔成交后触发 | `eventSeq`, `time`, `market`, `orderID`, `tradeID`, `fillSize`, `cumulativeFilledSize`, `remainingSize`, `orderVersion` | `lastTradeID`（同 `tradeID` 可简化）、`clientOrderID` | 在对应 `TradeExecuted` 之后；每笔成交后分别更新 maker/taker 状态 | `fillSize > 0`，`remainingSize > 0`，`originalSize = cumulativeFilledSize + remainingSize` | Unix ms | `eventSeq`；关联 `orderID` + `tradeID` |
| `OrderFilled` | 成交后 `remainingSize == 0`（终态） | `eventSeq`, `time`, `market`, `orderID`, `tradeID`, `fillSize`, `cumulativeFilledSize`, `remainingSize(=0)`, `orderVersion` | `clientOrderID` | 在对应 `TradeExecuted` 之后；订单终态 | `fillSize > 0`，`cumulativeFilledSize == originalSize` | Unix ms | `eventSeq`；关联 `orderID` + `tradeID` |
| `OrderCanceled` | 用户撤单成功，订单原状态为 OPEN/PARTIALLY_FILLED | `eventSeq`, `time`, `market`, `orderID`, `canceledSize`, `cumulativeFilledSize`, `remainingSize(=0)`, `orderVersion` | `reason`, `clientOrderID`, `requestID` | 每订单最多一次终态事件；发生在该订单所有已成交 Trade 之后 | `canceledSize = 撤单前 remainingSize > 0`；`cumulativeFilledSize` 为之前累计成交量 | Unix ms | `eventSeq`；关联 `orderID` |
| `TradeExecuted` | taker 与 maker 撮合产生一笔成交（现 `Limit.fillOrder` 每对订单一次） | `eventSeq`, `tradeID`, `time`, `market`, `price`, `quantity`, `takerOrderID`, `makerOrderID`, `takerSide`, `makerSide` | `takerClientOrderID`, `makerClientOrderID`, `commandRequestID` | 每次撮合输出一个；按价格优先+时间优先顺序；作为同一笔成交对应的填充状态事件的来源 | `price > 0`？当前 price 可为 0/负未校验；`quantity > 0`（修复后保证） | Unix ms | `eventSeq`；`tradeID` 全局唯一；关联双方 orderID |

**字段语义建议**：
- `fillSize`/`quantity` 均表示单笔成交数量；累计量在订单状态事件中显式字段 `cumulativeFilledSize`，避免重放时做浮点累加差异（但 Apply 仍需校验与 Trade 汇总一致）。
- `orderVersion` 每个订单独立从 0/1 开始，每次状态/剩余量变化递增；`eventSeq` 全局连续；`tradeID` 全局递增。
- `makerOrderID`/`takerOrderID` 必须与实际账本对应；当前市价单 taker 不挂簿，事件模型中仍为其分配 `orderID` 并保留订单记录（状态可为 FILLED/REJECTED，不入簿）。

### 3.4 跨多个 maker 成交的事件序列示例

场景：卖盘 `makerA: 1 ETH @ 10000`、`makerB: 2 ETH @ 11000`；市价买 `takerT: 2.5 ETH`（当前 `PlaceMarketOrder` 行为：消耗 A 后消耗 B 的一部分，`matches` 返回 2 条；见 `orderbook/orderbook.go:251-292`、`engine/engine.go:197-212`）。

建议事件流（同一命令批次内按序写入 WAL）：

```text
1. OrderAccepted{orderID:T, side:BID, type:MARKET, originalSize:2.5}
2. TradeExecuted{tradeID:1, price:10000, quantity:1, taker:T, maker:A}
3. OrderFilled{orderID:A, tradeID:1, fillSize:1, cumulativeFilledSize:1, remainingSize:0, version:2}
4. OrderPartiallyFilled{orderID:T, tradeID:1, fillSize:1, cumulativeFilledSize:1, remainingSize:1.5, version:2}
5. TradeExecuted{tradeID:2, price:11000, quantity:1.5, taker:T, maker:B}
6. OrderPartiallyFilled{orderID:B, tradeID:2, fillSize:1.5, cumulativeFilledSize:1.5, remainingSize:0.5, version:2}
7. OrderFilled{orderID:T, tradeID:2, fillSize:1.5, cumulativeFilledSize:2.5, remainingSize:0, version:3}
```

说明：
- `TradeExecuted` 是经济事实（每条 match 一条）；`OrderFilled`/`OrderPartiallyFilled` 是**订单状态转移事实**，在对应 Trade 后按确定性顺序（先 maker 后 taker）出现；Apply 规则必须避免双倍扣减：Trade 负责成交记录/数量扣减/流动性索引变更，订单状态事件只负责状态/版本/累计结算校验（或反之，但实现需二选一并在事件契约中固定，推荐前者）。
- 当前 HTTP `matches` 只返回 2 条 maker 侧摘要（`main.go:124-131`），不等同于 7 条领域事件；Response 由事件投影/聚合得到，可保持现有 API 格式不变。
- 若流动性不足（如买 3.5 ETH 对卖盘合计 3 ETH），按当前实现顺序：校验通过前不产生任何成交；建议事件为 `OrderRejected`（无 Trade/OrderOpened），WAL 中无成交事件。

### 3.5 事件顺序与命令边界规则（建议）

- 单 Engine goroutine 串行：全局事件顺序 = 命令处理顺序内的事件顺序；每个命令的完整事件集合是一个**原子 WAL 批次**（见 §4.4）。
- 订单命令事件顺序模板：
  - 限价单（当前仅挂单）：`OrderAccepted → OrderOpened`。
  - 限价单若未来支持立即撮合：`OrderAccepted → (TradeExecuted → maker状态事件 → taker状态事件)* → [OrderPartiallyFilled/OrderFilled/OrderOpened 剩余挂单]`。
  - 市价单（当前全成/整单拒绝）：成功 `OrderAccepted → (TradeExecuted → maker状态事件 → taker状态事件)* → 终态`；失败 `OrderRejected`（是否先发 `OrderAccepted` 后 `OrderRejected` 见待确认，建议保持“结构性校验失败只发 Rejected；通过基础校验后域拒绝可 Accepted+Rejected 或仅 Rejected”固定策略）。
  - 撤单：`OrderCanceled`（幂等重复撤单/终态订单不产生新事件）；不存在/非法订单可由命令层拒绝记录或仅返回错误（见幂等章节）。
  - 查询：`CmdGetBook` 不产生领域事件、不写 WAL、不消耗 EventSequence。
- 同一命令内不能出现“Trade 已写但订单状态事件缺失”的半批次（由 WAL 批次原子记录保证）。

---

## 4. WAL 架构设计

### 4.1 WAL 记录什么：三种方案比较

| 方案 | 内容 | 优点 | 缺点 | 结论 |
|---|---|---|---|---|
| **原始 Command** | 持久化入队命令（类型、参数、请求 ID） | 记录小；可重放命令“重新撮合” | 重放依赖当前撮合代码与内存初始状态；`NewOrder` 使用随机 ID / `time.Now`（`orderbook/orderbook.go:39-48`）；同毫秒非稳定排序（`:63-66`、`:110`）；未来撮合算法变更会导致历史结果漂移；需要额外同步 ID/时间戳；无法直接表达撤单/成交终态 | 不推荐作为唯一 WAL 内容 |
| **领域事件（推荐）** | `OrderAccepted/Rejected/Opened/.../TradeExecuted/OrderFilled/OrderCanceled` | 自包含、确定性、可直接 Apply 还原状态；跨版本可重放；可审计；清楚表达成交与订单状态；不依赖随机/墙钟 | 每条命令事件数较多；需要新增事件生成/Apply 层与订单元数据 | **第一版推荐** |
| **状态变更/全量快照式记录** | 每命令记录变更后的订单簿或完整状态 diff | 恢复直接 | 日志体积大、难以审计、容易与业务代码耦合 | 不采用；全量状态仅用于周期性 Snapshot |

【设计建议】**WAL 主记录 = 领域事件批次**（每个命令一组有序领域事件，作为一个原子记录写入）。对失败命令：若携带幂等键/已形成 `OrderRejected` 事实，可记录拒绝事件/幂等结果（保证重试返回相同结果）；纯查询、非法 JSON、无业务状态变化的请求不写 WAL。

### 4.2 WAL 写入时机与顺序

**推荐写前性原则（目标架构）**：

```text
Engine 收到命令
  → 校验参数/查幂等索引（只读）
  → 在“暂存状态/事务上下文”中计算撮合结果，产出确定性事件批次
       （此时不提交 live Orderbook；若需要在现有 in-place 算法上实现，
        可先作用于市场级副本/临时 Orderbook，或把撮合改写为 plan+apply）
  → 分配 eventSeq / walSeq / tradeID / orderID，构造 WAL EventBatch 记录
  → WAL.Append(batch) + file.Sync()  ← 失败则终止命令且不修改 live 状态
  → 将事件批次 Apply 到 live Orderbook 与订单状态表
  → 更新内存幂等结果索引
  → 向 Reply channel 投递成功结果 → HTTP 返回成功
```

关键保证：

- **日志先于状态变更持久化**：live 内存状态只在 WAL `Append + fsync` 成功之后 Apply；崩溃前未提交的暂存变更丢弃。
- **确认语义**：HTTP 成功响应只能在 fsync 成功后发出；`file.Sync()` 失败视为致命错误（fail-stop，停止接收新命令并退出/重启恢复），绝不能返回成功。
- **不重复执行**：WAL 只包含已提交批次，恢复按事件序号重放；命令重试通过幂等键返回首次结果；事件 Apply 按 `eventSeq`/`version` 校验拒绝重复。
- 若 v1 为最小改动先实现“执行内存 → 写 WAL → 回复”（执行后写日志），可保证客户端确认不早于持久化，但**不满足严格 WAL 先于内存状态**，且写日志失败需要终止引擎；作为过渡方案需明确记录为待确认折中，推荐直接采用暂存/克隆后写 WAL 再 Apply 的目标顺序。

### 4.3 日志记录格式（建议 v1）

使用 Go 标准库 `encoding/binary` + `encoding/json`，二进制固定帧头 + JSON payload，便于排查与独立演进。

```text
┌────────────┬──────────┬──────────┬───────────┬──────────────┬──────────────┬──────────────┬───────────┐
│ magic 4B   │ ver 1B   │ type 1B  │ flags 2B  │ walSeq 8B    │ timestamp 8B │ payloadLen 4B│ crc32 4B  │
│ "CXWL"     │ schema=1 │ 记录类型 │ 预留      │ 记录序号     │ Unix 毫秒    │ payload 长度 │ 校验和    │
└────────────┴──────────┴──────────┴───────────┴──────────────┴──────────────┴──────────────┴───────────┘
│ payload (payloadLen 字节，当前为 JSON EventBatch，内含有序 DomainEvent 列表与 eventSeq/commandID/幂等键) │
└──────────────────────────────────────────────────────────────────────────────────────────────────────┘
```

- `magic` + `ver`：识别文件格式与版本；未来升级可拒绝不兼容版本或迁移。
- `type`：记录类型枚举，v1：`1 = EventBatch`（一个命令产生的有序事件批次）；预留 `2 = SnapshotMarker` 等（或快照独立文件不用 WAL 记录）。
- `walSeq`：WAL 记录级全局单调序号（每个批次 +1）；`timestamp`：Unix 毫秒墙钟（仅时间信息，不用于排序）。
- `payloadLen`：上限校验（例如 ≤ 1 MiB），防止损坏导致超大分配。
- `crc32`：推荐 CRC32C（Castagnoli）或 IEEE，覆盖帧头（除 CRC 字段本身）+ payload。
- payload EventBatch 内含：`batchVersion`、`commandType`、`requestID`/`clientOrderID`（可选）、`events[]`（每个事件含 `eventSeq`、`eventType`、`timestamp`、`market`、必填字段...）、可选幂等结果摘要。
- 浮点：沿用现有 `float64` 价格/数量，编码/解码需校验有限非负数与精度回读一致；长期若需严格金融精度，可将价格/数量改为定点整数/字符串（【待确认】，见风险章节）。

### 4.4 WAL 文件管理

- **目录/命名【设计建议】**：
  - 数据目录 `./data/`（可通过配置覆盖，本阶段不实现配置）；
  - WAL 文件：`data/wal/wal-0000000000000001.log` 等（20 位段起始 `walSeq` 或段编号）；
  - 快照：`data/snapshots/snapshot-<eventSeq>.json`，写入先 `.tmp`；
  - 元数据/当前快照指针：可使用 `CURRENT` 文件或取目录中校验通过的最大 seq 快照；建议保留最近 2 个快照。
- **追加写**：单个活跃 WAL 文件使用 `O_APPEND`/顺序写；每条批次记录一次完整写入（header+payload），避免并发写（单 Engine goroutine）。
- **fsync 策略**：所有状态变更命令在返回成功前同步 `file.Sync()`；同命令的多条事件打包为一个批次只 fsync 一次；查询不写盘、不 fsync；文件创建/轮转后对目录 fsync；可选未来组提交（batching）但 v1 保持一命令一 fsync（个人项目吞吐可接受，简单可靠）。
- **轮转**：按文件大小（例如 64 MiB）或事件数轮转；轮转只切换新文件，不改旧文件；快照成功后回收旧段。轮转点必须保持整批次边界（批次记录不可跨文件）。
- **启动恢复**：
  1. 打开目录校验锁（建议单实例文件锁，防止双进程同时写 WAL）；
  2. 寻找最新有效快照；若无快照从 `eventSeq=0` 开始；
  3. 按文件名顺序扫描 WAL 段：逐条读取帧头→校验 magic/ver/长度/CRC→解析 payload；遇到文件尾不完整帧/半写头允许作为崩溃尾部；若 CRC 错误发生在中间（后面仍有数据/非最后可恢复尾）视为损坏；
  4. 仅重放 `eventSeq > snapshot.lastEventSeq` 的事件，维护 `lastEventSeq`/`lastWalSeq`/`lastOrderID`/`lastTradeID` 严格连续性；
  5. 校验通过后重建订单簿与索引，进入 Ready；恢复期间拒绝接收请求（或命令入队但暂不执行，建议直接延迟启动 HTTP 监听）。
- **损坏处理**：
  - **尾部截断**：最后一条记录不完整/CRC 失败且位于文件末尾 → 回退到最后完整记录 offset，截断文件（记录日志/告警）。这是正常崩溃半写场景；
  - **中间损坏**（后面存在有效记录或非尾帧失败）→ 不静默跳过；启动失败，保留现场并需人工介入/从备份恢复；
  - 快照校验失败 → 尝试上一个保留快照；若无，全量重放 WAL 或拒绝启动；
  - 序号重复/跳跃 → 拒绝启动并报告。
- **截断/清理**：只有新快照持久化（fsync+rename+目录 fsync）且其 `lastEventSeq`/`lastWalSeq` 确认后，才删除/轮转已完成覆盖的 WAL 段；任何时刻必须保持“最新快照 S + 所有 `eventSeq > S` 的 WAL”可恢复；崩溃在任何清理步骤都不会同时丢失快照和日志（先写新快照，后删旧 WAL）。

### 4.5 多市场设计

【设计建议】v1 **所有市场共用单一 Engine、单一 WAL、全局 `eventSeq`/`walSeq`**：

- 当前单写者串行执行所有市场命令，全局日志顺序即真实处理顺序；多市场恢复顺序天然确定，无需跨文件协调；
- 每条事件携带 `market` 字段，重建时路由到对应市场 Orderbook；
- Snapshot 一次包含全部市场（单引擎暂停间隙生成），避免跨市场快照不一致；
- 不为每个市场建立独立 WAL（会引入多 writer/多文件协调与跨市场没有业务关联的浪费；只有未来多 Engine 分片时再考虑按市场分片 WAL + 全局 offset/CURRENT 协调，见风险/后续演进）。

---

## 5. Sequence 与幂等设计

### 5.1 当前 Sequence 的真实语义（事实）

- 位置：`engine/engine.go:145-152`。`reply := e.execute(cmd)` 后仅在 `reply.Err == nil` 时 `e.seq++` 并写 `reply.Sequence`；失败命令 Sequence=0（零值）。
- **成功执行的命令序号**：成功下单、成功撤单、成功查询（`CmdGetBook`）都会消耗一个序号；`CmdGetBook` 虽是只读但会调用 `Asks()/Bids()` 原地排序订单簿（`orderbook/orderbook.go:364-373`），当前也被计为“成功处理命令”。
- **失败命令不消耗**：流动性不足、订单不存在、市场不存在、非法命令类型等 Sequence=0，下一成功命令继续递增（序号连续无空洞）。
- **客户端取消等待**：`Submit` 先入队后等待（`:275-286`）；ctx 取消发生在 `Wait`（`:321-322`）不会取消已入队命令，若命令最终成功 `e.seq` 仍会递增并写入 Reply channel（容量 1），但调用方拿到 `context.Canceled`/空 Reply，收不到该序号。
- **并发**：`Enqueue` 向 channel 发送、单 goroutine 按实际取出顺序执行；`e.seq` 严格按成功命令的实际处理顺序递增，不依赖时间戳。
- **非持久化**：`NewEngine` 初始 `seq=0`（`:113-124`）；重启即归零；无事件/订单版本。

### 5.2 【设计建议】Sequence 分层

不要把所有语义都塞进现有 `Engine.seq`。建议明确分层：

| 序号 | 作用域 | 是否持久化 | 递增条件 | 用途 |
|---|---|---|---|---|
| `CommandSequence`（可选保留现有 `Reply.Sequence`） | Engine 进程内 | 否（或可选持久化） | 建议仅命令/请求处理序号；是否含查询/失败需固定 | 调试/兼容现有 API；不建议用于事件重放 |
| `EventSequence` | 全局 | **是（WAL 内分配并保存）** | 每个领域事件 +1，恢复从 Snapshot/WAL 续接 | 事件唯一/顺序/重放过滤/审计 |
| `WALSequence`（`walSeq`） | WAL 记录级 | **是** | 每个 WAL 记录（事件批次）+1 | 文件定位、快照恢复起点/截断 |
| `OrderVersion` | 每订单 | **是**（可由事件重建） | 该订单每次状态/数量变更 +1 | 幂等应用、快照校验、客户端版本 |
| `TradeID` | 全局 | **是** | 每笔成交 +1 | 成交唯一关联 |
| `OrderID` 分配器 | 全局/市场 | **是**（nextID） | 新订单创建分配 | 替代随机 ID |

**具体建议**：

1. **保留现有 `Engine.seq` API 字段做兼容**，但将其明确为“进程内成功命令序号”，不参与持久化恢复；或者阶段 2 实现时仅保留内部使用，API 响应不变（当前 HTTP 响应不返回 Sequence，见 `main.go`）。
2. **新增 `EventSequence` 与 `WALSequence`**，由 WAL 层在提交时分配并持久化；查询 `CmdGetBook` **不产生事件、不消耗 EventSequence/WALSequence**。
3. **失败命令**：不消耗 EventSequence；若形成 `OrderRejected` 领域事件且需要幂等/审计，则写入事件批次并消耗 EventSequence/WALSequence；纯传输层非法请求不写 WAL。
4. **重启后不重复**：启动恢复读取 Snapshot 的 `lastEventSeq/lastWALSeq` 与 WAL 最大序号，取最大值 +1；WAL 记录序号必须严格递增连续；事件重放时拒绝 `eventSeq <= snapshot.lastEventSeq` 或重复 eventSeq。
5. 查询是否计现有 Sequence【待确认】：若要严格“状态变更序号”，建议让查询不消耗持久化序号（并在阶段 2 决定是否改变 `Reply.Sequence` 的现有行为；本次不修改）。

### 5.3 幂等方案（不修改当前 API 的定位）

【现状】无幂等键，无去重：
- 客户端重复 `POST /order`：产生两笔独立订单（随机 ID 不同；市价单可能重复成交）；
- HTTP 超时但 Engine 已成功：客户端重试会重复下单/撤单；当前 `CmdGetBook` 成功但 HTTP 连接断开的场景也一样；
- 撤单重试：第一次成功删除订单，第二次返回 400 `order not found`（`main.go:219-221`、`engine/engine.go:224-227`）；
- Engine 重启：内存状态归零（无持久化），不存在跨重启幂等。

【设计建议】引入可选 `ClientOrderID`（或 `IdempotencyKey`），本阶段只设计不实现 API：

- **请求字段扩展（未来阶段）**：`PlaceOrderReq` 增加可选 `clientOrderId`（字符串，建议 1..64 字符，限制安全字符集如 `[A-Za-z0-9_-]`，缺省则不做跨请求去重）；`CancelOrderReq` 可增加 `idempotencyKey` 或按订单状态幂等处理。
- **作用域**：建议按客户端/账户 + market + clientOrderId 唯一（当前无认证，可先全局唯一，待认证体系接入后细化）；同一 key 若请求参数摘要不同则返回冲突错误，禁止覆盖。
- **持久化**：`OrderAccepted`/`OrderRejected` 携带 `clientOrderID`，WAL 重放/快照重建幂等索引 `key -> {orderID, commandResultSummary, eventSeq, status}`；若要重试返回完全一致的 HTTP 响应 `matches`，可在批次 payload 中保存精简 `CommandResult`（仅订单 ID/成交摘要，不含敏感数据）或由已持久化 Trade 事件按 commandID 聚合投影；建议保存幂等结果摘要以确保响应可重现。
- **命令处理规则**：
  1. 收到带 `clientOrderID` 新订单，先查幂等索引：存在则直接返回已保存结果/当前订单终态（不重新分配 ID、不产生新事件、不写 WAL）；不存在则分配 ID 并行处理，事件批次持久化后更新索引；
  2. 幂等记录必须与事件同批次原子持久化（否则崩溃后可能导致已成交但索引缺失/重复执行）；
  3. 引擎重启后索引由 Snapshot+WAL 重建，因此重启后重试同 key 仍返回原结果；
  4. 保留期限：个人项目 v1 可长期保留（快照包含 key 索引，或至少保留终态结果）并记录容量上限；后续可加 TTL/压缩策略【待确认】。
- **撤单幂等**：建议将“订单已处于 CANCELED”视为撤单成功幂等结果（返回成功、不再发事件/不写 WAL）；但当前 API 重复撤单返回 400 `order not found`，是否改变属于 **【待确认】需评审的 API 语义变更**；若严格不改 API，则使用 `idempotencyKey` 对同一撤单请求返回首次结果，同时保留重复无 key 的 400 行为。
- **HTTP 超时后重试**：由于命令入队后即使 ctx 取消仍执行，重试必须携带同一 `clientOrderID`；若没有幂等键，服务端无法区分“重试”与“新单”，这是当前架构固有风险，建议在 API 演进阶段强制/默认生成 `clientOrderID`（客户端生成 UUID）或在网关层支持。

---

## 6. Snapshot 与恢复设计

### 6.1 Snapshot 内容（建议）

```text
Snapshot {
  schemaVersion: 1
  createdAt: UnixMs
  lastEventSeq: uint64          // 快照对应的事件序号边界（含）
  lastWALSeq: uint64            // 快照包含的最后 WAL 记录号（含）
  nextOrderID: int64            // 订单 ID 分配器
  nextTradeID: int64            // 成交 ID 分配器
  markets: {
    "ETH": {
      orders: [                 // 仅存活订单（OPEN/PARTIALLY_FILLED）
        {
          orderID, clientOrderID?, side, type,
          price, originalSize, filledSize, remainingSize,
          status, version, createdAt, placementSeq/fifoOrder
        }
      ],
      // 可选：按价格分组的档位快照；也可以只存 orders 由恢复重建
    }, ...
  },
  idempotencyIndex: [            // 可选/建议：幂等键结果（可按需要保留）
    { key, market, orderID, status, resultSummary?, eventSeq }
  ]
}
```

回答具体要求：

1. **Snapshot 应包含哪些数据？** 元数据（schemaVersion/createdAt/lastEventSeq/lastWALSeq/ID 分配器）+ 各市场存活订单完整业务字段 + 幂等索引（如需跨重启幂等）；可选保存档位聚合信息作为校验辅助，但不作为唯一真相。
2. **如何保存未成交订单？** 保存状态 OPEN、`remainingSize > 0` 的订单：ID、方向、价格、原始量、已成交量、剩余量、版本、时间戳、同档 FIFO 位置。
3. **如何保存部分成交订单？** 状态 PARTIALLY_FILLED，完整保存 `originalSize`、`filledSize`、`remainingSize`、`lastTradeID?`、`version`，确保恢复后继续撮合剩余量与事件校验一致。
4. **是否需要保存订单 ID 分配器？** 需要，保存 `nextOrderID`（以及 `nextTradeID`、`nextEventSeq`、`nextWALSeq`），避免重启后复用已用 ID/序号；重放期间遇到的历史事件 ID 必须与新分配器一致。
5. **是否保存价格档位和映射表？** 建议不把 `Limit.TotalVolume`/`AskLimits`/`BidLimits`/`orders` 映射/切片顺序作为权威源写入快照（它们是由订单派生的）；加载订单后按价格、FIFO 规则（`placementSeq`/timestamp/id 确定顺序）重建档位与索引，并校验重建总量。若为了加快加载可写入派生档位摘要但必须重新计算校验。
6. **哪些数据应该恢复时重新计算？** `Limit.Orders` 排序、`Limit.TotalVolume`、`AskLimits`/`BidLimits`、`ob.asks`/`ob.bids`、`ob.Orders` 索引（仅存活订单）、总买/卖量、幂等索引（可由事件/快照重建）。
7. **如何保证生成时状态一致？** 单写者 Engine 在命令处理间隙（完成上一条命令 Apply 后、处理下一条命令前）同步深拷贝/序列化状态，记录此时的 `lastEventSeq/lastWALSeq`；不与应用并发；写成快照期间不修改源数据（或复制后异步落盘但需保证 S 边界一致且 WAL 保留直到快照持久化）。
8. **Snapshot 和 WAL 如何确定恢复起点？** Snapshot 记录 `lastEventSeq=S` 与 `lastWALSeq=W`；加载后仅重放事件 `eventSeq > S`（等同跳过 `walSeq <= W` 的记录，需验证批次边界不在中间）；后续 WAL 记录必须与 S/W 严格连续；初次无快照从 0/空状态开始重放。
9. **Snapshot 写入过程中崩溃如何处理？** 先写临时文件 `snapshot-S.tmp`（分块写、Sync、校验/CRC/摘要），再 `Sync` 文件、原子 `rename` 为最终名、对目录 `fsync`；崩溃时旧快照和旧 WAL 完整保留，`.tmp` 残留启动时忽略并清理；只有最终文件完整通过校验才更新 `CURRENT`/作为有效快照。
10. **如何避免 Snapshot 与 WAL 之间出现数据丢失？** 写新快照期间/之后、直到新快照持久化并切换指针成功前，**绝不删除/截断旧 WAL**；WAL 记录覆盖从旧快照 S_old 之后所有事件，新快照 S_new ≥ S_old；清理只删除 `maxEventSeq <= S_new` 的旧 WAL 段；保留至少上一份快照作为回退；任何时刻“最新有效快照 + 其后 WAL”可完整恢复。

### 6.2 完整恢复流程（目标）

```text
进程启动
  → 获取数据目录锁（防止多实例并发写）
  → 扫描发现快照与 WAL 段
  → 加载最新有效 Snapshot（校验 schema/CRC/摘要/内部不变量）
       ├─ 失败 → 尝试上一份有效快照 / 否则从头重放 WAL / 失败拒绝启动
  → 从 Snapshot 重建存活订单记录（OPEN/PARTIALLY_FILLED）、ID/序号分配器
  → 按 walSeq/eventSeq 顺序重放 Snapshot 之后的 WAL EventBatch
       ├─ 记录级 CRC 校验；尾记录不完整 → 截断到最后有效 offset
       ├─ 中间损坏/序号跳跃/重复 → 停止启动，报告并保留现场（人工介入）
       └─ 事件逐条 Apply 到内存状态（校验 orderVersion/余额/累计量）
  → 重建订单簿派生结构（档位、排序、映射、TotalVolume、总买卖量）
  → 一致性校验：
       - 每个订单 originalSize == filledSize + remainingSize（或 canceled 规则）
       - Sum(订单 remaining) == Limit.TotalVolume == 总买卖量
       - 存活订单都已入档位且 Order.Limit 非 nil；无悬空引用
       - lastEventSeq/lastWALSeq/nextOrderID/nextTradeID 与 max(事件) 一致
       - 无重复 orderID/tradeID/eventSeq
  → Engine Ready（初始化 seq 游标、加载幂等索引）
  → 启动 HTTP 接收请求
```

- 恢复期间不接收写入命令；若启动失败不得进入可服务状态。

---

## 7. 故障场景分析矩阵

| # | 故障场景 | 可能的数据状态 | 是否丢失订单/成交 | 恢复策略 | 人工介入 |
|---|---|---|---|---|---|
| 1 | WAL 写入前进程崩溃 | 内存已执行结果（若采用暂存则未应用）；WAL 无该批次；客户端未收到成功响应 | 不丢“已确认成功”的数据；该未确认命令视为未发生（按暂存设计） | 重启加载快照+旧 WAL；该命令可被客户端重试（幂等键） | 否 |
| 2 | WAL 写入过程中崩溃（半写帧/半写 payload） | WAL 末尾存在不完整记录；CRC/长度不完整；内存未 Apply（暂存设计）或旧状态 | 已确认成功数据不丢；未确认命令无完整日志 | 恢复扫描识别尾部不完整帧，截断至最后有效 offset；重放先前完整批次 | 否（记录告警） |
| 3 | WAL 写入成功但尚未修改内存状态时崩溃 | WAL 已持久化完整批次；内存未 Apply；客户端可能未收响应 | 不丢：事件已落盘；重启重放恢复 | 启动重放该批次 Apply；客户端重试由幂等键返回原结果 | 否 |
| 4 | 内存已修改但尚未返回 HTTP 响应时崩溃 | 目标设计中 WAL 已先持久化并 Apply，客户端未收成功 | 事件/状态在恢复后仍存在；客户端未知结果，可能重试 | 恢复重放；客户端携带幂等键重试返回同一结果，避免重复订单 | 否 |
| 5 | HTTP 已返回成功后进程崩溃 | WAL 已 fsync（成功响应前提），内存状态存在 | 不丢 | 重启重放快照+WAL 完整恢复 | 否 |
| 6 | WAL 最后一条记录不完整 | 尾部半帧/CRC 不合法；之前记录完整 | 不丢已完整批次；最后未完成批次不存在 | 识别尾记录并截断到上一完整批次；继续恢复 | 否（记录日志） |
| 7 | WAL 中间记录校验失败（非尾部） | 后续仍有数据；可能磁盘损坏/覆盖 | 可能丢失该记录及其后状态，不能静默跳过 | 停止启动/恢复，保留现场；从备份/快照重建或人工修复 | **是** |
| 8 | Snapshot 生成过程中崩溃 | 新快照 `.tmp` 不完整；旧快照与旧 WAL 完整 | 不丢（旧快照+WAL 可恢复） | 忽略/清理 `.tmp`，加载旧快照+重放旧 WAL | 否 |
| 9 | Snapshot 已完成但 WAL 尚未轮转/清理时崩溃 | 新快照完整；旧 WAL 仍存在（可能包含 ≤ S 事件） | 不丢；存在重复事件重叠 | 加载新快照（S），跳过 `eventSeq<=S`/`walSeq<=W`；后续按序重放；再完成旧 WAL 清理 | 否 |
| 10 | 重启时发现重复事件（重放/重叠段） | 同一 eventSeq 出现两次或覆盖范围重叠 | 若幂等 Apply：不丢不重复；若错误处理可能重复成交 | 以 eventSeq/orderVersion 校验：快照后跳过 ≤S；重复事件若完全相同忽略/记录，若内容冲突则停止并报警；Apply 拒绝旧版本 | 内容冲突时是 |
| 11 | 多个市场同时提交命令 | 单 Engine channel 串行处理；全局 WAL 顺序写；无并发写盘 | 不丢；按全局 eventSeq 顺序恢复 | 单一 WAL 全局顺序重放；按事件 market 重建各市场；快照包含所有市场 | 否 |
| 12 | Engine 发生内部 panic | 【现状】`execute` recover 捕获任意 panic 并包装为 `ErrInsufficientLiquidity`，不修复已修改状态（`engine/engine.go:154-163`）；目标设计若在暂存阶段 panic不产生 WAL/不 Apply；若 Apply 阶段 panic 内存可能部分修改 | 暂存阶段 panic 不丢已确认数据；Apply 阶段 panic 风险为内存/摘要不一致 | 目标：panic 视为命令失败（仅校验/暂存阶段可恢复错误），Apply 阶段 panic 应 fail-stop 进程并重启由 WAL 原子批次重放；禁止把任意 panic 都伪装成流动性不足 | Apply 阶段需 fail-stop + 日志排查 |

---

## 8. 技术选型与第一版推荐方案

【设计建议】

- **语言与依赖**：仅 Go 标准库（`os`、`io`、`encoding/binary`、`encoding/json`、`hash/crc32`、`sync`、`time`）；不引入 Kafka、Redis、PostgreSQL 等外部组件；不把 SQLite WAL 等同业务 WAL；不引入外部日志库。
- **整体架构（第一版）**：

```text
HTTP Handler（格式/参数校验，提交 Command，等待 Reply）
        │ Command（不持久化；可选 clientOrderID）
        ▼
单写者 Engine goroutine
  ├─ 幂等索引查重（内存 + 恢复自 Snapshot/WAL）
  ├─ 命令执行 → 生成确定性领域事件批次（暂存/临时状态，不直接改 live）
  ├─ 分配 EventSequence/WALSeq/OrderID/TradeID/OrderVersion
  ├─ WAL.Append(EventBatch) + fsync
  ├─ Apply(events) → live Orderbook + 订单状态表 + 派生索引
  ├─ 更新幂等结果索引
  └─ Reply → HTTP Response（保持现有 JSON 结构）
        │
        ├─ WAL：data/wal/wal-xxxxxxxx.log（追加写，CRC 帧，批次原子）
        └─ Snapshot：data/snapshots/snapshot-<eventSeq>.json（周期/手动触发，原子 rename）
```

- **为什么选事件批次 WAL**：单写者天然串行；事件自包含可确定性重放；避免重放随机/时间/不稳定排序；后续支持审计、查询投影和 Snapshot；复杂度低于命令重放+随机状态修复。
- **失败策略**：WAL fsync 失败、Apply 后 panic、序号损坏 → fail-stop，停止服务等待重启恢复；尾记录不完整自动截断；中间损坏拒绝启动并告警。
- **延迟/吞吐**：每条状态变更命令一次 fsync（简单可靠）；查询零磁盘开销；未来可以加组提交/异步快照，不在 v1。
- **兼容性**：保持现有 HTTP 请求/成功响应 JSON 结构、`orderbook` 撮合算法与测试；新增持久化层/订单元数据通过包装层渐进接入，不重写撮合算法。

---

## 9. 分阶段实施计划（仅为规划，本阶段不执行）

| 阶段 | 内容 | 产出的主要文件（计划） | 验收重点 |
|---|---|---|---|
| **2.2 订单元数据与状态机** | 引入持久化订单记录：`Status`、`OriginalSize`、`FilledSize`、`Version`、`ClientOrderID?`、单调 `OrderID`/`TradeID` 分配器；在不改变撮合结果的前提下记录生命周期；将 `PlaceMarketOrder` 流动性不足 panic 转为明确拒绝结果（设计确认后） | `orderbook/`（最小扩展或新订单状态层）、`engine/`、测试 | 现有撮合/HTTP 测试不退化；订单状态与数量守恒；ID 单调唯一 |
| **2.3 领域事件生成与内存 Apply** | 定义事件类型/字段/schema；Engine 命令执行产出事件批次，Apply 重建状态；事件与订单簿状态一致性测试 | 新事件模型文件、Engine 事件生成器、测试 | 单命令跨多档成交事件序列正确；事件重放与内存状态一致 |
| **2.4 WAL 日志文件层** | 实现帧编码/CRC/版本/批次原子写、追加、fsync、启动扫描、尾截断、损坏检测；WAL 接入 Engine 写前/写后顺序（暂存设计） | 新 WAL 包、Engine 集成、测试 | 崩溃半写/尾截断/CRC 损坏测试；fsync 前不返回成功；恢复一致 |
| **2.5 快照与恢复** | 快照序列化/原子替换/校验/加载、恢复起点 `lastEventSeq`/`lastWALSeq`、WAL 轮转/清理、启动恢复校验 | 新 Snapshot 包、恢复入口、测试 | Snapshot+WAL 恢复等价；快照失败回退；截断/损坏边界场景 |
| **2.6 幂等键与 API 演进（待评审）** | `ClientOrderID`/幂等索引持久化、重复提交/HTTP 超时重试/重启重试、撤单幂等策略 | `main.go`、Engine、WAL/Snapshot 扩展、测试 | 重复请求只执行一次；结果一致；不破坏现有 API（需评审确认字段/状态码） |

每阶段完成需执行现有 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...` 及新增回归，且不提前进入后续阶段。

---

## 10. 风险与待确认决策

### 10.1 现状问题（只记录，不在本阶段修复）

1. **订单 ID 随机且空间小**：`rand.Intn(1000000)`（`orderbook/orderbook.go:41-42`）存在碰撞覆盖 `Orders` 索引风险；持久化后必须替换为持久化单调分配器。
2. **成交后 `ob.Orders` 残留**：`Limit.Fill` 通过 `DeleteOrder` 移除档位但未删除 `ob.Orders`（`orderbook/orderbook.go:137-139`、`:93-111`），已成交订单留下 `Limit==nil` 记录；Engine 仅在撤单时用该条件返回 not found（`engine/engine.go:224-227`）；快照/恢复前需清理或迁移。
3. **无显式订单状态/原始量/成交量/版本**：`Size` 被原地扣减，无法区分部分成交与原始下单量；无法审计已成交/撤单终态。
4. **限价单当前不撮合**：`PlaceLimitOrder` 只挂单（`orderbook/orderbook.go:296-319`），无交叉撮合；状态机与事件设计需明确未来启用时的行为。
5. **市价单流动性不足 panic**：`PlaceMarketOrder` 在预检阶段 panic（`orderbook/orderbook.go:256-259`、`:274-277`），Engine 用通用 recover 包装为 `ErrInsufficientLiquidity` 且不区分 panic 类型（`engine/engine.go:154-163`）；设计需改成显式拒绝，且防止“已部分修改后 panic”的不可回滚状态（当前检查在修改前，但未来修改撮合时必须保证事务边界）。
6. **同毫秒 FIFO 排序不稳定**：`Orders.Less` 只比较 `Timestamp`（毫秒，`orderbook/orderbook.go:63-66`），`sort.Sort` 非稳定；同毫秒挂单顺序可能不稳定，重放确定性需要增加单调挂单序号/`placementSeq` 或 `orderID` 作为 tie-breaker。
7. **浮点精度**：价格/数量 `float64`，累加/校验存在精度误差；WAL/Snapshot 需要约定精度与校验策略（沿用 float64 或改定点）。
8. **撤单接口限制**：`DELETE /order/:id` 硬编码 `MarketETH`（`main.go:211`），无市场参数；多市场扩展前需定义。
9. **查询副作用与 Sequence 消耗**：`CmdGetBook` 调用 `Asks()/Bids()` 原地排序（`orderbook/orderbook.go:364-373`）并消耗当前 `Engine.seq`（`engine/engine.go:147-150`）；持久化设计不应将查询写 WAL/EventSeq。
10. **HTTP 无幂等与超时重试保护**：客户端断开/超时不会取消已入队命令（`engine/engine.go:275-286`），重试可能重复下单；当前无 `ClientOrderID`。
11. **Engine 关闭失败处理**：Close 排空队列（`:336-346`）但无 WAL 失败 fail-stop 逻辑（待实现）；当前进程退出 `main.go` 未接入信号优雅关闭（`main.go:15-25`）。
12. **无输入合法性校验**：Handler 仅校验 JSON 与订单类型（`main.go:84-97`），Engine 未校验 `Size <= 0`、`Price <= 0`、非有限数等；持久化前应补合法性校验，避免将非法数据写入 WAL/状态（本阶段只记录）。

### 10.2 待确认架构决策

1. **WAL 严格写前 vs 过渡顺序**：是否首版就采用“暂存/克隆计算事件 → WAL fsync → Apply live”，还是先允许“执行内存 → WAL fsync → 回复”并在失败时强制退出？推荐严格写前设计；需确认实现成本/是否接受对现有 in-place 撮合增加临时副本层。
2. **事件批次 vs 单事件记录**：推荐一命令一个 EventBatch 原子记录（防半批次）；需确认 payload 中事件序列化格式（JSON 先易用，未来可换二进制）与 CRC 范围。
3. **Sequence 兼容**：是否保留现有 `Engine.seq`（查询也消耗）仅作进程内调试图，还是阶段 2 调整为“成功状态变更命令”语义；EventSequence/WALSequence 是否对 HTTP 暴露（当前不暴露）。
4. **失败命令是否持久化**：`OrderRejected` 是否写入 WAL/幂等索引（取决于幂等键是否必填及审计需求）；纯协议错误（非法 JSON）是否完全不落盘。
5. **撤单幂等语义**：重复撤单是否从当前 400 `order not found` 调整为幂等成功/当前终态，或通过新 `idempotencyKey` 控制；此决定影响现有 API 兼容性。
6. **限价单是否增加立即撮合**：当前不支持；若阶段 2/3 增加，需要先定义交叉价撮合规则与事件流（市价单当前只支持 taker 对手盘逻辑）。
7. **市价单部分成交策略**：是否永久保留当前“流动性不足整单拒绝不部分成交”，还是未来支持部分成交剩余撤销/拒绝；决定 OrderRejected/OrderCanceled 语义。
8. **订单终态/幂等记录保留策略**：Snapshot 是否保存幂等索引/终态订单摘要？保留期限（永久或按数量/时间轮转）？是否允许在快照中只保留存活订单而终态仅靠初始 WAL 重建（会导致 WAL 不可全量清理）；建议保留幂等结果摘要或单独持久化小索引。
9. **价格/数量精度**：是否保持 `float64` 写 JSON 并做有限非负校验，或升级定点/字符串以避免浮点误差；影响事件/WAL/Snapshot schema 后续迁移。
10. **WAL 轮转/清理阈值**：快照触发条件（每 N 事件/定时/手动）、WAL 单段大小、保留快照份数、磁盘空间上限；需要结合个人项目运行规模确认。
11. **多市场 WAL**：确认 v1 单 WAL/全局序号；若未来多 Engine 分片，再评估按市场日志与全局顺序协调。
12. **WAL 文件位置/权限/锁**：数据目录默认路径、单实例进程锁方式（文件锁/Unix flock）与运维备份策略待确认。

---

**本阶段交付物仅为 `docs/STAGE2_DESIGN_REPORT.md`，未修改任何业务代码、测试、配置、依赖或数据库，未提交、未推送、未部署。等待审核；不进入步骤 2.2。**
