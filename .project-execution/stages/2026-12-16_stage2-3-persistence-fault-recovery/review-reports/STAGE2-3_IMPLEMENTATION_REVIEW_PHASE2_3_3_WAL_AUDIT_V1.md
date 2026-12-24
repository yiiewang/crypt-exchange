> **文档控制（Stage 2 文档整理副本）**  
> - 文档类型：Stage 2.3.3 WAL 专项审查报告。  
> - 证据边界：记录对 WAL 实现的独立审查证据。审查 PASS 不等同于真实断电、OS 崩溃或硬件缓存丢失已被验证。  
> - 结果口径：文中命令、环境、Commit、文件清单和测试结果属于历史记录；除非有本次重新执行证据，不得表述为当前工作区刚刚验证。PASS 仅表示报告明确列出的测试实际通过。  
> - 故障分类：未执行或无法模拟的故障必须保留 UNKNOWN / NOT COVERED；SIGKILL 不等于 OS 崩溃或真实断电；文件 Rename 成功不等于目录项持久化。  
> - 权威关系：后续专项审查报告用于交叉验证实施报告；Stage 3 六份冻结文档定义当前 Stage 3 设计约束，但不追溯改写 Stage 2 的历史事实。  
> - 阶段流转说明：文中“等待审核/不进入下一步骤”等表述仅记录该报告编写时的历史节点，不代表当前仍停留在该阶段；后续推进状态以文末跨文档定位及后续实施/审查报告为准。  


---

# crypt-exchange 阶段二 · 步骤 2.3.3 WAL 专项验收报告

> 日期：2026-12-17  
> 范围：仅对 `wal/` 进行代码审查与测试补充；未进入阶段 2.3.4；未接入 Engine；未修改 `domain/`、`engine/`、`main.go`、`orderbook/`、`go.mod`、`CHANGELOG.md`；未实现 Snapshot/Replay；未提交、未推送、未部署。

---

## 1. 验收结论汇总

| # | 检查内容 | 结论 | 检查依据（代码位置） |
|---|---|---|---|
| 1 | 32 字节帧头字段偏移、字节序、字段宽度一致 | **PASS** | `wal/codec.go:28-34`（常量）、`wal/codec.go:49-68`（显式写入偏移与大端编码）、`wal/codec.go:77-107`（显式大端解码）；`wal/codec_test.go:189` 逐字节验证 |
| 2 | CRC32 覆盖帧头前 28 字节及完整 Payload | **PASS** | `wal/codec.go:65-75`（写入时 `recordCRC(record[:HeaderSize-4], payload)` = `[0,28)` + payload）；`wal/wal.go:331-335`（读取时同样计算并比对） |
| 3 | PayloadLength 在分配内存前验证 | **PASS** | `wal/codec.go:94-97`（`decodeHeader` 校验 `PayloadLength > MaxPayloadLength` 返回 `ErrPayloadTooLarge`）；`wal/wal.go:313` 先解码帧头、`317-326` 校验剩余字节、`327` 才 `make([]byte, header.PayloadLength)` |
| 4 | 尾部不完整帧头/不完整 Payload 恢复 | **PASS** | `wal/wal.go:295-311`（`remaining < 32` + `validatePartialHeader`）、`wal/wal.go:317-326`（Payload 不足）、`wal/wal.go:369-374`（截断到最后完整记录末尾并 Sync）；`wal/codec.go:111-128` 半帧头前缀校验 |
| 5 | 中间记录 CRC 错误、非法帧头、序号断裂一律拒绝 | **PASS** | `wal/wal.go:313-358`（帧头、CRC、Payload、帧头/载荷序号一致、序列连续性）；任一错误直接返回，未到 `369-374` 不截断；`wal/wal_test.go:364`、`:439`、`:312` |
| 6 | Open 恢复后下一条 Append 使用正确 WALSequence | **PASS** | `wal/wal.go:125`（`lastSeq: res.lastSeq`）、`wal/wal.go:137-177`（`Append` 要求 `batch.WALSequence == lastSeq+1`）；尾部恢复后继续追加 seq3 测试及多次重启测试 |
| 7 | 部分写入和 fsync 失败后永久禁止继续 Append | **PASS** | `wal/wal.go:143-145`（`failed` 检查）、`167-175`（write/fsync 失败均置 `failed=true` 且后置 `lastSeq` 不更新）；`wal_test.go:832` 三个子测试 |
| 8 | 文件锁覆盖完整 WAL 生命周期，避免两个进程同时写入 | **PASS**（Linux） | `wal/wal.go:71-89`（数据文件打开/扫描前获取锁，Open 失败路径清理释放）、`wal/wal.go:228-249`（仅 Close 释放）；`wal/lock_unix.go:13-39`（`flock LOCK_EX|LOCK_NB`）；新增真实子进程互斥测试 `wal_test.go:732` |
| 9 | Close 幂等并正确释放锁 | **PASS** | `wal/wal.go:228-249`（`closed` 标志幂等，关闭数据文件、解锁、关闭锁文件，`errors.Join` 返回错误）；`wal_test.go:949`、`:797` |
| 10 | JSON EventBatch 往返完整保留定点整数和 IdempotencyResult | **PASS** | `wal/codec.go:149-241`（事件类型判别信封 + 全部导出字段）、`wal/codec.go:243-326`（解码到具体事件类型/整型字段）；`wal/codec_test.go:241`、`wal/wal_test.go:209`（`2^53+1`/`2^53+3` 与完整 `IdempotencyResult`） |

