> **文档控制（Stage 2 文档整理副本）**  
> - 文档类型：Stage 2.3.5 Snapshot 与恢复实施报告。  
> - 证据边界：记录 Snapshot 保存与启动恢复的历史实现结果。原子 Rename 不代表目录项已在断电后持久化。  
> - 结果口径：文中命令、环境、Commit、文件清单和测试结果属于历史记录；除非有本次重新执行证据，不得表述为当前工作区刚刚验证。PASS 仅表示报告明确列出的测试实际通过。  
> - 故障分类：未执行或无法模拟的故障必须保留 UNKNOWN / NOT COVERED；SIGKILL 不等于 OS 崩溃或真实断电；文件 Rename 成功不等于目录项持久化。  
> - 权威关系：后续专项审查报告用于交叉验证实施报告；Stage 3 六份冻结文档定义当前 Stage 3 设计约束，但不追溯改写 Stage 2 的历史事实。  
> - 阶段流转说明：文中“等待审核/不进入下一步骤”等表述仅记录该报告编写时的历史节点，不代表当前仍停留在该阶段；后续推进状态以文末跨文档定位及后续实施/审查报告为准。  


---

# crypt-exchange 阶段二 · 步骤 2.3.5 实施报告：Snapshot 与启动恢复优化

> 日期：2026-12-17  
> 范围：实现 StateStore Snapshot 文件格式、原子保存、启动加载与基于 Snapshot 的增量 WAL Replay；不实现 WAL 轮转、不删除历史 WAL、不改变现有 WAL 帧格式；未修改 HTTP API、领域事件语义、`domain/`、`orderbook/`、`go.mod`；未提交、未推送、未部署；未进入阶段 2.3.6。

---

## 1. 实施前调查与文件清单

### 1.1 调查结论

| 调查项 | 结论 |
|---|---|
| `StateStore` 完整字段 | `MarketSpecs`、`Orderbooks`（各市场 `Asks/Bids` 档位与 `AskLimits/BidLimits` 索引）、`Orders`（完整订单字段+`Limit` 指针）、`Trades`、`IdempotencyIndex`、`LastAppliedEventSeq`、`LastAppliedWALSequence`、`LastAppliedCommandSequence`、`NextOrderID`、`NextTradeID`、`LastPlacementSeq`。 |
| `Clone` 与不变量 | `Clone` 深拷贝订单/成交/订单簿档位/订单指针与幂等索引并保留游标；`ValidateInvariants()` 校验市场规格、订单数量守恒与状态机约束、订单簿档位/映射/排序/TotalVolume、Trade 与订单/事件序号关联、PlacementSeq/ID 游标、幂等索引键与序号范围，可在 Snapshot 加载后直接复用。 |
| `WAL.ReadAll` 与 `WALSequence` | `ReadAll` 从 seq=1 全量读取并校验帧头/CRC/JSON/帧头与 payload 序号一致及 1..N 连续；Snapshot 需要从 `LastAppliedWALSequence+1` 读取，故新增 `WAL.ReadFrom(startSeq)`：保持全量结构校验，仅返回 `WALSequence >= startSeq` 的记录，不改帧格式。 |
| 当前启动恢复流程 | `OpenEngine(path)` → `wal.Open(path)`（锁+扫描校验）→ `replayWAL`（`ReadAll` 全量 ApplyBatch）。本阶段改为加载 Snapshot 后增量 Replay 剩余 WAL。 |
| WAL 锁与 Close 生命周期 | `wal.Open` 获取单实例 flock 独占锁；Engine 启动失败路径关闭 WAL 并释放锁；`Engine.CloseWithError` 排空命令后关闭 WAL，错误返回给调用方。 |
| 幂等索引序列化 | `IdempotencyResult` 包含 `ClientID/Key/Scope/RequestHash [32]byte/ExecutionStatus/OrderID/OriginalResponseSummary/MatchesSummary/WALSequence/EventSequenceStart/End/CommandSequence/CreatedAt/ExpiresAt *int64/RetentionPolicy/SchemaVersion`，Snapshot 必须全部保存。 |
| ID/序号游标恢复 | `ApplyBatch` 根据事件更新 `NextOrderID/NextTradeID/LastPlacementSeq/LastApplied*`；Snapshot 直接保存这些游标并在加载时恢复，`Engine.seq` 取 `LastAppliedCommandSequence`。 |

### 1.2 文件修改清单

**修改**

| 文件 | 说明 |
|---|---|
| `wal/wal.go` | 新增 `(*WAL).ReadFrom(startSeq uint64)`：复用 `scanFile` 全量校验并过滤返回 `WALSequence >= startSeq` 的记录；WAL 帧格式未变 |
| `engine/engine.go` | Engine 增加 `snapshotPath`、`snapshotHooks`、`snapshotMu` 字段 |
| `engine/persistence.go` | `walHandle` 增加 `ReadFrom`；启动流程改为 `wal.Open` 后 `loadStartupState`（检查/加载 Snapshot、校验市场规格与序号）→ `replayWALFrom`（从 Snapshot WALSequence+1 增量 Replay）；任何启动错误关闭 WAL |
| `CHANGELOG.md` | `[Unreleased]` 增加 2.3.5 Snapshot 功能条目 |

