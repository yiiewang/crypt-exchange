# STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md — Stage 3.6 实施规格（Recovery / Integration）

> 文档类型：Stage 3.6 设计与实施规格（`MAINTAINER REVIEW (NOT INDEPENDENT)`）。
> 现行口径：**单一 schema、无版本概念、无旧数据兼容、无数据迁移**。
> 状态说明：规格已确认用于实施；截至 2026-12-22 已完成 `wal`/`ledger` 基础切片、Apply 游标/幂等接线、3.4 兼容分支移除与 matching Planner 幂等元数据（未提交、未验收），管理命令 Planner、engine/HTTP 切换与 Recovery 未完成；本文不构成 Commit、Push、合并或部署授权。
> 权威性：字段、类型、枚举、严格 Codec 以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` 为唯一规范来源；架构与恢复语义以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` 与 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` 为准。

## 1. 结论摘要

1. Stage 3.6 把已实现的 `ledger`、`matching`、`wal` 单 schema 接入在线 Engine 与 HTTP 适配层，移除 Stage 3.1 旧在线 Append/旧 Codec 过渡例外。
2. Engine commit 固定为：在 Engine 单写者命令处理循环内完成幂等 Lookup → Planner 生成 Batch → `ledger.ApplyBatch` 生成 Candidate → `wal.AppendExpected(expected,batch)` 写 WAL/fsync → 核对返回序号 → 原子发布同一 Candidate；幂等 Lookup、冲突判断、规划、Apply、Append 与发布处于同一串行化边界；任一步失败按 fail-stop 处理，不发布不同 Candidate。
3. 引入持久化 `IdempotencyIndex`（ClientID/Scope/Key + RequestHash + 完整结果）与游标；Index 属于 `StateStore` 与 Candidate 的一部分，随同一 Candidate 原子发布生效；相同身份/Hash 直接返回原结果且不写 WAL，Hash 冲突拒绝；永久保留，无清理路径，容量上限与耗尽准入拒绝见 §4.2。
4. 新增完整资金状态 Snapshot 与启动恢复：WAL 全前缀连续性、Snapshot 记录边界与游标一致性均强制校验；Snapshot + 增量 WAL Replay 与 WAL Full Replay 逐字段一致；非法 Batch、序列缺口、损坏 Snapshot 阻止启动，不跳过、不自动修复；旧 WAL/旧 Snapshot 不兼容且不迁移、不静默覆盖（§6.4）。
5. 旧 `domain.StateStore`/旧在线 Codec/旧 `Append` 路径退场；不做旧数据迁移、不读取旧 Snapshot/旧 WAL；HTTP 既有下单/撤单/查簿接口保持外部行为。
6. 完成 FZ-01～FZ-11 最终验收证据与本规格验收记录；真实断电/硬件缓存丢失保持 UNKNOWN，SIGKILL 仅证明进程崩溃。
7. 本阶段实施、验收、Commit、Push、合并与部署均需另行明确授权。

## 2. 权威来源与裁定原则

| 优先级 | 来源 | 用途 |
|---|---|---|
| 1 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` | 字段、类型、枚举、零值、严格 Codec 的唯一规范来源 |
| 2 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` | 单写者、Candidate→WAL→发布、Replay、Snapshot 语义 |
| 3 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` | 测试口径、FZ 验收矩阵与故障分类 |
| 4 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md` | 状态记录与治理决策 |

裁定原则：

- Apply 必须是确定性纯函数，不访问 WAL、文件、HTTP、时钟或随机数；
- Engine 是唯一写者，Planner 只读状态生成 Batch；
- 不得在 WAL 成功后运行可能失败的 Apply；不得用过期 expected 消除锁内竞争；
- Replay 不调用 Planner/MatchPlan、不重新撮合、不重新分配业务 ID；
- 不得把范围外/未执行子项标为 PASS。

## 3. 范围边界

### 3.1 允许范围（实施需另行授权）

- `ledger` 扩展：
  - `Cursors`（WAL/Event/Command 游标与 ID 分配）；
  - `IdempotencyIndex` 状态、Apply 校验、幂等结果持久化；
  - 全量 `StateStore` Snapshot DTO/encode/decode 与不变性校验；
  - ApplyBatch 游标连续性、幂等身份/结果、Snapshot 可恢复字段闭合；
- Engine 集成：
  - 以 `*ledger.StateStore` 替换 `*domain.StateStore` 为在线状态；
  - 以 `matching.Planner` 与 Stage 3 命令规划器生成全部命令 Batch；
  - `wal.AppendExpected` / `NextSequence` / `ReadAllRecords` 接入 commit 路径；
  - fail-stop 状态、并发单写者、查询只读快照；
- Snapshot/Recovery：
  - 新 Snapshot 文件格式（完整 ledger 状态 + WAL 游标），原子保存/加载；
  - 启动时 Snapshot + 增量 Replay 或 WAL Full Replay；
  - 损坏/非法/游标超尾/重放失败阻止启动；
- HTTP/Server 适配：
  - `main.go`/`server.go` 改为新 Engine/ledger 状态与新市场精度配置；
  - 保持既有下单、撤单、查簿 HTTP 行为与响应结构；
- 最终验证：
  - FZ-01～FZ-11 逐项证据；
  - Race、子进程 SIGKILL、确定性同步并发、固定种子随机模型测试；
  - 旧在线路径/过渡例外移除。

### 3.2 明确不在 Stage 3.6 范围

- 不实现旧 WAL/旧 Snapshot/旧 domain 数据迁移或历史格式兼容；**Stage 3.5 → Stage 3.6 旧运行数据无法自动恢复**，这是明确架构取舍（ADR-022）：不隐式转换、不静默删除或覆盖旧文件（§6.4）；
- 不恢复真实断电/硬件缓存丢失语义（保持 UNKNOWN）；
- 不新增外部交易业务功能、不做真实资金接入；
- 不修改 `README.md`、`CHANGELOG.md`（除非单独授权）；
- 不 Commit、Push、合并、部署。

## 4. 状态与游标

### 4.1 Cursors

```go
type Cursors struct {
    LastAppliedWALSequence     uint64
    LastAppliedEventSequence   uint64
    LastAppliedCommandSequence uint64
    NextOrderID                uint64
    NextTradeID                uint64
    NextReservationID          uint64
    NextJournalID              uint64
    NextCreditID               uint64
}
```

嵌入 `StateStore.Cursors`（或等价字段，Snapshot 逐字段保存）。

约束：

- 空状态初始化：LastApplied* = 0，Next*ID = 1；
- 每成功 Batch：
  - `batch.WALSequence == expected == current.LastAppliedWALSequence+1`；
  - `batch.CommandSequence == current.LastAppliedCommandSequence+1`；
  - 首事件 `EventSequence == current.LastAppliedEventSequence+1`，批内连续；
  - 更新 LastAppliedWALSequence/EventSequence/CommandSequence 到 Batch 末尾；
- Planner 只读 Cursors 分配事件序号与业务 ID，不修改状态；Engine 将 Cursors 值与命令元数据传入 Planner；
- Apply 结束时验证所用 ID 与 Cursors/State 不冲突并按下表推进游标；Replay 只消费 Batch 中已有 ID 与游标，不调用分配器：

| CommandType / 结果 | 消耗 ID（从当前 Next*ID 起连续分配） | 游标推进 |
|---|---|---|
| `PLACE_LIMIT` 成功 | `OrderID=NextOrderID`；`ReservationID=NextReservationID`；Funding `JournalID=NextJournalID`；每笔成交 `TradeID=NextTradeID+i`；每笔成交的 `TradeSettled` Quote/Base Journal 依次消耗 `NextJournalID` | 各类别按实际消耗数量推进，`Next*ID = 本次最大已用 ID + 1` |
| `PLACE_MARKET` 成功 | 同 `PLACE_LIMIT` 成功 | 同 `PLACE_LIMIT` 成功 |
| `PLACE_MARKET` 为 `OrderRejected`（仅流动性不足） | 仅 `OrderID=NextOrderID`；不得分配 Reservation/Trade/Journal ID，`ReservationID=0` | 仅 `NextOrderID+1`，其余不变 |
| `PLACE_LIMIT` 失败 | 不得产生 `OrderRejected`（与 Stage 3.5 一致）；整批命令级拒绝，不写 WAL、不分配/消耗任何 ID | Next*ID 均不变 |
| `CANCEL` 成功 | 撤单释放 `JournalID=NextJournalID`；不分配新的 Order/Trade/Reservation ID；幂等结果中的 `OrderID` 必须沿用被撤订单的既有 `OrderID` | 仅 `NextJournalID+1` |
| `SIMULATED_CREDIT` 成功 | `CreditID=NextCreditID`；`JournalID=NextJournalID`；`SourceID=CreditID`、`SourceOrdinal=1` | `NextCreditID+1`、`NextJournalID+1` |
| 其余管理命令（CREATE_ACCOUNT/CHANGE_ACCOUNT_STATUS/CREATE_ASSET/CHANGE_ASSET_STATUS/PREPARE_FUNDS_MODE/ACTIVATE_FUNDS_TRADING） | 不消耗上述 ID（账户/资产 ID 由命令提供，控制版本来自 `Control.ControlVersion`） | Next*ID 均不变 |

- PlacementSeq 规则：
  - `LastPlacementSeq` 仅在该 Batch 出现 `OrderOpened` 事件时递增 1（同一 Batch 最多一次），`OrderOpened.placementSeq == current.LastPlacementSeq + 1`；无 `OrderOpened` 的 Batch 不改变 `LastPlacementSeq`；
  - Planner 只读当前 `LastPlacementSeq` 赋值；Apply 校验并推进；Replay 只校验不重算；
- ID 分配与推进规则：
  - 同一 Batch 内每个类别使用的 ID 必须从当前 `Next*ID` 起严格连续、无重复、无跳号；Apply 校验通过后按实际消耗数量推进；
  - 静态不变量（Genesis、Apply 后、Snapshot 加载与 Replay 均校验）：`NextOrderID == max(Orders.OrderID)+1`、`NextTradeID == max(Trades.TradeID)+1`、`NextReservationID == max(Reservations.ReservationID)+1`、`NextJournalID == max(Journals.JournalID)+1`、`NextCreditID == max(Credits.CreditID)+1`（集合为空时对应 Next*ID 必须为 1）；
  - `Next*ID` 递增溢出（超过 `math.MaxUint64`）、跳号或与已存在实体冲突一律拒绝 Batch；该拒绝为确定性错误，不得写 WAL 或发布；
  - 游标推进由 `ApplyBatch` 完成并纳入 Candidate；Replay 校验同一 Batch 的 ID 消耗与推进结果完全一致；
- 启动恢复完成后以及每批提交前必须满足 `State.Cursors.LastAppliedWALSequence == WAL.LastWALSequence()`；运行期不满足即 fail-stop；
- Engine 运行期间 `expected` 必须同时等于 `State.Cursors.LastAppliedWALSequence + 1` 与 WAL 下一可写序号；两者不一致时启动失败或 fail-stop；
- WAL 只能由 Engine 单写者经 `AppendExpected` 写入，任何其他组件不得绕过 Engine 直接写 WAL；
- Snapshot 边界不变量：`SnapshotWALSequence == Snapshot.Cursors.LastAppliedWALSequence` 且 `SnapshotWALSequence >= 1`；不保存 `SnapshotWALSequence == 0` 的 Genesis Snapshot（空状态调用 SaveSnapshot 返回确定性错误；空 WAL 启动直接走无 Snapshot 的 Genesis 路径）；`SnapshotWALSequence > 0` 时必须对应 WAL 中一条真实记录，且 `1..SnapshotWALSequence` 全部存在并连续；Snapshot 之后增量 Replay 首条记录必须严格等于 `WALSequence == SnapshotWALSequence + 1`；
- Snapshot 保存并恢复 Cursors 与 LastPlacementSeq。

### 4.2 IdempotencyIndex

```go
type IdempotencyKey struct {
    ClientID string
    Scope    wal.CommandType
    Key      string
}

