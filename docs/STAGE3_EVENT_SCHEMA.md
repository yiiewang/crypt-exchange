# Stage 3：Event Schema 与持久化协议

> Stage 3 设计冻结版本；V1 事实与 V2 协议见“冻结协议总则（Stage 3 V2；规范性条款）”及“Stage 3.1 契约闭合补充（2026-12-18，规范性）”。

## 2026-12-18 方案 A 修订（规范性，优先于本文其他章节）

用户决定 **方案 A：取消旧数据兼容/迁移，保留当前 V1 运行代码**。本节优先于本文所有历史兼容、Legacy 与 Migration 表述：

- 当前 Stage 2 V1 代码（`domain`、`engine`、`wal/codec.go`、Snapshot）保留为现有运行基线；仅要求现有 V1 回归测试继续通过，不再要求 V1 golden fixture、历史字节兼容测试或 V1→V2 数据转换。
- V2 `CommandType` 白名单只有 10 个在线命令：`PLACE_LIMIT`、`PLACE_MARKET`、`CANCEL`、`CREATE_ACCOUNT`、`CHANGE_ACCOUNT_STATUS`、`CREATE_ASSET`、`CHANGE_ASSET_STATUS`、`SIMULATED_CREDIT`、`PREPARE_FUNDS_MODE`、`ACTIVATE_FUNDS_TRADING`。`MIGRATION_IMPORT` 删除，不再有 MigrationID/Manifest/CURRENT/Marker/只读 Scanner/V1→V2 Migration 目标。
- 所有 10 个在线命令的 `requestId` 必须非空；`idempotencyKey` 与 `idempotencyResult` 必须成对存在且 `idempotencyKey` 非空。不再有 V1 兼容命令空 `requestId` 或成对缺省的例外。
- V2 订单事件的 `origin` 唯一允许值为 `FUNDED`；`LEGACY` 从 V2 协议与 DTO 中删除。所有订单事件要求 `accountId>=1`；`OrderRejected` 的 `reservationId=0`，其余订单事件 `reservationId>=1`。
- V2 `IdempotencyResult.schemaVersion` 固定为 `2`，不再接受迁移历史 `schemaVersion=1`；ORDER 分支 `matchesSummary` 必须为数组（可为 `[]`，不得 `null`）。
- WAL 写入不允许混用 schema：V1 API 只能写空或纯 V1 WAL；`AppendExpectedV2` 只能写空或纯 V2 WAL；向已有另一版本 WAL 追加返回 `ErrBatchSchemaMismatch`。版本化读路径仍可识别文件中的记录版本用于诊断，但不得据此宣称 V1→V2 迁移或混合追加。
- 本修订取消此前 D-02/D-03/D-04/D-08/D-09/D-10 中依赖 V1 历史迁移的例外；其余 V2 严格结构、payload 字段、ResultKind、presence 与 WAL 锁内 expected 校验保持不变。

## 1. 版本与兼容
区分 WAL Frame FormatVersion、EventBatch SchemaVersion、Event PayloadVersion。Decoder 先读版本再选择 V1/V2 DTO；禁止把 V1 JSON 解到新增字段 V2 Struct 后用零值猜历史语义。未知版本、事件、命令、PayloadVersion、enum、必需字段缺失、非法引用、重复唯一键均拒绝；未知字段默认严格拒绝。

V1 保持 Stage 2 七种订单事件、三种命令、Market 非空及历史编码（当前 V1 运行基线，方案 A 不要求迁移）。V2 增加显式 Scope、资金事件、管理命令和账户版本变更；V2 不接受 `LEGACY` 订单。

## 2. V2 Event Envelope
每事件字段：EventSequence(uint64，非零连续)、SchemaVersion(2)、EventType(封闭 enum)、PayloadVersion(非零)、Scope(GLOBAL|MARKET)、Market、Timestamp、强类型 Payload。GLOBAL 要求 Market 为空；MARKET 要求 Market 非空且存在。不得从 Market 是否为空推断 Scope。V1 Decoder 固定历史 Market 非空语义。混合 Scope Batch 按 EventSequence Apply。

## 3. EventBatch V2
逻辑字段：SchemaVersion、CommandType、CommandSequence、CreatedAt、WALSequence（仅 WAL 权威分配）、Events、AccountVersionChanges、Idempotency Metadata。幂等元数据包括 ClientID、Scope、Key、RequestHash、完整 PersistedCommandResult、Result SchemaVersion。Batch 内 EventSequence 连续，跨 Batch 接续 StateStore。每个成功状态变更 Batch 都有 CommandSequence；只读查询不占用。方案 A 下不再有 Migration Metadata。

V1 CommandType 三种值和编码不变。V2 CommandType 使用精确字符串白名单：PLACE_LIMIT、PLACE_MARKET、CANCEL、CREATE_ACCOUNT、CHANGE_ACCOUNT_STATUS、CREATE_ASSET、CHANGE_ASSET_STATUS、SIMULATED_CREDIT、PREPARE_FUNDS_MODE、ACTIVATE_FUNDS_TRADING；不设数字 enum 编号，未知值拒绝。方案 A 下没有 `MIGRATION_IMPORT`。

## 4. 序列语义
EventSequence 是领域事件顺序；WALSequence 是 WAL Batch 顺序；CommandSequence 是成功写命令顺序；OrderID、TradeID、JournalID、ReservationID、CreditID 独立；Account.Sequence、Order.Version、Reservation.Version 独立；PlacementSeq 是 FIFO 顺序。禁止混用。
方案 A 取消 V1→V2 数据转换：不存在源 WALSequence→目标 WALSequence 映射或历史 Batch 拆分/合并规则。V2 新 WAL 从 Sequence=1 开始，V1 与 V2 各自独立运行，不混写。

## 5. V2 EventType 清单
AccountCreated、AccountStatusChanged、AssetCreated、AssetStatusChanged、FundsModePrepared、FundsTradingActivated、SimulatedCreditApplied、JournalPosted、ReservationCreated、ReservationConsumed、ReservationReleased、TradeSettled；以及 OrderAccepted、OrderRejected、OrderOpened、TradeExecuted、OrderPartiallyFilled、OrderFilled、OrderCanceled。V1 历史 enum 字符串保留在当前 V1 运行代码。

## 6. 字段级 Payload 契约
所有未标为可选的字段均必填；金额为整数最小单位，禁止负数/隐式零值；ID 非零唯一。所有事件均携带 Envelope。引用必须在同 Batch 合法依赖顺序或既有 State 中可解析。

