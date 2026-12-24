> **文档控制（Stage 2 文档整理副本）**  
> - 文档类型：Stage 2.3.5 专项审查报告。  
> - 证据边界：记录 Snapshot 与恢复的独立审查证据；SIGKILL 只证明进程强制终止路径，不证明 OS 崩溃或真实断电。  
> - 结果口径：文中命令、环境、Commit、文件清单和测试结果属于历史记录；除非有本次重新执行证据，不得表述为当前工作区刚刚验证。PASS 仅表示报告明确列出的测试实际通过。  
> - 故障分类：未执行或无法模拟的故障必须保留 UNKNOWN / NOT COVERED；SIGKILL 不等于 OS 崩溃或真实断电；文件 Rename 成功不等于目录项持久化。  
> - 权威关系：后续专项审查报告用于交叉验证实施报告；Stage 3 六份冻结文档定义当前 Stage 3 设计约束，但不追溯改写 Stage 2 的历史事实。  
> - 阶段流转说明：文中“等待审核/不进入下一步骤”等表述仅记录该报告编写时的历史节点，不代表当前仍停留在该阶段；后续推进状态以文末跨文档定位及后续实施/审查报告为准。  


---

# crypt-exchange 阶段二 · 步骤 2.3.5 专项验收报告

> 日期：2026-12-17  
> 范围：仅对阶段 2.3.5 Snapshot 与启动恢复优化进行专项代码审查、必要修复与测试补充；未进入阶段 2.3.6；未提交、未推送、未部署。

---

## 0. 验收结论总览与本次修复

| 检查领域 | 结论 | 说明 |
|---|---|---|
| 1. Snapshot 状态完整性 | **PASS** | 字段完整、引用关系重建正确、不变量校验在发布前执行 |
| 2. 文件格式 | **PASS** | 16B 大端头/CRC/长度保护/全部损坏场景拒绝 |
| 3. 原子保存 | **PASS** | 同目录临时文件、短写循环、fsync→close→rename→dir fsync 顺序正确；失败语义明确区分 |
| 4. 并发一致性 | **PASS（修复后）** | 审查发现并发 `SaveSnapshot` 捕获状态早于 `snapshotMu` 加锁，可能导致旧状态覆盖新 Snapshot；已修复并补充测试 |
| 5. WAL 恢复 | **PASS** | Snapshot 缺失/存在/边界异常/损坏/锁释放全部符合要求；补充 `ReadFrom` 验证整个 WAL 的测试 |
| 6. 故障注入 | **PASS** | 全部要求场景均有可控注入测试（新增创建失败/短写/close 失败/并发保存/ReadFrom 中间损坏） |
| 7. 测试与文档 | **PASS** | 4 个图全部为 Mermaid；全量测试/竞态/vet 通过 |

**本次审查发现并修复的 1 个生产代码问题**：`engine/snapshot.go` 中 `Engine.SaveSnapshot()` 原实现先 `e.state.Load()` 捕获状态再加 `snapshotMu`，两个并发保存中先捕获旧状态的后执行可能覆盖较新 Snapshot。修复为 **先加 `snapshotMu` 锁，再检查关闭并捕获当前已发布状态**，使捕获与写入整体串行、后进入者捕获更新状态；同时抽取 `writeFull` 明确处理短写。新增 `TestConcurrentSaveSnapshotSerializedAndNewestWins`、`TestSnapshotWriteFullHandlesShortWrites` 等测试验证。其余生产行为经审查未发现问题。

本次改动清单：

- 生产代码：`engine/snapshot.go`（修复 `SaveSnapshot` 并发捕获顺序，抽取 `writeFull`）
- 测试：`engine/snapshot_test.go`（新增短写/创建失败/close 失败/并发 SaveSnapshot/保存失败不影响交易测试）、`wal/wal_test.go`（新增 `TestReadFromValidatesWholeWALBeforeStartSequence`）
- 文档：`.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_5_SNAPSHOT_RECOVERY_V1.md`（同步修正保存流程描述）、新增 `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/review-reports/STAGE2-3_IMPLEMENTATION_REVIEW_PHASE2_3_5_SNAPSHOT_RECOVERY_AUDIT_V1.md`

