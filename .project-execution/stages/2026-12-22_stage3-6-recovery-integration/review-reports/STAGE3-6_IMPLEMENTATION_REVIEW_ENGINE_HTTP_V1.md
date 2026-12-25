# STAGE3-6_IMPLEMENTATION_REVIEW_ENGINE_HTTP_V1.md — Stage 3.6 P2+P4 合并实施独立审查报告

> **文档性质：INDEPENDENT IMPLEMENTATION REVIEW（独立实施审查 / P2/P4-D4 产物）**
>
> - **Task ID / Revision**：`PE-S36-INT-P2P4-IR-001` / `Rev 1`（Manifest `P2/P4-D4`；仅对当前输入版本与授权范围有效；输入或范围变化须由 Maintainer 更新任务并重新审查）。
> - **独立审查主体 / 方式**：独立 Reviewer agent（`reviewer-p2p4`）编写。该 agent **未参与** P2/P4 合并实施（`engine/*`、`main.go`、`server.go`、root/engine 测试重写与迁移）、**未参与** V2 设计或既有 Stage 3.6/整改/P1 实现/测试/报告编写，亦未参与此前设计审查；本次以只读方式独立检查实施 Diff、4 份 P2/P4 报告、权威设计/规格/决策/Manifest、既有整改与 P1 基线源码/测试及 Git 状态，并实际执行下述只读验证命令；**仅创建/写入本报告文件**。
> - **审查对象**：
>   - 实施 Diff（P2/P4-D1）：P2 生产 `engine/engine.go`、`engine/execution.go`、`engine/management.go`（新）、`engine/persistence.go`、`engine/recovery.go`（新）、`engine/snapshot.go`；P4 生产 `main.go`、`server.go`；V2 §3.5B 授权迁移/重写/退役的 engine/root 测试（含删除旧 `snapshot_stage236c_*`、`stage2_3_2_test.go`、`state_assert_test.go`、`crash_helper_stage236c_unix_test.go`、`main_stage2_3_2_test.go`）。文件 SHA-256/行数见 §2.1。
>   - 实施报告（P2-D2）：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_ENGINE_CORE_V1.md`（190 行，SHA-256 `000ddf51873054127e809e71a7f6f453ac7fc1abd8c0070bb1923a22385a163e`）。
>   - 测试报告（P2-D3）：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_ENGINE_CORE_V1.md`（151 行，SHA-256 `5ea183fea3e0e398435917005f25bac59abd37e14e83d5b9011656eaedbd6f85`）。
>   - 实施报告（P4-D2）：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_HTTP_SERVER_V1.md`（134 行，SHA-256 `df50d658453a17b97779b3bf9e8c53890650fdc511e8e1ea5a679579c5d4a779`）。
>   - 测试报告（P4-D3）：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_HTTP_SERVER_V1.md`（86 行，SHA-256 `1d73b714f14a2e41ebfa664edb5ee78242587b2a5120a6a837012dc26edf8e21`）。
> - **权威设计/规格与治理输入**：
>   - `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（`PE-S36-INT-002` Rev 1，独立审查 `PASS`，SHA-256 `af02a23786bfa36b9a9aa39e790c987485e68da5a647e908520dfa30b3ff8e1a`，与 N-D2-V2 审查记录一致、未被改写；重点 §3.4 P2/P4、§3.5A/B/C、§5、§6、§7 P2、§8、§9、§10）；
>   - `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V2.md`（`PASS`）；
>   - `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（§4～§8）、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`；
>   - `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/*/STAGE3-6_*REMEDIATION_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_MANAGEMENT_PLANNER_V1.md`、`..._IMPLEMENTATION_REVIEW_MANAGEMENT_PLANNER_V1.md`（P1 基线）；
>   - `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_DEC_APPROVAL_P1_AUTHORIZATION_V1.md`（DEC-01～11 推荐方案已批准）、`..._P1_ACCEPTANCE_P2_AUTHORIZATION_V1.md`、`..._P2_P4_MERGE_AUTHORIZATION_V1.md`（`DR-STAGE3-6-P2P4-2026-12-23`，用户「B」）；
>   - `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §9/§10（Task `PE-S36-INT-P2P4` Rev 1 / 本审查 `PE-S36-INT-P2P4-IR-001` Rev 1）。
> - **输入 Git 版本**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区（保留既有 WIP/整改/P1 成果）。实施窗口 `2026-12-23 11:12:04`～`11:24:01`（以文件 mtime 与报告清单对照）。本次审查未执行任何 Git 写操作。
> - **审查日期 / 环境**：2026-12-23；`go version go1.24.13 linux/amd64`。
> - **审查范围与限制**：只读检查仓库源码/测试/文档/Git 状态并只读执行下文列出的验证命令；**仅创建本报告文件**。未修改任何生产/测试/报告/设计/其他文档；未执行 Commit/Push/Reset/Checkout/Stash/索引写操作；未删除/覆盖任何既有文件。未执行真实断电、OS/磁盘故障、P3/P5/P6 实施或范围外验证。
> - **重要声明**：**本报告的 `PASS` 仅表示 P2+P4 合并实施在本次审查范围内符合已批准 V2 设计 §3.4 P2/P4、§3.5、§5、§6、§7 P2、§8、§9、§10、DEC-01～DEC-11 与合并授权，未发现 BLOCKER/MAJOR 级正确性、一致性、安全、范围越权或测试造假问题；不等于用户验收，不构成 Commit、Push、合并、部署、P3/P5/P6 实施或修改范围外文件的授权。** P3 完整 Snapshot 生命周期、P5 旧路径生产删除/旧测试收口、P6 FZ-01～FZ-11 最终验收、真实断电等仍为 `NOT COVERED`/`UNKNOWN`。

---

## 1. 审查结论

**主结论：`PASS`（P2+P4 合并实施在审查范围内通过；0 项 BLOCKER、0 项 MAJOR、6 项 MINOR、6 项 INFO，均为非阻塞）。**

统计：**0 BLOCKER、0 MAJOR、6 MINOR、6 INFO**（详见 §6）。

具体含义：

1. **范围合规（含旧测试退役/合并）**：实施窗口（11:12:04～11:24:01）内仅修改/新增 P2/P4 白名单生产代码（8 个文件）、engine/root 测试（10 个重写/新增文件）与 4 份 P2/P4 报告；删除的 7 个测试文件均在 V2 §3.5B 授权与报告退役清单内；未新增 `*_extra_test.go`；`wal/*`、`domain/*`、`matching/*`、`ledger/*`（含 `ledger/snapshot.go`）、P1 文件、既有 docs、V1/V2、决策记录、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 状态在实施窗口内均未被修改；未执行 Git 写操作（HEAD 未变、无 staged 变化）。Manifest 在报告之后 11:24:18 有 mtime 变化，按 P1 审查同类口径记为可追溯性 INFO（见 §6 `IR-P2P4-INFO-05`）。
2. **Engine 核心迁移正确**：在线状态为 `*ledger.StateStore`（`engine/engine.go:189-190,283-289`）；`EngineConfig`/`OpenEngineWithConfig`/`OpenEngine`/`NewEngineWithConfig`/`MarketBindingFor` 与 DEC-01/DEC-05 一致；10 类 `CommandType` 与 `GetBook` 齐全；元数据/`RequestHash`/幂等 Lookup/同 Key+Hash 重放/冲突/容量准入/永久保留均在单写者循环内实现（`engine/execution.go:291-384`）。
3. **提交协议与 fail-stop 正确**：顺序为 校验→Lookup→序号/容量前置→Planner→`validatePlannedBatch`→`ledger.ApplyBatch` Candidate→候选 Index 校验/构造 Reply→`wal.AppendExpected`→返回序号核对→`e.state.Store(candidate)` 原子发布；未发现在 WAL 成功后执行 Apply 或发布不同 Candidate 的路径；WAL/fsync 失败、返回序号不一致、内部 Apply 不变量错误、panic、状态-WAL 背离均 fail-stop 且不发布；查询 `GetBook` 独立只读，fail-stop 后仍返回最后发布快照（`engine/execution.go:547-612`）。
4. **严格恢复与 Snapshot P2 最小实现正确**：启动唯一入口 `wal.OpenStrict` + 持锁 `SnapshotValidator` 捕获状态 + 同一 `*wal.WAL` 实例持锁 `ReadAllRecords`（不关闭/不重开）；检查 Snapshot 记录 S 的 `CommandSequence`/末尾 `EventSequence`、S≤WAL 尾部、全前缀连续、增量首条 S+1、恢复后 Cursors==WAL tail；无 Snapshot 走 Genesis+Full Replay；Snapshot 配置 fail-closed；旧 CXSN/CXWL 识别拒绝且目录/字节不变（`engine/recovery.go:49-223`）。`engine/snapshot.go:23-45` 仅实现 P2 最小 CXS3 `SaveSnapshot`/`saveSnapshotFn`/空状态拒绝；**未实现 P3** 的 `lifecycleMu`/`closing`/Close 等待状态机，未修改 `ledger/snapshot.go`。
5. **管理与 HTTP 契约基本完整**：7 类管理命令共用提交协议，Reply 扩展 `ManagementResult`（深拷贝）/`OriginalResponseSummary`/`MatchesSummary`，`CancelOrderArgs.OrderID uint64`（DEC-11）与负 `CreatedAt` 命令级拒绝均有实现与测试；`main.go` 保持仅 3 条路由，POST `UseNumber`+实例 binding 精度、严格 `accountId`/`clientOrderId`/三元元数据/头体冲突 400、DELETE 严格 `ParseUint`+`X-Account-ID`+三元头、响应结构与错误码保持、无 HTTP 幂等预检、无管理 HTTP 路由；`server.go` 删除提前 `MkdirAll`、按 V2 §6.4 阶段 A/B/C 固定副作用语义并保持 HTTP shutdown→Engine/WAL 关闭顺序（`main.go:133-414`、`server.go:25-91`）。
6. **测试真实有效且报告与现场一致**：本次独立实际执行 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`git diff --check`、`gofmt -l`、`go test -count=1 -cover ./engine/ .`、SIGKILL 定向测试、engine/root 定向测试全部 exit 0；engine 68 个测试函数、root 21 个与报告一致；SIGKILL 子进程测试实际执行、未跳过；无伪造/空断言/删除仍适用覆盖的迹象（测试精度/时序弱点见 §6 MINOR/INFO，均非阻塞）。
7. **报告诚实性**：4 份报告如实标注 P3/P5/P6、FZ 全矩阵、固定种子 Reference、真实断电、root 端到端 fail-stop 等未覆盖项为 `NOT COVERED`/`UNKNOWN`；未声称 FZ 全矩阵 PASS、未声称用户验收、未声称 Commit/Push；既有 P1/整改基线未回退（全仓测试通过）。
8. **非阻塞遗留**：6 项 MINOR（并发同 Key 测试缺确定性排队屏障、server 关闭测试依赖 `time.Sleep`、FZ10 旧状态不可变断言偏弱、HTTP body 空值元数据与 header 冲突边界、Cancel Planner 错误过度包装为 `ErrOrderNotFound`、`GetBook.Timestamp` 恒为 0 的兼容性变化）与 6 项 INFO（增量首缺口测试实际命中前缀检查、StateSnapshot 嵌套指针隔离未证明、查询 panic 的 fail-stop 路径、`run()` 顶层 recover、Manifest mtime/归属、覆盖率报告口径），详见 §6。
9. **不能误读**：`PASS` 不是用户验收（P2/P4-D5 待用户决定），不授权 P3/P5/P6、Commit/Push/合并/部署或范围外文件修改；P3/P5/P6/真实断电等状态见 §7。

---

## 2. 审查方式、输入基线与独立执行命令

### 2.1 独立核实的输入基线

| 项目 | 独立核实结果 |
|---|---|
| 分支 / HEAD | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556` |
| `git status --short --untracked-files=all` | 84 行：**37 `M` + 9 `D` + 38 `??`**（含既有 WIP/整改/P1 + 本轮 P2/P4 文件/报告/测试；无 staged 变化 `git diff --cached --stat` 为空） |
| `git diff --stat` | `46 files changed, 5704 insertions(+), 13462 deletions(-)`（相对 HEAD 的累计工作区口径，含既有 WIP/整改/P1；不单独等同本轮实施增量） |
| `git diff --binary \| sha256sum` | `8c646e47583a2c4d2f04ef98d292b0e6b285478793850196960bab285413df9c`（仅已跟踪差异；未跟踪新文件/报告另以 SHA-256/内容核对） |
| `git diff --check` / `gofmt -l`（`engine`、`main.go`、`server.go`、`main_test.go`、`server_test.go`） | 均无输出，exit 0 |
| V2 设计（权威） | 959 行，SHA-256 `af02a23786bfa36b9a9aa39e790c987485e68da5a647e908520dfa30b3ff8e1a`，与 N-D2-V2 审查记录一致、未改写 |
| 4 份报告 | 存在可读；行数/SHA-256 见顶部元数据；报告命令/结果与本次独立复跑一致（覆盖率 78.5%/87.4% 见 §2.2 说明） |
| 实施窗口文件 mtime 清单（`find … -newermt '2026-12-23 11:10:00'`） | 仅：8 个生产白名单文件（11:12:04～11:13:05）、8 个 engine 测试文件（11:13:38～11:21:57）、2 个 root 测试文件（11:18:26/11:18:33）、4 份 P2/P4 报告（11:23:29～11:24:01）、`docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md`（11:24:18，晚于实施报告） |
| 禁止/范围外文件 mtime（只读） | `wal/*` 2026-12-22 19:41～19:48；`domain/*` 2026-12-18；`matching/planner.go` 2026-12-22 19:43；`matching/management_planner.go` 2026-12-23 10:32（P1）；`ledger/*` 2026-12-22～2026-12-23 10:32（整改/P1）；`docs/ARCHITECTURE_DECISIONS.md`/`CHANGELOG.md`/`AGENTS.md`/`Makefile`/既有 docs 均 2026-12-22 或更早；V1/V2/决策/既有审查早于实施窗口 |
| 既有测试退役 | `git ls-files --error-unmatch` 确认 7 个被删文件均为 HEAD 跟踪测试文件；`orderbook/orderbook.go`/`_test.go` 删除状态早于本轮（既有 WIP，V2 §3.5C 要求保持删除） |
| 关键文件 SHA-256 / 行数（本次独立计算） | 见下表 |

| 文件 | 行数 | SHA-256（本次审查时点） |
|---|---:|---|
| `engine/engine.go` | 516 | `d7f2a8a3677fb0d5ce52e2ff5e667e00e8f6bfaac9c1cdee73753fb658bd8785` |
| `engine/execution.go` | 612 | `2a6156aa86239b615ed349ce0bf9f1c521fd1f97e1216d72410d63832174d3e9` |
| `engine/management.go` | 278 | `c4ca08b01bd0b7f3225598a8cfe0d71cdb2d77ceebd9dfda71c1981120f43343` |
| `engine/persistence.go` | 76 | `8dcfd7ff9aa7377a2bc71cf4e906e34ec4427d150b62cd9f8b87b430da00bae8` |
| `engine/recovery.go` | 223 | `e626ba3d3a39a0c135d96b0d5f91452a9ff9b1671fecf448c1b598a50de5e09e` |
| `engine/snapshot.go` | 50 | `032da5946d9d53276878ddfa80b7c3e833f8319a6c399f2a105ec7ecc4a307a6` |
| `main.go` | 414 | `9e0e74f0ac94fb307cff5bad3a08eff3117d5e46e2f3b5afe01b3c963d45e536` |
| `server.go` | 91 | `788eacd39770d829e48ad8b2640fea2bebaa265292f964514dc3b3b11d5162c4` |
| `main_test.go` | 840 | `100d3ff9d762ccebbb0df8e9974893c1e272965d08c6b633989d3e3b3925de5c` |
| `server_test.go` | 521 | `ecc6be12d6bc1619c0851b9efb5a27076f14991029bf257d59c108795a847d8e` |

**Manifest/决策记录观察（范围归属说明）**：合并授权决策记录 mtime 11:05:15（早于实施 11:12:04），内容为 `AUTHORIZATION_GRANTED`；`docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md` mtime 11:24:18（晚于 P4-D2 报告 11:24:01，17 秒），内容为 P2/P4-D1～D3 `VERIFIED` 与 P2/P4-D4 `IN_PROGRESS`（本次审查启动登记）。该文件位于禁止列表，但修改发生在实施报告之后，且内容对应 Maintainer/team-lead 复核与本审查任务启动；仅凭文件系统无法确认修改作者。实施窗口（11:12:04～11:24:01）内未修改 Manifest/决策/设计/既有文档，不判定为 P2/P4 实施越权，记为 `IR-P2P4-INFO-05`。

### 2.2 本次实际执行的只读命令与结果（均在 `/data/workspace/crypt-exchange` 执行）

| 命令 | 实际结果 |
|---|---|
| `git branch --show-current` / `git rev-parse HEAD` / `git log --oneline -1` | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556` / `dde668f Implement Stage 3.5 funded orders, settlement, and matching planner` |
| `git status --short --untracked-files=all` / 计数 | 84 行：`37 M + 9 D + 38 ??`；无 staged 变化 |
| `git diff --stat` | `46 files changed, 5704 insertions(+), 13462 deletions(-)` |
| `git diff --check` | 无输出，exit 0 |
| `git diff --cached --stat` / `git stash list` | staged 为空；仅既有 `stash@{0}`（reflog 时间 2026-12-17 19:46:57，早于本任务，非本轮产生） |
| `go test -count=1 ./...` | **exit 0**：`root 1.267s`、`domain 0.006s`、`engine 2.635s`、`ledger 0.060s`、`matching 0.035s`、`wal 0.441s` 全部 `ok`，无 FAIL/SKIP 输出 |
| `go test -race -count=1 ./...` | **exit 0**：`root 3.647s`、`domain 1.030s`、`engine 6.568s`、`ledger 1.285s`、`matching 1.206s`、`wal 2.901s` 全部 `ok` |
| `go vet ./...` | 无输出，**exit 0** |
| `go test -count=1 -cover ./engine/ .` | **exit 0**：`engine coverage: 78.6% of statements`、`root coverage: 87.4% of statements` |
| `gofmt -l engine main.go server.go main_test.go server_test.go` | 无输出（含全部 engine 生产/测试文件），**exit 0** |
| `go test -count=1 -v ./engine/ -run 'TestStage36SubprocessSIGKILL'` | **exit 0**：`TestStage36SubprocessSIGKILLAfterWALBeforePublish PASS (0.11s)`、`TestStage36SubprocessSIGKILLBoundaryRestart PASS (0.10s)`，实际执行、未跳过 |
| 定向 `go test -count=1 -v ./engine/ -run 'TestStage36(Idempotency|ConcurrentSameKey|FZ10|ApplyBeforeWAL|FailStopOnSequenceMismatch|RuntimeCursorWALDivergenceFailStop|InternalPanicFailStop|CapacityLimitAdmission|OrderRejectedIdempotencyPersisted|RecoveryRejects|SnapshotEmptyStateRejected|SnapshotSaveLoadAndRestart|GetBookAfterFailStop)'` | **exit 0**：23 个顶层测试（含子测试）全部 PASS；含幂等重放/冲突、容量、并发同 Key、Apply 先于 WAL、FZ-10 失败不发布/序号不一致/同 Candidate、panic fail-stop、运行时 cursor/WAL 背离、恢复边界/前缀/增量首缺口/超前/配置不匹配/旧数据/篡改、快照空状态/保存加载重启、fail-stop 后查询 |
| 定向 `go test -count=1 -v . -run 'TestStage36HTTP\|TestHTTPErrorsPreserveFormat\|TestStage36Server'` | **exit 0**：12 个顶层测试（含 `TestStage36ServerStartupNoSideEffects` 3 子测试）全部 PASS；含元数据拒绝、账户/客户端订单号、实例精度、撤单及重放、响应丢失、冲突无 WAL、簿快照、OrderID 边界、关闭顺序、启动无副作用、监听失败保留 WAL |
| `go test -count=1 -cover ./engine/`（补测） | **exit 0**：`engine coverage: 78.5% of statements`（与报告一致；与上一条合跑时观察到 78.6%，见 INFO-06） |
| 静态 grep：生产代码引用旧路径 | `engine/*.go`、`main.go`、`server.go` 生产代码无 `wal.Open(`、`.ReadAll()`、`.ReadFrom(`、`.Scan(`、`domain.StateStore`、`domain.EventBatch`、`domain.NewStateStore`、旧 CXSN 符号（仅 `engine/persistence.go:13` 注释说明 legacy API 不在接口内）；`wal/*` 中旧 `Open`/`Append`/`ReadAll`/`Scan`/`scanFile` 仍存在（P5 未执行，符合授权边界） |
| 静态 grep：测试命名/跳过/并行/睡眠 | 无 `*_extra_test.go`；全仓无 `t.Parallel`；`t.Skip` 仅 `engine/crash_helper_other_test.go:18`（非 Unix 构建 stub，Linux 不编译）与 `engine/recovery_test.go:581`（非 Unix 平台 helper 不可用，本机未跳过）；`time.Sleep` 仅见 `server_test.go:267,365,391`（见 MINOR-02） |
| 静态/源码核实：P3/P5 边界 | `engine/`、`main.go`、`server.go` 无 `lifecycleMu`/`closing`/`ErrSnapshotDirSyncUncertain`（仅 `engine/snapshot.go:21` 注释说明属 P3）；`ledger/snapshot.go` mtime 2026-12-22 未改；`wal/wal.go:77` 等旧入口仍存在但无在线调用方 |
| 未执行项（如实声明） | 未执行真实断电/硬件缓存丢失/OS 崩溃/网络文件系统验证；未执行 P3/P5/P6 范围测试；未执行仓库外调用方验证；未执行 Git 写操作；未修改任何代码/其他文档 |

**测试函数数量核对**：`engine` 68 个顶层测试函数（`engine_test.go` 8、`execution_test.go` 21、`management_test.go` 5、`persistence_test.go` 10、`recovery_test.go` 14、`snapshot_test.go` 8、`crash_helper_unix_test.go` 1、`crash_helper_other_test.go` 1），root 21 个（`main_test.go` 12、`server_test.go` 9），与 P2-D3/P4-D3 报告一致。

---

## 3. 文件范围核对与旧测试迁移/退役审查

### 3.1 本轮白名单（实施窗口 mtime + 报告清单 + 源码核对）

| 文件 | 允许动作 | 独立核实 | 判定 |
|---|---|---|---|
| `engine/engine.go` | 修改（P2） | 516 行；mtime 11:13:05；状态改为 `*ledger.StateStore`、`EngineConfig`、10 类命令/参数/Reply、`CancelOrderArgs.OrderID uint64`、`ApplyFn`/`saveSnapshotFn`/`now` 包内注入字段、`StateSnapshot` Clone；无 P3 `lifecycleMu`/`closing` | 合规 |
| `engine/execution.go` | 重写（P2） | 612 行；mtime 11:12:04；单写者写路径、幂等、提交协议、规约校验、fail-stop、只读 GetBook；无旧 domain builders/hash | 合规 |
| `engine/management.go` | 新增（P2） | 278 行；mtime 11:12:14；7 类管理参数/执行函数；文件命名对应 `management_test.go` | 合规 |
| `engine/persistence.go` | 重写（P2） | 76 行；mtime 11:12:35；`walHandle` 仅 strict 接口、`OpenEngine`/`NewEngineWithWAL`/`NewEngineWithConfig`、fail-stop；旧 domain WAL helpers 已移除 | 合规 |
| `engine/recovery.go` | 新增（P2） | 223 行；mtime 11:12:28；`EngineConfig.Validate`、`OpenEngineWithConfig`/`openEngineWithConfig`、`newEngineFromWAL`、`recoverState`、启动失败关闭/清理；命名对应 `recovery_test.go` | 合规 |
| `engine/snapshot.go` | 重写（P2 最小） | 50 行；mtime 11:13:05；`SnapshotPathForWAL`/`Engine.SnapshotPath`/`SaveSnapshot`、空状态拒绝、`saveSnapshotFn` 默认 `ledger.SaveSnapshotFile`；无 P3 状态机、未改 `ledger/snapshot.go` | 合规 |
| `main.go` | 修改（P4） | 414 行；mtime 11:12:53；`ExchangeConfig`/新 Engine 调用、UseNumber/实例 binding、严格元数据/`accountId`/`clientOrderId`/DELETE `ParseUint`、错误映射、仅 3 条路由 | 合规 |
| `server.go` | 修改（P4） | 91 行；mtime 11:13:00；移除提前 `MkdirAll`、`runServerWithConfig` 阶段 A/B/C、关闭顺序保持 | 合规 |
| `engine/engine_test.go` | 重写（P2） | 342 行；mtime 11:15:49；8 个测试；并发/关闭 drain/取消不中止/StateSnapshot/MarketBindingFor/只读查询/确定性矩阵 | 合规 |
| `engine/execution_test.go` | 重写（P2） | 859 行；mtime 11:20:19；21 个测试；幂等/提交/fail-stop/Candidate/生命周期/FZ 子集/确定性序列 | 合规 |
| `engine/management_test.go` | 新增（P2） | 490 行；mtime 11:13:38；5 个测试；管理命令全链路/重放/拒绝/SYSTEM 账户选择/CancelOrderID 边界 | 合规 |
| `engine/persistence_test.go` | 重写（P2） | 382 行；mtime 11:21:57；10 个测试；Genesis/配置无副作用/重启/损坏截断锁/目录条目/启动失败清理/关闭错误 | 合规 |
| `engine/recovery_test.go` | 新增（P2） | 636 行；mtime 11:21:57；14 个测试；Snapshot+增量 vs Full Replay、边界/前缀/增量/超前/配置/旧数据/篡改、运行时背离、持锁、SIGKILL | 合规 |
| `engine/snapshot_test.go` | 重写（P2） | 270 行；mtime 11:20:41；8 个测试；空状态、CXS3 保存/加载/重启、失败保留旧快照、阻塞保存不阻塞命令、closed/nil/并发串行、fail-stop 后保存 | 合规 |
| `engine/crash_helper_unix_test.go` | 重写（P2） | 98 行；mtime 11:16:20；新 SIGKILL 子进程 helper（`AppendExpected` fsync 后、发布前 SIGKILL，支持 Unix 构建约束） | 合规 |
| `engine/crash_helper_other_test.go` | 重写（P2） | 19 行；mtime 11:16:20；非 Unix 显式 unsupported stub/skip | 合规 |
| `main_test.go` | 重写/合并（P4） | 840 行；mtime 11:18:33；12 个测试；HTTP 新契约、精度、幂等/冲突/响应丢失、元数据、账户/客户端订单号、实例 binding、簿、OrderID 边界；含原 `main_stage2_3_2_test.go` 两个测试名/场景适配 | 合规 |
| `server_test.go` | 重写（P4） | 521 行；mtime 11:18:26；9 个测试；strict WAL helper、重启/业务拒绝/状态映射/启动失败/关闭顺序/分阶段无副作用/监听失败保留 WAL | 合规 |
| 4 份 P2/P4 报告 | 新增 | 行数/SHA-256 见顶部；内容与现场一致（未覆盖项如实标注） | 合规 |

### 3.2 旧测试迁移/退役审查

| 文件 | 处置 | V2 §3.5B/报告依据 | 独立核实与覆盖评估 |
|---|---|---|---|
| `engine/snapshot_stage236c_c9_test.go` | 删除 | 旧「Close must not wait for SaveSnapshot」与规格 §6.2 冲突；P3 生命周期测试留待 P3 | 改动前 5 个旧测试（Close during blocked save / after close / concurrent save-close / save not block commands / multiple saves）在 HEAD 存在；旧冲突断言删除符合 V2 §7.4；新 `snapshot_test.go` 覆盖 P2 最小 `SaveSnapshot` 阻塞不阻塞命令、Close 后 closed、并发保存串行；P3 语义（Close 等待、排队 Save 返回 closed、多 Save 最新覆盖、`ledger/snapshot.go` 注入点）明确 `NOT COVERED` |
| `engine/snapshot_stage236c_test.go` | 删除 | 旧 CXSN/domain/C9 语义，仅迁移仍适用断言 | 旧 4 个测试（parent dir sync、three disk states、unreplayable old batch、snapshot/WAL boundaries）多为旧 CXSN/ledger 注入点语义；新恢复/快照测试覆盖 CXS3 保存加载、S 边界、配置不匹配、旧数据拒绝；父目录 sync 注入属 DEC-03/P3，报告标 P3 `NOT COVERED`，未虚假声称 |
| `engine/snapshot_stage236c_matrix_test.go` | 删除 | 旧 CXSN 矩阵/多市场测试 | 旧多市场恢复/损坏边界；新测试覆盖多市场 binding 查询（`TestEngineMarketBindingFor`）、恢复全量深相等/损坏；未见仍适用关键断言被无替代删除 |
| `engine/stage2_3_2_test.go` | 删除 | 旧 domain 状态投影/幂等；业务场景迁移 | 旧 14 个测试；新 `execution_test.go` 覆盖订单生命周期、多 maker、零成交拒绝、撤单、GetBook、幂等重放/冲突、失败命令不消耗 ID（由状态不变/游标断言覆盖）、并发同 Key、Apply 失败不发布等；`management_test.go` 覆盖管理场景 |
| `engine/state_assert_test.go` | 删除 | 旧 domain 深比较断言 helper | 旧断言 helper 绑定旧 domain 状态；新测试使用 `reflect.DeepEqual` ledger `StateStore`、`EncodeSnapshotPayload` 不变量与 Full Replay/增量深相等；`no-rematch` 专属 helper 退役，其语义由恢复只调用 `ledger.ApplyBatch` 与恢复一致性测试间接覆盖（完整固定种子 Reference 属 P6 `NOT COVERED`） |
| `engine/crash_helper_stage236c_unix_test.go` | 删除 | 旧 CXSN 崩溃 helper | 旧 8 个快照临时文件/rename 边界真实崩溃测试；新 `crash_helper_unix_test.go` + `recovery_test.go` 覆盖 `AppendExpected` fsync 后发布前 SIGKILL、Snapshot+Incremental/Full Replay 深相等及订单恢复；旧 CXSN 崩溃场景不再适用；真实断电仍 `UNKNOWN` |
| `main_stage2_3_2_test.go` | 合并/退役删除 | 内容合并进 `main_test.go` 并适配新契约 | 旧 `TestHTTPPrecisionUsesRawDecimalParsing`、`TestHTTPIdempotencyReplayAndConflict` 同名/等价场景保留于 `main_test.go:274-405`，并补齐新必填元数据/账户/客户端订单号/响应丢失/冲突无 WAL；无有效提示被删除 |
| `server_test.go` 中旧测试 | 重写迁移 | strict helper、新契约 | 旧 `TestHTTPPersistenceAndIdempotencyAcrossRestart`、`TestServerStartupFailureDoesNotServeAndReleasesWALLock`、`TestServeListenerShutdownStopsHTTPThenClosesWAL`、`TestErrorStatusMapsInternalAndFailStopTo500`、`TestDefaultWALPathUsesEnvOrDataDir` 保留/适配；旧 `TestServeListenerWaitsForInFlightRequestBeforeClosingWAL` 迁移为 `TestStage36ServerShutdownOrder`；旧 `TestHTTPPersistenceFailureReturns500AndFailStops` 因新协议“Apply 先于 WAL”不再成立，退役并改为业务拒绝不写 WAL + 状态码映射；root 端到端 fail-stop 在 P2/P4 报告均如实标 `NOT COVERED` |
| `orderbook/orderbook.go`、`orderbook/orderbook_test.go` | 保持删除状态（既有 WIP） | V2 §3.5C 明确保持已删除状态，不恢复 | 删除状态早于本实施窗口（无本轮 mtime），未恢复/未修改；合规 |

### 3.3 禁止列表/P3/P5/P6 边界核对

- **未改动（mtime 证据）**：`wal/*`（全部 2026-12-22 或更早，`wal/append_expected_test.go` 2026-12-18）、`domain/*`（2026-12-18）、`matching/*` 既有生产与测试（`planner.go` 2026-12-22；P1 文件 2026-12-23 10:32～10:34）、`ledger/*`（2026-12-22～2026-12-23 10:32；含 `ledger/snapshot.go`、`ledger/state.go`、`ledger/idempotency.go` 未在本轮改写）、P1 文件、既有 docs 根目录文件、`docs/stages/.../design` V1/V2、既有决策/审查、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 删除状态。当前 `git status` 中这些文件的 `M`/`D`/`??` 为任务前既有 WIP/整改/P1 成果，未被本轮回退或覆盖。
- **无 P3 越权**：`engine/engine.go`/`snapshot.go` 无 `lifecycleMu`/`closing`/Close 等待；`ledger/snapshot.go` 未修改（无 `ErrSnapshotDirSyncUncertain`/包内文件阶段注入点）；旧 c9 冲突断言已删除，未保留旧语义。报告明确 P3 `NOT COVERED`。
- **无 P5 越权**：`wal/wal.go` 旧 `Open`/`Append(domain.EventBatch)`/`ReadAll`/`ReadFrom`/`Scan`/`scanFile`、`wal/codec.go` 旧 `encodePayload`/`decodePayload`、`wal/append_expected_test.go` 均未修改；旧路径仅在新在线/启动路径不可达（静态 grep 已核实），符合 P5 未授权边界。报告明确 P5 `NOT COVERED`。
- **无 P6 越权/无 FZ 全矩阵宣称**：未修改 `docs/IMPLEMENTATION_STATUS.md`/FZ 证据表；仅落位 P2/P4 相关测试与部分 FZ 命名子集（FZ-02/03/05/10 子集）；4 份报告均明确 P6/FZ 全矩阵/固定种子独立 Reference `NOT COVERED`、真实断电 `UNKNOWN`。
- **无 `*_extra_test.go`**：`find . -name '*_extra_test.go'` 无输出；新增测试文件均遵循 `management.go→management_test.go`、`recovery.go→recovery_test.go`。
- **既有 WIP/基线**：`git status` 无 staged 变化；HEAD 未变；`go test -count=1 ./...` 与 `-race` 通过，表明既有 ledger/wal/matching/domain 基线测试仍通过；未发现整改/P1 回退。
- **Manifest 观察**：见 §2.1 与 `IR-P2P4-INFO-05`；不属于实施窗口内实施代码改动，归属待 Maintainer 确认。

---

## 4. 逐项功能/契约/测试符合性

| 领域/契约 | 要求（V2/规格/DEC） | 现场实现/测试证据 | 判定 |
|---|---|---|---|
| Engine 状态/配置/API | `state *ledger.StateStore`；`EngineConfig{Markets,MaxIdempotencyEntries}`；`Validate` 无副作用；`OpenEngineWithConfig`/`NewEngineWithConfig` 规范入口；`OpenEngine`/`NewEngine` 默认包装；`MarketBindingFor`；旧 specs 入口移除；`StateSnapshot` Clone | `engine/engine.go:70-97,189-222,254-289,270-279`；`engine/persistence.go:25-54`；`engine/recovery.go:22-38`；`engine/execution.go:82-124`；正则 grep 无旧 `OpenEngineWithMarketSpecs`/`NewEngineWithMarketSpecs`；测试 `engine_test.go:233-259`、`persistence_test.go:62-136`、`engine_test.go:201-231` | 一致 |
| 10 类 CommandType/Reply/参数 | 7 类管理命令新增；`PlaceOrderArgs.AccountID>=1`；`CancelOrderArgs.AccountID`/`OrderID uint64`；`Reply` 扩展三字段；nil 参数命令拒绝；元数据必填/可见 ASCII | `engine/engine.go:55-185`；`engine/management.go:11-50`；`engine/execution.go:23-42,386-531`；`engine/management_test.go:138-490`；`execution_test.go:534-572`；`main_test.go:407-505` | 一致 |
| 幂等运行时 | 单写者 Lookup；同 Key+Hash 重放不写 WAL/不规划/不 Apply/不改状态/`IdempotentReplay=true`；同 Key 不同 Hash `ErrIdempotencyConflict`；容量 `ledger.ErrResourceLimit` 命令级拒绝且已有 Key 可重放；永久保留 `ExpiresAt=nil`/`RetentionPolicyPermanent`；Scope 独立 | `engine/execution.go:291-311,332-334`；`engine/execution.go:225-289`；测试 `execution_test.go:77-182,263-291,687-712,303-385`；`management_test.go:246-305` | 一致（并发屏障测试精度见 MINOR-01） |
| 提交协议/Candidate/fail-stop | 固定顺序 Lookup→前置/容量→Planner→ApplyCandidate→AppendExpected→seq 核对→Store 同一 Candidate；禁止 WAL 成功后 Apply；失败不发布；panic fail-stop；Candidate 不可变；查询只读 | `engine/execution.go:291-384`（前置 313-339；Planner 341-344；契约校验 345-347；Apply 348-354；候选校验/Reply 358-373；WAL 375-381；发布 382）；测试 `execution_test.go:387-532,668-685`、`recovery_test.go:508-546`、`engine_test.go` 相关 | 一致（旧状态指针断言偏弱见 MINOR-03） |
| GetBook 只读语义 | 不写 WAL/不改 Index/Cursors/不分配 ID；fail-stop 后返回最后发布快照；closed 后 Enqueue/Submit `ErrEngineClosed`；未知市场 `ErrMarketNotFound`；无内部引用泄漏 | `engine/execution.go:544-612`；`engine/engine.go:440-458,487-506`；测试 `engine_test.go:67-86,261-279`、`execution_test.go:668-685,574-649` | 一致（Timestamp 行为见 MINOR-06） |
| 管理 API | 7 类内部 API 共用提交协议；`ManagementResult` 深拷贝；`OriginalResponseSummary`；无 SYSTEM+ACTIVE 返回 `ErrNoActiveSystemAccount` 不写 WAL；负 CreatedAt 命令级拒绝；`AccountID` 语义；无 HTTP 路由 | `engine/management.go:112-278`；`engine/execution.go:333-339` 与 `management_test.go:138-490`；`management_test.go:368-443` 覆盖无/多/冻结 SYSTEM；`management_test.go:354-366` 负时间；`server.go:25-29` 仅 3 路由 | 一致 |
| 严格恢复 | `OpenStrict` 唯一入口；validator 持锁加载 snapshot fail-closed；同一实例持锁 `ReadAllRecords`；无 Snapshot 走 Genesis+Full Replay；S 边界 `CommandSequence`/末尾 `EventSequence`；S≤尾部；全前缀连续；增量首条 S+1；恢复后 Cursors==WAL tail；旧数据拒绝且字节/目录不变；不重开/不丢弃锁；启动失败关闭 WAL/清理 | `engine/recovery.go:49-223`（validator 69-80；OpenStrict 78-85；ReadAllRecords 95-98；前缀 146-156；S 边界 158-184；增量 185-199；Genesis/Full 200-217；最终 218-221；startupFailure 124-137）；测试 `recovery_test.go:193-572,630-636`、`persistence_test.go:205-318,353-370`、`snapshot_test.go:31-61` | 一致（增量首缺口测试精度见 INFO-01） |
| Snapshot P2 最小层 | `SnapshotPathForWAL=walPath+".snapshot"`；`SaveSnapshot` 串行/closed 检查/空状态拒绝 `ErrEngineEmptyState`+`ledger.ErrSnapshotInvalidState`；`saveSnapshotFn` 默认 `ledger.SaveSnapshotFile`；nil fn `ErrInternalState`；fail-stop 后允许保存最后发布状态（DEC-06）；无 P3 | `engine/snapshot.go:9-50`；测试 `snapshot_test.go:16-270`；未发现 `lifecycleMu`/`closing`；`ledger/snapshot.go` 未改 | 一致（P3 语义 `NOT COVERED`） |
| 旧路径不可达 | `engine`/`main`/`server` 不调用 `wal.Open`/旧 `Append(domain.EventBatch)`/旧 `ReadAll`/旧 CXSN/`domain.StateStore`/`EventBatch`；`walHandle` 仅 strict API；`domain` 仅用于 decimal 解析 | `engine/persistence.go:12-23`；`main.go:13` 仅用 `domain.ParseQtyUnitsNumber`/`ParsePriceTicksNumber` 与 `domain.MarketSpec` 值转换；静态 grep 生产代码无旧引用；`wal/*` 旧代码本阶段保留但无调用方 | 一致（P5 删除 `NOT COVERED`） |
| HTTP POST /order | 仅 3 条路由；UseNumber/无 float64/实例 binding 精度；accountId 严格 JSON 正整数；clientOrderId `wal.ValidClientOrderID`；三元 metadata 头/体可选、冲突/缺失/非法 400；未知字段忽略；尾随 token 400；响应兼容（LIMIT 200 msg、MARKET 200 matches、拒绝 400 insufficient liquidity）；无幂等预检/无 Lookup | `main.go:45-131,133-171,190-318`；测试 `main_test.go:123-760`；静态 grep 无 `StateSnapshot`/Lookup 调用；`TestStage36HTTPPlaceAccountAndClientOrderID` 验证 body 元数据与持久化订单 | 一致（空 body 字段与头冲突边界见 MINOR-04） |
| HTTP DELETE /order/:id | 路径严格十进制 `ParseUint`（拒绝空/符号/小数/指数/非数字/溢出/0），失败 400 `order not found`；强制 `X-Account-ID` 严格正整数；三元头必填；使用 `DefaultMarket`；同 Key/Hash 重放 200；不同 Key 重复 400 | `main.go:190-204,375-414`；测试 `main_test.go:606-668,808-840`、`main_test.go:407-505` DELETE 用例 | 一致 |
| HTTP GET /book/:market | 通过 `CmdGetBook` 只读快照；响应结构 `OrderbookRep` 不变；未知市场 400；closed 503；fail-stop 查询仍可返回最后发布快照；订单 ID 安全转换内部错误 500 | `main.go:328-373`；`engine/execution.go:547-612`；测试 `main_test.go:763-806`、`engine_test.go:261-279`、`execution_test.go:668-685` | 一致（Timestamp=0 见 MINOR-06；root e2e fail-stop `NOT COVERED`） |
| 错误映射 | 元数据/输入 400；JSON 解析/尾随 400 `invalid request`；无效 type 417 `invalid order type`；未知市场 400；订单不存在 400；幂等冲突 400；资源上限 400；`OrderRejected` 400；closed 503；内部/fail-stop 500 不泄露细节 | `main.go:154-188`；测试 `main_test.go:213-272,312-405`、`server_test.go:157-182`（映射单测）；Engine 错误语义由 engine 测试验证 | 一致（Cancel 错误包装见 MINOR-05；root e2e fail-stop `NOT COVERED`） |
| 启动/关闭 | 移除提前 `MkdirAll`；阶段 A 配置校验无副作用；阶段 B 旧/损坏/未知条目不变；阶段 C 监听失败 `CloseWithError` 释放锁、不删除新建 WAL；`serveListener` 先 HTTP `Shutdown` 后 Engine/WAL `Close`；测试 strict WAL 读取 | `server.go:31-91`；测试 `server_test.go:197-521` | 一致（时序测试见 MINOR-02） |
| root 测试迁移/退役 | 旧 `main_stage2_3_2_test.go` 合并；`server_test.go` strict helper；旧有效断言保留；无 `*_extra_test.go`；无与规格冲突旧断言残留 | `main_test.go:1-121`（helper/常量）、`:123-840`；`server_test.go:1-521`；旧名称核对见 §3.2；无旧 `mustCountWALRecords`/`wal.ReadAll` 引用 | 一致 |

---

## 5. 测试真实性、充分性与报告核查

### 5.1 真实性/充分性核实

- **真实执行**：本次独立执行全量测试、race、vet、cover、SIGKILL 与定向测试，exit 0；未发现伪造输出、空断言或测试被静默跳过（`t.Skip` 仅非 Unix 平台 stub；Linux 构建下不被编译或条件不触发）。
- **测试不依赖 sleep/随机决定并发通过（总体）**：Engine 并发/关闭/快照测试使用 channel gate/`sync.WaitGroup`/atomic（`engine_test.go:88-199`、`snapshot_test.go:111-160,216-270`、`execution_test.go:303-385`）；但 server 关闭测试与同 Key 并发测试存在 MINOR-01/MINOR-02 所述弱点，属于精度/稳健性问题，不是造假。
- **故障注入分级诚实**：Engine `applyFn`/`saveSnapshotFn`/`now`/instrumentedWAL 为包内测试注入；SIGKILL 为真实子进程 kill（`crash_helper_unix_test.go:32-97`）；报告未把 SIGKILL 冒充真实断电；真实断电标 `UNKNOWN`。
- **断言质量**：FZ-10 测试断言指针等价、发布前后 `EncodeSnapshotPayload` 字节、旧状态不可变（但旧状态断言偏弱，见 MINOR-03）；幂等测试断言 WAL append 计数、状态深相等、Index；恢复测试对文件哈希/目录条目/原始字节比对；HTTP 测试断言状态码/消息/响应结构/WAL 条数/持久化字段。整体真实有效。
- **SIGKILL 测试实际执行**：`TestStage36SubprocessSIGKILLAfterWALBeforePublish` 与 `TestStage36SubprocessSIGKILLBoundaryRestart` 均 PASS（各 0.10～0.11s，未跳过）；两个测试共享同一 `verifySIGKILLBoundaryRestart` helper（重复执行同一场景，命名与报告一致，不构成伪造）。
- **旧测试退役覆盖**：旧 c9 冲突断言、CXSN/domain 测试退役均在 V2 §3.5B 授权；新测试覆盖 P2/P4 关键场景；P3/P5/P6 及完整 Reference 未覆盖项均如实标注，未以整体测试替代逐项 FZ。

### 5.2 报告与现场一致性

| 报告项 | 报告声称 | 独立核实 | 判定 |
|---|---|---|---|
| 命令与结果（P2-D3/P4-D3） | 全量、race、vet、diff check、cover、SIGKILL、gofmt 全 PASS；engine 78.5%、root 87.4% | 本次独立执行均 PASS；cover 单跑 78.5%、与 root 合跑观察到 78.6%，root 87.4%；差异属观察值/调用口径，非伪造 | 一致（覆盖口径见 INFO-06） |
| 测试函数数 | engine 68、root 21；engine 测试文件 8 | 实测 68/21/8，一致 | 一致 |
| 文件范围/退役 | 列明生产/测试/报告文件与退役清单；未修改 `wal/*`/`ledger/*`/既有 docs/Manifest | 实施窗口 mtime 与 grep 证实；Manifest 11:24:18 观察见 INFO-05；实施窗口内无禁止文件修改 | 一致（Manifest 归属待确认） |
| 未覆盖项/诚实性 | P3/P5/P6/FZ 全矩阵/真实断电/root e2e fail-stop/外部调用方明确 `NOT COVERED`/`UNKNOWN`；不构成验收/Commit/Push | 报告内容一致；未发现虚称 | 一致 |
| 已知风险 | P2-D2 §4 披露 `GetBook.Timestamp=0`、P3 未实现、root e2e fail-stop 未注入 | 源码/测试与报告一致；Timestamp 确为 0（ledger Order 无时间戳）；P3 字段不存在；root 仅映射单测 | 一致（Timestamp 见 MINOR-06） |

---

## 6. 问题清单

> 严重程度：`BLOCKER` / `MAJOR` / `MINOR` / `INFO`。本次 **0 项 BLOCKER、0 项 MAJOR、6 项 MINOR、6 项 INFO**；均为非阻塞，不影响 P2+P4 合并实施 `PASS`。

| 编号 | 严重程度 | 问题 | 证据 | 影响 | 建议 |
|---|---|---|---|---|---|
| **IR-P2P4-MINOR-01** | MINOR | **并发同 Key 测试未满足 V2 §5.3 的确定性“两命令先排队”屏障要求**：`TestStage36ConcurrentSameKeySingleWAL`/`DifferentHash` 仅用 `start` channel 同时放行两个 goroutine 调用 `Submit`，未用包内 `applyFn`/enqueue gate 保证两命令都入队后才执行第一条；极端调度下可退化为串行而测试仍通过。 | `engine/execution_test.go:303-343,345-385`；V2 §5.3“测试使用确定性屏障…保证两命令均先排队”与 §9.1；已有包内 `applyFn` 可注入阻塞（`engine/engine.go:196-202`）。 | 不证明“两命令确实同时在队列中”的并发语义；实现源码仍为单写者 Lookup（`execution.go:291-311`），不构成产品缺陷；报告“barrier 并发”表述偏强。 | 在第一个 `applyFn`/提交前注入 gate 阻塞首条命令，确认第二条已入队（Enqueue 返回）后释放；断言两次 Apply/WAL 仅 1 次、1 个非重放 + 1 个重放。 |
| **IR-P2P4-MINOR-02** | MINOR | **Server 关闭/启动测试使用 `time.Sleep` 作为时序编排，违反 V2 §9.1 “禁止 sleep/随机时序决定并发测试通过”**：`TestServeListenerShutdownStopsHTTPThenClosesWAL`/`TestStage36ServerShutdownOrder` 用 10ms 轮询启动、50ms 等待请求进入 handler，并在关闭后用 `time.After(150ms)` 断言未退出。 | `server_test.go:254-268,303-309,352-366,387-398,410-428`；V2 §9.1。 | 高负载/慢 CI 下 50ms 可能不足导致偶发失败（本次普通与 race 均通过）；不是产品逻辑错误。 | 用确定性同步替代 sleep：测试可注入/包装 handler 或在请求体 Reader 被首次 Read 时发信号；关闭后用 channel/锁确认 active handler 已开始而非固定等待；保留超时仅作失败保护。 |
| **IR-P2P4-MINOR-03** | MINOR | **FZ-10“旧状态未被 Apply 修改”断言偏弱**：`TestStage36FZ10PublishSameCandidate` 在命令前取 `before := eng.StateSnapshot()`（`Clone()`），若 `ApplyBatch` 原地修改输入 state，该 clone 不会反映，无法证明输入状态指针未变。 | `engine/execution_test.go:461-512`（`before := eng.StateSnapshot()`）；`ledger/state.go:104-193`（StateSnapshot 返回 Clone）；P2-D2 §3.3 声称“旧状态未被 Apply 修改”。 | Candidate 指针/字节不可变已真实断言；旧状态指针不可变证据不足（既有 `ledger.ApplyBatch` 本身有 Clone 且 ledger 测试通过，风险低）。 | 在 `applyFn` 中保存传入 `state` 指针与 `EncodeSnapshotPayload(state)` 前后字节，命令后断言二者不变；或直接比较输入指针在 Apply 前后内容。 |
| **IR-P2P4-MINOR-04** | MINOR | **POST body 显式空元数据与 header 同时提供时未按 DEC-04 判冲突**：`chooseMetaField` 用 `bodyVal != ""` 判断是否提供；body `"idempotencyKey":""` + 合法 `Idempotency-Key` header 时按“仅 header 提供”采用 header，未返回 400。 | `main.go:206-218`（`headerVal != "" && bodyVal != ""`；`if value == "" { value = bodyVal }`）；V2 §6.2/DEC-04“同时提供且不同 → 400”；`main_test.go:407-505` 未覆盖空 body 字段+header 场景。 | 轻微契约边界偏差；最终值合法且非法空值被 header 遮蔽；不影响正常客户端与安全。 | 用 `*string` 或 presence 标记区分“未提供”与“提供空串”；若 body 字段存在且 header 存在且值不同（含空串）返回 400；补测试。 |
| **IR-P2P4-MINOR-05** | MINOR | **Cancel Planner 非元数据错误全部包装为 `ErrOrderNotFound`**：`prepareCancelOrder` 仅放行 `ErrInvalidCommandMeta`/`ErrRequestHashMismatch`/`ErrCursorMismatch`，其余（含 `matching: funds trading disabled`、`nil state`、`cancel reservation invalid` 等）统一包装 `ErrOrderNotFound`。 | `engine/execution.go:490-505`；`matching/planner.go:928-980`（含 `funds trading disabled`、`cancel reservation invalid` 等普通 error）。 | 业务拒绝仍为命令级、无 WAL/状态变化，不触发 fail-stop；但 HTTP/日志错误语义被误报为 `order not found`，内部不变量错误可能未被识别为内部错误。 | 对 `PlanCancel` 的明确订单不存在/不可撤错误继续映射 `ErrOrderNotFound`；对 funds 未启用等业务错误保留原错误；对内部不变量类错误返回 `ErrInternalState`/fail-stop（与 V2 §5.6 对齐）。 |
| **IR-P2P4-MINOR-06** | MINOR | **`GetBook` 返回 `OrderSnapshot.Timestamp` 恒为 0（旧 API 字段语义兼容性变化）**：新 `ledger.Order` 无创建时间字段，`executeGetBook` 未填充 `Timestamp`；P2-D2 §4 已披露但非规格明确豁免。 | `engine/execution.go:585-590`（`OrderSnapshot{ID,Price,Size,Bid}` 未设 Timestamp）；`ledger/order.go:28-46` 无时间戳字段；`main.go:320-333,354-371` 原样返回；P2-D2 §4。 | HTTP `/book` JSON 结构保持但 `timestamp` 字段语义退化为 0；旧客户端如依赖该值需知悉；不影响撮合/簿/账本正确性。 | 在本阶段作为已披露限制由用户验收确认；若需保留时间戳，后续经批准扩展 ledger schema/Snapshot/WAL 并提供迁移/版本决策，不在本轮擅自修改。 |
| **IR-P2P4-INFO-01** | INFO | **`TestStage36RecoveryRejectsIncrementalFirstGap` 实际由全前缀连续性检查拒绝，未独立命中增量首条 S+1 分支**：构造记录 `[1,3]` 在 `recoverState` 前缀循环 `i=1 want=2` 已返回 `errRecoveryBoundary`；因此增量循环（`recovery.go:189-192`）在当前全前缀校验下为防御性不可达。 | `engine/recovery_test.go:285-321`；`engine/recovery.go:146-156,185-199`。 | 行为正确（不连续记录被拒绝），但测试证据名称/报告描述的“首增量缺口”分支覆盖不精确；属于防御性断言。 | 保留测试（仍验证拒绝）；在报告/注释中说明前缀检查优先覆盖该场景，或单独为增量循环做等价单元测试（需绕过前缀断言），不必改产品代码。 |
| **IR-P2P4-INFO-02** | INFO | **`TestStage36StateSnapshotIsolation` 未真正验证 IdempotencyIndex 嵌套指针深拷贝**：测试对 range 复制的 `record.Result.RetentionPolicy` 赋值（`Result` 为值类型），即使 Clone 浅拷贝嵌套指针也不会被该赋值暴露。 | `engine/engine_test.go:201-231`；`ledger/state.go:104-193`（Clone 对 Index 调用 `cloneIdempotencyRecord`）；`ledger/idempotency.go:28-31`（`Result` 为值字段）。 | 测试已验证 Accounts/Orders/Markets/Control/Index map 隔离；嵌套 `*MatchesSummary`/`*ManagementResult` 隔离未直接证明（`Clone` 为既有 ledger 实现且未改）。 | 在快照中改写嵌套指针指向内容（如 `*snap.IdempotencyIndex[k].Result.MatchesSummary` 的第 0 项或 `ManagementResult.AccountID` 目标值），断言 published 状态不变。 |
| **IR-P2P4-INFO-03** | INFO | **顶层 panic recover 对 `CmdGetBook` 也调用 `failStop`，与 V2 §5.2 “任何情况下查询内部不得触发 failStop”存在结构张力**：`execute` defer 不区分查询/写命令；`executeGetBook` 当前无可达 panic 路径（nil 参数、非法市场、簿缺失均返回 error）。 | `engine/engine.go:333-339`（统一 recover → `failStop`）；`engine/execution.go:547-612`（GetBook 仅错误返回）。 | 理论上前提是查询实现出现 panic；当前路径未发现可达 panic，不构成阻塞；若未来查询新增可能 panic 逻辑会误触发 fail-stop。 | P3/后续可让查询 goroutine 对 panic 仅返回内部错误不推进 failStop，或证明查询路径无 panic 并文档化。 |
| **IR-P2P4-INFO-04** | INFO | **`run()` 无顶层 recover；若单写者循环在 `execute` 之外意外 panic，`done` 不会关闭，`CloseWithError` 可能永久等待**：`execute` 内 panic 已被捕获并 fail-stop；`run`/`exec`/`deliver` 现有路径未发现可恐慌操作。 | `engine/engine.go:291-322,324-331,497-506`；V2 §7.4 步骤 6（P3 设计明确要求顶层 recover/统一退出）。 | 低概率防御性问题；属于 P3 生命周期/退出设计，当前不阻塞 P2/P4。 | 后续 P3 在 `run()` 增加顶层 recover/defer 确保 `done` 关闭并将错误写入 `closeErr`；当前可在报告中记录已知风险。 |
| **IR-P2P4-INFO-05** | INFO | **Manifest 在实施报告之后被修改（范围可追溯性）**：`docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md` mtime 11:24:18，晚于 P4-D2（11:24:01）；内容为 P2/P4-D1～D3 `VERIFIED`、P2/P4-D4 `IN_PROGRESS`；该文件在禁止列表。 | `stat` mtime；`find … -newermt '2026-12-23 11:10:00'`；Manifest §10 第 168-175 行；P2-D2 §2.3“未修改 Manifest”声明。 | 与实施代码窗口（11:12:04～11:24:01）不重叠，内容属 Maintainer 复核/本次审查任务登记；仅凭文件系统无法确认作者/授权；P2-D2 的“未修改 Manifest”声明需限定为实施期间。 | Maintainer/team-lead 在状态记录中确认 11:24:18 Manifest 更新的归属与授权；审查不将 Manifest/决策/设计/既有文档改动归因于 Implementer。 |
| **IR-P2P4-INFO-06** | INFO | **覆盖率观察值口径细小差异**：P2-D3/P4-D3 记录 engine 78.5%、root 87.4%；本次 `go test -count=1 -cover ./engine/ .` 观察 engine 78.6%、root 87.4%，单独 `go test -count=1 -cover ./engine/` 观察 78.5%。 | 本次两条命令实际输出；P2-D3 §1、P4-D3 §1。 | 报告值可由单独 engine 覆盖命令复现，合跑时出现 0.1% 差异（观察值非门槛/非验收指标）；不构成伪造或功能问题。 | 后续报告可统一注明覆盖率命令与参数口径；无需因此重审。 |

---

## 7. 测试/未覆盖项分类（PASS / FAIL / UNKNOWN / NOT COVERED）

| 项目 | 状态 | 证据/说明 |
|---|---|---|
| Engine 状态/配置/10 类命令/管理 API/Reply/OrderID 边界 | **PASS** | `engine_test.go`、`management_test.go`、`execution_test.go` 定向/全量通过；源码核对一致 |
| 幂等 Lookup/重放/冲突/容量/永久保留/Scope 独立/`OrderRejected` 持久化 | **PASS** | `execution_test.go:77-291,687-712`；全量/定向通过；并发确定性屏障精度见 MINOR-01 |
| 提交协议/Apply 先于 WAL/Candidate 不可变/序号核对/fail-stop | **PASS** | `execution_test.go:387-532`；`TestStage36FZ10FailedAppendNoPublish`/`PublishSameCandidate`/`FailStopOnSequenceMismatch`/`InternalPanicFailStop` PASS；旧状态指针断言精度见 MINOR-03 |
| 查询只读/失败后只读/关闭语义 | **PASS** | `engine_test.go:67-86,261-279`；`execution_test.go:574-685`；GetBook Timestamp 兼容性见 MINOR-06 |
| 严格恢复（OpenStrict/锁/边界/前缀/增量/配置/旧数据/字节不变） | **PASS** | `recovery_test.go` + `persistence_test.go` 定向/全量通过；增量首缺口测试精度见 INFO-01 |
| Snapshot P2 最小（CXS3/空状态/注入/失败保留/阻塞不阻塞命令/closed/nil） | **PASS（P2 范围）** | `snapshot_test.go` 8 测试 PASS；P3 完整生命周期不在本阶段 |
| SIGKILL 子进程（WAL fsync 后发布前被杀、重启恢复、增量/Full Replay 深相等） | **PASS（仅进程崩溃语义）** | 本次定向 `-v` 实跑 2 个测试 PASS；不代表真实断电 |
| HTTP POST/DELETE/GET 契约、元数据、UseNumber/实例精度、幂等重放/冲突、OrderID 边界 | **PASS** | `main_test.go`、`server_test.go` 定向/全量 PASS；空 body 字段边界见 MINOR-04；GET Timestamp 见 MINOR-06 |
| Server 启动分阶段无副作用/启动失败释放锁/关闭顺序/监听失败保留 WAL/重启恢复 | **PASS（含时序/覆盖限制）** | `server_test.go` PASS；测试时序见 MINOR-02 |
| 全量基线 `go test -count=1 ./...`、`-race`、`vet`、`git diff --check`、`gofmt -l` | **PASS** | 本次独立执行 exit 0；无 FAIL/SKIP |
| 既有 P1/整改基线不回退 | **PASS** | `ledger`/`matching`/`wal` 既有测试全量/race PASS；相关文件未在本轮改写 |
| 旧路径生产删除/旧 WAL 测试迁移（`wal/append_expected_test.go`） | **NOT COVERED（P5 未授权）** | `wal/wal.go` 旧 `Open`/`Append`/`ReadAll`/`Scan` 等仍在；无在线调用方 |
| P3 Snapshot 生命周期（`lifecycleMu`/`closing`/Close 等待/排队 Save/多 Save 线性化/`ledger/snapshot.go` 注入点/`ErrSnapshotDirSyncUncertain`） | **NOT COVERED（P3 未授权）** | `engine/snapshot.go:21` 声明；`engine` 无对应字段；`ledger/snapshot.go` 未改；旧 c9 冲突断言已退役 |
| P6 FZ-01～FZ-11 最终逐项证据/完整独立固定种子 Reference/关键不变量总检（`TestStage36PlacementSeqInvariant`、`TestStage36SettlementTradeOrderbookCrossInvariant` 等指定名） | **NOT COVERED（P6 未授权；本轮仅 Engine/HTTP 子集）** | 现有测试含部分 FZ 命名子集（FZ-02/03/05/10）与不变量断言；未创建全量目标测试名/逐项证据；报告已如实标注；未声明 FZ 全矩阵 PASS |
| Root 包端到端 HTTP fail-stop 注入 | **NOT COVERED** | `server_test.go:157-182` 仅验证 `errorStatus/errorResponse` 映射；Engine 包已注入真实 fail-stop；报告已标注 |
| 真实断电/硬件缓存丢失/OS 崩溃/网络/共享文件系统语义 | **UNKNOWN** | 仅函数/接口级注入与 SIGKILL；未证明断电安全 |
| 仓库外调用方兼容性/部署环境 | **UNKNOWN** | 仓库内已迁移；仓库外无法核实 |
| 旧 CSP/CLI/管理 HTTP 客户端（管理 API 无 HTTP 路由） | **NOT COVERED** | 按设计不提供管理 HTTP 路由；仅内部 API 测试 |

---

## 8. 独立性声明、限制与最终声明

### 8.1 独立性声明

- 本报告由独立 Reviewer agent（`reviewer-p2p4`）编写；该 agent 未参与 P2/P4 合并实施、未参与 V2 设计或既有 Stage 3.6/整改/P1 实现/测试/报告编写，未参与此前设计审查，亦未受 Implementer/Maintainer/Designer 结论约束；所有结论均基于本次实际读取的源码、测试、报告、设计、规格、决策/Manifest、Git 状态与命令输出。
- 本报告仅创建/写入 `docs/stages/stage3/stage3-6/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_ENGINE_HTTP_V1.md`；未修改任何生产代码、测试代码、实施/测试报告、设计文档、既有 docs、Manifest/决策/审查；未执行任何 Git Commit/Push/Reset/Checkout/Stash 或索引写操作；未删除/覆盖任何既有文件。

### 8.2 限制与无法确认事项

1. **工作区历史 WIP 归因**：工作区含大量既有未提交 WIP/整改/P1 成果；`git diff --stat` 为相对 HEAD 累计口径，无法仅凭当前工作区证明每行历史代码的作者/时间线。本审查以实施窗口 mtime（11:12:04～11:24:01）与静态 grep/报告清单区分，并将 11:24:18 Manifest 更新记为归属 `UNKNOWN` 的 INFO。
2. **仓库外调用方**：`engine.OpenEngineWithMarketSpecs`（已移除）、`OpenEngine`/`NewEngineWithConfig`、`CancelOrderArgs.OrderID` 类型变化、`StateSnapshot` 返回类型变化等对仓库外 Go 调用方的影响无法从仓库确认（`UNKNOWN`）。
3. **真实断电/OS 故障**：未执行真实断电、硬件缓存丢失、fsync 失效、目录 rename/fsync 失败、网络文件系统语义验证；SIGKILL 仅证明进程崩溃后 WAL 重放，故相关语义保持 `UNKNOWN`。
4. **P3/P5/P6 范围**：未实施、未审查其完整实现；本报告中 P3 生命周期、P5 旧路径删除/旧测试迁移、P6 FZ 全矩阵/完整 Reference/逐项验收证据均为 `NOT COVERED`；P2/P4 报告亦未声称完成。
5. **审查深度**：未对仓库全部历史 Stage 3.1～3.5 代码逐行重审，未对 `ledger`/`matching`/`wal` 既有低层实现做完整独立算法证明；已对照关键接口、Apply 纯函数调用、strict WAL/handle 接口、Snapshot 加载与状态不变量测试验证集成边界。未执行真实 HTTP 长连接/并发压测/安全渗透测试。

### 8.3 最终声明

1. 本报告是 `PE-S36-INT-P2P4-IR-001` Rev 1（Manifest `P2/P4-D4`）的**独立实施审查报告**，对 P2+P4 合并实施（`PE-S36-INT-P2P4` Rev 1）给出 **`PASS`**：实施与已批准 V2 设计 §3.4 P2/P4、§3.5、§5、§6、§7 P2、§8、§9、§10、DEC-01～DEC-11 及用户「B」合并授权一致；范围合规、无 P3/P5/P6 越权、无既有基线回退、测试真实有效、报告与现场一致；遗留 6 项 MINOR 与 6 项 INFO（均非阻塞，见 §6）。
2. 本报告的 `PASS` **不等于**用户验收（P2/P4-D5 仍由用户决定），**不构成** Commit、Push、合并、部署、P3/P5/P6 实施、修改范围外文件或修改规格/既有文档的授权。
3. 未覆盖项保持原状态：P3 完整 Snapshot 生命周期 `NOT COVERED`；P5 旧路径生产删除/旧测试收口 `NOT COVERED`；P6 FZ-01～FZ-11 全矩阵、固定种子独立 Reference、关键不变量逐项验收 `NOT COVERED`；root 端到端 fail-stop 注入 `NOT COVERED`；真实断电/硬件缓存丢失/OS/网络文件系统语义 `UNKNOWN`；仓库外调用方 `UNKNOWN`。
4. 本报告未修改任何代码、测试、报告、设计或既有文档；仅新增本文件；未执行任何 Git 写操作。

---

## 附录：关键证据索引

- 独立审查对象（P2）：`engine/engine.go`、`engine/execution.go`、`engine/management.go`、`engine/persistence.go`、`engine/recovery.go`、`engine/snapshot.go`；测试 `engine/engine_test.go`、`execution_test.go`、`management_test.go`、`persistence_test.go`、`recovery_test.go`、`snapshot_test.go`、`crash_helper_unix_test.go`、`crash_helper_other_test.go`。
- 独立审查对象（P4）：`main.go`、`server.go`；测试 `main_test.go`、`server_test.go`；退役 `main_stage2_3_2_test.go`。
- 4 份 P2/P4 报告：见顶部元数据（行数/SHA-256）。
- 权威设计/审查/决策/Manifest：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（SHA-256 `af02a237…`）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V2.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_DEC_APPROVAL_P1_AUTHORIZATION_V1.md`、`..._P1_ACCEPTANCE_P2_AUTHORIZATION_V1.md`、`..._P2_P4_MERGE_AUTHORIZATION_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §9/§10。
- 既有低层对照（只读）：`ledger/apply.go`、`ledger/state.go`（Clone 104-193）、`ledger/order.go`（Order 28-46）、`ledger/idempotency.go`、`ledger/snapshot.go`（未改）、`matching/planner.go`（PlanCancel 928-980）、`matching/management_planner.go`、`wal/open_strict.go`、`wal/wal.go`（旧入口保留）、`wal/codec.go`（旧 codec 保留）。
- 本次实际命令与结果见 §2.2；问题证据见 §6；未覆盖分类见 §7。
