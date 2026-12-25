# STAGE3-6_IMPLEMENTATION_REPORT_LEGACY_RETIREMENT_V1.md — Stage 3.6 P5 旧路径退场与旧 WAL 测试收口实施报告

> **文档性质：IMPLEMENTATION REPORT（P5 实施报告 / Manifest `P5-D2`）**
>
> - **Task ID / Revision**：`PE-S36-INT-P5` / `Rev 1`。
> - **授权依据**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P5_P6_TASK_AUTHORIZATION_V1.md`（Authorization ID `TA-STAGE3-6-P5P6-2026-12-23`，ACTIVE）；Mode Decision `DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23`（`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_FLEXIBLE_MODE_P5_P6_AUTHORIZATION_V1.md`）；L3 单独授权范围仅限 V2 §3.5B/§9.4 指定的 `wal/wal_test.go`、`wal/append_expected_test.go`、`wal/open_strict_test.go`、`wal/codec_test.go` 旧 WAL 测试迁移/退役/合并/语义调整。
> - **设计输入（权威）**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（`PE-S36-INT-002` Rev 1，独立审查 PASS），重点 §3.4 P5、§3.5、§7.5、§8.1、§9.2/§9.3/§9.4、§10、§11。
> - **规格与整改输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（§5.2、§6.3、§6.4、§7、§8）、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`（ADR-022）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §12/§13、DEC 批准记录（`DEC-02` 旧路径移除形态已批准）、P1～P4 实施/测试/审查报告与 M-D5 整改基线。
> - **实施日期**：2026-12-24（UTC；环境时钟）。
> - **Git 基线**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区（保留既有 WIP、整改、P1～P4 成果）。本轮未执行任何 Git Commit/Push/Reset/Checkout/Stash/Clean。
> - **环境**：`go version go1.24.13 linux/amd64`；`Linux 5.4.241-1-tlinux4-0017.12 x86_64`。
> - **诚实性声明**：本报告命令与结果均为本轮实际执行输出；未将未执行项标为 PASS。P6 FZ 全矩阵、真实断电/硬件缓存丢失等未覆盖项按 `NOT COVERED` / `UNKNOWN` 标注；本报告不构成用户验收、Commit 或 Push。

---

## 1. 交付摘要

按 V2 P5 与已批准 `DEC-02`（移除形态）完成旧在线 WAL 路径退场与旧 WAL 测试收口：

- 从生产代码移除旧在线 WAL 路径：`wal.Open`、`(*WAL).Append(domain.EventBatch)`、`(*WAL).ReadAll`、`(*WAL).ReadFrom`、`(*WAL).Scan`、`(*WAL).TailTruncatedBytes`、旧 `scanFile` 截断实现、旧 `encodePayload`/`decodePayload` 与旧 domain codec 辅助类型/函数；`wal/wal.go`、`wal/codec.go` 不再 import `domain`。
- 保留严格唯一入口与基线：`OpenStrict`、`AppendExpected`、`NextSequence`、`ReadAllRecords`、`Close`、严格单 schema 编解码、旧格式只读识别（`looksLikeLegacyDomainPayload` 与 Snapshot magic 拒绝分类）、`ValidClientOrderID`、包内 `validAssetID`、`SnapshotValidator` 签名、严格错误分类与失败清理逻辑均保持。
- `wal/open_strict.go` 仅清理过渡注释/旧入口互斥注释，未修改严格状态机、错误分类、锁边界或 `SnapshotValidator` 签名。
- `wal/append_expected_test.go` 9 处 `openWAL` 迁移为 `openStrictWALForTest`（调用 `OpenStrict`），保留 6 个既有测试并在 strict WAL 上执行；新增 FZ-10 目标测试 `TestStage36FZ10AppendExpectedConcurrentSingleWinner`。
- `wal/wal_test.go` 旧 `Open`/`Append`/`ReadFrom`/旧截断语义测试逐项迁移为严格等价业务约束测试，旧 `openWAL`/`appendBatch` 旧 helper 删除；旧格式 fixture 全部在 `_test.go` 构造（旧 `CXWL` v1 帧 + 旧 domain JSON 字段），验证 `OpenStrict` 拒绝且文件/目录字节不变；旧 `.lock`/旧 `Open` 互斥测试按 V2 §7.5.6 迁移/退役。
- `wal/codec_test.go` 删除旧 domain codec 测试与旧 fixture helper，保留全部严格 Codec/Schema/Result Union/`ValidClientOrderID`/`TestValidAssetID` 测试；新增 FZ-01 目标测试 `TestStage36FZ01StrictSchemaCodecRoundTrip`、`TestStage36FZ01IdentifierLimitsRejected`。
- `wal/open_strict_test.go` 旧格式分类/矩阵改用测试构造 legacy fixture；旧/新锁互斥测试退役并替换为 stale `.lock` 容忍/数据 fd 锁互斥/并发单胜者/静态不可达覆盖；新增 FZ-01 目标测试 `TestStage36FZ01OldOnlinePathUnreachable`（AST 静态检查 + legacy WAL/CXSN 拒绝与 SHA-256/目录不变）。
- 全量测试、`-race`、`go vet`、`git diff --check`、`gofmt -l` 与定向 FZ 测试实际通过；仅修改白名单内 `wal` 文件并新增 P5 报告。