结论：**10 项检查全部 PASS**；未发现需要修改生产代码的问题。本次仅补充测试与审计报告。

---

## 2. 逐项检查详情

### 2.1 帧头布局（检查 1）

- `wal/codec.go:28-34`：`Magic="CXWL"`、`FormatVersion=1`、`RecordTypeEventBatch=1`、`HeaderSize=32`、`MaxPayloadLength=1<<20`。
- `wal/codec.go:56-66` 写入偏移：
  - `[0,4)` Magic 字节串；
  - `[4]` Version `uint8`；
  - `[5]` RecordType `uint8`；
  - `[6,8)` Flags `uint16` 大端（v1 写 0，解码要求 0）；
  - `[8,16)` WALSequence `uint64` 大端；
  - `[16,24)` Timestamp `int64` 大端（Unix 毫秒）；
  - `[24,28)` PayloadLength `uint32` 大端；
  - `[28,32)` CRC32 `uint32` 大端。
- `wal/codec.go:77-107` 读取端使用 `binary.BigEndian.Uint16/Uint32/Uint64` 显式解析，不依赖 struct 内存布局。
- `wal/codec_test.go:189 TestFrameLayoutAndCRC` 逐字节验证偏移、大端字节序列（`01 02 03 04 05 06 07 08`）、长度与解码一致性。

### 2.2 CRC32 覆盖范围（检查 2）

- 算法：`hash/crc32.NewIEEE()`（`wal/codec.go:70-75`）。
- 写入：`wal/codec.go:65` 对 `record[:28]`（Magic~PayloadLength）与完整 `payload` 计算 CRC 并写入 `[28,32)`。
- 读取：`wal/wal.go:331-335` 对 `headerBuf[:28]` 与读取到的完整 payload 重新计算并比较，不一致返回 `ErrCRCMismatch`。
- 覆盖范围明确为 **帧头前 28 字节 + 完整 Payload，不包含 CRC 字段自身**；测试验证 CRC 值及字段篡改。

### 2.3 PayloadLength 分配前校验（检查 3）

- 读取路径：`wal/wal.go:313` 调用 `decodeHeader(headerBuf)`；`wal/codec.go:94-97` 在返回帧头前检查 `payloadLen > MaxPayloadLength`，超限直接返回 `ErrPayloadTooLarge`，不会进入后续分配。
- `wal/wal.go:317-326` 在 `make` 前检查 `payloadLen > remaining - HeaderSize`（尾部半写或截断）；通过后才在 `wal/wal.go:327` 分配 `make([]byte, header.PayloadLength)`，分配上限被限制为 ≤ 1 MiB。
- 写入路径：`wal/codec.go:49-55`（`buildRecord`）及 `wal/codec.go:203-205`（`encodePayload` 后校验）均拒绝超过 1 MiB 的 Payload。
- 测试：`TestOpenRejectsCorruptedRecords/payload_too_large`（伪造帧头 `PayloadLength=MaxPayloadLength+1` 且无载荷，Open 返回 `ErrPayloadTooLarge`）、`TestAppendRejectsOversizedPayload`、`TestPayloadEncodeRejectsInvalid`。

