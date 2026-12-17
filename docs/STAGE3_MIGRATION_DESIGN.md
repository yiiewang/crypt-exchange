# Stage 3：v1 → v2 Migration 与 Generation 发布设计

> 状态：设计基线候选（CONDITIONAL PASS）

## 1. 原则

Migration 离线执行；源 Generation 只读；新 Generation 完整生成并验证后才能切换 CURRENT；不重新撮合、不伪造历史资金事实、不改变 Legacy 历史语义。目标 WAL 必须有从 WALSequence=1 开始的完整前缀。CURRENT 切换后首次 v2 成功写入是不可逆边界，不能无条件回滚旧版本。

## 2. Generation 布局

~~~text
data/
  generations/
    v1/
      snapshot
      wal
    v2/
      snapshot
      wal
      marker
  CURRENT
~~~

CURRENT 指向已验证 Generation。启动只读取 CURRENT 指定 Generation，不根据目录名猜测。

## 3. 输入与前置检查

- 确认源 SchemaVersion、WAL FormatVersion、Snapshot 格式；
- 使用只读 Scanner 校验完整源 WAL，不能调用会自动截断 torn tail 的 wal.Open；
- 验证 Frame CRC、WALSequence 连续、payload 解码和 Batch 序列；
- Snapshot cursor 不得超过 WAL 尾部；
- 从 WAL genesis Full Replay；
- Snapshot + Incremental Replay；
- 两种状态逐字段比较；
- 确认源状态仅 Legacy 交易语义；
- 计算源 Snapshot/WAL digest、ConfigHash；
- 停止写入并取得一致性迁移点。

源 WAL 有 torn tail、CRC 错误、序列缺口、未知事件或 Replay 失败时终止，不自动截断或跳过。

## 4. 序列映射

EventSequence、WALSequence、CommandSequence 完全独立。

### 4.1 EventSequence
默认保留全部历史 v1 EventSequence 原值、顺序和引用，包括 Trade.EventSequence。迁移初始化事件追加在历史最大 EventSequence 之后。默认历史事件一对一转换，不拆分、合并或重排。

若确需扩展事件数量，必须生成 SourceEventSequence→TargetEventSequence 逐事件映射，并同步转换所有引用字段，通过旧、新完整 Replay 证明语义等价；没有完整映射证明禁止迁移。

### 4.2 WALSequence
目标 v2 WALSequence 从 1 连续分配。每个目标 Batch 保留 SourceWALSequence→TargetWALSequence 映射，顺序不变。目标 WAL 必须包含全部历史转换 Batch 和迁移初始化 Batch，不能只写 Snapshot 之后增量。

### 4.3 CommandSequence
历史 CommandSequence 原样保留。迁移初始化属于明确 Migration 控制记录，不得伪装成用户交易命令。若 Batch 要求 CommandSequence，必须定义 Migration CommandType/保留命名空间及衔接规则，不能复制 WALSequence。

### 4.4 实体 ID
历史 OrderID、TradeID、PlacementSeq 和引用保持不变。新增 AccountID、AssetID、JournalID、ReservationID、CreditID 使用独立 ID 空间，不复用其他 ID。

## 5. Legacy 转换

v1 历史 Order 在 v2 内部表示为 Origin=LEGACY、AccountID=0、ReservationID=0。这是兼容层规则，不允许 v2 新命令隐式创建 Legacy Order。

v1 历史 Trade 保持 Legacy，不要求 TradeSettled、Journal、Posting、Reservation。不得为历史 Legacy Trade 补造账务记录。禁止 Legacy/Funded 跨 Origin 撮合。激活 Funded Trading 前清空活跃 Legacy 订单。

## 6. Schema 与 Scope

v1 Decoder 固定历史 Market 非空规则。v2 每事件显式 Scope：GLOBAL 要求 Market 为空；MARKET 要求 Market 非空且存在。不得从零值推断。历史 v1 事件统一映射为 MARKET Scope；迁移初始化 Account/Asset/Funds 控制事件使用 GLOBAL Scope。

## 7. 资金初始化

Migration 不得凭空创造用户余额、Journal 或 Reservation。先将历史交易转换为 v2 Legacy；初始化 Asset 和 MarketAssetBinding；按明确业务授权创建账户；仅通过独立可审计模拟入账产生资金。FundsModeEnabled=true 前验证资产、账户、科目配置、Market 绑定、精度和余额投影；FundsTradingEnabled=true 前还须验证无活跃 Legacy 订单及资金域完整。Migration 不自动激活交易。

