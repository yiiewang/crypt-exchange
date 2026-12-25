> **文档控制（Stage 2 文档整理副本）**  
> - 文档类型：Stage 2.3.3 WAL 实施报告。  
> - 证据边界：记录 WAL 基础设施的历史实现与验证。WAL Append/fsync 的实际语义以对应源码及专项审查为准。  
> - 结果口径：文中命令、环境、Commit、文件清单和测试结果属于历史记录；除非有本次重新执行证据，不得表述为当前工作区刚刚验证。PASS 仅表示报告明确列出的测试实际通过。  
> - 故障分类：未执行或无法模拟的故障必须保留 UNKNOWN / NOT COVERED；SIGKILL 不等于 OS 崩溃或真实断电；文件 Rename 成功不等于目录项持久化。  
> - 权威关系：后续专项审查报告用于交叉验证实施报告；Stage 3 六份冻结文档定义当前 Stage 3 设计约束，但不追溯改写 Stage 2 的历史事实。  
> - 阶段流转说明：文中“等待审核/不进入下一步骤”等表述仅记录该报告编写时的历史节点，不代表当前仍停留在该阶段；后续推进状态以文末跨文档定位及后续实施/审查报告为准。  


---

# crypt-exchange 阶段二 · 步骤 2.3.3 实施报告：WAL 持久化基础设施

> 日期：2026-12-16  
> 范围：基于现有 `domain.EventBatch` 实现独立 `wal` 包，完成 `EventBatch → WAL 编码 → 文件追加 → fsync → WAL 扫描与解码`，支持单实例文件锁、序号连续性校验、尾部半写恢复与中间损坏拒绝。  
> 明确未做：未接入 Engine、未修改 HTTP Handler、未修改 Orderbook、未修改现有领域事件语义、未实现 Snapshot、Engine Replay、WAL 轮转；未引入第三方依赖；未修改 `CHANGELOG.md`；未提交、未推送、未部署；未进入阶段 2.3.4。

---

## 1. 实施前调查、计划与文件清单

### 1.1 实施前调查结论

| 调查项 | 结论（源码事实） |
|---|---|
| `domain.EventBatch` 序列化结构 | `domain/events.go` 定义 `EventBatch{SchemaVersion, WALSequence, CommandSequence, CommandType, RequestID, IdempotencyKey, Events []DomainEvent, CreatedAt, IdempotencyResult *IdempotencyResult}`；`DomainEvent` 为封闭接口（7 类具体事件指针），当前无内置 JSON 序列化。`IdempotencyResult` 含 `RequestHash [32]byte`、`MatchesSummary []MatchSummary`、`ExpiresAt *int64` 等全部字段。 |
| `WALSequence` 语义 | 每条 WAL 记录（EventBatch）唯一、单调 +1、无空洞，从 1 开始；`domain.StateStore.ApplyBatch` 校验 `batch.WALSequence == LastAppliedWALSequence+1`，`IdempotencyResult.WALSequence` 与批次一致。 |
| Go 版本 / 目标 OS | 模块 `go 1.23.3`（`go.mod`），本机工具链 `go1.24.13`；目标系统 Linux x86_64（`uname -a`）。 |
| 已有文件锁 / 文件封装 | 调查前仓库内无任何文件锁或 WAL 文件操作封装（`grep Flock/filelock/syscall` 无结果）；本阶段使用 Go 标准库实现。 |
| `.project-execution/stages/2026-12-16_stage2-1-order-event-persistence/design/STAGE2-1_DESIGN_ORDER_EVENT_PERSISTENCE_V1.md` WAL 设计 | §4.3 给出 32B 帧头布局：`magic 4B("CXWL") | ver 1B | type 1B | flags 2B | walSeq 8B | timestamp 8B | payloadLen 4B | crc32 4B`，JSON EventBatch payload，payload ≤ 1 MiB；§4.4 建议单实例文件锁、尾部半写截断、中间损坏拒绝启动。 |
| `.project-execution/stages/2026-12-16_stage2-2-order-event-model/design/STAGE2-2_DESIGN_ORDER_EVENT_MODEL_V1.md` EventBatch 定义 | 确认 EventBatch 是 WAL 最小原子持久化单位；空批次禁止持久化；`IdempotencyResult` 必须与事件同批次同记录帧/CRC 持久化；事件携带定点整数价格/数量，不使用 `float64`。 |

