# STAGE3-6_TEST_REPORT_LEGACY_RETIREMENT_V1.md — Stage 3.6 P5 旧路径退场与旧 WAL 测试收口测试报告

> **文档性质：TEST REPORT（P5 测试报告 / Manifest `P5-D3`）**
>
> - **Task ID / Revision**：`PE-S36-INT-P5` / `Rev 1`。
> - **授权依据**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P5_P6_TASK_AUTHORIZATION_V1.md`（`TA-STAGE3-6-P5P6-2026-12-23`）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_FLEXIBLE_MODE_P5_P6_AUTHORIZATION_V1.md`（`DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23`）；L3 仅限 P5 指定 4 个 wal 测试文件旧测试迁移/退役/合并/语义调整。
> - **设计/规格输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（§3.4 P5、§3.5、§7.5、§9.2/§9.3/§9.4、§10）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（§6.3/§6.4、§7、§8）、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`（ADR-022）；实施变更摘要见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_LEGACY_RETIREMENT_V1.md`（P5-D2）。
> - **测试执行日期**：2026-12-24（UTC）。
> - **Git 基线**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区；`Commit=UNVERIFIED_DUE_TO_NO_COMMIT`（`DEC-09`，未执行 Commit/Push）。
> - **环境**：`go version go1.24.13 linux/amd64`；`Linux 5.4.241-1-tlinux4-0017.12 x86_64`。
> - **诚实性声明**：以下命令与结果均为本轮实际执行输出摘要；未执行项明确标注，未将未执行/未覆盖项标为 PASS；测试报告不构成用户验收或 Commit 授权。

---

## 1. 测试范围与结论

- **范围**：P5 白名单 `wal` 生产代码（`wal/wal.go`、`wal/codec.go`、`wal/open_strict.go` 注释清理）与 4 个 `wal` 测试文件（旧测试迁移 + FZ-01/FZ-10 目标测试）；以及为确认无回归执行的仓库全量测试/race/vet/diff check/gofmt/覆盖率观察。
- **结论摘要**：
  - 旧在线 WAL 路径（`wal.Open`、`(*WAL).Append(domain.EventBatch)`、`ReadAll`、`ReadFrom`、`Scan`、`TailTruncatedBytes`、旧 `scanFile`、旧 `encodePayload`/`decodePayload`）已在生产代码不可见/不可达；静态 AST 扫描与行为测试实际通过。
  - 严格路径（`OpenStrict`/`AppendExpected`/`NextSequence`/`ReadAllRecords`/`Close`）及旧格式拒绝/字节不变行为保持；既有整改严格测试保留并通过。
  - P5 相关 FZ-01（3 个目标测试）与 FZ-10（1 个 WAL 侧目标测试）实际通过；P6 全矩阵与真实断电语义不在本轮范围（保持 `NOT COVERED`/`UNKNOWN`）。
  - 全量 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`git diff --check`、`gofmt -l` 全部通过（exit 0）。

---

## 2. 实际执行命令与结果

以下命令均在 `/data/workspace/crypt-exchange` 实际执行：