其余限制未发现需要修改之处；未修改 `domain/`、`orderbook/`、`go.mod`、HTTP API、WAL 帧格式。

---

## 1. Snapshot 状态完整性

| 检查项 | 结论 | 代码位置与验证 |
|---|---|---|
| MarketSpecs 完整保存 | **PASS** | `snapshotPayload.MarketSpecs map[string]domain.MarketSpec`（`engine/snapshot.go`）编码时复制全部 market/spec，解码重建后 `ValidateInvariants` 校验；启动时校验快照规格与 Engine 配置一致（`marketSpecsEqual`）；`TestSnapshotFullStateRestoresOrdersTradesIdempotencyAndMultiMarket` 验证 ETH/BTC 两市场不同规格完整保留。 |
| Orders、Trades 完整保存 | **PASS** | `snapshotOrder` 包含除契约指针 `Limit` 外全部 17 个订单字段；`snapshotTrade` 包含全部 13 个 Trade 字段；测试覆盖 NEW/OPEN/PARTIALLY_FILLED/FILLED/CANCELED/REJECTED 相关字段（部分成交、完全成交、撤单、多市场、Trade 全字段）并与原状态 `reflect.DeepEqual`。 |
| Order.Limit 与 Limit.Orders 重建为同一组对象引用 | **PASS** | 解码时先建立 `orders` map，再按 `orderbooks[].asks/bids[].orderIds` 顺序构建 `Limit` 并把同一 `*Order` 指针挂入 `Limit.Orders` 且设置 `order.Limit = limit`（`decodeSnapshotPayload`）；同一订单被多档位引用会返回 `ErrSnapshotInvalidPayload`；`ValidateInvariants` 校验所有 `Limit != nil`/在簿订单指针归属与映射一致。 |
| AskLimits、BidLimits、asks、bids 索引关系一致 | **PASS** | 解码重建 `Orderbook` 的 `Asks/Bids` 切片与 `AskLimits/BidLimits` 映射，保持档位顺序；`ValidateInvariants/validateBookInvariants` 校验切片顺序（asks 升序/bids 降序）、映射指针身份、无重复/悬空档位、空档位检查；测试 `orders[1].Limit`、`orders[3].Limit` 与档位 `TotalVolume` 恢复且不变量通过。 |
| Limit.TotalVolume 与订单剩余量一致 | **PASS** | 档位 `TotalVolume` 保存并恢复；`ValidateInvariants` 在加载时强制校验 `TotalVolume == Σ Limit.Orders[i].RemainingSize` 且 Order.FilledSize 与 Trade 汇总一致；测试含部分成交后 `TotalVolume=6`、`BTC` 档位 `TotalVolume=200`。 |
| 所有 ID 和序号游标完整保存 | **PASS** | `snapshotPayload` 保存 `LastAppliedWALSequence`、`LastAppliedCommandSequence`、`LastAppliedEventSequence`、`NextOrderID`、`NextTradeID`、`LastPlacementSeq`；每订单 `PlacementSeq` 完整保存；测试快照权限与重启后继续下单/成交验证 OrderID/TradeID/PlacementSeq/EventSequence/WALSequence/CommandSequence 连续。 |
| IdempotencyIndex 完整恢复 | **PASS** | 按 `(ClientID,Scope,Key)` 排序保存每项 `Key` 与完整 `domain.IdempotencyResult`；解码检查空 key/重复 key，重建 map；`ValidateInvariants` 校验键一致、状态/范围/序号与 OrderID 存在；测试 3 个作用域（limit/market/cancel）完整恢复。 |
| 原始响应及 MatchesSummary 完整恢复 | **PASS** | `IdempotencyResult` 直接序列化全部字段（`OriginalResponseSummary`、`MatchesSummary`、`RequestHash [32]byte`、`ExpiresAt *int64`、`RetentionPolicy`、`SchemaVersion` 等）；测试校验重启后 `LookupIdempotency` 中 HTTPStatus/Outcome/Message、MatchesSummary、RequestHash 完整保留，且幂等重放返回原 Matches/元数据。 |
| ValidateInvariants 在发布恢复状态之前执行 | **PASS** | `decodeSnapshotPayload` 构造 `StateStore` 后立即调用 `state.ValidateInvariants()`，失败返回 `ErrSnapshotInvalidState`；`newEngineWithWAL` 在全部恢复和 `replayWALFrom` 成功后才创建 Engine、`e.state.Store(state)` 并启动 goroutine；启动失败不返回 Engine。 |

