# STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V2.md — Stage 3.6 剩余集成设计修订版 V2 独立审查报告

> **文档性质：INDEPENDENT DESIGN REVIEW（独立事前设计审查 / N-D2-V2 产物）**
>
> - **Task ID / Revision**：`PE-S36-INT-DR-002` / `Rev 1`（仅对当前输入版本与授权范围有效；输入或范围变化须由 Maintainer 更新任务并重新审查）。
> - **独立审查主体 / 方式**：独立 Reviewer agent（`reviewer-int-v2`）编写。该 agent **未参与** `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（N-D1-V2）或 V1（`N-D1`）的设计，**未参与** 既有 Stage 3.6 未提交实现/测试的编写，**未参与** 整改设计/整改实施或此前审查；本次以只读方式独立检查 V2 设计、V1 设计、V1 审查报告、权威规格、整改成果、上级审查/Manifest/决策记录、源码/测试与 Git 状态，并实际执行只读验证命令；**仅创建本报告文件**。
> - **审查对象**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（Design agent 产出，Task ID `PE-S36-INT-002` / `Rev 1`，产物 ID `N-D1-V2`，Supersedes V1，959 行；SHA-256 `af02a23786bfa36b9a9aa39e790c987485e68da5a647e908520dfa30b3ff8e1a`；mtime `2026-12-23 10:16:39 +0800`）。
> - **条件来源 / 历史输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V1.md`（`PE-S36-INT-DR-001` / `Rev 1`，`CONDITIONAL PASS`；2 MAJOR + 8 MINOR + 2 INFO）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V1.md`（`PE-S36-INT-001` / `Rev 1`，808 行；SHA-256 `b58871c2560fa2780662196c15fb4ce5807ca72956d9b8de5b88f35d907038de`；mtime `2026-12-23 09:59:03 +0800`，独立核对未被改写）。
> - **权威与对照输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（§4～§8、§11 ADR-022）、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_REMEDIATION_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_REMEDIATION_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_REMEDIATION_V1.md`；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §4～§7、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_REMEDIATION_CONTINUE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`。
> - **输入 Git 版本**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区（保留原状；含既有 WIP、整改成果、N-D1/N-D2、N-D1-V2 与既有 `docs/STAGE3_6_*` 文档）。
> - **审查日期**：2026-12-23。
> - **审查范围与限制**：只读检查仓库源码/测试/文档/Git 状态/Diff，并只读执行下文列出的验证命令；**仅创建/写入本报告文件**。未修改任何生产代码、测试代码、V1/V2 设计或其他文档；未执行任何 Git 写操作（无 Commit/Push/Reset/Checkout/Stash/修改索引）；未删除/覆盖任何既有文件。
> - **重要声明**：**本报告的 `PASS` 仅表示 N-D1-V2 在本次审查范围内满足设计层验收（V1 审查条件已在设计层关闭，未发现新的 BLOCKER/MAJOR），可作为后续实施设计与任务拆分（N-D3）的设计基础；不等于实施授权、不等于用户验收，不构成 Commit、Push、合并、部署或 Stage 3.6 整体验收授权。** `DEC-01`～`DEC-11` 仍全部为待用户批准提案；`BLOCKER-01`～`BLOCKER-06` 仍为开放/`NOT COVERED`，真实断电/硬件缓存丢失仍为 `UNKNOWN`。

---

## 1. 审查结论

**主结论：`PASS`（设计层通过 / 可作为进入 N-D3 的设计基础；建议性意见见 §6，非阻塞）。**

统计：**0 项 BLOCKER、0 项 MAJOR、2 项 MINOR、2 项 INFO**（详见 §6）。

具体含义：

1. **V1 审查条件全部在设计层关闭/合理回应**：
   - `INT-DR-MAJOR-01`：V2 明确在 `ledger/market.go` 新增导出只读薄封装 `ValidAssetID(value string) bool` 委托既有同包 `validAssetID`（`ledger/state.go:396`），不复制规则、不修改 `ledger/state.go`；`matching/management_planner.go` 调用该 API；`ledger/market.go` 已列入 §3.5A 白名单与 §8.1 变更清单，`ledger/market_test.go` 补导出测试；白名单/接口/测试方案具体可行。独立核实：`ledger` 包已导入 `wal`（`ledger/state.go:8`、`ledger/market.go:9`），`matching` 已导入 `ledger`（`matching/planner.go:10`），同包委托无依赖方向问题；当前无导出 `ValidAssetID`，与该方案一致。
   - `INT-DR-MAJOR-02`：`wal/append_expected_test.go` 已明确加入 §3.5B 测试白名单与 §9.4 迁移清单；§7.5.5 给出 `openWAL` → `openStrictWALForTest`（`OpenStrict`）迁移方案并保留既有 6 个测试覆盖；FZ-10 目标测试落位与该文件白名单一致（`TestStage36FZ10AppendExpectedConcurrentSingleWinner`）。独立核实：该文件为 HEAD 跟踪文件，`openWAL` 9 处（行 22/39/62/84/102/139/158/175/192），`openWAL` 定义（`wal/wal_test.go:23-29`）调用旧 `wal.Open`，现有测试使用 `strictEventBatchDTO` 严格批次与 `w.writeFn`/`w.syncFn`（`wal/wal.go:62-64`，`OpenStrict` 已设置同名字段）；迁移到 `OpenStrict` 在空/新建目录和重开场景可行。
   - `INT-DR-MINOR-01`～`MINOR-08` 与 `INFO-01/02`：逐项有明确修订与对应章节/白名单/测试落位（详见 §4.1 关闭表）；`DEC-01` 已补 `CREATE_ACCOUNT(SystemAccountID, SYSTEM)` 开通步骤与测试 bootstrap 约定；`DEC-11` 明确推荐 `CancelOrderArgs.OrderID uint64` + HTTP 严格 `ParseUint`；`CreatedAt>=0` 列为 7 类 Planner 公共前置；多 SYSTEM 账户规则固定并正式编号 `DEC-10`；关键不变量进入 §9.3/§10.1 验收与测试文件名；Engine 侧 `saveSnapshotFn` 注入层与 ledger 包内注入点分离；服务器启动无副作用按阶段 A/B/C 区分并删除 §9.4 问句；`GetBook` 查询语义独立、删除 `DEC-06` 误引；工作区计数采用折叠/展开口径；`OpenStrict` 返回后持锁 `ReadAllRecords()` 锁生命周期/双扫描/失败关闭路径明确且不改 `SnapshotValidator` 签名。
2. **未发现新的 BLOCKER/MAJOR 级缺陷或与规格/已审查整改成果的冲突**：V2 保留了 V1 的有效设计（单写者串行化与固定提交协议、Candidate 不可变与原子发布、fail-stop、幂等永久保留与容量准入、`OpenStrict` 唯一入口与严格恢复、CXS3 Snapshot 生命周期锁/Close 等待语义、`MAJOR-01`～`MAJOR-07`/`MINOR-03` 整改成果、ADR-022 旧数据拒绝），并明确 V1 原件保持不改。FZ-01～FZ-11 目标测试名与规格 §7.3 逐项精确一致（25/25，无缺失/多余），当前状态仍标注 `NOT COVERED`，未伪造执行结果。
3. **范围/白名单/授权边界清晰**：V2 仅将 `ledger/market.go`、`wal/append_expected_test.go`、`ledger/market_test.go`、`ledger/settlement_test.go`、`ledger/orderbook_test.go` 等纳入扩展白名单，新增源文件与测试文件均明确在 `DEC-08` 下待批；`MAJOR-08` 范围外文件（`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 删除状态、既有 docs 等）列为禁止修改；未声称已批准任何 DEC，未授予实施/Commit/Push/部署权限。
4. **非阻塞残余问题**：2 项 MINOR（管理 Planner 非法输入错误 sentinel 未唯一固定；个别条件修改/`os.Stat` 预检查未完全纳入 DEC 授权文本）与 2 项 INFO（`DEC-01` 默认 binding 与规格测试向量差异需在测试中显式配置；范围/mtime 观察），详见 §6；均可在 N-D3/P0 或 DEC 决策记录中澄清，不影响本结论。
5. **不能误读**：`PASS` 不是实施授权，也不代表当前工作区已实现 Stage 3.6；进入 N-D3/实施前仍须用户对 `DEC-01`～`DEC-11` 作出明确决定并记录，且按 `DEC-07` 另行明确实施授权；`BLOCKER-01`～`BLOCKER-06` 仍全部开放，FZ-01～FZ-11 仍为 `NOT COVERED`，真实断电/硬件缓存丢失仍为 `UNKNOWN`。

---

## 2. 审查方式、输入基线与独立执行命令