| 命令 | 实际输出摘要 | 退出码 | 状态 |
|---|---|---|---|
| `go test -count=1 ./...` | `root 1.392s`、`domain 0.006s`、`engine 3.235s`、`ledger 0.194s`、`matching 0.039s`、`wal 0.512s` 全部 `ok` | 0 | PASS |
| `go test -race -count=1 ./...` | `root 3.765s`、`domain 1.035s`、`engine 7.628s`、`ledger 1.441s`、`matching 1.188s`、`wal 3.435s` 全部 `ok` | 0 | PASS |
| `go vet ./...` | 无输出 | 0 | PASS |
| `git diff --check` | 无输出 | 0 | PASS |
| `gofmt -l wal/wal.go wal/codec.go wal/open_strict.go wal/wal_test.go wal/append_expected_test.go wal/open_strict_test.go wal/codec_test.go` | 无输出 | 0 | PASS |
| `go test -cover -count=1 ./wal/` | `ok .../wal 0.450s coverage: 76.2% of statements`（仅观察值，非门槛） | 0 | PASS（观察值） |
| `go test -count=1 -v ./wal/ -run 'TestStage36FZ01\|TestStage36FZ10'` | 4 个 FZ 目标测试全部 PASS，`ok .../wal 0.098s` | 0 | PASS |
| `go test -count=1 -v ./wal/ -run 'TestAppendExpected\|TestNextSequence\|TestStage36FZ10'` | `TestAppendExpectedWritesAndReopens`、`TestAppendExpectedSequenceAndValidation`、`TestAppendExpectedRejectsInvalidBatchBeforeWrite`、`TestAppendExpectedConcurrentSameExpectedOnlyOneSucceeds`、`TestStage36FZ10AppendExpectedConcurrentSingleWinner`、`TestAppendExpectedFailureModes`（3 子测试）、`TestNextSequenceClosedAndExhausted`、严格迁移后的 `TestAppendExpected*` 全部 PASS | 0 | PASS |
| `grep -rnE 'func \(w \*WAL\) (Append\|ReadAll\|ReadFrom\|Scan\|TailTruncatedBytes)\(\|^func Open\(\|^func encodePayload\|^func decodePayload\|^func scanFile' wal/*.go` | 无匹配 | 1（无匹配） | PASS（旧符号不存在） |
| `grep -rn 'crypto-exchange/domain' wal/*.go \| grep -v _test.go` | 无匹配 | 1（无匹配） | PASS（生产 wal 无 domain 依赖） |

**未执行/不单独声称**：

- `go test ./...`、`go test -race ./...`（不带 `-count=1`）未单独执行；本轮执行带 `-count=1` 的等价且禁用测试缓存的基线命令。
- 真实断电/硬件缓存丢失/OS 崩溃测试未执行（`UNKNOWN`）；FZ-01～FZ-11 全矩阵最终逐项验收未在本轮执行（P6，`NOT COVERED`）。
- 本轮没有 `engine`/`main`/`server` 生产代码改动；其测试作为全量回归执行通过，未重复开展 P2/P4 专项测试设计。

---

## 3. FZ 逐项目标测试证据（P5 相关）

| FZ | 测试函数 | 命令 | 实际结果 | 断言/覆盖重点 | 故障/证明边界 | Commit / 工作区指纹 |
|---|---|---|---|---|---|---|
| FZ-01 | `TestStage36FZ01StrictSchemaCodecRoundTrip` | `go test -count=1 -v ./wal/ -run 'TestStage36FZ01'` | PASS (`0.02s`) | 19 类 payload + Envelope + Batch 严格 round-trip 且重编码字节确定；>2^53 固定点与永久幂等结果保留；未知/缺字段/null/重复/类型/枚举/溢出/小数/负时间/空事件/畸形 JSON 拒绝 | 严格 Codec 拒绝路径；非持久化边界 | `Commit=UNVERIFIED_DUE_TO_NO_COMMIT`；HEAD `dde668f...`；wal tracked diff sha256 `c5cb69c496e23724f371555c2f6af5693e41d0959bd7199ef42239a9e39b76c9` |
| FZ-01 | `TestStage36FZ01IdentifierLimitsRejected` | 同上 | PASS (`0.03s`) | clientId 1..64；requestId/idempotencyKey/key 1..128；clientOrderId 1..64；`!`/`~`/最大长度合法；空/超长/空格/换行/DEL/非 ASCII 编码与解码均拒绝；`ValidClientOrderID` 边界 | 严格编码/解码拒绝路径 | 同上 |
| FZ-01 | `TestStage36FZ01OldOnlinePathUnreachable` | 同上 | PASS (`0.03s`) | AST 静态检查非 `domain` 生产 Go：wal 无旧 `Open`/`Append`/`ReadAll`/`ReadFrom`/`Scan`/`TailTruncatedBytes`/旧 codec 函数与类型声明、无 `domain` import；生产代码无 `wal.Open`/旧 WAL 方法/`domain.StateStore`/`EventBatch`/`NewStateStore`；engine/root 无 `CXSN` 字面量；legacy CXWL v1 WAL 返回 `ErrLegacyWALFormat`、CXSN snapshot 返回 `ErrLegacySnapshotFormat`，文件 SHA-256 与目录条目不变 | 静态源码可达性 + 旧格式只读识别（不修改文件） | 同上 |
| FZ-10 | `TestStage36FZ10AppendExpectedConcurrentSingleWinner` | `go test -count=1 -v ./wal/ -run 'TestStage36FZ10'` | PASS (`0.01s`) | 24 goroutine channel barrier 并发同 expected：1 成功；其余 `ErrSequenceDuplicate`/`ErrSequenceOutOfOrder`/`ErrSequenceGap`；seq=1/records=1/NextSequence=2；文件大小恰为单帧；`ReadAllRecords` 与严格重开读回唯一 batch | 并发单写者 WAL 锁内单胜者（goroutine barrier）；不是真实断电/OS 崩溃证明 | 同上 |