**新增**

| 文件 | 说明 |
|---|---|
| `engine/snapshot.go` | Snapshot 文件格式 v1（Magic/版本/Schema/长度/CRC32）、完整 DTO、`Engine.SaveSnapshot()`、原子保存流程与故障注入钩子、严格加载校验、StateStore 重建与不变量验证 |
| `engine/snapshot_test.go` | 25 项要求对应的真实文件/重启/故障注入/并发测试 |
| `wal/wal_test.go` | 新增 `TestReadFromFiltersByWALSequence` |
| `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_5_SNAPSHOT_RECOVERY_V1.md` | 本报告 |

**未修改**：`domain/`、`orderbook/`、`main.go`、`server.go`、`go.mod`、`go.sum`、WAL 帧格式、HTTP API、fail-stop 机制、旧测试（未删除/未弱化）。

---

## 2. Snapshot 文件格式

### 2.1 文件布局（大端字节序）

| 偏移 | 宽度 | 字段 | 类型 | 说明 |
|---|---|---|---|---|
| 0 | 4B | Magic | `[4]byte` | 固定 `"CXSN"`（`0x43 0x58 0x53 0x4E`） |
| 4 | 1B | SnapshotVersion | `uint8` | 快照格式版本，当前 `1` |
| 5 | 1B | SchemaVersion | `uint8` | 领域事件 Schema 版本，当前 `1`（`domain.SchemaVersionV1`） |
| 6 | 2B | Flags | `uint16` | 保留字段，v1 必须为 `0` |
| 8 | 4B | PayloadLength | `uint32` | JSON payload 字节数，上限 `64 MiB = 67,108,864` |
| 12 | 4B | CRC32 | `uint32` | CRC-32/IEEE（多项式 `0xEDB88320`），覆盖 **Header 字节 `[0,12)` + 完整 Payload** |
| 16 | N | Payload | UTF-8 JSON | 完整 Snapshot 状态 |

- 文件总长度上限 `MaxSnapshotFileSize = 16 + 64 MiB`。
- 加载时在读取/分配 payload 前先 `Stat` 检查文件大小 ≤ `MaxSnapshotFileSize`、≥ `16`；解析头部后检查 `PayloadLength <= MaxSnapshotPayloadSize` 且 `文件大小 == 16 + PayloadLength`；CRC 校验通过后才 JSON 解码，防止异常长度导致大内存分配。
- Snapshot 文件路径：与 WAL 同目录固定路径 `SnapshotPathForWAL(walPath) = walPath + ".snapshot"`（例如 `wal.log.snapshot`）。本阶段只维护单一正式 Snapshot 文件，每次 `SaveSnapshot` 通过原子 rename 替换；不实现多代 Snapshot 选择/清理（符合阶段边界）。

### 2.2 Payload 完整字段

```json
{
  "snapshotVersion": 1,
  "schemaVersion": 1,
  "lastAppliedWALSequence": 8,
  "lastAppliedCommandSequence": 8,
  "lastAppliedEventSequence": 19,
  "nextOrderID": 8,
  "nextTradeID": 3,
  "lastPlacementSeq": 5,
  "marketSpecs": {
    "ETH": {"PriceScale":100,"QtyScale":100,"TickSize":1,"LotSize":1},
    "BTC": {"PriceScale":1000,"QtyScale":1000,"TickSize":1,"LotSize":1}
  },
  "orders": [
    {
      "orderId": 1, "clientOrderId": "...", "market": "ETH",
      "side": 2, "orderType": 1, "price": 1000000,
      "originalSize": 1000, "remainingSize": 600, "filledSize": 400,
      "canceledSize": 0, "status": 3, "version": 3,
      "createdAt": 0, "updatedAt": 0, "placementSeq": 1,
      "lastTradeId": 1, "lastEventSeq": 5
    }
  ],
  "trades": [
    {
      "tradeId": 1, "market": "ETH", "takerOrderId": 2, "makerOrderId": 1,
      "price": 1000000, "size": 400, "eventSequence": 4, "timestamp": 0,
      "takerSide": 1, "makerSide": 2,
      "takerVersionBefore": 1, "makerVersionBefore": 2, "commandSequence": 2
    }
  ],
  "orderbooks": [
    {
      "market": "ETH",
      "asks": [{"price": 1000000, "totalVolume": 600, "orderIds": [1]}],
      "bids": [{"price": 900000, "totalVolume": 2000, "orderIds": [3]}]
    }
  ],
  "idempotencyIndex": [
    {
      "key": {"ClientID": "client-a", "Scope": "PLACE_LIMIT", "Key": "limit-key"},
      "result": {
        "ClientID": "client-a", "Key": "limit-key", "Scope": "PLACE_LIMIT",
        "RequestHash": [/* 32 bytes */],
        "ExecutionStatus": "SUCCEEDED", "OrderID": 1,
        "OriginalResponseSummary": {"HTTPStatus": 200, "Outcome": "LIMIT_PLACED", "Message": "limit order placed"},
        "MatchesSummary": [],
        "WALSequence": 1, "EventSequenceStart": 1, "EventSequenceEnd": 2,
        "CommandSequence": 1, "CreatedAt": 0, "ExpiresAt": null,
        "RetentionPolicy": "permanent", "SchemaVersion": 1
      }
    }
  ]
}
```

