# Stage 3：Candidate Apply 与一致性验证设计

> Stage 3 设计冻结版本；不代表生产实现已完成。

> **2026-12-18 方案 A 修订**：取消旧数据兼容与 V1→V2 Migration，保留当前 V1 运行代码。V2 订单事件只接受 `FUNDED`，`LEGACY` 从 V2 协议与 DTO 删除；`MIGRATION_IMPORT` 删除；所有 10 个在线命令统一要求非空 `requestId` 与幂等对。其余 Candidate Apply、账务、Reservation、Settlement 与 Apply 设计保持不变。

## 1. 提交协议与 WALSequence 权威
Engine 是唯一写者。Planner 只生成确定性 Batch，不修改 StateStore。
1. Engine 观察 WAL.NextSequence，得到 expected；它不是预留凭证。
2. Candidate Apply 使用 expected，计算 LastAppliedWALSequence=expected 并完成全部领域校验。
3. 调用 WAL.AppendExpected(expected,batch)。
4. WAL 在自身锁内验证 expected==lastSequence+1，写 Frame 并 fsync，返回实际序号。
5. Engine 核对实际序号等于 Candidate expected，随后原子发布同一个 Candidate。
6. 任一序号不一致、fsync 结果不确定或发布不确定，Engine fail-stop，不接受后续写命令。

Candidate Apply 失败不得增长 WAL；WAL 失败不得发布。WAL 成功后发布前进程崩溃，重启 Replay 必须包含 Batch。发布必须是不可失败原子切换；不得 WAL 成功后再运行可能失败的 Apply。

~~~mermaid
sequenceDiagram
 participant H as HTTP
 participant E as Engine
 participant P as Planner
 participant A as Candidate Apply
 participant W as WAL
 participant S as StateStore
 H->>E: Submit
 E->>P: Build Batch
 P-->>E: Batch
 E->>W: NextSequence (observe)
 W-->>E: expected
 E->>A: Apply(current,Batch,expected)
 A-->>E: Candidate
 E->>W: AppendExpected + fsync
 W-->>E: actual
 E->>E: actual == expected
 E->>S: publish same Candidate
 E-->>H: persisted result
~~~

## 2. Apply 纯函数与 Clone
ApplyBatch(current,batch,expected) 只做确定性领域转换；不得访问 WAL、文件、HTTP、外部服务、时钟或随机数。事件时间、ID、来源和业务输入必须在 Batch 中。Apply 不修改 current；失败时 current 深层状态和引用拓扑不变。Clone 深拷贝 map/slice/pointer，并保留 Orderbook/Limit/Order 共享引用拓扑。Candidate 发布后不可再修改；查询只读不可变快照。

## 3. ApplyContext 与步骤
每 Batch 临时收集 PendingTrade、SettlementGroup、AffectedAccounts、Seen IDs、Journal/Reservation 来源索引、Reservation mutation 汇总、Order 变更和游标变化。
Apply 步骤：验证 Schema/Command/CreatedAt/CommandSequence/WAL expected/幂等元数据；按 V1/V2 校验 Scope/EventType/PayloadVersion/Market；校验 EventSequence/引用/批内 ID；Clone；按 EventSequence 应用；收集受影响集合；Batch 末尾校验 AccountVersionChanges；校验 Ledger/Balance/Reservation/Trade/Order/OrderBook/幂等和游标；返回 Candidate。

## 4. 按状态验证订单数量
- NEW：Original=Remaining，Filled=0，Canceled=0；
- OPEN：Original=Remaining+Filled，Canceled=0；
- PARTIALLY_FILLED：Original=Remaining+Filled，Remaining>0；
- FILLED：Original=Filled，Remaining=0，Canceled=0；
- CANCELED：Original=Filled+Canceled，Remaining=0；
- REJECTED：Remaining=Filled=Canceled=0，不进 OrderBook，不得有 Reservation/Journal/冻结资金。
Trade 汇总与 FilledSize 一致；OrderBook 与活跃 Order 一致；价格优先、同价 FIFO。Legacy/Funded 不跨 Origin 撮合。