- 目标测试落位符合 V2 §9.2/§9.4：FZ-01 在 `wal/codec_test.go` 与 `wal/open_strict_test.go`；FZ-10 WAL 侧在 `wal/append_expected_test.go`（白名单已明确）。
- FZ-10 Engine 侧目标测试（`TestStage36FZ10FailedAppendNoPublish`、`TestStage36FZ10PublishSameCandidate`）属 P2 既有能力，本轮未修改；全量回归执行通过，但不在本 P5 报告中声称新增或重新验收。
- 证据表 Commit 字段按 `DEC-09` 记录为 `UNVERIFIED_DUE_TO_NO_COMMIT` + HEAD + 工作区指纹；工作区指纹只包含 `git diff --binary -- wal`（`wal/open_strict.go`、`wal/open_strict_test.go` 为既有未跟踪文件，SHA-256 分别为 `71bb5b47f3fd7e75717565cffdf667d4ceb627db638042d344381bbfb748ebc5`、`2a22b61a555ae7095b0e2fea2bcdc6b362b06a63791db22cc09a80e7423c0778`）。

---

## 4. 旧测试迁移/退役的测试资产核验

详细逐项业务约束分析与替代覆盖见 P5-D2 §4；本报告核验结果如下：

| 测试文件 | 旧测试/helper 处理 | 断言/覆盖核验结果 |
|---|---|---|
| `wal/wal_test.go` | `openWAL`/`appendBatch` 删除；新增 `openStrictWALForTest`/`appendStrictBatch`/严格 `assertDiskFile`；旧 `Open`/`Append`/`ReadFrom`/自动截断测试迁移为严格等价测试；旧 `TestLegacyOpenLockCompatibilityWithOpenStrict` 退役 | 旧业务约束均有替代断言（空 WAL/重开、重复/缺口/乱序、整表校验、损坏分类、无截断拒绝、锁互斥、跨进程锁、失败不可用、并发单胜者、重启连续）；未保留旧截断/旧 `.lock` 创建断言；旧格式 fixture 在测试代码构造且验证字节不变 |
| `wal/append_expected_test.go` | 9 处 `openWAL` → `openStrictWALForTest`；6 个既有测试保留；并发 helper 抽取（channel barrier）；新增 FZ-10 目标测试 | 既有 6 测试实际 PASS；`writeFn`/`syncFn` 故障注入仍在包内字段且不并行；新增 FZ-10 断言单帧大小与重开读回，未弱化原断言 |
| `wal/open_strict_test.go` | legacy 分类/矩阵改用测试构造 legacy payload fixture；旧 `Open` 锁互斥两测试退役并替换 stale `.lock`/数据 fd 锁互斥测试；新增 FZ-01 静态+行为测试 | 既有严格错误矩阵、失败清理、inode 替换、SnapshotValidator、并发单胜者、`scanStrictFile` 无截断签名/行为测试全部保留通过；新 stale `.lock` 测试验证 `.lock` 字节不变且不依赖其加锁 |
| `wal/codec_test.go` | 删除旧 domain helper 与 3 个旧 domain codec 测试；保留全部严格 Codec/Result Union/Scope/AssetID/ClientOrderID/`TestValidAssetID` 测试；新增 FZ-01 两个目标测试；补充 `empty_events`/畸形 JSON 覆盖 | 严格测试全部 PASS；旧大整数/幂等结果 round-trip、非法 payload 拒绝、畸形解码拒绝约束在 FZ-01 与严格 WAL 测试中有等价或更强断言；未弱化 `TestValidAssetID`（包内 `validAssetID` 语义保持） |

