# Stage 3：Candidate Apply 与一致性验证设计

> 状态：设计基线候选（CONDITIONAL PASS）
> 依赖：ARCHITECTURE、EVENT_SCHEMA

## 1. 目标与提交协议

Live Commit 和 Recovery Replay 对同一 EventBatch 必须得到相同状态。Stage 3 改变 Stage 2 提交顺序：完整 Candidate Apply 和领域校验发生在 WAL Append 之前。

~~~mermaid
sequenceDiagram
    participant H as HTTP
    participant E as Engine Single Writer
    participant P as Planner
    participant A as Candidate Apply
    participant W as WAL
    participant S as StateStore
    H->>E: Submit(Command)
    E->>P: Build deterministic plan
    P-->>E: EventBatch
    E->>A: ApplyBatch(current, batch)
    A-->>E: Validated Candidate
    E->>W: Append + fsync
    W-->>E: committed WALSequence
    E->>S: Publish same Candidate
    E-->>H: persisted result
~~~

规则：
1. Planner 只生成候选事件，不修改 StateStore。
2. Candidate Apply 是纯函数，输入旧 State + Batch，输出新 State 或错误。
3. 完整校验成功前不得写 WAL。
4. WAL Append/fsync 成功后发布完全相同的 Candidate，不重新 Apply。
5. Candidate Apply 失败：不增长 WAL、不改变 State、不消耗持久化 ID。
6. WAL 失败：不发布 Candidate，Engine fail-stop。
7. WAL 成功后进程在发布前崩溃：重启 Replay 恢复已提交 Batch。
8. HTTP 响应丢失：相同幂等 Key 返回持久化原始结果。

Stage 2 中“WAL 成功但 Apply 失败”的历史测试可保留为 Stage 2 回归证据，但不能证明 Stage 3 提交语义。Stage 3 必须新增测试证明非法 Candidate 在 WAL 前被拒绝。

## 2. Apply 纯函数和不可变性

建议核心接口：

~~~go
func ApplyBatch(current *StateStore, batch EventBatch) (*StateStore, error)
~~~

不得执行 WAL、文件、HTTP、时钟读取、随机数或外部服务调用。事件时间、ID、来源和业务计算输入必须在 Batch 中确定。Apply 不修改 current；错误时 current 深层内容和引用拓扑不变。

StateStore.Clone 必须深拷贝 map、slice、pointer，并保留 Orderbook/Limit/Order 共享引用拓扑。Candidate 发布后不可再修改；旧 StateStore 不得被任何 goroutine 修改。

## 3. ApplyContext

每个 Batch 建立临时 ApplyContext，至少收集：
- PendingTrade 顺序状态；
- SettlementGroup；
- AffectedAccounts；
- Seen JournalID / ReservationID / CreditID；
- Journal source index；
- Reservation source index；
- Reservation mutation 汇总；
- Order 变更集合；
- 新增事件序列和各类游标变化。

Context 只服务当前 Batch，不泄漏到 StateStore。

## 4. Apply 流程

1. 验证 State、SchemaVersion、CommandType、CreatedAt、CommandSequence、WALSequence、幂等元数据。
2. 按版本校验 Scope、EventType、PayloadVersion、Market。
3. 验证 EventSequence 连续、引用结构、批内 ID 唯一。
4. Clone 当前 State。
5. 按 EventSequence Apply 每个事件。
6. Handler 只做局部确定性状态转换，不做外部副作用。
7. 收集 AffectedAccounts、SettlementGroups、Journal/Reservation 来源和订单变化。
8. Batch 结束统一验证 AccountVersionChanges，并对每个受影响账户 Sequence 恰好 +1。
9. 验证 Ledger、Balance、Reservation、ReservationEntry、Order、Orderbook、Trade、幂等索引和游标。
10. 返回 Candidate。

## 5. 交易事件顺序

Stage 2 TradeExecuted Apply 会先更新订单成交数量/Limit.TotalVolume，之后通过 pendingTrade 状态机要求 Maker 状态事件，再要求 Taker 状态事件。Stage 3 必须保留 Legacy 事件子序列及严格顺序。

Funded Trade 资金事件通过 SettlementGroupID/RelatedTradeID 关联，不依赖与 TradeExecuted 相邻。Batch 结束必须验证每个 Funded Trade 结算组完整闭合。资金事件不得破坏 Legacy Maker/Taker 子序列约束。

## 6. Ledger 验证

每个 Journal：
- JournalID 非零且唯一；
- SourceType/SourceID/SourceOrdinal 唯一；
- Asset 存在且 Journal 仅一个 Asset；
- Posting Amount>0；
- Posting Account 存在；
- 科目与 AccountType 匹配；
- 每资产 Debit=Credit；
- Posting 模板与业务类型匹配；
- ReservationID 关联符合 Schema。