字段覆盖说明：

- 游标：`LastAppliedWALSequence`、`LastAppliedCommandSequence`、`LastAppliedEventSequence`（对应 `StateStore.LastAppliedEventSeq`）、`NextOrderID`、`NextTradeID`、`LastPlacementSeq`；每订单 `PlacementSeq` 完整保存在 `orders[].placementSeq`（领域状态无独立 `NextPlacementSeq` 字段，下一 PlacementSeq = `LastPlacementSeq + 1`）。
- 订单：`OrderID/ClientOrderID/Market/Side/OrderType/Price/OriginalSize/RemainingSize/FilledSize/CanceledSize/Status/Version/CreatedAt/UpdatedAt/PlacementSeq/LastTradeID/LastEventSeq` 全部字段；`Limit` 指针通过 `orderbooks` 档位及 `orderIds` 顺序精确重建并重新挂接。
- 成交：`TradeID/Market/TakerOrderID/MakerOrderID/Price/Size/EventSequence/Timestamp/TakerSide/MakerSide/TakerVersionBefore/MakerVersionBefore/CommandSequence` 全部字段。
- 市场与订单簿：`MarketSpecs` 全部市场精度配置；每个市场 `Asks/Bids` 档位按原顺序保存 `Price/TotalVolume/OrderIDs`，加载时重建 `Limit` 与 `AskLimits/BidLimits`、`Orders` 顺序及 `Order.Limit` 指针。
- 幂等：`IdempotencyIndex` 按 `(ClientID,Scope,Key)` 确定性排序保存 `Key` 与完整 `IdempotencyResult`，包含 `RequestHash`、`OriginalResponseSummary`、`MatchesSummary`、`ExpiresAt`、`RetentionPolicy`、序号元数据与 `SchemaVersion`。
- 定点价格/数量直接使用 `int64` 底层类型 JSON 十进制整数编码，不经过 `float64`。
- 加载重建后调用 `StateStore.ValidateInvariants()` 校验全部订单、订单簿档位/索引/总量/排序、Trade 关联、游标及幂等索引；校验失败视为 Snapshot 损坏，启动失败。

---

## 3. 原子保存流程

入口：`Engine.SaveSnapshot()`（`engine/snapshot.go:169`）：

1. 先获取 `snapshotMu` 串行化整个“捕获状态 + 写入 Snapshot”过程（防止两个并发 SaveSnapshot 中较旧捕获状态覆盖较新 Snapshot；与 Engine 命令处理互不阻塞）；随后检查 Engine 未关闭（`ErrEngineClosed`）。
2. 原子读取当前已发布 `*StateStore` 指针（不可变快照；不阻塞 Engine 写命令，也不修改状态）。
3. `saveSnapshotFile`（`engine/snapshot.go:381`）顺序：
   1. `encodeSnapshotPayload`：校验 `ValidateInvariants` → 构造确定性 DTO → `json.Marshal` → Payload ≤ 64 MiB；
   2. `buildSnapshotRecord`：写入 16B 头 + payload 并计算 CRC32；
   3. 在 Snapshot 同目录通过 `hooks.createTemp`（默认 `os.CreateTemp(dir, base+".tmp-*")`）创建临时文件（同文件系统）；
   4. `hooks.writeFile` 通过 `writeFull` 循环写入直到全部字节写完（处理短写：`n==0 && err==nil` 返回 `io.ErrShortWrite`）；
   5. `hooks.syncFile` 对临时文件执行 `fsync`；
   6. `hooks.closeFile` 关闭临时文件（Close 错误导致失败与清理）；
   7. `hooks.rename` 原子 rename 替换正式 Snapshot（不直接覆盖写正式文件）；
   8. `hooks.syncDir` 对父目录执行 `fsync`；
   9. 以上全部成功才返回 `nil`；任一步失败返回明确错误。
4. 失败清理：任一步在 rename 前失败时关闭并删除临时文件，旧 Snapshot 保持不变；rename 失败时旧 Snapshot 不变且临时文件清理；rename 成功但父目录 fsync 失败时返回错误（不报告成功），正式 Snapshot 已为新内容（原子 rename 语义，无法回滚；错误明确返回）。