### 2.4 尾部不完整帧头 / 不完整 Payload 恢复（检查 4）

- 文件尾部剩余 `<32` 字节：`wal/wal.go:295-311` 读取剩余字节，经 `validatePartialHeader` 校验已存在的 Magic/Version/RecordType/Flags 前缀合法后，记录 `validEnd` 与截断字节数；非法前缀（如 `"ZZ"`）返回损坏错误且不截断。
- 完整帧头但 Payload 字节不足：`wal/wal.go:317-326` 记录 `validEnd` 与截断字节数。
- 恢复：`wal/wal.go:369-374` 执行 `f.Truncate(res.validEnd)` + `f.Sync()`；`Open` 随后将 `lastSeq` 设为最后完整记录序号，`TailTruncatedBytes()` 暴露截断字节数。
- 验证场景：
  - 尾部半帧头（16 字节）与半 Payload；
  - 尾部只剩 1 字节（`rec[:1]`，Magic 首字节 `'C'`）；
  - 尾部只剩 31 字节帧头（`rec[:31]`）；
  - 尾部 Payload 缺少最后 1 字节（`rec[:len(rec)-1]`）；
  - 仅半帧头无完整记录（截断到 0，下一条从 seq=1 继续）；
  - 非法半帧头前缀（`"ZZ"`）拒绝且文件不变。
- 上述恢复后均验证文件大小回退到最后完整记录末尾、`ReadAll` 返回完整历史批次、下一次 `Append(seq=3)` 成功且重开文件帧序列连续。

### 2.5 中间损坏拒绝（检查 5）

- 完整帧必须通过：帧头字段（`wal/codec.go:77-107`）、PayloadLength 上限、CRC32（`wal/wal.go:331-335`）、Payload 解码与非法 JSON/未知事件类型（`wal/wal.go:336-339` + `wal/codec.go:243-326`）、帧头与 Payload `WALSequence` 一致（`wal/wal.go:340-343`）、文件内序号连续（`wal/wal.go:344-358`）。
- 任一失败直接从 `scanFile` 返回错误；截断逻辑只在循环结束且 `res.truncatedBytes > 0`（即明确的结构性尾部不足）时执行，因此完整的中间损坏帧绝不会被误判为尾部半写或截断。
- 测试证据：
  - `TestMiddleRecordCorruptionRejectedAndNotTruncated`：3 条有效记录中翻转第 2 条记录 CRC 覆盖范围内的字节；Open 返回 `ErrCRCMismatch`，且文件字节与长度完全未变；验证没有跳过损坏记录读取第 3 条。
  - `TestOpenRejectsCorruptedRecords/invalid_payload`：`valid1 + (合法帧头/CRC + 非法 JSON payload) + valid3`，Open 返回 `ErrInvalidPayload` 且文件未修改。
  - `TestOpenRejectsCorruptedRecords/magic/version/record_type/header_payload_sequence_mismatch/payload_too_large`：分别返回对应明确错误且文件不变。
  - `TestScanRejectsSequenceGapAndDuplicate`：中间跳号/重复均拒绝且文件不变。
- 注：完整帧 CRC 错误即使位于文件末尾也按损坏拒绝（严格区分结构性半写与 CRC 损坏），符合“不得将中间损坏误判为尾部半写”。

### 2.6 恢复后下一序号（检查 6）

- `wal/wal.go:125` 将扫描结果 `res.lastSeq` 写入实例 `lastSeq`；`wal/wal.go:148-158` 对 `batch.WALSequence` 与 `lastSeq == max`、`lastSeq+1` 比较，重复/倒退/跳号均拒绝。
- 测试：`TestOpenRecoversPartialTailHeaderAndPayload` 各恢复场景恢复后追加 seq=3 成功且磁盘序列连续；`TestCloseThenReopenContinuesAppend` 验证 Close/重开继续追加；`TestMultipleRestartsMaintainContinuousSequence` 验证 5 次重启连续 seq 1..5。

### 2.7 写入 / fsync 失败状态（检查 7）