### 2.1 输入基线（本报告写入前）

| 项目 | 独立核实结果 |
|---|---|
| 分支 / HEAD | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556` |
| `git status --short` | 43 行（`docs/stages/stage3/stage3-6/` 下未跟踪文档被折叠为一行） |
| `git status --short --untracked-files=all` | 46 行：**23 `M` + 2 `D` + 21 `??`**；较 V2 写入前基线（45 项 = 23 M + 2 D + 20 ??）新增 1 项即本审查对象 V2，与 V2 §2.1 口径说明一致 |
| `git diff --stat` | `25 files changed, 2451 insertions(+), 2293 deletions(-)`（相对 HEAD 的累计工作区口径，含既有 WIP 与整改成果；与 V1/V1 审查报告基线相同） |
| `git diff --check` | 无输出，exit 0 |
| V2 被审查文件 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（959 行，172885 字节，mtime `2026-12-23 10:16:39`，SHA-256 `af02a237...b3ff8e1a`） |
| V1 设计文件 | 808 行，SHA-256 `b58871c2560fa2780662196c15fb4ce5807ca72956d9b8de5b88f35d907038de`，mtime `2026-12-23 09:59:03`（早于 V1 审查报告 10:07:17 与 V2 10:16:39；未在 09:59:03 后被改写的文件系统证据成立） |
| V1 审查报告 | 246 行，SHA-256 `6defd0867cf6c311394a152e3cb5d589901f5aed25efbad269f709539e372307`，mtime `2026-12-23 10:07:17` |
| 当日文件 mtime 分布 | `2026-12-23` 被修改文件仅 5 个：决策记录（09:52:33）、V1（09:59:03）、V1 审查报告（10:07:17）、`docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md`（10:11:56）、V2（10:16:39）；**无生产代码/测试代码在当日被修改** |
| V1 审查后（10:07:18 之后）变更 | 仅 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md`（10:11:56，早于 V2 创建；内容为 §7 N-D3 启动前置条件更新）与 V2（10:16:39）；无代码/测试/V1/其他文档改动 |
| 既有整改基线状态 | M-D5 独立实施审查 `PASS`（0 BLOCKER/0 MAJOR；2 MINOR + 4 INFO）；`MAJOR-01`～`MAJOR-07`、`MINOR-03` 已在工作区实现；本次只读复核低层 API/测试仍存在且 `go test` 通过 |

### 2.2 本次实际执行的只读命令与结果（均在 `/data/workspace/crypt-exchange` 执行）

| 命令 | 实际结果 |
|---|---|
| `git branch --show-current` / `git rev-parse HEAD` | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556` |
| `git status --short` | 43 行；`git status --short --untracked-files=all` 为 46 行（23 `M` + 2 `D` + 21 `??`） |
| `git diff --stat` | `25 files changed, 2451 insertions(+), 2293 deletions(-)` |
| `git diff --check` | 无输出，exit 0 |
| `go test -count=1 ./...` | exit 0：`root 0.426s`、`domain 0.007s`、`engine 2.166s`、`ledger 0.062s`、`matching 0.013s`、`wal 0.469s` |
| `go vet ./...` | 无输出，exit 0 |
| `go test -race -count=1 ./...`（补充） | exit 0：`root 1.445s`、`domain 1.029s`、`engine 4.199s`、`ledger 1.285s`、`matching 1.061s`、`wal 2.885s` |
| `wc -l` / `sha256sum` / `stat -c '%y %s %n'`（V1、V1 审查报告、V2） | V1：808 行 / `b58871c2...` / 09:59:03 / 129413 字节；V1 审查报告：246 行 / `6defd086...` / 10:07:17 / 47226 字节；V2：959 行 / `af02a237...` / 10:16:39 / 172885 字节 |
| `find . -path ./.git -prune -o -type f -newermt '2026-12-23 00:00:00' -printf ... \| sort` | 仅 5 个文档文件（见 §2.1）；当日无代码/测试改动 |
| `find . -path ./.git -prune -o -type f -newermt '2026-12-23 10:07:18' -printf ... \| sort` | 仅 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md`（10:11:56）、V2（10:16:39） |
| `grep -rn "TestStage36" --include='*.go' .` | 无匹配（FZ-01～FZ-11 目标测试不存在） |
| `grep -rn "AddMarket" --include='*.go' .` | 无匹配（`AddMarket` 已移除） |
| `grep -rn "ValidAssetID\|validAssetID" ledger/ wal/ matching/` | 仅内部 `validAssetID`（`ledger/state.go:396`、`wal/codec.go:2465`）与测试名/测试调用（`ledger/state_test.go:182`、`wal/codec_test.go:918`）；**无导出 `ledger.ValidAssetID`** |
| `grep -c 'openWAL(' wal/append_expected_test.go` / `wal/wal_test.go` | `9` / `35`；`openWAL` 定义于 `wal/wal_test.go:23-29` 并调用 `Open(path)`（`wal/wal.go:77`） |
| `grep -n '^func Test' wal/append_expected_test.go` | 6 个既有测试（`TestAppendExpectedWritesAndReopens`、`TestAppendExpectedSequenceAndValidation`、`TestAppendExpectedRejectsInvalidBatchBeforeWrite`、`TestAppendExpectedConcurrentSameExpectedOnlyOneSucceeds`、`TestAppendExpectedFailureModes`、`TestNextSequenceClosedAndExhausted`） |
| Python 比对规格 §7.3 与 V2 §9.2 `TestStage36[A-Za-z0-9]+` | 规格 25 个名称、V2 9.2 为 25 个名称；`missing=[]`、`extra=[]`（逐项精确一致） |
| `ls engine/ ledger/ matching/ wal/`、`ls *.go` | 核实 V2 提及的既有/新增测试文件：`engine/management_test.go`、`engine/recovery_test.go`、`matching/management_planner_test.go` 当前不存在（标为新增，符合设计）；其余列出的引擎/根/ledger/wal 测试文件均存在；`engine` 无 `management.go`/`recovery.go`（新增）；`ledger/settlement_test.go`、`ledger/orderbook_test.go` 存在；`wal/schema_test.go` 存在（V2 未列，因 `wal/schema.go` 不改） |
| `gofmt` / 覆盖率 / 定向 FZ / SIGKILL / 故障注入 / 固定种子 Reference / 真实断电 | **本次未执行，未声称执行**；仅作为设计阶段目标方案审查，不冒充已通过结果 |

**执行命令说明**：本次实际执行的命令均为只读检查或只读测试；`go test -race -count=1 ./...` 为补充独立证据（与 V2 §2.1 声明“本轮未执行 race”不冲突，仅证明现有旧在线路径与低层基线可运行）。未修改工作区任何代码/测试/设计/其他文档；未执行 Git 写操作。

---

## 3. 独立核实的现状事实与设计描述对照

### 3.1 设计现状描述与关键源码/测试核对