type IdempotencyRecord struct {
    RequestHash [32]byte
    Result      wal.IdempotencyResult
}

StateStore.IdempotencyIndex map[IdempotencyKey]IdempotencyRecord
```

约束：

- Key = `(ClientID, Scope, Key)`；`Scope == CommandType == idempotencyResult.Scope`；
- 执行位置：Lookup 必须在 Engine 单写者命令处理上下文中执行，与冲突判断、Planner、Candidate Apply、WAL Append、发布构成同一串行化命令处理过程；不得在 HTTP 层或命令入队前预检；相同 Key 并发提交必须被串行化，后一个命令必须观察到前一个命令已发布的持久化结果，禁止两个请求同时未命中后重复写 WAL；
- 归属：Index 是 `StateStore` 字段，幂等结果由 `ApplyBatch` 写入 Candidate 并随同一 Candidate 原子发布生效；禁止在 WAL 成功后或发布后再单独更新 Index；
- Key/Result 字段不变量（Apply、Snapshot 与 Replay 均校验）：
  - `IdempotencyRecord.RequestHash == Result.RequestHash`；
  - `key.ClientID == Result.ClientID`、`key.Scope == Result.Scope == Batch.CommandType`、`key.Key == Result.Key == *Batch.IdempotencyKey`；
  - `Result.ExpiresAt == null`、`Result.RetentionPolicy == permanent`；
- `RequestHash` 规范化编码（SHA-256，不得依赖 Go map 迭代顺序或 JSON 序列化顺序）：
  - 输入字节串为 `ASCII("CX3REQHASH1")` 后依次拼接通用字段与业务字段编码；
  - 通用字段顺序固定：`commandType`、`clientId`、`idempotencyKey`、`requestId`、`scope`（等于 commandType）；
  - 编码原语：字符串/枚举 = uint32 大端字节长度 + 原始字节（不做大小写/空白/Unicode 规范化）；整数（u8/u32/u64/i64）= 8 字节大端（u8/u32 零扩展，i64 使用二进制补码）；bool = 1 字节 `0x00`/`0x01`；`[32]byte` = 原始 32 字节；可选字段 = 1 字节 presence（`0x00`/`0x01`）+ 存在时的值编码；列表 = uint32 大端元素数 + 逐元素编码；
  - 业务字段顺序（按 CommandType）：
    - `PLACE_LIMIT`：`market`、`accountId`、`side`、`price`、`quantity`、`clientOrderId`；
    - `PLACE_MARKET`：`market`、`accountId`、`side`、`quantity`、`clientOrderId`；
    - `CANCEL`：`market`、`accountId`、`orderId`；
    - `CREATE_ACCOUNT`：`accountId`、`accountType`；
    - `CHANGE_ACCOUNT_STATUS`：`accountId`、`expectedStatus`、`newStatus`、`reason`、`actor`；
    - `CREATE_ASSET`：`assetId`、`scale`；
    - `CHANGE_ASSET_STATUS`：`assetId`、`expectedStatus`、`newStatus`、`reason`；
    - `SIMULATED_CREDIT`：`accountId`、`assetId`、`amount`；
    - `PREPARE_FUNDS_MODE`：`reason`、`actor`；
    - `ACTIVATE_FUNDS_TRADING`：`reason`、`actor`；
  - 固定测试向量（实施测试必须与以下摘要一致，独立实现复算）：
    - 见 §4.3 RequestHash 测试向量；
- 相同 Key 且相同 Hash：Engine 直接返回持久化原结果，不规划、不写 WAL、不改变状态；
- 相同 Key 不同 Hash：拒绝（幂等冲突），不写 WAL；
- 成功 Batch 后写入 Index；`OrderRejected` 也持久化原结果；
- `OriginalResponseSummary` 确定性映射：
  - `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL` 成功：`{httpStatus:200, outcome:"OK", message:""}`；
  - `OrderRejected`：`{httpStatus:400, outcome:"REJECTED", message:<OrderRejectedReason>}`（当前仅 `INSUFFICIENT_LIQUIDITY`）；
  - 管理命令与 `SIMULATED_CREDIT` 成功：`{httpStatus:200, outcome:"OK", message:""}`；
  - 命令级前置拒绝不持久化幂等记录，不产生 `OriginalResponseSummary`；
- 命令级前置拒绝不写 WAL、不持久化 Index；
- 永久保留：`expiresAt == null`、`retentionPolicy == permanent`，Lookup/Replay/Snapshot 不做过期过滤或清理；
- 资源边界（不增加清理/淘汰机制）：
  - 字段上限与 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` 对齐，并由严格 Codec 与 Apply 同步校验：`clientId` 非空且 1..64 字节、`key`/`idempotencyKey` 非空且 1..128 字节、`requestId` 非空且 1..128 字节，均仅允许 ASCII 可见字符 `0x21..0x7E`（不含空格、控制字符和非 ASCII 字节）；`Scope` 必须为合法 `CommandType`；非法值在写 WAL 前拒绝且不进入 Index；
  - 配置上限：`MaxIdempotencyEntries` 属于 Genesis 配置的一部分，非运行时可修改；达到上限后携带新 Key 的命令在写 WAL 前以确定性 `ErrResourceLimit` 准入拒绝（不写 WAL、不改变状态、不触发 fail-stop）；已存在 Key 的重放仍返回原结果或按 Hash 冲突拒绝；
  - Snapshot 大小上限固定为 64 MiB payload（见 §6.1）；超过上限时 `SaveSnapshot` 失败并保留旧 Snapshot；加载超限/非法长度/越界拒绝启动；
  - 内存或磁盘资源耗尽不得自动过期、淘汰或截断 Index，只能通过准入拒绝、Snapshot 保存失败或启动失败显式暴露；
- Apply 校验 Batch 内 `IdempotencyResult`：
  - 字段/枚举/ResultKind Union 与 CommandType 映射；
  - `WALSequence`/`CommandSequence`/`EventSequenceStart`/`EventSequenceEnd` 与 Batch 一致；
  - ORDER 结果匹配 OrderID/MatchesSummary；管理结果匹配 ManagementResult；
  - 新 Key 不重复；若 Batch 中带已有 Key（仅 Replay/重放验证路径不允许重复提交），必须与已有 Index 完全一致或拒绝；
- Snapshot 全量包含 Index 与 `MaxIdempotencyEntries`，Full Replay 与 Snapshot+Incremental 逐项比较。

### 4.3 RequestHash 测试向量