- `wal/wal.go:137-145`：`Append` 入口检查 `closed` 与 `failed`，失败后直接返回 `ErrUnusable`。
- `wal/wal.go:167-171`：`writeAll` 返回任何错误（含短写/部分写后错误）即置 `failed=true` 并返回 `ErrWriteFailed`；`lastSeq` 仅在写入和 fsync 全部成功后才更新（`172-177`）。
- `wal/wal.go:172-175`：`syncFn` 返回错误即置 `failed=true` 并返回 `ErrSyncFailed`，不推进 `lastSeq`。
- 实例没有任何重置 `failed` 的路径；`Close` 不会清除后复用（且关闭后 `Append` 返回 `ErrClosed`）。
- 测试 `TestAppendFailureMakesInstanceUnusable`：
  - `write_failure`：注入 `writeFn` 立即返回错误，断言 `ErrWriteFailed`、序号不推进、文件大小不变、后续 Append 为 `ErrUnusable` 且不再写文件。
  - `partial_write_failure_recovers_tail`：注入 `writeFn` 将实际前半帧写入底层文件后返回错误，断言实例不可用、后续 Append 拒绝；重开后尾部半写被截断恢复，序号回到 1 并可继续追加 seq=2。
  - `fsync_failure`：注入 `syncFn` 返回错误，断言 `ErrSyncFailed`、`LastWALSequence` 不推进；后续两次 Append 均返回 `ErrUnusable` 且文件大小不再增长。

### 2.8 文件锁生命周期（检查 8）

- `wal/wal.go:71-85`：在打开/扫描数据文件之前打开 `<absPath>.lock` 并调用 `acquireLock`；获取失败立即关闭锁文件返回错误（`ErrLocked` 或平台/IO 错误）。
- `wal/wal.go:86-89, 114-118`：数据文件打开/目录同步/扫描任一失败均执行 `cleanupLock` 释放锁。
- `wal/wal.go:228-249`：锁一直持有到 `Close`，在关闭数据文件后 `releaseLock` 并关闭锁文件。
- `wal/lock_unix.go:13-39`：Linux/BSD/macOS 使用 `syscall.Flock(fd, LOCK_EX|LOCK_NB)` 非阻塞独占 advisory 锁，`EINTR` 重试，`EWOULDBLOCK/EAGAIN` 映射 `ErrLocked`；`wal/lock_other.go` 明确返回 `ErrLockUnsupported`。
- 测试：
  - 同进程不同打开实例：`TestSingleInstanceLockMutualExclusion`（第二个 Open 返回 `ErrLocked`，Close 后可重新打开）。
  - **两个独立进程**：新增 `TestWALLockHelperProcess` 子进程辅助（打开 WAL 并持有锁、写 ready 标记后阻塞读 stdin，父进程关闭 stdin 后 Close 退出）和 `TestLockAcrossProcesses`：父进程启动独立测试二进制子进程持有锁 → 父进程 `Open` 返回 `ErrLocked` → 通知子进程退出 → 父进程重新 `Open` 成功并追加 seq=1。

### 2.9 Close 幂等与资源释放（检查 9）

- `wal/wal.go:228-249`：`closed` 标志保证第二次 `Close` 直接返回 `nil`；首次依次关闭数据文件、`releaseLock`、关闭锁文件，使用 `errors.Join` 汇总错误。
- 测试：`TestCloseIsIdempotentAndReleasesResources`（两次 Close 均为 nil；之后 `Append/ReadAll/Scan` 返回 `ErrClosed`；重新 Open 可读历史）；`TestCloseThenReopenContinuesAppend`（Close 两次后重开并追加 seq=2，磁盘验证 2 条完整记录）；跨进程测试也验证子进程 Close 后锁释放。

### 2.10 JSON 往返完整性与定点精度（检查 10）

- `wal/codec.go:149-241`：`encodePayload` 将批次元数据、`Events` 顺序（每事件 `type` + `data`）与 `IdempotencyResult` 全量编码为 JSON；`data` 直接编码对应领域事件结构体全部导出字段；空事件/未知事件/nil 事件拒绝。
- `wal/codec.go:243-326`：`decodePayload` 按事件类型还原 7 类具体事件指针，保留 `EventBatch` 全部字段及 `IdempotencyResult`（含 `RequestHash [32]byte`、`MatchesSummary`、`ExpiresAt *int64` 等）；定点字段解码到 `int64/uint64` 整型，拒绝小数/非法字段类型，不经过 `float64`。
- 测试：`TestPayloadRoundTripFullBatch`、`TestFullEventBatchRoundTripPreservesPrecisionAndIdempotency`：使用 `PriceTicks=9007199254740993`（`2^53+1`）、`QtyUnits=9007199254740995`（`2^53+3`）及大 `OrderID/TradeID`、完整 `IdempotencyResult`（非空 `ExpiresAt`、两条 `MatchesSummary`、`RequestHash`）、全部 7 类事件；重开文件读取后 `reflect.DeepEqual` 全等，并验证磁盘原始 JSON 文本含精确十进制整数串。`TestDecodePayloadRejectsInvalid` 验证空/非法 JSON/未知事件/缺失 data/浮点字段均返回 `ErrInvalidPayload`。