## 8. Snapshot 与 WAL 生成

目标 WAL 完整包含转换后的历史 Batch（WALSequence 从 1 开始）及迁移初始化 Batch。Snapshot.LastAppliedWALSequence 必须指向目标 WAL 中真实存在的 Batch，Snapshot 状态等于目标 WAL 从 genesis Replay 至该游标的状态。

流程：
1. 只读扫描源 WAL；
2. 构建 v1 Full Replay 参考状态；
3. 转换历史 Batch；
4. 追加迁移初始化事件；
5. 写出目标完整 WAL；
6. 对目标 WAL Full Replay；
7. 写目标 Snapshot；
8. 从 Snapshot cursor 增量 Replay；
9. 比较目标两种恢复状态；
10. 与源 v1 Legacy 业务状态做语义等价比较。

Snapshot 不能替代目标完整 WAL 历史前缀。

## 9. Frame Timestamp

WAL Frame timestamp 由 Append 层生成，可能不同于 DomainEvent.Timestamp。Migration 必须保留每条源 Frame timestamp。重新编码时显式传递原始 timestamp，不得用迁移当前时间覆盖。无法保留则视为协议变化，必须写入 Manifest 并证明不参与领域语义；默认不允许静默改变。

## 10. Manifest / Marker

至少包含 MigrationID、Source/Target Generation、Source/Target Schema、源/目标 Snapshot/WAL digest、Source/Target LastWALSequence、EventSequence Mapping Digest、WALSequence Mapping Digest、ConfigHash、FrameTimestampPolicy、CompletionState、工具版本。摘要算法、编码和字段版本固定。

## 11. Generation 发布

~~~mermaid
sequenceDiagram
    participant M as Migration
    participant G as v2 Generation
    participant V as Verifier
    participant C as CURRENT
    M->>G: Write WAL and Snapshot
    M->>G: fsync files and directory
    M->>V: Full Replay + Snapshot Replay
    V-->>M: Verified
    M->>G: Write Marker + fsync
    M->>C: Write CURRENT.tmp + fsync
    M->>C: rename CURRENT.tmp to CURRENT
    M->>C: fsync data root directory
~~~

步骤：创建全新目录；写临时 WAL/Snapshot；fsync 文件并关闭；rename 正式文件名；fsync Generation 目录；完整验证；写 Marker 临时文件、fsync、rename；再次 fsync Generation 目录；写 CURRENT.tmp、fsync、关闭；rename CURRENT.tmp 为 CURRENT；fsync data 根目录。

## 12. UNKNOWN 与回滚

- CURRENT rename 前失败：旧 CURRENT 仍有效；目标 Generation 不得被启动选中。
- CURRENT rename 成功但根目录 fsync 失败：结果 UNKNOWN。停止写入，重启读取实际 CURRENT 并验证，不能宣称新旧选择已可靠持久化。
- CURRENT 已持久化指向 v2、但 v2 尚未接受写入：可在离线验证后受控回切，重新 fsync 根目录并记录审计。
- v2 一旦接受第一条成功持久化写入：禁止无条件回滚 v1，避免丢失新交易/资金事实；只能向前修复或执行显式恢复。

Rename 成功不等于目录项可靠持久化。SIGKILL 不证明真实断电或硬件缓存丢失。

## 13. 验证矩阵

| 验证 | 要求 |
|---|---|
| v1 Full Replay | 从 WAL genesis 重建 |
| v1 Snapshot + Incremental | 与 Full Replay 逐字段一致 |
| v2 Full Replay | 从目标 WAL genesis 重建 |
| v2 Snapshot + Incremental | 与 v2 Full Replay 逐字段一致 |
| Legacy Semantic Compare | v1/v2 订单、成交、状态、游标和幂等语义等价 |
| Sequence Mapping | Event/WAL/Command 各自规则成立 |
| Digest / ConfigHash | 与 Manifest 一致 |
| Generation Publish | 持久化边界故障注入 |

不得只调用 ValidateInvariants；必须有独立参考状态和完整字段比较。

## 14. 失败处置与源码核对

失败不得修改源 Generation 或切换 CURRENT。目标 Generation 不完整时标记不可用。任何摘要、Replay、序列映射或 Legacy 等价失败均终止，不自动修复、不跳过事件、不重新撮合。

实施前核对只读 Scanner、Snapshot DTO、Frame timestamp 读写接口、CURRENT 原子切换和目录 fsync 平台语义。不支持的持久化保证标记 UNKNOWN。