### 1.2 实施计划与文件清单

计划：新增独立 `wal` 包（帧编解码、WAL 文件操作、平台文件锁）→ 新增完整单测（含真实磁盘文件与恢复验证）→ 执行验收命令 → 输出本报告。

| 文件 | 类型 | 说明 |
|---|---|---|
| `wal/codec.go` | 新增 | 帧头常量与布局、显式大端编解码、CRC32/IEEE、EventBatch JSON payload 编解码（事件类型判别信封，不依赖 Go struct 内存布局） |
| `wal/wal.go` | 新增 | `Open`/`Append`/`ReadAll`/`Scan`/`Close`、序号校验、尾部半写截断恢复、中间损坏拒绝、写入/fsync 失败后不可写状态、内部互斥锁 |
| `wal/lock_unix.go` | 新增 | Linux/macOS/BSD 使用 `syscall.Flock(LOCK_EX|LOCK_NB)` 非阻塞独占文件锁 |
| `wal/lock_other.go` | 新增 | 非 Unix 平台明确返回 `ErrLockUnsupported`（本阶段目标系统为 Linux） |
| `wal/codec_test.go` | 新增 | 帧字节布局/CRC 覆盖范围、payload 全量往返、非法 payload/帧头校验、半帧头前缀校验 |
| `wal/wal_test.go` | 新增 | 23 项 WAL 行为/损坏/锁/故障测试（校验真实磁盘文件内容与重启恢复结果） |
| `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_3_WAL_V1.md` | 新增 | 本报告 |

**未修改**：`domain/`、`engine/`、`main.go`、`main_test.go`、`orderbook/`、`CHANGELOG.md`、`go.mod`、`go.sum`、其他文档。本阶段无已跟踪文件改动。

---

## 2. WAL 文件格式及字节布局

文件由连续记录组成，每条记录 = 固定 32 字节帧头 + `PayloadLength` 字节 Payload。整数全部显式使用 **大端字节序（Big-Endian）**；不使用 Go struct 内存布局直接写盘。

### 2.1 帧头（固定 32 字节）

| 偏移 | 宽度 | 字段 | 类型 | 说明 |
|---|---|---|---|---|
| 0 | 4B | Magic | `[4]byte` | 固定 `"CXWL"`（`0x43 0x58 0x57 0x4C`） |
| 4 | 1B | Version | `uint8` | WAL 格式版本，当前固定 `1` |
| 5 | 1B | RecordType | `uint8` | 记录类型，当前 `1 = EventBatch`（预留后续类型） |
| 6 | 2B | Flags | `uint16` | 保留字段，v1 必须为 `0` |
| 8 | 8B | WALSequence | `uint64` | 记录序号（每条 EventBatch 记录唯一、连续） |
| 16 | 8B | Timestamp | `int64` | 写入时间，Unix 毫秒（Append 时 `time.Now().UnixMilli()`） |
| 24 | 4B | PayloadLength | `uint32` | Payload 字节数；v1 上限 `1 MiB = 1,048,576` 字节 |
| 28 | 4B | CRC32 | `uint32` | CRC-32/IEEE 校验值 |

### 2.2 Payload（JSON EventBatch）

Payload 为 UTF-8 JSON 对象，包含完整 `EventBatch` 语义：