### AccountCreated（GLOBAL）
AccountID>0、AccountType(USER|SYSTEM)、Status=ACTIVE、CreatedAt。Account.Sequence=1；不得覆盖已有 ID。

### AccountStatusChanged（GLOBAL）
AccountID、ExpectedStatus、NewStatus、Reason、Actor/Command 来源。第一版仅 ACTIVE↔FROZEN；不允许 CLOSED；Expected 必须等于当前状态，重复转换拒绝。

### AssetCreated（GLOBAL）
AssetID（规范化非空）、Scale（uint8，0–18）、Status=ACTIVE、CreatedAt。AssetID 唯一；Scale 不可变。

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
V2 的 OrderAccepted、OrderRejected、OrderOpened、OrderPartiallyFilled、OrderFilled、OrderCanceled 必须显式携带 Origin(LEGACY|FUNDED)、AccountID、ReservationID；TradeExecuted 显式携带 Origin。FUNDED：AccountID>0；正常接受并进入执行的订单必须在同 Batch 建立一个 Reservation 和 Funding Journal；生命周期事件重复携带并验证相同 AccountID/ReservationID。FUNDED OrderRejected 的 ReservationID=0，且不得有 Reservation/Journal/Posting/资金事实。LEGACY 历史 V1 事件在兼容视图中 Origin=LEGACY、AccountID=0、ReservationID=0；这些零值只允许 V1 兼容层和 Migration 生成的 V2 LEGACY 历史记录，V2 在线命令不得新建 Legacy。Maker/Taker Origin 必须一致；Legacy Trade 不得 TradeSettled，Funded Trade 必须有完整 Settlement Group。
### 金额零值契约
Posting.Amount、Reservation 初始/消耗/释放 Entry Amount、Trade BaseAmount/QuoteAmount、BuyerConsumedQuote、SellerConsumedBase 必须 >0。TradeSettled.BuyerReleasedQuote 与 SellerBaseReleased 是摘要字段，允许且必须显式编码为 0；BuyerReleasedQuote=0 时不生成 Released Entry。任何零金额 Posting/ReservationEntry/Reservation mutation 事件均拒绝。金额均为定点整数，溢出拒绝。
### CREATED Entry 与 Funding Journal
ReservationCreated 事件派生唯一 CREATED Entry，不另设第二条创建事件。Funding Journal 的 SourceType=ORDER_FUNDING、SourceID=OrderID、SourceOrdinal=1、ReservationID=ReservationID；Posting 为 USER USER_AVAILABLE Debit / USER USER_RESERVED Credit，Amount=InitialAmount。JournalPosted 与 ReservationCreated 通过 ID 在 Batch 末尾闭合，不依赖物理相邻顺序。

## 冻结协议总则（Stage 3 V2；规范性条款）

本节是 Stage 3 设计冻结的唯一规范性协议附录。本文其他章节若与本节冲突，以本节为准；实现不得自行选择其他解释。

### 1. Stage 2 V1 兼容事实

以 `dev@508ab4eac3b0c723109b27c3b2a45711501ed142` 为唯一 V1 基线：

- V1 EventType 字符串：`OrderAccepted`、`OrderRejected`、`OrderOpened`、`TradeExecuted`、`OrderPartiallyFilled`、`OrderFilled`、`OrderCanceled`。
- V1 CommandType 字符串：`PLACE_LIMIT`、`PLACE_MARKET`、`CANCEL`。
- V1 IdempotencyScope 是 string，且只有 `PLACE_LIMIT`、`PLACE_MARKET`、`CANCEL`。
- V1 IdempotencyIndexKey 是复合键 `(ClientID, Scope, Key)`。
- V1 EventBatch 分别持有 `IdempotencyKey` 和 `IdempotencyResult`；两者同时存在或同时不存在，且 Result.Key 必须等于 Batch.IdempotencyKey。
- V1 IdempotencyResult 字段/类型：ClientID(string)、Key(string)、Scope(IdempotencyScope)、RequestHash([32]byte)、ExecutionStatus(IdempotencyStatus)、OrderID(uint64)、OriginalResponseSummary(ResponseSummary{HTTPStatus int, Outcome string, Message string})、MatchesSummary([]MatchSummary{MakerOrderID uint64, Price PriceTicks, Size QtyUnits})、WALSequence(uint64)、EventSequenceStart(uint64)、EventSequenceEnd(uint64)、CommandSequence(uint64)、CreatedAt(int64)、ExpiresAt(*int64)、RetentionPolicy(string)、SchemaVersion(uint8)。
- V1 Engine 写入 `RetentionPolicy="permanent"`、`ExpiresAt=nil`；LookupIdempotency 只按复合键查找，不检查过期；StateStore 没有幂等清理流程；Snapshot 保存完整索引。因此 Stage 3 第一版继续永久保留，禁止 TTL、自动过期、清理或覆盖旧结果。V2 仍写 ExpiresAt=null、RetentionPolicy=permanent。
- V1 EventMeta 字段为 EventSeq、SchemaVersion、Timestamp、Market，Market 必须非空。V1 WAL Batch payload 字段为 SchemaVersion、WALSequence、CommandSequence、CommandType、RequestID、IdempotencyKey、Events、CreatedAt、IdempotencyResult。Frame Timestamp 与 Event Timestamp、Batch.CreatedAt 分离，Frame 时间单位为 Unix milliseconds。
- V1 WAL 只有 Append(batch)，要求 batch.WALSequence=lastSeq+1 并在写入后 fsync；没有 AppendExpected(expected,batch)。V2 必须新增锁内 expected 校验接口，不得描述为 V1 已有能力。
- V1 EventType/CommandType/Scope 均为字符串协议，不存在需要兼容的数字 enum 编号。V2 使用精确字符串值及封闭白名单。

### 2. V2 CommandType 与幂等 Scope

| CommandType | Idempotency Scope | ResultKind |
|---|---|---|
| PLACE_LIMIT | PLACE_LIMIT | ORDER |
| PLACE_MARKET | PLACE_MARKET | ORDER |
| CANCEL | CANCEL | ORDER |
| CREATE_ACCOUNT | CREATE_ACCOUNT | ACCOUNT_CREATED |
| CHANGE_ACCOUNT_STATUS | CHANGE_ACCOUNT_STATUS | ACCOUNT_STATUS_CHANGED |
| CREATE_ASSET | CREATE_ASSET | ASSET_CREATED |
| CHANGE_ASSET_STATUS | CHANGE_ASSET_STATUS | ASSET_STATUS_CHANGED |
| SIMULATED_CREDIT | SIMULATED_CREDIT | CREDIT_APPLIED |
| PREPARE_FUNDS_MODE | PREPARE_FUNDS_MODE | FUNDS_MODE_PREPARED |
| ACTIVATE_FUNDS_TRADING | ACTIVATE_FUNDS_TRADING | FUNDS_TRADING_ACTIVATED |