| 向量 | CommandType | 输入字段 | 期望 SHA-256（hex） |
|---|---|---|---|
| V1 | `PLACE_LIMIT` | `clientId="client-1"`, `idempotencyKey="key-1"`, `requestId="req-1"`, `market="BTCUSDT"`, `accountId=1`, `side="BID"`, `price=100000`, `quantity=100`, `clientOrderId="c1"` | `7ed03e04005a3d80dda99d616a0205c0fa8a0a5a9cb64e81cd2b3d5b37c47662` |
| V2 | `CANCEL` | `clientId="client-2"`, `idempotencyKey="key-2"`, `requestId="req-2"`, `market="BTCUSDT"`, `accountId=1`, `orderId=7` | `5ea8c30654aba102cdbefcb088009dd1469f5fa06a8efef9483c874a3d144395` |

## 5. Engine 集成规范

### 5.1 状态与命令规划

- Engine 在线状态为 `*ledger.StateStore`；查询返回不可变快照，不暴露可写 map 引用；
- 命令规划：
  - 订单/撤单：`matching.PlanLimit` / `PlanMarket` / `PlanCancel`；
  - 管理/模拟入账/资金模式：确定性 Planner 生成对应 GLOBAL Batch（管理事件、Credit+Journal、FundsMode）；
  - 幂等元数据契约：Engine 在单写者循环内完成 Lookup 后，基于客户端命令计算 `CommandMeta{ClientID, IdempotencyKey, Scope, RequestID, RequestHash, AccountID}` 并只读传入 Planner；Planner 只负责把该元数据写入 `EventBatch` 与 `IdempotencyResult` 的对应字段，不得自行伪造 Key（删除现有 `plan-%d`）、不得填充零 Hash、不得硬编码 `OriginalResponseSummary`；`matching.PlaceInput`/`CancelInput` 必须扩展接收上述元数据（或由 Engine 在 Planner 外统一构建并校验 Batch 幂等元数据）；
  - 订单命令输入契约（HTTP 与 Engine 共用）：`PLACE_LIMIT`/`PLACE_MARKET` 的 `PlaceOrderArgs` 必须包含非零 `AccountID`（`uint64 >= 1`）与非空 `ClientOrderID`；`CANCEL` 的 `CancelOrderArgs` 必须包含非零 `AccountID`（`uint64 >= 1`），Apply 必须校验 `order.AccountID == input.AccountID`，不得把 `AccountID == 0` 作为通配；`accountId` 与 `clientOrderId` 均进入对应的 RequestHash 规范化编码（见 §4.2），不得由服务端猜测或忽略；`clientOrderId` 约束为非空 1..64 字节 ASCII 可见字符 `0x21..0x7E`；
  - HTTP 元数据传递约定：`POST /order` body 必须包含 `accountId`（JSON 整数 Token，`uint64 >= 1`）与 `clientOrderId`；`DELETE /order/:id` 必须携带 `X-Account-ID` 请求头（十进制 `uint64 >= 1`）；两者均必须提供非空 `Idempotency-Key`、`X-Client-ID`、`X-Request-ID`（或 body 对应字段用于 POST）；缺失、格式错误或非法值在入队前返回确定性 `400`，不写 WAL、不持久化幂等记录；
  - 幂等结果与响应不变量（Apply 逐项断言）：`Result.OriginalResponseSummary` 按上述映射精确匹配；订单成功 `Result.OrderID` 与 `OrderAccepted`/`OrderOpened` 的 OrderID 相等、`MatchesSummary` 与 Batch 内 `TradeExecuted` 序列逐项相等（makerOrderId/price/size）；`CANCEL` 的 `Result.OrderID` 等于被撤订单 OrderID、`MatchesSummary == []`；`OrderRejected` 的 `Result.OrderID` 等于 `OrderRejected.OrderID`、`MatchesSummary == []`；管理/模拟入账 `Result.ManagementResult` 与对应事件 payload 字段逐项一致；`CreatedAt` 来自命令时点输入并随 Replay 原样保留；
  - 每个命令强制非空 `requestId`、`clientId`、`idempotencyKey`、IdempotencyResult、Scope=CommandType、ResultKind 匹配；
- Engine 命令与 Reply 扩展：
  - 内部命令类型覆盖 10 种 CommandType（现有下单/撤单/查簿之外新增管理/模拟入账/资金模式命令参数与处理分支）；管理类命令通过 Engine 内部 API 调用，不新增对外 HTTP 路由；
  - `Reply` 必须返回 `WALSequence`、`CommandSequence`、`EventSequenceStart/End`、`OrderID`（适用时）、`ManagementResult`（适用时）、`IdempotentReplay` 与原始 `OriginalResponseSummary`；幂等重放返回持久化原结果并标记 `IdempotentReplay=true`，不写 WAL；
  - 查询命令（查簿）不分配 ID、不写 WAL、不消耗游标；