---

## 3. 重点故障测试与故障注入方式

| 故障场景 | 测试 | 注入/构造方式 | 结果 |
|---|---|---|---|
| Append 写入部分帧后失败 | `TestAppendFailureMakesInstanceUnusable/partial_write_failure_recovers_tail`（`wal_test.go:876`） | 通过包内未导出字段 `writeFn` 注入：将记录前一半字节真实写入底层文件后返回错误；后续 Append 再验证 `ErrUnusable` | PASS（写失败实例永久不可写；重开按尾部半写截断恢复） |
| fsync 返回错误 | `/fsync_failure`（`wal_test.go:916`） | 注入 `syncFn` 返回 `errors.New("injected fsync failure")` | PASS（`ErrSyncFailed`、序号不推进、后续 Append `ErrUnusable`） |
| 尾部只剩 1 字节 | `TestOpenRecoversPartialTailHeaderAndPayload/one_byte_tail`（`wal_test.go:676`） | 在有效文件末尾追加下一条有效记录的 `rec[:1]`（`'C'`） | PASS（截断 1 字节，恢复 seq=2，继续追加 seq=3） |
| 尾部只剩 31 字节帧头 | `/31_byte_header_tail`（`wal_test.go:679`） | 追加下一条有效记录的 `rec[:31]`（`HeaderSize-1`） | PASS（截断 31 字节，恢复 seq=2，继续追加 seq=3） |
| 尾部 Payload 缺少最后 1 字节 | `/payload_missing_last_byte`（`wal_test.go:682`） | 追加下一条有效记录的 `rec[:len(rec)-1]` | PASS（结构不足判尾部半写，截断恢复，继续追加 seq=3） |
| 中间记录 CRC 损坏 | `TestMiddleRecordCorruptionRejectedAndNotTruncated`（`wal_test.go:439`） | 3 条记录中翻转第 2 条记录 CRC 覆盖区域内 1 字节，保留第 3 条有效记录 | PASS（`ErrCRCMismatch`，文件字节/长度完全不变，不截断、不跳过） |
| 中间记录 Payload 非法 | `TestOpenRejectsCorruptedRecords/invalid_payload`（`wal_test.go:364`） | 用 `buildRecord` 构造合法帧头与 CRC 但 payload 为非法 JSON（字段类型错误）的记录，夹在两条有效记录之间 | PASS（`ErrInvalidPayload`，文件不变） |
| WALSequence 跳号 | `TestAppendRejectsDuplicateAndGapSequences`（`wal_test.go:272`）、`TestScanRejectsSequenceGapAndDuplicate/gap`（`wal_test.go:312`） | Append 传入 seq=3（当前 last=1）；磁盘构造 seq=1 + seq=3 原始记录 | PASS（`ErrSequenceGap`，不写/不改文件） |
| 两个独立进程争抢同一 WAL 文件锁 | `TestLockAcrossProcesses`（`wal_test.go:732`）+ `TestWALLockHelperProcess`（`wal_test.go:709`） | `exec.Command(os.Args[0], "-test.run=^TestWALLockHelperProcess$")` 启动独立测试进程，子进程真实 `Open` 持锁并写 ready 文件；父进程尝试 `Open` | PASS（父进程返回 `ErrLocked`；子进程关闭后父进程可重新 Open 并追加） |
| Close 后重新 Open 继续追加 | `TestCloseThenReopenContinuesAppend`（`wal_test.go:797`） | 正常 Open/Append seq=1/Close 两次/Open/Append seq=2/Close/Open/ReadAll + 磁盘帧校验 | PASS（seq 连续 1→2，磁盘 2 条完整记录） |

