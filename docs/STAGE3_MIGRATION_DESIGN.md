# Stage 3：V1 → V2 Migration 与 Generation 发布设计

> Stage 3 设计冻结版本（含 2026-12-18 Stage 3.1 契约闭合补充）；Migration 离线执行，源数据只读。

> **2026-12-18 方案 A 状态**：用户决定取消旧数据兼容与 V1→V2 Migration，保留当前 Stage 2 V1 运行代码。本文件仅作为历史设计归档保留，不再作为 Stage 3.1 实施或验收依据；`MIGRATION_IMPORT`、`LEGACY`、历史 WAL 转换、Migration Marker、只读 Scanner 与 Generation/CURRENT 目标均已取消。

## 1. 原则与 Generation
源 Generation 只读；目标完整生成并验证后才能切换 CURRENT；不重新撮合、不伪造历史资金事实、不改变 Legacy 语义。目标 WAL 从 Sequence=1 包含完整转换历史。V2 首次成功持久化写入后禁止无条件回滚。
布局：
~~~text
data/
  generations/v1/{snapshot,wal}
  generations/v2-<MigrationID>/{snapshot,wal,marker}
  CURRENT
~~~
启动只读取 CURRENT 指向的 Generation，不按目录名猜测。

## 2. 只读 WAL Scanner
不得用可能自动截断 torn tail 的 wal.Open 扫描源 WAL。必须只读打开原始 Frame，返回 WALSequence、Frame Timestamp、EventBatch、Frame Offset 和原始长度/诊断信息。不得 truncate/repair/append。
必须区分并报告：Header 不完整；Magic/FormatVersion/RecordType/Flags/Length 非法；Payload 不完整；CRC 错误；WALSequence 重复/倒退/缺口；Payload/Schema 解码失败；EventSequence/CommandSequence 不连续；未知事件/非法引用。任何损坏均终止 Migration，不跳过尾部。检查最大帧长度及整数/offset 溢出。

## 3. 迁移前验证
停止 Engine 写入并取得一致点。只读验证 Snapshot 格式/Schema/ConfigHash/cursor；完整扫描 WAL；从 genesis Full Replay；Snapshot+Incremental Replay；逐字段比较完整 StateStore；Snapshot cursor 必须指向真实 Batch 且不超过 WAL 尾部；计算源 Snapshot/WAL digest。任何失败终止，不修复源数据。

## 4. 三类序列映射
EventSequence、WALSequence、CommandSequence 独立处理。
- EventSequence：默认保留历史原值、顺序和引用（含 Trade.EventSequence）；初始化事件从历史最大值+1。默认每历史事件一对一，不拆分/合并/重排。若必须变更，建立逐事件 Source→Target 映射并同步所有引用，否则禁止。
- WALSequence：目标 WAL 从 1 连续分配；持久化每个 SourceWALSequence→TargetWALSequence 映射。完整包含全部转换历史 Batch 和初始化 Batch，不能只写 Snapshot 后增量。
- CommandSequence：所有成功状态变更 Batch 有序号；历史值原样保留。迁移初始化用专用 MIGRATION_IMPORT CommandType，序号=历史最大值+1；后续系统命令递增。不得复制 WALSequence。Stage 2 V1 `payloadBatch.commandSequence` 无 `omitempty` 且成功 Batch 恒有值，不允许按“缺失字段”补零或猜测。
- OrderID、TradeID、PlacementSeq 和引用保持不变；AccountID、AssetID、JournalID、ReservationID、CreditID 各自独立。

## 5. Legacy 与资金初始化
V1 历史 Order 在 V2 表示 Origin=LEGACY、AccountID=0、ReservationID=0；仅兼容层可用该零值，V2 新命令不得隐式创建 Legacy。历史 Trade 保持 Legacy，不要求 TradeSettled/Journal/Posting/Reservation；不得补造账务。Legacy/Funded 禁止跨 Origin 撮合；激活前清空活跃 Legacy。
Migration 不得凭空创造用户余额、Journal 或 Reservation。可初始化 Asset/MarketAssetBinding/System Account 配置，但必须有显式迁移命令和审计来源。用户账户及模拟入账需明确业务授权。FundsModePrepared 验证资产、系统科目账户、Market 绑定、精度和资金投影；FundsTradingActivated 还需无活跃 Legacy。默认不自动激活。