```json
{
  "schemaVersion": 1,
  "walSequence": 1,
  "commandSequence": 1,
  "commandType": "PLACE_LIMIT",
  "requestId": "...",
  "idempotencyKey": "...",
  "events": [
    {
      "type": "OrderAccepted",
      "data": {
        "EventSeq": 1,
        "SchemaVersion": 1,
        "Timestamp": 1700000000000,
        "Market": "ETH",
        "OrderID": 1,
        "...": "各事件全部导出字段"
      }
    }
  ],
  "createdAt": 1700000000123,
  "idempotencyResult": {
    "ClientID": "...",
    "Key": "...",
    "Scope": "PLACE_LIMIT",
    "RequestHash": [0, 1, "... 32 bytes ..."],
    "ExecutionStatus": "SUCCEEDED",
    "OrderID": 1,
    "OriginalResponseSummary": {"HTTPStatus": 200, "Outcome": "...", "Message": "..."},
    "MatchesSummary": [{"MakerOrderID": 1, "Price": 10000, "Size": 100}],
    "WALSequence": 1,
    "EventSequenceStart": 1,
    "EventSequenceEnd": 2,
    "CommandSequence": 1,
    "CreatedAt": 1700000000123,
    "ExpiresAt": 1800000000000,
    "RetentionPolicy": "permanent",
    "SchemaVersion": 1
  }
}
```

- 事件以 `{"type": 事件类型, "data": 具体事件对象}` 判别信封保存，`Events` 顺序与批次内顺序一致；`data` 直接序列化对应领域事件结构体的全部导出字段（不修改领域结构，不遗漏任何字段）。
- `IdempotencyResult` 完整序列化（含 `RequestHash`、`MatchesSummary`、`ExpiresAt` 指针语义、各序号字段）；为 `nil` 时 JSON 为 `null`。
- 价格/数量为 `PriceTicks/QtyUnits`（`int64` 底层），JSON 中以十进制整数编码、解码直接进入整型字段，**不经过 `float64`**；解码使用 `encoding/json` 到 `int64/uint64`，拒绝小数/溢出。测试用 `2^53+1`（`9007199254740993`）与 `2^53+3`（`9007199254740995`）验证磁盘往返精度不变。
- 解码后强制校验 `header.WALSequence == batch.WALSequence`，不一致返回 `ErrSequenceMismatch`。
- Payload 最大长度 `1,048,576` 字节：编码时超过上限直接拒绝；解码帧头时在分配 Payload 缓冲前先校验 `PayloadLength > MaxPayloadLength`，避免损坏长度导致超大分配。

---

## 3. CRC32 校验范围

- 算法：CRC-32/IEEE（多项式 `0xEDB88320`，Go 标准库 `hash/crc32.NewIEEE()`）。
- 覆盖范围：**帧头前 28 字节（偏移 `[0, 28)`：Magic、Version、RecordType、Flags、WALSequence、Timestamp、PayloadLength） + 完整 Payload 字节**。
- 不覆盖 CRC 字段自身（偏移 `[28, 32)`）。
- 读取完整帧后重新计算 CRC 并与帧头值比对，不一致返回 `ErrCRCMismatch`；**即使损坏记录位于文件末尾，只要帧结构完整，也按损坏拒绝，不截断**。

---

## 4. Append 与 fsync 顺序

`WAL.Append(batch)` 严格串行（实例内部 `sync.Mutex`）：

1. 检查实例状态：已关闭返回 `ErrClosed`；已因写入/fsync 失败进入不可写状态返回 `ErrUnusable`。
2. 校验 `batch.WALSequence` 连续性（详见 §5）。
3. 编码 Payload（校验非空事件、事件类型合法、payload ≤ 1 MiB），构建完整记录缓冲（32B 帧头 + payload，写入时一次拼接并计算 CRC）。
4. 完整写入文件：循环写直到整条记录写完；短写（`n == 0 && err == nil`）视为 `io.ErrShortWrite`；任何写入错误立即返回并标记实例不可用。
5. 调用 `file.Sync()`（fsync）；任何错误立即返回并标记实例不可用。
6. 仅当写入与 fsync **全部成功** 后，更新内存 `lastSeq` / `recordCount` 并返回 `nil`。

顺序保证：`编码 → write(header+payload) → fsync → 更新内存序号 → 返回成功`。fsync 失败绝不推进序号、绝不返回成功。

---

## 5. WALSequence 校验规则

