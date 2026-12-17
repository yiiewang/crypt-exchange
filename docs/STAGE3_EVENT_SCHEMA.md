# Stage 3：Event Schema 与持久化协议

> 统一修订候选；协议意图，须经源码核对后才能实现。

## 1. 版本与兼容
区分 WAL Frame FormatVersion、EventBatch SchemaVersion、Event PayloadVersion。Decoder 先读版本再选择 V1/V2 DTO；禁止把 V1 JSON 解到新增字段 V2 Struct 后用零值猜历史语义。未知版本、事件、命令、PayloadVersion、enum、必需字段缺失、非法引用、重复唯一键均拒绝；未知字段默认严格拒绝。

V1 保持 Stage 2 七种订单事件、三种命令、Market 非空及历史编码。V2 增加显式 Scope、资金事件、管理命令和账户版本变更；V1 Legacy Replay 不补造资金事实。

## 2. V2 Event Envelope
每事件字段：EventSequence(uint64，非零连续)、SchemaVersion(2)、EventType(封闭 enum)、PayloadVersion(非零)、Scope(GLOBAL|MARKET)、Market、Timestamp、强类型 Payload。GLOBAL 要求 Market 为空；MARKET 要求 Market 非空且存在。不得从 Market 是否为空推断 Scope。V1 Decoder 固定历史 Market 非空语义。混合 Scope Batch 按 EventSequence Apply。

## 3. EventBatch V2
逻辑字段：SchemaVersion、CommandType、CommandSequence、CreatedAt、WALSequence（仅 WAL 权威分配）、Events、AccountVersionChanges、Idempotency Metadata、可选 Migration Metadata。幂等元数据包括 ClientID、Scope、Key、RequestHash、完整 PersistedCommandResult、Result SchemaVersion。Batch 内 EventSequence 连续，跨 Batch 接续 StateStore。每个成功状态变更 Batch 都有 CommandSequence；只读查询不占用。

V1 CommandType 三种值和编码不变。V2 封闭命令表至少包括 PLACE_LIMIT、PLACE_MARKET、CANCEL、CREATE_ACCOUNT、CHANGE_ACCOUNT_STATUS、CREATE_ASSET、CHANGE_ASSET_STATUS、SIMULATED_CREDIT、PREPARE_FUNDS_MODE、ACTIVATE_FUNDS_TRADING、MIGRATION_IMPORT；具体数值在实现前固定，禁止与历史值冲突。Migration 初始化 Batch 使用历史最大 CommandSequence+1。

## 4. 序列语义
EventSequence 是领域事件顺序；WALSequence 是 WAL Batch 顺序；CommandSequence 是成功写命令顺序；OrderID、TradeID、JournalID、ReservationID、CreditID 独立；Account.Sequence、Order.Version、Reservation.Version 独立；PlacementSeq 是 FIFO 顺序。禁止混用。
V1→V2 默认保留历史 EventSequence、CommandSequence、实体 ID 和引用。目标 WALSequence 从 1 独立连续分配，并保留 SourceWALSequence→TargetWALSequence 映射。默认历史 Batch/Event 一对一转换；若拆分/合并，必须逐事件映射并同步更新 Trade.EventSequence 等全部引用，否则禁止迁移。

## 5. V2 EventType 清单
AccountCreated、AccountStatusChanged、AssetCreated、AssetStatusChanged、FundsModePrepared、FundsTradingActivated、SimulatedCreditApplied、JournalPosted、ReservationCreated、ReservationConsumed、ReservationReleased、TradeSettled；并兼容 OrderAccepted、OrderRejected、OrderOpened、TradeExecuted、OrderPartiallyFilled、OrderFilled、OrderCanceled。V1 历史 enum 数值和顺序不可改变。

## 6. 字段级 Payload 契约
所有未标为可选的字段均必填；金额为整数最小单位，禁止负数/隐式零值；ID 非零唯一。所有事件均携带 Envelope。引用必须在同 Batch 合法依赖顺序或既有 State 中可解析。

### AccountCreated（GLOBAL）
AccountID>0、AccountType(USER|SYSTEM)、Status=ACTIVE、CreatedAt。Account.Sequence=1；不得覆盖已有 ID。

### AccountStatusChanged（GLOBAL）
AccountID、ExpectedStatus、NewStatus、Reason、Actor/Command 来源。第一版仅 ACTIVE↔FROZEN；不允许 CLOSED；Expected 必须等于当前状态，重复转换拒绝。

### AssetCreated（GLOBAL）
AssetID（规范化非空）、Scale（范围实施前固定）、Status=ACTIVE、CreatedAt。AssetID 唯一；Scale 不可变。

### AssetStatusChanged（GLOBAL）
AssetID、ExpectedStatus、NewStatus、Reason。状态迁移表封闭；停用后禁止新资金业务，历史仍可 Replay。