**结论：PASS。**

---

## 2. 文件格式

| 检查项 | 结论 | 依据/测试 |
|---|---|---|
| 16B 文件头偏移与宽度 | **PASS** | `engine/snapshot.go` 常量与 `buildSnapshotRecord`/`loadSnapshot`：`[0,4)` Magic、`[4]` SnapshotVersion、`[5]` SchemaVersion、`[6,8)` Flags uint16、`[8,12)` PayloadLength uint32、`[12,16)` CRC32 uint32，共 16 字节。 |
| 大端编码 | **PASS** | Flags/PayloadLength/CRC 均使用 `binary.BigEndian.PutUint32/Uint16` 写入与 `BigEndian.Uint*` 读取；无 struct 内存布局直接写盘。 |
| Magic、SnapshotVersion、SchemaVersion、Flags | **PASS** | Magic `"CXSN"`；v1 版本/schema 必须分别等于 `SnapshotFormatVersion=1` 与 `domain.SchemaVersionV1=1`；Flags 必须为 0；payload JSON 内 `snapshotVersion`/`schemaVersion` 也独立校验。 |
| PayloadLength 与 CRC32 覆盖范围 | **PASS** | `buildSnapshotRecord` 对 header `[0,12)` + 完整 payload 计算 IEEE CRC32 写入 `[12,16)`；`loadSnapshot` 重新计算比对，不一致返回 `ErrSnapshotCRCMismatch`。 |
| 最大 Payload 长度在分配内存前校验 | **PASS** | `loadSnapshot` 先 `Stat`：`size > MaxSnapshotFileSize` 直接拒绝；`size < 16` 拒绝；读取 16B 头后校验 `payloadLen > MaxSnapshotPayloadSize` 返回 `ErrSnapshotTooLarge`，校验精确文件长度后才 `make([]byte, payloadLen)`；`encodeSnapshotPayload` 超限返回 `ErrSnapshotTooLarge`。 |
| 损坏、截断、超长、未知版本、非法 JSON 全部拒绝 | **PASS** | `TestSnapshotFileValidationErrors` 覆盖 CRC/魔数/头 version/头 schema/payload version/payload schema/截断 1 字节/尾随字节/短于头/`payload_length_too_large`/超大稀疏文件/非法 JSON/无效状态（`NextOrderID=0`）；均返回对应明确 sentinel error 且启动失败、文件不被修改、WAL 锁释放。 |

**结论：PASS。**

---

## 3. 原子保存