`MIGRATION_IMPORT` 是离线迁移操作，不是在线 Engine 客户端命令，不接受 ClientID/Scope/Key，不写在线 IdempotencyResult；其身份由 MigrationID/Manifest 管理。未知 CommandType/Scope 拒绝。V1 Scope 的值和语义不变。

### 3. V2 IdempotencyResult 扩展 DTO

- 原样保留第 1 节全部 V1 字段和类型；V2 SchemaVersion=2。
- ExecutionStatus 仍为 SUCCEEDED/REJECTED。前置 CommandRejected 不产生 WAL 或持久化幂等结果。
- 新增 ResultKind：ORDER、ACCOUNT_CREATED、ACCOUNT_STATUS_CHANGED、ASSET_CREATED、ASSET_STATUS_CHANGED、CREDIT_APPLIED、FUNDS_MODE_PREPARED、FUNDS_TRADING_ACTIVATED。
- 新增 ManagementResult 判别 Union。ResultKind=ORDER 时 ManagementResult 缺省；其他 ResultKind 时必须存在且仅能匹配一个分支。非适用字段必须从 JSON 缺省，不得用 0 表示缺失。
  - ACCOUNT_CREATED：AccountID、AccountType。
  - ACCOUNT_STATUS_CHANGED：AccountID、PreviousStatus、NewStatus。
  - ASSET_CREATED：AssetID、Scale。
  - ASSET_STATUS_CHANGED：AssetID、PreviousStatus、NewStatus。
  - CREDIT_APPLIED：CreditID、JournalID、AccountID、AssetID、Amount。
  - FUNDS_MODE_PREPARED：ControlVersion、ConfigHash、FundsModeEnabled=true、FundsTradingEnabled=false。
  - FUNDS_TRADING_ACTIVATED：ControlVersion、ConfigHash、FundsModeEnabled=true、FundsTradingEnabled=true。
- ORDER 分支使用原 OrderID、OriginalResponseSummary、MatchesSummary；管理分支 OrderID=0 且 MatchesSummary 为空。OriginalResponseSummary 是结构化摘要，不是 HTTP 原始字节。
- 相同复合身份和 RequestHash 返回持久化原结果且不写 WAL；同身份不同 Hash 冲突。RequestHash 基于规范化业务请求，覆盖影响语义的字段，排除时间、无关 Header 和传输字段；不得 Hash 原始 JSON 字节。规范化字段顺序、整数单位、字符串规范化及版本必须由命令 DTO 固定。
- 第一版 V1/V2 结果永久保留：ExpiresAt=null、RetentionPolicy=permanent；不得因过期、容量压力或 Snapshot 压缩删除。

### 4. Event Envelope / EventBatch V2

Event Envelope.Scope 只允许 GLOBAL/MARKET；IdempotencyResult.Scope 是命令幂等 Scope，二者完全不同，不得复用字段或 enum。

V2 Event Envelope 必须包含 EventSequence、SchemaVersion=2、EventType、PayloadVersion、Scope、Market、Timestamp、Payload。PayloadVersion 第一版固定 1；EventType 只允许 §5 精确白名单及本文“Stage 3.1 契约闭合补充”所列 19 种值。GLOBAL 要求 Market=""；MARKET 要求 Market 非空且存在。禁止根据 Market 是否为空推断 Scope。V1 Decoder 保持 Market 非空规则。

V2 EventBatch DTO 字段固定为：schemaVersion、walSequence、commandSequence、commandType、requestId、idempotencyKey、events、createdAt、idempotencyResult、accountVersionChanges。events 元素固定为 {type,data}；type 必须等于 data.EventType。accountVersionChanges 元素固定为 {accountId,expectedSequence,newSequence}，按 accountId 严格升序、不得重复，只包含本 Batch 实际发生账户/资金变化的既有账户。新账户在 AccountCreated 中初始化 Sequence=1，不列入变更数组。严格解码：未知字段、未知 enum、缺必填字段、重复字段、非法零值均拒绝。

WALSequence 由 Engine 观察当前尾部 expected 后写入 Batch；WAL 必须在自身锁内再次验证 expected=last+1。V1 Append(batch) 不提供此原子接口；V2 必须新增 AppendExpected(expected,batch) 或等价实现。每个成功状态变更 Batch 有 CommandSequence；迁移导入从历史最大 CommandSequence+1 接续。EventSequence、WALSequence、CommandSequence、OrderID、TradeID、JournalID、ReservationID、CreditID、Account.Sequence、OrderVersion、Reservation.Version、PlacementSeq 各自独立。

### 5. Journal / Reservation 来源

JournalSourceType：ORDER_FUNDING、TRADE_SETTLEMENT、ORDER_CANCELLATION、SIMULATED_CREDIT。

ReservationEntry.SourceType：ORDER_FUNDING、TRADE_SETTLEMENT、ORDER_CANCELLATION。

ReservationEntry.MutationType：CREATED、CONSUMED、RELEASED。

ReservationEntry.Reason：ORDER_FUNDING、TRADE_SETTLEMENT、ORDER_CANCELLATION、PRICE_IMPROVEMENT。

两个 SourceType 是不同 enum，不得互相强转。Journal 来源唯一键=(JournalSourceType,SourceID,SourceOrdinal)。ReservationEntry 主键=(ReservationID,EventSequence)，来源唯一键=(ReservationID,SourceType,SourceID,SourceOrdinal)。

SimulatedCreditApplied 只产生 Credit 事实和 JournalPosted：Journal SourceType=SIMULATED_CREDIT、SourceID=CreditID、SourceOrdinal=1、ReservationID=0；Posting 恰好为 SYSTEM EXTERNAL_CLEARING Debit 与 USER USER_AVAILABLE Credit，单资产、同金额且 Amount>0。模拟入账不创建 Reservation/ReservationEntry，不改变 Reserved。

ReservationCreated 是 CREATED Entry 唯一派生源，不另设 CREATED 事件。Funding Journal：SourceType=ORDER_FUNDING、SourceID=OrderID、SourceOrdinal=1、ReservationID=ReservationID；ReservationCreated 引用同一 FundingJournalID。派生 Entry：EventSequence=ReservationCreated.EventSequence、CommandSequence=Batch.CommandSequence、SourceType=ORDER_FUNDING、SourceID=OrderID、SourceOrdinal=1、MutationType=CREATED、Reason=ORDER_FUNDING、Amount=InitialAmount、RemainingBefore=0、RemainingAfter=InitialAmount、JournalID=FundingJournalID；Reservation.Version=1。JournalPosted 与 ReservationCreated 在同 Batch 通过 ID 双向引用，允许事件顺序不同，但必须 Batch 末尾闭合。Journal 不得关联多个 Reservation。