### FundsModePrepared / FundsTradingActivated（GLOBAL）
ControlVersion、ExpectedPreviousFlags、NewFlags、ConfigHash、Reason、Actor。仅 false,false→true,false→true,true；Trading 蕴含 Mode。Prepare 验证 Asset、系统科目账户、MarketAssetBinding、精度、资金投影；Activate 另验证无活跃 Legacy。禁止自动降级。

### SimulatedCreditApplied（GLOBAL）
CreditID>0、AccountID(USER 且 ACTIVE)、AssetID(ACTIVE)、Amount>0、JournalID、来源类型/ID/Ordinal、Request identity。Apply 校验 Journal：Debit SYSTEM EXTERNAL_CLEARING、Credit USER USER_AVAILABLE；单资产平衡；Credit 来源唯一。

### JournalPosted（GLOBAL 或 MARKET）
JournalID>0、SourceType、SourceID、SourceOrdinal、AssetID、ReservationID（显式 0 表示无关联）、Postings。Posting：AccountID>0、LedgerAccountCode、AssetID、Direction、Amount>0。Journal 仅一个 Asset；Account 存在且科目权限匹配；Debit=Credit。来源唯一键=(SourceType,SourceID,SourceOrdinal)。不可更新删除。

### ReservationCreated（MARKET）
ReservationID、AccountID、OrderID、AssetID、InitialAmount>0、Remaining=Initial、Consumed=Released=0、Status=ACTIVE、Version=1、FundingJournalID、SourceOrdinal。账户/订单/资产匹配；每 Funded Order 一个 Reservation；冻结 Journal 为 USER_AVAILABLE Debit / USER_RESERVED Credit。

### ReservationConsumed / ReservationReleased（MARKET）
ReservationID、SourceType、SourceID、SourceOrdinal、Amount>0、RemainingBefore、RemainingAfter、JournalID、Reason。After=Before-Amount>=0；唯一键未使用；Journal.ReservationID 相同；Posting 与 mutation 对应；每条金额变化 Version+1。Released Reason 区分撤单和价格改善；不得超额释放。

### TradeSettled（MARKET）
TradeID、SettlementGroupID（首版等于 TradeID）、Buyer/Seller AccountID、Buyer/Seller ReservationID、BaseAssetID、QuoteAssetID、BaseAmount>0、QuoteAmount>0、BuyerConsumedQuote、BuyerReleasedQuote、SellerConsumedBase、QuoteJournalID、BaseJournalID。必须与 TradeExecuted、订单、MarketAssetBinding、Journal/Entry 一致；同 Trade 仅结算一次。Seller Base Released=0。Quote Journal 关联 Buyer Reservation；Base Journal 关联 Seller Reservation。

## 7. Journal / ReservationEntry 规则
Journal SourceType 与 ReservationEntry SourceType 是不同 enum。Journal 来源唯一键=(JournalSourceType,SourceID,SourceOrdinal)。Entry 唯一键=(ReservationID,EventSequence)，来源唯一键=(ReservationSourceType,SourceID,SourceOrdinal)。每 Entry 恰好引用一个 Journal；Journal 最多关联一个 Reservation；同 Journal 可对应同 Reservation 多条 Entry；Journal.ReservationID 必须等于 Entry.ReservationID。Buyer Quote Consumed/Released 可共享 Quote Journal，金额和等于 Buyer USER_RESERVED Debit。CREATED Before=0、After=Amount、Version=1；后续每条 mutation Version+1；Entry 链连续，末值等于 Reservation.RemainingAmount。

## 8. Funded Settlement Group
每笔 Funded Trade 恰好一个 TradeExecuted、TradeSettled、Quote Journal、Base Journal、双方 Reservation mutations 和 Maker/Taker Order transitions。按 TradeID/SettlementGroupID 关联，不依赖物理相邻；Batch 结束闭合。Legacy Trade 不得有资金事实。V1 Legacy Maker/Taker 子序列保持 Stage 2 约束。

## 9. 幂等
身份键必须是 Stage 2 的 (ClientID,Scope,Key)，持久化 RequestHash、完整 PersistedCommandResult、SchemaVersion、WALSequence、EventSequenceStart/End、CommandSequence、CreatedAt、ExpiresAt、RetentionPolicy。保留 OrderID、ExecutionStatus、OriginalResponseSummary、MatchesSummary 等既有字段；OriginalResponseSummary 是结构化摘要，不是 HTTP 原始响应字节。相同身份/Hash 返回原始结果且不写 WAL；不同 Hash 冲突。命令级前置拒绝不写幂等记录。V2 Scope 扩展不得改变 V1 Scope 值和语义。RequestHash 基于规范化业务请求，包含语义字段，排除时间和无关 Header。