| 检查项 | 结论 | 依据/测试 |
|---|---|---|
| 临时文件与正式 Snapshot 同一目录 | **PASS** | `saveSnapshotFile`: `hooks.createTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")`；默认 `os.CreateTemp`，同目录同文件系统。 |
| 完整处理短写 | **PASS** | 默认 `writeFile` 调用 `writeFull(w, data)` 循环写直到写完；`n==0 && err==nil` 返回 `io.ErrShortWrite`；新增 `TestSnapshotWriteFullHandlesShortWrites` 使用每次最多写 3 字节的 writer 验证完整拼接、零写返回 `io.ErrShortWrite`、写错误透传；`TestSnapshotSaveFailureAtomicityAndCleanup/temp_short_write_failure` 验证部分写后失败清理临时文件且旧 Snapshot 不变。 |
| 文件 fsync 在 rename 之前 | **PASS** | `saveSnapshotFile` 顺序：writeFile → syncFile → closeFile → rename → syncDir；不可颠倒。测试 `fsync_failure` 验证失败时无 rename、旧 Snapshot 字节不变。 |
| close 错误被处理 | **PASS** | `closeFile` 错误返回 `close temporary snapshot`，关闭后不执行 rename 并清理临时文件；新增 `TestSnapshotSaveFailureAtomicityAndCleanup/close_failure` 验证返回注入错误、旧 Snapshot 不变、无临时文件残留。 |
| rename 原子替换 | **PASS** | 使用 `hooks.rename` 默认 `os.Rename(tmpPath, path)`；不直接写正式文件；`rename_failure` 验证 rename 失败时旧 Snapshot 字节不变、临时文件清理。 |
| 父目录 fsync 是否执行 | **PASS** | rename 成功后调用 `hooks.syncDir(dir)`（默认打开目录 `Sync` 后关闭并合并错误）；`parent_dir_sync_failure` 验证返回注入错误。 |
| A. rename 前失败：旧 Snapshot 保持不变 | **PASS** | `create_temp_failure`、`temp_write_failure`、`temp_short_write_failure`、`fsync_failure`、`close_failure`、`rename_failure` 均断言旧 Snapshot 字节与加载内容完全不变、无 `.tmp-` 残留、Engine 未被 fail-stop。 |
| B. rename 成功但父目录 fsync 失败：明确当前文件状态与恢复策略 | **PASS** | `saveSnapshotFile` 在 rename 后 syncDir 失败返回错误（不报告成功）；`parent_dir_sync_failure` 验证此时正式 Snapshot 已被原子替换为新状态（`loadSnapshot` 与之相等），实现报告 §3、§10 明确说明“无法回滚、当前文件为新 Snapshot、返回错误不报告成功”的恢复策略；错误不会被静默忽略。 |

**结论：PASS。**

---

## 4. 并发一致性

| 检查项 | 结论 | 依据/测试 |
|---|---|---|
| SaveSnapshot 捕获不可变 StateStore | **PASS** | `Engine.state` 为 `atomic.Pointer[domain.StateStore]`，`ApplyBatch` 克隆后原子发布；`SaveSnapshot` 调用 `e.state.Load()` 获取不可变状态并序列化，不修改状态。 |
| 捕获状态对应明确 WALSequence | **PASS** | 状态中 `LastAppliedWALSequence` 随 WAL fsync+Apply+Store 同步推进；Snapshot 保存该值；`TestSnapshotSaveConcurrentWithWrites` 验证阻塞保存期间并发写入后，Snapshot 内 `LastAppliedWALSequence` 等于捕获时值，WAL 后续记录在重启时补放。 |
| 保存期间 Engine 可继续写入 | **PASS** | `SaveSnapshot` 使用独立 `snapshotMu` 写文件，不持有 Engine 命令队列锁、不阻塞 `run` goroutine；`TestSnapshotSaveConcurrentWithWrites` 中 hook 阻塞 Snapshot 写入时并发 6 条写命令全部成功完成（未超时），且未影响快照内容。 |
| 两次并发 SaveSnapshot 串行化 | **PASS（修复后）** | **审查发现原实现先 `state.Load()` 后 `snapshotMu.Lock()`**，并发调用可能出现先捕获旧状态后执行覆盖新状态。已修复为 `snapshotMu.Lock()` 之后再检查关闭与 `state.Load()`（`engine/snapshot.go:171`）。新增 `TestConcurrentSaveSnapshotSerializedAndNewestWins`：第一保存写入被 hook 阻塞时启动第二保存，验证同时写入数 `maxActive==1`、第二保存不会与第一并发写入；释放后最终 Snapshot 为最新状态。 |
| 较旧 Snapshot 不可能覆盖较新 Snapshot | **PASS（修复后）** | 修复后状态捕获在 `snapshotMu` 内，锁内 `state.Load()` 获取的状态单调递增（Engine 发布只前进），后续保存必然使用不旧于前一次的状态；并发测试验证最终文件等于最新 state（含第二订单）。 |
| Snapshot 保存失败不影响已成功提交的交易 | **PASS** | `SaveSnapshot` 失败仅返回错误、不修改 Engine state/WAL、不触发 fail-stop；新增 `TestSnapshotSaveFailureDoesNotAffectCommittedTrades`：保存失败后成功提交市价成交生成 Trade，状态/WAL 正常，恢复默认 hook 后再次保存成功并重启恢复一致；原 `TestSnapshotSaveFailureAtomicityAndCleanup` 也断言 `eng.Failure()==nil`。 |