| 设计陈述（V2） | 独立核实结果 | 判定 |
|---|---|---|
| Engine 仍以 `domain.StateStore` 为在线状态、`StateSnapshot()` 返回 `*domain.StateStore` | `engine/engine.go:135-136` `state atomic.Pointer[domain.StateStore]`；`:206-212` 返回 `current.Clone()`（`*domain.StateStore`） | 一致 |
| Engine 仍调用旧 `wal.Open`、旧 `Append(domain.EventBatch)`/`ReadAll`/`ReadFrom` | `engine/persistence.go:15-21` `walHandle` 含上述旧方法；`:49` 调 `wal.Open(absPath)` | 一致 |
| 旧 Snapshot 为 `CXSN`、无 `lifecycleMu`/`closing` | `engine/snapshot.go:22` `SnapshotMagic = "CXSN"`；`engine/engine.go:142-145` 为 `snapshotMu`/`snapshotHooks`；无 `lifecycleMu`/`closing` | 一致 |
| 旧启动恢复 `loadStartupState`/`replayWALFrom` 使用 domain/CXSN | `engine/persistence.go:98-152`（V1 已核实，本次抽核同文件结构与旧 `wal.Open` 路径一致） | 一致 |
| `matching` 仅导出 `PlanLimit`/`PlanMarket`/`PlanCancel` | `matching/planner.go:912,916,920`；仅 3 个导出 `Plan*` | 一致 |
| `CancelOrderArgs.OrderID` 为 `int64`，HTTP `DELETE` 用 `strconv.ParseInt` | `engine/engine.go:73-76` 类型 `int64`；`main.go:269-270` `strconv.ParseInt` | 一致 |
| `server.go` 路由为 `GET /book/:market`、`POST /order`、`DELETE /order/:id`，`runServer` 先 `os.MkdirAll` | `server.go:25-29`、`:31-36`；`serveListener` `:59-88` 先 HTTP 后 Engine 关闭 | 一致 |
| 旧 c9 测试断言 “Close must not wait for SaveSnapshot”；空状态 Save 成功 | `engine/snapshot_stage236c_c9_test.go:293-298` 注释与 closeWorker 断言；`engine/snapshot_test.go:116-127` `TestSnapshotEmptyStateSaveAndLoad` 先调用 `SaveSnapshot` 并期望成功 | 一致 |
| `server_test.go:53` 旧 `w.ReadAll()`；`main_test.go` 旧 `not-a-number` 400 `order not found` | `server_test.go:53` `batches, err := w.ReadAll()`；`main_test.go` `TestHTTPErrorsPreserveFormat` 中 `DELETE /order/not-a-number` → 400 `order not found` | 一致 |
| `ledger.ValidAssetID` 不存在；仅内部 `validAssetID` | `ledger/state.go:396` `func validAssetID(value string) bool`（1..32，字符 `A-Z0-9_.-`）；`wal/codec.go:2465` 包内同名实现；无导出 `ValidAssetID` | 一致 |
| `ledger` 导入 `wal`，`matching` 导入 `ledger`（依赖方向说明） | `ledger/state.go:8`、`ledger/market.go:9` 导入 `wal`；`matching/planner.go:10-11` 导入 `ledger`/`wal`；无反向依赖 | 一致 |
| 已整改低层导出 API 存在（`ValidVisibleASCII`、`DefaultMaxIdempotencyEntries`、`MarketsConfigHash`、`NewGenesisState`、10 类 `*RequestHash`、`SaveSnapshotFile`/`LoadSnapshotFile`/`EncodeSnapshotPayload`/`DecodeSnapshotPayload`/`ErrSnapshotLegacyFormat`/`ErrSnapshotInvalidConfig`、`OpenStrict`/`WithSnapshotValidator`/`AppendExpected`/`NextSequence`/`ReadAllRecords`/`ValidClientOrderID`、`CommandMeta`/`validateBaseCursorInputs` 等） | 已逐项 grep 核实存在且签名与 V2 引用一致（`ledger/idempotency.go:17,33,131-191,216`；`ledger/snapshot.go:39-40,302,672,998,2503,2548,2601`；`wal/open_strict.go:40,73-237`；`wal/wal.go:192,206,323,413`；`wal/codec.go:46`；`matching/planner.go:23-30,118-138`） | 一致 |
| `SnapshotValidator` 签名 `func(snapshotPath string, walLastSequence uint64) error`，`OpenStrict` 返回时锁未释放，`ReadAllRecords` 用 `scanStrictFile` 只读 `ReadAt` | `wal/open_strict.go:23-44` 签名；`:211-237` 返回 `&WAL{file: file, lockFile: file, ...}`（未释放锁，`writeFn`/`syncFn` 取自 file）；`wal/wal.go:323-341` `ReadAllRecords` 持 `w.mu` 调 `scanStrictFile`；`:538+` 使用 `f.ReadAt` | 一致 |
| `OpenStrict` 旧 Snapshot/错误分类/无 WAL 有 Snapshot/新建目录行为 | `wal/open_strict.go:14-20` 错误 sentinel 齐备（含 `ErrLegacyWALFormat`/`ErrLegacySnapshotFormat`/`ErrUnsupported*`/`ErrUnexpectedDataDirEntry`/`ErrSnapshotValidationRequired`）；`:117-130` 无 WAL 有 Snapshot 返回 `ErrUnexpectedDataDirEntry`；新建目录/文件仅在无既有条目时 `O_CREATE|O_EXCL` | 一致 |
| `Apply` 管理规则（FundsMode、SIMULATED_CREDIT 双事件/系统清算账户/两账户版本、AccountStatusChanged 返回既有 sequence、AccountVersionChanges 严格升序） | `ledger/apply.go:174-176` `FundsModeEnabled` 前置；`:180-200` credit 账户需 `USER+ACTIVE`、资产 `ACTIVE`、`Amount>0`；`ledger/journal.go:264-316` `validateSimulatedCreditJournal` 要求 2 posting：SYSTEM `EXTERNAL_CLEARING` Debit + USER `USER_AVAILABLE` Credit（同 credit AccountID/金额）；`:270-277` affected 账户集合；`:360-391` AccountStatusChanged 返回 `{id: account.Sequence}`；`:520-557` `applyAccountVersionChanges` 精确集合/升序/Expected=seq/New=seq+1；`ledger/batch_validation.go:18` `CreatedAt<0` 拒绝、`:423` `finishApply` 写 Cursors/Index | 一致 |
| `LoadSnapshotFile` 先 `os.ReadFile` 再检查大小；`DecodeSnapshotPayload` 校验 Cursors 游标等于 snapshotWalSequence；`EncodeSnapshotPayload` 拒绝 `LastAppliedWALSequence==0` | `ledger/snapshot.go:2601-2614` 先 `os.ReadFile` 后 `len(data) > MaxSnapshotFileSize`；`:1172-1176` 校验 `state.Cursors.LastAppliedWALSequence != seq`；`:311-313` 拒绝 `==0` | 一致（V2 对 `os.Stat` 加固为建议/依赖 DEC-03，见 §6） |
| V2 §2.1 工作区计数/基线 | 本次实测与 V2 口径一致：`--untracked-files=all` 现 46（23 M + 2 D + 21 ??，含 V2）；V2 写入前应为 45（20 ??）；`git status --short` 43 行；`git diff --stat` 与 V2 相同 | 一致 |
| V2 引用的关键行号（`engine/snapshot_stage236c_c9_test.go:294-305`、`wal/wal_test.go:23-29,1162`、`wal/open_strict_test.go:669,701`、`ledger/journal.go:264-316`、`ledger/apply.go:174-176,270-277,360-391,518-557` 等） | 抽查均一致或仅有轻微方法/行号偏移（不影响设计判断） | 基本一致 |

### 3.2 独立核实事实与偏差

1. **V1 未被改写**：V1 mtime 仍为 `2026-12-23 09:59:03`（早于 V1 审查 10:07:17 与 V2 10:16:39），SHA-256 `b58871c2...`，行数 808；抽查 V1 第 241 行仍为原“`ledger.ValidAssetID`（1..32 大写规范字符）”旧表述、第 245 行仍为原含糊多 SYSTEM 账户描述、V1 §3.3 仍缺 `CreatedAt>=0` 修订，说明 V2 未原地改写 V1，而是以新文件 Supersedes。V2 头部/§12 亦声明 V1 原件保持不变。
2. **本轮范围合规**：V1 审查后（10:07:18 之后）仅 `docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md`（10:11:56）与 V2（10:16:39）有文件 mtime 变化；其中 Manifest 修改发生在 V2 创建之前，内容为 §7 “N-D3 启动前置条件（2026-12-23 更新）”，与 Maintainer/team-lead 更新授权/前置条件一致；**仅凭文件系统无法确认修改者身份（author=UNKNOWN）**，但可确认不是 V2 文件自身以外由本次设计导致的生产/测试/V1/其他 docs 修改。本审查仅新增本报告文件。
3. **API 引用准确性**：V2 引用的既有导出/包内符号（除明确标注“新增”的 `ledger.ValidAssetID`、`ledger.ErrSnapshotDirSyncUncertain`、`engine.ErrSnapshotEmptyState`、`engine.EngineConfig`/`OpenEngineWithConfig`/`NewEngineWithConfig`/`MarketBindingFor`、`matching.ErrNoActiveSystemAccount`、7 类管理 `Plan*`、7 类 Engine Command/Args、`engine/saveSnapshotFn`、`wal/wal_test.go:openStrictWALForTest`、ledger snapshot 包内注入 vars）均已在当前源码中核实存在；`ledger.ValidAssetID` 方案为薄封装委托同包 `validAssetID`，与 V1 条件及源码一致。
4. **测试名与迁移可行性**：FZ 目标测试名 25/25 与规格 §7.3 逐项一致；“未执行/未覆盖”状态诚实标注；`append_expected_test.go` 迁移到 `openStrictWALForTest` 后，既有 6 个测试仍可使用 `simpleStrictBatch`（严格 DTO）、`w.writeFn`/`w.syncFn` 与 `closeWAL`，方案可行；`wal/wal_test.go` 的 35 处 `openWAL` 与旧辅助函数在 `DEC-02` 移除/隔离下已有迁移/退役说明。
5. **未发现新的规格冲突**：V2 §4～§8 与规格 §4～§6、§11 ADR-022 的字段/枚举/游标/提交顺序/Snapshot/Recovery/旧路径拒绝规则逐项对齐；对 `ledger/market.go` 的最小修改与规格 §8 允许范围相容；新增文件（`matching/management_planner.go`、`engine/management.go`、`engine/recovery.go` 及测试）均明确标注需 `DEC-08` 批准；`wal/schema.go` 列为不改。未发现回退 `MAJOR-01`～`MAJOR-07`/`MINOR-03` 的表述。