错误处理与 hook：`snapshotHooks` 提供 `createTemp/writeFile/syncFile/closeFile/rename/syncDir/remove` 可注入点（仅在 Engine 实例内部，默认使用标准库文件操作），支持确定性故障注入（写失败/fsync 失败/rename 失败/父目录 fsync 失败），不依赖偶然磁盘故障。

---

## 4. 启动恢复流程

入口 `OpenEngine(path)` / `OpenEngineWithMarketSpecs(path, specs)` / `NewEngineWithWAL(path)`（`engine/persistence.go`）：

1. `openEngineWithMarketSpecs` 解析绝对 WAL 路径并计算 Snapshot 路径 `<absWalPath>.snapshot`；先 `wal.Open(absPath)`（取得独占文件锁、检查 WAL 格式/CRC/序号连续性、恢复尾部半写）。
2. `loadStartupState`（`engine/persistence.go:98`）检查 Snapshot 文件：
   - **不存在**（`os.ErrNotExist`）：使用 `domain.NewStateStore(domainSpecs)` 空状态，`snapshotSeq = 0`，后续从 WAL seq=1 全量 Replay；
   - **存在**：`loadSnapshot` 严格校验文件长度上限、Magic、SnapshotVersion、SchemaVersion、Flags、PayloadLength、精确文件长度、CRC32、JSON、payload 版本/Schema、缺失/重复订单/Trade/订单簿/幂等键、订单簿引用关系，重建 `StateStore` 并执行 `ValidateInvariants()`；任一失败返回明确错误（`ErrSnapshotInvalidMagic/UnsupportedVersion/UnsupportedSchema/TooLarge/InvalidLength/CRCMismatch/InvalidPayload/InvalidState`），不静默忽略；
   - Snapshot 的 `MarketSpecs` 必须与 Engine 配置的 `specs` 完全一致，否则启动失败（`ErrSnapshotInvalidState`）；
   - 校验 `snapshot.LastAppliedWALSequence <= w.LastWALSequence()`，超过则返回 `ErrSnapshotWALSequenceAhead` 启动失败。
3. `replayWALFrom`（`engine/persistence.go:118`）：
   - 若 `snapshotSeq < w.LastWALSequence()`，调用 `w.ReadFrom(snapshotSeq+1)` 读取 Snapshot 之后的所有 WAL 记录（`ReadFrom` 仍扫描校验整个 WAL 的帧/CRC/连续性，只返回 `WALSequence >= start` 的记录）；
   - 校验返回记录数量 `len(batches) == lastWAL - snapshotSeq`（序列断裂/缺失直接失败）；
   - 按文件顺序逐条 `state.ApplyBatch(batch)`：`ApplyBatch` 验证 `CommandSequence == LastAppliedCommandSequence+1`、`WALSequence == LastAppliedWALSequence+1`、事件 `EventSeq` 连续、所有领域不变量及幂等元数据，更新全部游标与幂等索引；**不调用撮合算法**；
   - 最终校验 `state.LastAppliedWALSequence == lastWAL`；任一错误返回启动失败。
4. 全部成功后才创建 Engine、发布恢复后的 `StateStore`、设置 `seq = LastAppliedCommandSequence` 并启动命令 goroutine；启动失败路径统一执行 `w.Close()` 并将关闭错误 `errors.Join` 返回，保证 WAL 锁释放。

### 恢复策略（Snapshot 损坏等错误）

本阶段采用 **fail-fast（明确报错）策略**，不自动忽略 Snapshot，也不自动创建空 StateStore 继续写入：

- Snapshot 存在但损坏/版本不兼容/长度异常/Schema 不兼容/状态不变量失败 → `OpenEngine` 返回明确错误，Engine 不创建、不进入 Ready，WAL 关闭并释放锁，Snapshot/WAL 文件均不修改。
- Snapshot WALSequence 超过 WAL 最新序号 → 启动失败（`ErrSnapshotWALSequenceAhead`）。
- 已验证的 WAL 全量恢复路径：若人工确认 Snapshot 损坏并显式移除 Snapshot 文件，`OpenEngine` 在无 Snapshot 情况下从空 StateStore 全量 Replay WAL（保留全部历史 WAL 记录），恢复后通过全部 `ValidateInvariants` 校验；测试覆盖该操作路径。系统不会自动执行删除/回退，避免静默丢失状态。

---

## 5. Snapshot 与 WAL 的一致性边界