- **测试资产保护核验**：所有删除/合并/语义改变均限定在 L3 授权指定 4 个 wal 测试文件及旧路径相关测试；每次退役均记录原覆盖约束与替代测试；未使用 Mock 替代 WAL/文件系统/锁边界；未新增 `*_extra_test.go`。
- **测试意图一致性核验**：新增/迁移测试的 `// TestXxx` 注释与断言对应；未发现注释声称范围超过断言证明范围的情况；故障注入测试明确标注包内字段级注入，并发测试说明 goroutine barrier 与单胜者不变量，legacy fixture 测试说明为测试代码构造且仅用于拒绝分类。

---

## 5. 覆盖率观察

```text
go test -cover -count=1 ./wal/
ok  	github.com/cloakscn/crypto-exchange/wal	0.450s	coverage: 76.2% of statements
```

- 覆盖率仅作为观察值，不作为验收门槛；本轮移除旧 path 与旧 codec 后，剩余严格路径由既有严格测试与 FZ-01/FZ-10 目标测试覆盖。
- 未声称覆盖率证明真实持久化/断电安全；真实断电/硬件缓存丢失保持 `UNKNOWN`。

---

## 6. 未覆盖项、测试缺陷与 UNKNOWN

| 项 | 状态 | 说明 |
|---|---|---|
| P6 FZ-01～FZ-11 全矩阵最终逐项复核/证据矩阵 | `NOT COVERED` | 本轮 P5 仅落位并执行 FZ-01（3）与 FZ-10 WAL 侧（1）；其余 P6 矩阵与 Engine/ledger/snapshot/reference/SIGKILL 等逐项验收未在本轮执行 |
| 真实断电、硬件缓存丢失、OS 崩溃后的文件系统语义 | `UNKNOWN` | 本轮仅函数级故障注入与并发锁测试；不将故障注入/SIGKILL 表述为断电证明 |
| 仓库外调用方对已移除旧 `wal` API 的依赖 | `UNKNOWN` | 仓库内已确认无生产调用；仓库外无法核实 |
| `go test ./...` / `go test -race ./...`（无 `-count=1`） | 未单独执行 | 已执行 `-count=1` 版本并 PASS；不将未单独执行命令标为独立 PASS |
| `wal/open_strict.go`、`wal/open_strict_test.go` 的 HEAD 基线差异 | `UNKNOWN` | 两文件为既有脏工作区未跟踪文件；本轮仅注释清理与测试迁移，无法从 HEAD 直接展示 diff |

- **测试缺陷**：本轮未发现测试缺陷；如后续独立审查发现测试注释/断言范围不一致，应记录并整改，不得通过弱化断言解决。

---

## 7. 声明

- 本报告为 `PE-S36-INT-P5` Rev 1 的 P5-D3 测试报告，仅描述本轮实际执行与结果，不构成用户验收、阶段验收、Commit/Push 或部署授权。
- 未执行/未覆盖项已如实标注；未伪造 Commit、命令输出或时间线。
- 本轮未执行任何 Git 写操作；仅变更 P5 白名单文件与 P5 报告文件。