---

## 4. 逐项符合性核对

### 4.1 N-D2 审查条件关闭表

| 编号 | 严重度 | 独立评估 | V2 关闭位置与证据 | 关闭判定 |
|---|---|---|---|---|
| `INT-DR-MAJOR-01` | MAJOR | `ledger/market.go` 新增导出 `ValidAssetID(value string) bool` 薄封装委托同包 `validAssetID`（`ledger/state.go:396`），不复制规则；`matching/management_planner.go` 调用；`ledger/market.go` 列入 §3.5A 白名单与 §8.1、`ledger/market_test.go` 测试；`ledger` 已导入 `wal`/`matching` 已导入 `ledger`，无依赖方向冲突；不改 `ledger/state.go` | V2 §0.2、§3.5A（第 240 行）、§4.1（第 295-301 行）、§4.2（第 315-316 行）、§4.4（第 350 行）、§8.1（第 731 行）、§9.3（第 813/809 行）、§10.1（第 855/881 行） | **已关闭（设计层；待 DEC-08/实施授权）** |
| `INT-DR-MAJOR-02` | MAJOR | `wal/append_expected_test.go` 已入 §3.5B 测试白名单与 §9.4 迁移；§7.5.5 给出 `openStrictWALForTest(t, path)`（`OpenStrict`）替换 9 处 `openWAL`、保留 6 个既有测试覆盖；旧 `openWAL` 依赖处理随 `DEC-02` 迁移/退役；FZ-10 目标测试落位明确且与白名单一致 | V2 §0.2、§3.5B（第 251 行）、§7.5.5（第 697-712 行）、§9.2 FZ-10（第 789 行）、§9.4（第 822 行）；独立核实 9 处 `openWAL`、6 个测试、`wal/wal_test.go:23-29` 定义、`w.writeFn`/`w.syncFn` 字段 | **已关闭（设计层；待 DEC-02/08 批准）** |
| `INT-DR-MINOR-01` | MINOR | `DEC-01` 推荐开通流程显式包含 `CREATE_ACCOUNT(SystemAccountID, SYSTEM)`（测试/运维约定 AccountID=1，协议不强制），顺序 `SYSTEM→USER→ASSET→PREPARE→ACTIVATE→SIMULATED_CREDIT→下单`；测试 bootstrap helper 约定先建 SYSTEM；运维/测试保留至少一个 ACTIVE SYSTEM，全部冻结则确定性拒绝；不新增自动 bootstrap | V2 §0.2、§3.3 `DEC-01`（第 194 行）、§4.2（第 327 行）、§9.3（第 809/827 行）、§9.4（第 827 行）、§11.1（第 924 行） | **已关闭（设计层；DEC-01 待用户批准）** |
| `INT-DR-MINOR-02` | MINOR | `CancelOrderArgs.OrderID` 统一推荐 `uint64`（`DEC-11`），Engine 校验 `>=1`，HTTP `DELETE` 用 `strconv.ParseUint(param,10,64)` 严格解析拒绝 0/负号/正号/小数/指数/溢出/非数字；同 Key/Hash 重放原 200、不同 Key 重复撤单 400；保留 `int64` 分支定义为显式拒绝 `<=0`/`<=MaxInt64` 并映射编码；§8.1/§9.3/§9.4 迁移与测试 | V2 §0.2、§3.3 `DEC-11`（第 204 行）、§5.2（第 387/398 行）、§6.2（第 530-531 行）、§6.3（第 548 行）、§8.1（第 738 行）、§9.3（第 810/815 行） | **已关闭（设计层；DEC-11 待用户批准）** |
| `INT-DR-MINOR-03` | MINOR | 7 类管理 Planner 公共前置显式 `CreatedAt >= 0`（`CreatedAt==0` 合法，负值确定性错误、不生成 Batch/不调用 Apply）；`CreatedAt` 仅等值写入不参与算术；`matching/management_planner_test.go` 覆盖 `-1` 与 `0` 边界；与 `ledger/apply.go:344,407`、`ledger/batch_validation.go:18` 一致 | V2 §0.2、§4.1（第 294 行）、§4.2 表（第 313-319 行）、§4.4（第 349 行）、§9.3（第 809 行）、§10.1（第 855 行） | **已关闭（设计层；错误 sentinel 精度见 MINOR-INT2-01）** |
| `INT-DR-MINOR-04` | MINOR | 多 SYSTEM 账户规则固定并正式编号 `DEC-10`（替代 `DEC-UNKNOWN`）：筛选 `SYSTEM+ACTIVE` 全部账户，不存在返回 `matching.ErrNoActiveSystemAccount`，多个取 `AccountID` 最小者（明确不得依赖 map 迭代顺序/提前 return），错误信息记录筛选条件；冻结全部 SYSTEM 则确定性拒绝；固定清算 ID 需求须 Genesis/Engine 扩展与另行授权；测试覆盖无/仅 USER/仅 FROZEN/单/多/最小冻结取次小且多 SYSTEM 重复 ≥100 次 | V2 §0.2、§3.3 `DEC-10`（第 203 行）、§4.2（第 319/323/327 行）、§4.4（第 349 行）、§9.3（第 809 行）、§11.1（第 923 行）；独立核实 `applySimulatedCreditBatch` 目标账户须 `USER+ACTIVE`、`validateSimulatedCreditJournal` 要求 Debit SYSTEM `EXTERNAL_CLEARING` | **已关闭（设计层；DEC-10 待用户批准）** |
| `INT-DR-MINOR-05` | MINOR | 新增 §9.3 关键不变量测试行（`TestStage36PlacementSeqInvariant`、`TestStage36SettlementTradeOrderbookCrossInvariant`、`TestStage36SnapshotReplayRecomputeConsistency`）并映射到 §10.1 `BLOCKER-01` 验收；明确 `LastPlacementSeq` 仅随 `OrderOpened` 递增/静态 `max(placementSeq)`、SettlementGroup/Trade/TradeSettlement/OrderBook 交叉一致、Snapshot+Incremental 与 Full Replay 重算深相等、篡改拒绝；落位文件均在 §3.5B 白名单（`ledger/order_test.go`、`ledger/settlement_test.go`、`ledger/orderbook_test.go`、`engine/recovery_test.go` 等） | V2 §0.2、§3.5B（第 257-258/266 行）、§9.3（第 812 行）、§10.1（第 857 行）、§10.3（第 902 行） | **已关闭（设计层）** |
| `INT-DR-MINOR-06` | MINOR | Engine 侧明确实例字段 `saveSnapshotFn func(path string, state *ledger.StateStore) error`，构造函数默认 `ledger.SaveSnapshotFile`，nil 返回 `ErrInternalState` 不静默回退；测试替换实例字段阻塞/失败，`defer` 恢复、不并行；ledger 内部文件阶段注入点（`snapshotCreateTemp`/`snapshotWrite`/`snapshotSyncFile`/`snapshotCloseFile`/`snapshotRename`/`snapshotSyncDir`/`snapshotRemove`）由 `ledger/snapshot_test.go` 使用；两包职责分离 | V2 §0.2、§3.5A（第 229/234/241 行）、§7.3（第 629/631-638 行）、§7.4（第 651/666 行）、§9.1（第 771-772 行）、§9.3（第 813 行）、§10.1（第 871 行）；独立核实 `ledger.SaveSnapshotFile(path string, state *StateStore) error`（`ledger/snapshot.go:2548`）签名匹配 | **已关闭（设计层）** |
| `INT-DR-MINOR-07` | MINOR | 启动无副作用按阶段固定：A 配置校验失败（任何文件操作前、无目录/文件副作用、不监听）；B 既有目录非法/旧格式/未知条目/损坏/Snapshot 校验失败（`OpenStrict` 拒绝，原目录条目与 SHA-256 不变）；C 全新目录合法配置且 `OpenStrict` 创建 WAL 后 `net.Listen` 失败（`CloseWithError` 关 Engine/WAL/释锁，不要求删除已创建 WAL/目录，除非另行规格澄清/授权）；测试拆为 `TestStage36ServerStartupNoSideEffects` 与 `TestStage36ServerStartupListenFailureKeepsCreatedWAL`；§9.4 删除 V1 问句，固定 strict helper（`OpenStrict` + `WithSnapshotValidator` + `LoadSnapshotFile` → `ReadAllRecords` → `Close`） | V2 §2.5（第 167 行）、§3.3 `DEC-04`、§6.4（第 555-568 行）、§9.3（第 815 行）、§9.4（第 828 行）、§10.3（第 904 行）；独立核实 `server.go:31-36` 先 `MkdirAll`、`server_test.go:53` 旧 `ReadAll` | **已关闭（设计层）** |
| `INT-DR-MINOR-08` | MINOR | `GetBook` 查询独立只读语义：不写 WAL/不分配 ID/不消耗游标/不进入 Index/不修改状态；fail-stop（未关闭）仍返回最后 published 快照，不返回 fail-stop 错误；closing/closed 入队返回 `ErrEngineClosed`（HTTP 503），已入队查询按 drain 语义完成；明确 `DEC-06` 仅约束 `SaveSnapshot`、不控制查询；§9.3 新增 `TestStage36GetBook*` 测试并删误引 | V2 §0.2、§5.2（第 427-431 行）、§5.3（第 437/460 行）、§5.4（第 470 行）、§5.6（第 492 行）、§6.2（第 537-538 行）、§9.3（第 814 行）、§10.3（第 905 行）；全文 `DEC-06` 出现处均为 `SaveSnapshot`/说明误引修正，无查询绑定 | **已关闭（设计层）** |
| `INT-DR-INFO-01` | INFO | 明确 `git status --short` 43 行（目录折叠）与 `--untracked-files=all` 展开口径（V2 写入前 45 = 23 M + 2 D + 20 ??；写入后 46 = 21 ??），并声明数字为实际命令输出；本次独立实测一致（当前 46 项） | V2 §2.1（第 96-118 行）、§11.2（第 943 行） | **已关闭** |
| `INT-DR-INFO-02` | INFO | §7.1 集中说明 `OpenStrict` 返回时同一 `*wal.WAL` 仍持排他锁、`ReadAllRecords()` 持 `w.mu` 只读 `ReadAt` 全量双扫描、双扫描成本可接受、失败 `w.Close()` 不截断/不重开/不 fallback/不修改 `SnapshotValidator` 签名；测试可验证关闭前同路径 `OpenStrict` 返回 `ErrLocked` | V2 §2.5（第 161 行）、§7.1（第 574-604 行）、§9.3（第 811 行）、§10.3（第 907 行）；独立核实 `wal/open_strict.go:23-44,211-237`、`wal/wal.go:323-341,538+`（`ReadAt`） | **已关闭** |