---

## 4. 测试补充分类与结果

### 4.1 本次修改

- 仅修改 `wal/wal_test.go`：新增 `TestLockAcrossProcesses`、`TestWALLockHelperProcess`、`TestCloseThenReopenContinuesAppend`，在 `TestOpenRecoversPartialTailHeaderAndPayload` 下新增 `one_byte_tail`、`31_byte_header_tail`、`payload_missing_last_byte` 子测试及对应的尾部截断/续写/磁盘断言逻辑；新增 `os/exec`、`time` 导入。
- **未修改任何生产代码**：`wal/codec.go`、`wal/wal.go`、`wal/lock_unix.go`、`wal/lock_other.go` 均保持原样；未改 `domain/`、`engine/`、`main.go`、`orderbook/`、`go.mod`、`CHANGELOG.md`。

### 4.2 验收命令输出

```
$ go test -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	0.006s
ok  	github.com/cloakscn/crypto-exchange/domain	0.006s
ok  	github.com/cloakscn/crypto-exchange/engine	0.021s
ok  	github.com/cloakscn/crypto-exchange/orderbook	10.031s
ok  	github.com/cloakscn/crypto-exchange/wal	0.207s

$ go test -race -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	1.026s
ok  	github.com/cloakscn/crypto-exchange/domain	1.031s
ok  	github.com/cloakscn/crypto-exchange/engine	1.086s
ok  	github.com/cloakscn/crypto-exchange/orderbook	11.063s
ok  	github.com/cloakscn/crypto-exchange/wal	2.318s

$ go vet ./...
（无输出，退出码 0）
```

全部既有测试（阶段 1、2.3.1、2.3.2）与 WAL 测试（含新增子进程锁测试、精确尾字节测试）通过。

---

## 5. 未解决风险

1. **完整帧尾部 CRC 损坏不自动截断**：当前严格区分结构性半写与完整帧损坏；若掉电导致尾部记录长度完整但内容/CRC 损坏，`Open` 会拒绝启动而不自动回退（需人工介入）。这是为满足“不得将中间损坏误判为尾部半写”的有意取舍。
2. **锁的平台与文件系统范围**：Linux/Unix 使用 advisory `flock`，仅在支持 flock 的本地文件系统上保证互斥；非 Unix 平台返回 `ErrLockUnsupported`；网络文件系统（NFS/SMB）及符号链接路径别名不在保证范围。
3. **锁粒度**：当前锁文件为 `<wal-path>.lock`（单文件段）；未来实现多段轮转时需改为目录级锁并协调段文件。
4. **未实现特性**：轮转、Snapshot、Replay、Engine 集成均未实现（按阶段边界）。
5. **JSON 体积/可读性取舍**：事件 payload 使用导出字段名 JSON（未压缩/未二进制化），上限 1 MiB；极大批次需评估上限。
6. **失败写入但 fsync 前落盘**：写入成功、fsync 失败的记录可能已存在于文件内容中（实例已标记不可用、序号未推进），重开时会被完整扫描读取；调用方需按 WAL 持久化语义处理，不得使用失败调用结果。

---

## 6. Git 状态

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

- `engine/engine.go`、`main.go` 的已跟踪修改为 2.3.2 阶段遗留（`186 insertions(+), 121 deletions(-)`），本阶段/本次审计未触碰。
- `wal/` 为未跟踪目录（本次仅修改其内 `wal_test.go`，生产文件未改）；`docs/` 为未跟踪目录，本报告新增为 `docs/STAGE2_3_3_AUDIT_REPORT.md`。
- 未修改 `CHANGELOG.md`、`go.mod`、`go.sum`；未提交、未推送、未部署。

**专项验收完成，等待审核；不进入阶段 2.3.4。**


---

## 文档整理后的阶段定位

本报告审查 WAL 文件层，不证明 Engine 提交协议、Snapshot 或真实断电安全。应与 2.3.3 实施报告和 2.3.4 Engine 接入审查合并理解；未覆盖的 OS/硬件故障仍为 UNKNOWN/NOT COVERED。

**证据边界：**本节仅为跨文档导航，不增加新的测试结果，不改变原报告记录的 Commit、测试命令、执行环境或历史 Git 状态。Stage 3 冻结文档定义后续设计，不证明 Stage 2 已实现资金账本能力。