Balance 必须从 Journal/Posting 独立投影重建或由独立参考模型复算。用户 Available/Reserved 仅从 USER_AVAILABLE/USER_RESERVED 派生。

## 7. Reservation 验证

- ReservationID 唯一，Account/Order/Asset 引用存在；
- 一个 Funded Order 恰好一个 Reservation；
- Amount 非负，Initial=Remaining+Consumed+Released；
- Version 创建为 1，后续每条金额变化 Entry +1；
- Entry 首条 CREATED，前后金额连续，只追加；
- Entry Journal 存在且 Journal.ReservationID 相同；
- 最后 Entry.RemainingAfter 等于当前 Remaining；
- Reservation Remaining 汇总等于 Balance.Reserved。

ReservationEntrySourceIndex 唯一键为 (SourceType, SourceID, SourceOrdinal)，与 JournalSourceIndex 独立。

## 8. Settlement Group 验证

每个 Funded Trade 组恰好一个 TradeExecuted、TradeSettled、Quote Journal、Base Journal。必须存在买卖双方 Reservation mutations，摘要与真实 Posting/Entry 相符。

买方 Quote：
- BuyerConsumedQuote + BuyerReleasedQuote = Buyer USER_RESERVED Debit；
- 若两者均大于零，两条 Entry 引用同一 Quote Journal；
- Reservation consumed/released 与摘要一致。

卖方 Base：
- SellerConsumedBase = Seller USER_RESERVED Debit；
- Seller Base released=0。

TradeSettled 的 Account、Reservation、Asset、Amount、Journal IDs 必须与 Order、Trade、MarketAssetBinding 一致。一个 Trade 不得重复结算或缺腿。

## 9. Order / Reservation 状态约束

| Order Origin / Status | Reservation |
|---|---|
| LEGACY 任意状态 | 不要求 |
| FUNDED NEW / OPEN | ACTIVE 且 Remaining>0 |
| FUNDED PARTIALLY_FILLED | ACTIVE 且 Remaining>0 |
| FUNDED FILLED | Remaining=0 |
| FUNDED CANCELED | Remaining=0 |
| FUNDED REJECTED | 不得遗留 Reservation、Journal 或冻结金额 |

Filled 不得再撤单释放；Canceled 不得继续成交；终结 Reservation 不得再变更。订单终态和 Reservation 终态必须同 Batch 闭合验证。

## 10. Account.Sequence

ApplyContext 统计账户是否至少发生一次成功资金/账户变化。每 Batch 每 Account 最多增加一次。AccountCreated 初始化 1，不计入 AccountVersionChanges。纯 Legacy 订单不增加账户序列。

AccountVersionChanges 必须排序、无重复、Expected 等于当前 Sequence、New=Expected+1，且 ID 集合与 AffectedAccounts 精确相同。不能信任 Planner 提供的受影响账户清单。

## 11. Planner 金额独立复算

Apply 不信任 Planner 传入的 QuoteAmount、LimitBudgetDelta、Reservation Consumed/Released、Posting Amount。必须从 Price、Qty、Market Scale、Order Limit、累计成交前后数量和规则独立复算。使用 math/big 或 checked arithmetic。独立参考实现不得复用生产金额 helper。

## 12. 不变量清单

Trading：
- OriginalSize=RemainingSize+FilledSize+CanceledSize；
- Trade 汇总与 FilledSize 一致；
- Orderbook 与活跃 Order 一致；
- 价格优先、同价 FIFO；
- OrderID、TradeID、PlacementSeq 独立验证。

Ledger/Balance：
- 每 Journal 每 Asset Debit=Credit；
- Balance.Total=Available+Reserved；
- 所有余额非负；
- Balance 与独立 Ledger Reference 一致。

Reservation：
- Initial=Remaining+Consumed+Released；
- Balance.Reserved=Reservation Remaining 汇总；
- Entry 链连续；
- Journal 关联唯一且方向金额正确。

Control/Idempotency：
- FundsTradingEnabled => FundsModeEnabled；
- Legacy/Funded 门禁正确；
- 幂等 Key/Hash/原始结果一致；
- 所有序列和 ID 游标与事件一致。

## 13. Recovery 与 Stage 2 兼容

Recovery 使用同一个 ApplyBatch 纯函数。不得调用 Planner、MatchPlan、buildLimitEvents 或 buildMarketEvents。Replay 失败必须阻止启动，不得跳过非法 Batch 或自动修复历史账务。

保留 Stage 2 Legacy 事件语义、Trade 子序列和历史测试。Stage 3 新路径改变提交次序，必须有专属测试证明 Apply 先于 WAL，不得删旧测试或放宽断言。

## 14. 实施前源码核对

核对当前 Engine commitBatch、WAL Append、ApplyBatch、StateStore Publish、Clone 引用拓扑、Trade pendingStage、Snapshot 编解码真实行为。若源码与设计不符，停止并提交差异分析，不得静默改变架构。