### 4.2 与权威规格 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` §4～§8、ADR-022 对照

| 规格要求 | V2 对应设计 | 独立评估 |
|---|---|---|
| §4.1 Cursors/Next*ID/PlacementSeq/溢出/启动与提交前等式/静态不变量 | §4.1、§4.2 表、§5.3 步骤 4/6、§7.1/§7.2、§9.3 关键不变量行、§10.1 | 符合；`LastPlacementSeq`/`PlacementSeq`/静态 Cursor 不变量已显式映射验收 |
| §4.2 IdempotencyIndex、永久保留、容量、RequestHash 编码与向量、Lookup 位置、OriginalResponseSummary | §4.1（RequestHash 不含 `CreatedAt`、`ValidVisibleASCII`）、§4.2/§4.4、§5.3、§5.4、§8.3、§9.2 FZ-02～05 | 符合；`ExpiresAt=nil`/`RetentionPolicy=permanent`、容量拒绝不 fail-stop、已有 Key 重放均有设计；独立核实 `ledger.ValidVisibleASCII` 与 10 类 `*RequestHash` 存在 |
| §5.1 状态、命令规划、CommandMeta、10 类 CommandType、Reply 扩展、MarketBinding、Genesis 不变量、移除 3.4 兼容 | §4、§5.1、§5.2、§5.5、§8.1、§8.3 | 符合；`CommandMeta` 由 Engine 构造校验、7 类管理 Planner 调用 `ledger.ValidAssetID` 单一来源；`createdAt>=0` 补齐 |
| §5.2 提交协议、单写者串行化、Apply 先于 WAL、Candidate 不可变、fail-stop、AddMarket 移除 | §5.3 步骤 1-11、§5.4、§7.6 | 符合；Lookup 在单写者循环内、Index 随 Candidate 原子发布、发布后只读、AppendExpected 后核对 seq 再发布 |
| §5.3 HTTP/Server 适配、UseNumber、实例 binding、400 前置、无 HTTP 幂等预检、关闭顺序 | §6.1～§6.4 | 基本符合（最终状态码/优先级由 `DEC-04` 待用户确认）；`ParseUint`/`X-Account-ID`/`clientOrderId`/元数据冲突 400 已设计；启动副作用分阶段明确 |
| §6.1 CXS3 Snapshot 内容/DTO/校验/旧 CXSN 拒绝/空状态拒绝 | §7.1～§7.3、§8.1、§9.3 | 符合；复用 ledger 严格 API，未改 DTO/校验语义；`SavedSnapshot` 空状态拒绝（`ErrSnapshotEmptyState` 新增 sentinel，已列 §8.1/§7.4） |
| §6.2 原子保存、临时清理、目录 fsync UNKNOWN、`lifecycleMu`/`closing` 状态机、旧 c9 断言重写 | §7.3、§7.4、§9.3/§9.4 | 符合；目录 fsync sentinel 按 `DEC-03` 待批（授权范围细节见 MINOR-INT2-02）；旧 c9 “Close must not wait” 明确替换且不保留 |
| §6.3 `OpenStrict` 唯一入口、目录预检、同 fd 锁、严格扫描、Snapshot 持锁校验、恢复步骤 | §7.1、§7.2、§7.5 | 符合；`SnapshotValidator` 最小签名不变 + 同实例持锁 `ReadAllRecords` 记录 S 边界校验；旧路径迁移白名单完整 |
| §6.4 ADR-022 旧数据不迁移/不删除/不覆盖、字节不变 | §1.2、§7.1、§7.5、§10.1 | 符合；旧 `CXSN`/旧 `CXWL`/未知条目/残尾严格拒绝且原目录/字节不变；不创建 `.lock` |
| §7.1～§7.3 基线、专项、FZ 矩阵与证据 | §9.1～§9.5、§10 | 符合；FZ 目标名 25/25 匹配，`NOT COVERED`/`UNKNOWN` 诚实标注；证据命令/逐项记录要求明确；未以整体测试替代逐项 |
| §8 文件清单与授权边界 | §3.5、§8.1、§10.2 | 基本符合；`ledger/market.go` 最小修改与规格 §8 允许项相容；新源文件/测试文件明确需 `DEC-08`；`wal/append_expected_test.go` 已入白名单；`wal/schema.go` 明确不改；条件修改的 DEC 归属见 MINOR-INT2-02 |
| §11 ADR-022 同步 | §1.2、§7.5、§11.2、§11.3 | 符合；旧数据仅识别拒绝、全新目录初始化、失败字节不变 |

### 4.3 与已审查整改成果（`MAJOR-01`～`MAJOR-07`、`MINOR-03`）一致性

- **未发现回退**：V2 §2.3、§8.3 明确保留 `OpenStrict` 同 fd 锁/错误分类/失败清理/`SnapshotValidator` 持锁、`wal.ValidClientOrderID`、Snapshot 配置 fail-closed、`matching.CommandMeta` 零/错配 Hash 拒绝与 Cursors 只读校验、`NewGenesisState` 显式配置、`AddMarket` 移除、旧 Reservation 载体拒绝、严格扫描无截断分支与 Snapshot 键顺序裁定。
- **实现基线复核**：`ledger/market.go` 无 `AddMarket`；`ledger/idempotency.go:216` 为 `NewGenesisState(markets []MarketBinding, maxIdempotencyEntries uint64)`；`ledger/snapshot.go:40` `ErrSnapshotInvalidConfig`；`matching/planner.go:14-118` 有 `CommandMeta`/sentinel/`validateBaseCursorInputs`；`ledger/order.go:13-15` `ErrLegacyReservationCarrier`（V1 已核实，本次 grep/局部抽核一致）；`wal/open_strict.go` 严格状态机完整。
- **延伸边界**：`ledger.ValidAssetID` 为新增只读薄封装，不改既有校验行为、不改 `ledger/state.go`；`wal/codec.go:2465` 的既有包内 `validAssetID` 保留不变（包依赖方向不允许 `wal` 导入 `ledger`），V2 未新增第三份规则副本；与整改基线一致。
- **旧 `SnapshotValidator` 边界**：V2 不扩展签名，保持 M-D5 API；在 `OpenStrict` 返回后同实例持锁 `ReadAllRecords()` 补齐记录 S 边界；独立核实锁在返回路径继续由 `*wal.WAL` 持有且 `ReadAllRecords` 使用 `ReadAt` 不改变文件偏移/不释放锁；方案与 M-D5 不冲突且满足规格 §6.3；失败路径 `w.Close()`（`wal/wal.go:382-408`）释放锁/fd 且不写入/不截断。