---

## 2. 文件变更清单与白名单核对

### 2.1 生产文件（P5 白名单）

| 文件 | 动作 | 内容摘要 |
|---|---|---|
| `wal/wal.go` | 修改 | 移除旧 `Open`、`Append(domain.EventBatch)`、`ReadAll`、`ReadFrom`、`Scan`、`TailTruncatedBytes`、`appendDomainExpectedLocked`、旧 `scanFile` 截断实现及 `WAL.lockPath`/`truncatedBytes`、旧 `scanResult` 截断字段；移除 `domain`、`filepath` import；保留严格 `OpenStrict` 配套的 `AppendExpected`/`NextSequence`/`ReadAllRecords`/`Close`/`Path`/`LastWALSequence`/`RecordCount`/`scanStrictFile`/`writeFn`/`syncFn` 失败注入语义 |
| `wal/codec.go` | 修改 | 移除旧 domain codec：`payloadBatch`、`payloadEvent`、`encodePayload`、`encodeEvent`、`decodePayload`、`decodeEvent`；移除 `domain` import；严格单 schema 编解码、帧头/CRC、`ValidClientOrderID`、包内 `validAssetID` 语义保持不变 |
| `wal/open_strict.go` | 修改（仅注释清理） | 清理 `SnapshotValidator` 过渡注释与旧入口互斥注释，说明严格路径只使用 WAL 数据 fd 锁且不使用/不依赖 `.lock`；未改动 `OpenStrict` 状态机、错误分类、失败清理、锁逻辑、目录白名单、`SnapshotValidator` 函数签名或任何控制流 |

说明：`wal/open_strict.go` 在当前 HEAD 的脏工作区中为既有未跟踪文件（P2/P3 阶段引入）；本轮仅做上述注释调整，未改变其结构或行为。

### 2.2 测试文件（P5 白名单 + L3 授权范围）

| 文件 | 动作 | 说明 |
|---|---|---|
| `wal/wal_test.go` | 重写/迁移 | 新增 `openStrictWALForTest` 严格 helper；删除 `openWAL`/`appendBatch` 旧 helper 与 `domain` import；旧 `Open`/`Append`/`ReadFrom`/截断截尾测试迁移为 strict 等价业务约束测试；旧格式 fixture 在测试代码构造；旧 `.lock` 兼容测试退役并映射替代覆盖 |
| `wal/append_expected_test.go` | 修改 | 9 处 `openWAL(t, path)` 全部替换为 `openStrictWALForTest(t, path)`；保留 6 个既有 AppendExpected/NextSequence 测试并适配 strict 语义；新增并发 helper 与 FZ-10 目标测试 |
| `wal/open_strict_test.go` | 修改 | 旧格式分类与矩阵改为测试构造 legacy fixture；退役旧 `Open` 互斥两测试并替换 stale `.lock` 容忍/数据 fd 锁互斥测试；新增 FZ-01 旧路径不可达静态+行为测试；补充修改/新增测试意图注释 |
| `wal/codec_test.go` | 修改 | 删除旧 domain codec 测试（`TestPayloadRoundTripFullBatch`、`TestPayloadEncodeRejectsInvalid`、`TestDecodePayloadRejectsInvalid`）与 `eventMeta`/`simpleBatch`/`fullBatch`/`rawRecordBytes`/`unknownEvent` 旧 helper；移除 `domain`/`crypto/sha256` import；保留全部严格 Codec 测试与 `TestValidAssetID`；新增 FZ-01 严格 round-trip 与标识符限制测试；为既有严格 invalid DTO 测试补充 empty-events 覆盖 |

### 2.3 报告文件（P5 白名单）

| 文件 | 动作 |
|---|---|
| `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_LEGACY_RETIREMENT_V1.md` | 新增（P5-D2，本文件） |
| `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_LEGACY_RETIREMENT_V1.md` | 新增（P5-D3） |

### 2.4 白名单与禁止项核对