## 6. 完整 WAL、Snapshot 与验证
步骤：
1. 只读扫描源 WAL，保存 Timestamp/Offset/SourceWALSequence；
2. V1 Full Replay；
3. 转换全部历史 Batch，生成映射；
4. 追加初始化 Batch（EventSequence max+1、CommandSequence max+1）；
5. 写目标完整 WAL，目标 WALSequence 从 1 起；
6. 目标 WAL genesis Full Replay；
7. 写目标 Snapshot，cursor 指向真实目标 Batch；
8. Snapshot+Incremental Replay；
9. V2 Full Replay 与 Snapshot+Incremental 逐字段比较；
10. V1 Full Replay 与 V1 Snapshot+Incremental 比较；
11. V1/V2 Legacy 订单、成交、状态、游标、幂等语义比较；
12. 校验映射、ConfigHash、Digest 和所有游标。
SnapshotState 必须等于 Apply(TargetWAL[1..SnapshotWALSequence])；完整保存 Trading、Account、Asset、Ledger Journal/Posting、Balance 科目投影、Reservation/Entry、Idempotency、Control 和游标，不得只保存余额汇总而丢 Posting 历史。

## 7. Frame Timestamp
Frame Timestamp、DomainEvent.Timestamp、Batch.CreatedAt 是不同字段，时间单位固定为 Unix milliseconds。普通 Append 自动生成 Frame 时间，不能用于历史重写。Migration 必须通过内部显式接口传递源 Frame Timestamp；初始化 Batch 使用明确 Timestamp Policy 并写入 Manifest。

## 8. Marker
至少包含 MarkerVersion、MigrationID、Source/Target Generation、Source/Target Schema/WAL Format、源/目标 Snapshot/WAL digest、Source/Target LastWALSequence、Event/WAL 映射 digest、CommandSequence policy、ConfigHash、FrameTimestampPolicy、CompletionState、工具版本和时间。Digest 算法、字节范围、编码和排序确定性定义。

## 9. Generation 发布
~~~mermaid
sequenceDiagram
 participant M as Migration
 participant G as Target Generation
 participant V as Verifier
 participant C as CURRENT
 M->>G: write full WAL + Snapshot
 M->>G: fsync files, close, rename
 M->>G: fsync generation directory
 M->>V: Full Replay + Snapshot Replay + Legacy compare
 V-->>M: verified
 M->>G: write Marker.tmp, fsync, rename
 M->>G: fsync generation directory
 M->>C: write CURRENT.tmp, fsync, close
 M->>C: rename CURRENT.tmp to CURRENT
 M->>C: fsync data root directory
~~~
文件先写临时文件、fsync、关闭、rename，再 fsync Generation 目录。验证通过后写 Marker.tmp、fsync、rename，再 fsync Generation 目录。最后写 CURRENT.tmp、fsync、关闭、rename，再 fsync data 根目录。

## 10. UNKNOWN 与回滚
CURRENT rename 前失败：旧 CURRENT 有效。rename 成功但根目录 fsync 失败：结果 UNKNOWN，停止写入，重启读取实际 CURRENT 并验证。CURRENT 持久化指向 V2 且尚无成功写入时，可离线验证后受控回切并 fsync。V2 一旦成功持久化第一条写入，禁止无条件回滚 V1，只能向前修复或显式恢复。Rename 不等于目录项持久化；SIGKILL 不证明 OS crash/断电/硬件缓存丢失。

## 11. 失败处置
任何 Scanner、CRC、序列、Replay、映射、摘要或 Legacy 等价失败均终止，不跳过、不自动修复、不切换 CURRENT。目标不完整标记不可用。真实断电无法证明时标 UNKNOWN，不得标 PASS。

## 本轮迁移契约补充
迁移必须逐项保留 Stage 2 IdempotencyIndexKey=(ClientID,Scope,Key) 和完整 IdempotencyResult，包括 RequestHash、ExecutionStatus、OrderID、OriginalResponseSummary(ResponseSummary 结构)、MatchesSummary、WAL/Event/Command 序号、CreatedAt、ExpiresAt、RetentionPolicy、SchemaVersion；禁止只迁移 Key、重算 RequestHash 或重建原始响应。V1 Scope 仅 PLACE_LIMIT/PLACE_MARKET/CANCEL，原样保留。V2 新 Scope 不得重解释历史记录。
MIGRATION_IMPORT 是内部迁移命令，不携带 ClientID/Scope/Key/IdempotencyResult；初始化 CommandSequence=历史最大值+1。模拟入账不是迁移补账：只有后续显式授权的 SIMULATED_CREDIT 命令可产生 Credit 与 Journal，且不创建 ReservationEntry。ReservationCreated 派生 CREATED Entry 的规则必须与 Event Schema/Apply 一致。