- MarketBinding 配置权威性（唯一来源）：
  - MarketBinding 属于不可变 Genesis 配置，Engine 启动配置注入的 Markets 是唯一权威来源；WAL 中不得存在运行时创建、修改或删除 Markets 的事件；
  - MarketBinding 字段：`Market`、`BaseAssetID`、`QuoteAssetID`、`PriceScale`、`QtyScale`、`TickSize`、`LotSize`；四类数值均为 `int64 > 0`（与 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` §10 对齐），`BaseAssetID != QuoteAssetID`，AssetID 符合规范字符集；
  - 配置哈希（精确字节编码，独立实现必须复算一致）：
    - `binding.ConfigHash`：`SHA-256( u64be(len(Market)) || Market || u64be(len(BaseAssetID)) || BaseAssetID || u64be(len(QuoteAssetID)) || QuoteAssetID || u64be(PriceScale) || u64be(QtyScale) || u64be(TickSize) || u64be(LotSize) )`；字符串长度前缀固定为 **8 字节大端 uint64**（与现有 `ledger.MarketBinding.ConfigHash()` 一致），数值按 64 位无符号大端编码（正数原值），字段顺序固定；
    - `MarketsConfigHash`：`SHA-256( ASCII("CX3MARKETS1") || u32be(市场数) || concat(按 Market 名称字节升序排列的每个 binding.ConfigHash 32 字节) )`；市场数量固定 4 字节大端 uint32，单市场向量见 §5.4；
    - 该 `MarketsConfigHash` 即 `StateStore.Control.ConfigHash`、`FundsModePrepared/FundsTradingActivated` payload 的 `configHash` 与 Snapshot 保存的配置摘要；Apply/不变量校验三者必须相等，不得接受任意 `configHash`；
  - Genesis 控制状态：`NewGenesisState` 初始化 `ControlVersion=0`、`FundsModeEnabled=false`、`FundsTradingEnabled=false`、`Control.ConfigHash=MarketsConfigHash`（取代 Stage 3.2 的 `[32]byte{}` 初始值；Stage 3.2 存量测试夹具在 Stage 3.6 实施时同步更新）；此后每次 `ControlVersion` 递增时 `Control.ConfigHash` 保持不变且必须等于 `MarketsConfigHash`；
  - Snapshot 保存 Markets 完整副本、整体配置摘要（`Control.ConfigHash`）与 `MaxIdempotencyEntries`，仅用于恢复校验与历史订单解释，不构成第二配置源；
  - 启动时逐字段比较启动配置与 Snapshot 中的 Markets/ConfigHash/MaxIdempotencyEntries：集合、字段、精度、TickSize、LotSize 任一不一致即拒绝启动，不择一采用、不自动修正；
  - 历史订单、Trade 与资金计算一律按 Genesis MarketBinding 解释，禁止按新的 TickSize/LotSize 重新解释历史数据；
- Genesis 初始化与不变量拆分：
  - 定义 Genesis 初始化入口（如 `ledger.NewGenesisState(markets, maxIdempotencyEntries)`）：构造 Accounts/Assets 为空、Cursors 全 0/Next*ID=1、Markets=启动配置、每个市场各有一个空 Orderbook 的状态；该状态在首个 WAL Batch 之前即通过不变量校验；
  - `MarketBinding` 结构校验（名称、AssetID 格式、Base!=Quote、数值范围）与运行时资产校验拆开：Genesis/StateStore 基础不变量只校验结构、市场与空 Orderbook 一一对应；Base/Quote Asset 必须存在且 ACTIVE、账户状态校验仍在订单/Reservation/模拟入账 Apply 时执行，并额外校验 Markets 中资产在存在后不得删除/停用用于新交易；
  - Full Replay 时先以 `NewGenesisState` 注入与启动配置一致的 Genesis Markets，再按序 Replay WAL[1..]；WAL 中出现市场配置变更事件一律拒绝启动；
- 全部 10 种 CommandType 均由单 schema Batch 表达；不再接受旧 domain Batch；
- 移除 3.4 兼容分支：删除 `ledger.ApplyBatch` 中 `isLegacyReservationBatch`/`applyReservationBatch` 两事件 Reservation 兼容路径；所有 `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL` Batch 必须满足 Funded Order、Reservation 与 Settlement Group 规则，Replay 遇到两事件旧载体一律拒绝，相应旧测试更新为拒绝用例。

### 5.2 Commit 协议

Engine 是唯一写者；每个写命令在**同一个单写者命令处理串行化边界内**完成幂等 Lookup、冲突判断、规划、Candidate Apply、WAL Append 与状态发布，不得把 Lookup 或任何校验放到入队之前或队列之外。

提交前置条件（启动时校验，运行期每批提交前断言，不满足即 fail-stop，不进入 Planner）：

- `current.Cursors.LastAppliedWALSequence == WAL.LastWALSequence()`；
- `expected = current.Cursors.LastAppliedWALSequence + 1` 与 WAL 下一可写序号一致；
- 在线状态与 WAL 只允许由 Engine 单写者修改；任何组件不得绕过 Engine 直接写 WAL 或修改 `ledger.StateStore`。

每次写命令：

1. 在单写者处理上下文中对当前 published StateStore 执行幂等 Lookup；命中返回原持久化结果，Hash 不一致返回幂等冲突拒绝，均不再规划、不写 WAL、不改变状态；
2. 读取当前 published StateStore 与 `expected`，确认上述前置条件成立；
3. Planner 只读生成 `wal.EventBatch`（含幂等结果元数据）；Planner 不得修改当前 StateStore 或任何共享引用；
4. `candidate, err := ledger.ApplyBatch(current, batch, expected)`；失败则返回错误，不写 WAL、不发布；
5. 确认 Candidate 已包含本批完整幂等结果：成功 Batch 的 `IdempotencyIndex` 在 Candidate 内一次性写入，重复 Key/Hash 冲突由 Apply 拒绝，不得留到发布后单独更新；
6. `seq, err := wal.AppendExpected(expected, batch)`；WAL 锁内验证 `expected == last+1` 后写入并 fsync；
7. 若 err 为序号竞争/写入失败/fsync 不确定，Engine fail-stop，不发布 Candidate；
8. 核对返回 `seq == expected`；不一致 fail-stop；
9. 原子发布同一 Candidate（发布后不可失败、不再 Apply、不再修改任何字段；这是状态与 Index 生效的唯一时点）；
10. 后续写命令遇到 fail-stop/closed 返回确定性错误。

约束：

- Apply 必须先于 WAL；非法 Batch 不得进入 WAL；
- 并发竞争同一 expected 只有一个成功，失败者不发布；
- 并发提交相同幂等 Key 时，后一个命令必须观察到前一个命令已发布的持久化结果，整个系统只产生 1 条 WAL 与 1 次 Apply；
- WAL 成功、发布前崩溃由启动 Replay 补齐；
- Append 返回值与 Candidate expected 不同不得发布；
- **Candidate 所有权与不可变性**：Apply 返回的 Candidate 之后成为 published StateStore；Planner、WAL Encoder、查询/响应构造方及其他组件只能读取，不得修改 Candidate 内部任何字段、map/slice 或嵌套指针引用；`ApplyBatch` 必须基于深拷贝/写时复制构造新状态，不得原地修改 `current`；`Clone` 必须深拷贝 `Cursors`、`IdempotencyIndex` 及其 `IdempotencyRecord`/`IdempotencyResult` 内嵌套指针（`MatchesSummary *[]MatchSummary`、`ManagementResult *ManagementResult` 等），不得共享可写引用；查询返回独立不可变快照（深拷贝或等价只读视图），禁止暴露可写 map/slice 引用；`AddMarket` 等原地修改入口仅允许在 Genesis 初始化阶段调用，发布后禁止调用；WAL 成功后不得再运行任何可能修改 Candidate 的操作；
- `wal.Append(domain.EventBatch)`/旧 Codec 过渡例外在 Stage 3.6 移除或隔离，不得再被在线路径、启动路径调用；不得新增调用方；旧 `wal.Open`/`scanFile` 截断逻辑不得用于严格路径（见 §6.3、§8）。

### 5.3 HTTP / Server 适配

- `main.go` 与 `server.go` 改为通过 Stage 3 Engine 下单、撤单、查簿；
- 请求解析必须使用当前 Engine 实例的 MarketBinding 精度/Tick/Lot，禁止全局默认配置、float64、非法精度与溢出；
- 外部兼容边界：既有路由（下单/撤单/查簿）与成功/错误响应结构保持兼容；但按 ADR-008 所有命令强制非空 `requestId`、`clientId`、`idempotencyKey`，且下单/撤单必须按 §5.1 提供 `accountId`（POST body `accountId` / DELETE `X-Account-ID`）与下单的 `clientOrderId`；HTTP/body/header 缺省或非法时在入队前返回确定性 `400`（不写 WAL、不持久化幂等记录），旧客户端必须补齐 `X-Client-ID`/`X-Request-ID`/`Idempotency-Key` 或对应 body 字段及 `accountId`/`clientOrderId`；该变化属于规格强制项，不属于需兼容的旧行为；
- 幂等重放返回原结果；命令级前置拒绝不写 WAL；HTTP 层不得执行幂等预检或去重，所有下单/撤单/管理命令入队后由单写者循环内 Lookup；HTTP 响应丢失后客户端携带同 Key/Hash 重试必须返回原持久化结果且不新增 WAL；
- 撤单只允许活动 Limit Order；账务错误明确映射，不泄露内部状态；
- Engine Close 与 HTTP cancel/已入队命令满足确定性并发语义。

### 5.4 配置哈希测试向量

| 向量 | 输入 | 期望值（hex） |
|---|---|---|
| binding `BTCUSDT` | `Market="BTCUSDT"`, `BaseAssetID="BTC"`, `QuoteAssetID="USDT"`, `PriceScale=1`, `QtyScale=1`, `TickSize=1`, `LotSize=1` | `binding.ConfigHash = 988eb860606e4992cbb970c7f77607629f152ceaeb0f47baf0d86898ec749759` |
| 单市场配置 | 仅上述 `BTCUSDT` binding | `MarketsConfigHash = 699d3832b04089cc5d876933649ec287e7b646a41e1ba99b7eb1aa591e68e319` |

## 6. Snapshot 与 Recovery

### 6.1 Snapshot 内容

Snapshot 保存完整 `ledger.StateStore`，至少包括：

- Accounts、Assets；
- Balances、SystemBalances；
- Journals、JournalSources、Credits；
- Reservations、ReservationEntries、ReservationEntrySources；
- Markets（完整不可变 Genesis 副本，含每个 binding 的 `ConfigHash` 与整体配置摘要/`Control.ConfigHash`）；`MaxIdempotencyEntries`；Orders、Trades（含 TradeSettlement）、Orderbooks、LastPlacementSeq；
- IdempotencyIndex；
- Control、Cursors；
- `SnapshotWALSequence`（= 保存时 LastAppliedWALSequence，且必须等于 Snapshot.Cursors.LastAppliedWALSequence，且 `>= 1`）。

**Snapshot 文件格式（Stage 3.6 新格式，与旧 `CXSN` 不兼容）**

固定 16 字节头部（全部整数大端）：

| Offset | Size | 字段 | 约束 |
|---|---|---|---|
| 0 | 4 | magic | ASCII `"CXS3"` |
| 4 | 1 | formatVersion | `uint8 = 1` |
| 5 | 1 | recordType | `uint8 = 1`（snapshot） |
| 6 | 2 | flags | `uint16 = 0`（非零拒绝） |
| 8 | 4 | payloadLength | `uint32`，`1 <= payloadLength <= 64 MiB`（`1<<26`） |
| 12 | 4 | crc32 | IEEE CRC32，覆盖 `header[0..12)` 与 payload |

文件总长度必须严格等于 `16 + payloadLength`，多余尾字节或截断拒绝。payload 为单一 schema 的严格 JSON 顶层对象（确定性键排序；禁止未知字段、重复 key、缺省/类型错误、非法枚举与越界值；严格 Token 级解码，不得使用通用 `json.Unmarshal`；顶层只允许一个 JSON 值，读取后必须到达 EOF，禁止尾随 token/空白外字符）；不得包含 `schemaVersion`。顶层固定字段（全部必填）：`snapshotWalSequence`、`genesis`、`state`。

**payload DTO 精确字段表**：

- 通用编码：枚举使用 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` 的字符串值；整数为严格 JSON 整数（u64 非负、int64 有符号、禁止小数/指数/字符串）；`[32]uint8` 为 `uint8` 数组；集合为空时必须为 `[]`，不得为 `null`/缺省。
- `genesis`：`{markets: [MarketDTO], marketsConfigHash: [32]uint8, maxIdempotencyEntries: uint64>=1}`；`markets` 按 `market` 字节升序且非空；`markets` 即 `StateStore.Markets` 唯一持久化位置，`state` 中不再重复 `markets`。
- `MarketDTO`：`{market, baseAssetId, quoteAssetId, priceScale, qtyScale, tickSize, lotSize, configHash: [32]uint8}`；`configHash` 必须等于按 §5.1 复算的 `binding.ConfigHash`。
- `state` 固定字段（全部必填）：
  - `accounts`（按 `accountId` 升序）：`{accountId, type, status, sequence, createdEventSequence}`；
  - `assets`（按 `assetId` 字节升序）：`{assetId, scale, status, createdEventSequence}`；
  - `balances`（按 `(accountId, assetId)` 升序）：`{accountId, assetId, available, reserved}`；
  - `systemBalances`（按 `(accountId, assetId, ledgerAccountCode)` 升序）：`{accountId, assetId, ledgerAccountCode, debitTotal, creditTotal}`；
  - `journals`（按 `journalId` 升序）：`{journalId, sourceType, sourceId, sourceOrdinal, assetId, reservationId, postings: [PostingDTO], eventSequence, commandSequence}`；`PostingDTO = {accountId, ledgerAccountCode, assetId, direction, amount}`，`postings` 非空且保留事件内原顺序；
  - `journalSources`（按 `(sourceType, sourceId, sourceOrdinal)` 升序）：`{sourceType, sourceId, sourceOrdinal, journalId}`；
  - `credits`（按 `creditId` 升序）：`{creditId, accountId, assetId, amount, journalId, sourceType, sourceId, sourceOrdinal, requestId, eventSequence}`；
  - `reservations`（按 `reservationId` 升序）：`{reservationId, accountId, orderId, assetId, initialAmount, remainingAmount, consumedAmount, releasedAmount, version, status}`；
  - `reservationEntries`（按 `(reservationId, eventSequence)` 升序）：`{reservationId, eventSequence, commandSequence, sourceType, sourceId, sourceOrdinal, mutationType, reason, amount, remainingBefore, remainingAfter, journalId}`；
  - `reservationEntrySources`（按 `(reservationId, sourceType, sourceId, sourceOrdinal)` 升序）：`{reservationId, sourceType, sourceId, sourceOrdinal, entryEventSequence}`；
  - `orders`（按 `orderId` 升序）：`{orderId, clientOrderId, market, accountId, reservationId, side, orderType, price, originalSize, remainingSize, filledSize, canceledSize, status, version, placementSeq, lastTradeId, lastEventSeq}`；
  - `trades`（按 `tradeId` 升序）：`{tradeId, market, takerOrderId, makerOrderId, price, quantity, takerSide, makerSide, eventSequence, commandSequence, takerRemainingBefore, takerRemainingAfter, makerRemainingBefore, makerRemainingAfter, settlement}`；`settlement` 必填对象 `{tradeId, settlementGroupId, buyerAccountId, sellerAccountId, buyerReservationId, sellerReservationId, baseAssetId, quoteAssetId, baseAmount, quoteAmount, buyerConsumedQuote, buyerReleasedQuote, sellerConsumedBase, sellerBaseReleased, quoteJournalId, baseJournalId}`（Stage 3.6 所有成交均必须有完整 Settlement）；
  - `orderbooks`（按 `market` 字节升序）：`{market, bids: [PriceLevelDTO], asks: [PriceLevelDTO]}`；`PriceLevelDTO = {price, totalVolume, orderIds: [uint64]}`；`bids` 价格降序、`asks` 价格升序，同档 `orderIds` 按 FIFO 顺序；
  - `lastPlacementSeq`：`uint64`；
  - `idempotencyIndex`（按 `(clientId, scope, key)` 字节升序）：元素为 `{clientId, scope, key, requestHash: [32]uint8, result: IdempotencyResult}`；`result` 字段、存在性与缺省规则严格等同 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` §7 的 `idempotencyResult`（含 `expiresAt` 恒为 `null`、分支字段按 `resultKind` 仅适用字段出现）；
  - `control`：`{controlVersion, fundsModeEnabled, fundsTradingEnabled, configHash: [32]uint8}`；
  - `cursors`：`{lastAppliedWALSequence, lastAppliedEventSequence, lastAppliedCommandSequence, nextOrderId, nextTradeId, nextReservationId, nextJournalId, nextCreditId}`。
- 恢复静态校验（除 `validateInvariants` 外必须全部通过）：
  - `snapshotWalSequence == cursors.lastAppliedWALSequence >= 1`；
  - 必须存在 WAL 记录 `S = snapshotWalSequence`，且 `batch.WALSequence == S`、`batch.CommandSequence == cursors.lastAppliedCommandSequence`、`batch.Events[len-1].Data.EventSequence == cursors.lastAppliedEventSequence`；
  - §4.1 的全部静态 Cursor 不变量（如 `nextOrderId == max(orders.orderId)+1`，空集合为 1）；
  - `genesis.markets/marketsConfigHash` 与启动配置一致且各 `MarketDTO.configHash` 复算一致；`control.configHash == genesis.marketsConfigHash`；`maxIdempotencyEntries` 与启动配置一致；
  - `state.accounts/assets/...` 各集合的排序、唯一键、引用关系、金额/余额/Reservation/Settlement 不变量按 `ledger.validateInvariants` 与 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` 校验。
