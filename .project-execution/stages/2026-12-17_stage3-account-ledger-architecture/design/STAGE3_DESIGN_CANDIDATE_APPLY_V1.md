# Stage 3：Candidate Apply 与一致性验证设计

> 文档类型：Stage 3 现行设计契约。
> 现行口径：**单一 schema、无版本概念、无旧数据兼容、无数据迁移**。
> 状态说明：本文描述的是设计目标态；实际代码与测试完成状态见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`。

## 1. 提交协议与 WALSequence 权威

Engine 是唯一写者。Planner 只生成确定性 Batch，不修改 StateStore。

1. Engine 观察 `WAL.NextSequence`，得到 expected；它不是预留凭证。
2. Candidate Apply 使用 expected，计算 `LastAppliedWALSequence=expected` 并完成全部领域校验。
3. 调用 `WAL.AppendExpected(expected,batch)`。
4. WAL 在自身锁内验证 `expected==lastSequence+1`，写 Frame 并 fsync，返回实际序号。
5. Engine 核对实际序号等于 Candidate expected，随后原子发布同一个 Candidate。
6. 任一序号不一致、fsync 结果不确定或发布不确定，Engine fail-stop，不接受后续写命令。

Candidate Apply 失败不得增长 WAL；WAL 失败不得发布。WAL 成功后发布前进程崩溃，重启 Replay 必须包含该 Batch。发布必须是不可失败原子切换；不得 WAL 成功后再运行可能失败的 Apply。

## 2. Apply 纯函数与 Clone

`ApplyBatch(current,batch,expected)` 只做确定性领域转换；不得访问 WAL、文件、HTTP、外部服务、时钟或随机数。事件时间、ID、来源和业务输入必须在 Batch 中。

Apply 不修改 current；失败时 current 深层状态和引用拓扑不变。Clone 深拷贝 map/slice/pointer，并保留 Orderbook/Limit/Order 共享引用拓扑。Candidate 发布后不可再修改；查询只读不可变快照。

## 3. ApplyContext 与步骤

每 Batch 临时收集 PendingTrade、SettlementGroup、AffectedAccounts、Seen IDs、Journal/Reservation 来源索引、Reservation mutation 汇总、Order 变更和游标变化。

Apply 步骤：

1. 验证 Batch 的 CommandType、CreatedAt、CommandSequence、WAL expected 和幂等元数据；
2. 按 Envelope 校验 Scope、EventType、Market 和 payload 字段；
3. 校验 EventSequence、引用和批内 ID；
4. Clone current；
5. 按 EventSequence 应用事件；
6. 收集受影响集合；
7. Batch 末尾校验 `AccountVersionChanges`；
8. 校验 Ledger/Balance/Reservation/Trade/Order/OrderBook/幂等和游标；
9. 返回 Candidate。

## 4. 按状态验证订单数量

- NEW：`Original=Remaining`，`Filled=0`，`Canceled=0`；
- OPEN：`Original=Remaining+Filled`，`Canceled=0`；
- PARTIALLY_FILLED：`Original=Remaining+Filled`，`Remaining>0`；
- FILLED：`Original=Filled`，`Remaining=0`，`Canceled=0`；
- CANCELED：`Original=Filled+Canceled`，`Remaining=0`；
- REJECTED：`Remaining=Filled=Canceled=0`，不进 OrderBook，不得有 Reservation/Journal/冻结资金。

Trade 汇总与 FilledSize 一致；OrderBook 与活跃 Order 一致；价格优先、同价 FIFO。所有订单均为 Funded 订单，必须按账户与 Reservation 约束校验。

## 5. Ledger / Balance 独立复算

每 Journal：ID/source 唯一、单一 Asset、Account 存在、科目权限正确、`Amount>0`、Debit=Credit。Apply 不信任 Planner Posting/金额，按业务来源重建：

- Credit：SYSTEM EXTERNAL_CLEARING Debit / USER USER_AVAILABLE Credit；
- Freeze：USER USER_AVAILABLE Debit / USER USER_RESERVED Credit；
- 内部 Trade Quote：Buyer USER_RESERVED Debit、Seller USER_AVAILABLE Credit、价格改善 Buyer USER_AVAILABLE Credit；**不得使用 EXCHANGE_CUSTODY**；
- 内部 Trade Base：Seller USER_RESERVED Debit / Buyer USER_AVAILABLE Credit；
- Cancel：USER USER_RESERVED Debit / USER USER_AVAILABLE Credit。

Quote/Base Journal 分别单资产平衡。Apply 从 Trade、Order、MarketAssetBinding、Reservation 和成交前后累计数量复算 QuoteAmount、BudgetDelta、Consumed、Released 和 Posting。

Live Balance 必须与独立 Ledger Reference 比较；Reference 从完整 Journal/Posting 重建每 Account/Asset/科目余额，不复用生产 Balance Apply/helper。用户 Available 变化必须有 Journal 来源；Reserved 变化必须可追溯到 ReservationEntry 和 Journal。

## 6. Reservation

每个 Funded Order 恰好一个 Reservation。守恒：`Initial=Remaining+Consumed+Released`。CREATED 必须首条，`Before=0`、`After=Amount`、`Version=1`；后续每条金额变化 Entry Version+1；Entry 唯一键/来源唯一键不得重复；前后链连续；每 Entry 引用 Journal，Journal.ReservationID 一致；末 Entry After=`Reservation.Remaining`；`Balance.Reserved = Reservation Remaining` 汇总；终态不可再变更。

## 7. Settlement Group

每笔 Funded Trade 恰好一个 TradeExecuted、TradeSettled、Quote Journal、Base Journal、双方 Reservation mutations 和 Maker/Taker Order transitions。按 ID 关联，不依赖物理相邻；Batch 结束必须闭合。

Quote：`BuyerConsumedQuote + BuyerReleasedQuote = Buyer USER_RESERVED Debit`；两条 Entry 可共享 Quote Journal；Seller USER_AVAILABLE Credit=TradeQuote。Base：`SellerConsumedBase = Seller USER_RESERVED Debit`；Buyer USER_AVAILABLE Credit=BaseAmount；Seller Base Released=0。关联 Account/Reservation/Asset/Amount/JournalID 与 Trade/Order/Market 一致。普通内部成交不经过 EXCHANGE_CUSTODY。

## 8. Account.Sequence 与幂等

ApplyContext 计算实际 AffectedAccounts，不信任 Planner 清单。AccountCreated Sequence=1，不进入 VersionChanges。每 Batch 每受影响账户恰好 +1；`AccountVersionChanges` 排序无重复，Expected=当前，New=Expected+1，ID 集合精确相等。

幂等身份为 `(ClientID,Scope,Key)`。RequestHash 相同返回完整持久化原结果，不同冲突；Apply 校验索引和 Batch 命令结果一致。幂等结果永久保留，不做过期过滤或清理。

## 9. 数值复算

`QuoteAmount = floor(P*Q*QuoteScale/(PriceScale*QtyScale))`。限价买 `BudgetDelta = F(limit,Q_after) - F(limit,Q_before)`，`Consumed=TradeQuote`，`Released=BudgetDelta-TradeQuote`。使用 `math/big` 或 checked arithmetic。Apply 独立于 Planner 重算；测试 Reference 不复用生产 helper。负释放、零 TradeQuote、溢出或不一致均拒绝。

## 10. Replay

Live Commit 与 Replay 使用相同事件 Apply 语义。Replay 不调用 Planner/MatchPlan/事件构造函数，不重新撮合、不分配新业务 ID。非法 Batch、未知事件、序列缺口、账务不平衡或 SettlementGroup 不闭合均阻止启动，不跳过、不自动修复。

## 11. 源码核对门槛

实施前核对 Engine commitBatch、WAL Append/AppendExpected/Close/NextSequence、ApplyBatch、StateStore Publish、Clone 引用拓扑、Trade pendingStage、PersistedCommandResult、IdempotencyIndexKey 和 Snapshot DTO。当前 WAL API 是否支持 `AppendExpected` 尚待源码验证；不得假设已支持。现有测试保留，新增测试证明 Apply 先于 WAL。

## 12. 冻结后的 Apply 执行规则

规范字段与枚举以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` 的规范性条款为唯一来源；本文件不复制第二份 Schema。