### 6. 金额零值契约

严格正数：Posting.Amount、Reservation.InitialAmount、ReservationEntry.Amount、Trade.BaseAmount、Trade.QuoteAmount、BuyerConsumedQuote、SellerConsumedBase、每笔成交价格/数量、所有适用的实体 ID。

合法零值：TradeSettled.BuyerReleasedQuote 可为 0；SellerBaseReleased 固定为 0；初始 FilledSize/CanceledSize、状态允许的累计字段可为 0；CREATED 的 RemainingBefore=0。BuyerReleasedQuote=0 必须显式编码，但不得产生 Released Entry、零 Posting 或零 mutation。非适用字段必须缺省；不能用 0 掩盖缺失引用。ReservationID=0 只允许 JournalPosted 明确无关联、Funded OrderRejected 无冻结，以及 V1 历史 Legacy 兼容视图；V2 新建 Legacy 订单禁止。所有金额定点整数，负数/溢出/超精度/零 TradeQuote 拒绝。

### 7. V2 Funded Order 事件字段

V2 不接受新建 LEGACY 订单；新订单 Origin=FUNDED，AccountID>0。除 Funded OrderRejected 外 ReservationID>0，且同 Batch 有唯一 ReservationCreated。所有订单生命周期事件重复携带并校验相同 Origin/AccountID/ReservationID。

| EventType | 必填 Payload 字段（不含 Envelope） |
|---|---|
| OrderAccepted | OrderID, ClientOrderID, RequestID, Origin, AccountID, ReservationID, Side, OrderType, Price, OriginalSize, OrderVersion |
| OrderRejected | OrderID, ClientOrderID, RequestID, Origin, AccountID, ReservationID=0, Side, OrderType, Price, OriginalSize, Reason, OrderVersion |
| OrderOpened | OrderID, ClientOrderID, Origin, AccountID, ReservationID, Side, Price, RemainingSize, OrderVersion, PlacementSeq |
| TradeExecuted | TradeID, Origin, TakerOrderID, MakerOrderID, Price, Quantity, TakerSide, MakerSide, ExpectedTakerVersion, ExpectedMakerVersion, CommandSequence, RequestID, TakerClientOrderID, MakerClientOrderID |
| OrderPartiallyFilled | OrderID, ClientOrderID, Origin, AccountID, ReservationID, TradeID, FillSize, CumulativeFilledSize, RemainingSize, OrderVersion, ExecutedPrice |
| OrderFilled | OrderID, ClientOrderID, Origin, AccountID, ReservationID, TradeID, FillSize, CumulativeFilledSize, RemainingSize=0, OrderVersion, ExecutedPrice |
| OrderCanceled | OrderID, ClientOrderID, RequestID, Origin, AccountID, ReservationID, CanceledSize, CumulativeFilledSize, RemainingSize=0, OrderVersion, Reason |

TradeExecuted 通过 TakerOrderID/MakerOrderID 解析订单并验证账户与 Reservation，不重复携带其 ID。Maker/Taker Origin 必须一致。Funded OrderRejected 已分配 OrderID，但不得有 Reservation、Funding Journal、Posting 或其他资金事实；CommandRejected 不分配 OrderID、不写 WAL、不持久化幂等结果。V1 历史订单在 V1 兼容视图中由 V1 Decoder 恢复为 Legacy；Migration 目标 V2 WAL 以显式 `origin=LEGACY` 编码历史订单；V2 不得根据 AccountID/ReservationID 零值推断 Legacy。

> 2026-12-18 Stage 3.1 契约闭合修订：上表 `Origin` 不再限定为 `FUNDED`。V2 在线新订单一律 `FUNDED`；Migration 目标 V2 WAL 中的 V1 历史订单以 `Origin=LEGACY, AccountID=0, ReservationID=0` 编码。Decoder 按结构接受两个值，在线命令/Apply 只允许新建 `FUNDED`；详见本文“Stage 3.1 契约闭合补充（2026-12-18，规范性）”。

### 8. Settlement 固定关联

每笔 Funded Trade 恰好一个 TradeExecuted、TradeSettled、Quote Journal、Base Journal、双方 Reservation mutation 集合和 Maker/Taker Order transitions；SettlementGroupID=TradeID；Batch 末尾闭合。

Quote Journal Source=(TRADE_SETTLEMENT,TradeID,1)，关联 Buyer Reservation；Base Journal Source=(TRADE_SETTLEMENT,TradeID,2)，关联 Seller Reservation。Buyer Consumed Entry SourceOrdinal=1；Buyer Price Improvement Released Entry SourceOrdinal=2（仅金额>0 时存在）；Seller Consumed Entry SourceOrdinal=1。Entry SourceID=TradeID。撤单 Entry Source=(ORDER_CANCELLATION,OrderID,1)。

Quote Journal：Buyer USER_RESERVED Debit=BuyerConsumedQuote+BuyerReleasedQuote；Seller USER_AVAILABLE Credit=TradeQuote；BuyerReleasedQuote>0 时 Buyer USER_AVAILABLE Credit=BuyerReleasedQuote。Base Journal：Seller USER_RESERVED Debit=SellerConsumedBase；Buyer USER_AVAILABLE Credit=BaseAmount；SellerBaseReleased=0。Quote/Base Journal 分别单资产平衡，Apply 从 Order/Trade/Reservation 独立复算。普通内部成交绝不经过 EXCHANGE_CUSTODY。

QuoteAmount=floor(PriceTicks*QtyUnits*QuoteScale/(PriceScale*QtyScale))。限价买 F(P,Q)=floor(P*Q*QuoteScale/(PriceScale*QtyScale))；BudgetDelta=F(limit,Q_after)-F(limit,Q_before)；Consumed=TradeQuote；Released=BudgetDelta-TradeQuote。价格改善释放非负；每笔 TradeQuote>0；Market Buy 全量 MatchPlan 后冻结逐笔 Quote 总和；流动性不足不冻结；Seller Base Released 固定 0。

### 9. 设计与实现边界

本附录冻结的是设计协议，不表示 V2 代码、测试、Migration 工具或 WAL Codec 已实现。实施时若发现源码与本附录不符，必须暂停并提交差异报告，不得静默改变历史 V1 数据或本协议。


