# Stage 3：Event Schema 与持久化协议

> 状态：设计基线候选（CONDITIONAL PASS）
> 依赖：STAGE3_ARCHITECTURE.md

## 1. 三层版本

必须区分 WAL Frame FormatVersion、EventBatch SchemaVersion、Event Payload Version。Frame 字节布局不变时不升级 WAL FormatVersion。Batch v1/v2 必须使用版本感知 Decoder。禁止将 v1 JSON 直接解码到新增字段的 v2 Struct 后用零值猜测历史语义。

未知 SchemaVersion、EventType、PayloadVersion、缺失必需字段、非法 enum、非法引用必须拒绝。未知 JSON 字段默认严格拒绝，除非协议明确允许忽略。

## 2. EventScope

~~~go
type EventScope uint8
const (
    EventScopeGlobal EventScope = 1
    EventScopeMarket EventScope = 2
)
~~~

v2 每个事件必须显式声明 Scope：
- GLOBAL：Market 必须为空；
- MARKET：Market 必须非空且在 MarketSpecs 中存在。

不得从 Market 是否为空推断 Scope。一个 EventBatch 可包含 GLOBAL 和 MARKET 事件，按 EventSequence 顺序 Apply。v1 Decoder 固定历史 Market 非空规则，不接受 GLOBAL 事件。

## 3. EventBatch 公共结构

~~~go
type EventBatch struct {
    SchemaVersion uint16
    CommandType CommandType
    CommandSequence uint64
    WALSequence uint64
    CreatedAt int64
    Events []DomainEvent
    IdempotencyKey string
    RequestHash [32]byte
    OriginalResult PersistedCommandResult
    AccountVersionChanges []AccountVersionChange
}
~~~

WALSequence 的分配必须只有一个权威来源；不能由 HTTP 输入。Append 结果与 Candidate 游标一致。Batch 内 EventSequence 连续，跨 Batch 接续 StateStore.LastAppliedEventSeq。CommandSequence 只属于写命令提交序列；GET 查询响应序号不得混用。

## 4. 独立序列语义

- EventSequence：领域事件顺序；
- WALSequence：WAL Batch 记录顺序；
- CommandSequence：写命令顺序；
- OrderID、TradeID、JournalID、ReservationID、CreditID：各自实体标识；
- Account.Sequence：账户聚合版本；
- Order.Version、Reservation.Version：实体版本；
- PlacementSeq：订单簿 FIFO 顺序。

禁止跨语义复用。

### 4.1 历史迁移映射

v1→v2 默认保留历史 EventSequence 原值、顺序和引用。迁移初始化事件追加在历史最大 EventSequence 之后。默认历史事件一对一转换，不得拆分、合并或重排。

若确需扩展事件数量，必须建立 SourceEventSequence→TargetEventSequence 逐事件映射，并同步映射所有引用字段（包括 Trade.EventSequence），通过旧、新完整 Replay 证明历史语义等价；没有完整映射证明禁止迁移。

目标 WALSequence 在 v2 WAL 中独立从 1 连续分配，每个目标 Batch 保留 SourceWALSequence 映射。CommandSequence 历史值不因 WAL 重新编号而改变。

## 5. 事件族

事件名称必须在实现前形成唯一 enum 清单。第一版至少包括：

GLOBAL 主数据/控制事件：
- AccountCreated
- AccountStatusChanged（仅 ACTIVE↔FROZEN）
- AssetCreated
- AssetStatusChanged
- FundsModePrepared
- FundsTradingActivated
- SimulatedCreditApplied（独立模拟入账）

MARKET 订单/成交事件：
- OrderAccepted
- OrderRejected
- OrderOpened
- TradeExecuted
- OrderPartiallyFilled
- OrderFilled
- OrderCanceled

资金事件：
- JournalPosted
- ReservationCreated
- ReservationConsumed
- ReservationReleased
- TradeSettled

订单/成交关联资金事件为 MARKET 并带 Market；独立模拟入账为 GLOBAL。事件的 EventType、Scope、SchemaVersion、PayloadVersion 合法组合必须表驱动校验，不能隐式默认。Stage 2 Legacy 事件类型和顺序必须兼容。

## 6. Journal / Posting

~~~go
type Journal struct {
    JournalID uint64
    SourceType JournalSourceType
    SourceID uint64
    SourceOrdinal uint32
    AssetID string
    ReservationID uint64 // 0 表示不关联 Reservation
    Postings []Posting
}
~~~

Journal SourceType 与 ReservationEntry SourceType 是独立 enum/命名空间。Journal 来源唯一键为 (JournalSourceType, SourceID, SourceOrdinal)。第一版来源至少 SIMULATED_CREDIT、ORDER_FUNDING、TRADE_SETTLEMENT、ORDER_CANCELLATION。