## 10. WAL Frame / 时间戳
Stage 2 Frame 基线：32-byte header + JSON payload；Magic CXWL、format v1、record type 1、flags 0、WALSequence uint64 BE、timestamp int64 BE、payload length uint32 BE、CRC32 IEEE（最终以源码为准）。Frame Timestamp、DomainEvent.Timestamp、Batch.CreatedAt 不同。Migration 必须保留原 Frame Timestamp；普通 Append 自动生成时间戳的接口不能用于重写历史帧。

## 11. Decoder 与实施核对
V1 Decoder 只接受历史 Schema/事件/命令/字段和 Market 非空语义。V2 要求显式 Scope、PayloadVersion、Origin 和资金字段。V2 Replay V1 历史时不补造 Account/Reservation/Journal/TradeSettled。未知版本/事件/序列缺口/非法引用均失败启动。实施前核对 EventType、CommandType、PersistedCommandResult、IdempotencyIndexKey、WAL API、时间戳单位和 Snapshot DTO；冲突先出差异表，不得改变历史编码。

## 本轮契约补充（优先于本文前述冲突表述）
### V1 幂等 Scope 与 V2 扩展
Stage 2 的 IdempotencyScope 历史值严格保留：PLACE_LIMIT、PLACE_MARKET、CANCEL。V2 新增封闭 Scope：CREATE_ACCOUNT、CHANGE_ACCOUNT_STATUS、CREATE_ASSET、CHANGE_ASSET_STATUS、SIMULATED_CREDIT、PREPARE_FUNDS_MODE、ACTIVATE_FUNDS_TRADING，分别与同名 CommandType 一一对应。未知 Scope 拒绝；MIGRATION_IMPORT 是离线内部命令，不使用客户端 Idempotency Key/Result。V1 历史 Scope 的字节值和语义不得重命名或重解释。
Stage 2 IdempotencyResult 字段及类型必须保留：ClientID、Key、Scope、RequestHash([32]byte)、ExecutionStatus、OrderID、OriginalResponseSummary(ResponseSummary{HTTPStatus,Outcome,Message})、MatchesSummary([]MatchSummary{MakerOrderID,Price,Size})、WALSequence、EventSequenceStart、EventSequenceEnd、CommandSequence、CreatedAt、ExpiresAt(*int64)、RetentionPolicy、SchemaVersion。V2 可扩展结果承载 CreditID/管理命令结果，但不得丢弃或重解释上述字段。EventBatch.IdempotencyKey 与 IdempotencyResult 成对存在的历史约束必须保留。ResponseSummary 是结构化响应摘要，不是 HTTP 原始响应字节。过期/清理行为沿用 Stage 2 已验证语义，源码未核实前不新增清理策略。
### V2 Order 事件扩展
V2 的 OrderAccepted、OrderRejected、OrderOpened、OrderPartiallyFilled、OrderFilled、OrderCanceled 必须显式携带 Origin(LEGACY|FUNDED)、AccountID、ReservationID；TradeExecuted 显式携带 Origin。FUNDED：AccountID>0；正常接受并进入执行的订单必须在同 Batch 建立一个 Reservation 和 Funding Journal；生命周期事件重复携带并验证相同 AccountID/ReservationID。FUNDED OrderRejected 的 ReservationID=0，且不得有 Reservation/Journal/Posting/资金事实。LEGACY 历史 V1 事件在兼容视图中 Origin=LEGACY、AccountID=0、ReservationID=0；这些零值只允许 V1 兼容层，V2 不得新建 Legacy。Maker/Taker Origin 必须一致；Legacy Trade 不得 TradeSettled，Funded Trade 必须有完整 Settlement Group。
### 金额零值契约
Posting.Amount、Reservation 初始/消耗/释放 Entry Amount、Trade BaseAmount/QuoteAmount、BuyerConsumedQuote、SellerConsumedBase 必须 >0。TradeSettled.BuyerReleasedQuote 与 SellerBaseReleased 是摘要字段，允许且必须显式编码为 0；BuyerReleasedQuote=0 时不生成 Released Entry。任何零金额 Posting/ReservationEntry/Reservation mutation 事件均拒绝。金额均为定点整数，溢出拒绝。
### CREATED Entry 与 Funding Journal
ReservationCreated 事件派生唯一 CREATED Entry，不另设第二条创建事件。Funding Journal 的 SourceType=ORDER_FUNDING、SourceID=OrderID、SourceOrdinal=1、ReservationID=ReservationID；Posting 为 USER USER_AVAILABLE Debit / USER USER_RESERVED Credit，Amount=InitialAmount。JournalPosted 与 ReservationCreated 通过 ID 在 Batch 末尾闭合，不依赖物理相邻顺序。