### 4.4 测试/FZ 设计与可验证性

- **FZ 目标名**：V2 §9.2 表 25 个目标测试名与规格 §7.3 精确一致（独立脚本比对，无缺失/多余）；目标状态全部保持 `NOT COVERED`，并声明未执行 FZ/race/SIGKILL/故障注入/固定种子/真实断电（§2.1 未执行清单、§9.5 记录要求、§11.2）。
- **FZ-10 落位**：V2 §3.5B 白名单已含 `wal/append_expected_test.go`；§9.2/§9.4 明确 `TestStage36FZ10AppendExpectedConcurrentSingleWinner` 写入该文件，Engine 侧 `TestStage36FZ10FailedAppendNoPublish`/`TestStage36FZ10PublishSameCandidate` 写入 `engine/execution_test.go`，重启 Replay 在 `engine/recovery_test.go`；与 §7.5.5 迁移方案一致。
- **专项测试**：§9.3 覆盖提交协议/幂等并发/管理 Planner/`CreatedAt`/`ValidAssetID`/系统账户选择/OrderID 边界/Recovery 各失败路径/关键不变量/Snapshot 生命周期/故障注入/GetBook/HTTP/Server 启动关闭/SIGKILL/固定种子 Reference/确定性并发矩阵；Engine 侧注入与 ledger 包内注入职责分离；故障注入级别分层明确（函数变量/接口/真实 syscall/子进程/真实断电 `UNKNOWN`）。
- **诚实性与可验证性**：§9.5 要求记录时间/环境/输出摘要/退出码/Commit 或 `DEC-09` 工作区指纹/故障边界；禁止以整体 `go test ./...` 替代逐项 FZ；禁止把真实断电标 PASS。设计层可验证性充分，未发现伪造“已通过”表述。

### 4.5 范围合规、白名单完整性与旧路径迁移