- 单文件单段 v1 从 `1` 开始，严格要求连续：`Expected = LastValidSequence + 1`（空文件/空实例 `lastSeq=0`，首条必须为 `1`）。
- `Append`：
  - `batch.WALSequence == lastSeq`（重复）→ `ErrSequenceDuplicate`；
  - `batch.WALSequence < expected`（倒退/0）→ `ErrSequenceOutOfOrder`；
  - `batch.WALSequence > expected`（跳号）→ `ErrSequenceGap`；
  - 校验失败不写文件、不修改内存状态，实例仍可继续写入正确序号。
- `Open` / `ReadAll` / `Scan` 扫描文件：
  - 每条完整记录解码后校验帧头序号与 Payload `batch.WALSequence` 一致（`ErrSequenceMismatch`）；
  - 再校验文件内序号从 1 严格连续（重复 → `ErrSequenceDuplicate`，倒退 → `ErrSequenceOutOfOrder`，跳号 → `ErrSequenceGap`）；
  - 任一失败立即拒绝恢复/读取，不跳过损坏记录继续读取。
- 空事件批次禁止写入（`encodePayload` 返回 `ErrInvalidPayload`）。

---

## 6. 尾部损坏与中间损坏的区分

严格区分“结构不完整尾部”和“完整帧损坏”：

### 6.1 尾部不完整记录（允许恢复截断）

仅当以下情况发生在文件 EOF 且属于**结构性不足**时判定为崩溃半写：

1. 文件尾部剩余字节 `< 32`，且已有前缀符合合法帧头固定字段（Magic/Version/RecordType/Flags 前缀校验通过；`validatePartialHeader`）；
2. 帧头完整合法，但 `PayloadLength` 声明的 Payload 字节数超过文件剩余字节（尾部半 Payload）。

处理：`Open` 将文件截断到最后一条完整记录末尾（`validEnd`），对截断执行 `Truncate + Sync`，`LastWALSequence` 恢复到最后一个完整记录序号；截断字节数通过 `TailTruncatedBytes()` 暴露（不静默隐藏）。若截断后为空文件，则序号恢复为 0。

尾部不足 32 字节但前缀 Magic/Version/RecordType/Flags 非法（如开头 `"ZZ"`）**不视为半写**，返回明确损坏错误且不截断文件。

### 6.2 中间/完整帧损坏（拒绝启动或拒绝读取）

以下情况一律返回明确错误，`Open` 失败且**不修改/不截断文件**，`ReadAll/Scan` 返回错误；不得跳过继续：

- Magic 错误（`ErrInvalidMagic`）
- Version 不支持（`ErrUnsupportedVersion`）
- RecordType 非法（`ErrInvalidRecordType`）
- Flags 非 0（`ErrInvalidHeader`）
- PayloadLength 超过上限（`ErrPayloadTooLarge`）
- CRC32 不匹配（`ErrCRCMismatch`，包括最后一条完整帧 CRC 错误）
- Payload 无法解码/非法（`ErrInvalidPayload`）
- 帧头 WALSequence 与 Payload `batch.WALSequence` 不一致（`ErrSequenceMismatch`）
- 序号断裂/重复/倒退（`ErrSequenceGap` / `ErrSequenceDuplicate` / `ErrSequenceOutOfOrder`）

判断原则：完整帧（帧头 + 声明 Payload 全部在文件内）必须通过全部校验，任何一项失败都是损坏；只有 EOF 处结构不足才是尾部半写。因此不会把中间记录损坏误判为尾部截断，也不会静默跳过损坏记录。

---

## 7. 文件锁实现与并发安全