- 本轮实际写入仅上述 3 个生产文件、4 个测试文件与 2 个报告文件；未修改 `wal/schema.go`、`wal/lock_*.go`、`ledger/*`、`matching/*`、`engine/*`、`main.go`、`server.go`、`domain/*`、其他 `wal` 文件、既有 `docs/*`、V1/V2 设计、审查/决策/Manifest、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/`、`go.mod`/`go.sum`。
- 非 `wal` 生产代码与其他包测试无编译失败；grep 确认其他包未调用被删旧 API（`wal.Open`/`Append`/`ReadAll`/`ReadFrom`/`Scan`/`TailTruncatedBytes`）；`engine/persistence.go` 仅有说明旧 API 不在接口内的注释。
- 未新增 `*_extra_test.go`；未使用 Mock 替代真实 WAL 文件/锁/重开持久化边界；未降低断言标准；未修改 `go.mod`/`go.sum`。
- 未执行 Git Commit/Push/Reset/Checkout/Stash/Clean。

---

## 3. 旧路径移除清单（对照 V2 §7.5 / §8.1）

### 3.1 已移除（生产代码不再存在/不可达）

| 旧符号/实现 | 位置 | 处置 |
|---|---|---|
| `wal.Open(path string) (*WAL, error)` | `wal/wal.go` | 删除（含 `.lock` 创建/双 fd 锁/旧截断扫描路径） |
| `(*WAL).Append(batch domain.EventBatch) error` | `wal/wal.go` | 删除 |
| `(*WAL).appendDomainExpectedLocked` | `wal/wal.go` | 删除 |
| `(*WAL).ReadAll() ([]domain.EventBatch, error)` | `wal/wal.go` | 删除 |
| `(*WAL).ReadFrom(startSeq uint64) ([]domain.EventBatch, error)` | `wal/wal.go` | 删除 |
| `(*WAL).Scan(fn func(domain.EventBatch) error) error` | `wal/wal.go` | 删除 |
| `(*WAL).TailTruncatedBytes() int64` | `wal/wal.go` | 删除 |
| `scanFile(...allowTruncate...)` 旧截断扫描 | `wal/wal.go` | 删除；仅保留无截断的 `scanStrictFile` |
| `WAL.lockPath`、`WAL.truncatedBytes`、旧 `scanResult.validEnd/truncatedBytes` 截断字段 | `wal/wal.go` | 删除 |
| `payloadBatch`、`payloadEvent` | `wal/codec.go` | 删除 |
| `encodePayload`、`encodeEvent`、`decodePayload`、`decodeEvent` | `wal/codec.go` | 删除 |
| `wal` 生产代码对 `github.com/cloakscn/crypto-exchange/domain` 的 import | `wal/wal.go`、`wal/codec.go` | 移除；`wal/open_strict.go` 从未 import |

静态证据（实际执行）：

```text
$ grep -rnE 'func \(w \*WAL\) (Append|ReadAll|ReadFrom|Scan|TailTruncatedBytes)\(|^func Open\(|^func encodePayload|^func decodePayload|^func scanFile' wal/*.go
（无匹配，exit=1）
$ grep -rn 'crypto-exchange/domain' wal/*.go | grep -v _test.go
（无匹配，exit=1）
```

### 3.2 保留（严格路径与旧格式识别）

- `OpenStrict(path, opts...)` 为唯一生产 WAL 打开入口；数据 fd 排他锁、目录只读预检、严格全前缀扫描、同 fd 继续追加、失败清理、`ErrLocked` 并发例外、SnapshotValidator 持锁调用、旧 `CXSN`/未知 snapshot 识别、未知目录条目拒绝均未改变。
- `AppendExpected(expected, batch)`、`NextSequence()`、`LastWALSequence()`、`RecordCount()`、`ReadAllRecords()`、`Close()`、`Path()` 语义保持；`writeFn`/`syncFn` 失败注入字段保留。
- 严格单 schema `encodeStrictEventBatch`/`decodeStrictEventBatch`、帧头/CRC、`buildRecord`、`decodeHeader`、`validatePartialHeader`、`recordCRC`、严格错误 sentinel、`ValidClientOrderID`、包内 `validAssetID`（`wal/codec.go:2465` 原语义）保持。
- `looksLikeLegacyDomainPayload` 只读识别保留；旧 WAL/Snapshot 仍按 `ErrLegacyWALFormat`/`ErrLegacySnapshotFormat`/`ErrUnsupportedWALFormat`/`ErrUnsupportedSnapshotFormat`/`ErrCorruptWAL`/`ErrUnexpectedDataDirEntry` 分类拒绝且不修改文件。
- `SnapshotValidator` 类型签名未改变：`func(snapshotPath string, walLastSequence uint64) error`。

---

## 4. 旧测试业务约束分析、迁移/退役与替代覆盖（L3 授权范围）

> L3 依据：`DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23` 用户选择「授权指定旧测试迁移」；范围严格限定 V2 §3.5B/§9.4 所列四个 `wal` 测试文件。以下每项说明原业务约束、处理方式与替代覆盖。

### 4.1 `wal/wal_test.go`

| 原测试/helper | 原业务约束 | 迁移/退役处置 | 替代覆盖 |
|---|---|---|---|
| `openWAL` / `appendBatch` | 通过旧 `Open`/`Append` 构造测试 WAL | 删除旧 helper；新增 `openStrictWALForTest(t,path)` 与 `appendStrictBatch` | 全部 strict 测试统一走 `OpenStrict`/`AppendExpected` |
| `TestOpenCreatesNewWAL` | 新 WAL 空、无记录、`LockFile` 存在（旧语义） | 迁移为 `TestOpenStrictCreatesNewWAL` | 断言新严格 WAL 为空、`ReadAllRecords` 空、**不创建 `.lock`**、可继续 `AppendExpected` |
| `TestOpenEmptyExistingFileRecovery` | 空既有文件可恢复并继续追加/重开读回 | 迁移为 `TestOpenStrictEmptyExistingFileRecovery` | 同上严格路径断言；`OpenStrict` 空文件合法 |
| `TestAppendSingleAndMultipleAndReopen` | 顺序追加、帧头序号、重开与磁盘 payload 一致 | 迁移为 `TestAppendExpectedSingleAndMultipleAndReopen` | 严格 `AppendExpected`、`ReadAllRecords`、`assertDiskFile` 逐帧 CRC + 严格解码 |
| `TestFullEventBatchRoundTripPreservesPrecisionAndIdempotency` | 固定点整数 >2^53 精确落盘、幂等结果保留（旧 7 事件 domain batch） | 迁移为 `TestAppendExpectedPreservesLargePrecisionAndIdempotency`；严格 Codec 侧另由 FZ-01 round-trip 覆盖 | 严格 `OrderAcceptedPayload` 大整数 + `IdempotencyResult`（永久保留、`expiresAt=null`、MatchesSummary）经 append/重开/磁盘字节验证；FZ-01 覆盖 19 类 payload/结果 Union |
| `TestAppendRejectsDuplicateAndGapSequences` | 重复/缺口/乱序不写文件且不推进序号，可继续 append | 迁移为 `TestAppendExpectedRejectsDuplicateAndGapSequences` | 严格 `AppendExpected` 对应 `ErrSequenceDuplicate`/`ErrSequenceGap`/`ErrSequenceOutOfOrder`，文件大小/序号/记录数不变，后续 seq2 可追加 |
| `TestScanRejectsSequenceGapAndDuplicate` | 扫描拒绝 WAL 序号缺口/重复且文件不变 | 迁移为 `TestOpenStrictRejectsSequenceGapAndDuplicate` | `OpenStrict` 返回 `ErrCorruptWAL` 包装 `ErrSequenceGap`/`ErrSequenceDuplicate`，目录/字节不变 |
| `TestReadFromFiltersByWALSequence` | 旧 `ReadFrom` 按序号过滤并验证关闭错误 | 退役过滤 API 测试；迁移为 `TestReadAllRecordsReturnsRecordsInOrderAndRejectsClosed` | 严格 `ReadAllRecords` 返回全部记录按文件顺序；`ReadAllRecords`/`NextSequence`/`AppendExpected` 关闭后返回 `ErrClosed`；序号过滤职责归属 Engine（V2 §7.5/§8.1） |
| `TestReadFromValidatesWholeWALBeforeStartSequence` | 读取必须校验整个前缀，不能跳过中间损坏 | 迁移为 `TestReadAllRecordsValidatesWholeWAL` | 中途 CRC/魔数损坏时 `ReadAllRecords` 报错；重开 `OpenStrict` 返回 `ErrCorruptWAL` 包装 `ErrCRCMismatch`/`ErrInvalidMagic`（魔数按严格分类为 `ErrUnsupportedWALFormat`），字节不变 |
| `TestOpenRejectsCorruptedRecords` | 魔数/版本/记录类型/CRC/非法 payload/头-payload 序号不一致/超大 payload 拒绝且文件不变 | 迁移为 `TestOpenStrictRejectsCorruptedRecords` | 严格错误分类：`ErrUnsupportedWALFormat`（含子错误）、`ErrCorruptWAL`+`ErrCRCMismatch`/`ErrInvalidPayload`/`ErrSequenceMismatch`/`ErrPayloadTooLarge`、`ErrLegacyWALFormat`；目录仅 `wal.log`、字节不变 |
| `TestMiddleRecordCorruptionRejectedAndNotTruncated` | 中间损坏不当残尾截断 | 保留同名重写为严格实现 | 中间 CRC 损坏返回 `ErrCorruptWAL`+`ErrCRCMismatch`，文件字节与长度不变 |
| `TestAppendRejectsOversizedPayload` | 超大 payload 不写文件且不推进序号 | 迁移为 `TestAppendExpectedRejectsOversizedPayload` | 通过超长 `OriginalResponseSummary.Message` 触发严格 payload 超 `MaxPayloadLength` → `ErrPayloadTooLarge`，文件 0 字节/seq 0，随后合法 append 成功（实例未不可用） |
| `TestOpenRecoversPartialTailHeaderAndPayload` | 旧 `Open` 自动截断部分尾帧并恢复 | **退役旧自动截断语义**（规格 §6.3 严格路径禁止截断）；迁移为 `TestOpenStrictRejectsTruncatedTailWithoutModification` | 部分头/部分 payload/1 字节/31 字节/缺末字节/仅部分头/非法部分头均被 `OpenStrict` 拒绝（`ErrCorruptWAL`+`ErrTruncatedRecord`，非法头另含 `ErrInvalidMagic`），文件字节与目录条目不变 |
| `TestSingleInstanceLockMutualExclusion` | 单实例互斥，Close 后可重开 | 迁移为 `TestOpenStrictSingleInstanceLockMutualExclusion` | 严格数据 fd 锁互斥（`ErrLocked`）、Close 后可重开/追加、不创建 `.lock` |
| `TestWALLockHelperProcess` / `TestLockAcrossProcesses` | 跨进程排他锁互斥 | 同名迁移到 `OpenStrict`；子进程 ready 标记移到数据目录外以符合严格目录白名单（数据目录仅 `wal.log`） | 子进程持有严格锁期间父进程 `OpenStrict` 得 `ErrLocked`，退出后可打开并追加 |
| `TestCloseThenReopenContinuesAppend` | Close 幂等、重开续写序号连续 | 同名迁移 strict | `AppendExpected`、`ReadAllRecords`、`assertDiskFile` 严格断言 |
| `TestAppendFailureMakesInstanceUnusable` | write/short-write/fsync 失败后实例不可用、序号不推进、部分写尾恢复 | 同名迁移 strict；其中 `partial_write_failure_recovers_tail` 改为 `partial_write_failure_fails_strict_reopen` | 故障注入仍为包内 `writeFn`/`syncFn`（函数级，不冒充真实磁盘故障）；部分写后严格重开返回 `ErrCorruptWAL`+`ErrTruncatedRecord` 且字节不变（旧截断恢复语义按规格退役） |
| `TestCloseIsIdempotentAndReleasesResources` | Close 幂等并释放资源、关闭后操作拒绝 | 同名迁移 strict | 关闭后 `AppendExpected`/`ReadAllRecords`/`NextSequence` 均 `ErrClosed`，重开读回 |
| `TestMultipleRestartsMaintainContinuousSequence` | 多次重启序号连续、磁盘严格一致 | 同名迁移 strict | 5 次重启逐次 `OpenStrict`/`AppendExpected`，`ReadAllRecords` 与 `assertDiskFile` 深比较 |
| `TestConcurrentAppendIsSerialized` | 并发同 seq 仅一个成功 | 迁移为 `TestConcurrentAppendExpectedIsSerialized`，使用 channel barrier | 16 并发 `AppendExpected(1,batch)` 仅 1 成功，其余 `ErrSequence*`，仅 1 帧落盘并按严格解码校验 |
| `TestLegacyOpenLockCompatibilityWithOpenStrict` | 旧 `Open` 与 `OpenStrict` 互斥/锁文件兼容 | **退役**（旧 `Open` 已移除，V2 §7.5.6） | 替代覆盖：`TestOpenStrictSingleInstanceLockMutualExclusion`、`TestOpenStrictConcurrentSingleWinner`、`TestOpenStrictIgnoresStaleLegacyLockFileAndLocksDataFD`、`TestStage36FZ01OldOnlinePathUnreachable`、`TestOpenStrictLegacyWALClassification` 与 legacy fixture 矩阵 |
| 辅助函数 `assertDiskFile` | 校验磁盘帧与 payload | 迁移为严格解码版本 | 逐帧检查魔数/头/CRC/payload strict decode/尾部无多余字节 |

### 4.2 `wal/append_expected_test.go`

- 9 处 `openWAL(t, path)` → `openStrictWALForTest(t, path)`（`OpenStrict`）；`closeWAL` 保持。
- 保留 6 个既有测试覆盖：`TestAppendExpectedWritesAndReopens`、`TestAppendExpectedSequenceAndValidation`、`TestAppendExpectedRejectsInvalidBatchBeforeWrite`、`TestAppendExpectedConcurrentSameExpectedOnlyOneSucceeds`、`TestAppendExpectedFailureModes`（包内 `writeFn`/`syncFn` 函数级故障注入，defer close、不并行）、`TestNextSequenceClosedAndExhausted`。
- 既有并发测试抽取共享 helper（channel barrier）并由新 FZ-10 目标测试复用，原断言标准未降低。
- 新增 `TestStage36FZ10AppendExpectedConcurrentSingleWinner`（详见 §5）。

### 4.3 `wal/open_strict_test.go`

| 原测试 | 处理 | 替代/说明 |
|---|---|---|
| `TestOpenStrictLegacyWALClassification` | 改用测试代码构造的旧 `CXWL` v1 帧 + 旧 domain JSON payload；不再调用旧 `Open`/`appendBatch` | 仍断言 `ErrLegacyWALFormat`、WAL 字节与目录条目不变 |
| `TestOpenStrictHeaderAndCorruptionMatrix` | `encodePayload(simpleBatch/fullBatch)` 替换为测试构造的 legacy payload fixture（simple / tail / full 7 事件 + legacy idempotencyResult） | 全部既有矩阵 case 与字节/目录不变断言保留 |
| `TestOpenStrictRejectsLegacyOpenLock`、`TestLegacyOpenRejectsOpenStrictLock` | **退役**（旧 `Open` 已移除，V2 §7.5.6） | 新增 `TestOpenStrictIgnoresStaleLegacyLockFileAndLocksDataFD`：白名单 stale `.lock` 可容忍且字节不变、不使用 `.lock` 加锁、数据 fd 锁保持互斥；其余由 `TestOpenStrictConcurrentSingleWinner`、`TestStage36FZ01OldOnlinePathUnreachable` 等锁/静态测试覆盖 |
| 既有严格测试 | 保留 | `TestOpenStrictFreshAndReopen`、`TestOpenStrictRejectsWithoutModifyingDirectory`、`TestOpenStrictEmptyFileValid`、`TestOpenStrictSnapshotValidatorHook`、`TestOpenStrictFailureCleanup`、`TestOpenStrictInodeReplacement`、`TestOpenStrictConcurrentSingleWinner`、`TestStrictScanNoTruncateSignatureAndBehavior` 均保留且通过 |

### 4.4 `wal/codec_test.go`

| 原测试/helper | 原业务约束 | 处置与替代覆盖 |
|---|---|---|
| `eventMeta`/`simpleBatch`/`fullBatch`/`rawRecordBytes`/`unknownEvent` | 旧 domain 测试夹具 | 删除（无残留引用；`wal` 测试不再 import `domain`） |
| `TestPayloadRoundTripFullBatch` | >2^53 固定点整数、7 事件与幂等结果（含旧 `expiresAt` 非空语义）旧 domain codec round-trip | 退役旧格式测试；约束迁移到 `TestStage36FZ01StrictSchemaCodecRoundTrip`（19 类 payload + Batch + Envelope + 大整数 + 永久幂等结果）与 `TestAppendExpectedPreservesLargePrecisionAndIdempotency`（严格 WAL 落盘） |
| `TestPayloadEncodeRejectsInvalid` | 空事件 batch、nil/未知事件、超大 payload 拒绝 | 退役旧 encodePayload 测试；严格等价覆盖：`TestEncodeStrictEventBatchRejectsInvalidDTO` 新增 `empty_events`，原有 `nil_payload`/`payload_type_mismatch` 等；超大 payload 由 `TestAppendExpectedRejectsOversizedPayload` 与 `buildRecord`/`decodeHeader` 超大长度测试覆盖 |
| `TestDecodePayloadRejectsInvalid` | 空/null/空对象/空事件/畸形 JSON/尾随数据/未知事件/缺 data/错误类型/浮点拒绝 | 退役旧 decodePayload 测试；严格等价覆盖：`TestStage36FZ01StrictSchemaCodecRoundTrip` 的 `malformed_json`/`empty_events`/`null_integer`/`unknown_field`/`missing_field`/`duplicate_field`/`wrong_type`/`invalid_enum`/溢出/小数/负时间，`TestDecodeStrictEventBatchRejectsInvalid`、`TestDecodeStrictObject*`、`TestValidateStrictPayloadRejectsInvalid` 等 |
| 既有严格测试 | 严格 Codec、Result Union、Scope、AssetID、ClientOrderID、`ValidClientOrderID`、`TestValidAssetID` | 保留并全部通过 |

### 4.5 测试意图与注释

- 所有新增及迁移/改写的 `Test*` 函数补充 `// TestXxx ...` 意图注释，覆盖行为、条件、预期与防回归目标。
- 并发测试（`TestStage36FZ10AppendExpectedConcurrentSingleWinner`、`TestConcurrentAppendExpectedIsSerialized`、`TestLockAcrossProcesses`、`TestOpenStrictConcurrentSingleWinner`）使用 channel barrier/子进程 ready 文件同步；故障注入测试明确区分包内函数级注入（`writeFn`/`syncFn`、`strictAcquireLock`/`strictSyncDir`/`strictRemove`、`strictOpenHook`）与真实磁盘故障；legacy fixture 说明为测试构造而非生产编解码；未把 SIGKILL/故障注入表述为真实断电。
- 表驱动子测试名称均为具体场景（如 `missing_field`、`over_max`、`middle_crc_corruption`、`partial_write_failure_fails_strict_reopen`）。

---

## 5. P5 相关 FZ 目标测试证据

| FZ | 目标测试名 | 落位 | 实际断言摘要 | 故障/证明边界 | 本轮结果 |
|---|---|---|---|---|---|
| FZ-01 | `TestStage36FZ01StrictSchemaCodecRoundTrip` | `wal/codec_test.go` | 19 类 payload + Envelope + Batch 编解码确定性 round-trip（重新编码字节相等）；>2^53 固定点整数与永久幂等结果精确保留；未知/缺字段/null/重复/类型/枚举/溢出/小数/负时间/空事件/畸形 JSON 拒绝 | 严格 Codec 拒绝路径；非持久化边界 | PASS（实际执行） |
| FZ-01 | `TestStage36FZ01IdentifierLimitsRejected` | `wal/codec_test.go` | clientId 1..64、requestId/idempotencyKey/key 1..128、clientOrderId 1..64；`!`/`~`/最大长度 encode+decode 接受；空/超长/空格/换行/DEL/非 ASCII 双方向拒绝；`ValidClientOrderID` 边界 | 严格编码/解码拒绝路径 | PASS（实际执行） |
| FZ-01 | `TestStage36FZ01OldOnlinePathUnreachable` | `wal/open_strict_test.go` | AST 静态扫描全部非 `domain` 生产 Go 文件：wal 不得声明旧 `Open`/`Append`/`ReadAll`/`ReadFrom`/`Scan`/`TailTruncatedBytes`/旧 codec 函数与类型、不得 import `domain`；生产代码不得引用 `wal.Open`、旧 WAL 方法、`domain.StateStore`/`EventBatch`/`NewStateStore`；engine/root 不得含 `CXSN` 字面量；行为断言测试构造 legacy CXWL WAL 返回 `ErrLegacyWALFormat`、CXSN snapshot 返回 `ErrLegacySnapshotFormat`，SHA-256 与目录条目不变 | 静态源码可达性 + 旧格式只读识别（不修改文件） | PASS（实际执行） |
| FZ-10 | `TestStage36FZ10AppendExpectedConcurrentSingleWinner` | `wal/append_expected_test.go` | 24 goroutines 经 channel barrier 并发 `AppendExpected(1,batch)`：恰 1 成功，其余 `ErrSequenceDuplicate`/`ErrSequenceOutOfOrder`/`ErrSequenceGap`；`LastWALSequence=1`、`RecordCount=1`、`NextSequence=2`；磁盘文件大小恰为单帧长度；`ReadAllRecords` 与严格重开读回唯一 batch | 并发单写者锁内单胜者（goroutine barrier）；非真实断电 | PASS（实际执行） |

FZ-01/FZ-10 目标测试实际执行命令与输出摘要：

```text
$ go test -count=1 -v ./wal/ -run 'TestStage36FZ01|TestStage36FZ10'
--- PASS: TestStage36FZ10AppendExpectedConcurrentSingleWinner (0.01s)
--- PASS: TestStage36FZ01StrictSchemaCodecRoundTrip (0.02s)
--- PASS: TestStage36FZ01IdentifierLimitsRejected (0.03s)
--- PASS: TestStage36FZ01OldOnlinePathUnreachable (0.03s)
ok  	github.com/cloakscn/crypto-exchange/wal	0.098s
```

- Commit 字段：`Commit=UNVERIFIED_DUE_TO_NO_COMMIT`（`DEC-09`：未授权 Commit，未伪造 Commit）；工作区基线 HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556`；本轮 `wal` 已跟踪文件 diff 指纹 `git diff --binary -- wal | sha256sum` = `c5cb69c496e23724f371555c2f6af5693e41d0959bd7199ef42239a9e39b76c9`；`wal/open_strict.go` 与 `wal/open_strict_test.go` 为既有未跟踪文件（本轮已修改），其 SHA-256 为 `71bb5b47f3fd7e75717565cffdf667d4ceb627db638042d344381bbfb748ebc5` 与 `2a22b61a555ae7095b0e2fea2bcdc6b362b06a63791db22cc09a80e7423c0778`（最终测试后计算；若后续有改动需重算）。
- 未覆盖：FZ-01～FZ-11 全矩阵最终逐项复核属 P6；engine 侧 `TestStage36FZ10FailedAppendNoPublish`/`TestStage36FZ10PublishSameCandidate` 属 P2 既有测试范围，本轮未修改、未在本报告重复声称。

---

## 6. 实际验证结果

以下命令均由本轮在 `/data/workspace/crypt-exchange` 实际执行（环境：`go1.24.13 linux/amd64`，`Linux 5.4.241-1-tlinux4-0017.12 x86_64`）：

| 命令 | 实际结果（输出摘要） | 退出码 |
|---|---|---|
| `go test -count=1 ./...` | `root 1.392s`、`domain 0.006s`、`engine 3.235s`、`ledger 0.194s`、`matching 0.039s`、`wal 0.512s` 全部 `ok` | 0 |
| `go test -race -count=1 ./...` | `root 3.765s`、`domain 1.035s`、`engine 7.628s`、`ledger 1.441s`、`matching 1.188s`、`wal 3.435s` 全部 `ok` | 0 |
| `go vet ./...` | 无输出 | 0 |
| `git diff --check` | 无输出 | 0 |
| `gofmt -l wal/wal.go wal/codec.go wal/open_strict.go wal/wal_test.go wal/append_expected_test.go wal/open_strict_test.go wal/codec_test.go` | 无输出 | 0 |
| `go test -cover -count=1 ./wal/` | `ok .../wal 0.450s coverage: 76.2% of statements`（观察值，非门槛） | 0 |
| `go test -count=1 -v ./wal/ -run 'TestStage36FZ01\|TestStage36FZ10'` | 4 个目标测试 PASS；`ok .../wal 0.098s` | 0 |
| `go test -count=1 -v ./wal/ -run 'TestAppendExpected\|TestNextSequence\|TestStage36FZ10'` | AppendExpected 既有 6 测试（含 3 个故障子测试）与 FZ-10 PASS | 0 |
| `grep ...` 旧符号 / `domain` import 检查 | 生产 `wal` 无旧符号、无 `domain` import（exit 1 无匹配） | 1（无匹配） |

补充：`git diff --stat -- wal` 显示 5 个已跟踪文件变更（`wal/append_expected_test.go`、`wal/codec.go`、`wal/codec_test.go`、`wal/wal.go`、`wal/wal_test.go`，1183 insertions / 1305 deletions）；`wal/open_strict.go` 与 `wal/open_strict_test.go` 为既有未跟踪文件（本轮修改，无 Git diff 基线）。`wal` 测试函数共 69 个（含子测试）。

---

## 7. 未覆盖项、UNKNOWN 与风险

| 项 | 状态 | 说明 |
|---|---|---|
| P6 FZ-01～FZ-11 最终验收矩阵逐项复核与证据表 | `NOT COVERED`（P6 范围，本轮未授权全矩阵） | 本轮仅落位并实际通过 P5 相关 FZ-01（3 个）与 FZ-10（1 个 WAL 侧）目标测试，未声称为 FZ 全矩阵 PASS；未修改既有 docs/状态文档 |
| 真实断电/硬件缓存丢失/OS 崩溃语义 | `UNKNOWN` | 本轮故障注入为包内函数字段级；未执行真实断电/磁盘故障测试；SIGKILL/并发测试不证明断电安全 |
| 仓库外调用方依赖已移除旧 `wal` API（`wal.Open`、`Append(domain.EventBatch)`、`ReadAll` 等） | `UNKNOWN` | 仓库内已确认无生产调用方；仓库外无法核实 |
| `wal/open_strict.go`/`wal/open_strict_test.go` 与 HEAD 的差异基线 | `UNKNOWN`（无已提交基线） | 两文件为既有脏工作区未跟踪文件；本轮仅清理注释（生产）与迁移/新增测试（文件内 diff 不可由 HEAD 直接展示） |
| `wal/append_expected_test.go` 在旧 `openWAL` 迁移之外的新增并发 helper 真实调度差异 | `UNKNOWN`（仅测试层面） | 通过 barrier 与锁内互斥证明单胜者；不证明 OS 调度公平性，不影响正确性断言 |
| 旧数据（Stage 3.5）迁移/兼容读取 | 非目标（ADR-022） | 仅拒绝并保持字节不变，无迁移/无 fallback |

**风险控制说明**：

- 严格路径未改动状态机/错误分类/失败清理/SnapshotValidator；`TestOpenStrict*` 系列与 engine/root 全量测试提供回归保护。
- 旧路径移除后 `wal` 包无 `domain` import，其他包未受编译影响；`git diff --check`/`go vet`/`gofmt`/`-race` 全部通过。
- 未修改 `go.mod`/`go.sum`，未新增第三方测试依赖。

---

## 8. 声明

- 本报告为 `PE-S36-INT-P5` Rev 1 的 P5-D2 实施报告，不构成用户验收、阶段验收、Commit/Push/合并/部署授权。
- 所有未执行/无法在本次证明项已如实标注 `NOT COVERED`/`UNKNOWN`；未伪造测试输出、Commit 或时间线。
- 既有整改与 P1～P4 基线未回退；仅在 P5 白名单与 L3 授权范围内变更。