- ApplyContext 收集 Pending Journal、Reservation、Credit、Trade Settlement、Order 生命周期、Source 唯一键与 AffectedAccounts；
- 批内允许通过 ID 前向引用；Batch 结束必须全部闭合；
- ReservationCreated 只派生一条 CREATED Entry；不接受独立 CREATED Entry 事件；
- Funding Journal 必须精确匹配 OrderID/ReservationID/SourceOrdinal=1；
- 模拟入账只创建 Credit 与 Journal，Journal.ReservationID=0；不得创建 Reservation/Entry；
- Apply 必须独立复算所有 Posting、Trade Quote/Base 金额、BudgetDelta、Reservation mutation；
- AccountVersionChanges 从实际变更计算；既有账户每 Batch +1，新账户初始化 1、不进列表；
- IdempotencyResult 必须验证复合身份、Command/Scope 映射、Hash、ResultKind Union、序号范围、原始结果和唯一性；
- WAL 必须提供 `AppendExpected(expected,batch)` 或等价接口，在 WAL 锁内验证 `expected=last+1`，再写入/fsync；不得用 Engine 先前读取的序号消除竞态；
- Append 成功后发布同一 Candidate，发布路径不得再执行可能失败的 Apply。

## 13. 类型边界校验

所有 ID/Sequence/Version、AssetID、Amount、Scale、Hash 和 enum 类型以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` 为准。Apply 必须在转换/累加前执行溢出检查；不得将 uint64 转为 int64 后不检查，也不得将 JSON number 经 float64 中转。缺省、null、0 必须区分。