**结论：PASS（已修复并发捕获顺序缺陷并补齐测试）。**

---

## 5. WAL 恢复

| 检查项 | 结论 | 依据/测试 |
|---|---|---|
| Snapshot 缺失时全量 Replay | **PASS** | `loadStartupState` 对 `os.ErrNotExist` 返回空 StateStore、`snapshotSeq=0`；`replayWALFrom` 调用 `ReadFrom(1)` 重放全部 WAL；`TestSnapshotMissingFullReplay` 覆盖从未保存 Snapshot 及删除已有 Snapshot 两种场景，状态与原始一致且启动不会自动创建 Snapshot。 |
| Snapshot 存在时从 SnapshotSequence+1 Replay | **PASS** | `replayWALFrom` 当 `snapshotSeq < lastWAL` 调用 `w.ReadFrom(snapshotSeq + 1)`；`TestSnapshotAppendWALAfterSnapshotAndRestart` 在 seq=1 保存 Snapshot 后追加 seq=2/3，重启校验 Snapshot 文件仍为 seq=1 且最终状态等于追加后状态；`TestSnapshotFullState...` 通过篡改 Snapshot 前 WAL 记录证明启动确实未重放旧记录而使用 Snapshot。 |
| ReadFrom 仍验证整个 WAL 的 CRC、帧格式和序号连续性 | **PASS** | `wal/wal.go:ReadFrom` 复用 `scanFile` 从头顺序扫描全部记录（校验 Magic/Version/Type/Flags、CRC、JSON、序号从 1 连续），仅过滤返回 `WALSequence >= startSeq`；新增 `TestReadFromValidatesWholeWALBeforeStartSequence`：打开 WAL 写入 seq1..3 后篡改中间 seq2 记录的 CRC/魔数，调用 `ReadFrom(3)` 仍返回 `ErrCRCMismatch`/`ErrInvalidMagic`（不跳过旧记录），`ReadAll` 同样报错。 |
| SnapshotSequence 等于 WAL 最新序号时正确恢复 | **PASS** | `replayWALFrom` 在 `snapshotSeq == lastWAL` 时跳过 `ReadFrom`，校验 `state.LastAppliedWALSequence == lastWAL`；`TestSnapshotFullState...`（Snapshot seq=8=WAL last，且旧 WAL 被篡改不可 Apply）成功恢复快照状态；`TestSnapshotEmptyStateSaveAndLoad` 覆盖空状态。 |
| SnapshotSequence 超过 WAL 最新序号时启动失败 | **PASS** | `loadStartupState` 返回 `ErrSnapshotWALSequenceAhead`；`TestSnapshotWALBoundaryFailures/snapshot_wal_sequence_ahead_of_wal` 验证截短 WAL 后启动失败、返回 nil Engine、Snapshot 不变、WAL 锁释放。 |
| Snapshot 后 WAL 记录缺失或断号时启动失败 | **PASS** | `TestSnapshotWALBoundaryFailures/wal_sequence_gap_after_snapshot`（seq1→3 断号返回 `wal.ErrSequenceGap`）、`/replay_apply_failure_after_snapshot`（结构合法但 CommandSequence 断裂导致 Replay Apply 失败返回 `ErrInternalState` 包装）；均不进入 Ready、锁释放、Snapshot 不变。 |
| Snapshot 损坏时不得静默创建空状态 | **PASS** | `loadStartupState` 对除 `os.ErrNotExist` 外所有加载错误直接返回；`TestSnapshotFileValidationErrors` 与 `TestSnapshotCorruptionRecoveryPolicyAndFullReplayFallback` 验证 CRC 损坏等明确失败、不创建 Engine、不修改文件、不空状态继续；报告记录策略：默认 fail-fast，仅人工显式移除损坏 Snapshot 后允许全量 WAL Replay（测试验证）。 |
| 恢复失败时正确释放 WAL 锁 | **PASS** | `newEngineWithWAL` 在 `loadStartupState` 或 `replayWALFrom` 失败路径均调用 `w.Close()` 并合并关闭错误；各 Snapshot 错误/序号异常测试均通过 `wal.Open(walPath)` 再次打开（成功或返回预期 WAL 错误而非 `ErrLocked`）验证锁已释放。 |