## 13. 事件顺序与批末闭合

事件顺序不用于代替引用校验。ApplyContext 可暂存批内前向引用，但 Batch 结束必须验证：每个 Journal ID 唯一；每个 ReservationCreated 恰有且只有一个 Funding Journal；每个 Funded Order 有且只有一个 Reservation；每笔 Funded Trade 的 SettlementGroup 完整；每个 CreditID 唯一；所有 Source 唯一键唯一；所有 AccountVersionChanges 与实际受影响账户完全一致。缺失、重复、悬空、跨账户/资产/订单错绑均拒绝。

## 14. V2 Decoder 与版本隔离

Decoder 先解析最外层 SchemaVersion，再按 V1/V2 DTO 解码。V1 使用原始 V1 EventBatch、EventMeta、事件 payload 和 Market 非空规则；不得先解到 V2 DTO 再通过零值补齐。V2 使用严格 Envelope/PayloadVersion 和封闭 enum。禁止未知字段、未知 enum、缺必填字段、重复 JSON key、非法零值、非法引用。V1 历史 EventType/CommandType/Scope 原样保留；V2 不得重编号、重命名或重解释。


### 10. 规范字段类型与编码（冻结）

| 字段 | 类型与约束 |
|---|---|
| AccountID、OrderID、TradeID、JournalID、ReservationID、CreditID、EventSequence、WALSequence、CommandSequence、Account.Sequence、OrderVersion、Reservation.Version、PlacementSeq、ControlVersion | uint64；有效实体 ID/序号从 1 起 |
| AssetID | string；1–32 字节 ASCII 大写规范形式，仅允许 A-Z、0-9、下划线、连字符、点；禁止空白和隐式大小写转换 |
| Amount、Reservation 金额、Posting.Amount、ReservationEntry.Amount、Trade.BaseAmount、Trade.QuoteAmount | int64；资产最小单位整数；业务金额必须 >0，合法零值按第 6 节 |
| PriceTicks、QtyUnits | int64；分别与 Stage 2 domain.PriceTicks、domain.QtyUnits 一致 |
| Asset.Scale、Market PriceScale、QtyScale | uint8；Asset.Scale 固定 0–18，创建后不可变；Market 精度参数必须为正 |
| SourceOrdinal | uint32；从 1 起，按第 5/8 节固定分配 |
| Timestamp、CreatedAt、ExpiresAt | int64 Unix milliseconds；第一版 ExpiresAt 必须 null；负时间戳拒绝 |
| RequestHash、ConfigHash | Go [32]byte；JSON 编码为恰好 32 个 0..255 整数的数组，禁止改为 hex/base64 字符串；ConfigHash 使用 SHA-256 |
| AccountType | USER、SYSTEM |
| AccountStatus | ACTIVE、FROZEN |
| AssetStatus | ACTIVE、DISABLED |
| ReservationStatus | ACTIVE、CLOSED；RemainingAmount>0 必须 ACTIVE，RemainingAmount=0 必须 CLOSED |
| Order Origin | LEGACY、FUNDED；V2 新订单只允许 FUNDED |
| Direction | DEBIT、CREDIT |
| LedgerAccountCode | USER_AVAILABLE、USER_RESERVED、EXCHANGE_CUSTODY、EXTERNAL_CLEARING、FEE_REVENUE |
| Event Envelope Scope | GLOBAL、MARKET |
| EventType、CommandType、Idempotency Scope、JournalSourceType、ReservationEntry SourceType、MutationType、ReservationEntry Reason、ResultKind、Side、OrderType、OrderRejectedReason、OrderCanceledReason、Actor | string enum；只允许本附录及 2026-12-18 闭合补充明确列出的精确值，未知值拒绝 |

所有 JSON 整数字段必须使用 UseNumber 或严格整数 Token 解码，禁止经 float64 中转。int64 运算使用 checked arithmetic 或 math/big；中间值溢出、负值、超精度拒绝。JSON 的缺省、null、0 是不同状态，解码必须保留区别。

### 11. ManagementResult Union 字段类型

| ResultKind | ManagementResult 字段及类型 |
|---|---|
| ACCOUNT_CREATED | AccountID:uint64；AccountType:USER/SYSTEM |
| ACCOUNT_STATUS_CHANGED | AccountID:uint64；PreviousStatus/NewStatus:ACTIVE/FROZEN |
| ASSET_CREATED | AssetID:string；Scale:uint8 |
| ASSET_STATUS_CHANGED | AssetID:string；PreviousStatus/NewStatus:ACTIVE/DISABLED |
| CREDIT_APPLIED | CreditID:uint64；JournalID:uint64；AccountID:uint64；AssetID:string；Amount:int64 (>0) |
| FUNDS_MODE_PREPARED | ControlVersion:uint64；ConfigHash:[32]byte；FundsModeEnabled=true；FundsTradingEnabled=false |
| FUNDS_TRADING_ACTIVATED | ControlVersion:uint64；ConfigHash:[32]byte；FundsModeEnabled=true；FundsTradingEnabled=true |

ResultKind 与 ManagementResult 必须唯一匹配；非适用字段缺省，不得用 0 代替。Asset.Scale 不得超过 18。资金控制 ConfigHash 覆盖规范化 Asset、MarketAssetBinding、Market 精度和系统科目账户配置。

## Stage 3.1 契约闭合补充（2026-12-18，规范性）

本节是 `STAGE3_1_SPEC_CLOSURE_REPORT.md` 所记录差异的规范性闭合，属于 Stage 3 冻结协议的一部分。本文前述表述及后续草案若与本节冲突，以本节为准。

### 15.1 封闭枚举与字段类型

在原有枚举基础上补充以下精确字符串枚举：

| 类型 | 允许值 | 说明 |
| --- | --- | --- |
| `Side` | `BID`, `ASK` | 与 Stage 2 `domain.Side` 语义一致 |
| `OrderType` | `LIMIT`, `MARKET` | 与 Stage 2 `domain.OrderType` 语义一致 |
| `OrderRejectedReason` | `INSUFFICIENT_LIQUIDITY` | V1/V2 订单级拒绝原因 |
| `OrderCanceledReason` | `CANCELED` | V1/V2 撤单原因 |
| `Actor` | `CLIENT`, `SYSTEM`, `MIGRATION` | 管理事件审计来源；具体身份由 Batch/幂等结果/Manifest 关联 |