- 实现：`Open(path)` 对 `<absPath>.lock` 以 `O_CREATE|O_RDWR` 打开，Linux/Unix 使用标准库 `syscall.Flock(fd, LOCK_EX|LOCK_NB)` 获取非阻塞独占 advisory 锁；已被其他实例持有时返回 `ErrLocked`（包装目标路径），第二个实例打开失败。
- 锁生命周期：从 `Open` 开始持有，`Close` 中先关闭数据文件、再 `LOCK_UN` 解锁并关闭锁文件；进程异常退出时内核自动释放 flock。锁文件保留在磁盘（空文件）属正常行为，不影响后续打开。
- 平台兼容性：`lock_unix.go` 覆盖 `linux/darwin/freebsd/netbsd/openbsd/dragonfly`；其他平台编译 `lock_other.go` 明确返回 `ErrLockUnsupported`（本阶段目标 OS 为 Linux）。使用 advisory flock，依赖本地支持 flock 的文件系统（NFS/SMB 等网络文件系统的锁语义需另行评估）。
- 并发：`WAL` 内所有 `Append`、`ReadAll`、`Scan`、`Close` 及状态查询通过 `sync.Mutex` 严格串行，不依赖 Engine 单写者假设；写入顺序由互斥锁保障。`TestConcurrentAppendIsSerialized` 用 16 个 goroutine 并发追加相同序号批次，验证仅 1 个成功、文件仅 1 条记录。
- 后续分段预留：帧编解码集中在 `wal/codec.go`（`buildRecord`/`decodeHeader`/`encodePayload`/`decodePayload`），文件扫描/校验逻辑集中在 `scanFile`，后续可在不改变帧格式与单条记录解码接口的前提下增加多段 `wal-<seq>.log` 管理与目录级锁。本阶段未实现轮转。

---

## 8. 写入/fsync 失败后的实例状态

- `Append` 中任一次写入（含短写）失败：设置实例 `failed = true`，返回包装 `ErrWriteFailed` 的错误；此后所有 `Append` 立即返回 `ErrUnusable`，不再调用文件写入/fsync，也不再推进序号；`LastWALSequence` 保持在失败前最后成功序号。
- `Append` 中 fsync 失败：设置实例 `failed = true`，返回包装 `ErrSyncFailed` 的错误；此后所有 `Append` 返回 `ErrUnusable`，序号不推进。
- 状态校验失败（重复/跳号/编码超限等）不属于 I/O 失败，不设置 `failed`，实例可继续使用正确序号追加。
- `Close` 在失败状态下仍可正常幂等关闭并释放锁；失败后由调用方重建实例/重启恢复。若写入失败留下部分尾部字节，下次 `Open` 按尾部半写规则截断到最后完整记录；若写入成功但 fsync 失败，完整记录可能已落盘（未被确认），重开时会被完整扫描到——这正是 WAL 恢复语义，调用方不得依赖失败调用的序号推进。

---

## 9. 测试覆盖与结果

### 9.1 需求 23 项与测试对应