**结论：PASS。**

---

## 6. 故障注入覆盖

所有注入可控，不依赖偶然磁盘故障：

| 故障场景 | 测试与注入方法 | 结果 |
|---|---|---|
| 临时文件创建失败 | `TestSnapshotSaveFailureAtomicityAndCleanup/create_temp_failure`：`hooks.createTemp` 返回注入错误 | PASS（返回错误、旧 Snapshot 不变、无 temp 残留） |
| 临时文件短写 | `TestSnapshotWriteFullHandlesShortWrites`（短写 writer 验证 `writeFull` 循环/零写 `ErrShortWrite`/错误透传）+ `TestSnapshotSaveFailureAtomicityAndCleanup/temp_short_write_failure`（真实临时文件写入半数据后失败） | PASS（无数据丢失逻辑；失败清理 temp，旧 Snapshot 不变） |
| 文件 fsync 失败 | `TestSnapshotSaveFailureAtomicityAndCleanup/fsync_failure`：`hooks.syncFile` 返回注入错误 | PASS（rename 未执行，旧 Snapshot 不变） |
| close 失败 | `TestSnapshotSaveFailureAtomicityAndCleanup/close_failure`：`hooks.closeFile` 关闭后返回注入错误 | PASS（失败返回，旧 Snapshot 不变，无 temp 残留） |
| rename 失败 | `TestSnapshotSaveFailureAtomicityAndCleanup/rename_failure`：`hooks.rename` 返回注入错误 | PASS（旧 Snapshot 不变，temp 清理） |
| 父目录 fsync 失败 | `TestSnapshotSaveFailureAtomicityAndCleanup/parent_dir_sync_failure`：`hooks.syncDir` 返回注入错误 | PASS（返回错误；新 Snapshot 已原子替换并可加载，报告明确说明） |
| Snapshot CRC 错误 | `TestSnapshotFileValidationErrors/crc_corrupted`、`TestSnapshotCorruptionRecoveryPolicyAndFullReplayFallback`：翻转 Payload 字节 | PASS（`ErrSnapshotCRCMismatch`，启动失败，文件不变，锁释放） |
| Snapshot JSON 错误 | `TestSnapshotFileValidationErrors/invalid_json_payload`：合法头/CRC 包裹非法 JSON | PASS（`ErrSnapshotInvalidPayload`） |
| Snapshot 序号异常 | `TestSnapshotWALBoundaryFailures`（ahead/gap/Replay Apply 失败） | PASS（启动失败，不 Ready，锁释放） |
| Snapshot 保存期间并发交易 | `TestSnapshotSaveConcurrentWithWrites`：阻塞 `writeFile` 期间并发写命令全部成功；重启后 Snapshot + WAL 合并一致 | PASS |
| 并发 SaveSnapshot | `TestConcurrentSaveSnapshotSerializedAndNewestWins`：hook 阻塞第一保存时并发第二保存；检查并发写入数为 1、最终 newest 状态获胜 | PASS（修复后） |
| ReadFrom 中间记录损坏 | `TestReadFromValidatesWholeWALBeforeStartSequence`（CRC/魔数损坏 seq2 后调用 `ReadFrom(3)`） | PASS（返回错误，不跳过损坏记录） |
| 保存失败不影响已提交交易 | `TestSnapshotSaveFailureDoesNotAffectCommittedTrades` | PASS |

补充覆盖：`TestSnapshotSaveFailureAtomicityAndCleanup` 还验证失败后 `eng.Failure()==nil` 且默认 hook 重试成功；`TestSnapshotMissingFullReplay` 验证 Snapshot 缺失/删除全量 Replay；`TestSnapshotSaveAfterCloseReturnsClosed` 验证关闭后保存返回 `ErrEngineClosed`。

---

## 7. 测试与文档验收