`ReservationEntry.Reason` 仍为封闭枚举：`ORDER_FUNDING`、`TRADE_SETTLEMENT`、`ORDER_CANCELLATION`、`PRICE_IMPROVEMENT`。管理事件 payload 中的审计 `reason` 是非空字符串，不属于该枚举；`OrderRejected` 与 `OrderCanceled` 分别使用上表的专用枚举。

公共标量规则：

- `uint64`/`int64`/`uint32`/`uint8`/`int32` 必须使用严格整数 Token，禁止小数、指数、经 `float64` 中转和溢出；`int32` 仅用于 `originalResponseSummary.httpStatus`；
- 所有实体 ID、序列、版本、PlacementSeq、SourceOrdinal 使用下表的 `u64>=1` / `u32>=1`，除非字段规则明确允许 `0`；
- 所有对象、数组、字符串和布尔值必须按字段矩阵出现；除 `expiresAt` 外不得用 `null` 伪装缺省；
- 所有 lowerCamelCase key 精确匹配，未知字段和重复 JSON key 一律拒绝；
- Batch 的 `requestId` 与 §15.4.1 中实际列出 `requestId` 的事件 payload（`OrderAccepted`、`OrderRejected`、`TradeExecuted`、`OrderCanceled`）的 `requestId` 恒必填且类型为 string；`SimulatedCreditApplied` payload 的 `requestId` 必须非空；Stage 3.1 Codec 对 `commandType=MIGRATION_IMPORT` 和 7 个 V2 新增管理命令（`CREATE_ACCOUNT`、`CHANGE_ACCOUNT_STATUS`、`CREATE_ASSET`、`CHANGE_ASSET_STATUS`、`SIMULATED_CREDIT`、`PREPARE_FUNDS_MODE`、`ACTIVATE_FUNDS_TRADING`）拒绝空 `requestId`；对 `commandType=PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL` 只校验 key presence/type，允许空 `requestId`（承载 V1 迁移历史），在线路径由 Stage 3.2+ 校验拒绝空 `requestId` 并强制幂等对存在；
- `clientOrderId` 为 string，可为空；`clientId` 保留 V1 原值，可为空；`idempotencyKey`/`IdempotencyResult.key` 在出现时必须非空；
- `AssetID` 为 1–32 字节 ASCII 大写规范形式，仅允许 `A-Z`、`0-9`、`_`、`-`、`.`。

### 15.2 V2 EventBatch 结构闭合

`V2EventBatch` 固定 10 字段和 presence 规则：

- `schemaVersion=2`、`walSequence>=1`、`commandSequence>=1`、`commandType`、`requestId`、`events`（非空数组）、`createdAt`（int64>=0）、`accountVersionChanges`（必须出现，可为空数组）恒必填；
- `idempotencyKey` 与 `idempotencyResult` 必须同时存在或同时缺省；出现时 `idempotencyKey` 非空且 `idempotencyResult.key == idempotencyKey`；
- 7 个 V2 新增管理命令（`CREATE_ACCOUNT`、`CHANGE_ACCOUNT_STATUS`、`CREATE_ASSET`、`CHANGE_ASSET_STATUS`、`SIMULATED_CREDIT`、`PREPARE_FUNDS_MODE`、`ACTIVATE_FUNDS_TRADING`）在结构上必须同时存在幂等对（Stage 3.1 只校验结构，业务幂等索引留待 3.2+）；
- `PLACE_LIMIT`、`PLACE_MARKET`、`CANCEL` 为兼容 V1 历史迁移允许幂等对同时缺省；在线 V2 必须同时存在，由 3.2+ 命令校验执行；
- `MIGRATION_IMPORT` 的 `idempotencyKey` 与 `idempotencyResult` 必须同时缺省，`requestId` 非空；
- `accountVersionChanges` 每项固定 `{accountId:u64>=1, expectedSequence:u64>=1, newSequence:u64>=1}`（`accountId` 为唯一规范 JSON key，`accountID` 不接受为别名；Go 结构字段名可保留为 `AccountID`，对应 JSON tag 必须为 `accountId`），按 `accountId` 严格升序且无重复，结构上要求 `newSequence == expectedSequence + 1`（发生 uint64 溢出即拒绝）；
- 只要幂等结果出现：`idempotencyResult.scope == commandType`、`idempotencyResult.resultKind` 必须等于冻结协议 §2 的映射、`idempotencyResult.walSequence == batch.walSequence`、`idempotencyResult.commandSequence == batch.commandSequence`；新产生的在线 V2 结果 `idempotencyResult.schemaVersion == 2`；迁移历史 V1 Batch 的幂等结果保留源 `schemaVersion=1`，其余字段按本节校验；迁移若通过拆分/合并改变目标 WALSequence，必须同步更新结果 WALSequence/event sequence 引用并保留映射，不得让结果指向旧序号；
- Stage 3.1 只校验上述结构关系；`accountVersionChanges` 与后续 Apply 的 `AffectedAccounts` 集合精确相等仍由 3.2+ Apply 校验。

### 15.3 V2 IdempotencyResult 结构闭合

V2 使用独立 `V2IdempotencyResult`；V1 DTO 与 V1 JSON 字节保持原样。V2 公共字段为：

`clientId`(string)、`key`(非空 string)、`scope`(Idempotency Scope)、`requestHash`([32]uint8)、`executionStatus`(`SUCCEEDED`|`REJECTED`)、`originalResponseSummary`(`{httpStatus:int32, outcome:非空 string, message:string}`)、`walSequence`(u64>=1)、`eventSequenceStart`(u64>=1)、`eventSequenceEnd`(u64>=1 且 >= start)、`commandSequence`(u64>=1)、`createdAt`(i64>=0)、`expiresAt`(必须出现且为 `null`)、`retentionPolicy`(固定 `permanent`)、`schemaVersion`（新在线 V2 结果为 `2`；迁移历史 V1 结果保留源值 `1`）、`resultKind`。

分支规则：

| `resultKind` | `orderId` | `matchesSummary` | `managementResult` |
| --- | --- | --- | --- |
| `ORDER` | 必填，u64>=1 | 必填数组，可为 `[]`，不得 `null` | 必须缺省 |
| `ACCOUNT_CREATED`、`ACCOUNT_STATUS_CHANGED`、`ASSET_CREATED`、`ASSET_STATUS_CHANGED`、`CREDIT_APPLIED`、`FUNDS_MODE_PREPARED`、`FUNDS_TRADING_ACTIVATED` | 必须缺省 | 必须缺省 | 必填，且字段集合只匹配对应分支 |

