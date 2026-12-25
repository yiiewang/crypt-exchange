# STAGE3-6_IMPLEMENTATION_REVIEW_LEGACY_RETIREMENT_V1.md — Stage 3.6 P5 实施独立审查报告

> **文档性质：INDEPENDENT IMPLEMENTATION REVIEW（独立实施审查 / Manifest `P5-D4`）**
>
> - **Task ID / Revision**：`PE-S36-INT-P5-IR-001` / `Rev 1`（仅对当前输入版本与授权范围有效；输入或范围变化须由 Maintainer 更新任务并重新审查）。
> - **独立审查主体 / 方式**：独立 Reviewer agent（`reviewer-p5`）编写。该 agent **未参与** P5 实施（`PE-S36-INT-P5`）、**未参与** V2 设计（N-D1-V2）或既有 Stage 3.6 整改/设计/实现/审查工作；仅以只读方式独立检查 P5 实施 Diff、P5-D2/P5-D3 报告、权威设计/规格/决策/授权/Manifest、`references/testing.md`、当前 `wal` 生产/测试代码与 Git/文件系统状态，并实际执行只读验证命令；**仅创建本报告文件**。
> - **审查对象**：
>   - P5 实施变更（`PE-S36-INT-P5` Rev 1，`P5-D1`）：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区；文件范围 `wal/wal.go`、`wal/codec.go`、`wal/open_strict.go`、`wal/wal_test.go`、`wal/append_expected_test.go`、`wal/open_strict_test.go`、`wal/codec_test.go`。`git diff --binary -- wal | sha256sum` = `c5cb69c496e23724f371555c2f6af5693e41d0959bd7199ef42239a9e39b76c9`；`wal/open_strict.go` SHA-256 `71bb5b47f3fd7e75717565cffdf667d4ceb627db638042d344381bbfb748ebc5`；`wal/open_strict_test.go` SHA-256 `2a22b61a555ae7095b0e2fea2bcdc6b362b06a63791db22cc09a80e7423c0778`。
>   - 实施报告（P5-D2）：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_LEGACY_RETIREMENT_V1.md`（239 行，SHA-256 `caea4b1cf7f84dd1e1ba13cb82c4282521bbdce6efa2705275d375455f198ae3`）。
>   - 测试报告（P5-D3）：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_LEGACY_RETIREMENT_V1.md`（112 行，SHA-256 `b2dd5945b77ec71f7f48a73c97bf1980eeb55e1ca6fdf88e322becaef5aeb560`）。
> - **权威与对照输入**：
>   - 权威设计（独立审查 PASS）：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（SHA-256 `af02a23786bfa36b9a9aa39e790c987485e68da5a647e908520dfa30b3ff8e1a`，与 N-D2-V2 审查记录一致、未改写；重点 §3.4 P5、§3.5A/B/C、§7.5、§8.1、§9.2/§9.3/§9.4、§10、§11）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V2.md`（PASS）。
>   - 规格：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（§5.2、§6.3、§6.4、§7.3、§8）、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`（ADR-022）。
>   - 决策/授权：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_DEC_APPROVAL_P1_AUTHORIZATION_V1.md`（批准 V2 `DEC-01`～`DEC-11` 推荐方案，含 `DEC-02` 旧路径移除形态）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_FLEXIBLE_MODE_P5_P6_AUTHORIZATION_V1.md`（`DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23`，SHA-256 `5c76545cc8010a849e80abc2f886234add0c7537eb4304e7be2eca05a18e9090`）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P5_P6_TASK_AUTHORIZATION_V1.md`（`TA-STAGE3-6-P5P6-2026-12-23`，ACTIVE，SHA-256 `d8342824039972c3c918a71e5dbd8b89eaf18107c82b331b8cd4015aa03d0033`）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §12/§13。
>   - 新测试规范：`/root/.codebuddy/skills/project-execution/references/testing.md`（测试意图注释、表驱动命名、特殊测试证明边界、注释—断言一致性、测试资产保护/L3）。
> - **审查日期**：2026-12-24（环境时钟）。
> - **环境**：`go version go1.24.13 linux/amd64`；`Linux 5.4.241-1-tlinux4-0017.12 x86_64`。
> - **范围与限制**：只读检查仓库代码/测试/文档/Git 状态，并只读执行下文列出的验证/定向命令；**仅创建本报告文件**。未修改任何生产/测试/报告/设计/其他文档；未执行任何 Git 写操作（无 Commit/Push/Reset/Checkout/Stash/Clean/修改索引）；未删除/覆盖任何既有文件。`wal/open_strict.go`、`wal/open_strict_test.go` 为既有脏工作区未跟踪文件，无 Git 基线可直接 diff，其 P5 前版本差异无法由 HEAD 独立证明（详见 §8 INFO-01）。
> - **重要声明**：**本报告的 `PASS` 仅表示 P5 实施与 P5-D2/P5-D3 报告在本次审查范围内符合已批准 V2 设计、DEC-02、Task Authorization 与 `references/testing.md` 的实质要求，未发现 BLOCKER/MAJOR；不等于用户验收/P5-D5，不授权 P6、Commit、Push、合并或部署，也不代表 FZ-01～FZ-11 全矩阵或 Stage 3.6 整体验收已完成。**

---

## 1. 审查结论

**主结论：`PASS`（实施层通过；建议性意见见 §8，均为 MINOR/INFO 非阻塞）。**

统计：**0 项 BLOCKER、0 项 MAJOR、3 项 MINOR、4 项 INFO**（详见 §8）。

具体含义：

1. **范围/授权合规**：P5 窗口内生产/测试写入严格限定在授权白名单 7 个 `wal` 文件（3 生产 + 4 测试）；L3 仅作用于指定 4 个 `wal` 测试文件；未新增 `*_extra_test.go`；无 Git 写操作（HEAD 未变、`git diff --cached --stat` 为空）。`wal/schema.go`、`wal/lock_*.go`、`ledger/*`、`matching/*`、`engine/*`、`main.go`、`server.go`、`domain/*`、既有 docs 等未在本轮修改。窗口内 `docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md`（09:59:39）与两份 P5/P6 决策记录（09:50:31）的 mtime 晚于授权建立/实施窗口，属于 Maintainer 的 L2-DOC 状态/授权记录维护，不属于 P5 实施范围，亦未被实现报告误称为实施改动。
2. **旧路径退场正确**：生产代码已移除 `wal.Open`、`(*WAL).Append(domain.EventBatch)`、`ReadAll`、`ReadFrom`、`Scan`、`TailTruncatedBytes`、`appendDomainExpectedLocked`、旧 `scanFile`/`allowTruncate`、旧 `encodePayload`/`encodeEvent`/`decodePayload`/`decodeEvent`/`payloadBatch`/`payloadEvent`；`wal` 生产代码不再 import `domain`；其他包生产代码无旧 API 调用方（仅 `engine/persistence.go:13` 注释）。严格入口 `OpenStrict` 与 `AppendExpected`/`NextSequence`/`ReadAllRecords`/`Close`、`ValidClientOrderID`、包内 `validAssetID`、`looksLikeLegacyDomainPayload`、`SnapshotValidator` 签名、严格错误分类/失败清理保持。FZ-01 静态测试为真实 AST 解析（非表面 grep），且行为测试验证旧 `CXWL` legacy payload 与 `CXSN` snapshot 被拒绝且文件/目录字节不变。
3. **测试迁移真实有效、未弱化断言**：`wal/wal_test.go`、`wal/codec_test.go` 的旧路径测试按 V2 §3.5B/§9.4 迁移或退役，原业务约束在严格测试/FZ-01/严格 WAL 测试中有等价或更强替代覆盖；`wal/append_expected_test.go` 9 处 `openWAL` 全部迁移为 `openStrictWALForTest`，6 个既有测试保留并 PASS，新增 FZ-10 目标测试；`wal/open_strict_test.go` 旧锁互斥测试退役后由 stale `.lock` 容忍/数据 fd 锁互斥/并发单胜者/旧格式矩阵/FZ-01 静态测试替代。未发现 `t.Skip`、随机数判定、时间/随机决定并发通过、或删弱关键断言的情况。
4. **FZ-01/FZ-10 目标测试真实通过**：4 个 P5 相关目标测试均存在且实际运行 PASS；测试名与 V2 §9.2/§9.4、规格 §7.3 一致；覆盖 19 类 payload + Batch/Envelope round-trip、>2^53 固定点与永久幂等结果、标识符边界与双方向拒绝、旧路径 AST 不可达 + 旧格式拒绝字节不变、24 并发同 expected 单胜者与单帧落盘/重开。
5. **报告基本一致**：P5-D2/P5-D3 的命令、结果、覆盖率（76.2%）、工作区指纹与本轮独立复核一致；未声称 P6/FZ 全矩阵、用户验收或 Commit/Push；未覆盖项如实标注 `NOT COVERED`/`UNKNOWN`。存在 3 项非阻塞文档/测试意图精度问题（§8 MINOR-01～03）。
6. **不能误读**：`PASS` 不构成 P5-D5 用户验收，不授权 P6 启动，不授权 Commit/Push；真实断电/硬件缓存丢失保持 `UNKNOWN`；FZ-01～FZ-11 全矩阵保持 `NOT COVERED`（P6 范围）。

---

## 2. 审查方式、输入基线与独立执行命令

### 2.1 输入基线（本报告写入前）

| 项目 | 独立核实结果 |
|---|---|
| 分支 / HEAD | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556`（与 P5-D2/D3 记录一致；未变） |
| `git status --short --untracked-files=all` | 96 行：**38 `M` + 9 `D` + 49 `??`**（相对 HEAD 的累计工作区，含既有 WIP、整改、P1～P4 与本轮 P5） |
| `git diff --cached --stat` | 无输出（无已暂存改动；未见 Git 写操作痕迹） |
| `git diff --stat -- wal` | 5 files changed, **1186 insertions(+), 1305 deletions(-)**（`append_expected_test.go` 103/13、`codec.go` 73/213、`codec_test.go` 477/253、`wal.go` 28/320、`wal_test.go` 505/506） |
| `git diff --binary -- wal \| sha256sum` | `c5cb69c496e23724f371555c2f6af5693e41d0959bd7199ef42239a9e39b76c9`（与 P5-D2 §5 一致） |
| `wal/open_strict.go` SHA-256 | `71bb5b47f3fd7e75717565cffdf667d4ceb627db638042d344381bbfb748ebc5`（与 P5-D2 §5 一致） |
| `wal/open_strict_test.go` SHA-256 | `2a22b61a555ae7095b0e2fea2bcdc6b362b06a63791db22cc09a80e7423c0778`（与 P5-D2 §5 一致） |
| P5-D2 / P5-D3 | 239 行 / 112 行；SHA-256 见顶部元数据；存在可读，内容完整 |
| 2026-12-24 当日修改文件（`find -newermt '2026-12-24 00:00:00'`） | 11 个：2 份决策记录（09:50:31）、7 个 `wal` 文件（09:53:34～09:57:54：`wal.go`、`open_strict.go`、`append_expected_test.go`、`codec.go`、`open_strict_test.go`、`wal_test.go`、`codec_test.go`）、2 份 P5 报告（09:59:04/09:59:21）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md`（09:59:39）；**无其他生产/测试/既有文档在当日被修改** |
| 未修改核对（mtime 早于 2026-12-24） | `wal/schema.go`（2026-12-19）、`wal/schema_test.go`（2026-12-18）、`wal/lock_unix.go` / `wal/lock_other.go`（2026-12-16）、`engine/*`、`ledger/*`、`matching/*`、`main.go`、`server.go`、`domain/*`、`go.mod`/`go.sum`、`CHANGELOG.md`/`AGENTS.md`/`Makefile` 等均未在 P5 窗口修改 |
| 权威设计 | V2 设计 SHA-256 `af02a237...b3ff8e1a`，与 N-D2-V2 审查记录一致；P1 决策记录明确「批准全部 DEC 推荐方案」，即 `DEC-02` 移除形态已批准 |
| 测试规范 | `references/testing.md`（264 行）已读取并对照 |

### 2.2 本次实际执行的只读命令与结果（均在 `/data/workspace/crypt-exchange` 执行）

| 命令 | 实际结果 | 退出码 |
|---|---|---|
| `git branch --show-current` / `git rev-parse HEAD` / `git log -1 --format='%H %ci'` | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556` / `dde668f5... 2026-12-19 12:01:58 +0800` | 0 |
| `git status --short --untracked-files=all` | 96 行（38 M / 9 D / 49 ??） | 0 |
| `git diff --stat -- wal` / `git diff --numstat -- wal` | 5 files, 1186 insertions(+), 1305 deletions(-)；逐文件见 §2.1 | 0 |
| `git diff --cached --stat` | 无输出 | 0 |
| `git diff --check` | 无输出 | 0 |
| `gofmt -l wal/wal.go wal/codec.go wal/open_strict.go wal/wal_test.go wal/append_expected_test.go wal/open_strict_test.go wal/codec_test.go` | 无输出 | 0 |
| `go test -count=1 ./...` | `root 1.362s`、`domain 0.005s`、`engine 3.215s`、`ledger 0.168s`、`matching 0.037s`、`wal 0.523s`，全部 `ok` | 0 |
| `go test -race -count=1 ./...` | `root 3.677s`、`domain 1.030s`、`engine 7.557s`、`ledger 1.447s`、`matching 1.190s`、`wal 3.433s`，全部 `ok`（无 data race） | 0 |
| `go vet ./...` | 无输出 | 0 |
| `go test -cover -count=1 ./wal/` | `ok github.com/cloakscn/crypto-exchange/wal 0.450s coverage: 76.2% of statements`（与 P5-D3 一致；仅观察值） | 0 |
| `go test -count=1 -v ./wal/ -run 'TestStage36FZ01\|TestStage36FZ10'` | 4 个目标测试全部 PASS：`TestStage36FZ10AppendExpectedConcurrentSingleWinner`（0.01s）、`TestStage36FZ01StrictSchemaCodecRoundTrip`（0.02s）、`TestStage36FZ01IdentifierLimitsRejected`（0.03s）、`TestStage36FZ01OldOnlinePathUnreachable`（0.03s）；`ok .../wal 0.094s` | 0 |
| `go test -count=1 -v ./wal/ -run 'TestAppendExpected\|TestNextSequence\|TestStage36FZ10'` | 既有 6 测试 + FZ-10 + 迁移后严格 `TestAppendExpected*` 全部 PASS（`TestAppendExpectedFailureModes` 3 子测试、`TestAppendExpectedFailureMakesInstanceUnusable` 3 子测试均 PASS） | 0 |
| `go test -count=1 -v ./wal/ -run 'TestOpenStrictLegacyWALClassification\|TestOpenStrictHeaderAndCorruptionMatrix\|TestStrictScanNoTruncateSignatureAndBehavior\|TestOpenStrictSingleInstanceLockMutualExclusion\|TestLockAcrossProcesses\|TestOpenStrictIgnoresStaleLegacyLockFileAndLocksDataFD'` | 全部 PASS（含旧格式矩阵 20 子场景、跨进程锁） | 0 |
| `grep -rnE 'func \(w \*WAL\) (Append\|ReadAll\|ReadFrom\|Scan\|TailTruncatedBytes)\(\|^func Open\(\|^func encodePayload\|^func decodePayload\|^func encodeEvent\|^func decodeEvent\|^func scanFile' wal/*.go` | 无匹配 | 1（无匹配） |
| `grep -rn 'crypto-exchange/domain' wal/*.go` | 仅 `wal/open_strict_test.go:937`（FZ-01 静态测试断言字符串）；生产 `wal` 无匹配 | 0 |
| `grep -rnE 'domain\.(StateStore\|EventBatch\|NewStateStore)' --include='*.go' . \| grep -v '^./domain/' \| grep -v '_test.go'` | 仅 `engine/persistence.go:13` 注释命中；无生产代码引用 | 0 |
| `grep -rnE '\bwal\.(Open\|ReadAll\|ReadFrom\|Scan\|TailTruncatedBytes)\b' --include='*.go' . \| grep -v '_test.go'` | 仅 `engine/persistence.go:13` 注释命中 | 0 |
| `grep -rn 'CXSN' --include='*.go' . \| grep -v '_test.go' \| grep -v '^./domain/'` | 仅旧格式拒绝识别代码：`wal/open_strict.go:318-319`、`ledger/snapshot.go:39,2517`（与 V2 允许的识别拒绝一致） | 0 |
| `grep -rn "allowTruncate\|scanFile" wal/ engine/ main.go server.go` | 仅 `wal/open_strict_test.go:899` 静态测试禁用名单字符串；生产无匹配 | 0 |
| `find . -name '*_extra_test.go'` | 无输出 | 0 |
| `grep -n '^func Test' wal/*.go` / `grep -c '^func Test' wal/*_test.go` | 4 个 P5 测试文件顶层测试函数：`wal_test.go` 20、`append_expected_test.go` 7、`open_strict_test.go` 12、`codec_test.go` 30，合计 **69**（不含子测试）；`schema_test.go` 5 个未改 |
| Python 扫描各 `func Test*` 上方注释块 | `wal_test.go`、`append_expected_test.go` 全部有 `// TestXxx` 意图注释；`open_strict_test.go` 8 个既有严格测试、`codec_test.go` 28 个既有严格测试无注释（多为 P5 前既有代码；详见 §8 MINOR-03） |
| `grep -n "t\.Skip\|time\.Sleep\|math/rand\|rand\." wal/*_test.go` | 无 `t.Skip`/随机数；仅 `wal/wal_test.go:844` 的 `time.Sleep(10ms)` 轮询子进程 ready（带 10s 超时，不决定通过条件；见 §8 INFO-02） |

**未执行/不声称**：未执行真实断电、硬件缓存丢失、OS 崩溃或网络/共享文件系统语义验证（保持 `UNKNOWN`）；未执行 P6 的 FZ-01～FZ-11 全矩阵逐项验收（保持 `NOT COVERED`）；未运行仓库外调用方检查（`UNKNOWN`）；未执行任何 Git 写操作。

---

## 3. 文件范围与授权合规核对

### 3.1 授权范围核对

| 来源 | 允许范围 | 独立核实 | 判定 |
|---|---|---|---|
| `TA-STAGE3-6-P5P6-2026-12-23` | P5 生产：`wal/wal.go`、`wal/codec.go`、`wal/open_strict.go`（仅注释/导出边界，不改严格状态机/错误分类/`SnapshotValidator` 签名） | 仅上述 3 文件在 2026-12-24 被修改；`open_strict.go` 当前内容与 V2 §7.5/M-D5 严格状态机一致；无法从 HEAD 取得其 P5 前副本（见 INFO-01） | 合规 |
| `TA-STAGE3-6-P5P6-2026-12-23` | P5 测试：`wal/wal_test.go`、`wal/append_expected_test.go`、`wal/open_strict_test.go`、`wal/codec_test.go` | 仅这 4 个测试文件被修改；`wal/schema_test.go` 未改（mtime 2026-12-18）；无新测试文件 | 合规 |
| L3 单独授权（`DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23`） | 仅限 V2 §3.5B/§9.4 指定 4 个 `wal` 测试文件旧路径测试的迁移/退役/合并/语义调整，须记录原业务约束与替代覆盖 | 所有删除/重命名/语义变更均落在这 4 个文件且限旧路径相关测试；P5-D2 §4 逐项记录原约束、处置与替代覆盖；P5-D3 §4 二次核验 | 合规 |
| P5 报告白名单 | 仅新增 2 份 P5 报告 | 仅 `STAGE3-6_IMPLEMENTATION_REPORT_LEGACY_RETIREMENT_V1.md` 与 `STAGE3-6_TEST_REPORT_LEGACY_RETIREMENT_V1.md` 新增 | 合规 |
| 禁止项 | `wal/schema.go`、`wal/lock_*.go`、`ledger/*`、`matching/*`、`engine/*`、`main.go`、`server.go`、`domain/*`、既有 docs、V1/V2/Manifest/决策/审查、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/`、`go.mod`/`go.sum` 等 | 2026-12-24 当日修改清单仅 7 个 `wal` 文件 + 2 份 P5 报告 + 2 份决策记录 + Manifest（后三者为维护者 L2-DOC 授权管理/状态记录，不在实施窗口白名单计数内）；无代码/测试/既有文档/依赖文件越权 | 合规（见 INFO-04） |
| Git 写操作 / `*_extra_test.go` | 禁止；不得新增 `*_extra_test.go` | `git diff --cached --stat` 空、HEAD 未变、无新分支/tag 证据；`find . -name '*_extra_test.go'` 无输出 | 合规 |

### 3.2 测试与生产文件变更核对

- 生产变更：`wal/wal.go`（移除旧 `Open`/`Append(domain.EventBatch)`/`ReadAll`/`ReadFrom`/`Scan`/`TailTruncatedBytes`/`appendDomainExpectedLocked`/旧 `scanFile` 截断实现及 `domain`/`filepath` import）、`wal/codec.go`（移除旧 `domain` codec 与 `domain` import）、`wal/open_strict.go`（按报告仅注释清理；当前锁定/状态机/错误分类逻辑完整）。
- 测试变更：`wal/wal_test.go`（旧测试迁至 strict 语义 + legacy fixture 测试构造）、`wal/append_expected_test.go`（9 处 `openWAL` → `openStrictWALForTest` + FZ-10 目标测试）、`wal/open_strict_test.go`（旧格式矩阵改 fixture、旧锁测试退役替换、FZ-01 目标测试）、`wal/codec_test.go`（删除 3 个旧 domain codec 测试与旧 helper、保留严格测试、新增 2 个 FZ-01 测试、`empty_events` 补充）。
- 未发现对白名单外文件的代码/测试修改；`engine`/`main`/`server` 生产代码仅保留 `domain` 纯 decimal/`MarketSpec` 包装用途（`engine/engine.go:36-273`、`main.go:264-276`），符合 V2 §7.5 第 3 点与 FZ-01 允许范围。

---

## 4. 旧路径退场与严格路径保留核对

### 4.1 旧在线路径移除（V2 §7.5 / DEC-02 移除形态）

| 要求（V2 §7.5 第 1/2 点、§8.1） | 独立核实结果 | 判定 |
|---|---|---|
| 移除生产 `wal.Open` | `wal/*.go` 无 `func Open`；全仓生产无 `wal.Open` 调用（仅注释） | 通过 |
| 移除 `(*WAL).Append(domain.EventBatch)` | `wal/wal.go` 无 `Append` 方法；`wal` 生产无 `domain` import；全仓生产无 `.Append(` 调用（仅注释） | 通过 |
| 移除 `ReadAll`/`ReadFrom`/`Scan`/`TailTruncatedBytes` | `wal/*.go` 无这些 `*WAL` 方法声明；全仓生产无调用；`wal` 测试无引用 | 通过 |
| 移除旧 `scanFile`/`allowTruncate` 截断路径 | `scanStrictFile(f, visit)` 为唯一扫描实现（`wal/wal.go:243-329`），无 `allowTruncate` 分支 | 通过 |
| 移除旧 domain codec：`payloadBatch`/`payloadEvent`/`encodePayload`/`encodeEvent`/`decodePayload`/`decodeEvent` | `wal/codec.go` 仅保留严格 codec 与 `validAssetID`/`validVisibleASCII`/`ValidClientOrderID`；旧符号无声明、无引用（`open_strict_test.go` 仅静态禁用名单含字符串） | 通过 |
| `wal` 生产无 `domain` import | `grep` 仅命中 `open_strict_test.go:937` 静态断言字符串；生产无命中 | 通过 |
| 旧格式 fixture 仅在 `_test.go` 构造 | `legacyDomainPayloadBytes`/`legacyDomainRecordBytes` 定义于 `wal/wal_test.go:105-145`，使用 `buildRecord` 写入旧 `CXWL` v1 帧头与旧 domain JSON 字段；无生产依赖 | 通过 |
| 旧路径不可达（FZ-01 静态） | `TestStage36FZ01OldOnlinePathUnreachable`（`wal/open_strict_test.go:895`）使用 `go/parser`+`go/ast` 遍历全部非 `domain` 生产 `.go` 文件（排除 `_test.go`/`docs`/`domain` 等），检查 `wal` 不得声明旧函数/类型/`WAL` 旧方法、不得 import `domain`；其他生产不得引用 `wal.Open`/旧方法/`domain.StateStore`/`EventBatch`/`NewStateStore`；`engine`/root 不得含 `CXSN` 字面量；实际 PASS，属真实 AST 检查而非表面 grep | 通过 |

### 4.2 严格路径与旧格式拒绝保留

- **唯一入口/严格 API**：`OpenStrict`（`wal/open_strict.go:74-238`）保留只读目录预检、`wal` 数据 fd 排他锁、目录白名单（包含遗留 `.lock` 名容忍但不依赖）、同 fd 全前缀严格扫描、`SnapshotValidator` 持锁回调、同 fd 续写、失败清理与 `ErrLocked` 并发例外；`AppendExpected`/`NextSequence`/`LastWALSequence`/`RecordCount`/`ReadAllRecords`/`Close`/`Path` 与 `writeFn`/`syncFn` 注入字段保留（`wal/wal.go:74-236`）。未发现状态机/错误分类/失败清理/`SnapshotValidator` 签名变化。
- **严格编解码**：`encodeStrictEventBatch`/`decodeStrictEventBatch`、帧头/CRC、`buildRecord`/`decodeHeader`/`validatePartialHeader`/`recordCRC`、严格 JSON 字段校验保持（`wal/codec.go:497`、`:2478` 等）；`ValidClientOrderID`（`wal/codec.go:44`）与包内 `validAssetID`（`wal/codec.go:2452-2464`，1..32 字节 `A-Z0-9_.-`）语义未变。
- **旧格式反射分类**：`looksLikeLegacyDomainPayload`（`wal/open_strict.go:348-419`）保留只读识别；`inspectSnapshotFormat` 对 `CXSN` 返回 `ErrLegacySnapshotFormat`、未知/空返回 `ErrUnsupportedSnapshotFormat`（`:301-325`）；`classifyStrictScanError` 保留 `ErrUnsupportedWALFormat`/`ErrCorruptWAL`/`ErrLegacyWALFormat` 分类（`:327-342`）。旧格式拒绝路径在测试中均验证文件字节（含 SHA-256）与目录条目不变。
- **旧数据兼容**：ADR-022 无迁移/无 fallback；仅识别拒绝并保持字节不变，测试覆盖。

---

## 5. 测试迁移/退役与 L3 证据核对

### 5.1 `wal/wal_test.go`（20 个顶层测试）

- 对照 HEAD 版本 20 个旧测试：每个均有迁移/退役映射并在 P5-D2 §4.1 记录原业务约束、处置与替代覆盖。独立核对：
  - 空/新建 WAL、空既有文件恢复、顺序追加/重开、大整数精度 + 永久幂等结果、重复/缺口/乱序拒绝、扫描缺口/重复拒绝、整表校验、损坏分类矩阵、中间损坏不截断、超大 payload 拒绝、截断尾拒绝不修改、单实例锁/跨进程锁、Close/重开续写、write/short-write/fsync 失败不可用、幂等 Close、多次重启连续、并发单胜者均保留且以严格路径断言（`wal/wal_test.go:149-1140`）。
  - 旧自动截断恢复语义（`TestOpenRecoversPartialTailHeaderAndPayload`）按规格 §6.3 退役，改为 `TestOpenStrictRejectsTruncatedTailWithoutModification`（`:710`），7 个场景均断言 `ErrCorruptWAL`+`ErrTruncatedRecord`（非法部分头另含 `ErrInvalidMagic`）且文件字节不变；`partial_write_failure_fails_strict_reopen`（`:971`）同样以严格拒绝替代旧截断恢复，符合严格路径非破坏性策略。
  - 旧 `ReadFrom` 过滤 API 退役，改为 `TestReadAllRecordsReturnsRecordsInOrderAndRejectsClosed`（`:440`），断言全部记录文件顺序及关闭后 `ErrClosed`；序号过滤归属 Engine（V2 §7.5/§8.1），替代合理。
  - 旧 `TestLegacyOpenLockCompatibilityWithOpenStrict`（整改期引入）随旧 `Open` 移除退役；替代由 `TestOpenStrictSingleInstanceLockMutualExclusion`、`TestOpenStrictConcurrentSingleWinner`、`TestOpenStrictIgnoresStaleLegacyLockFileAndLocksDataFD`、FZ-01 静态+行为测试与旧格式矩阵承担。
  - 旧 helper `openWAL`/`appendBatch` 已删除；新增 `openStrictWALForTest`（`:26-35`，调用 `OpenStrict`）与 `appendStrictBatch`；`assertDiskFile` 改为严格逐帧解码 + CRC + 无尾随字节检查（`:58-98`）。
  - `TestLockAcrossProcesses` 子进程 ready 文件移至数据目录外以符合严格目录白名单，仍验证跨进程 `ErrLocked` 与退出后重开追加。
  - 旧测试断言未降级：新实现增加错误分类 `errors.Is`、字节/目录不变、严格重开校验与 `ReadAllRecords` 深比较。

### 5.2 `wal/append_expected_test.go`（7 个顶层测试）

- 9 处 `openWAL(t, path)` 全部替换为 `openStrictWALForTest(t, path)`（`:28,45,71,96,119,227,246,263,282`），与 P5-D2 §4.2 一致。
- 6 个既有测试全部保留且实际 PASS：`TestAppendExpectedWritesAndReopens`、`TestAppendExpectedSequenceAndValidation`、`TestAppendExpectedRejectsInvalidBatchBeforeWrite`、`TestAppendExpectedConcurrentSameExpectedOnlyOneSucceeds`、`TestAppendExpectedFailureModes`（3 个子测试，包内 `writeFn`/`syncFn` 字段注入、defer close、不并行）、`TestNextSequenceClosedAndExhausted`。
- 既有并发测试抽取 `runConcurrentSameExpectedAppend`（channel barrier）与 `assertSingleExpectedWinnerErrors`；原断言（恰 1 成功、其余 `ErrSequence*`、序号/记录数 1）保留，并新增 FZ-10 目标测试 `TestStage36FZ10AppendExpectedConcurrentSingleWinner`（`:173`）：24 goroutines、单胜者、`LastWALSequence=1`/`RecordCount=1`/`NextSequence=2`、磁盘文件大小恰为单帧长度、`ReadAllRecords` 深比较唯一 batch、Close 后 `OpenStrict` 重开读回 1 条 seq 1 记录。

### 5.3 `wal/open_strict_test.go`（12 个顶层测试）

- 旧格式分类与矩阵（`TestOpenStrictLegacyWALClassification` `:290`、`TestOpenStrictHeaderAndCorruptionMatrix` `:327`）改用测试代码构造的 legacy payload/fixture，不再调用旧 `Open`/`encodePayload`；既有 20 个子场景均保留并增加 legacy full-batch/tail 场景，断言错误分类、文件字节与目录条目不变。
- 退役 `TestOpenStrictRejectsLegacyOpenLock` / `TestLegacyOpenRejectsOpenStrictLock`；新增 `TestOpenStrictIgnoresStaleLegacyLockFileAndLocksDataFD`（`:672`）：白名单 stale `.lock` 可打开、第二次 `OpenStrict` 得 `ErrLocked`、Close 后可重开读 0 记录、`.lock` 字节不变且不用于加锁、目录仅 `wal.log` 与 stale `.lock`。
- 既有严格测试保留并实际 PASS：`TestOpenStrictFreshAndReopen`、`TestOpenStrictRejectsWithoutModifyingDirectory`、`TestOpenStrictEmptyFileValid`、`TestOpenStrictSnapshotValidatorHook`、`TestOpenStrictFailureCleanup`、`TestOpenStrictInodeReplacement`、`TestOpenStrictConcurrentSingleWinner`、`TestStrictScanNoTruncateSignatureAndBehavior`（签名无 `allowTruncate`、截断尾不修改文件）。
- 新增 FZ-01 静态+行为测试 `TestStage36FZ01OldOnlinePathUnreachable`（`:895`）。

### 5.4 `wal/codec_test.go`（30 个顶层测试）

- HEAD 30 个测试中仅删除 3 个旧 domain codec 测试：`TestPayloadRoundTripFullBatch`、`TestPayloadEncodeRejectsInvalid`、`TestDecodePayloadRejectsInvalid`（另删除 `eventMeta`/`simpleBatch`/`fullBatch`/`rawRecordBytes`/`unknownEvent` 旧 helper 与 `domain`/`crypto/sha256` import）；P5-D2 §4.4 说明原约束由 FZ-01 round-trip、严格 WAL 大整数/幂等测试、`TestEncodeStrictEventBatchRejectsInvalidDTO`（新增 `empty_events`，`:412`）、`TestDecodeStrictEventBatchRejectsInvalid`、`TestValidateStrictPayloadRejectsInvalid` 等替代覆盖。独立核实严格等价约束存在且更强（未知字段/缺字段/null/重复/类型/枚举/溢出/小数/负时间/畸形 JSON/空事件）。
- 既有严格测试（含 `TestValidAssetID` `:667`、`TestStrictClientOrderIDValidation` `:1137`、`TestStrictResultUnionAllKindsRoundTrip` `:955`、`TestEncodeStrictEventBatchRejectsInvalidDTO` 等）保留；对既有严格测试的唯一断言变更是为 invalid DTO 表新增 `empty_events` 行，未削弱任何断言。
- 新增 FZ-01 目标测试 `TestStage36FZ01StrictSchemaCodecRoundTrip`（`:1213`）与 `TestStage36FZ01IdentifierLimitsRejected`（`:1379`）。

### 5.5 L3 记录完整性

- P5-D2 §4 逐测试列出原业务约束、迁移/退役理由与替代覆盖；P5-D3 §4 二次核验测试资产保护；覆盖授权要求的「分析并记录覆盖的业务约束与迁移证据」。
- 未发现未经 L3 授权删除/合并/改变语义的测试；未发现 Mock 替代真实 WAL/文件/锁边界（故障注入为明示的包内字段级 `writeFn`/`syncFn`/`strict*` 钩子，默认真实实现）。

---

## 6. FZ-01 / FZ-10 目标测试审查

| FZ | 目标测试 | 位置 | 独立核实的断言/真实有效性 | 证明边界 | 实际结果 |
|---|---|---|---|---|---|
| FZ-01 | `TestStage36FZ01StrictSchemaCodecRoundTrip` | `wal/codec_test.go:1213` | 断言 `strictPayloadJSONFields`/`strictAllEventTypes` 均为 19；构造 19 类 payload + 19 个事件 Envelope + Batch 编解码后重新编码字节相等；逐事件核对 type/scope/market/sequence/timestamp 与 payload JSON 字段深比较；>2^53 固定点整数（Price/OriginalSize/OrderID/ReservationID/MatchesSummary）精确保留；`ExpiresAt=nil`、`RetentionPolicy=permanent`；拒绝 unknown/missing/null/duplicate/wrong-type/enum/empty_events/malformed/uint64 溢出/小数/负 createdAt（含具体 sentinel） | 严格 Codec 编解码/拒绝路径；不证明持久化/断电 | PASS（独立执行 0.02s） |
| FZ-01 | `TestStage36FZ01IdentifierLimitsRejected` | `wal/codec_test.go:1379` | 5 个标识符字段（clientId 64、requestId 128、idempotencyKey 128、key 128、clientOrderId 64）分别验证 `!`、`~`、`!~`、最大长度 encode+decode 接受并 round-trip 相等；empty/over_max/space/newline/DEL/non_ascii 在 encode 与 decode 双方向均返回 `ErrInvalidPayload`；`ValidClientOrderID` 正反边界 | 严格编解码拒绝路径 | PASS（独立执行 0.03s） |
| FZ-01 | `TestStage36FZ01OldOnlinePathUnreachable` | `wal/open_strict_test.go:895` | 使用 `go/parser`+`go/ast` 实际解析全部非测试生产 `.go` 文件（跳过 `domain/`/`docs/` 等）：wal 不得声明旧顶层函数/旧 codec 类型/旧 `*WAL` 方法、不得 import `domain`；生产代码不得引用 `wal.Open`/旧 WAL 方法/`domain.StateStore`/`EventBatch`/`NewStateStore`；`engine/`/`main.go`/`server.go` 不得含 `CXSN` 字符串字面量。行为子测试构造 legacy `CXWL` v1 + 旧 domain JSON WAL 与 `CXSN` snapshot，断言 `ErrLegacyWALFormat`/`ErrLegacySnapshotFormat`、SHA-256 与字节不变、目录条目仅 `wal.log` / `wal.log.snapshot` | 静态源码 AST 可达性（非编译级类型检查，但含声明/选择器/import/字面量检查）+ 旧格式只读识别；不证明仓库外调用方 | PASS（独立执行 0.03s） |
| FZ-10 | `TestStage36FZ10AppendExpectedConcurrentSingleWinner` | `wal/append_expected_test.go:173` | 24 goroutines 经 `start` channel barrier 同时调用 `AppendExpected(1, batch)`；断言恰 1 成功、其余均为 `ErrSequenceDuplicate`/`ErrSequenceOutOfOrder`/`ErrSequenceGap`；`LastWALSequence=1`、`RecordCount=1`、`NextSequence=2`；原实例 `ReadAllRecords` 返回 1 条 seq 1 且 `reflect.DeepEqual(Batch, batch)`；Close 后文件大小等于单帧编码长度；`OpenStrict` 重开成功并读到 1 条 seq 1 记录 | goroutine barrier 并发单写者锁内单胜者；**非**真实断电/OS 崩溃/调度公平性证明 | PASS（独立执行 0.01s） |

补充核实：

- P5 相关 FZ-01（3 个）与 FZ-10 WAL 侧（1 个）测试名与 V2 §9.2/§9.4、规格 §7.3 精确一致；落位文件符合 §3.5B 白名单（FZ-01 在 `codec_test.go`/`open_strict_test.go`，FZ-10 在 `append_expected_test.go`）。
- Engine 侧 FZ-10 目标测试（`TestStage36FZ10FailedAppendNoPublish`、`TestStage36FZ10PublishSameCandidate`）属既有 P2 范围，本轮未改、未在本报告中作为 P5 新增重新验收（全量回归 PASS 仅证明未回归）。
- FZ-01～FZ-11 全矩阵最终逐项证据属 P6，本轮未执行（`NOT COVERED`）。

---

## 7. 新测试规范（`references/testing.md`）符合性

| 规范项 | 核实结果 | 判定 |
|---|---|---|
| 测试目的说明（行为/条件/预期/防回归） | 新/迁移的 `wal_test.go`、`append_expected_test.go` 全部测试均有 `// TestXxx` 意图注释；`new`/migrated 的 legacy 分类、矩阵、stale `.lock`、FZ-01/FZ-10、严格截断/损坏/锁/重启/失败注入测试注释均说明业务不变量与防回归目标，非空泛套话 | 基本符合（见 MINOR-03） |
| 注释与断言一致性 | 逐项对照 FZ-01、旧格式矩阵、截断尾、锁、故障注入、并发单胜者测试：注释目标与断言基本一致；发现 `TestStage36FZ10...` 对「strict reopen decodes exactly that batch」的直接断言不足（仅校验数量/序号，batch 内容通过关闭前同一文件的 `DeepEqual`、精确单帧文件大小与严格重开成功间接支撑），以及 `TestAppendExpectedWritesAndReopens` 注释称恢复 decoded strict batch 而断言仅抽查部分字段（见 MINOR-02） | 基本符合（非阻塞） |
| 表驱动子测试命名 | 新增/修改测试场景名具体（`unknown_field`、`over_max`、`partial_write_failure_fails_strict_reopen`、`del_0x7f`、`legacy_tail_after_valid`、`client_id/over_max` 等），无 `case1`/`normal` 类空名 | 符合 |
| 并发测试证明边界 | channel barrier；注释/报告说明单胜者不变量与非断电证明；未用 sleep 决定通过（`TestLockAcrossProcesses` 仅用带 10s 超时的 readiness 轮询，见 INFO-02） | 符合 |
| 故障注入证明边界 | `TestAppendExpectedFailureModes`、`TestAppendExpectedFailureMakesInstanceUnusable`、`open_strict_test` 注入点注释均明示包内函数字段级模拟故障，不冒充真实磁盘/断电；`defer` 恢复/不并行（`open_strict_test` 注入测试未 `t.Parallel()`） | 符合 |
| 旧测试资产保护/L3 | 删除/退役/语义变更仅限 4 个指定测试文件旧路径测试；原业务约束与替代覆盖记录完整；未降低断言、未 Mock 关键字边界 | 符合 |
| 无跳过/伪造 | `wal/*_test.go` 无 `t.Skip`、无随机数、无伪造输出；测试名与报告一致 | 符合 |

---

## 8. 问题清单

> 级别定义：BLOCKER（阻断/正确性/安全/范围越权）、MAJOR（重要缺陷/约束缺失）、MINOR（局部不精确/规范偏差，非阻塞）、INFO（观察/建议）。

### MINOR-01：P5-D2 报告中的两处统计口径与现场不一致

- **证据**：P5-D2 §6（`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_LEGACY_RETIREMENT_V1.md:212`）写 `git diff --stat -- wal` 为「1183 insertions / 1305 deletions」、「`wal` 测试函数共 69 个（含子测试）」；独立执行 `git diff --numstat -- wal` 实际为 **1186 insertions / 1305 deletions**（103+73+477+28+505）；69 是 4 个 P5 测试文件的**顶层** `func Test*` 数量（不含子测试），且 `wal` 包合计为 74 个顶层测试（含未改的 `schema_test.go` 5 个）。同一报告的 `git diff --binary -- wal | sha256sum` 与现场一致，说明为统计笔误。
- **影响**：不改变实现/测试正确性，但降低报告数字的可审计性。
- **建议**：后续文档维护（另行授权）更正为 1186 / 1305，并将「69 个（含子测试）」改为「4 个文件共 69 个顶层测试函数（不含子测试）；`wal` 包顶层共 74 个」。

### MINOR-02：FZ-10 测试注释/报告对「严格重开读回唯一 batch」的断言覆盖略窄于表述

- **证据**：`wal/append_expected_test.go:167-171` 注释称「one frame is present on disk and strict reopen decodes exactly that batch」；P5-D3 §3 写「`ReadAllRecords` 与严格重开读回唯一 batch」。实际 `wal/append_expected_test.go:186` 对关闭前 `w.ReadAllRecords()` 做了 `reflect.DeepEqual(records[0].Batch, batch)`，但重开后的断言 `:214` 仅为 `len(reopenedRecords) != 1 || reopenedRecords[0].WALSequence != 1`，未对重开得到的 `Batch` 做深比较（仅间接由关闭前同文件 `DeepEqual`、精确单帧文件长度 `:195-202` 与严格重开解码成功支撑）。另 `TestAppendExpectedWritesAndReopens` 注释称恢复 decoded strict batch，实际断言仅校验 `WALSequence`/`CommandType`/`FrameTimestamp`（`wal/append_expected_test.go:52-64`）。
- **影响**：按 `references/testing.md` §8，注释声称的直接证明范围略超出 reopened 断言；但批次内容已由同一文件的关闭前 `ReadAllRecords` 深比较与精确文件大小实质覆盖，不构成伪造或关键覆盖缺失。
- **建议**：在 P6 或后续 L2-TEST 维护中补充 `if !reflect.DeepEqual(reopenedRecords[0].Batch, batch) { ... }`（以及必要时完整 batch 断言），或微调注释/报告的证明边界表述。

### MINOR-03：P5 修改的既有测试缺少测试意图注释，P5-D2 §4.5 的「所有新增及迁移/改写」表述略过度

- **证据**：`wal/codec_test.go:406` `TestEncodeStrictEventBatchRejectsInvalidDTO` 在本轮新增 `empty_events` 表项（`:412`），但函数上方无 `// Test...` 意图注释；同日独立扫描显示 `wal/codec_test.go` 28 个既有严格测试与 `wal/open_strict_test.go` 8 个既有严格测试亦无意图注释（多为 P5 前的 M-D5/P2 既有测试，非本轮重写）。P5-D2 §4.5 称「所有新增及迁移/改写的 `Test*` 函数补充 `// TestXxx` 意图注释」，与现场不完全一致。
- **影响**：不符合 `references/testing.md` §2/§3 的「优先提供测试目的注释」推荐，且报告表述略高于实际；既有测试属 P5 前测试资产债，本轮未扩大修改范围亦合理。
- **建议**：在报告或 P6 测试维护中区分「新增/迁移测试已补注释」与「P5 前既有测试注释债」；如获授权，应为 `TestEncodeStrictEventBatchRejectsInvalidDTO` 补充意图注释。

### INFO-01：`wal/open_strict.go` 与 `wal/open_strict_test.go` 为未跟踪文件，无 P5 前基线可独立 diff

- **证据**：`git status --short -- wal` 显示两文件为 `??`；无法从 HEAD 证明 P5-D2 所述「`open_strict.go` 仅注释清理」。但当前 `wal/open_strict.go:23-478` 的严格状态机、锁、错误分类、失败清理与 `SnapshotValidator` 签名均符合 V2 §7.5/§8 要求，全部严格测试、`-race` 与 FZ 目标测试通过；P5-D2 §2.1/§7 亦如实标注该基线 `UNKNOWN`。
- **影响**：不影响当前行为正确性；仅影响对「仅注释」声明的历史可证明性。
- **建议**：维护者在后续 Commit 或基线记录中保留这些文件的最终快照/指纹；无需本任务修改。

### INFO-02：`TestLockAcrossProcesses` 使用 10ms 轮询 sleep 等待子进程 ready 标记

- **证据**：`wal/wal_test.go:844` `time.Sleep(10 * time.Millisecond)` 位于带 10 秒 deadline 的 ready 文件轮询循环（`:840-847`）；该模式来自 HEAD 既有测试的迁移，`sleep` 不决定断言结果，仅等待子进程发出 ready 文件，超时报错。
- **影响**：不构成并发正确性问题；与 V2 §9.1「禁止 sleep/随机时序决定并发测试通过」精神存在轻微风格差异（通过条件由 ready 标记与锁行为决定，而非固定 sleep）。
- **建议**：后续可改为 stdin/stdout 管道握手；当前不阻塞。

### INFO-03：FZ-01 静态检查的选择器规则较宽（潜在未来误报）

- **证据**：`wal/open_strict_test.go:950-970` 对任意生产代码的 `.ReadAll`/`.ReadFrom`/`.Scan`/`.TailTruncatedBytes` 及非 `wal` 包的 `.Append` 选择器一律判失败，不区分接收者类型。
- **影响**：当前仓库通过且未发现误报；未来若其他包新增合法 `.Scan`/`.Append` 方法调用（非 WAL 类型），可能触发误报。
- **建议**：P6 或后续可限定 `wal` 包接收者/`x` 对象类型，或保留宽规则并在注释说明；非阻塞。

### INFO-04：P5 窗口内决策记录与 Manifest 的文档修改属于 L2-DOC/Maintainer 工作流

- **证据**：2026-12-24 09:50:31 两份决策记录（`STAGE3-6_DECISION_RECORD_FLEXIBLE_MODE_P5_P6_AUTHORIZATION_V1.md`、`STAGE3-6_TASK_AUTHORIZATION_P5_P6_V1.md`）与 09:59:39 `docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md` 的 mtime 在当日清单中；内容为授权/Manifest §13 状态登记（P5-D1/D2/D3 VERIFIED、P5-D4 IN_PROGRESS），与 P5-D2/D3 的 9 个实施文件不重叠。
- **影响**：不属于 P5 实施越权；记录以避免将维护者文档操作误归因于实施者。
- **建议**：无需处理。

---

## 9. 测试与未覆盖项分类

| 项 | 状态 | 依据/说明 |
|---|---|---|
| 范围/授权/L3 合规 | **PASS** | 2026-12-24 修改清单、mtime、`git status`/`git diff --cached`、无 `*_extra_test.go` |
| 旧在线 WAL 路径生产移除/不可达 | **PASS** | grep 独立核实 + FZ-01 AST 静态测试 + 行为测试 |
| 严格 API/状态机/错误分类/旧格式拒绝字节不变 | **PASS** | `wal/open_strict.go` 源码核对 + `TestOpenStrict*` 全系列 + 旧格式矩阵/legacy 测试 |
| 旧 WAL 测试迁移/退役与业务约束替代 | **PASS** | 逐文件映射核对 + P5-D2/P5-D3 记录 + 实际执行 |
| FZ-01（3 个目标测试） | **PASS**（严格 codec/标识符/AST 不可达+旧格式拒绝范围） | 实际命令 4 项中 3 项 PASS；不替代 P6 全矩阵 |
| FZ-10 WAL 侧（`TestStage36FZ10AppendExpectedConcurrentSingleWinner`） | **PASS**（WAL 并发单胜者范围） | 实际 PASS；非断电/非 Engine 侧验收 |
| `go test -count=1 ./...` | **PASS** | 6 包全部 ok，exit 0 |
| `go test -race -count=1 ./...` | **PASS** | 6 包全部 ok，exit 0，无 race |
| `go vet ./...` / `git diff --check` / `gofmt -l` | **PASS** | 无输出，exit 0 |
| `go test -cover -count=1 ./wal/` | **PASS（观察值）** | 76.2%，非门槛、非完整性证明 |
| FZ-01～FZ-11 全矩阵逐项验收 | **NOT COVERED** | P6 范围，本轮未授权/未执行；不得用 `go test ./...` 替代 |
| Engine 侧 FZ-10 目标测试（`FailedAppendNoPublish`/`PublishSameCandidate`） | **NOT COVERED（P5 未改/未重新验收）** | 属 P2 既有测试；全量回归 PASS 仅证明未回归 |
| 真实断电、硬件缓存丢失、OS 崩溃、网络/共享文件系统语义 | **UNKNOWN** | 本轮仅函数级故障注入与 goroutine/子进程锁测试，不能证明断电 |
| 仓库外调用方对已移除 `wal` API 的依赖 | **UNKNOWN** | 仓库内无生产调用方；仓库外不可核实 |
| `wal/open_strict.go`/`wal/open_strict_test.go` 相对 P5 前的精确 diff | **UNKNOWN** | 既有未跟踪文件，无 HEAD 基线；当前功能/测试符合设计 |
| 仓库外 FZ/SIGKILL/固定种子 Reference 等 P6 专项 | **NOT COVERED** | 不在 P5 实施范围 |
| P5 用户验收（P5-D5）/ Commit / Push / 部署 | **NOT COVERED（未授权）** | 本报告不构成授权或验收 |

---

## 10. 独立性、限制与最终声明

- **独立性**：reviewer-p5 未参与 P5 实施、未参与 V2 设计或既有 Stage 3.6 整改/实现/审查；本报告仅依据只读获取的代码/文档/Git 状态与实际执行的只读命令。唯一的写入为本报告文件 `docs/stages/stage3/stage3-6/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_LEGACY_RETIREMENT_V1.md`。
- **限制**：① `wal/open_strict.go` 与 `wal/open_strict_test.go` 无 Git 基线（未跟踪），无法独立重放 P5 前的精确 diff（见 INFO-01）；② 本次未执行 P6 FZ 全矩阵、真实断电/硬件缓存丢失或仓库外调用方检查；③ 测试结果仅代表本地环境 `go1.24.13`/Linux 5.4 下的实际执行。
- **最终声明**：P5 实施在本次审查范围内满足已批准 V2 设计（§3.4 P5、§3.5、§7.5、§8.1、§9.2/§9.4、§10）、`DEC-02` 移除形态、`TA-STAGE3-6-P5P6-2026-12-23` 授权与 `references/testing.md` 实质要求；结论 **`PASS`**（0 BLOCKER / 0 MAJOR / 3 MINOR / 4 INFO）。该结论不替代 P5-D5 用户验收，不授权 P6、Commit、Push、合并、部署，不改变真实断电 `UNKNOWN` 与 FZ 全矩阵 `NOT COVERED` 状态。