## 5. Ledger / Balance 独立复算
每 Journal：ID/source 唯一、单一 Asset、Account 存在、科目权限正确、Amount>0、Debit=Credit。Apply 不信任 Planner Posting/金额，按业务来源重建：
- Credit：SYSTEM EXTERNAL_CLEARING Debit / USER USER_AVAILABLE Credit；
- Freeze：USER USER_AVAILABLE Debit / USER USER_RESERVED Credit；
- 内部 Trade Quote：Buyer USER_RESERVED Debit、Seller USER_AVAILABLE Credit、价格改善 Buyer USER_AVAILABLE Credit；**不得使用 EXCHANGE_CUSTODY**；
- 内部 Trade Base：Seller USER_RESERVED Debit / Buyer USER_AVAILABLE Credit；
- Cancel：USER USER_RESERVED Debit / USER USER_AVAILABLE Credit。
Quote/Base Journal 分别单资产平衡。Apply 从 Trade、Order、MarketAssetBinding、Reservation 和成交前后累计数量复算 QuoteAmount、BudgetDelta、Consumed、Released 和 Posting。

Live Balance 必须与独立 Ledger Reference 比较；Reference 从完整 Journal/Posting 重建每 Account/Asset/科目余额，不复用生产 Balance Apply/helper。用户 Available 变化必须有 Journal 来源；Reserved 变化必须可追溯到 ReservationEntry 和 Journal。

## 6. Reservation
每 Funded Order 恰好一个 Reservation；Legacy 不要求。守恒 Initial=Remaining+Consumed+Released。CREATED 必须首条，Before=0、After=Amount、Version=1；后续每条金额变化 Entry Version+1；Entry 唯一键/来源唯一键不得重复；前后链连续；每 Entry 引用 Journal，Journal.ReservationID 一致；末 Entry After=Reservation.Remaining；Balance.Reserved=Reservation Remaining 汇总；终态不可再变更。

## 7. Settlement Group
每 Funded Trade 恰好一个 TradeExecuted、TradeSettled、Quote Journal、Base Journal、双方 Reservation mutations 和 Maker/Taker Order transitions。按 ID 关联，不依赖物理相邻；Batch 结束必须闭合。
Quote：BuyerConsumedQuote+BuyerReleasedQuote=Buyer USER_RESERVED Debit；两条 Entry 可共享 Quote Journal；Seller USER_AVAILABLE Credit=TradeQuote。Base：SellerConsumedBase=Seller USER_RESERVED Debit；Buyer USER_AVAILABLE Credit=BaseAmount；Seller Base Released=0。关联 Account/Reservation/Asset/Amount/JournalID 与 Trade/Order/Market 一致。普通内部成交不经过 EXCHANGE_CUSTODY。

## 8. Account.Sequence 与幂等
ApplyContext 计算实际 AffectedAccounts，不信任 Planner 清单。AccountCreated Sequence=1，不进入 VersionChanges。每 Batch 每受影响账户恰好 +1；AccountVersionChanges 排序无重复，Expected=当前，New=Expected+1，ID 集合精确相等。纯 Legacy 订单不影响账户序列。
幂等身份为 Stage 2 的 (ClientID,Scope,Key)，RequestHash 相同返回完整持久化原结果，不同冲突；Apply 校验索引和 Batch 命令结果一致。

## 9. 数值复算
QuoteAmount=floor(P*Q*QuoteScale/(PriceScale*QtyScale))。限价买 BudgetDelta=F(limit,Q_after)-F(limit,Q_before)，Consumed=TradeQuote，Released=BudgetDelta-TradeQuote。math/big 或 checked arithmetic。Apply 独立于 Planner 重算；测试 Reference 不复用生产 helper。负释放、零 TradeQuote、溢出或不一致均拒绝。

## 10. Replay
Live Commit 与 Replay 使用相同事件 Apply 语义。Replay 不调用 Planner/MatchPlan/buildLimitEvents/buildMarketEvents，不重新撮合、不分配新业务 ID。V1 Legacy 事件顺序保持 Stage 2 约束。非法 Batch、未知事件、序列缺口、账务不平衡或 SettlementGroup 不闭合均阻止启动，不跳过、不自动修复。