- **创建边界**：`SaveSnapshot` 原子读取已发布 `StateStore` 指针；该状态对应此前所有已成功 `Append+fsync` 的 WAL 记录（`state.LastAppliedWALSequence` 即快照边界 S）。Snapshot 捕获后并发写入继续追加 WAL（S+1、S+2…）并原子发布新 StateStore，不影响已捕获的不可变状态。
- **保存原子性**：Snapshot 文件本身通过临时文件 + rename 原子替换；旧 Snapshot 在 rename 前始终完整可读。WAL 文件不被 Snapshot 保存修改。
- **加载边界**：启动加载 Snapshot（边界 S）后，仅从 WAL `S+1` 开始重放；由于 WAL 保留全部历史记录且 `wal.Open`/`ReadFrom` 全量校验 1..N 连续性，Snapshot 与 WAL 的边界不匹配（S > WAL 最新、WAL 序号断裂、Snapshot 后 WAL 记录 Apply 失败）都会在启动阶段失败。
- **并发一致性**：`SaveSnapshot` 不持有 Engine 命令锁、不阻塞写命令；并发写入期间的 Snapshot 始终是捕获时刻的一致状态；重启时通过 Snapshot + 后续 WAL 合并恢复出关闭前的最终状态（测试 `TestSnapshotSaveConcurrentWithWrites` 验证）。
- 本阶段不删除历史 WAL、不实现 WAL 轮转；因此 Snapshot 不会替代历史 WAL 的存在，WAL 序号仍从 1 开始连续。

---

## 6. 架构图、执行流程图与关闭/恢复时序图（全部 Mermaid）

### 6.1 架构图

```mermaid
flowchart TD
    HTTP["HTTP Handlers<br/>POST /order, DELETE /order/:id, GET /book/:market"] --> EX["Exchange<br/>NewExchangeWithWAL"]
    EX --> ENG["Engine 单写者 goroutine<br/>Command 队列串行执行"]
    ENG --> QUERY["GET /book 只读已发布 StateStore"]
    ENG --> PLAN["候选 EventBatch 构建<br/>只读 StateStore 规划"]
    ENG --> COMMIT["commitBatch<br/>校验 -> WAL.Append(write+fsync) -> ApplyBatch -> atomic Store"]
    COMMIT --> WAL["wal.WAL<br/>Open/Append/ReadFrom/ReadAll/Close"]
    COMMIT --> APPLY["domain.StateStore.ApplyBatch"]
    APPLY --> STORE["atomic.Pointer Store<br/>不可变已发布状态"]
    WAL --> WALFILE[("wal.log<br/>32B 帧头 + JSON EventBatch + CRC32")]
    ENG --> SNAPAPI["Engine.SaveSnapshot()<br/>捕获不可变 StateStore 指针"]
    SNAPAPI --> SNAPFILE[("wal.log.snapshot<br/>16B 头 + JSON Snapshot + CRC32")]
    START["OpenEngine(path)"] --> OPENWAL["wal.Open(path)<br/>独占锁 + 全量 WAL 校验"]
    OPENWAL --> LOADSNAP["loadStartupState<br/>检查/校验 Snapshot"]
    LOADSNAP --> REPLAY["replayWALFrom<br/>ReadFrom(snapshotSeq+1) + ApplyBatch"]
    REPLAY --> STORE
```

### 6.2 Snapshot 保存执行流程图

```mermaid
flowchart TD
    A["Engine.SaveSnapshot()"] --> B{"Engine closed?"}
    B -->|"是"| ERRCLOSED["返回 ErrEngineClosed"]
    B -->|"否"| C["atomic Load 已发布 StateStore 指针<br/>(不可变快照, 不阻塞 Engine 命令)"]
    C --> D["snapshotMu 串行化并发保存"]
    D --> E["ValidateInvariants + 编码完整 JSON payload<br/>并检查 payload 不超过 64 MiB"]
    E --> F["构造 Snapshot 文件记录<br/>Magic + Version + Schema + PayloadLen + CRC32"]
    F --> G["同目录 os.CreateTemp<br/>生成临时文件 .tmp-*"]
    G --> H["完整写入文件记录 writeAll"]
    H -->|"失败"| FAILPRE["关闭并删除临时文件<br/>旧 Snapshot 不变, 返回错误"]
    H --> I["临时文件 fsync"]
    I -->|"失败"| FAILPRE
    I --> J["关闭临时文件"]
    J -->|"失败"| FAILPRE
    J --> K["原子 rename 替换正式 Snapshot"]
    K -->|"失败"| FAILPRE
    K --> L["fsync 父目录"]
    L -->|"失败"| ERRPOST["返回错误 (不报告成功)<br/>正式 Snapshot 已被原子替换"]
    L --> OK["全部成功, 返回 nil"]
```

### 6.3 启动恢复流程图

