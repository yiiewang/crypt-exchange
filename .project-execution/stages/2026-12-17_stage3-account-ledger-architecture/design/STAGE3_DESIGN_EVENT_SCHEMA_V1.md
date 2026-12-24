# Stage 3：Event Schema 与持久化协议

> 文档类型：Stage 3 现行设计契约（规范性）。
> 现行口径：**单一 schema、无版本概念、无旧数据兼容、无数据迁移**。
> 状态说明：本文描述的是设计目标态；实际代码与测试完成状态见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`。

## 1. 总则

1. Stage 3 只有一种 `EventBatch` 结构、一种事件 Envelope、一种严格 Codec 和一种 WAL 写入路径；不存在版本字段、版本分派或历史格式兼容分支。
2. 输入数据只允许本文明确列出的字段、类型、枚举和取值范围。未知字段、重复 JSON key、未知枚举、缺失必填字段、错误类型、非法零值、非法引用一律拒绝。
3. 缺省、显式 `null`、空字符串、空数组和数值 `0` 是不同状态，解码必须保留区别，不得用零值补齐缺失事实。
4. 字段契约采用 lowerCamelCase JSON key。Go 字段名可不同，但 JSON tag 必须精确匹配本文。
5. 所有整数使用 Token 级严格解析；禁止经 `float64` 中转，禁止小数、指数、超精度和溢出。
6. 设计、实现与验收必须分开；本文不表示生产代码已实现或测试已通过。

## 2. EventBatch 固定结构

`EventBatch` 固定字段如下：

```text
walSequence, commandSequence, commandType, requestId,
idempotencyKey, events, createdAt, idempotencyResult,
accountVersionChanges
```

| 字段 | 类型 | 约束 |
|---|---|---|
| `walSequence` | uint64 | `>=1`，由 WAL 权威分配；Batch 中写入值必须等于实际预期序号 |
| `commandSequence` | uint64 | `>=1`；每个成功状态变更 Batch 都有 |
| `commandType` | string | 只允许 §4 的白名单 |
| `requestId` | string | 非空；1–128 字节 ASCII 可见字符 `0x21..0x7E`；所有命令强制要求 |
| `idempotencyKey` | string | 非空；1–128 字节 ASCII 可见字符 `0x21..0x7E`；必须与 `idempotencyResult` 成对出现 |
| `events` | array | 非空数组；元素固定为 `{type,data}` |
| `createdAt` | int64 | Unix milliseconds，`>=0` |
| `idempotencyResult` | object | 必须与 `idempotencyKey` 成对出现；按 §7 校验 |
| `accountVersionChanges` | array | 必须出现，可为 `[]`；元素固定 `{accountId,expectedSequence,newSequence}`；按 `accountId` 严格升序且无重复 |

`events` 元素：

- `type` 为事件类型字符串；
- `data` 为事件 Envelope 对象；
- `type` 必须等于 `data.eventType`。

`accountVersionChanges` 元素：

- `accountId`：`uint64 >=1`；
- `expectedSequence`：`uint64 >=1`；
- `newSequence`：`uint64 >=1`；
- 结构上要求 `newSequence == expectedSequence + 1`，溢出拒绝；
- 集合中只包含本 Batch 实际发生账户或资金变化的既有账户；新账户在 `AccountCreated` 中初始化为 1，不进入该数组。

## 3. Event Envelope 固定结构

Envelope 固定字段：

```text
eventSequence, eventType, scope, market, timestamp, payload
```

| 字段 | 类型 | 约束 |
|---|---|---|
| `eventSequence` | uint64 | `>=1`；Batch 内连续，跨 Batch 接续 |
| `eventType` | string | 只允许 §5 白名单 |
| `scope` | string | `GLOBAL` 或 `MARKET` |
| `market` | string | `GLOBAL` 必须为 `""`；`MARKET` 必须非空且存在 |
| `timestamp` | int64 | Unix milliseconds，`>=0` |
| `payload` | object | 按 `eventType` 使用强类型结构解码，禁止透传通用 map |

Envelope 的 `scope` 与幂等 `scope` 是两个不同层级的字段，不得复用或互相推断。不得从 `market` 是否为空反推 `scope`。

## 4. CommandType、幂等 Scope 与 ResultKind

### 4.1 CommandType

```text
PLACE_LIMIT, PLACE_MARKET, CANCEL,
CREATE_ACCOUNT, CHANGE_ACCOUNT_STATUS,
CREATE_ASSET, CHANGE_ASSET_STATUS,
SIMULATED_CREDIT, PREPARE_FUNDS_MODE, ACTIVATE_FUNDS_TRADING
```

### 4.2 幂等 Scope

幂等 Scope 与 CommandType 一一对应，使用同一组字符串：

```text
PLACE_LIMIT, PLACE_MARKET, CANCEL,
CREATE_ACCOUNT, CHANGE_ACCOUNT_STATUS,
CREATE_ASSET, CHANGE_ASSET_STATUS,
SIMULATED_CREDIT, PREPARE_FUNDS_MODE, ACTIVATE_FUNDS_TRADING
```

必须满足 `idempotencyResult.scope == commandType`。

### 4.3 ResultKind

```text
ORDER, ACCOUNT_CREATED, ACCOUNT_STATUS_CHANGED, ASSET_CREATED,
ASSET_STATUS_CHANGED, CREDIT_APPLIED, FUNDS_MODE_PREPARED,
FUNDS_TRADING_ACTIVATED
```

CommandType 到 ResultKind 的固定映射：

| CommandType | ResultKind |
|---|---|
| `PLACE_LIMIT` | `ORDER` |
| `PLACE_MARKET` | `ORDER` |
| `CANCEL` | `ORDER` |
| `CREATE_ACCOUNT` | `ACCOUNT_CREATED` |
| `CHANGE_ACCOUNT_STATUS` | `ACCOUNT_STATUS_CHANGED` |
| `CREATE_ASSET` | `ASSET_CREATED` |
| `CHANGE_ASSET_STATUS` | `ASSET_STATUS_CHANGED` |
| `SIMULATED_CREDIT` | `CREDIT_APPLIED` |
| `PREPARE_FUNDS_MODE` | `FUNDS_MODE_PREPARED` |
| `ACTIVATE_FUNDS_TRADING` | `FUNDS_TRADING_ACTIVATED` |

未知值拒绝。执行状态用 `executionStatus` 表示，不新增命令类型。

## 5. EventType 清单

```text
AccountCreated, AccountStatusChanged,
AssetCreated, AssetStatusChanged,
FundsModePrepared, FundsTradingActivated,
SimulatedCreditApplied, JournalPosted,
ReservationCreated, ReservationConsumed, ReservationReleased,
TradeSettled,
OrderAccepted, OrderRejected, OrderOpened, TradeExecuted,
OrderPartiallyFilled, OrderFilled, OrderCanceled
```

事件类型与 Scope 约束：

- 管理、资金与账户事件为 `GLOBAL`，`market=""`；
- 订单与成交事件为 `MARKET`，`market` 非空且存在；
- `JournalPosted` 可为 `GLOBAL` 或 `MARKET`，由来源类型决定；
- `Reservation*` 与 `TradeSettled` 为 `MARKET`。

## 6. 字段级 Payload 契约

所有字段除明确可为空或允许零值外均必填。所有实体 ID 从 1 起。所有金额为资产最小单位整数。所有订单均为 Funded 订单，必须存在账户与 Reservation 语义；订单事件不携带来源标记。所有 payload 中的 `requestId` 与 Batch `requestId` 同受约束：非空、1–128 字节 ASCII 可见字符 `0x21..0x7E`。

### 6.1 订单与成交事件（全部 MARKET）

| EventType | payload 精确字段 |
|---|---|
| `OrderAccepted` | `orderId:u64>=1`, `clientOrderId:string`, `requestId:string`, `accountId:u64>=1`, `reservationId:u64>=1`, `side:Side`, `orderType:OrderType`, `price:int64`, `originalSize:i64>0`, `orderVersion:u64>=1` |
| `OrderRejected` | `orderId:u64>=1`, `clientOrderId:string`, `requestId:string`, `accountId:u64>=1`, `reservationId:u64=0`, `side:Side`, `orderType:OrderType`, `price:int64`, `originalSize:i64>0`, `reason:OrderRejectedReason`, `orderVersion:u64>=1` |
| `OrderOpened` | `orderId:u64>=1`, `clientOrderId:string`, `accountId:u64>=1`, `reservationId:u64>=1`, `side:Side`, `price:i64>0`, `remainingSize:i64>0`, `orderVersion:u64>=2`, `placementSeq:u64>=1` |
| `TradeExecuted` | `tradeId:u64>=1`, `takerOrderId:u64>=1`, `makerOrderId:u64>=1`, `price:i64>0`, `quantity:i64>0`, `takerSide:Side`, `makerSide:Side`, `expectedTakerVersion:u64>=1`, `expectedMakerVersion:u64>=1`, `commandSequence:u64>=1`, `requestId:string`, `takerClientOrderId:string`, `makerClientOrderId:string` |
| `OrderPartiallyFilled` | `orderId:u64>=1`, `clientOrderId:string`, `accountId:u64>=1`, `reservationId:u64>=1`, `tradeId:u64>=1`, `fillSize:i64>0`, `cumulativeFilledSize:i64>0`, `remainingSize:i64>0`, `orderVersion:u64>=2`, `executedPrice:i64>0` |
| `OrderFilled` | 与 `OrderPartiallyFilled` 同字段，但 `remainingSize=0` |
| `OrderCanceled` | `orderId:u64>=1`, `clientOrderId:string`, `requestId:string`, `accountId:u64>=1`, `reservationId:u64>=1`, `canceledSize:i64>0`, `cumulativeFilledSize:i64>=0`, `remainingSize=0`, `orderVersion:u64>=2`, `reason:OrderCanceledReason` |

结构规则：

- `orderType=LIMIT` 时 `price>0`；`orderType=MARKET` 时 `price=0`；
- `TradeExecuted` 的 `takerSide` 与 `makerSide` 必须相反，`takerOrderId != makerOrderId`；
- Maker/Taker 订单状态、账户、Reservation 一致性由 Apply 校验；
- `OrderRejected` 分配 `orderId` 并持久化幂等结果，但 `reservationId=0`，不得有 Funding Journal、Posting 或其他资金事实；
- `CommandRejected` 不是领域事件，不写 WAL、不分配 `orderId`、不持久化幂等结果。

### 6.2 管理与资金事件

| EventType | Scope | payload 精确字段 |
|---|---|---|
| `AccountCreated` | GLOBAL | `accountId:u64>=1`, `accountType:USER\|SYSTEM`, `status:"ACTIVE"`, `createdAt:i64>=0` |
| `AccountStatusChanged` | GLOBAL | `accountId:u64>=1`, `expectedStatus:ACTIVE\|FROZEN`, `newStatus:ACTIVE\|FROZEN`（须不同于 expected）, `reason:非空 string`, `actor:Actor` |
| `AssetCreated` | GLOBAL | `assetId:AssetID`, `scale:uint8(0..18)`, `status:"ACTIVE"`, `createdAt:i64>=0` |
| `AssetStatusChanged` | GLOBAL | `assetId:AssetID`, `expectedStatus:ACTIVE\|DISABLED`, `newStatus:ACTIVE\|DISABLED`（须不同于 expected）, `reason:非空 string` |
| `FundsModePrepared` | GLOBAL | `controlVersion:u64>=1`, `expectedPreviousFlags:Flags`, `newFlags:Flags`, `configHash:[32]uint8`, `reason:非空 string`, `actor:Actor`；固定 `expectedPreviousFlags={false,false}`, `newFlags={true,false}` |
| `FundsTradingActivated` | GLOBAL | 同 `FundsModePrepared`；固定 `expectedPreviousFlags={true,false}`, `newFlags={true,true}` |
| `SimulatedCreditApplied` | GLOBAL | `creditId:u64>=1`, `accountId:u64>=1`, `assetId:AssetID`, `amount:i64>0`, `journalId:u64>=1`, `sourceType:"SIMULATED_CREDIT"`, `sourceId:u64>=1`, `sourceOrdinal:u32=1`, `requestId:非空 string` |
| `JournalPosted` | GLOBAL 或 MARKET | `journalId:u64>=1`, `sourceType:JournalSourceType`, `sourceId:u64>=1`, `sourceOrdinal:u32>=1`, `assetId:AssetID`, `reservationId:u64>=0`, `postings:[]Posting`（非空） |
| `ReservationCreated` | MARKET | `reservationId:u64>=1`, `accountId:u64>=1`, `orderId:u64>=1`, `assetId:AssetID`, `initialAmount:i64>0`, `remainingAmount:i64>0`, `consumedAmount=0`, `releasedAmount=0`, `status:"ACTIVE"`, `version=1`, `fundingJournalId:u64>=1`, `sourceOrdinal:u32=1`；结构要求 `remainingAmount == initialAmount` |
| `ReservationConsumed` | MARKET | `reservationId:u64>=1`, `sourceType:"TRADE_SETTLEMENT"`, `sourceId:u64>=1`, `sourceOrdinal:u32>=1`, `amount:i64>0`, `remainingBefore:i64>0`, `remainingAfter:i64>=0`, `journalId:u64>=1`, `reason:"TRADE_SETTLEMENT"` |
| `ReservationReleased` | MARKET | `reservationId:u64>=1`, `sourceType:TRADE_SETTLEMENT\|ORDER_CANCELLATION`, `sourceId:u64>=1`, `sourceOrdinal:u32>=1`, `amount:i64>0`, `remainingBefore:i64>0`, `remainingAfter:i64>=0`, `journalId:u64>=1`, `reason:ORDER_CANCELLATION\|PRICE_IMPROVEMENT`；`sourceType=ORDER_CANCELLATION` 时 `reason` 必须为 `ORDER_CANCELLATION`；`sourceType=TRADE_SETTLEMENT` 时 `reason` 必须为 `PRICE_IMPROVEMENT` |
| `TradeSettled` | MARKET | `tradeId:u64>=1`, `settlementGroupId:u64>=1`, `buyerAccountId:u64>=1`, `sellerAccountId:u64>=1`, `buyerReservationId:u64>=1`, `sellerReservationId:u64>=1`, `baseAssetId:AssetID`, `quoteAssetId:AssetID`, `baseAmount:i64>0`, `quoteAmount:i64>0`, `buyerConsumedQuote:i64>0`, `buyerReleasedQuote:i64>=0`, `sellerConsumedBase:i64>0`, `sellerBaseReleased=0`, `quoteJournalId:u64>=1`, `baseJournalId:u64>=1`；第一版 `settlementGroupId == tradeId` |

嵌套对象固定字段：

- `Flags`：`{fundsModeEnabled:bool, fundsTradingEnabled:bool}`，两字段必填；
- `Posting`：`{accountId:u64>=1, ledgerAccountCode:LedgerAccountCode, assetId:AssetID, direction:DEBIT|CREDIT, amount:i64>0}`，全部必填；
- `JournalPosted` 的 `sourceType=SIMULATED_CREDIT` 固定 `scope=GLOBAL`、`market=""`、`reservationId=0`；`ORDER_FUNDING`、`TRADE_SETTLEMENT`、`ORDER_CANCELLATION` 固定 `scope=MARKET`、`market` 非空且 `reservationId>=1`；
- `ReservationConsumed`/`ReservationReleased` 的 `remainingAfter == remainingBefore - amount` 由 Apply 按整数运算校验；结构校验拒绝 `remainingAfter > remainingBefore` 或 `amount > remainingBefore`；
- `ReservationCreated.fundingJournalId`、`JournalPosted.postings` 的借贷平衡和 Batch 末尾闭合由 Apply 校验。

## 7. 幂等结果契约

`idempotencyResult` 公共字段：

```text
clientId, key, scope, requestHash, executionStatus,
originalResponseSummary, walSequence, eventSequenceStart,
eventSequenceEnd, commandSequence, createdAt, expiresAt,
retentionPolicy, resultKind
```

| 字段 | 约束 |
|---|---|
| `clientId` | string，非空；1–64 字节 ASCII 可见字符 `0x21..0x7E` |
| `key` | 非空；1–128 字节 ASCII 可见字符 `0x21..0x7E`，且等于 Batch 的 `idempotencyKey` |
| `scope` | §4.2 白名单，且等于 CommandType |
| `requestHash` | `[32]uint8`，JSON 为 32 个 `0..255` 整数数组；由命令规范化编码的 SHA-256 计算（编码与固定测试向量见 Stage 3.6 规格 §4.2/§4.3），不得依赖 JSON 序列化顺序 |
| `executionStatus` | `SUCCEEDED` 或 `REJECTED` |
| `originalResponseSummary` | `{httpStatus:int32, outcome:非空 string, message:string}` |
| `walSequence` | `uint64 >=1`，等于所在 Batch 的 `walSequence` |
| `eventSequenceStart` | `uint64 >=1` |
| `eventSequenceEnd` | `uint64 >= eventSequenceStart` |
| `commandSequence` | `uint64 >=1`，等于所在 Batch 的 `commandSequence` |
| `createdAt` | int64 Unix milliseconds，`>=0` |
| `expiresAt` | 必须出现且必须为 `null` |
| `retentionPolicy` | 固定 `permanent` |
| `resultKind` | §4.3 白名单，且与 CommandType 映射一致 |

分支字段矩阵：

| `resultKind` | `orderId` | `matchesSummary` | `managementResult` |
|---|---|---|---|
| `ORDER` | 必填，`uint64>=1` | 必填数组，可为 `[]`，不得为 `null` | 必须缺省 |
| 其他七种 | 必须缺省 | 必须缺省 | 必填对象，字段集合必须唯一匹配对应分支 |

`matchesSummary` 元素固定为 `{makerOrderId, price, size}`，三字段必填、不得为 `null`、拒绝未知字段；`makerOrderId:u64>=1`，`price:i64>0`，`size:i64>0`。

`managementResult` 字段矩阵：

| ResultKind | 字段 |
|---|---|
| `ACCOUNT_CREATED` | `accountId`, `accountType` |
| `ACCOUNT_STATUS_CHANGED` | `accountId`, `previousStatus`, `newStatus` |
| `ASSET_CREATED` | `assetId`, `scale` |
| `ASSET_STATUS_CHANGED` | `assetId`, `previousStatus`, `newStatus` |
| `CREDIT_APPLIED` | `creditId`, `journalId`, `accountId`, `assetId`, `amount` |
| `FUNDS_MODE_PREPARED` | `controlVersion`, `configHash`, `fundsModeEnabled=true`, `fundsTradingEnabled=false` |
| `FUNDS_TRADING_ACTIVATED` | `controlVersion`, `configHash`, `fundsModeEnabled=true`, `fundsTradingEnabled=true` |

管理分支中 `OrderID=0` 与空 `MatchesSummary` 只作为领域内存零值，不写入 JSON。非适用字段必须缺省，不得用 `0`、`[]`、`null` 或空字符串伪装缺失。

## 8. Journal、Reservation 与 Settlement 规则

`JournalSourceType`：

```text
ORDER_FUNDING, TRADE_SETTLEMENT, ORDER_CANCELLATION, SIMULATED_CREDIT
```

`ReservationEntry.SourceType`：

```text
ORDER_FUNDING, TRADE_SETTLEMENT, ORDER_CANCELLATION
```

`MutationType`：`CREATED, CONSUMED, RELEASED`。
`ReservationEntry.Reason`：`ORDER_FUNDING, TRADE_SETTLEMENT, ORDER_CANCELLATION, PRICE_IMPROVEMENT`。

两个 SourceType 枚举不得混用。来源唯一键：

- Journal：`(journalSourceType, sourceId, sourceOrdinal)`；
- ReservationEntry 主键：`(reservationId, eventSequence)`；
- ReservationEntry 来源键：`(reservationId, sourceType, sourceId, sourceOrdinal)`。

`SimulatedCreditApplied` 只产生 Credit 与 Journal：Journal.SourceType=`SIMULATED_CREDIT`、Journal.ReservationID=0、Posting 为 `SYSTEM EXTERNAL_CLEARING Debit` 与 `USER USER_AVAILABLE Credit`，单资产、同金额、`Amount>0`；不得创建 Reservation 或 ReservationEntry。

`ReservationCreated` 是 CREATED Entry 的唯一来源。Funding Journal 来源为 `(ORDER_FUNDING, orderId, 1)`，并在同 Batch 与 `ReservationCreated` 通过 `fundingJournalId` 双向闭合。

每笔 Funded Trade 恰好一个完整 Settlement Group：

- 一个 `TradeExecuted`；
- 一个 `TradeSettled`；
- 一个 Quote Journal 与一个 Base Journal；
- 买卖双方 Reservation mutation 集合；
- Maker/Taker 订单状态转移。

Quote Journal 来源 `(TRADE_SETTLEMENT, tradeId, 1)`，Base Journal 来源 `(TRADE_SETTLEMENT, tradeId, 2)`。普通内部成交不经过 `EXCHANGE_CUSTODY`。

## 9. 零值与金额契约

严格正数：

- `Posting.Amount`、`Reservation.InitialAmount`、`ReservationEntry.Amount`；
- `Trade.BaseAmount`、`Trade.QuoteAmount`；
- `BuyerConsumedQuote`、`SellerConsumedBase`；
- 每笔成交价格与数量；
- 所有适用实体 ID。

合法零值：

- `TradeSettled.BuyerReleasedQuote` 可为 0，但不得产生零金额 Entry；
- `SellerBaseReleased` 固定为 0；
- 初始 `FilledSize`/`CanceledSize`、状态允许的累计字段可为 0；
- CREATED Entry 的 `remainingBefore=0`；
- `OrderRejected.reservationId=0`；
- `JournalPosted.sourceType=SIMULATED_CREDIT` 时 `reservationId=0`。

不得用 0 掩盖缺失引用。负数、溢出、超精度、零 `TradeQuote`、非法零值一律拒绝。

## 10. 规范字段类型

| 字段类别 | 类型与约束 |
|---|---|
| ID 与序列 | `uint64`，有效实体 ID 与序列从 1 起；允许 0 的字段按本文明确说明 |
| `AssetID` | 1–32 字节 ASCII 大写规范形式，仅允许 `A-Z`、`0-9`、`_`、`-`、`.` |
| 金额类 | `int64`，资产最小单位整数；按本文正数与合法零值规则校验 |
| `PriceTicks`、`QtyUnits` | `int64` |
| `Asset.Scale` | `uint8`，范围 0–18，创建后不可变 |
| Market 精度 | `PriceScale`、`QtyScale`、`TickSize`、`LotSize` 均为 `int64`，必须为正；配置语义见 Stage 3.6 规格 §5.1 |
| `SourceOrdinal` | `uint32`，从 1 起 |
| 时间 | `int64` Unix milliseconds |
| Hash | `[32]uint8`，JSON 为 32 个整数数组；禁止 hex/base64 字符串 |
| `AccountType` | `USER`、`SYSTEM` |
| `AccountStatus` | `ACTIVE`、`FROZEN` |
| `AssetStatus` | `ACTIVE`、`DISABLED` |
| `ReservationStatus` | `ACTIVE`、`CLOSED`；`RemainingAmount>0` 必须 ACTIVE，`RemainingAmount=0` 必须 CLOSED |
| `Direction` | `DEBIT`、`CREDIT` |
| `LedgerAccountCode` | `USER_AVAILABLE`、`USER_RESERVED`、`EXCHANGE_CUSTODY`、`EXTERNAL_CLEARING`、`FEE_REVENUE` |
| Envelope Scope | `GLOBAL`、`MARKET` |
| `Side` | `BID`、`ASK` |
| `OrderType` | `LIMIT`、`MARKET` |
| `OrderRejectedReason` | `INSUFFICIENT_LIQUIDITY` |
| `OrderCanceledReason` | `CANCELED` |
| `Actor` | `CLIENT`、`SYSTEM` |

所有 JSON 整数必须使用 Token 级严格解析或等价方案；中间运算使用 `math/big` 或 checked arithmetic。缺省、`null`、0 必须区分。

## 11. 严格 Codec 契约

### 11.1 解码

1. 使用 `json.Decoder` Token 级解析或等价方案；禁止 `float64` 中转。
2. 全文档及所有嵌套对象检测重复 JSON key；发现即拒绝。
3. 所有对象执行字段白名单；未列字段一律拒绝。
4. 必填字段缺失、显式 `null` 出现在非可空字段、空字符串伪装缺省、数组伪装对象、整数精度错误一律拒绝。
5. 枚举、字段类型、宽度、范围、集合关系、字段内零值和相等规则按本文执行。
6. `type == data.eventType` 必须成立。
7. Envelope 固定字段必须全部出现；`GLOBAL` 的 `market` 必须存在且为 `""`，`MARKET` 的 `market` 必须非空。
8. `idempotencyKey` 与 `idempotencyResult` 必须成对出现；`resultKind` 与 `managementResult` 分支必须唯一匹配。
9. `accountVersionChanges` 必须按 `accountId` 严格升序、无重复，且 `newSequence == expectedSequence + 1`。

### 11.2 编码

编码路径必须在写 WAL 前执行与解码相同的结构与字段校验，并确认 payload 可按其 `eventType` 严格解析为对应结构。校验失败的 Batch 不得写入，不得改变 WAL 序号或状态。

## 12. WAL 持久化边界

1. WAL Frame 由固定长度 Header、payload 与 CRC32 组成；Frame Timestamp、Event Timestamp 与 `Batch.CreatedAt` 是不同字段，单位为 Unix milliseconds。
2. WAL 写入必须使用原子序号接口：调用方观察 `NextSequence`，写入方在自身锁内再次验证 `expected == last+1`，随后写入并 fsync。
3. Stage 3.6 严格启动路径不接受不完整尾帧：任何残尾、截断帧、CRC/解码/结构或序号错误均启动失败，不得截断或修改原文件（历史「可截断不完整尾帧」规则不再适用于 Stage 3.6）；完整帧的 CRC、解码、结构或序号错误必须失败，不得静默跳过。Stage 3.6 严格打开状态机见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` §6.3。
4. 成功写入后返回实际 `walSequence`；调用方必须用返回值核对预期序号。
5. 本文不定义旧数据扫描、迁移或历史格式读取能力；这些能力不属于 Stage 3 目标。

## 13. Apply 边界

本文固定数据结构与字段级校验。下列语义由 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` 与后续实施阶段规定和验证：

- 跨事件引用完整性、Batch 内 `EventSequence` 连续性、ID 唯一性；
- Orderbook 状态迁移、数量守恒和撮合结果复算；
- Ledger Debit/Credit 平衡、Balance 投影和 Reservation Entry 链；
- Settlement Group 闭合；
- `accountVersionChanges` 与实际受影响账户集合精确一致；
- 幂等冲突、永久保留和查询语义；
- Snapshot 全量字段、`CXS3` 格式与恢复（见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` §6.1/§6.3）。

Stage 3.1 只覆盖单一 schema 的 DTO、严格 Codec 与 WAL 写入/读取入口；不得把后续 Apply 语义标为已覆盖。