| # | 测试要求 | 测试函数/子测试 |
|---|---|---|
| 1 | 创建新 WAL | `TestOpenCreatesNewWAL` |
| 2 | 追加一条记录 | `TestAppendSingleAndMultipleAndReopen`（首条记录后校验文件头魔数/序号与文件大小） |
| 3 | 连续追加多条记录 | `TestAppendSingleAndMultipleAndReopen` |
| 4 | 重开文件并读取全部记录 | `TestAppendSingleAndMultipleAndReopen`、`assertDiskFile` 逐帧校验磁盘内容 |
| 5 | EventBatch 完整往返序列化 | `TestPayloadRoundTripFullBatch`、`TestFullEventBatchRoundTripPreservesPrecisionAndIdempotency`（7 类事件全部字段） |
| 6 | 定点价格和数量精度保持不变 | `TestFullEventBatchRoundTripPreservesPrecisionAndIdempotency`（`2^53+1`/`2^53+3` 与磁盘原始 JSON 数字文本精确匹配） |
| 7 | IdempotencyResult 完整保留 | 同上（含 `RequestHash`、`MatchesSummary`、`ExpiresAt`、序号、摘要指针） |
| 8 | WALSequence 连续性校验 | `TestAppendRejectsDuplicateAndGapSequences`、`TestScanRejectsSequenceGapAndDuplicate`、`TestOpenRejectsCorruptedRecords/header_payload_sequence_mismatch` |
| 9 | WALSequence 重复拒绝 | `TestAppendRejectsDuplicateAndGapSequences`、`TestScanRejectsSequenceGapAndDuplicate/duplicate` |
| 10 | WALSequence 跳号拒绝 | `TestAppendRejectsDuplicateAndGapSequences`、`TestScanRejectsSequenceGapAndDuplicate/gap` |
| 11 | Magic 错误 | `TestDecodeHeaderValidation/magic`、`TestOpenRejectsCorruptedRecords/magic` |
| 12 | Version 错误 | `TestDecodeHeaderValidation/version`、`TestOpenRejectsCorruptedRecords/version` |
| 13 | CRC32 错误 | `TestDecodeHeaderValidation`（帧头字段）、`TestOpenRejectsCorruptedRecords/crc32`、`TestMiddleRecordCorruptionRejectedAndNotTruncated` |
| 14 | Payload 非法 | `TestDecodePayloadRejectsInvalid`、`TestPayloadEncodeRejectsInvalid`、`TestOpenRejectsCorruptedRecords/invalid_payload` |
| 15 | Payload 超长 | `TestPayloadEncodeRejectsInvalid`、`TestAppendRejectsOversizedPayload`、`TestOpenRejectsCorruptedRecords/payload_too_large` |
| 16 | 尾部半帧头恢复 | `TestOpenRecoversPartialTailHeaderAndPayload/partial_header`、`/only_partial_header_truncated_to_empty`、`/invalid_partial_header_rejected` |
| 17 | 尾部半 Payload 恢复 | `TestOpenRecoversPartialTailHeaderAndPayload/partial_payload` |
| 18 | 中间记录损坏拒绝 | `TestMiddleRecordCorruptionRejectedAndNotTruncated`（3 条记录损坏中间 CRC，验证拒绝且文件字节/长度完全不变）、`TestOpenRejectsCorruptedRecords` 各子测试 |
| 19 | 两个实例同时打开同一 WAL 互斥 | `TestSingleInstanceLockMutualExclusion`（第二次 Open 返回 `ErrLocked`，Close 后可重新打开） |
| 20 | Append 写入失败后不可继续写入 | `TestAppendFailureMakesInstanceUnusable/write_failure`、`/fsync_failure`、`/partial_write_failure_recovers_tail` |
| 21 | Close 幂等 | `TestCloseIsIdempotentAndReleasesResources`（两次 Close，之后 Append/ReadAll/Scan 返回 `ErrClosed`，锁可重新获取） |
| 22 | 空文件恢复 | `TestOpenEmptyExistingFileRecovery`、`TestOpenCreatesNewWAL` |
| 23 | 多次重启后序号连续 | `TestMultipleRestartsMaintainContinuousSequence`（5 次重启连续追加并校验磁盘帧） |

补充测试：`TestFrameLayoutAndCRC`（逐字节验证大端布局与 CRC 覆盖范围）、`TestValidatePartialHeader`、`TestConcurrentAppendIsSerialized`。

### 9.2 验收命令结果

```
$ go test -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	0.006s
ok  	github.com/cloakscn/crypto-exchange/domain	0.006s
ok  	github.com/cloakscn/crypto-exchange/engine	0.020s
ok  	github.com/cloakscn/crypto-exchange/orderbook	10.031s
ok  	github.com/cloakscn/crypto-exchange/wal	0.125s

$ go test -race -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	1.027s
ok  	github.com/cloakscn/crypto-exchange/domain	1.030s
ok  	github.com/cloakscn/crypto-exchange/engine	1.084s
ok  	github.com/cloakscn/crypto-exchange/orderbook	11.056s
ok  	github.com/cloakscn/crypto-exchange/wal	1.252s

$ go vet ./...
（无输出，退出码 0）
```

阶段 1、2.3.1、2.3.2 原有测试全部继续通过，未删除/弱化旧测试。

---

## 10. 新增、修改文件清单

新增：

- `wal/codec.go`（326 行）
- `wal/wal.go`（388 行）
- `wal/lock_unix.go`（40 行）
- `wal/lock_other.go`（13 行）
- `wal/codec_test.go`（379 行）
- `wal/wal_test.go`（866 行）
- `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_3_WAL_V1.md`（本报告）