```mermaid
flowchart TD
    A["OpenEngineWithMarketSpecs(path, specs)"] --> C["wal.Open(absPath)<br/>获取独占锁 + 校验全量 WAL 帧/CRC/序号"]
    C --> D{"Snapshot 文件存在?"}
    D -->|"否 (ErrNotExist)"| E["state = NewStateStore(domainSpecs)<br/>snapshotSeq = 0"]
    D -->|"是"| F["loadSnapshot: 校验文件长度上限/Magic<br/>Version/Schema/Flags/PayloadLength/CRC32"]
    F --> G["JSON 解码 + 校验版本/Schema<br/>重建 Orders/Trades/Orderbooks/Idempotency<br/>Order.Limit 指针 + ValidateInvariants"]
    G --> H{"Snapshot MarketSpecs == 配置 specs?"}
    H -->|"否"| X["关闭 WAL (释放锁)<br/>返回明确错误, Engine 不 Ready"]
    H -->|"是"| I{"snapshot.LastAppliedWALSequence<br/>小于等于 wal.LastWALSequence?"}
    I -->|"否"| X
    I -->|"是"| J["state = 加载的 StateStore<br/>snapshotSeq = Snapshot WALSequence"]
    F -->|"校验失败"| X
    G -->|"失败"| X
    E --> K["replayWALFrom:<br/>若 snapshotSeq < lastWAL 则 ReadFrom(snapshotSeq+1)"]
    J --> K
    K --> L["校验返回记录数 == lastWAL - snapshotSeq"]
    L -->|"否"| X
    L --> M["按顺序 ApplyBatch 每条记录<br/>验证 Command/WAL/Event 序号与全部不变量<br/>不重新运行撮合算法"]
    M -->|"任一失败"| X
    M --> N["校验 state.LastAppliedWALSequence == lastWAL"]
    N -->|"否"| X
    N --> O["创建 Engine, 发布 StateStore<br/>设置 seq=LastAppliedCommandSequence"]
    O --> P["启动命令 goroutine, Engine Ready"]
```

### 6.4 Snapshot-WAL 一致性边界时序图

```mermaid
sequenceDiagram
    participant W as 并发写命令 goroutine
    participant E as Engine / 已发布 StateStore
    participant S as SaveSnapshot goroutine
    participant F as 文件系统

    W->>E: WAL.Append(S)+fsync -> ApplyBatch -> atomic Store(state@S)
    S->>E: atomic.Load() 捕获 state@S
    S->>F: 写临时文件 -> fsync -> close -> rename snapshot -> fsync dir
    W->>E: 后续命令 WAL.Append(S+1..N) -> ApplyBatch -> atomic Store(state@N)
    Note over S,F: Snapshot 文件固定为 state@S (LastAppliedWALSequence=S)<br/>保存期间不阻塞写入, 内容不受并发写入影响
    Note over E,F: 重启: 加载 Snapshot(state@S) -> ReadFrom(S+1) -> Replay WAL S+1..N<br/>最终恢复 state@N, 与关闭前一致
```

---

## 7. 测试覆盖与结果

### 7.1 25 项要求对应测试（`engine/snapshot_test.go`，另含 `wal/wal_test.go`）

| # | 要求 | 测试 |
|---|---|---|
| 1 | 空状态 Snapshot 保存与加载 | `TestSnapshotEmptyStateSaveAndLoad` |
| 2 | 有订单 Snapshot 保存与加载 | `TestSnapshotFullStateRestoresOrdersTradesIdempotencyAndMultiMarket`、`TestSnapshotAppendWALAfterSnapshotAndRestart` |
| 3 | 部分成交订单 Snapshot | `TestSnapshotFullStateRestoresOrdersTradesIdempotencyAndMultiMarket`（ETH 订单 1 部分成交，BTC 订单 6 部分成交） |
| 4 | 已成交订单与 Trade Snapshot | 同上（订单 2/7 FILLED，Trade 1/2 全字段比对） |
| 5 | 已撤单订单 Snapshot | 同上（订单 4 CANCELED，Limit 指针为 nil） |
| 6 | 多市场 Snapshot | 同上（ETH + BTC，各自 MarketSpec 与订单簿恢复） |
| 7 | 幂等索引 Snapshot | 同上（3 条幂等记录，limit/market/cancel 作用域） |
| 8 | 原始响应与 MatchesSummary 恢复 | 同上（校验 `OriginalResponseSummary` 与 `MatchesSummary` 完整保留并重放） |
| 9 | Snapshot CRC 损坏 | `TestSnapshotFileValidationErrors/crc_corrupted`、`TestSnapshotCorruptionRecoveryPolicyAndFullReplayFallback` |
| 10 | Snapshot Magic 错误 | `TestSnapshotFileValidationErrors/magic_error` |
| 11 | Snapshot Version 不支持 | `TestSnapshotFileValidationErrors/header_version_unsupported`、`payload_version_unsupported` |
| 12 | Snapshot SchemaVersion 不兼容 | `TestSnapshotFileValidationErrors/header_schema_incompatible`、`payload_schema_incompatible` |
| 13 | Snapshot 文件长度异常 | `TestSnapshotFileValidationErrors`（header 截断/尾部多余字节/短于头/`payload_length_too_large`/`file_size_exceeds_max`） |
| 14 | 临时文件写入失败 | `TestSnapshotSaveFailureAtomicityAndCleanup/temp_write_failure` |
| 15 | Snapshot fsync 失败 | `TestSnapshotSaveFailureAtomicityAndCleanup/fsync_failure` |
| 16 | rename 失败 | `TestSnapshotSaveFailureAtomicityAndCleanup/rename_failure` |
| 17 | 父目录 fsync 失败 | `TestSnapshotSaveFailureAtomicityAndCleanup/parent_dir_sync_failure` |
| 18 | Snapshot 保存期间并发写入 | `TestSnapshotSaveConcurrentWithWrites`（hook 阻塞 save 时并发写入全部成功，重启后状态一致） |
| 19 | Snapshot 后追加 WAL 并重启 | `TestSnapshotAppendWALAfterSnapshotAndRestart` |
| 20 | Snapshot 与 WAL 序号断裂 | `TestSnapshotWALBoundaryFailures/wal_sequence_gap_after_snapshot`、`/replay_apply_failure_after_snapshot` |
| 21 | Snapshot WALSequence 超过 WAL 最新序号 | `TestSnapshotWALBoundaryFailures/snapshot_wal_sequence_ahead_of_wal` |
| 22 | Snapshot 缺失时全量 Replay | `TestSnapshotMissingFullReplay`（无 Snapshot 文件；删除已有 Snapshot） |
| 23 | Snapshot 损坏时恢复策略正确 | `TestSnapshotCorruptionRecoveryPolicyAndFullReplayFallback`（明确报错、不改文件、释放锁；显式移除损坏 Snapshot 后全量 WAL 恢复成功） |
| 24 | 重启后 ID、TradeID、EventSequence、WALSequence 连续 | `TestSnapshotFullStateRestoresOrdersTradesIdempotencyAndMultiMarket`（快照后继续下单/成交验证 OrderID/TradeID/EventSequence/WALSequence）、`TestSnapshotAppendWALAfterSnapshotAndRestart` |
| 25 | 重启后幂等重放不产生重复成交 | 同上（Snapshot 重启后重放 keyed market/limit/cancel，`StateSnapshot` 深度不变、`len(Trades)` 不变、WAL 记录字节不变、同 Key 不同 Hash 冲突） |