- `Snapshot + Incremental Replay` 与 `WAL Full Replay` 的逐字段一致性比较在正式启动路径中**不是**运行时必做步骤（恢复只加载 Snapshot 并增量 Replay）；它是 Stage 3.6 的强制测试/验收断言（测试与可选验证模式比较两者完整 StateStore 与 Cursors/Control/Config 深相等）。

格式要求：

- 单一 schema；确定性排序（ID/Key 排序输出），编码与解码严格校验 shape/字段/enum/金额/引用；
- 解码后必须通过 `validateInvariants`、Cursors/Orderbook/Reservation/Ledger/Idempotency 校验；
- Snapshot 边界与游标必须满足 §4.1 的全部不变量（`snapshotWalSequence >= 1`）；Markets/ConfigHash/MaxIdempotencyEntries 必须与启动配置一致，否则拒绝加载；
- `SnapshotWALSequence == 0` 的快照无效并拒绝加载；空状态调用 SaveSnapshot 返回确定性错误，不生成文件；
- 不兼容旧 `engine` Snapshot 格式（`"CXSN"` v1）；无迁移、无 fallback 读取旧格式。

### 6.2 原子保存

- Snapshot 与写命令并发安全：序列化保存时使用一致的只读不可变状态（published Candidate 或深拷贝）；捕获的 `SnapshotWALSequence` 必须与该 published Candidate 的 `Cursors.LastAppliedWALSequence` 同一时点取得；
- 流程：创建临时文件 → 写入 → fsync 文件 → close → rename 覆盖 Snapshot 路径 → fsync 目录；
- 临时文件失败/写入失败/close 失败/rename 前失败必须清理临时文件，不破坏旧 Snapshot 与在线状态；
- rename 后目录 fsync 失败状态标记 UNKNOWN/按规格报告，不误报成功；
- **Snapshot 生命周期锁与线性化顺序**：Stage 3.6 以 `lifecycleMu sync.Mutex` + 原子 `closing atomic.Bool` 取代现有 `snapshotMu` 语义（`snapshotMu` 移除或仅作为 `lifecycleMu` 内部别名，不再单独获取）；SaveSnapshot 与 Close 遵循以下状态机：
  - 锁层级（固定，禁止反转）：`lifecycleMu` 为内层锁；持有 `lifecycleMu` 期间不得获取 Engine 命令队列、WAL 锁、`mu` 或其他可能阻塞 Close 的锁，只读取已发布不可变状态原子指针并执行文件写入；`closing` 使用原子变量读取，不依赖 `mu`；
  - `SaveSnapshot` 流程：先 `if closing.Load() { return ErrEngineClosed }`；获取 `lifecycleMu`；获取后**再次检查** `if closing.Load() { unlock; return ErrEngineClosed }`（覆盖在锁上等待期间 Close 已开始的情形）；读取 published StateStore 原子指针作为线性化点，要求 `Cursors.LastAppliedWALSequence >= 1` 否则返回确定性错误且不创建文件；完成临时文件写入/fsync/close/rename/目录 fsync/失败清理；释放 `lifecycleMu`；
  - `Close` 流程：在 `closeOnce`/`mu` 下先 `closing.Store(true)`（使新命令与新 SaveSnapshot 入口确定性拒绝），停止接收新命令并等待单写者循环退出（已入队命令按既定关闭语义处理）；随后才获取 `lifecycleMu`：若此时有 SaveSnapshot 正在持锁执行则等待其完整结束（含临时文件清理或 rename），已排队等待 `lifecycleMu` 的 SaveSnapshot 获锁后因复查 `closing=true` 立即返回 `ErrEngineClosed` 且不写文件；获取并释放 `lifecycleMu` 后关闭 WAL/Engine；Close 完成后不得再开始新的保存；
  - 无死锁/无饥饿保证：单写者循环不等待 `lifecycleMu`；SaveSnapshot 不等待单写者循环；Cleanup 仅由持锁的 SaveSnapshot 或启动失败路径负责；关闭开始后不再有新的 SaveSnapshot 进入队列，最多等待一个正在执行的保存；
  - 多 SaveSnapshot 并发按取得 `lifecycleMu` 顺序线性化、依次完成，后完成的 Snapshot 必须对应更晚或相同的 published 状态，禁止旧状态覆盖新状态；禁止捕获或输出发布中的中间状态；
  - **旧语义取代声明**：Stage 2.3.6-C 测试 `engine/snapshot_stage236c_c9_test.go` 中「Close must not wait for SaveSnapshot」断言与 Stage 3.6 生命周期语义冲突，Stage 3.6 实施时必须以「Close 等待进行中的 Snapshot」及「等待中的 SaveSnapshot 在 Close 后返回 closed」语义重写该测试，不得保留旧断言；
  - 保存失败不清除已发布 Candidate，不影响在线提交；
- 失败 Snapshot 不影响已提交交易/后续写命令。

### 6.3 启动恢复

**严格 WAL 打开状态机（唯一强制入口 `wal.OpenStrict(path)`）**

旧 `wal.Open` 的旧 `scanFile`/截断路径在 Stage 3.6 移除或隔离，不得存在「改 `wal.Open` 或提供 `OpenStrict`」的二选一；在线与启动路径**只能**调用 `wal.OpenStrict(path)`。状态机固定如下，任一步失败都返回错误并保持数据和文件字节完全不变：