修改：无（本阶段未修改任何既有文件）。

---

## 11. Git 状态

```
## dev
 M engine/engine.go
 M main.go
?? docs/
?? domain/
?? engine/execution.go
?? engine/stage2_3_2_test.go
?? main_stage2_3_2_test.go
?? wal/
```
> [迁移注记 2026-12-24] 以上为迁移前真实命令输出原文，保留旧 `docs/` 路径；旧→新路径映射见 `.project-execution/stages/2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` §3.2 与 `DM-06`。

- 已跟踪文件改动 `engine/engine.go`、`main.go` 为 2.3.2 阶段遗留（`186 insertions(+), 121 deletions(-)`），本阶段未触碰；`domain/`、`engine/execution.go`、`engine/stage2_3_2_test.go`、`main_stage2_3_2_test.go`、`docs/` 为前序阶段未跟踪内容。
- 本阶段新增未跟踪目录 `wal/` 与报告 `docs/STAGE2_3_3_IMPLEMENTATION_REPORT.md`。
- 未修改 `CHANGELOG.md`、`go.mod`、`go.sum`；未提交、未推送、未部署。

---

## 12. 尚未解决的问题

1. **仅结构性半写自动截断**：为严格满足“中间的 CRC/帧头/Payload 损坏必须拒绝、不得误判尾部”，完整帧的 CRC 错误即使在文件末尾也按损坏拒绝；硬件级撕裂写若产生“长度完整但内容损坏”的尾部记录，需要人工介入，不会自动回退。若后续需要更宽松的尾部 CRC 回退策略，应作为显式配置/工具评审。
2. **轮转与 Snapshot 未实现**：当前为单文件单段，未实现按大小/序号轮转、目录级多段管理与快照触发回收；`codec.go` 与 `scanFile` 已分离帧编解码与文件扫描逻辑，便于后续扩展，但锁目前作用于单文件 `<path>.lock`，多段目录化后应改为目录级锁与段文件命名约定。
3. **非 Unix 平台锁**：Linux（及列出的 Unix/BSD 平台）支持 flock；其他平台返回 `ErrLockUnsupported`。若未来需要 Windows 支持需补充对应平台实现（仍须避免第三方依赖）。
4. **文件锁范围**：使用本地文件系统 advisory `flock`，NFS/SMB 等网络文件系统的并发锁语义不保证；不支持同一进程通过不同路径别名（如未规范化的符号链接）绕过锁。
5. **目录 fsync**：新增文件创建时已对父目录执行 `Sync`；锁文件本身创建不单独 fsync（锁文件非持久数据）。
6. **Engine 接入未做**：本阶段不接入 Engine；2.3.4 接入时需把 `Open/Append/ReadAll` 放进命令提交路径、落实 WAL Append/fsync 失败后的 Engine fail-stop、以及 WALSequence 恢复后的候选分配衔接。
7. **时间戳来源**：帧头 Timestamp 使用 Append 时墙钟时间，仅作记录写入时间，不参与顺序或恢复逻辑；Payload 内事件 `Timestamp`/`CreatedAt` 仍来自 EventBatch 本身，保持不变。
8. **JSON Payload 可读性与体积**：当前按事件结构体导出字段直接 JSON 编码（Go 导出字段名），尚未压缩/二进制化；单条上限 1 MiB，满足当前命令批次规模，未来事件体增大需评估上限与是否压缩。

**本阶段完成，等待审核；未进入阶段 2.3.4。**


---

## 文档整理后的阶段定位

本阶段只交付 WAL 基础设施，不等于 Engine 已完成持久化接入；2.3.4 才接入提交路径。轮转/自动 Snapshot 等限制仍然有效，不能由后续 Snapshot 功能推断已实现 WAL 轮转。

**证据边界：**本节仅为跨文档导航，不增加新的测试结果，不改变原报告记录的 Commit、测试命令、执行环境或历史 Git 状态。Stage 3 冻结文档定义后续设计，不证明 Stage 2 已实现资金账本能力。