## 12. V1 幂等、WAL 与 V2 迁移冻结

字段与兼容规则以 `STAGE3_EVENT_SCHEMA.md` 第 12 节为唯一来源。

- 逐条保留 V1 IdempotencyIndexKey(ClientID,Scope,Key) 和完整 IdempotencyResult；不得重算 RequestHash、丢弃 MatchesSummary、改写 OriginalResponseSummary、修改 ExpiresAt/RetentionPolicy。V1 三个 Scope 原样保留。V2 第一版继续 permanent，不做清理。
- MIGRATION_IMPORT 不进入在线 IdempotencyIndex，不携带 ClientID/Scope/Key；迁移身份由 MigrationID/Manifest 管理。目标 CommandSequence 从源历史最大值+1 接续。
- Stage 2 wal.Open 在确认 torn tail 后会截断文件，禁止用于只读源扫描。Migration 必须使用只读文件描述符和独立 Scanner，不执行 Truncate/Write/Sync；记录每帧 Offset、Unix-millisecond Frame Timestamp、WALSequence、原始 Header/Payload 摘要和解码 Batch。
- V1 历史订单只按 Legacy 兼容视图迁移，不补造 Account、Reservation、Journal、Posting、TradeSettled；不得用 SIMULATED_CREDIT 为历史订单补账。
- 目标 WAL 必须包含完整转换后的历史前缀；Source→Target WAL/Event 映射逐条可追踪；Snapshot Cursor 指向真实 Batch 边界。


## 13. 类型与字节编码保真

迁移转换按 `STAGE3_EVENT_SCHEMA.md` 第 10/11 节的冻结类型执行。V1 RequestHash 是 Go [32]byte，JSON 为 32 个整数数组；不得误转为 Base64/hex。Frame Timestamp 为 Unix milliseconds。AssetID、Amount、Scale、SourceOrdinal 和所有序号的宽度及规范化必须逐字段校验；无法无损表示时迁移失败，不截断、不舍入。

## 14. Stage 3.1 契约闭合补充（2026-12-18，规范性）

本节关闭 `STAGE3_1_SPEC_CLOSURE_REPORT.md` 中与 Migration 和 V2 Codec 交界处的差异，属于 Stage 3 迁移契约的一部分。

### 14.1 历史 Batch 在目标 V2 WAL 中的编码

- 目标 Generation 的 WAL 只写 `schemaVersion=2` 的 V2 记录；历史 Batch 不保留为混杂的 V1 Frame；
- 每个 V1 历史 Batch 一对一转换为 V2 EventBatch，保留 `EventSequence`、`CommandSequence`、`RequestID`、`CreatedAt`、实体 ID、事件时间、`EventType` 业务语义与源 Frame Timestamp；
- V1 Event 的 `EventMeta` 不保留在 payload 内：`EventSeq→eventSequence`、`Timestamp→timestamp`、`Market→market` 迁入 V2 Envelope，`SchemaVersion=2`、`Scope=MARKET`、`PayloadVersion=1`；事件专属字段按 V2 lowerCamelCase payload 表转换；
- 历史 Batch 的 `accountVersionChanges` 固定编码为空数组 `[]`；
- V1 订单生命周期事件转换为 V2 订单 payload，固定 `origin=LEGACY`、`accountId=0`、`reservationId=0`；`OrderRejected` 的 `reservationId` 仍为 0；
- V1 `TradeExecuted` 转换为 V2 `TradeExecuted` payload，固定 `origin=LEGACY`；不补造 Account、Reservation、Journal、Posting、Credit 或 `TradeSettled`；
- V1 的七种订单事件和三种 CommandType 原字符串保持不变；V2 新增枚举不反向改写历史语义。

### 14.2 V1 IdempotencyResult 转换