`ORDER` 分支的 `matchesSummary` 元素固定为 `{makerOrderId, price, size}`：三字段必填、不得为 `null`、拒绝未知字段；`makerOrderId` 为 `uint64 >0`，`price` 为 `int64`（PriceTicks，>0），`size` 为 `int64`（QtyUnits，>0）。`matchesSummary` 数组允许为空数组 `[]`，不得为 `null`。

`managementResult` 各分支与冻结协议 §11 完全一致，全部 lowerCamelCase：`accountId`/`accountType`、`accountId`/`previousStatus`/`newStatus`、`assetId`/`scale`、`assetId`/`previousStatus`/`newStatus`、`creditId`/`journalId`/`accountId`/`assetId`/`amount`、`controlVersion`/`configHash`/`fundsModeEnabled`/`fundsTradingEnabled`。管理场景领域内存中的 `OrderID=0`、空 `MatchesSummary` 不编码到 JSON。

### 15.4 V2 Event Envelope 与 payload 固定字段

Envelope 固定 key：`eventSequence`(u64>=1)、`schemaVersion=2`、`eventType`、`payloadVersion=1`、`scope`(`GLOBAL`|`MARKET`)、`market`(string；GLOBAL 必须 `""`，MARKET 必须非空)、`timestamp`(i64>=0)、`payload`。

以下类型缩写：`u64>=1`、`u32>=1`、`i64>=0`、`i64>0`、`[32]uint8` 分别表示严格整数/数组规则；`OrderOrigin` 为 `LEGACY|FUNDED`。

#### 15.4.1 订单与成交事件（全部为 MARKET）

| EventType | payload 精确字段（全部必填，除明确标注外） |
| --- | --- |
| `OrderAccepted` | `orderId:u64>=1`, `clientOrderId:string`, `requestId:string`, `origin:OrderOrigin`, `accountId:u64`, `reservationId:u64`, `side:Side`, `orderType:OrderType`, `price:int64`, `originalSize:i64>0`, `orderVersion:u64>=1` |
| `OrderRejected` | `orderId:u64>=1`, `clientOrderId:string`, `requestId:string`, `origin:OrderOrigin`, `accountId:u64`, `reservationId:u64=0`, `side:Side`, `orderType:OrderType`, `price:int64`, `originalSize:i64>0`, `reason:OrderRejectedReason`, `orderVersion:u64>=1` |
| `OrderOpened` | `orderId:u64>=1`, `clientOrderId:string`, `origin:OrderOrigin`, `accountId:u64`, `reservationId:u64`, `side:Side`, `price:i64>0`, `remainingSize:i64>0`, `orderVersion:u64>=2`, `placementSeq:u64>=1` |
| `TradeExecuted` | `tradeId:u64>=1`, `origin:OrderOrigin`, `takerOrderId:u64>=1`, `makerOrderId:u64>=1`, `price:i64>0`, `quantity:i64>0`, `takerSide:Side`, `makerSide:Side`, `expectedTakerVersion:u64>=1`, `expectedMakerVersion:u64>=1`, `commandSequence:u64>=1`, `requestId:string`, `takerClientOrderId:string`, `makerClientOrderId:string` |
| `OrderPartiallyFilled` | `orderId:u64>=1`, `clientOrderId:string`, `origin:OrderOrigin`, `accountId:u64`, `reservationId:u64`, `tradeId:u64>=1`, `fillSize:i64>0`, `cumulativeFilledSize:i64>0`, `remainingSize:i64>0`, `orderVersion:u64>=2`, `executedPrice:i64>0` |
| `OrderFilled` | 与 `OrderPartiallyFilled` 同字段，但 `remainingSize=0` |
| `OrderCanceled` | `orderId:u64>=1`, `clientOrderId:string`, `requestId:string`, `origin:OrderOrigin`, `accountId:u64`, `reservationId:u64`, `canceledSize:i64>0`, `cumulativeFilledSize:i64>=0`, `remainingSize=0`, `orderVersion:u64>=2`, `reason:OrderCanceledReason` |

订单字段结构规则：

- `origin=FUNDED` 时 `accountId>=1`；正常 `FUNDED` 订单的 `reservationId>=1`，`OrderRejected` 固定 `reservationId=0`；
- `origin=LEGACY` 时 `accountId=0` 且 `reservationId=0`；仅用于迁移历史和 V1 兼容视图，在线新订单禁止创建 `LEGACY`；
- `orderType=LIMIT` 时 `price>0`；`orderType=MARKET` 时 `price=0`；
- `TradeExecuted` 的 `takerSide` 与 `makerSide` 必须相反，`takerOrderId != makerOrderId`；Maker/Taker 的 Origin 一致性、订单状态与版本由 Apply 校验；
- `requestId` 的空值兼容规则见 §15.1。

#### 15.4.2 管理与资金事件