1. **目录只读预检（在任何 `os.MkdirAll` 新建数据文件、`O_CREATE`、lock 文件创建、写入或截断之前）**：
   - 若数据目录不存在或存在但完全为空：判定为全新数据目录，允许后续初始化；
   - 若数据目录存在条目：仅允许精确的 `walPath`、`<walPath>.snapshot`、`<walPath>.lock` 三个条目；出现其他任何条目（旧数据、未知文件、临时文件等）返回 `ErrUnexpectedDataDirEntry` 拒绝启动，不创建/删除任何文件；
   - 对存在的 WAL/Snapshot 只读识别格式并在拒绝路径上返回专用错误：旧 Snapshot magic `"CXSN"`（v1）→ `ErrLegacySnapshotFormat`；Snapshot magic 非 `CXS3` → `ErrUnsupportedSnapshotFormat`；WAL 帧头为 `CXWL` v1 但 payload 严格单 schema 解码失败或为旧 `domain` schema/事件类型 → `ErrLegacyWALFormat`；WAL magic/version/recordType 不符 → `ErrUnsupportedWALFormat`；CRC/帧结构/严格解码损坏 → `ErrCorruptWAL`。错误分类必须可区分并可验收；
2. **加锁与同句柄严格扫描（杜绝只读扫描与写入打开之间的 TOCTOU）**：
   - 既有新格式数据：用 `O_RDWR`（不带 `O_CREATE`/`O_TRUNC`/`O_APPEND`）打开既有 WAL 文件，在**同一 fd** 上取得排他锁（`flock(LOCK_EX)`），校验路径 inode 与打开时一致；在**同一 fd、同一把排他锁**上从 offset 0 执行严格单 schema 全量扫描：严格帧头（magic `CXWL`、version=1、recordType=1、flags=0）、CRC、payload 严格解码、WAL 序列从 1 起全前缀连续（`1..N`）；扫描失败关闭 fd 返回错误，**不得截断、不得写入**；
   - 全新数据目录：以 `O_CREATE|O_EXCL|O_RDWR` 创建 WAL 文件并在同一 fd 加排他锁；空文件为合法 `0` 条记录；
   - 严格校验通过后保持在**同一 fd 与同一排他锁**上 seek 到文件尾切换为追加/fsync 模式，不得关闭后重开；启动完成前不得写入任何 WAL 记录；
   - 严格校验/恢复期间若存在 Snapshot，也在持有该排他锁时以只读方式严格校验（见下文步骤 2）；校验失败关闭并返回错误，不产生新文件、不修改原文件；
3. **残尾策略（与 Schema 同步）**：Stage 3.6 严格路径中任何不完整尾帧、损坏帧、CRC 错误、序号缺口/重复/乱序均为启动失败，**禁止截断**；`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` §12.3 的历史「可截断不完整尾帧」规则已不在 Stage 3.6 适用（同步修订为严格启动失败）；失败后原文件哈希与字节保持不变；
4. **旧数据拒绝发生在任何副作用之前**：目录预检、旧格式识别、排他锁获取与严格扫描全部失败时，不创建 `.lock`/WAL/Snapshot/临时文件，不删除、不截断、不重命名、不覆盖任何旧文件；原目录条目列表与文件字节必须与启动前完全一致（测试断言目录列表与 SHA-256 哈希不变）；运维须显式备份到全新目录后才能启动 Stage 3.6。

**恢复步骤**

1. 按上述状态机打开并严格扫描 WAL；非空 WAL 必须 `1..N` 完整连续，空 WAL 合法；
2. 若 Snapshot 存在：
   - 加载并严格校验 Snapshot（`CXS3` 格式、长度/CRC、严格 payload 解码与 DTO 字段表、不变量、Markets/MarketsConfigHash/MaxIdempotencyEntries 与启动配置一致、Cursor 静态不变量；见 §6.1）；旧 `CXSN` 或未知格式直接拒绝；
   - 验证 `SnapshotWALSequence == Snapshot.Cursors.LastAppliedWALSequence` 且 `SnapshotWALSequence >= 1`（`0` 拒绝）；
   - 验证 Snapshot 游标命中真实 WAL 记录边界：`SnapshotWALSequence <= WAL 尾部序号`；必须存在 `WALSequence == SnapshotWALSequence` 的记录，且 `1..SnapshotWALSequence` 前缀全部连续有效；并且该记录满足 `batch.CommandSequence == cursors.lastAppliedCommandSequence` 与 `batch.Events[len-1].Data.EventSequence == cursors.lastAppliedEventSequence`；仅有「未超过尾部」不足以保证一致，前缀缺口（例如 Snapshot=100 且 WAL 缺少 99）必须拒绝启动；
   - 设置 State=SnapshotState、`expected = SnapshotWALSequence+1`；增量 Replay 只接受 `WALSequence == expected` 的记录并逐条递增，首条必须严格为 `SnapshotWALSequence + 1`，禁止跳过或重复应用 `<= SnapshotWALSequence` 的记录；
3. 若无 Snapshot：
   - 使用 `ledger.NewGenesisState` 构造 Genesis 状态（注入与启动配置一致的 Markets、空 Orderbooks、Cursors 全 0、Next*ID=1、`MaxIdempotencyEntries`、`Control.ConfigHash=MarketsConfigHash`），按序 Replay WAL[1..]，要求从序列 1 起连续；空 WAL 则直接以 Genesis 状态启动；无 Snapshot 与有 Snapshot 两条路径严格互斥；
4. Replay 不调用 Planner/MatchPlan，不重新撮合，不重新分配 ID，不修改历史 Batch；
5. 任意非法 Batch、未知事件、序列缺口/重复、Snapshot 边界/前缀不匹配、账务不平衡、Settlement Group 不闭合、幂等 Index 冲突、Markets 配置不一致、非 Funded/旧 Reservation 兼容载体、Apply 返回错误均启动失败，不跳过、不自动修复、不回退忽略 Snapshot；
6. 恢复完成后 `State.Cursors.LastAppliedWALSequence == WAL lastSeq`；运行期保持该等式，背离即 fail-stop；
7. Snapshot+Incremental 与 WAL Full Replay 的逐字段比较属于强制测试/验收断言（可在测试或验证模式执行，比较完整 StateStore、Cursors、Control、Markets 深相等）；正式启动路径只加载 Snapshot 并增量 Replay，不执行全量 Replay 比较。

### 6.4 旧数据处理、安全边界与新架构能力

**旧数据处理决策（ADR-022）**

- 不实现 Stage 3.5 到 Stage 3.6 的数据迁移；
- 不保证 Stage 3.6 能恢复 Stage 3.5 产生的旧格式 WAL 和 Snapshot；
- 不为旧格式提供兼容读取、转换或 fallback 逻辑；
- Stage 3.6 新架构使用全新的数据目录初始化。

**安全边界**

- 启动时识别不兼容的旧格式数据（旧 Snapshot magic `"CXSN"`、魔法/版本不符、旧 WAL 记录类型/payload schema、无法严格解码的记录或帧、未知目录条目）；错误类型按 §6.3 区分并返回明确错误；
- 目录级只读预检必须发生在**任何文件创建/`O_CREATE`/lock 文件创建/写入/截断之前**：仅存在精确的白名单条目 `walPath`、`<walPath>.snapshot`、`<walPath>.lock`；出现其他任何条目即拒绝，绝不把含旧数据的目录当作空目录初始化；
- 发现旧格式或不兼容数据时返回明确错误并拒绝启动，不得继续使用或部分加载；
- 不得自动删除、截断、重命名、覆盖或重建旧 WAL 与 Snapshot；启动失败后原目录条目列表与文件字节保持不变（测试断言目录列表与 SHA-256 哈希不变）；历史「可截断不完整尾帧」规则在 Stage 3.6 启动路径不适用；
- 全新数据目录初始化才允许创建 WAL/锁文件与后续 Snapshot；运维需显式备份并更换到全新数据目录后，才可启动 Stage 3.6。

**新架构必须完整验证的能力（不因放弃旧数据迁移而降低）**

- 新格式 WAL 的持久化与 Replay；
- 新格式 Snapshot 的持久化与恢复；
- Snapshot + Incremental Replay 与 WAL Full Replay 的状态一致性（逐字段比较）；
- 账户、资产、Journal、Posting、Reservation、订单和成交状态的一致性；
- 幂等信息的持久化与恢复；
- 以上能力均为 Stage 3.6 验收必选项；旧数据不迁移不影响对新架构自身持久化与崩溃恢复能力的完整验收。

## 7. Harness 与最终验证

### 7.1 基线命令

```bash
go test ./...
go test -count=1 ./...
go test -race ./...
go test -race -count=1 ./...
go vet ./...
git diff --check
```

### 7.2 专项测试