| 检查项 | 结论 | 依据/结果 |
|---|---|---|
| 所有架构图、流程图、时序图均为 Mermaid | **PASS** | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_5_SNAPSHOT_RECOVERY_V1.md` 含 4 个 Mermaid 代码块（行 198/219/243/271）：架构图（flowchart）、Snapshot 保存执行流程图（flowchart）、启动恢复流程图（flowchart）、Snapshot-WAL 一致性边界时序图（sequenceDiagram）；无 ASCII 图形/非 Mermaid 图形。 |
| 全量验收命令 | **PASS** | 见下方结果。 |

```
$ go test -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	0.419s
ok  	github.com/cloakscn/crypto-exchange/domain	0.006s
ok  	github.com/cloakscn/crypto-exchange/engine	1.387s
ok  	github.com/cloakscn/crypto-exchange/orderbook	10.033s
ok  	github.com/cloakscn/crypto-exchange/wal	0.269s

$ go test -race -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	1.461s
ok  	github.com/cloakscn/crypto-exchange/domain	1.030s
ok  	github.com/cloakscn/crypto-exchange/engine	2.662s
ok  	github.com/cloakscn/crypto-exchange/orderbook	11.055s
ok  	github.com/cloakscn/crypto-exchange/wal	2.374s

$ go vet ./...
（无输出，退出码 0）
```

---

## 8. 未解决风险与说明

1. **父目录 fsync 失败后的状态**：rename 成功后的目录 fsync 失败无法回滚，正式 Snapshot 已是新文件；实现返回错误且不报告成功，报告已明确；恢复策略为检查/重试 SaveSnapshot 或按当前新 Snapshot 继续，不声称旧 Snapshot 仍存在。
2. **Snapshot 损坏默认 fail-fast**：不自动回退到旧代或自动重命名；唯一支持的人工路径是显式移除损坏 Snapshot 后使用全量 WAL Replay（保留全部历史 WAL）；未实现多代 Snapshot 自动备份/清理。
3. **全量 WAL 结构校验成本**：`wal.Open`/`ReadFrom` 仍扫描校验从 seq=1 开始的完整 WAL，Snapshot 仅减少 `ApplyBatch` 数量而非 WAL 字节扫描；未实现 WAL 轮转/历史删除（按阶段边界）。
4. **单代固定 Snapshot 文件路径**：固定 `<walPath>.snapshot`，并发保存已串行化且不会覆盖更新；未实现多代文件。
5. **Snapshot 大小上限 64 MiB**：超限返回 `ErrSnapshotTooLarge`，超大状态需后续压缩/分段。
6. **Close 与保存并发**：`CloseWithError` 不等待正在进行的 `SaveSnapshot` 文件写入；保存仍可能完成（基于已捕获的不可变状态），不影响状态一致性。
7. **Snapshot 保存失败不触发 fail-stop**：仅返回错误，调用方负责重试/告警；已提交交易不受影响（测试验证）。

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

- 本次专项验收修改：`engine/snapshot.go`（并发保存锁顺序修复与 `writeFull`）、`engine/snapshot_test.go`、`wal/wal_test.go`、`.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_5_SNAPSHOT_RECOVERY_V1.md`，新增 `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/review-reports/STAGE2-3_IMPLEMENTATION_REVIEW_PHASE2_3_5_SNAPSHOT_RECOVERY_AUDIT_V1.md`。
- 未修改 `domain/`、`orderbook/`、`go.mod`、`go.sum`、HTTP API、WAL 帧格式；未进入 2.3.6；未提交、未推送、未部署。

**专项验收完成，等待审核。**


---

## 文档整理后的阶段定位

本专项审查包含 Snapshot 状态完整性、保存并发和 WAL 恢复边界；审查范围不能外推到真实断电或硬件缓存丢失。C 阶段计划与实施报告是后续边界验证证据。

**证据边界：**本节仅为跨文档导航，不增加新的测试结果，不改变原报告记录的 Commit、测试命令、执行环境或历史 Git 状态。真实断电、OS/内核崩溃和硬件缓存丢失不得从 SIGKILL 测试外推。