## 11. Stage 2 源码核对门槛
实施前核对 Engine commitBatch、WAL Append/Close/NextSequence、ApplyBatch、StateStore Publish、Clone 引用拓扑、Trade pendingStage、PersistedCommandResult、IdempotencyIndexKey 和 Snapshot DTO。当前 WAL API 是否支持 AppendExpected 尚待源码验证；不得假设已支持。Stage 2 原测试保留，新增测试证明 Apply 先于 WAL。

## 本轮契约补充（优先于本文前述冲突表述）
Apply 必须拒绝 SIMULATED_CREDIT ReservationEntry；模拟入账的 Journal.ReservationID 必须为 0，且不得创建 Reservation/Entry。ReservationCreated 只派生一条 CREATED Entry，字段固定为 SourceType=ORDER_FUNDING、SourceID=OrderID、SourceOrdinal=1、MutationType=CREATED、Reason=ORDER_FUNDING、Amount=InitialAmount、Before=0、After=InitialAmount、Version=1、JournalID=FundingJournalID。Entry 来源唯一键按 (ReservationID,SourceType,SourceID,SourceOrdinal) 约束；Journal 来源唯一键单独按 JournalSourceType 约束。
V2 每个订单生命周期事件必须重复并校验不可变 Origin、AccountID、ReservationID。FUNDED 正常订单 AccountID/ReservationID 非零；FUNDED REJECTED 的 ReservationID 为零且无资金事实；V1 历史 Legacy 在 V1 兼容视图中由 V1 Decoder 恢复，Migration 目标 V2 WAL 以显式 `Origin=LEGACY` 编码，不能从 AccountID/ReservationID 零值推断。BuyerReleasedQuote=0 是合法 Settlement 摘要值，但不得产生零金额 Entry/Posting。
V1 幂等 Scope 仅 PLACE_LIMIT/PLACE_MARKET/CANCEL，原样保留；V2 新增 Scope 仅 CREATE_ACCOUNT、CHANGE_ACCOUNT_STATUS、CREATE_ASSET、CHANGE_ASSET_STATUS、SIMULATED_CREDIT、PREPARE_FUNDS_MODE、ACTIVATE_FUNDS_TRADING。完整 Stage 2 IdempotencyResult 字段和类型不变；MIGRATION_IMPORT 不进入客户端幂等索引。

## 12. 冻结后的 Apply 执行规则

规范字段与枚举以 `STAGE3_EVENT_SCHEMA.md` 第 12 节为唯一来源；本文件不复制第二份 Schema。

- ApplyContext 收集 Pending Journal、Reservation、Credit、Trade Settlement、Order 生命周期、Source 唯一键与 AffectedAccounts。批内允许通过 ID 前向引用；Batch 结束必须全部闭合。
- ReservationCreated 只派生一条 CREATED Entry；不接受独立 CREATED Entry 事件。Funding Journal 必须精确匹配 OrderID/ReservationID/SourceOrdinal=1。
- 模拟入账只创建 Credit 与 Journal，Journal.ReservationID=0；不得创建 Reservation/Entry。伪造 SIMULATED_CREDIT ReservationEntry 必须拒绝。
- Apply 必须独立复算所有 Posting、Trade Quote/Base 金额、BudgetDelta、Reservation mutation；不能接受 Planner 任意但平衡的 Posting。
- AccountVersionChanges 从实际变更计算；既有账户每 Batch +1，新账户初始化 1、不进列表；数组必须排序、无重复、集合完全一致。
- IdempotencyResult 必须验证复合身份、Command/Scope 映射、Hash、ResultKind Union、序号范围、原始结果和唯一性；永久保留，不做过期过滤/清理。
- V1 WAL 只有 Append(batch)。V2 必须新增 AppendExpected(expected,batch) 或等价接口，在 WAL 锁内验证 expected=last+1，再写入/fsync；不得用 Engine 先前读取的序号消除竞态。Append 成功后发布同一 Candidate，发布路径不得再执行可能失败的 Apply。


## 13. 类型边界校验

所有 ID/Sequence/Version、AssetID、Amount、Scale、Hash 和 enum 类型以 `STAGE3_EVENT_SCHEMA.md` 第 10/11 节为准。Apply 必须在转换/累加前执行溢出检查；不得将 uint64 转为 int64 后不检查，也不得将 JSON number 经 float64 中转。缺省、null、0 必须区分。