- WAL/Candidate/发布：
  - Apply 失败不写 WAL、不发布；
  - expected 过期时 `AppendExpected` 锁内拒绝；
  - 并发同 expected 仅一个成功；
  - 状态游标与 WAL 尾部不一致时启动失败/运行期 fail-stop；无绕过 Engine 的导出写 WAL 路径；
  - 严格 WAL 启动扫描为非破坏性：目录只读预检先于任何文件/lock/`O_CREATE`；旧格式/损坏/残尾在写入或截断前按错误分类拒绝，原文件哈希与目录条目不变；旧 `scanFile`/`decodePayload`/旧 `Append` 不再可达；既有新格式 WAL 在加锁同一 fd 上完成扫描并保持同一锁切换写入（无 TOCTOU，并发打开测试）；不完整尾帧拒绝且不被截断；
  - Candidate 所有权：Planner、WAL Encoder、查询方操作后 Candidate 序列化摘要与字段不变；`ApplyBatch` 不修改输入状态；`Clone` 对 Cursors/IdempotencyIndex 及嵌套指针深拷贝；查询快照不可反向修改已发布状态；发布后 `AddMarket` 不可用；
  - Append 返回错误/序号不一致 fail-stop；
  - WAL 成功发布前 SIGKILL 后重启包含该 Batch；
  - Replay 非法 Batch/缺口阻止启动；3.4 两事件旧 Reservation 载体被拒绝；
  - HTTP 响应丢失后同 Key/Hash 返回原结果；HTTP 缺失 `accountId`/`clientOrderId`/`X-Account-ID` 或幂等元数据返回 400；
  - Cursor/ID 推进：订单成功/拒绝（仅 `PLACE_MARKET` 可 `OrderRejected`）、撤单沿用既有 OrderID、模拟入账 `SourceID=CreditID`、PlacementSeq 逐项校验 ID 连续分配与 Next*ID 推进；静态 Next*ID == max+1 不变量；跳号/重复/溢出拒绝；Replay 校验推进一致；
  - Engine 管理命令（10 种 CommandType）通过内部 API 提交并返回 ManagementResult；幂等重放返回原结果并标记 `IdempotentReplay`；
- Idempotency：
  - 同步屏障下两个并发同 Key 请求：仅 1 条 WAL、1 次 Apply，后到者观察到先到者持久化结果并返回同一原结果；
  - 同 Key/Hash 重放返回原结果不写 WAL；不同 Hash 冲突；
  - OrderRejected 持久化；命令级拒绝不持久化；`OriginalResponseSummary`、`OrderID`、`MatchesSummary`、`ManagementResult` 与事件/payload 逐项匹配；
  - 永久保留、`expiresAt=null`、无过期清理；Snapshot/Replay 全量保留；
  - 字段上限/字符集（clientId 1..64、idempotencyKey/key/requestId 1..128、clientOrderId 1..64，均非空 ASCII 0x21..0x7E）/Scope 拒绝；RequestHash 规范化确定性与 §4.3 两个测试向量逐字节一致；IdempotencyRecord/Result 字段一致性不变量；
  - 达到 `MaxIdempotencyEntries` 时新 Key 准入拒绝不写 WAL，已有 Key 重放仍成功；Snapshot 超限保存失败保留旧 Snapshot；
- Snapshot：
  - `CXS3` 头部/长度/CRC/严格 payload DTO encode/decode 逐字段 round-trip、排序确定、末尾多字节/未知字段/重复 key/非法状态/游标超尾拒绝；旧 `CXSN` 确定性拒绝；`Snapshot+Incremental` 与 Full Replay 启动后深相等测试断言；
  - payload 逐字段 DTO 校验（§6.1 全部集合/字段/排序/空数组/缺省规则）；静态 Cursor 不变量（Next*ID == max+1）、`snapshotWalSequence` 对应 WAL 记录 S 的 CommandSequence/末尾 EventSequence 与 Cursors 一致；`maxIdempotencyEntries`/MarketsConfigHash/Control.ConfigHash 一致性；
  - `SnapshotWALSequence == 0` 保存被拒绝/加载被拒绝；Snapshot 游标不在 WAL 记录边界、WAL 前缀缺口（如 1..98,100,101 + Snapshot@100）、Snapshot 游标 > WAL 尾部、增量首条 != SnapshotWALSequence+1、Snapshot 游标与 Cursors 字段不一致均拒绝启动；
  - 生命周期锁与线性化：SaveSnapshot/Close/写命令并发、Close 先/后取得锁、Close 等待进行中 Snapshot（取代旧 `snapshot_stage236c_c9_test.go` 的「Close must not wait」断言）、等待中的 SaveSnapshot 获锁后复查 closing 返回 closed 不写文件、多次 SaveSnapshot 按序完成且旧状态不覆盖新状态、失败清理临时文件且不留部分文件；
  - 临时写入/fsync/close/rename/目录 fsync 故障注入、多 Snapshot 串行；
  - Snapshot+Incremental 与 Full Replay 逐字段比较；
  - Markets/MarketsConfigHash/MaxIdempotencyEntries 与启动配置不一致拒绝启动；WAL 中市场变更事件拒绝；历史订单不按新 TickSize/LotSize 重解；Genesis 空状态（无 Assets）通过不变量并可在后续事件创建资产；`Control.ConfigHash` 与 FundsMode payload `configHash` 一致校验；§5.4 配置哈希向量逐字节一致；
- 旧数据与首次启动：
  - 旧格式 WAL/Snapshot 启动失败且原文件哈希不变，不自动删除/覆盖/截断；无迁移路径；
  - 含旧格式或无法识别内容的非空数据目录不得按空目录 Genesis 初始化；
  - 全新数据目录下必须完整验证：新格式 WAL 持久化与 Replay、新格式 Snapshot 持久化与恢复、Snapshot+Incremental 与 Full Replay 一致性、账户/资产/Journal/Posting/Reservation/订单/成交状态一致性、幂等持久化与恢复；
- 并发与子进程：
  - 确定性同步覆盖多 Submit、查询写入、Snapshot 并发、HTTP cancel/已入队、WAL Close；
  - 子进程确定性边界 SIGKILL 后比较 Full Replay 与 Snapshot+Incremental；
  - 固定种子随机序列 + 独立 Trading/Ledger/Reservation/Idempotency Reference，输出最小复现；
- 故障分类：明确记录注入点是否真实 syscall/接口边界；模拟错误不冒充 OS 故障；真实断电保持 UNKNOWN。

### 7.3 FZ 验收矩阵目标

每个 FZ 编号在实施时必须映射到可执行测试用例与验收证据，禁止只在文档中写 PASS。下表的测试名称为目标命名（实施时按生产文件对应 `*_test.go` 落位；未实施前不创建）；验收证据必须记录：FZ 编号、测试函数名、执行命令、输出摘要、Commit、故障边界类型（真实 syscall/接口注入/子进程 SIGKILL）。

| FZ | 目标测试用例 | 故障边界/注入点 | 验收证据要求 | Stage 3.6 目标 |
|---|---|---|---|---|
| FZ-01 单一 schema 严格 Codec | `TestStage36FZ01StrictSchemaCodecRoundTrip`、`TestStage36FZ01OldOnlinePathUnreachable`、`TestStage36FZ01IdentifierLimitsRejected` | 严格 Codec 拒绝路径（含 ClientID/Key/requestId 长度/字符集）；旧在线 Append/旧 Codec 可达性检查 | 19 类 payload/Batch/Envelope round-trip 与拒绝用例输出；字段上限拒绝输出；旧路径无调用方的检查结果 | PASS：旧在线 Append/旧 Codec 已移除或不再可达 |
| FZ-02 幂等永久保留 | `TestStage36FZ02IdempotencyRetentionPermanent`、`TestStage36FZ02IdempotencySurvivesSnapshotReplayRestart` | 永久保留断言；Snapshot/Replay/重启路径 | Index 全量一致、无过期过滤/清理路径、重启后重放结果证据 | PASS：Lookup 不过滤过期；无清理路径 |
| FZ-03 Command/Scope | `TestStage36FZ03CommandScopeMatrix`、`TestStage36FZ03RejectUnknownCommandScope`、`TestStage36FZ03RequestHashVectors` | 严格 Codec + Apply 枚举/映射校验；§4.3 固定向量 | 10 种命令与 Scope/ResultKind 映射矩阵、未知值拒绝、RequestHash 向量摘要输出 | PASS：非空 requestId/clientId/idempotencyKey 与成对幂等元数据 |
| FZ-04 Result Union | `TestStage36FZ04ResultUnionValidation`、`TestStage36FZ04ResultSequenceHashMatch` | Apply 字段/Union/序号/Hash 校验 | ORDER/ManagementResult 唯一匹配、非适用字段缺省、ID/金额/Hash/序号校验输出 | PASS |
| FZ-05 Envelope Scope | `TestStage36FZ05EnvelopeScopeIsolation`、`TestStage36FZ05IdempotencyScopeIndependent` | 严格 Codec + Apply Scope 校验；Envelope Scope 与幂等 Scope 独立校验 | GLOBAL/MARKET 合法与非法组合拒绝用例；Envelope Scope 与 Idempotency Scope 不可互相推断/复用的正反例输出 | PASS：GLOBAL market 为空、MARKET 非空；两类 Scope 完全隔离 |
| FZ-06 模拟入账 | `TestStage36FZ06SimulatedCreditNoReservation`、`TestStage36FZ06RejectForgedReservationEntry` | Apply 资金/Reservation 校验 | Credit+Journal 闭合、ReservationID=0、无 Reservation/Entry、伪造 Entry 拒绝输出 | PASS |
| FZ-07 Funding CREATED | `TestStage36FZ07FundingCreatedUniqueAndBalanced`、`TestStage36FZ07RejectDuplicateMissingMisboundFunding` | Apply Reservation/Journal 校验 | 唯一 CREATED、字段完整、Funding Journal 双向闭合、重复/缺失/错绑拒绝输出 | PASS |
| FZ-08 零值 | `TestStage36FZ08ZeroValuePreservation`、`TestStage36FZ08RejectZeroPostingEntryMutation` | 严格 Codec 零值存在性 + Apply 拒绝 | BuyerReleasedQuote=0 显式保留且无零 Entry；零 Posting/Entry/Mutation 拒绝输出 | PASS |
| FZ-09 Funded Order | `TestStage36FZ09FundedOrderFieldsFrozen`、`TestStage36FZ09RejectedOrderNoFundingFacts` | Apply 订单/Settlement 校验 | 订单事件冻结字段与 Funded REJECTED 无资金事实的证据 | PASS |
| FZ-10 AppendExpected | `TestStage36FZ10AppendExpectedConcurrentSingleWinner`、`TestStage36FZ10FailedAppendNoPublish`、`TestStage36FZ10PublishSameCandidate` | 并发同 expected；Append/fsync 失败注入；序号不一致 | 仅一成功、失败不发布、成功发布同一 Candidate、fail-stop 与重启恢复输出 | PASS |
| FZ-11 来源唯一键 | `TestStage36FZ11SourceTypeUniqueness`、`TestStage36FZ11EntrySourceIncludesReservationID` | Apply 来源唯一键校验 | Journal/ReservationEntry SourceType 分离、Entry 来源键含 ReservationID 的正反例输出 | PASS |