补充测试：`wal/wal_test.go:TestReadFromFiltersByWALSequence`（`ReadFrom(0/1/2/3/4/10)` 与关闭后 `ErrClosed`）；`TestSnapshotSaveAfterCloseReturnsClosed`；`TestSnapshotFileValidationErrors/invalid_json_payload`、`invalid_state_next_order_id`。全部使用真实临时目录、真实 WAL/Snapshot 文件与真实重启；故障注入通过 `snapshotHooks` 可控注入。

### 7.2 验收命令结果

```
$ go test -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	0.410s
ok  	github.com/cloakscn/crypto-exchange/domain	0.006s
ok  	github.com/cloakscn/crypto-exchange/engine	1.273s
ok  	github.com/cloakscn/crypto-exchange/orderbook	10.030s
ok  	github.com/cloakscn/crypto-exchange/wal	0.239s

$ go test -race -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	1.444s
ok  	github.com/cloakscn/crypto-exchange/domain	1.030s
ok  	github.com/cloakscn/crypto-exchange/engine	2.493s
ok  	github.com/cloakscn/crypto-exchange/orderbook	11.054s
ok  	github.com/cloakscn/crypto-exchange/wal	2.348s

$ go vet ./...
（无输出，退出码 0）
```

阶段 1/2.3.1/2.3.2/2.3.3/2.3.4 原有测试全部继续通过。

---

## 8. 错误处理汇总

| 场景 | 行为/错误 |
|---|---|
| Snapshot Magic 错误 | 启动失败 `ErrSnapshotInvalidMagic`，WAL 关闭释放锁，文件不改 |
| Snapshot Version 不支持（头或 payload） | 启动失败 `ErrSnapshotUnsupportedVersion` |
| Snapshot SchemaVersion 不兼容（头或 payload） | 启动失败 `ErrSnapshotUnsupportedSchema` |
| Snapshot 文件过短/过长/带尾随字节/长度字段不一致 | 启动失败 `ErrSnapshotInvalidLength` |
| Snapshot 文件或 payload 超过上限 | 启动失败 `ErrSnapshotTooLarge`（在分配内存前检查） |
| Snapshot CRC32 不一致 | 启动失败 `ErrSnapshotCRCMismatch` |
| Snapshot JSON 非法/重复 ID/订单簿引用错误 | 启动失败 `ErrSnapshotInvalidPayload` |
| Snapshot 重建后状态不变量失败/市场规格不匹配 | 启动失败 `ErrSnapshotInvalidState` |
| Snapshot WALSequence 超过 WAL 最新序号 | 启动失败 `ErrSnapshotWALSequenceAhead` |
| Snapshot 后 WAL 序号断裂/Apply 失败/记录数不匹配 | 启动失败（`wal.ErrSequenceGap` / `ErrInternalState` 包装领域错误），Engine 不 Ready |
| Snapshot 缺失 | 允许：空 StateStore 从 WAL seq=1 全量 Replay |
| Snapshot 保存编码/写入/fsync/close/rename 失败 | 返回明确错误，清理临时文件，旧 Snapshot 不变 |
| Snapshot 保存父目录 fsync 失败 | 返回错误（不报告成功）；正式 Snapshot 已通过 rename 替换 |
| Snapshot 保存失败对 Engine | 不触发 Engine fail-stop，不影响后续读写；后续可重试保存 |

