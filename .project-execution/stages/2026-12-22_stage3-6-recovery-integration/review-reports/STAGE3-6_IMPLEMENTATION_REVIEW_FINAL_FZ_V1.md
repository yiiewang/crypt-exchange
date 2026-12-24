# STAGE3-6_IMPLEMENTATION_REVIEW_FINAL_FZ_V1.md — Stage 3.6 P6 最终验收测试与证据实施独立审查报告

> **文档性质：INDEPENDENT IMPLEMENTATION REVIEW（独立实施审查 / Manifest `P6-D3`）**
>
> - **Task ID / Revision**：`PE-S36-INT-P6-IR-001` / `Rev 1`（仅对当前输入版本与授权范围有效；输入或范围变化须由 Maintainer 更新任务并重新审查）。
> - **独立审查主体 / 方式**：独立 Reviewer agent（`reviewer-p6`）编写。该 agent **未参与** P6 实施/测试（`PE-S36-INT-P6`）、**未参与** V2 设计（N-D1-V2）及既有 Stage 3.6 整改/P1～P5 实施与审查；仅以只读方式独立检查 P6 实施/测试报告、P6 测试文件、权威设计/规格/决策/授权/Manifest、`references/testing.md`、当前代码与 Git/文件系统状态，并实际执行只读验证命令；**仅创建本报告文件**。
> - **审查对象**：
>   - P6 实施报告（P6-D2）：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_FINAL_FZ_V1.md`（108 行；SHA-256 `a449ca4a967b98e9f3e19b69ec71d6355b43f263f20fec7e4ebc62401e043380`）。
>   - P6 测试报告（P6-D3 输入）：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_FINAL_FZ_V1.md`（172 行；SHA-256 `398248dd17290c04f81ec2543dd903f03ff3dfc5349856a3e5ba06280db77c75`）。
>   - P6 测试落位文件（9 个）：`wal/codec_test.go`、`ledger/batch_validation_test.go`、`ledger/idempotency_test.go`、`ledger/apply_test.go`、`ledger/order_test.go`、`ledger/reservation_test.go`、`ledger/settlement_test.go`、`engine/execution_test.go`、`engine/persistence_test.go`；以及未改动但承载既有 FZ 目标测试的 `wal/append_expected_test.go`、`wal/open_strict_test.go`。
>   - Git 基线：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区；`git diff --binary | sha256sum` = `e884e74e966f9ad1c387a26ef260a8d1967250e11cfdd8ad18825dd221990213`；`Commit=UNVERIFIED_DUE_TO_NO_COMMIT`（DEC-09）。
> - **权威与对照输入**：
>   - 权威设计（独立审查 PASS）：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（SHA-256 `af02a23786bfa36b9a9aa39e790c987485e68da5a647e908520dfa30b3ff8e1a`；重点 §3.4 P6、§3.5B、§9.1～§9.5、§10、§11）。
>   - 规格：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（SHA-256 `25fec0bd614407c6914534ce3413a11d6085eb0393b5e785e11baf073187c20d`；§4～§8，尤其 §7.1/§7.2/§7.3）；`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`；`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`；`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`；`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`（ADR-022）。
>   - 决策/授权：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_DEC_APPROVAL_P1_AUTHORIZATION_V1.md`（DEC-01～11 批准）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_FLEXIBLE_MODE_P5_P6_AUTHORIZATION_V1.md`（FLEXIBLE）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P5_P6_TASK_AUTHORIZATION_V1.md`（`TA-STAGE3-6-P5P6-2026-12-23`，ACTIVE，SHA-256 `d8342824039972c3c918a71e5dbd8b89eaf18107c82b331b8cd4015aa03d0033`）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §12～§14。
>   - 新测试规范：`/root/.codebuddy/skills/project-execution/references/testing.md`（264 行；SHA-256 `0429705dcf2c6d6db85d8736968804f3717d35933872249923130574e79fac2f`）。
> - **审查日期**：2026-12-24（UTC 2026-12-24T02:2x；环境时钟）。
> - **环境**：`go version go1.24.13 linux/amd64`；`Linux 5.4.241-1-tlinux4-0017.12 x86_64`。
> - **范围与限制**：只读检查仓库代码/测试/文档/Git 状态，并只读执行下文列出的验证/定向命令；**仅创建本报告文件**。未修改任何生产/测试/报告/设计/其他文档；未执行任何 Git 写操作（无 Commit/Push/Reset/Checkout/Stash/Clean/修改索引）；未删除/覆盖任何既有文件。`ledger/batch_validation_test.go`、`ledger/idempotency_test.go` 为既有未跟踪文件，无 Git 基线可直接 diff；其 P6 前后差异只能结合 mtime、报告与内容盘点判断（见 §10 限制）。
> - **重要声明**：**本报告的 `PASS` 仅表示 P6 实施/测试与 P6-D2 报告在本次审查范围内符合已批准 V2 设计、规格 §7.3、Task Authorization 与 `references/testing.md` 的实质要求，未发现 BLOCKER/MAJOR；存在 5 项 MINOR / 3 项 INFO 非阻塞意见（§8）。不等于用户验收/P6-D4，不授权 Commit/Push/合并/部署，也不代表 Stage 3.6 整体验收已完成。**

---

## 1. 审查结论

**主结论：`PASS`（实施层通过；存在 5 项 MINOR、3 项 INFO，均为非阻塞的测试精度/报告计数/措辞问题，无 BLOCKER/MAJOR、无测试造假、无断言弱化、无范围越权、无生产代码修改）。**

统计：**0 项 BLOCKER、0 项 MAJOR、5 项 MINOR、3 项 INFO**（详见 §8）。

具体含义：

1. **范围/授权合规**：P6 窗口（P5 独立审查 `2026-12-24 10:04:15` 之后）实际写入为 9 个 V2 §3.5B 白名单测试文件（`10:09:49`～`10:16:29`）与 2 份 P6 报告（`10:18:28`/`10:19:12`）；**生产代码零改动**（`wal/*.go` 非测试的 mtime 为 `09:53:34`～`09:56:29`，属 P5 窗口；`engine/*`、`ledger/*`、`matching/*`、`main.go`、`server.go` 均为 2026-12-23 及更早）；`go.mod`/`go.sum`、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`domain/*`、既有 docs、V1/V2 设计/决策/审查报告未改；无 `*_extra_test.go`；无已暂存改动；HEAD 未变。窗口内 `docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md`（`10:19:33`）为 Maintainer 的 L2-DOC 状态记录更新，属授权范围（见 INFO-01）。
2. **FZ-01～FZ-11 目标测试名完整且真实通过**：对照 V2 §9.2 / 规格 §7.3，**25 个唯一目标测试名全部存在**（函数实例 27 个；FZ-04 `TestStage36FZ04ResultSequenceHashMatch`、FZ-08 `TestStage36FZ08ZeroValuePreservation` 各在 wal+ledger 双落位；无缺失、无多余）；全部目标测试实际执行 PASS（`go test`、`go test -race -count=1 ./...` 及定向/重复 race）。
3. **断言真实有效**：逐项阅读 27 个 FZ 目标函数与 `TestStage36PlacementSeqInvariant`/`TestStage36SettlementTradeOrderbookCrossInvariant`/`TestStage36FixedSeedModelReference`，断言覆盖 V2 §9.2 核心要求（19 类 payload 严格 Codec/round-trip/拒绝、永久幂等与 Snapshot+Replay+重启、10 命令 Scope/RequestHash 独立 SHA-256 复算、Result Union/序列/Hash、Envelope Scope 隔离、模拟入账无 Reservation/伪造拒绝、Funding CREATED 唯一/双向闭合、零值保留与零金额拒绝、Funded Order 字段冻结/REJECTED 无资金事实、AppendExpected 并发单胜者/失败不发布/同一 Candidate、来源唯一键含 reservationId 等）；未发现 `t.Skip`、以 sleep/随机决定并发、空断言或用 Mock 替代真实 WAL/Snapshot/文件系统/子进程边界（`engine/recovery_test.go:581` 的 SIGKILL 平台不支持 `t.Skipf` 为既有 P2 测试，Linux 上实际执行 PASS，不属 P6 改动）。
4. **Reference 独立**：`TestStage36FixedSeedModelReference`（`engine/execution_test.go:1948`）固定 `seed=20261224`，测试内 Reference 从 WAL records 独立重建并由 `assertFixedSeedReferenceMatches` 逐集合深比较；Reference 区段（`engine/execution_test.go:930-1937`）未调用生产 `ledger.ApplyBatch`/`matching.Plan*`/`ledger.*RequestHash`，RequestHash/ConfigHash/DEC-10 SYSTEM 最小 ACTIVE 选择均为独立复算；失败输出 seed 与操作序列。
5. **测试资产保护合规**：P6 未删除/合并测试、未改变既有测试语义；对既有测试仅补充意图注释与增强断言（`TestStage36FZ02IdempotencyRetentionPermanent`、`TestStage36FZ03CommandScopeMatrix`、`TestStage36FZ05IdempotencyScopeIndependent`、`TestStage36FZ10FailedAppendNoPublish`、`TestStage36FZ10PublishSameCandidate`）。函数数核对：`wal/codec_test.go` 30→32（P5 审查记录 30，现 32）、`engine/execution_test.go` 21→22（+`TestStage36FixedSeedModelReference`）、`engine/persistence_test.go` 10→11（+`TestStage36FZ02IdempotencySurvivesSnapshotReplayRestart`）；`wal/append_expected_test.go`（7）、`wal/open_strict_test.go`（12）、`wal/wal_test.go`（20）未在 P6 窗口改动（mtime 09:55～09:57）。
6. **报告基本一致**：HEAD、`git diff --binary` SHA-256、9 个 P6 测试文件 SHA-256、全量/race/cover 覆盖率（root 87.4%、domain 68.5%、engine 78.7%、ledger 77.9%、matching 87.2%、wal 76.8%）、定向命令 PASS 与现场一致；DEC-09 未提交口径正确；真实断电/OS/网络文件系统/真实 syscall 故障等未覆盖项如实标 `UNKNOWN`/`NOT COVERED`，未将 SIGKILL/函数级注入冒充断电；未声称用户验收/Commit/Push。存在报告计数与少量测试精度问题（§8 MINOR）。
7. **不能误读**：`PASS` 不构成 P6-D4 用户验收，不授权 Commit/Push/合并/部署；真实断电/硬件缓存丢失保持 `UNKNOWN`；未证明仓库外调用方与运维流程状态。

---

## 2. 审查方式、输入基线与独立执行命令

### 2.1 输入基线（本报告写入前）

| 项目 | 独立核实结果 |
|---|---|
| 分支 / HEAD | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556`（与报告一致；未变） |
| `git status --short --untracked-files=all` | 100 行：**39 `M` + 9 `D` + 52 `??`**（相对 HEAD 的累计工作区，含既有 WIP、整改、P1～P6） |
| `git diff --cached --stat` | 无输出（无已暂存改动） |
| `git diff --stat` | 48 files changed, 10495 insertions(+), 14576 deletions(-)（累计工作区，含 P1～P5 既有改动） |
| `git diff --binary \| sha256sum` | `e884e74e966f9ad1c387a26ef260a8d1967250e11cfdd8ad18825dd221990213`（与 P6-D3 §7 完全一致） |
| P6 测试文件 SHA-256 | 9/9 与 P6-D3 §7 的记录逐字符一致（见 §2.3） |
| P6-D2 / P6-D3 | 108 行 / 172 行；可读完整；SHA-256 见顶部元数据 |
| `find . -type f -newermt '2026-12-24 10:04:00'`（排除 `.git`） | 13 项：P5 审查报告（10:04:15）、9 个 P6 白名单测试文件（10:09:49～10:16:29）、2 份 P6 报告（10:18:28/10:19:12）、`docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md`（10:19:33，Maintainer L2-DOC 状态更新）；**无生产代码/禁止文件** |
| 生产代码 mtime | `wal/wal.go` 09:53:34、`wal/open_strict.go` 09:53:48、`wal/codec.go` 09:56:29（均早于 P5 审查 10:04，属 P5）；`engine/*` 11:12～12:42（12-23）、`ledger/*` 12-19～12-23、`matching/*` 12-22～12-23、`main.go` 12-23 11:12、`server.go` 12-23 11:13 |
| 禁止文件 mtime | `go.mod`/`go.sum` 2026-12-16；`CHANGELOG.md`/`AGENTS.md` 2026-12-22；`Makefile` 2026-12-22；`orderbook/` 不存在（保持删除）；`docs/STAGE3_6_IMPLEMENTATION_SPEC.md`、`docs/STAGE3_EVENT_SCHEMA.md`、`docs/STAGE3_TEST_PLAN.md`、`docs/IMPLEMENTATION_STATUS.md`、`docs/ARCHITECTURE_DECISIONS.md` 均为 2026-12-22 及更早 |
| 权威设计/授权 | V2 SHA-256 `af02a237...b3ff8e1a`（与既有 PASS 审查一致）；Task Authorization `d8342824...03d0033`（ACTIVE） |
| 测试规范 | `references/testing.md` 264 行已读取并对照 |

### 2.2 本次实际执行的只读命令与结果（均在 `/data/workspace/crypt-exchange` 执行）

| # | 命令 | 退出码 | 实际结果 |
|---|---|---|---|
| 1 | `git status --short --untracked-files=all` | 0 | 39 M + 9 D + 52 ??（累计）；无已暂存 |
| 2 | `git diff --stat` / `git diff --check` | 0 / 0 | 48 files changed；`git diff --check` 无输出 |
| 3 | `git diff --binary \| sha256sum` | 0 | `e884e74e966f9ad1c387a26ef260a8d1967250e11cfdd8ad18825dd221990213`（与报告一致） |
| 4 | `gofmt -l <9 个 P6 测试文件>` | 0 | 无输出（全部格式合规） |
| 5 | `go test ./...` | 0 | `ok root (cached); domain (cached); engine (cached); ledger (cached); matching (cached); wal 0.451s` |
| 6 | `go test -count=1 ./...` | 0 | `ok root 1.307s; domain 0.008s; engine 3.467s; ledger 0.216s; matching 0.035s; wal 0.516s` |
| 7 | `go test -race ./...` | 0 | `ok root/domain/engine/ledger/matching (cached); wal 3.461s` |
| 8 | `go test -race -count=1 ./...` | 0 | `ok root 3.663s; domain 1.031s; engine 9.011s; ledger 1.777s; matching 1.215s; wal 3.484s` |
| 9 | `go vet ./...` | 0 | 无输出 |
| 10 | `go test -cover -count=1 ./...` | 0 | `root 87.4%; domain 68.5%; engine 78.7%; ledger 77.9%; matching 87.2%; wal 76.8% of statements`（与报告完全一致；仅观察值） |
| 11 | `go test -count=1 -v ./wal/ -run 'TestStage36FZ'` | 0 | 6 个顶层目标测试 PASS（24 goroutine FZ10、FZ01×2、FZ08、FZ04、FZ01OldPath；含全部子测试），`ok wal 0.114s` |
| 12 | `go test -count=1 -v ./ledger/ -run 'TestStage36FZ\|TestStage36PlacementSeqInvariant\|TestStage36SettlementTradeOrderbookCrossInvariant'` | 0 | **17 个顶层目标测试** PASS（15 个 FZ + 2 个 §9.3 不变量；含全部子测试），`ok ledger 0.070s`（报告写 18 个，见 MINOR-02） |
| 13 | `go test -count=1 -v ./engine/ -run 'TestStage36FZ\|TestStage36FixedSeedModelReference\|TestStage36SubprocessSIGKILL\|TestStage36PlacementSeqInvariant'` | 0 | 9 个顶层测试 PASS（FZ05/FZ10×2/FZ02/FZ03、FixedSeed、FZ02 IdempotencySurvivesSnapshotReplayRestart、2 个 SIGKILL），`ok engine 0.851s` |
| 14 | `go test -count=1 -v ./matching/ -run 'TestStage36PlanManagementCommands\|TestStage36SimulatedCreditPlannerDeterministicSystemAccount\|TestStage36ManagementPlanRejectsNegativeCreatedAt\|TestStage36CreateAssetRejectsInvalidAssetID'` | 0 | 4 个 Planner 支撑测试 PASS（含子测试），`ok matching 0.016s` |
| 15 | `go test -count=1 -v ./... -run 'TestStage36\|TestHTTP\|TestStage236'` | 0 | 全部包 `ok`（root 1.137s、domain no tests to run、engine 3.273s、ledger 0.171s、matching 0.029s、wal 0.111s）；无 FAIL/SKIP |
| 16 | `go test -race -count=5 ./wal/ -run 'TestStage36FZ10\|TestAppendExpectedConcurrentSameExpectedOnlyOneSucceeds'` | 0 | `ok wal 1.190s`（重复 race 稳定） |
| 17 | `go test -race -count=5 ./engine/ -run 'TestStage36FZ\|TestStage36FixedSeedModelReference\|TestStage36SubprocessSIGKILL'` | 0 | `ok engine 13.869s`（重复 race 稳定） |
| 18 | `go test -race -count=5 ./ledger/ -run 'TestStage36FZ\|TestStage36PlacementSeqInvariant\|TestStage36SettlementTradeOrderbookCrossInvariant'` | 0 | `ok ledger 2.750s`（重复 race 稳定） |
| 19 | `sha256sum <9 个 P6 测试文件>` | 0 | 9/9 与 P6-D3 §7 完全一致（下表） |
| 20 | 静态扫描 `t.Skip` / `time.Sleep` / `t.Parallel` / `testify`（9 个 P6 文件） | 0 | 无 `t.Skip`、无 `time.Sleep`、无 `t.Parallel`、无 testify 引用；唯一随机数使用为固定种子 `rand.New(rand.NewSource(seed))`（`engine/execution_test.go:1963`） |
| 21 | Python 核对目标测试名/注释/数量 | 0 | 25 个唯一目标名全部存在、0 缺失、0 多余、27 个函数实例；P6 目标/专项 30 个函数均有紧邻 `// TestXxx` 意图注释 |

**未执行/未声称**：真实断电、硬件缓存丢失、OS 崩溃后持久化语义、网络/共享文件系统 `flock`/inode/rename 目录 fsync 语义（保持 `UNKNOWN`）；真实 OS/syscall 故障注入（`NOT COVERED`）；仓库外调用方检查（`UNKNOWN`）；`-race -count=10` 未跑（跑至 `-count=5`）；未执行任何 Git 写操作。

### 2.3 目标测试名与文件指纹独立核对

- **目标测试名**：以 V2 §9.2 / 规格 §7.3 清单为准（25 个唯一名称）逐一匹配当前仓库 `_test.go`：
  - 匹配结果：`targets=25, found_unique=25, instances=27, missing=0, extra=0`。
  - 双落位（V2 §9.2 建议落位与报告一致）：`TestStage36FZ04ResultSequenceHashMatch`（`ledger/batch_validation_test.go:428` + `wal/codec_test.go:1690`）；`TestStage36FZ08ZeroValuePreservation`（`wal/codec_test.go:1546` + `ledger/order_test.go:1082`）。
  - 其余 23 个目标名各 1 处：FZ-01×3、FZ-02×2、FZ-03×3、FZ-04×2（其中 1 个双落位计为 3 函数）、FZ-05×2、FZ-06×2、FZ-07×2、FZ-08×2（双落位计 3 函数）、FZ-09×2、FZ-10×3、FZ-11×2。
  - 注意：报告写“共 26 个目标名 / P1～P5 已落位 12 个 / 本轮补齐 14 个”；独立核对实际为 25 个唯一目标名、27 个函数实例；P2/P5 既有报告可追溯的 P6 前目标名为 9 个（FZ01×3、FZ10 WAL×1 由 P5；FZ02/FZ03/FZ05/FZ10×2 由 P2），P6 新增 16 个唯一名称 / 18 个函数实例。详见 MINOR-02。
- **9 个 P6 测试文件 SHA-256（独立计算，全部与 P6-D3 §7 一致）**：

| 文件 | SHA-256（独立计算 = 报告记录） |
|---|---|
| `wal/codec_test.go` | `ee14c8f40e093eb3f22774f35b9c539cd30b3f2b1aaf733fdd20d96945dbcaca` |
| `ledger/batch_validation_test.go` | `989c58de7762534dceec542241f933b145dc1d36c1715afb4742f07bdd468b5a` |
| `ledger/idempotency_test.go` | `33ff864fbcc956bf07c5fa52c993e9304a88ba22aceb9e381a4f367352a488cd` |
| `ledger/apply_test.go` | `6577b0ac159cf116a14036f0aa70fb1c62858168520f2180900571d25351eeaa` |
| `ledger/order_test.go` | `e8d8edc0246159a8eab79b5738d20df01a6c5c9016a8a3eed8cc242f728cd24d` |
| `ledger/reservation_test.go` | `b3fe94d04af4a2d8d96a758b5912778217f06b7855c0308150a0229d7f29ba8a` |
| `ledger/settlement_test.go` | `06b79fa308ea329d1df5637745c4c8d6a56c3a518298b14e884ad89ff25ca4c6` |
| `engine/execution_test.go` | `bbdda6df1bda6cee2b2492d537ecca308f2d538dd37adf8b9d93aaa2d0526a01` |
| `engine/persistence_test.go` | `65c34427d375067cc7431243d03677456c4641ea0cd22756a1c763e020db735b` |

---

## 3. 范围 / 授权 / 生产未改核对

| 核查项 | 独立结果 | 证据 | 判定 |
|---|---|---|---|
| 允许的测试文件 | P6 窗口仅 9 个 V2 §3.5B 白名单测试文件写入（`10:09:49`～`10:16:29`） | `find -newermt '2026-12-24 10:04:00'`；文件 mtime；9 个 SHA-256 | 合规 |
| 允许的报告文件 | 仅 2 份 P6 报告（`implementation-reports/...FINAL_FZ_V1.md`、`test-reports/...FINAL_FZ_V1.md`） | mtime 10:18:28/10:19:12；`git status` | 合规 |
| 生产代码未改 | `wal/wal.go`、`wal/codec.go`、`wal/open_strict.go` 的 mtime 为 `09:53:34`～`09:56:29`（早于 P5 独立审查 10:04:15，属 P5 窗口）；`engine/*`、`ledger/*`、`matching/*`、`main.go`、`server.go` 均为 2026-12-23 及更早 | `ls -l --time-style=full-iso`；`find -newermt '2026-12-24 10:04:00'` 无生产 `.go` | 合规（未发现 P6 窗口生产改动） |
| 禁止文件未改 | `go.mod`/`go.sum`（12-16）、`CHANGELOG.md`/`AGENTS.md`/`Makefile`/既有 `docs/*`（12-22）、`orderbook/` 保持删除、V1/V2/决策/审查/Manifest 既有记录 | mtime 核对；`git status` 无新增改动 | 合规 |
| 无 `*_extra_test.go` | `find . -name '*_extra_test.go'` 无结果 | 命令输出 | 合规 |
| 无 Git 写操作 | HEAD 未变；`git diff --cached --stat` 无输出；审查者未执行 Git 写操作 | 命令输出 | 合规（与报告一致） |
| Manifest §14 更新 | `docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md` mtime 10:19:33（晚于 P6 测试报告），内容为 P6-D1/D2 VERIFIED、P6-D3 IN_PROGRESS；属 Task Authorization 允许的 Maintainer L2-DOC 状态记录 | mtime + Manifest §14；报告 §2.4 称 Implementer 未修改 Manifest | 合规（需角色口径澄清，见 INFO-01） |
| 未修改既有测试语义 | P6 仅新增/增强断言与补注释；`wal/codec_test.go` 30→32、`engine/execution_test.go` 21→22、`engine/persistence_test.go` 10→11；`wal/append_expected_test.go`（7）、`wal/open_strict_test.go`（12）、`wal/wal_test.go`（20）P6 窗口未改（mtime 09:55～09:57） | P5 审查记录行号/计数 + 当前文件计数 + mtime | 合规（ledger 无 P6 前基线，见 §10 限制） |
| L3 使用 | 未删除/合并测试或改变既有测试语义；L3 未使用 | P6 报告声明 + 文件计数 + 无测试删除 | 合规 |

---

## 4. FZ-01～FZ-11 逐项目标测试审查表

> 表中每个目标测试均已实际执行 PASS（命令 #11/#12/#13/#15，独立复核时间 2026-12-24）；`#W` = wal 定向命令、`#L` = ledger 定向命令、`#E` = engine 定向命令、`#M` = matching 支撑命令。测试意图注释均以紧邻 `// TestXxx` 核对（30/30 存在，含复杂度/并发/故障边界说明）。

| FZ | 目标测试（落位与行号） | 独立核实的断言有效性 | 证明边界/注入级别 | 意图注释 | 结果 |
|---|---|---|---|---|---|
| FZ-01 | `TestStage36FZ01StrictSchemaCodecRoundTrip`（`wal/codec_test.go:1213`）；`TestStage36FZ01IdentifierLimitsRejected`（`:1379`）；`TestStage36FZ01OldOnlinePathUnreachable`（`wal/open_strict_test.go:895`） | 19 类 payload + 19 Envelope + Batch 编解码与重编码字节确定；逐事件 type/scope/market/sequence/timestamp 与 payload JSON 深比较；>2^53 固定点与永久结果保留；unknown/missing/null/duplicate/type/enum/empty/malformed/溢出/小数/负时间拒绝；5 个标识符字段 `!`/`~`/最大长度双向接受、6 类非法值 encode+decode 双向 `ErrInvalidPayload`；AST 遍历非 `domain` 生产 `.go` 检查旧 `wal.Open`/旧 WAL 方法/旧 codec 声明与引用/`domain.StateStore`/`EventBatch`/`CXSN` 字面量；行为构造 legacy CXWL/CXSN 被 `OpenStrict` 专用错误拒绝且 SHA-256/目录条目不变 | 严格 Codec 编解码/拒绝；静态源码可达性（AST，非编译级类型检查）+ 旧格式只读识别；不证明仓库外调用方 | 合规（行为/条件/预期/防回归；说明限制） | PASS |
| FZ-02 | `TestStage36FZ02IdempotencyRetentionPermanent`（`engine/execution_test.go:710`）；`TestStage36FZ02IdempotencySurvivesSnapshotReplayRestart`（`engine/persistence_test.go:390`） | 前者：全 Index 条目 `ExpiresAt=nil`/`RetentionPolicy=permanent`/身份一致；时钟前移后重放返回原 WALSequence/OrderID 且 append 计数不增；Index 数==WAL seq；静态扫描 `ledger/engine/matching/wal` 生产无 `delete(...IdempotencyIndex)`。后者：真实 `SaveSnapshot`/`LoadSnapshotFile` 后 Index 深相等；Snapshot+增量与 Full Replay（复制目录去除 snapshot）全 StateStore/Index 深相等；订单/管理/快照后命令重启重放原结果且 WAL 记录数保持 14；冲突不改写/不复活；完整回放后重放一致 | 真实 WAL/Snapshot 文件 + 重启 + Full Replay；`eng.now` 函数级时钟注入；静态无清理路径扫描；不证明断电/缓存 | 合规（含真实文件与注入边界） | PASS |
| FZ-03 | `TestStage36FZ03CommandScopeMatrix`（`engine/execution_test.go:772`）；`TestStage36FZ03RejectUnknownCommandScope`（`ledger/batch_validation_test.go:140`）；`TestStage36FZ03RequestHashVectors`（`ledger/idempotency_test.go:119`） | 前者：10 类 CommandType 实际提交；Index 中 `Result.Scope == key.Scope`，8 类 ResultKind 精确映射，200/OK 摘要，10 个 Scope 齐全，ORDER/management Union 字段互斥。中者：6 类 batch 变异（未知 CommandType/Scope/ResultKind/不匹配/零 Hash）返回 `ErrUnsupportedCommand`/`ErrInvalidIdempotency` 且状态不变；4 类非法 Key 拒绝。后者：V1/V2 固定向量逐字节；10 命令独立 SHA-256规范编码器（不复用生产 Hash helper）逐字节一致；每命令业务字段变异改变 hash；ClientID 敏感；`!`/`~` Key 边界 | Codec+Apply 枚举/映射；独立 SHA-256 Reference 复算（函数内）；不证明持久化 | 合规（哈希测试“any metadata/business field”措辞略宽，见 MINOR-04） | PASS |
| FZ-04 | `TestStage36FZ04ResultUnionValidation`（`ledger/batch_validation_test.go:283`）；`TestStage36FZ04ResultSequenceHashMatch`（`ledger/batch_validation_test.go:428`）；`TestStage36FZ04ResultSequenceHashMatch`（`wal/codec_test.go:1690`） | Apply 层：9 个命令基线（覆盖全部 8 个 ResultKind）通过且输入状态不变；ResultKind 错配/零 Hash/ManagementResult 缺失/ORDER OrderID/MatchesSummary 缺失或错配/Management 出现 OrderID 或 MatchesSummary/ManagementResult 值变异/ORDER 出现 ManagementResult 均拒绝且状态不变；每命令 11 类序列/Hash/时间/状态/摘要/保留/Key 变异拒绝且状态不变。Codec 层：8 类 ResultKind 仅自身 Union 分支 round-trip，序列/Hash 保留；encode 拒绝序列/Scope/ResultKind/分支缺省/多余/多余 branch 字段；decode 拒绝未知/不匹配 JSON/注入非适用字段 | Apply 字段/Union/序号/Hash/时间/保留校验；严格 Codec 编解码拒绝；不证明持久化 | 基本合规；`management_result_extra_branch` 子用例因缺字段先失败、未单独验证管理结果额外分支（见 MINOR-01） | PASS（依据见 MINOR-01） |
| FZ-05 | `TestStage36FZ05EnvelopeScopeIsolation`（`ledger/batch_validation_test.go:514`）；`TestStage36FZ05IdempotencyScopeIndependent`（`engine/execution_test.go:155`） | 前者：管理/模拟入账/订单三组，GLOBAL 要求 `market=""`、MARKET 要求非空已配置市场；管理/入账误用 MARKET、订单误用 GLOBAL/空市场/混合市场/未知市场均拒绝且状态不变，合法基线成功。后者：同 ClientID/Key 在 `PLACE_LIMIT` 与 `CREATE_ACCOUNT` 下两条独立记录、不同 WALSequence、各自幂等重放原结果 | Apply Scope 校验（真实纯函数）；Engine 真实提交/持久化 Index；不证明真实断电 | 合规（报告“资金批次”表述略宽于子用例，见 MINOR-05） | PASS |
| FZ-06 | `TestStage36FZ06SimulatedCreditNoReservation`（`ledger/apply_test.go:886`）；`TestStage36FZ06RejectForgedReservationEntry`（`ledger/apply_test.go:974`） | 前者：成功批次严格仅 Credit+Journal（计数 1/1/1）、无 Reservation/Entry/Order/Trade；Credit 字段 `SourceType=SIMULATED_CREDIT`、`SourceID=CreditID`、Ordinal=1、JournalID=1、RequestID 保留；Journal `ReservationID=0`、两笔 Posting 借贷平衡（SYSTEM EXTERNAL_CLEARING 借/ USER USER_AVAILABLE 贷）；余额/系统余额/来源索引/不变量校验；输入状态不变。后者：11 类伪造/额外事件、journal reservationId 非零、SourceType 错用、SourceID/Ordinal/JournalID 非法、Posting 模板/账户类型错误均拒绝且状态不变 | Apply 资金/Reservation 校验；真实纯函数状态；Planner/Engine 对齐由既有匹配/Engine 测试支撑（已核实存在并 PASS） | 合规 | PASS |
| FZ-07 | `TestStage36FZ07FundingCreatedUniqueAndBalanced`（`ledger/order_test.go:784`）；`TestStage36FZ07RejectDuplicateMissingMisboundFunding`（`ledger/order_test.go:897`） | 前者：单笔冻结生成恰 1 条 CREATED Entry（MutationType/SourceType/Reason/SourceID/Ordinal/Amount/Before/After/JournalID/EventSequence/CommandSequence），Reservation Version=1/字段/余额、Funding Journal 双向链接（SourceType/SourceID/Ordinal/AssetID/ReservationID）、两 Posting 借贷平衡、来源索引、不变量；输入状态不变。后者：15 个子用例覆盖重复事件/重复来源键/缺失 Reservation 或 Funding Journal/错绑 SourceID/ReservationID/金额/模板/Asset/Ordinal/FundingJournalID/状态级重复/缺失 CREATED Entry，均拒绝且状态不变 | Apply Reservation/Journal 校验 + 状态不变量；不证明持久化/断电 | 合规 | PASS |
| FZ-08 | `TestStage36FZ08ZeroValuePreservation`（`wal/codec_test.go:1546`）；`TestStage36FZ08ZeroValuePreservation`（`ledger/order_test.go:1082`）；`TestStage36FZ08RejectZeroPostingEntryMutation`（`ledger/apply_test.go:1078`） | Codec：TradeSettled 的 `buyerReleasedQuote`/`sellerBaseReleased` 与 ReservationCreated 的 `consumedAmount`/`releasedAmount` 显式编码为 `0` 并 round-trip；4 类缺省/null/负数/非法非零共 10 用例校验+解码拒绝；Batch 编码保留显式 0。Apply/Snapshot：真实撮合零费用成交 Settlement 两字段=0，所有 Posting/Entry 金额>0；CXS3 Snapshot payload 含显式 `"buyerReleasedQuote":0`/`"sellerBaseReleased":0`，Decode 深相等；5 类 null/缺失/负数/非零篡改拒绝。拒绝零：5 类零 Posting/Entry 场景 + 8 字段验证器用例 + 零 Posting Journal 拒绝且状态不变 | 严格 Codec presence/零值；Apply/字段验证器；真实 Snapshot Encode/Decode（非文件 I/O 边界）；不证明断电 | 合规 | PASS |
| FZ-09 | `TestStage36FZ09FundedOrderFieldsFrozen`（`ledger/order_test.go:1171`）；`TestStage36FZ09RejectedOrderNoFundingFacts`（`ledger/order_test.go:1383`） | 前者：39 个子用例覆盖 OrderAccepted（7 字段）、ReservationCreated（7 字段）、OrderOpened（9 字段）、Trade/PartiallyFilled/Filled/TradeSettled/ReservationConsumed（11 字段）、OrderCanceled（5 字段）逐项篡改拒绝且状态不变。后者：REJECTED 仅消费 OrderID（ReservationID=0/Price=0/Remaining/Filled/Canceled=0/Version=1/PlacementSeq=0/无簿阶），无 Reservation/Entry/Journal/Credit/余额/PlacementSeq 变化；伪造额外 Reservation/Journal 事件与 5 类字段非法拒绝且状态不变 | Apply 订单/结算/资金事实校验；不证明持久化 | 合规（实际 7 个 t.Run 实例，报告写 8 子测试，见 MINOR-02） | PASS |
| FZ-10 | `TestStage36FZ10AppendExpectedConcurrentSingleWinner`（`wal/append_expected_test.go:173`，P5 既有）；`TestStage36FZ10FailedAppendNoPublish`（`engine/execution_test.go:424`）；`TestStage36FZ10PublishSameCandidate`（`engine/execution_test.go:479`） | WAL 侧：24 goroutine channel barrier 同 expected 并发调用，恰 1 成功、其余 `ErrSequence*`；`LastWALSequence=1`/`RecordCount=1`/`NextSequence=2`；`ReadAllRecords` 唯一 batch 深比较；Close 后文件大小恰为单帧编码长度；`OpenStrict` 重开读到 1 条 seq 1。Engine：`instrumentedWAL.failAppend` 注入失败返回 `ErrEngineFailed`/`ErrInternalState`、append 调用恰 1 次、状态不变、后续写不再 append、GetBook 只读可用；发布态指针 `eng.state.Load()==captured`（ApplyBatch 返回 Candidate）、发布前后 `EncodeSnapshotPayload` 字节一致、存在真实 WAL Append、旧快照状态与发布态不同 | 并发 goroutine barrier（锁内单胜者）；`instrumentedWAL` 函数/接口级注入与 `applyFn` 函数级钩子；真实 WAL 文件；SIGKILL 子进程为既有 P2 测试（仅进程崩溃）；**非**真实断电/OS 故障 | 合规（`PublishSameCandidate`“旧状态未原地修改”断言偏弱，见 MINOR-03） | PASS |
| FZ-11 | `TestStage36FZ11SourceTypeUniqueness`（`ledger/reservation_test.go:65`）；`TestStage36FZ11EntrySourceIncludesReservationID`（`ledger/reservation_test.go:242`） | 前者：Journal/ReservationEntry SourceType 合法集合分离（SIMULATED_CREDIT 仅 Journal 且 ReservationID=0；ORDER_FUNDING 必须 ReservationID/Ordinal=1；TRADE_SETTLEMENT 约束；Entry 拒绝 SIMULATED_CREDIT）；跨撮合将 base Journal ordinal 2→1 触发重复来源键 `ErrDuplicateSource` 且状态不变；订单批次禁止 SIMULATED_CREDIT Journal `ErrInvalidJournal` 且状态不变。后者：真实撮合两笔 consumed Entry 具有相同 `(TRADE_SETTLEMENT,1,1)` 但不同 ReservationID，来源键因含 reservationId 共存并分别映射正确 EntryKey（正例+不变量）；同 Reservation 重复来源注入 `ErrInvalidReservation` 且状态不变；状态级 source index 损坏被 `validateInvariants` 以 `ErrInvalidState` 拒绝 | Apply 来源唯一键 + 状态不变量；真实撮合状态；不证明持久化 | 合规 | PASS |

**补充核查**：FZ-06 Planner/Engine 支撑测试实际存在并 PASS：`TestStage36PlanManagementCommands`、`TestStage36SimulatedCreditPlannerDeterministicSystemAccount`、`TestStage36ManagementPlanRejectsNegativeCreatedAt`、`TestStage36CreateAssetRejectsInvalidAssetID`（`matching/management_planner_test.go:619/1495/1012/1661`）；`TestStage36EngineManagementCommands`、`TestStage36ManagementIdempotentReplay`、`TestStage36SimulatedCreditSystemAccountSelection`、`TestStage36CancelOrderIDBoundaries`（`engine/management_test.go:138/246/368/444`）。

---

## 5. §9.3 专项、Reference 独立性与证明边界审查

| 专项 | 落位/存在性 | 独立审查结果 |
|---|---|---|
| `TestStage36PlacementSeqInvariant` | `ledger/order_test.go:1505`（新增） | 覆盖 Genesis=0；首次/第二次 OrderOpened 仅 +1 且 `placementSeq=prev+1`；管理/撤单/拒绝不递增；越界 placementSeq 拒绝且状态不变；`LastPlacementSeq`/`Order.PlacementSeq` 篡改被 `validateInvariants` 以 `ErrInvalidState` 拒绝；真实 Apply 状态。注释明确覆盖 Genesis/Apply/Tamper（Snapshot/Replay 深相等由既有 `TestStage36SnapshotReplayRecomputeConsistency` 与 FZ-02/FixedSeed 全状态比较支撑） |
| `TestStage36SettlementTradeOrderbookCrossInvariant` | `ledger/settlement_test.go:49`（新增） | 正例闭合 Trade/Settlement/Order/Reservation/Asset/金额/Quote+Base Journal 双向链接/借贷平衡/Orderbook 价格档与 FIFO；**26 项**篡改（TradeSettlement 13、Journal 3、Orderbook 10）均 `ErrInvalidState`（报告写 25 项，见 MINOR-02） |
| `TestStage36SnapshotReplayRecomputeConsistency` | `engine/recovery_test.go:197`（既有 P2，未改） | 调用 `verifySnapshotIncrementalEqualsFullReplay`，验证 Snapshot+增量与 Full Replay 完整 StateStore 深相等；#15 实际 PASS |
| `TestStage36FixedSeedModelReference` | `engine/execution_test.go:1948`（新增） | 固定 `seed=20261224`；独立 Reference 结构定义于 `engine/execution_test.go:1116`，Reference 区段（930-1937）无 `ledger.ApplyBatch`/`matching.Plan*`/`ledger.*RequestHash` 调用；独立实现 `fixedSeedRefHasher`/`fixedSeedRefRequestHash`、`fixedSeedRefBindingHash`/`fixedSeedRefMarketsHash`、`minActiveSystemAccount`（DEC-10 最小 SYSTEM+ACTIVE）与 `applyRecord` 全事件状态机；48 步随机操作（管理/入账/限价/市价/撤单/查询）通过覆盖计数断言（每类 >0）；`assertFixedSeedReferenceMatches` 逐字段比较 Accounts/Assets/Balances/SystemBalances/Journals/JournalSources/Credits/Reservations/ReservationEntries/ReservationEntrySources/Orders/Trades/LastPlacementSeq/Control/Cursors/IdempotencyIndex/Markets/MaxIdempotencyEntries/Orderbooks；失败输出 seed + opLog；实际执行 PASS 且 `-race -count=5` 稳定 |
| 其他 §9.3 建议名 | 未另造重复测试；映射到既有等价测试 | 已核实映射测试存在：`TestStage36QueryNoStateMutation`、`TestStage36GetBookAfterFailStop`、`TestEngineSubmitAfterClose`、`TestStage36OpenEngineRejectsCorruptedWALAndReleasesLock`、`TestStage36OpenEngineRejectsTruncatedWALTailNoTruncate`、`TestStage36FZ10FailedAppendNoPublish`、`TestStage36FailStopOnSequenceMismatch`、`TestStage36RuntimeCursorWALDivergenceFailStop`、`TestStage36FZ10PublishSameCandidate`、Snapshot 生命周期 8 项、HTTP/Server 12 项、`TestStage36DeterministicConcurrencyMatrix` 等；全部随全量及 #15 实际 PASS。报告 §4/§6 如实标 `NOT COVERED（不另造重复测试）` 并给出映射，未冒充同名目标测试 |
| 子进程 SIGKILL | `TestStage36SubprocessSIGKILLAfterWALBeforePublish`、`TestStage36SubprocessSIGKILLBoundaryRestart`（`engine/recovery_test.go`，既有 P2） | #13 实际 PASS（0.10s/0.11s）；仅进程崩溃语义，报告与注释明确非真实断电；`engine/recovery_test.go:581` 平台 unsupported 时 `t.Skipf` 为既有跨平台保护，本机 Linux 实际执行未跳过 |

---

## 6. 测试资产保护 / L3 / 注释—断言一致性

| 检查项 | 结果 | 证据 |
|---|---|---|
| 新增/修改测试是否提供意图注释 | 30/30 P6 目标/专项函数均有紧邻 `// TestXxx` 注释，含行为、条件/场景、预期与防回归；表驱动子测试名具体（如 `buyer_released_missing`、`duplicate_journal_source_key_rejected`、`management_result_extra_branch`、`trade_settlement_missing` 等） | Python 扫描 9 个文件；逐函数读取（§4） |
| 特殊测试类型证明边界 | 并发：channel barrier，无 sleep/随机；故障注入：`instrumentedWAL`/`applyFn`/`writeFn`/`syncFn`/`eng.now` 均标注函数/接口级；SIGKILL 标注仅进程崩溃；真实断电/硬件缓存保持 `UNKNOWN` | 注释与实现核对；`grep t.Skip/time.Sleep/t.Parallel` 无命中 |
| 是否使用 testify | 否；全部标准库 `testing`/`reflect.DeepEqual`/`errors.Is`，与仓库风格一致；未改 `go.mod`/`go.sum` | `grep testify` 无命中 |
| 既有测试保护（L3） | 未删除/合并测试；未改变既有测试语义；对既有测试仅补注释 + 增强断言；函数计数在可独立核对的包（wal codec 30→32、engine execution 21→22、persistence 10→11）仅增长 | §2.1/§3；P5 审查记录 |
| 注释与断言一致性 | 主目标断言真实；发现 3 处精度问题：FZ-04 管理结果额外分支子用例（MINOR-01）、FZ-10 旧状态未原地修改（MINOR-03）、FZ-03 “any metadata/business field”（MINOR-04）；报告 §6 “未发现注释声称范围超出断言证明范围”表述过宽（MINOR-05） | §8 |
| 禁止 Mock 替代关键边界 | 未用 Mock 替代 WAL/Snapshot/文件系统/子进程；FZ-02 与 FZ-10 使用真实 `OpenStrict`/`SaveSnapshot`/`LoadSnapshotFile`/`ReadAllRecords`/单帧文件大小/严格重开；FZ-08 Snapshot 使用真实 `EncodeSnapshotPayload`/`DecodeSnapshotPayload`（编解码边界，非文件 I/O） | 代码核对；报告 §3 边界说明一致 |
| 时间/随机依赖 | 仅 FixedSeed 使用 `rand.New(rand.NewSource(20261224))`，固定种子；其余并发使用 channel barrier；无 `time.Sleep` | `grep` + 代码核对 |

---

## 7. 报告与现场一致性核查

| 检查项 | 结果 | 说明 |
|---|---|---|
| HEAD / 分支 | 一致 | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556` |
| `git diff --binary` SHA-256 | 一致 | `e884e74e...990213`（独立计算 = P6-D3 §7） |
| 9 个测试文件 SHA-256 | 一致 | 9/9 精确匹配（§2.3） |
| 全量/race/vet/diff-check/gofmt | 一致 | 全部 exit 0；覆盖率数值逐项完全一致（87.4/68.5/78.7/77.9/87.2/76.8） |
| 定向命令输出 | 基本一致 | #W 6、#E 9、#M 4 与报告一致；#L 实际 17 个顶层测试（报告写 18，见 MINOR-02）；#ALL 全部 ok |
| DEC-09 未提交证据口径 | 正确 | HEAD + 工作区 diff 指纹 + `Commit=UNVERIFIED_DUE_TO_NO_COMMIT`；未伪造 Commit；建议后续授权 Commit 后复跑并补 SHA |
| 未覆盖项诚实性 | 正确 | 真实断电/硬件缓存/OS 崩溃/网络共享 FS = `UNKNOWN`；真实 OS/syscall 故障 = `NOT COVERED`；仓库外调用方 = `UNKNOWN`；SIGKILL 未冒充断电；未声称用户验收/Commit/Push |
| 报告枚举/计数准确性 | 存在偏差（MINOR-02） | 目标名 25/27 vs 写 26；#L 17 vs 18；“9 类 ResultKind” vs 8；“25 项篡改” vs 26；“8 子测试” vs 7；P1～P5 已落位数量 9 vs 写 12、新增 16/18 vs 写 14 |
| 意图一致性结论 | 表述略绝对（MINOR-05） | 测试报告 §6 第 142 行“未发现注释声称范围超出断言证明范围”与 MINOR-01/03/04 不完全一致 |

---

## 8. 问题清单（BLOCKER / MAJOR / MINOR / INFO）

> 以下均非阻塞，不改变主结论 `PASS`；建议在 P6-D4 用户验收前由 Maintainer/Implementer 知悉并按需修订（本 Reviewer 未修改任何代码/报告）。

### MINOR-01：FZ-04 `management_result_extra_branch` 子用例实际因缺失字段失败，未隔离验证“管理结果额外分支字段拒绝”；ManagementResult 字段值匹配仅每类变异 1 个字段
- **级别**：MINOR（测试覆盖精度/子用例命名与意图一致性）
- **证据**：`ledger/batch_validation_test.go:391-395` 将 `ManagementResult` 设为 `{AccountID, AssetID, CreditID}` 并命名为 `management_result_extra_branch`；但 `ledger/idempotency.go:408-472` 对每个 ResultKind 先校验必需字段非空（例如 `ResultAccountCreated` `:419-421` 要求 `AccountID` 与 `AccountType`，`ResultAccountStatusChanged` 要求 `AccountID/PreviousStatus/NewStatus` 等），该构造在所有管理分支均因必需字段缺失在额外字段检查前返回错误，未实际触达 `unexpected managementResult fields`（`:431/439/448/456/464/472`）。`fz04MutateResultValue`（`:255-276`）每 ResultKind 仅变异 1 个字段（如 AccountStatusChanged 仅变异 `NewStatus`），未逐项覆盖全部适用字段；注释 `:278-282` 称 “every ResultKind... non-applicable fields must be absent... ManagementResult must match batch events” 略宽于实际断言。严格 Codec 层另有 `TestEncodeStrictManagementResultRejectsExtraField`（`wal/codec_test.go:507-512`）与 FZ-04 codec `management_extra_branch`（`:1790-1802`）真正验证了 AccountCreated 额外 `Scale` 拒绝；Apply 层 `order_management_result_present`/`order_id_present_for_management`/`matches_summary_present_for_management` 已覆盖 ORDER 顶层字段互斥。当前测试仍真实断言拒绝与状态不变，不构成伪造，但子用例覆盖目标与名称/注释不完全对应。
- **影响**：Apply 层 `validateManagementResultFields` 的“管理结果额外 branch 字段拒绝”路径未被隔离验证；审计者若只看子用例名会误以为已验证全部管理分支 extras。
- **建议**：基于各 ResultKind 的完整合法 `ManagementResult`，表驱动分别注入 1 个缺失字段、1 个额外字段、每个适用字段值变异（AccountID/AccountType/PreviousStatus/NewStatus/AssetID/Scale/CreditID/JournalID/Amount/ControlVersion/ConfigHash/FundsModeEnabled/FundsTradingEnabled），断言均 `ErrInvalidIdempotency` 且状态不变；或将注释/子用例名收窄为实际覆盖范围。

### MINOR-02：P6 报告目标测试名/子测试/变异项计数多处与现场不一致
- **级别**：MINOR（证据计数准确性/文档一致性）
- **证据**：
  - 目标名：实现报告 `:19` 与测试报告 `:19/:92` 写“共 26 个目标名”“P1～P5 已落位 12 个、本轮补齐 14 个”；V2 §9.2/规格 §7.3 实为 **25 个唯一名称**；当前仓库匹配 `unique=25, instances=27`（双落位 FZ-04/FZ-08）；P2 测试报告 `:53-64`（5 个 Engine 目标）+ P5 审查 `:186`（FZ01×3 + FZ10 WAL×1）可追溯既有 9 个，P6 新增 16 个唯一名称 / 18 个函数实例。Manifest §14 写“25 个 FZ 目标测试函数/26 个目标名”亦与现场不一致。
  - 命令 #10：测试报告 `:43` 写“18 个 FZ/不变量目标测试 PASS”，独立执行与 grep 计数为 **17 个顶层测试**（15 个 FZ 目标函数 + 2 个 §9.3 不变量）。
  - ResultKind：实现报告 `:34` 写“9 类 ResultKind 分支唯一性”，实际为 9 个命令基线 / **8 类 ResultKind**（`ledger/batch_validation_test.go:203-253` 9 命令；`wal/codec_test.go:1691-1695` 列 8 kinds）。
  - 篡改项：实现报告 `:39`、测试报告 `:101` 写“25 项篡改”，`ledger/settlement_test.go:133-199` 实为 **26 项** mutationCases。
  - FZ-09 Rejected 子测试：测试报告 `:84` 写“8 子测试”，实际 2 个 extraEvents + 5 个字段用例 = **7 个 t.Run 实例**（`ledger/order_test.go:1446-1496`）。
- **影响**：不影响实际覆盖完整性（全部目标名存在且 PASS），但证据数字不一致会削弱审计可复核性。
- **建议**：按现场实测修订上述计数；Manifest §14 同步更正。

### MINOR-03：FZ-10 `TestStage36FZ10PublishSameCandidate` “旧状态未被原地修改”断言偏弱（继承 P2/P4 IR-MINOR-03）
- **级别**：MINOR（断言精度/报告表述）
- **证据**：`engine/execution_test.go:496` `before := eng.StateSnapshot()` 为命令前 `Clone()`；`ApplyBatch` 若原地修改传入的旧状态指针，该 clone 不会反映；`applyFn`（`:487-495`）只捕获 `candidate` 与 candidate 的 prePayload，未捕获输入 `state` 指针及其前后序列化字节；最终断言 `:517-529` 检查 `before.Cursor`/`before.Orders` 不变与状态不同，只能证明旧快照与发布态不同，不能证明旧输入 state 未被原地修改。测试报告 `:87` 称“旧状态未被原地修改”，与断言证明范围不完全一致。
- **影响**：Candidate 指针/字节不可变与发布同一 Candidate 已真实断言；旧状态指针不可变证据不足（生产 `ledger.ApplyBatch` 本身 Clone 且 ledger 测试覆盖输入不变，风险低）。
- **建议**：在 `applyFn` 中保存传入 `state` 指针与调用前后 `EncodeSnapshotPayload(state)` 字节/摘要并断言一致（或直接比较输入指针内容），或收窄报告/注释措辞为“旧快照未被发布态覆盖且旧快照保持原值”。

### MINOR-04：FZ-03 `TestStage36FZ03RequestHashVectors` 注释“any metadata/business field”宽于断言；存在未断言重复 Reference 计算
- **级别**：MINOR（测试意图精度/冗余）
- **证据**：`ledger/idempotency_test.go:114-118` 注释称 “changing any metadata/business field changes the hash”；实际 `:155-265` 对每个命令仅验证 1 个业务字段变异改变 hash，metadata 仅验证固定 V1/V2 与 ClientID 敏感（`:228-264`），未逐一验证 IdempotencyKey/RequestID/Actor/AccountType 等字段敏感性；`:155-226` 中 `ref`/`refMut` 逐命令构造的独立哈希值未参与任何断言（实际断言使用 `:235-246` 的 `newFZ03Ref*` 重新计算），属于冗余/易误读代码。
- **影响**：10 命令独立 SHA-256 复算与固定向量已真实覆盖，风险低；注释措辞与冗余代码降低可读性。
- **建议**：补充 metadata 字段表驱动敏感用例（或收窄注释为“已测业务字段”）；删除未断言的 `ref`/`refMut` 赋值。

### MINOR-05：测试报告 §6/§8 “未发现注释声称范围超出断言证明范围”绝对表述不准确；FZ-05 描述含“资金批次”但未单独测试资金模式事件
- **级别**：MINOR（报告诚实性/措辞精度）
- **证据**：测试报告 `:142` 写“未发现需修改生产代码或删除/弱化既有断言才能解决的测试缺陷；未发现注释声称范围超出断言证明范围的情况”，`:170` 声称无夸大；但存在 MINOR-01/03/04 的注释/命名与断言范围偏差。实现报告 `:34` 称 `TestStage36FZ05EnvelopeScopeIsolation` 覆盖“管理/模拟入账/资金/订单批次”，实际 `ledger/batch_validation_test.go:514-634` 为管理（CREATE_ACCOUNT）、模拟入账（SIMULATED_CREDIT+Journal）、订单（PLACE_LIMIT）三组；`PREPARE_FUNDS_MODE`/`ACTIVATE_FUNDS_TRADING` 未单独用例，虽共用 `ledger/apply.go:63-66` 通用管理事件 Scope 检查。
- **影响**：不改变核心覆盖，但报告“未发现”结论应改为列举已知非阻塞精度问题；资金模式 Scope 共用通用分支，风险低。
- **建议**：修订测试报告 §6/§8 表述；如时间允许为 `FundsModePrepared`/`FundsTradingActivated` 事件补 1 个 Scope 误用子用例（或精确说明复用通用管理事件分支）。

### INFO-01：Manifest/报告角色与 FZ-10 注释口径说明
- 证据：`docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md` mtime `10:19:33`（晚于 P6 测试报告 `10:19:12`），更新为 P6-D1/D2 VERIFIED、P6-D3 IN_PROGRESS，属 Task Authorization L2-DOC 的 Maintainer 状态记录；实现报告 `:61` 称“未修改 Manifest”应理解为 Implementer 未直接编辑（或未包含 Maintainer 状态更新）。另外实现报告 `:81` FZ-10 行称“补充意图注释”，实际 `wal/append_expected_test.go` mtime `09:55:32` 属 P5 未改，P6 补注释的是 Engine 侧 3 个 FZ-10/FZ-02/FZ-03/FZ-05 测试（5 个既有 Engine 测试），WAL 侧注释来自 P5。建议在最终文档中明确角色/文件口径，避免误读为越权或重复改动。

### INFO-02：§9.3 建议名未另造重复测试，映射等价覆盖合理且已核实存在
- 报告 §4/§6 对 `TestStage36GetBookReadOnlySnapshot`、`TestStage36GetBookAfterClose`、`TestStage36FailStopAfterWALFailure`、`TestStage36PublishSameCandidate`、`TestStage36RecoveryRejectsInvalidWAL` 未单独创建同名测试，映射至既有等价测试（`TestStage36QueryNoStateMutation`、`TestEngineSubmitAfterClose`、`TestStage36FZ10FailedAppendNoPublish`+`TestStage36FailStopOnSequenceMismatch`+`TestStage36RuntimeCursorWALDivergenceFailStop`、`TestStage36FZ10PublishSameCandidate`、`TestStage36OpenEngineRejectsCorruptedWALAndReleasesLock`/`TruncatedWALTailNoTruncate` 等）。独立核实映射测试均存在并在全量/#15 中 PASS；报告如实标 `NOT COVERED（不另造重复测试）`，未冒充同名目标测试，符合 V2 §9.3“建议”性质与诚实性要求。

### INFO-03：重复 race 稳定性与测试资产可复核性
- 独立执行 `-race -count=5`（wal FZ-10/并发、engine FZ+FixedSeed+SIGKILL、ledger FZ+不变量）全部 PASS（1.190s/13.869s/2.750s），未观察到竞态/偶发失败；P6 窗口内无 `t.Parallel`，包内注入测试均通过 `defer` 复位且串行。`ledger/batch_validation_test.go`、`ledger/idempotency_test.go` 为未跟踪文件，缺少 Git 基线无法逐行 diff 证明 P6 前后差异；但文件 mtime、报告披露与函数/断言盘点未发现删除或弱化既有测试。

---

## 9. 测试结果与未覆盖项分类

| 项目 | 状态 | 证据/说明 |
|---|---|---|
| FZ-01 单一 schema 严格 Codec / 标识符 / 旧路径不可达 | **PASS** | `#W` 6 测试；AST 静态 + legacy 拒绝；全量/race PASS |
| FZ-02 幂等永久保留 / Snapshot+Replay+重启 | **PASS** | `#E` 定向 + FZ-02 测试实际 PASS；真实 Snapshot/WAL/重启深相等 |
| FZ-03 Command/Scope / RequestHash 向量 | **PASS** | `#E`/`#L` PASS；独立 SHA-256 复算；非阻塞措辞见 MINOR-04 |
| FZ-04 Result Union / 序列 Hash | **PASS**（含 MINOR-01 精度说明） | Apply+Codec 实际 PASS；管理结果额外分支子用例未隔离（MINOR-01） |
| FZ-05 Envelope Scope / 幂等 Scope 独立 | **PASS** | 管理/入账/订单 Scope 规则 + Engine 同 Key 跨 Scope；措辞见 MINOR-05 |
| FZ-06 模拟入账无 Reservation / 伪造拒绝 | **PASS** | Apply 成功/拒绝 + 支撑 Planner/Engine 测试 PASS |
| FZ-07 Funding CREATED 唯一/双向闭合/拒绝 | **PASS** | 15 拒绝子用例 + 正例字段/余额/不变量 PASS |
| FZ-08 零值保留 / 零 Posting Entry Mutation 拒绝 | **PASS** | Codec presence/零值 + Snapshot 往返/篡改 + Apply 拒绝 PASS |
| FZ-09 Funded Order 字段冻结 / REJECTED 无资金事实 | **PASS** | 39 篡改子用例 + REJECTED 无资金/伪造拒绝 PASS |
| FZ-10 AppendExpected 并发单胜者 / 失败不发布 / 同一 Candidate | **PASS**（含 MINOR-03 精度说明） | WAL 并发 + Engine 注入 + Candidate 指针/字节；旧状态指针断言偏弱 |
| FZ-11 SourceType 唯一键 / Entry 来源含 reservationId | **PASS** | Journal/Entry SourceType 分离 + 重复/隔离正反例 + 状态不变量 PASS |
| §9.3 `PlacementSeqInvariant` / `SettlementTradeOrderbookCrossInvariant` / `FixedSeedModelReference` | **PASS** | 新增测试实际 PASS；Reference 独立；26 项 settlement 篡改（计数见 MINOR-02） |
| §9.3 既有 Recovery/Snapshot/HTTP/并发/SIGKILL 专项 | **PASS**（沿用既有实际执行） | 全量/#15/重复 race PASS；SIGKILL 仅进程崩溃边界 |
| 真实断电、硬件缓存丢失、OS 崩溃持久化语义 | **UNKNOWN** | 未执行；SIGKILL/函数级注入不能证明断电；报告如实标注 |
| 网络/共享文件系统 `flock`/inode/rename 目录 fsync 语义 | **UNKNOWN** | 本地测试不能证明 |
| 仓库外调用方旧 API/旧数据目录依赖与运维备份流程 | **UNKNOWN** | 不在可控范围 |
| 真实 OS/syscall 故障注入 | **NOT COVERED** | V2 §9.1 未声称执行；P6 未将模拟错误冒充 syscall 故障 |
| §9.3 若干不同命名建议测试 | **NOT COVERED（不另造重复测试）** | 映射既有等价覆盖，报告已如实说明并核实存在（INFO-02） |
| 用户验收 / 阶段验收 / Commit / Push / 部署 | **NOT PERFORMED / NOT GRANTED** | 本报告及 P6 均不授权；Commit 需另行授权后复跑基线并补 SHA |

---

## 10. 独立性、限制与最终声明

- **独立性**：本报告由独立 Reviewer agent（`reviewer-p6`）完成；其未参与 P6 实施/测试、V2 设计、P1～P5 实施与审查、既有整改；仅以只读方式检查文件/代码/Git 状态并执行命令，唯一写入为本报告文件。未接受或复用 Implementer 的自证结论作为证据，全部命令与断言均独立复核。
- **限制**：
  1. 工作区含大量未提交/未跟踪的 P1～P5 既有改动，无法用单一 Git diff 隔离 P6 变更；P6 范围通过 mtime 窗口（P5 审查 `10:04:15` 之后）、文件清单、报告披露与函数计数交叉验证；`ledger/batch_validation_test.go`、`ledger/idempotency_test.go` 为未跟踪文件，无 P6 前 Git 基线，其 P6 前版本无法直接 diff（但未发现删除/弱化既有测试证据）。
  2. 按 V2/任务范围未执行真实断电、OS 崩溃、硬件缓存丢失、网络/共享文件系统、真实 syscall 故障注入与仓库外调用方验证，均保持 `UNKNOWN`/`NOT COVERED`。
  3. 仅执行到重复 `-race -count=5`（非 10 次）；部分全量命令因 Go test cache 命中显示 cached，已用 `-count=1` 复核实际执行。
  4. 本报告仅审查 P6 实施/测试与报告符合性，不代替用户验收；不保证 Runtime 之外的部署/运维语义。
- **最终声明**：
  - 审查结论：**`PASS`**（0 BLOCKER / 0 MAJOR / 5 MINOR / 3 INFO，均为非阻塞；本结论不等于用户验收/P6-D4，不授权 Commit/Push/合并/部署）。
  - P6 未修改任何生产代码、禁止范围文件、既有设计/决策/审查/Manifest 既有记录；未执行 Git 写操作；真实断电等未证明项保持 `UNKNOWN`/`NOT COVERED`。
  - 本报告仅创建/写入 `docs/stages/stage3/stage3-6/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_FINAL_FZ_V1.md`；未修改其他任何文件。