矩阵仅在实施并真实执行对应断言后标记 PASS；任何未覆盖项必须如实保留 `NOT COVERED`/`UNKNOWN`。每项在 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md` 或验收记录中逐项登记测试名、命令输出与证据标签，不得以 `go test ./...` 整体通过替代逐项映射。

## 8. 文件清单（实施时）

| 文件 | 3.6 允许动作 |
|---|---|
| `ledger/idempotency.go`、`ledger/cursor.go` | Cursors、IdempotencyIndex、RequestHash 规范化编码与固定向量、Apply 校验与游标推进 |
| `ledger/market.go` | Genesis 初始化（`NewGenesisState`）、MarketBinding 结构/资产校验拆分、`MarketsConfigHash` 与 `Control.ConfigHash` 校验 |
| `ledger/snapshot.go` | `CXS3` Snapshot DTO/严格 encode/decode/校验 |
| `ledger/apply.go`、`ledger/state.go`、`ledger/order.go` | 游标/幂等/Snapshot 字段接入与不变量；移除 3.4 两事件 Reservation 兼容分支；Clone 深拷贝嵌套指针 |
| `matching/planner.go` | 扩展管理/模拟入账/资金模式命令规划；接收 Engine 传入的幂等元数据与 Cursor/ID，删除 `plan-%d`/零 Hash/固定响应摘要 |
| `engine/engine.go`、`execution.go`、`persistence.go`、`snapshot.go` | 迁移到 `ledger`/`matching`/单 schema `wal`；AppendExpected；管理命令/Reply；`lifecycleMu`；新 Snapshot/Recovery；严格非破坏 WAL 启动扫描 |
| `wal/wal.go`、`wal/codec.go`、`wal/schema.go` | 保留单 schema API；严格非破坏打开与字段长度/字符集校验；移除/隔离旧 `Append(domain.EventBatch)`/旧 Codec/旧 Open 截断路径 |
| `main.go`、`server.go` | 新 Engine/实例 MarketBinding 精度配置适配；缺失幂等元数据返回 400；保持既有路由与成功/错误响应结构 |
| 对应 `*_test.go`、`engine/*_test.go`、`matching/*_test.go`、`ledger/*_test.go`、`wal/*_test.go` | FZ 矩阵、Snapshot、Recovery、Race、SIGKILL、模型测试；重写 `snapshot_stage236c_c9_test.go` 中被取代的 Close 语义断言 |

## 9. 风险与控制

| 风险 | 控制 |
|---|---|
| WAL 成功后 Apply 失败或发布错 Candidate | 先 Apply Candidate，再 AppendExpected，再核对序号并原子发布同一 Candidate；异常 fail-stop |
| 并发写导致序号竞争 | 单写者 + WAL 锁内 expected 验证；竞争失败不发布 |
| 幂等命中在队列外导致重复执行 | Lookup 限定在单写者命令循环内，与冲突判断/规划/Apply/Append/发布同一串行化边界 |
| 幂等重放重复写 WAL | 提交前 Lookup；同 Key/Hash 返回原结果，Hash 冲突拒绝 |
| Candidate 被 Planner/Encoder/查询方修改 | Candidate 深拷贝/写时复制构造、发布后只读、查询返回只读快照 |
| 状态游标与 WAL 尾部背离 | 启动校验与每批提交前断言，不一致 fail-stop；禁止绕过 Engine 写 WAL |
| 永久 IdempotencyIndex 资源耗尽 | 字段/条目数/Snapshot 上限显式定义；准入拒绝 `ErrResourceLimit` 或保存失败，不清理/不淘汰 |
| Snapshot 与在线状态不一致 | 保存不可变一致快照；生命周期锁线性化 Snapshot/Close；加载校验边界/游标不变量；Snapshot+Incremental 对比 Full Replay |
| Snapshot 游标跳过 WAL 缺口 | 全前缀连续校验 + 游标必须命中真实记录边界 + 增量首条严格 S+1 |
| 市场配置双源导致历史重解 | MarketBinding 定为不可变 Genesis；Snapshot 仅存校验副本；启动不一致拒绝 |
| 旧数据被静默覆盖或误认为可恢复 | ADR-022：旧 WAL/旧 Snapshot 启动即拒绝并保留原文件；非空数据目录不得按空目录初始化；不迁移、不删除、不覆盖 |
| 缺少逐项验收证据 | FZ 表映射目标测试名、故障边界与证据要求；禁止用整体测试代替逐项映射 |
| Replay 重新撮合/重算结果 | Replay 只调用 ApplyBatch；不调用 Planner/Matching/ID 分配 |
| 旧路径残留导致双状态 | Stage 3.6 移除旧在线 Append/旧 Codec/旧 Open 截断路径，旧路径不进入在线状态；启动使用非破坏性严格扫描 |
| Genesis Markets 与资产不变量冲突 | 拆分 MarketBinding 结构校验与运行时 Asset/ACTIVE 校验；`NewGenesisState` 预建 Markets 与空 Orderbooks |
| 幂等元数据由 Planner 伪造 | Engine 构造并传入元数据；删除 `plan-%d`/零 Hash/固定响应摘要；RequestHash 使用固定规范编码与测试向量 |
| 旧 Close/Snapshot 测试语义冲突 | `lifecycleMu` 统一串行化；明确重写 `snapshot_stage236c_c9_test.go` 旧断言 |
| 历史 Snapshot 格式识别不清 | 新格式固定 `CXS3` 头部/长度/CRC/严格解码；旧 `CXSN` 明确拒绝；`SnapshotWALSequence>=1` |
| 剩余 3.4 兼容载体被 Replay 接受 | 删除 `isLegacyReservationBatch`/`applyReservationBatch`，所有订单批次满足 Funded Order 规则 |
| Snapshot 文件损坏/半写 | 临时文件 + fsync + rename + 目录 fsync；校验 magic/长度/CRC/Schema/不变量 |
| 过度宣称故障证明 | 区分进程 SIGKILL 与真实断电/硬件缓存丢失；未证明保留 UNKNOWN |
| 设计未冻结即实现 | 本文件先确认；实施、验收、Commit/Push/合并均需用户明确授权 |

## 10. 结论

本文件定义 Stage 3.6 的最终范围：完成 Stage 3 单 schema 状态、Planner、WAL AppendExpected、IdempotencyIndex、全量 Snapshot/Replay 与在线 Engine/HTTP 集成，并执行 FZ-01～FZ-11 最终验收。旧在线路径与过渡例外完成退场；按 ADR-022 不做 Stage 3.5 → Stage 3.6 数据迁移与旧格式兼容恢复，新架构使用全新数据目录，旧数据仅作识别与拒绝；不宣称真实断电证明。实际实现与测试状态见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`。最终验收权归用户。

## 11. 架构决策记录

### ADR-022：Stage 3.6 不提供旧版本持久化数据迁移与兼容恢复

- 状态：已冻结（设计层），待实施；与 `.project-execution/architecture/ARCHITECTURE_DECISIONS.md` 的 ADR-022 同步。
- 决策：
  - Stage 3.6 不实现 Stage 3.5 → Stage 3.6 的数据迁移；
  - 不保证 Stage 3.6 能恢复 Stage 3.5 产生的旧格式 WAL 和 Snapshot；
  - 不为旧格式提供兼容读取逻辑；
  - 新架构使用全新的数据目录初始化；启动时识别旧格式数据并明确报错、拒绝启动；不得将旧数据目录当作空目录初始化，不得自动删除、覆盖或重建旧 WAL 和 Snapshot。
- 理由：项目定位为学习和演示工程，优先保证新架构的正确性、可恢复性和设计完整性，避免引入与当前目标无关的历史数据兼容负担。
- 影响：Stage 3.5 及更早运行数据无法在 Stage 3.6 自动恢复，部署/升级需显式切换全新数据目录；该决策不影响 Stage 3.6 对新架构自身持久化与崩溃恢复能力的验收（完整能力清单见 §6.4）。