---

## 9. Git 状态

```
## dev
 M CHANGELOG.md
 M engine/engine.go
 M main.go
?? docs/
?? domain/
?? engine/execution.go
?? engine/execution_test.go
?? engine/persistence.go
?? engine/persistence_test.go
?? engine/snapshot.go
?? engine/snapshot_test.go
?? engine/stage2_3_2_test.go
?? main_stage2_3_2_test.go
?? server.go
?? server_test.go
?? wal/
```
> [迁移注记 2026-12-24] 以上为迁移前真实命令输出原文，保留旧 `docs/` 路径；旧→新路径映射见 `.project-execution/stages/2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` §3.2 与 `DM-06`。

- 已跟踪文件修改：`CHANGELOG.md`、`engine/engine.go`、`main.go`（`engine/engine.go`、`main.go` 含前序 2.3.4 及本阶段增量；`main.go` 本阶段未改，为既有未提交改动展示）；`wal/wal.go`、`engine/persistence.go`、`engine/execution.go` 等位于未跟踪目录/文件内。
- 本阶段新增：`engine/snapshot.go`、`engine/snapshot_test.go`、`.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_5_SNAPSHOT_RECOVERY_V1.md`；修改 `wal/wal.go`（`ReadFrom`）、`wal/wal_test.go`、`engine/engine.go`、`engine/persistence.go`、`CHANGELOG.md`。
- 未修改 `domain/`、`orderbook/`、`go.mod`、`go.sum`；未实现 WAL 轮转/删除；未提交、未推送、未部署。

---

## 10. 未解决风险与边界说明

1. **单代固定 Snapshot 文件**：本阶段固定使用 `<walPath>.snapshot` 单一正式文件，原子替换；未实现多代 Snapshot 文件选择与自动清理（按阶段边界）。`SaveSnapshot` 每次替换旧 Snapshot，旧文件不保留。
2. **父目录 fsync 失败后的状态**：rename 成功后父目录 fsync 失败无法回滚，正式 Snapshot 已是新版本，但 `SaveSnapshot` 返回错误、不报告成功；这是原子 rename 后的预期边界，报告已明确。
3. **历史 WAL 全量校验**：`wal.Open` 仍扫描并校验整个 WAL 文件（包括 Snapshot 之前的记录），`ReadFrom` 仅过滤内存收集；未实现 WAL 轮转/截断，旧 WAL 损坏仍会阻止启动（符合保留历史 WAL 的要求，但大 WAL 启动扫描成本未来需配合轮转/Snapshot 清理优化）。
4. **Snapshot 损坏不自动回退**：采用 fail-fast 策略；损坏 Snapshot 不会自动忽略或回退到旧代，必须明确报错（或人工确认后移除损坏 Snapshot 并用全量 WAL Replay）。未实现备份旧 Snapshot 自动回退。
5. **Snapshot 定时/后台调度未实现**：仅提供显式 `Engine.SaveSnapshot()`；无自动定时与后台调度、无 WAL 轮转触发。
6. **Snapshot 保存失败不触发 fail-stop**：显式保存失败仅返回错误，不改变 Engine 状态/不停止交易；调用方需根据返回错误决定重试或告警。
7. **Snapshot 文件大小上限**：Payload 上限 64 MiB；单市场/多市场状态超大时保存返回 `ErrSnapshotTooLarge`，需后续支持压缩/分段或分片快照（当前阶段限制）。
8. **Engine.SaveSnapshot 与 Close 并发**：`SaveSnapshot` 捕获状态后在 `snapshotMu` 下写文件，`CloseWithError` 不等待正在进行的 Snapshot 保存；若 Close 在保存过程中发生，Snapshot 仍可能完成后落盘（对应已捕获的一致状态），不破坏状态一致性；本阶段未实现 Close 等待 Snapshot 完成。

**本阶段完成，等待审核；不进入阶段 2.3.6。**


---

## 文档整理后的阶段定位

Snapshot 采用单一正式文件原子替换；目录 fsync 失败、Close 并发、旧 WAL 全量扫描等限制必须保留。2.3.5 专项审查记录并发修复；2.3.6-C 计划/实施报告验证 Snapshot 持久化边界。Rename 成功不证明目录项已持久化。

**证据边界：**本节仅为跨文档导航，不增加新的测试结果，不改变原报告记录的 Commit、测试命令、执行环境或历史 Git 状态。Stage 3 冻结文档定义后续设计，不证明 Stage 2 已实现资金账本能力。