| EventType | Scope | payload 精确字段 |
| --- | --- | --- |
| `AccountCreated` | GLOBAL | `accountId:u64>=1`, `accountType:USER|SYSTEM`, `status:"ACTIVE"`, `createdAt:i64>=0` |
| `AccountStatusChanged` | GLOBAL | `accountId:u64>=1`, `expectedStatus:ACTIVE|FROZEN`, `newStatus:ACTIVE|FROZEN`（须不同于 expected）, `reason:非空 string`, `actor:Actor` |
| `AssetCreated` | GLOBAL | `assetId:AssetID`, `scale:uint8(0..18)`, `status:"ACTIVE"`, `createdAt:i64>=0` |
| `AssetStatusChanged` | GLOBAL | `assetId:AssetID`, `expectedStatus:ACTIVE|DISABLED`, `newStatus:ACTIVE|DISABLED`（须不同于 expected）, `reason:非空 string` |
| `FundsModePrepared` | GLOBAL | `controlVersion:u64>=1`, `expectedPreviousFlags:Flags`, `newFlags:Flags`, `configHash:[32]uint8`, `reason:非空 string`, `actor:Actor`；固定 `expectedPreviousFlags={false,false}`, `newFlags={true,false}` |
| `FundsTradingActivated` | GLOBAL | 同 `FundsModePrepared` 字段；固定 `expectedPreviousFlags={true,false}`, `newFlags={true,true}` |
| `SimulatedCreditApplied` | GLOBAL | `creditId:u64>=1`, `accountId:u64>=1`, `assetId:AssetID`, `amount:i64>0`, `journalId:u64>=1`, `sourceType:"SIMULATED_CREDIT"`, `sourceId:u64>=1`, `sourceOrdinal:u32=1`, `requestId:非空 string` |
| `JournalPosted` | GLOBAL 或 MARKET | `journalId:u64>=1`, `sourceType:JournalSourceType`, `sourceId:u64>=1`, `sourceOrdinal:u32>=1`, `assetId:AssetID`, `reservationId:u64>=0`, `postings:[]Posting`（非空） |
| `ReservationCreated` | MARKET | `reservationId:u64>=1`, `accountId:u64>=1`, `orderId:u64>=1`, `assetId:AssetID`, `initialAmount:i64>0`, `remainingAmount:i64>0`, `consumedAmount=0`, `releasedAmount=0`, `status:"ACTIVE"`, `version=1`, `fundingJournalId:u64>=1`, `sourceOrdinal:u32=1`；结构要求 `remainingAmount == initialAmount` |
| `ReservationConsumed` | MARKET | `reservationId:u64>=1`, `sourceType:"TRADE_SETTLEMENT"`, `sourceId:u64>=1`, `sourceOrdinal:u32>=1`, `amount:i64>0`, `remainingBefore:i64>0`, `remainingAfter:i64>=0`, `journalId:u64>=1`, `reason:"TRADE_SETTLEMENT"` |
| `ReservationReleased` | MARKET | `reservationId:u64>=1`, `sourceType:TRADE_SETTLEMENT|ORDER_CANCELLATION`, `sourceId:u64>=1`, `sourceOrdinal:u32>=1`, `amount:i64>0`, `remainingBefore:i64>0`, `remainingAfter:i64>=0`, `journalId:u64>=1`, `reason:ORDER_CANCELLATION|PRICE_IMPROVEMENT`；`sourceType=ORDER_CANCELLATION` 时 reason 必须为 `ORDER_CANCELLATION`，`sourceType=TRADE_SETTLEMENT` 时 reason 必须为 `PRICE_IMPROVEMENT` |
| `TradeSettled` | MARKET | `tradeId:u64>=1`, `settlementGroupId:u64>=1`, `buyerAccountId:u64>=1`, `sellerAccountId:u64>=1`, `buyerReservationId:u64>=1`, `sellerReservationId:u64>=1`, `baseAssetId:AssetID`, `quoteAssetId:AssetID`, `baseAmount:i64>0`, `quoteAmount:i64>0`, `buyerConsumedQuote:i64>0`, `buyerReleasedQuote:i64>=0`, `sellerConsumedBase:i64>0`, `sellerBaseReleased=0`, `quoteJournalId:u64>=1`, `baseJournalId:u64>=1`；第一版 `settlementGroupId == tradeId` |

嵌套对象固定字段：

- `Flags`：`{fundsModeEnabled:bool, fundsTradingEnabled:bool}`，两个 key 恒必填；
- `Posting`：`{accountId:u64>=1, ledgerAccountCode:LedgerAccountCode, assetId:AssetID, direction:DEBIT|CREDIT, amount:i64>0}`，全部必填；`postings` 内每个 `assetId` 必须等于 Journal 的 `assetId`；
- `SimulatedCreditApplied` 为 GLOBAL 且 `sourceId == creditId`、`sourceOrdinal == 1`；`JournalPosted` 的 `sourceType=SIMULATED_CREDIT` 固定 `scope=GLOBAL`、`market=""`、`reservationId=0`，其他 Journal SourceType 固定 `scope=MARKET`、`market` 非空且 `reservationId>=1`；具体 `journalId` 与来源关系由 Apply 校验；
- `ReservationConsumed`/`ReservationReleased` 的 `remainingAfter == remainingBefore - amount` 由 Apply 按 Integer 运算校验；结构校验拒绝 `remainingAfter > remainingBefore` 或 `amount > remainingBefore`；
- `ReservationCreated` 的 `fundingJournalId`、`JournalPosted` 的 `postings` 合计平衡以及 Batch 末尾闭合由 Apply 校验。

### 15.5 `requestId` 与 `MIGRATION_IMPORT` 的 Phase 边界

- `V2EventBatch` 的 `requestId` 字段恒出现且类型为 string；语义上，新产生的在线 V2 命令（10 种）以及 `MIGRATION_IMPORT` 必须非空；
- Stage 3.1 Codec 按 `commandType` 校验结构：对 `MIGRATION_IMPORT` 和 7 个 V2 新增管理命令（`CREATE_ACCOUNT`、`CHANGE_ACCOUNT_STATUS`、`CREATE_ASSET`、`CHANGE_ASSET_STATUS`、`SIMULATED_CREDIT`、`PREPARE_FUNDS_MODE`、`ACTIVATE_FUNDS_TRADING`）拒绝空 `requestId`；对 `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL` 只校验 key presence/type，并结构性允许空 `requestId` 与幂等对同时缺省，以承载 V1 迁移历史；
- 迁移历史 V1 Batch 转为 V2 时，若源 V1 `requestId` 为空，则目标 `requestId` 原样为空，不伪造新值；该兼容只适用于保留的 `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL` 历史 Batch；
- 在线命令路径（Stage 3.2+）：`PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL` 必须拒绝空 `requestId` 并强制在线幂等对存在；7 个 V2 新增管理命令的空 `requestId` 拒绝与结构幂等对已由 Stage 3.1 Codec 覆盖，在线业务幂等索引校验仍由 3.2+ 执行；
- `MIGRATION_IMPORT` 的 `requestId` 在 Stage 3.1 Codec 只要求非空；`requestId == Manifest.MigrationID` 与 `MigrationID` 全局唯一性由 Stage 3.6 Migration preflight 校验。

### 15.6 Stage 3.1 与后续 Apply 的边界

Stage 3.1 严格 Decoder/Encoder 负责：JSON 结构、字段 presence、类型/宽度、封闭 enum、重复 key、未知字段、字段级零值/相等规则和 V1/V2 版本隔离。以下不进入 3.1 Codec：

- 跨事件引用完整性、Batch 内 EventSequence 连续性与首值 StateStore 校验、`TradeExecuted.commandSequence == Batch.commandSequence`、ID 唯一性、Orderbook/Order 状态迁移和撮合结果复算（3.1 只校验每个 `eventSequence>=1` 与基础字段结构）；
- Ledger Debit/Credit 平衡、Balance 投影、Reservation Entry 链、Settlement Group 闭合；
- `AccountVersionChanges` 与 `AffectedAccounts` 的集合相等；
- 在线 `Origin=FUNDED` 强制、幂等索引冲突和永久保留查询；
- Migration Manifest/Marker/CURRENT、只读 Scanner、V2 Snapshot。

上述边界在 3.2～3.6 阶段按各自授权实现并验收；3.1 不得将范围外的 FZ 项标为 PASS。