- **V1 未被改写**：见 §3.2 第 1 条；V1 原件 hash/mtime/内容均保持 V1 状态。
- **本轮新增文件**：V2 文件为 10:16:39 新增；V1 审查后（10:07:18 后）无生产/测试代码、V1 或既有规格/状态/范围外文件改动。V1 审查后仅见 Manifest（10:11:56，早于 V2，§7 N-D3 前置条件更新；修改者不可仅凭文件系统确认）与 V2；`MAJOR-08` 范围外文件（`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 删除状态、既有 docs 等）在当日无新增 mtime 变更且未出现在 `git diff` 增量之外（`git diff --stat` 与 V1 基线相同）。
- **生产白名单（§3.5A）**：新增源文件 `matching/management_planner.go`、`engine/management.go`、`engine/recovery.go` 明确标注需 `DEC-08`；修改 `engine/engine.go`/`execution.go`/`persistence.go`/`snapshot.go`、`main.go`、`server.go`、`wal/wal.go`/`codec.go`/`open_strict.go`（有限）、`ledger/market.go`（关闭 MAJOR-01）、`ledger/snapshot.go`（`DEC-03` 条件）、`ledger/idempotency.go`/`state.go`（条件、需批准）；`ledger/apply.go`/`order.go`/`batch_validation.go`/`cursor.go`/`journal.go`/`reservation.go`/`settlement.go`/`orderbook.go` 原则上不改；`wal/schema.go` 不改。详见 §6 MINOR-INT2-02 关于条件修改的 DEC 归属问题。
- **测试白名单（§3.5B）**：`ledger/market_test.go` 新增导出 `ValidAssetID` 测试；`wal/append_expected_test.go` 已纳入（MAJOR-02 关闭）；`wal/wal_test.go`/`wal/open_strict_test.go`/`wal/codec_test.go` 按 `DEC-02` 迁移/退役；ledger 各测试（含 `settlement_test.go`/`orderbook_test.go`）；`matching/planner_test.go` 保持+适配、`matching/management_planner_test.go` 新增；engine 测试（`engine_test.go`/`execution_test.go`/`persistence_test.go`/`snapshot_test.go` 重写，`management_test.go`/`recovery_test.go` 新增，`snapshot_stage236c_c9_test.go` 等旧测试重写/退役/合并，crash helper 重写）；`main_test.go`/`server_test.go`/`main_stage2_3_2_test.go`；`domain/*_test.go` 不改。独立核实当前所有 `engine/*_test.go` 与根测试文件均被覆盖；`wal/schema_test.go` 未列入因 `wal/schema.go` 不改（不需修改；若实施需改须扩围）。
- **旧路径移除/隔离与迁移可行性**：`DEC-02` 推荐移除生产导出 `wal.Open`/`Append(domain.EventBatch)`/`ReadAll`/`ReadFrom`/`Scan`/`TailTruncatedBytes`/旧 codec/旧 `scanFile` 截断路径，与源码符号核对一致（`wal/wal.go:77,159,309,343,364,428`）；旧格式识别测试改为纯字节 fixture；`wal/append_expected_test.go` 迁到 `OpenStrict` helper；Engine WAL handle 限制为 strict 方法集合；旧 `domain` 包保留但禁止非 domain 生产代码引用 `StateStore`/`EventBatch`/`NewStateStore`（FZ-01 静态检查）。迁移策略可行，符合规格 §6.3/§6.4 与 ADR-022。
- **未发现越界实施**：V2 为设计文档，未修改代码/测试/其他文档，未执行 Git 写操作。

### 4.6 DEC-01～DEC-11 提案与 UNKNOWN

| 待决项 | 独立评估 |
|---|---|
| `DEC-01` | 清晰列出默认 binding（ETH/ETH/USDT、scale 100）、`EngineConfig` 显式配置、开通序列含 `CREATE_ACCOUNT(SYSTEM)`、不自动 bootstrap、可选方案与影响/额外授权；全部标注 `pending user approval`。与规格测试向量使用 `BTCUSDT`/scale 1 的差异属默认配置与测试夹具问题（见 INFO-INT2-01）。 |
| `DEC-02` | 清晰给出“移除（推荐）/隔离”二选一、测试迁移影响（含 `append_expected_test.go`、旧锁互斥测试）、不新增调用方；实现仍需按 `DEC-07` 单独授权。 |
| `DEC-03` | 清晰给出 `ErrSnapshotDirSyncUncertain` 推荐/可选、不破坏旧 Snapshot、启动可加载新或旧（UNKNOWN）；`ledger/snapshot.go` 增强需批准。授权文本未明确涵盖 `os.Stat` 前置大小检查（见 MINOR-INT2-02）。 |
| `DEC-04` | 清晰给出 body/header 冲突 400、旧 417/400/503/500 兼容表与可选方案；最终状态码由用户选择。 |
| `DEC-05` | 清晰给出 `OpenEngine(path)` 兼容包装 + `OpenEngineWithConfig` 显式配置（不 nil/0 回退）与移除选项。 |
| `DEC-06` | 清晰限定仅 `SaveSnapshot`（不适用于 `GetBook`），说明 fail-stop 后保存旧 published 状态可由 WAL Replay 补齐；可选拒绝分支。 |
| `DEC-07` | 清晰给出 P1→P6 分阶段授权（推荐）与一次性授权选项；每阶段独立审查/验收。 |
| `DEC-08` | 清晰列出新增源文件/测试文件与 `ledger/market.go`、`wal/append_expected_test.go` 修改，需用户批准；未批准需并入既有文件。 |
| `DEC-09` | 清晰给出未授权 Commit 时记录 HEAD + `git diff --binary \| sha256sum` 指纹并标 `Commit=UNVERIFIED_DUE_TO_NO_COMMIT`，不伪造；Commit 另需授权。 |
| `DEC-10`（新） | 正式编号替代 `DEC-UNKNOWN`；规则固定（筛选 `SYSTEM+ACTIVE`、无则拒绝 `ErrNoActiveSystemAccount`、多个取最小 `AccountID`、扫描全部账户、错误信息含筛选条件）；固定账户 ID 选项需规格/配置扩展与另行授权。 |
| `DEC-11`（新） | 正式编号；推荐 `uint64` 统一类型、Engine `>=1`、HTTP `ParseUint` 严格拒绝边界；可选保留 `int64` 分支要求显式边界证明；属于公开 API 变更纳入 §8.1。 |
| 未编号 DEC 遗留 | 独立核查 V2 全文仅 `DEC-01`～`DEC-11` 编号，无 `DEC-UNKNOWN` 决策引用（仅修订记录解释已删除）；无遗漏需编号核心决策项。 |
| `UNKNOWN` 清单 | §11.2 保留仓库外调用方、真实断电/硬件缓存丢失、网络/共享文件系统 flock/rename 语义、旧数据分布/运维切换、未执行验证等 `UNKNOWN`；诚实标注，未将 SIGKILL/故障注入冒充断电。 |

### 4.7 可实施性与任务拆分

P0（设计审查与 DEC 决策）→ P1（管理/资金 Planner，含 `ledger/market.go` 的 `ValidAssetID` 与测试）→ P2（Engine 核心迁移与严格恢复）→ P3（Snapshot 生命周期与 Close）→ P4（HTTP/Server 适配）→ P5（旧路径退场与测试收口，含 `wal/append_expected_test.go`）→ P6（FZ 最终验收与证据）的拆分边界清晰、依赖合理、每阶段可独立审查/授权；白名单与旧测试迁移清单覆盖完整；未发现不可实施的设计矛盾。P1 实施前需用户批准 `DEC-08`/`DEC-10`（以及 `DEC-01`/`DEC-11` 等涉及默认配置/OrderID 的决策）；所有阶段实施前需按 `DEC-07` 获得明确授权。

---

## 5. 规格/整改一致性、范围合规与 DEC 状态汇总结论

| 审查维度 | 结论 | 关键证据 |
|---|---|---|
| V1 条件逐项关闭 | **全部关闭（设计层）** | §4.1 表 12 项均有 V2 章节/白名单/测试落位；无未关闭 MAJOR/MINOR |
| 与 V1 有效设计一致性 | **保持**（Supersedes，V1 原件未改） | V1 mtime 09:59:03 / SHA-256 `b58871c2...` / 808 行；V2 头部与 §12 声明；V1 抽查旧缺陷仍在 |
| 与规格 §4～§8/ADR-022 一致性 | **一致** | §4.2 对照表全部符合/基本符合（待 DEC 属决策项非冲突） |
| 与已审查整改成果一致性 | **无回退** | §4.3；`MAJOR-01`～`MAJOR-07`/`MINOR-03` 保留，未新增规则副本 |
| 范围/白名单/禁止列表 | **合规**（条件修改授权细节见 MINOR-INT2-02） | §3.5A/B/C；当日 mtime 与 `git diff --stat` 与 V1 基线一致；无代码/测试/V1 篡改 |
| DEC 提案 | **完整、明确、未冒充批准** | §3.3 全 11 项 `pending user approval`；§0.3/§3.3 note/§11.2 重申；无 `DEC-UNKNOWN` 残留引用 |
| 测试/FZ 与诚实性 | **可验证、诚实标注** | FZ 25/25 名称匹配；`NOT COVERED`/`UNKNOWN` 保留；FZ-10 白名单一致；禁止整体测试替代 |
| 可实施性 | **具备** | P0～P6 拆分、接口/锁/恢复/迁移方案具体；3 个新增源文件与对应测试列 DEC-08 |
| 本报告执行证据 | **完成** | §2.2 实际命令均实际执行并记录 |

---

## 6. 问题清单（V2 审查）

> 严重程度：`BLOCKER` / `MAJOR` / `MINOR` / `INFO`。本次 **0 BLOCKER、0 MAJOR、2 MINOR、2 INFO**；均为非阻塞精确化/可追溯性建议，不影响 N-D1-V2 作为 N-D3 设计基础。

| 编号 | 严重程度 | 问题 | 证据 | 影响 | 建议 |
|---|---|---|---|---|---|
| **INT2-DR-MINOR-01** | MINOR | **管理 Planner 非法输入的错误 sentinel 未唯一固定**：`CreatedAt < 0` 写“包装 `ErrInvalidCommandMeta` 或专用输入错误（沿用订单 Planner 风格）”，非法 `AssetID` 写“`ErrInvalidCommandMeta` 或 `ErrInvalidAssetID` 包装”，§4.4 又说可判定 `ErrInvalidCommandMeta`/…/对应 ledger sentinel；未在 §8.1 列出 `ErrInvalidAssetID` 作为新 sentinel。 | V2 第 294、301、307、348-350 行；规格/既有 `matching/planner.go:15-19` 仅导出 `ErrInvalidCommandMeta`/`ErrRequestHashMismatch`/`ErrCursorMismatch`；`matching/planner.go:213,936` 对 `CreatedAt<0` 的现有拒绝风格为 `ErrInvalidCommandMeta` 相关包装。 | 若 P1 实施与测试对 `CreatedAt<0`/非法 `AssetID` 断言不同 sentinel（`errors.Is`），跨包测试/Reference 期望可能分歧；不构成行为不确定性。 | 在 N-D3/P1 前明确固定：建议 `CreatedAt<0` 与非法 `AssetID` 统一包装 `matching.ErrInvalidCommandMeta`（或若新增 `ErrInvalidAssetID`，明确写入 V2 §8.1/§4.1 的 API 变更清单并说明 `errors.Is` 组合）；在 `matching/management_planner_test.go` 按固定 sentinel 断言。 |
| **INT2-DR-MINOR-02** | MINOR | **部分条件修改的授权文本未完全纳入 DEC**：① `DEC-03` 的“额外授权”仅写批准 `ledger/snapshot.go` 增加 sentinel 与包内注入点，但 §3.5A/§7.3/§8.1 还建议同文件增加 `LoadSnapshotFile` 的 `os.Stat` 前置大小检查（“建议在 DEC-03 授权修改时”）；② §3.5A 将 `ledger/idempotency.go`/`ledger/state.go` 列为“修改（最小，需批准，仅当需要）”，但 §3.3 的 `DEC-01`～`DEC-11` 未给出对应编号/额外授权项。 | V2 第 196 行（DEC-03 推荐/额外授权）、第 241-242 行（§3.5A）、第 627 行（`os.Stat` 预检查建议）、第 732/745 行（§8.1）。 | 用户按 DEC-03 文本批准后，实施者若增加 `os.Stat` 预检查可能面临“是否在授权范围”的歧义；若 P2 需要导出 `LookupIdempotency` 等只读 helper，缺少明确批准记录。 | 在 DEC 决策记录或 N-D3/P0 中明确：`DEC-03` 同意范围是否包含 `os.Stat` 前置检查（建议排除或明确列为可选项）；并声明 `ledger/idempotency.go`/`state.go` 在本设计下无需修改（Engine 直接只读 `current.IdempotencyIndex`，见 V2 第 439 行），若实施需要导出 helper 则单列批准项（如 `DEC-12` 或在实施任务中明确扩围）。 |
| **INT2-DR-INFO-01** | INFO | **`DEC-01` 默认 binding 与规格测试向量口径差异**：`DEC-01` 推荐默认 `Market="ETH", BaseAssetID="ETH", QuoteAssetID="USDT", PriceScale=100, QtyScale=100`；规格 §4.3/§5.4 的固定测试向量使用 `BTCUSDT`/`BASE=BTC`/`QUOTE=USDT`/`PriceScale=1`/`QtyScale=1`。 | V2 第 194 行；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` §4.3、§5.4；现有 `DefaultMarketSpec`（`engine/engine.go:170-174` 仅 ETH 默认，具体 scale 未在本次展开）。 | 若实施测试把两者的配置混用，可能误用默认 scale 断言固定向量；纯口径问题，不构成设计冲突（DEC-01 待用户批准，测试应采用显式 `EngineConfig`）。 | 在 DEC-01 决策记录或测试计划中强调：固定向量测试使用显式 `EngineConfig`（`BTCUSDT`/scale 1），`DEC-01` 默认 binding 仅用于兼容包装/HTTP 默认行为，不覆盖向量配置。 |
| **INT2-DR-INFO-02** | INFO | **范围/mtime 观察与作者归属**：V1 审查后（10:07:18 之后）有 `docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md`（10:11:56）与 V2（10:16:39）mtime 变化；Manifest 修改早于 V2 创建，内容为 §7 N-D3 启动前置条件更新；仅凭工作区文件无法确认该 Manifest 修改的作者/授权人。 | 本次 `find ... -newermt '2026-12-23 10:07:18'` 输出；Manifest 第 113 行“N-D3 启动前置条件（2026-12-23 更新）”；`git diff --stat` 与 V1 基线一致。 | 范围审计的可追溯性备注，不影响 V2 设计结论；无生产/测试/V1 改动。 | 后续证据记录可注明 Manifest 更新由 Maintainer/team-lead 按授权执行（若可确认），并在状态记录中保留 mtime/哈希证据；本报告不将其归因于 V2 设计任务以外的改动。 |

---

## 7. 是否具备进入 N-D3 的条件及必要用户决策

**结论：N-D1-V2 已具备进入 N-D3（实施设计/任务拆分）的**设计层**条件；但 N-D3 及任何 P1～P6 实施仍须先完成用户决策与实施授权。**

进入 N-D3 前/时需完成：

1. **用户对 `DEC-01`～`DEC-11` 作出明确决定并记录**（写入独立决策记录文件；本报告不创建/修改决策记录）：
   - `DEC-01` 默认市场/开通流程（含 SYSTEM 清算账户约定，是否接受 AccountID=1 测试约定）；
   - `DEC-02` 旧路径移除 vs 隔离（影响 `wal/*_test.go` 与 FZ-01 静态检查）；
   - `DEC-03` 目录 fsync 错误语义/`ledger/snapshot.go` 增强（并明确 `os.Stat` 检查是否在批准范围，见 MINOR-INT2-02）；
   - `DEC-04` HTTP 元数据优先级/错误状态兼容表；
   - `DEC-05` `OpenEngine(path)` 默认兼容配置；
   - `DEC-06` fail-stop 后 `SaveSnapshot` 策略（不适用于 `GetBook`）；
   - `DEC-07` 分阶段授权方式（建议按 P1→P6 逐步授权，每阶段独立审查/验收）；
   - `DEC-08` 新增源文件白名单（含 `matching/management_planner.go`、`engine/management.go`、`engine/recovery.go` 及测试、`wal/append_expected_test.go` 迁移、`ledger/market.go` 最小修改）；
   - `DEC-09` 未提交状态 FZ 证据的 Commit 字段记录方式；
   - `DEC-10` 多 SYSTEM 账户选择规则（最小 AccountID；若要求固定清算账户 ID 需规格/配置扩展与另行授权）；
   - `DEC-11` `CancelOrderArgs.OrderID` 类型（推荐 `uint64`）与 HTTP 解析。
2. **澄清非阻塞 MINOR**（可由 N-D3/P0 记录吸收，不必因本报告重新产出 V3）：`INT2-DR-MINOR-01` 固定错误 sentinel；`INT2-DR-MINOR-02` 明确 DEC-03 范围与条件修改的授权项。
3. **实施前授权**：即使本报告为 `PASS`，N-D3 及 P1～P6 的实现/测试修改仍须用户/Maintainer 按 Manifest §7 和 `DEC-07` 另行明确授权；本审查本身不授予实施、Commit、Push、合并、部署或修改规格的授权。建议维持 P0 决策 → P1 管理 Planner → P2 Engine/Recovery → P3 Snapshot 生命周期 → P4 HTTP/Server → P5 旧路径退场/测试收口 → P6 FZ 最终验收的分阶段路线，不建议合并为单一大范围任务。

---

## 8. 独立性声明、限制与最终声明

### 8.1 独立性声明

- 本报告由独立 Reviewer agent（`reviewer-int-v2`）编写；该 agent 未参与 N-D1（V1）或 N-D1-V2（V2）的设计，未参与既有 Stage 3.6 实现/测试编写，未参与整改设计或整改实施，亦未受 Designer/Maintainer/Implementer 结论约束；所有重点结论均以本次实际读取的源码、规格、设计文档、Git 状态与命令输出为依据。
- 本报告仅创建/写入 `docs/stages/stage3/stage3-6/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V2.md`；未修改 V1/V2 设计文档、生产代码、测试代码、权威规格或其他文档；未执行 Git Commit/Push/Reset/Checkout/Stash 或修改索引；未删除/覆盖任何既有文件。

### 8.2 限制与无法确认事项

1. **仓库外调用方**：`wal.Open`/`wal.OpenStrict`、`ledger.NewGenesisState`、`matching.Plan*`、`engine.OpenEngine*`、`domain` 旧类型等是否存在仓库外调用方无法从仓库内容确认（`UNKNOWN`）；仓库内已只读 grep/源码核对。
2. **工作区历史 WIP 归因**：工作区含大量既有未提交 WIP 与整改成果；`git diff --stat` 为累计口径，无法仅凭当前工作区证明每行历史代码的原始作者/时间线。本审查以本次 `find`/mtime 确认 2026-12-23 无生产/测试代码修改，并记录 Manifest 10:11:56 的 mtime 观察；Manifest 修改者归属 `UNKNOWN`（仅可确认早于 V2 创建、内容为 N-D3 前置条件更新）。
3. **未执行的设计目标测试**：本次未执行 FZ-01～FZ-11、SIGKILL 子进程、故障注入、固定种子 Reference、真实 OS/磁盘故障或真实断电测试；这些是 V2 的未来实施/验收目标，当前状态仍为 `NOT COVERED`/`UNKNOWN`。本次执行的 `go test -count=1 ./...` 与 `go test -race -count=1 ./...` 仅证明现有旧在线路径与已整改低层基线测试可运行，不代表 Stage 3.6 目标实现完成。
4. **规格解释边界**：V2 对 `SnapshotValidator` 最小签名、`POST/DELETE` 元数据优先级、旧路径移除/隔离形态、系统清算账户选择、`DEC-03` `os.Stat` 范围、`CancelOrderArgs.OrderID` 类型等依赖用户决策或后续实现澄清；本报告按当前规格与已审查整改成果评估，不擅自替用户作选择。
5. **审查深度边界**：已逐节阅读 V2 全 959 行、V1 审查报告全 246 行，并抽查/核对了 V1 关键行、规格 §4～§8/ADR-022、关键源码/测试与 Manifest/决策记录；未对全仓历史 Stage 3.1～3.5 代码做逐行重审，也未对设计之外的其他潜在模块做独立安全审计。对 `ledger.ValidAssetID` 的“可编译”判断基于同包 `validAssetID` 存在与包依赖核对，未修改代码试编译。

### 8.3 最终声明

1. 本报告是 `PE-S36-INT-DR-002` Rev 1 的**独立设计审查报告**，对 N-D1-V2（`PE-S36-INT-002` Rev 1）给出 **`PASS`**（设计层通过）：V1 审查条件（2 MAJOR + 8 MINOR + 2 INFO）已在设计层全部关闭/合理回应，未发现新的 BLOCKER/MAJOR，设计与规格、已审查整改成果及 ADR-022 一致，范围/白名单/迁移/测试/FZ/DEC 提案清晰可实施；遗留 2 MINOR（非阻塞精确化/授权文本澄清）与 2 INFO。
2. 本报告的结论**不等于**用户验收，**不构成**实施、Commit、Push、合并、部署或修改规格的授权；`DEC-01`～`DEC-11` 仍全部为 `pending user approval`，N-D3 及后续 P1～P6 实施须另行取得用户明确授权并记录决策。
3. `BLOCKER-01`～`BLOCKER-06` 仍为开放状态；FZ-01～FZ-11 仍为 `NOT COVERED`；真实断电/硬件缓存丢失仍为 `UNKNOWN`；`MAJOR-08` 范围外文件保持现状；本报告未对其作完成或验收声明。
4. 本报告未修改任何代码、测试、V1/V2 设计或其他文档；仅新增本文件；未执行任何 Git 写操作。

---

## 附录：关键证据索引

- 被审查设计（N-D1-V2）：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（959 行，`PE-S36-INT-002` Rev 1，SHA-256 `af02a237...`）
- 历史设计与审查：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V1.md`（808 行，未改写，SHA-256 `b58871c2...`）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V1.md`（246 行，条件来源）
- 权威规格：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（§4～§8、§11 ADR-022）、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`
- 整改成果：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_REMEDIATION_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_REMEDIATION_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_REMEDIATION_V1.md`
- 上级审查/Manifest/决策：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §4～§7、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_REMEDIATION_CONTINUE_V1.md`
- 独立核实源码：`engine/engine.go`、`engine/execution.go`、`engine/persistence.go`、`engine/snapshot.go`、`main.go`、`server.go`、`wal/open_strict.go`、`wal/wal.go`、`wal/codec.go`、`wal/schema.go`、`ledger/apply.go`、`ledger/state.go`、`ledger/cursor.go`、`ledger/idempotency.go`、`ledger/journal.go`、`ledger/market.go`、`ledger/batch_validation.go`、`ledger/snapshot.go`、`ledger/order.go`、`matching/planner.go`
- 独立核实测试：`wal/append_expected_test.go`、`wal/wal_test.go`、`wal/open_strict_test.go`、`wal/codec_test.go`、`ledger/snapshot_test.go`、`engine/snapshot_stage236c_c9_test.go`、`engine/snapshot_test.go`、`server_test.go`、`main_test.go` 及相关包测试文件清单
- 本次实际命令与结果见 §2.2；条件关闭与问题证据见 §4～§6。