- V1 Batch 同时没有 `IdempotencyKey` 与 `IdempotencyResult`（V1 JSON 中可能是 `IdempotencyKey=""` 且 `IdempotencyResult=null`）时，目标 V2 Batch 两者同时缺省；V2 Decoder 对历史兼容命令 `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL` 结构上接受该缺省；在线 V2 命令强制存在；
- V1 同时存在时，转换为 V2 `IdempotencyResult`，固定 `resultKind=ORDER`，并按 V2 lowerCamelCase 承载全部结果字段；
- `ClientID`、`Key`、`Scope`、`RequestHash`、`ExecutionStatus`、`OrderID`、`OriginalResponseSummary`、`WALSequence`、`EventSequenceStart`、`EventSequenceEnd`、`CommandSequence`、`CreatedAt`、`ExpiresAt=null`、`RetentionPolicy=permanent` 逐字段保留语义；
- `MatchesSummary`：V1 存在匹配时逐项保留；V1 `MatchesSummary=nil` 在 V2 中编码为空数组 `[]`（V2 禁止 null）；该项规范化不改变“无匹配”语义；
- `IdempotencyResult.SchemaVersion` 保留源值 `1`，不因装入 V2 Batch 改写成 2；新产生的 V2 在线命令幂等结果写 `2`。该区别用于保留历史结果 schema 事实，V2 Decoder 按 `resultKind=ORDER` 的 V2 结构校验字段，同时接受历史结果 `schemaVersion=1` 和在线 V2 结果 `schemaVersion=2`；
- 默认一对一迁移保留历史 `WALSequence`；若后续规则允许拆分/合并并改变目标 `WALSequence`，必须同步更新 `IdempotencyResult.WALSequence` 及其 event sequence 边界引用，源值保存在 Source→Target 映射/Manifest，确保结果指向实际所在 Batch，禁止保留悬空旧序号；
- `ExpiresAt` 必须显式编码为 null，`RetentionPolicy` 必须为 `permanent`，不得重建 RequestHash 或重算结果。

### 14.3 空 `requestId` 兼容

Stage 2 V1 HTTP/Engine 实际允许 `requestId` 为空字符串。Migration 必须原样保留该值，不得为历史记录伪造非空 `requestId`。目标 V2 Batch 的 `requestId` 字段仍必须出现；`PLACE_LIMIT`、`PLACE_MARKET`、`CANCEL` 的历史迁移 Batch 可以保留空字符串。Stage 3.1 Codec 对 `MIGRATION_IMPORT` 和 7 个 V2 新增管理命令拒绝空 `requestId`；在线 V2 使用 `PLACE_LIMIT`、`PLACE_MARKET`、`CANCEL` 时由 Stage 3.2+ 命令/Apply 拒绝空 `requestId` 并强制幂等对存在。`MIGRATION_IMPORT` 在 Stage 3.1 Codec 只校验非空，与 `Manifest.MigrationID` 相等及 `MigrationID` 全局唯一性由 Stage 3.6 Migration preflight 校验。

同理，V1 允许在线下单/撤单不带 `Idempotency-Key`，因此 `PLACE_LIMIT`、`PLACE_MARKET`、`CANCEL` 的历史迁移 Batch 可以同时缺省 `idempotencyKey`/`idempotencyResult`；Stage 3.1 Codec 对 7 个 V2 新增管理命令结构性要求幂等对且 `idempotencyKey` 非空；在线 V2 使用 `PLACE_LIMIT`、`PLACE_MARKET`、`CANCEL` 时由 Stage 3.2+ 命令/Apply 强制幂等对存在且 `idempotencyKey` 非空。

### 14.4 `MIGRATION_IMPORT` 的 MigrationID 校验阶段

- 迁移初始化 Batch 使用 `commandType=MIGRATION_IMPORT`、`idempotencyKey`/`idempotencyResult` 同时缺省、`requestId` 非空；
- Stage 3.1 WAL Codec 只校验上述结构，不拥有 Manifest，不能校验 `requestId == MigrationID` 或全局唯一性；
- Stage 3.6 Migration preflight 必须读取 Manifest 并校验每个 `MIGRATION_IMPORT` Batch 的 `requestId` 精确等于 `Manifest.MigrationID`，且 `MigrationID` 全局唯一；任何不一致终止迁移，不切换 CURRENT。

### 14.5 目标 WAL 的恢复与版本边界

- 目标 Generation 的普通 WAL 读取走 V2 严格 Decoder；旧 V1 accessor 遇到 V2 记录必须返回 `ErrBatchSchemaMismatch`，不得静默跳过；
- `wal.Open` 对目标 WAL 保留确认 torn-tail 的 Stage 2 截断语义，但完整 CRC/解码/版本错误不截断；
- Migration 源扫描仍必须使用 Stage 3.6 的独立只读 Scanner，禁止调用会截断的 `wal.Open`。