每 Journal 只允许一个 AssetID；Posting.AssetID 必须一致；Amount>0；Account 存在且科目与 AccountType 匹配；Debit 总额等于 Credit 总额。Journal 最多关联一个 Reservation：
- ORDER_FUNDING 关联订单 Reservation；
- TRADE_SETTLEMENT Quote Journal 关联 Buyer Reservation；
- TRADE_SETTLEMENT Base Journal 关联 Seller Reservation；
- 无关联时显式 ReservationID=0。

## 7. ReservationEntry

ReservationEntry SourceType 第一版：SIMULATED_CREDIT、ORDER_FUNDING、TRADE_SETTLEMENT、ORDER_CANCELLATION。PRICE_IMPROVEMENT 不属于 SourceType；价格改善用 TRADE_SETTLEMENT 下 MutationType/Reason 表达。

Entry 唯一键：(ReservationID, EventSequence)。业务来源唯一键：(SourceType, SourceID, SourceOrdinal)。

每条 Entry 必须且只能引用一个 Journal；Journal 最多关联一个 Reservation；一个 Journal 可对应同一 Reservation 的多条 Entry。Journal.ReservationID 必须等于 Entry.ReservationID。

- CREATED：Amount=InitialAmount，RemainingBefore=0，RemainingAfter=Amount，Version=1；
- CONSUMED/RELEASED：Amount>0，RemainingAfter=RemainingBefore-Amount，每条 Entry 使 Version +1；
- 首条 Entry 必须 CREATED；
- 前一 Entry.RemainingAfter=下一 Entry.RemainingBefore；
- 最后一条 RemainingAfter=Reservation.RemainingAmount；
- Initial=Remaining+Consumed+Released；
- Journal 必须存在、资产一致、Posting 方向和金额与 Entry 相符。

## 8. TradeSettled 摘要

每个 Funded Trade 恰好一个 TradeSettled，至少包含：
- TradeID、SettlementGroupID（第一版等于 TradeID）；
- BuyerAccountID、SellerAccountID；
- BuyerReservationID、SellerReservationID；
- BaseAssetID、QuoteAssetID；
- BaseAmount、QuoteAmount；
- BuyerConsumedQuote、BuyerReleasedQuote、SellerConsumedBase；
- QuoteJournalID、BaseJournalID。

摘要必须与 TradeExecuted、Journal/Posting、ReservationEntry 和 Reservation 当前值交叉核对。买方 Quote Reservation 可有 CONSUMED 和 RELEASED 两条 Entry，两条引用同一 Quote Journal；金额之和等于该 Journal 的 Buyer USER_RESERVED Debit。卖方 Base Entry 金额等于 Base Journal 的 Seller USER_RESERVED Debit。Base seller released 第一版必须为 0。

## 9. Funded Settlement Group

每组恰好包含一个 TradeExecuted、一个 TradeSettled、一个 Quote Journal、一个 Base Journal、买卖双方 Reservation mutation、Maker/Taker Order 状态转换。关联依赖 ID，不依赖事件相邻。ApplyContext 在 Batch 结束时验证闭合。

Stage 2 Legacy 交易事件子序列必须保持 TradeExecuted → Maker 状态事件 → Taker 状态事件。资金事件可在 Batch 内其他位置，但必须通过 SettlementGroupID/RelatedTradeID 关联并最终闭合。

## 10. v1/v2 兼容

- v1 仅允许历史事件、历史字段和 Market 非空语义；禁止资金事件及 Scope 推断。
- v2 必须显式 Scope；允许资金事件、AccountVersionChanges、Origin/Funds 控制字段。
- v2 历史 Legacy Replay 使用明确 Legacy 兼容语义，不补造 Journal、Reservation 或 TradeSettled。
- v2 新建订单必须显式 Origin=FUNDED，不得零值默认 Legacy。
- SchemaVersion 不代表资金模式。

## 11. 编解码与校验

确定性编码；无序集合稳定排序。解码后验证版本组合、必需字段、enum、数值范围、Scope/Market、引用存在性、ID 唯一性、EventSequence 连续性、Settlement Group 闭合、AccountVersionChanges 与受影响账户集合一致，以及 Journal/Reservation/Balance/Order/Orderbook 不变量。

## 12. WAL Frame 兼容与时间戳

Stage 2 Frame：32-byte header + JSON payload；Magic CXWL、format v1、record type 1、flags 0、WALSequence uint64 BE、timestamp int64 BE、payload length uint32 BE、CRC32 IEEE。字节布局不变则不升级 WAL FormatVersion；Payload 的 Batch SchemaVersion 区分 v1/v2。

Frame timestamp 由 WAL Append 层生成，可能不同于 DomainEvent.Timestamp。Migration 必须保留每条原始 Frame timestamp，不得用迁移当前时间替换。若无法保留，必须作为显式协议变化记录并证明不参与领域语义；默认不允许静默改变。

## 13. 实施前核对

核对真实 EventType、Codec、Apply 顺序、WALSequence 分配点、Snapshot DTO 和旧数据样本。本文结构是协议设计，不得未经核对直接复制为生产 Go 类型。
