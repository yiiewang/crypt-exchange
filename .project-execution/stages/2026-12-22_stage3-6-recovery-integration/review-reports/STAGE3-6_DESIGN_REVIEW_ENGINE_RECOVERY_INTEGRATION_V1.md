# STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V1.md — Stage 3.6 剩余集成设计独立审查报告

> **文档性质：INDEPENDENT DESIGN REVIEW（独立事前设计审查 / N-D2 产物）**
>
> - **Task ID / Revision**：`PE-S36-INT-DR-001` / `Rev 1`（仅对当前输入版本与授权范围有效；输入或范围变化须由 Maintainer 更新任务并重新审查）。
> - **独立审查主体 / 方式**：独立 Reviewer agent（`reviewer-int`）编写。该 agent **未参与** `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V1.md`（N-D1）的设计，**未参与** 既有 Stage 3.6 未提交实现/测试的编写，**未参与** 整改设计/整改实施或此前审查；本次以只读方式独立检查设计、权威规格、整改成果、上级审查/Manifest、源码/测试与 Git 状态，并实际执行只读验证命令；**仅创建本报告文件**。
> - **审查对象**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V1.md`（Design agent 产出，Task ID `PE-S36-INT-001` / `Rev 1`，产物 ID `N-D1`，覆盖 `BLOCKER-01`～`BLOCKER-06`）。
> - **权威与对照输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（§4～§8、§11 ADR-022）、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_REMEDIATION_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_REMEDIATION_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_REMEDIATION_V1.md`；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §4～§7、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_REMEDIATION_CONTINUE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`。
> - **输入 Git 版本**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区（保留原状；含既有 WIP、整改成果、N-D1 文档与既有 `docs/STAGE3_6_*` 文档）。
> - **审查日期**：2026-12-23。
> - **审查范围与限制**：只读检查仓库源码/测试/文档/Git 状态/Diff，并只读执行下文列出的验证命令；**仅创建/写入本报告文件**。未修改任何生产代码、测试代码、N-D1 设计文档或其他文档；未执行任何 Git 写操作（无 Commit/Push/Reset/Checkout/Stash/修改索引）；未删除/覆盖任何既有文件。
> - **重要声明**：**本报告的 `CONDITIONAL PASS` 仅表示 N-D1 在本次审查范围内作为后续实施设计与任务拆分（N-D3）的基础可接受，且须落实本报告所列条件；不等于实施授权、不等于用户验收，不构成 Commit、Push、合并、部署或 Stage 3.6 整体验收授权。** `BLOCKER-01`～`BLOCKER-06` 仍为开放/`NOT COVERED`，真实断电/硬件缓存丢失仍为 `UNKNOWN`。

---

## 1. 审查结论

**主结论：`CONDITIONAL PASS`（附条件通过 / 设计基本可接受但须先落实条件）。**

统计：**0 项 BLOCKER、2 项 MAJOR、8 项 MINOR、2 项 INFO**（详见 §5）。

具体含义：

1. **覆盖完整、方向正确**：N-D1 对 `BLOCKER-01`～`BLOCKER-06` 给出了可追溯到接口、字段、状态机、错误语义、并发、持久化、恢复与测试的设计；覆盖 `matching` 7 类管理/模拟入账/资金模式 Planner、Engine 10 类 CommandType、幂等运行时、提交协议、Candidate 不可变、查询快照、HTTP/main 契约、`OpenStrict` 唯一入口、`CXS3` Snapshot 生命周期与 `Close` 语义、旧路径退场、FZ-01～FZ-11 与最终验证。
2. **与权威规格及已审查整改成果总体一致**：§5.1～§6.3 的关键约束（单写者串行化边界、Lookup→Planner→ApplyBatch Candidate→AppendExpected→序号核对→原子发布同一 Candidate、fail-stop、`lifecycleMu`+`closing` 双重检查/Close 等待、`OpenStrict` 错误分类/无副作用/持锁 Snapshot 校验、`NewGenesisState` 显式配置、`AddMarket` 移除、Snapshot 配置 fail-closed、`CommandMeta`/Cursors、`clientOrderId`、旧 Reservation 载体拒绝、ADR-022 旧数据拒绝）均被保留或显式引用，未发现回退整改决议或引入与规格冲突的架构方向。
3. **条件（进入 N-D3 前须解决/确认）**：
   - 修正 `INT-DR-MAJOR-01`（管理 Planner 引用了不存在的导出 API `ledger.ValidAssetID`，且涉及未被批准的 `ledger/market.go` 改动）与 `INT-DR-MAJOR-02`（`wal/append_expected_test.go` 未列入白名单/迁移清单，但现有测试使用旧 `wal.Open` 且被指定为 FZ-10 落位）；
   - 处理 `INT-DR-MINOR-01`～`INT-DR-MINOR-08`（DEC-01 开通流程缺 SYSTEM 账户、`CancelOrderArgs.OrderID` 类型未决、管理 Planner `CreatedAt>=0` 校验未列、`DEC-UNKNOWN` 编号/多 SYSTEM 账户语义、关键不变量验收追踪、SaveSnapshot 跨包故障注入测试缝隙、启动无副作用测试口径、`GetBook` 误引 `DEC-06`）；
   - 用户对 §3.3 `DEC-01`～`DEC-09` 作出明确决定并记录，尤其 `DEC-01`（默认市场/开通流程）、`DEC-02`（旧路径移除或隔离）、`DEC-03`（目录 fsync 错误语义）、`DEC-04`（HTTP 元数据优先级/错误码）、`DEC-05`（`OpenEngine` 默认配置）、`DEC-08`（新增源文件白名单）与 `DEC-09`（未提交状态 FZ 证据 Commit 字段）。
4. **不能误读**：`CONDITIONAL PASS` 不是实施授权，也不代表当前工作区已实现 Stage 3.6；`BLOCKER-01`～`BLOCKER-06` 仍全部未关闭，FZ-01～FZ-11 仍为 `NOT COVERED`，真实断电/硬件缓存丢失仍为 `UNKNOWN`。N-D1 自身也明确声明不构成实施/Commit/Push/部署授权，本报告认可该声明。

---

## 2. 审查方式、输入与独立执行命令

### 2.1 输入基线（本报告创建前）

| 项目 | 独立核实结果 |
|---|---|
| 分支 / HEAD | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556` |
| `git status --short` | 43 行（`docs/stages/` 目录折叠显示）；使用 `--untracked-files=all` 展开为 44 项：23 `M` + 2 `D`（`orderbook/orderbook.go`、`orderbook/orderbook_test.go`）+ 19 未跟踪（其中含 N-D1 与既有声明文件） |
| `git diff --stat` | `25 files changed, 2451 insertions(+), 2293 deletions(-)`（相对 HEAD 的累计工作区口径，含既有 WIP 与整改成果） |
| N-D1 文件 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V1.md`（808 行，`PE-S36-INT-001` Rev 1） |
| 被审查对象是否本阶段被修改 | N-D1 自身为未跟踪新增文档；本报告创建前未发现生产/测试代码在 2026-12-23 被修改（见 §2.2 mtime 检查） |
| 既有整改基线状态 | M-D5 独立实施审查 `PASS`（0 BLOCKER/0 MAJOR；2 MINOR + 4 INFO）；`MAJOR-01`～`MAJOR-07`、`MINOR-03` 已在工作区实现 |

### 2.2 本次实际执行的只读命令与结果（均在 `/data/workspace/crypt-exchange` 执行）

| 命令 | 实际结果 |
|---|---|
| `git branch --show-current` / `git rev-parse HEAD` | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556` |
| `git status --short` | 43 行（折叠 `docs/stages/`）；`git status --short --untracked-files=all \| wc -l` = `44`；内容见 §2.1 |
| `git diff --stat` | `25 files changed, 2451 insertions(+), 2293 deletions(-)` |
| `git diff --check` | 无输出，exit 0 |
| `go test -count=1 ./...` | exit 0：`ok github.com/cloakscn/crypto-exchange 0.418s`、`domain 0.008s`、`engine 2.104s`、`ledger 0.063s`、`matching 0.012s`、`wal 0.437s` |
| `go vet ./...` | 无输出，exit 0 |
| `go test -race -count=1 ./...` | exit 0：`root 1.449s`、`domain 1.031s`、`engine 4.204s`、`ledger 1.295s`、`matching 1.063s`、`wal 2.902s` |
| `find . -path ./.git -prune -o -type f -newermt '2026-12-23 00:00:00' -printf '%TY-%Tm-%Td %TH:%TM:%TS %p\n' \| sort` | 仅 3 个文件：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_REMEDIATION_CONTINUE_V1.md`（09:52:33）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md`（09:52:33）、N-D1 设计文件（09:59:03）；无生产/测试代码文件在当日被修改 |
| `grep -rn "TestStage36FZ" --include='*.go' .` | 无匹配（FZ-01～FZ-11 目标测试不存在） |
| `grep -rn "AddMarket" --include='*.go' .` | 无匹配（`AddMarket` 已移除） |
| `grep -rn "ValidAsset\|validateAssetID" ledger/ wal/ matching/` | 仅见 `ledger/state_test.go:182 TestValidAssetID`、`wal/codec_test.go:918 TestValidAssetID` 及内部函数 `validAssetID`（`ledger/state.go:396`、`wal/codec.go:2465`）；**不存在导出 `ledger.ValidAssetID`** |
| `git ls-files --error-unmatch wal/append_expected_test.go` | 命中（该文件为 HEAD 已跟踪测试文件）；`wal/append_expected_test.go:22` 等使用 `openWAL`；`wal/wal_test.go:23-25` 的 `openWAL` 调用旧 `Open(path)` |
| `gofmt` / 覆盖率 / 定向 FZ / SIGKILL / 故障注入 / 固定种子 Reference / 真实断电 | **本次未执行，未声称执行**；仅作为设计阶段目标方案审查，不冒充已通过结果 |

**执行命令说明**：本次审查实际执行的命令均为只读检查或只读测试；`go test -race -count=1 ./...` 为补充执行，结果与设计 §2.1 未声称执行 race 的声明不冲突（仅作为本次独立证据）。未对工作区代码/测试/设计做任何改动；未执行 Git 写操作。

---

## 3. 独立核实的现状事实与设计描述对照

### 3.1 设计 §2.2 现状描述与关键行号核对

| 设计陈述 | 独立核实结果 | 判定 |
|---|---|---|
| Engine 仍以 `domain.StateStore` 为在线状态 | `engine/engine.go:136` 为 `state atomic.Pointer[domain.StateStore]`；`StateSnapshot()` 返回 `*domain.StateStore`（`:206-212`） | 一致 |
| Engine 仍调用旧 `wal.Open`、旧 `Append(domain.EventBatch)` | `engine/persistence.go:15-21` 的 `walHandle` 含 `Append(domain.EventBatch)`/`ReadAll`/`ReadFrom`；`:49` 调 `wal.Open(absPath)`；`engine/execution.go:220-247` 先 `wal.Append` 后 `ApplyBatch` | 一致 |
| 旧 Snapshot 为 `"CXSN"`、无 `lifecycleMu`/`closing` | `engine/snapshot.go:22` 定义 `SnapshotMagic = "CXSN"`；`engine/engine.go:145` 为 `snapshotMu` | 一致 |
| 旧 `loadStartupState`/`replayWALFrom` 使用 domain 状态与旧 CXSN | `engine/persistence.go:98-152` 实现；`wal.Open` 在 `:49` | 一致 |
| `matching` 仅导出 `PlanLimit`/`PlanMarket`/`PlanCancel` | `matching/planner.go:912,916,920` 仅此 3 个导出 `Plan*` | 一致 |
| 旧 `wal.Open`、旧 Codec、旧 `scanFile` 截断路径存在 | `wal/wal.go:77` `Open`、`:159` `Append`、`:441` `scanFile(allowTruncate)`；`wal/codec.go:2875` `encodePayload`、`:2968` `decodePayload` | 一致 |
| 已整改低层 API（`Cursors`/`IdempotencyIndex`/`NewGenesisState`/CXS3/`OpenStrict`/`CommandMeta`/`clientOrderId` 等）存在 | `ledger/cursor.go`、`ledger/idempotency.go:33,131-239`、`ledger/snapshot.go:302,998,2503,2548,2601`、`wal/open_strict.go:73-237`、`matching/planner.go:23-30,118-138`、`ledger/order.go:57-62`、`wal/codec.go:44-46` 均已核实存在 | 一致 |
| 旧 `snapshot_stage236c_c9_test.go` 断言“Close must not wait for SaveSnapshot” | `engine/snapshot_stage236c_c9_test.go:294-305` 明确断言 `CloseWithError` 不等 SaveSnapshot；`engine/snapshot_test.go:117` 空状态 Save 成功 | 一致 |
| `server.go` 先 `os.MkdirAll`；路由为 `POST /order`、`DELETE /order/:id`、`GET /book/:market` | `server.go:25-29`、`:31-36`；`main.go` 旧请求结构无 `accountId` | 一致 |
| 19 类事件 payload | `wal/schema.go:48-66` 列出 19 个 `EventType` 常量 | 一致（数量口径成立） |
| 设计引用的 `ledger/snapshot.go`、`ledger/apply.go`、`ledger/journal.go`、`matching/planner.go` 关键行号 | 抽查 `ledger/apply.go:174-176`（FundsMode 前置）、`:270-277`（affected map）、`:360-391`（AccountStatusChanged）、`ledger/journal.go:264-316`（`validateSimulatedCreditJournal`）、`ledger/snapshot.go:2548-2614`（Save/Load）、`wal/open_strict.go:23-44,73-237` 等均与设计引用一致或仅行号轻微偏差 | 基本一致 |

### 3.2 独立发现的事实差异/偏差

1. **不存在的导出 API**：N-D1 §4.2（设计第 241 行）要求 `PlanCreateAsset` 前置校验 `ledger.ValidAssetID`（1..32 大写规范字符）。实际代码只有未导出的 `validAssetID`（`ledger/state.go:396` 与 `wal/codec.go:2465`），没有 `ledger.ValidAssetID`；且 `ledger/market.go` 在 N-D1 §3.5 A 中被列为“原则上不改”。详见 `INT-DR-MAJOR-01`。
2. **白名单遗漏已存在测试文件**：N-D1 §9.2（第 666 行）将 FZ-10 目标测试落位到 `wal/append_expected_test.go`，但 §3.5 B 测试白名单（第 184-207 行）与 §9.4 迁移清单（第 694-702 行）均未列出该文件；该文件为 HEAD 已跟踪文件，且现有测试通过 `openWAL`（`wal/wal_test.go:23-29`）调用旧 `wal.Open`。详见 `INT-DR-MAJOR-02`。
3. **`git status` 数量口径**：设计 §2.1 写“44 项（23 M + 2 D + 19 未跟踪）”；直接 `git status --short` 实际为 43 行，因为 `docs/stages/` 被折叠为一行；使用 `git status --short --untracked-files=all` 才为 44 项。属于口径说明问题，不影响设计主体。
4. **`SnapshotValidator` 方案核实**：M-D5 的 `wal.SnapshotValidator` 签名为 `func(snapshotPath string, walLastSequence uint64) error`（`wal/open_strict.go:29`），N-D1 §2.5/§7.1 选择不修改签名，在 `OpenStrict` 返回后、同一 WAL 实例仍持有排他锁期间调用 `w.ReadAllRecords()` 完成记录 S 边界校验。核实 `OpenStrict` 返回时未释放锁（`wal/open_strict.go:73-237`），`ReadAllRecords` 使用 `scanStrictFile` 的 `ReadAt` 全量扫描（`wal/wal.go:323-341,538-625`），因此该方案在持锁语义上成立，且不破坏 M-D5 的 `SnapshotValidator` 测试；未发现与整改设计的冲突。
5. **`wal.OpenStrict` 旧 Snapshot 识别/无 WAL 有 Snapshot 的错误分类**：`inspectSnapshotFormat` 对 `CXSN` 返回 `ErrLegacySnapshotFormat`、未知/空 magic 返回 `ErrUnsupportedSnapshotFormat`（`wal/open_strict.go:300-324`）；无 WAL 有 Snapshot 返回 `ErrUnexpectedDataDirEntry`（`wal/open_strict.go:117-126`）；与 N-D1 §7.2 表格一致。
6. **Snapshot 配置 fail-closed 实现状态**：`LoadSnapshotFile`/`DecodeSnapshotPayload`/`DecodeSnapshotRecord` 均强制 expected 配置；`DecodeSnapshotPayload` 校验 `state.Cursors.LastAppliedWALSequence == seq`（`ledger/snapshot.go:1170` 附近）且 `EncodeSnapshotPayload` 拒绝 `LastAppliedWALSequence == 0`（`:310-312`）；N-D1 对 `S == snapshotWalSequence >= 1` 的描述与源码一致。
7. **`SavedSnapshot` 空状态语义**：`EncodeSnapshotRecord`/`EncodeSnapshotPayload` 当前对空 Genesis 返回 `ErrSnapshotInvalidState`（`ledger/snapshot.go:302-312`，测试 `ledger/snapshot_test.go:213`），N-D1 §7.3/§7.4 要求 `Engine.SaveSnapshot` 先拒绝 `state.Cursors.LastAppliedWALSequence < 1` 并返回确定性错误，方向一致；N-D1 使用的 `ErrSnapshotEmptyState` 为新错误名，目前不存在，需按设计 §8.1 作为新增 API 记录/实施。

---

## 4. 逐项符合性核对

### 4.1 `BLOCKER` 覆盖情况

| BLOCKER | N-D1 覆盖章节 | 独立评估 | 证据/缺口 |
|---|---|---|---|
| `BLOCKER-01` Engine/HTTP/Recovery 迁移 | §5、§6、§7、§10 | **基本符合（附条件）**：Engine 在线状态切 `*ledger.StateStore`，10 类 CommandType、单写者提交协议、Candidate 不可变、查询快照、HTTP/main 适配、严格启动恢复、旧路径退场均设计到位；与规格 §5.2/§6.3 对齐 | 现状与设计 §2.2 一致（`engine/engine.go:136`、`engine/persistence.go:49` 等）；缺口见 `INT-DR-MAJOR-01/02` |
| `BLOCKER-02` 幂等运行时 | §5.3、§5.4、§9 | **符合（附条件）**：Lookup 位于单写者循环内；同 Key/Hash 重放不写 WAL、不调用 Planner/Apply；不同 Hash 返回冲突；Index 随 Candidate 原子发布；永久保留/`ExpiresAt=null`/`RetentionPolicy=permanent`；容量在步骤 5 与 Apply 双重检查；并发同 Key 用确定性屏障验证仅 1 条 WAL/1 次 Apply | 设计 §5.3 步骤 1-11 与规格 §5.2 步骤 1-10 对齐；`finishApply` 写 Index（`ledger/batch_validation.go:423-466`）；未发现遗漏 |
| `BLOCKER-03` Recovery/旧路径退场 | §7.1～§7.3、§7.5、§8、§10 | **基本符合（附条件）**：`OpenStrict` 唯一入口、目录只读预检/同 fd 锁/同 fd 严格扫描/错误分类/无副作用由 M-D5 基线保持；Snapshot 配置 fail-closed；WAL 全前缀连续、记录 S 边界（CommandSequence/末尾 EventSequence）、S≤尾部、增量首条 S+1、无 Snapshot 走 Genesis+Full Replay、恢复后 Cursors==WAL tail；ADR-022 拒绝旧数据 | 设计 §7.1 的 `SnapshotValidator` 回调 + `ReadAllRecords` 方案与源码锁语义一致；白名单遗漏见 `INT-DR-MAJOR-02`；旧 `wal.Open`/`scanFile` 迁移设计基本完整 |
| `BLOCKER-04` Snapshot 生命周期锁与 Close | §7.4、§7.6、§9 | **符合（附条件）**：`lifecycleMu` + 原子 `closing`；SaveSnapshot 双重 closing 检查、空状态拒绝、published Candidate 捕获、临时文件/fsync/close/rename/目录 fsync/失败清理；Close 先 closing/停入队/drain，再等待进行中 Save，再关 WAL/cleanup；明确重写旧 c9 “Close must not wait” 断言 | 与规格 §6.2 的状态机逐条对应；测试计划 §9.3 覆盖并发/线性化/失败；测试注入缝隙见 `INT-DR-MINOR-06` |
| `BLOCKER-05` FZ-01～FZ-11 与最终验证 | §9、§10 | **基本符合（附条件）**：全部 FZ 目标测试名与规格 §7.3 逐项核对一致；给出落位、断言、故障边界级别、目标状态 `NOT COVERED`；明确 SIGKILL 仅证明进程崩溃、真实断电 `UNKNOWN`；禁止用整体测试替代逐项映射 | FZ-10 落位文件白名单遗漏见 `INT-DR-MAJOR-02`；部分不变量验收追踪见 `INT-DR-MINOR-05`；启动无副作用口径见 `INT-DR-MINOR-07` |
| `BLOCKER-06` 管理/模拟入账/资金模式 Planner + 10 类 Command API | §4、§5.2、§5.5 | **基本符合（附条件）**：7 类 GLOBAL Planner、GLOBAL Batch、`ManagementResult`、`AccountVersionChanges`、`RequestHash`/Cursors 校验、SIMULATED_CREDIT 双事件/系统清算账户/两账户版本变化、Engine 10 类内部 API 全部有设计；表项经源码核对与 `ledger/apply.go`/`ledger/idempotency.go`/`ledger/batch_validation.go` 的 ManagementResult/Apply 规则一致 | `ledger.ValidAssetID` 不存在见 `INT-DR-MAJOR-01`；DEC-01 开通缺 SYSTEM 账户见 `INT-DR-MINOR-01`；`CreatedAt` 校验见 `INT-DR-MINOR-03` |

### 4.2 与权威规格 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` §4～§8 逐项对照

| 规格要求 | N-D1 对应设计 | 评估 |
|---|---|---|
| §4.1 Cursors/Next*ID/PlacementSeq/溢出/启动与提交前等式 | §4.1/§4.2/§5.3 步骤 4、6/§7.1/§7.6 | 基本符合；`PlacementSeq`/`LastPlacementSeq` 的显式验收追踪不足（`INT-DR-MINOR-05`） |
| §4.2 IdempotencyIndex、永久保留、容量、RequestHash、OriginalResponseSummary、Lookup 位置 | §4.1、§4.2、§5.3、§5.4、§8.3 | 符合；`ExpiresAt`/`RetentionPolicy`、容量拒绝不 fail-stop、已有 Key 重放均有设计 |
| §5.1 状态、命令规划、CommandMeta、10 类命令、Reply 扩展、MarketBinding、Genesis 不变量 | §4、§5.1、§5.2、§5.5、§8.1 | 基本符合；`ledger.ValidAssetID`/`CreatedAt` 细节见问题清单 |
| §5.2 提交协议、单写者串行化、Apply 先于 WAL、Candidate 不可变、fail-stop、AddMarket | §5.3、§5.4、§7.6 | 符合；设计明确不发布失败 Candidate、不在 WAL 成功后 Apply、不暴露 Candidate 可写引用 |
| §5.3 HTTP/Server 适配、UseNumber、实例 binding、400 前置、无 HTTP 幂等预检、关闭顺序 | §6.1～§6.4 | 基本符合；`DEC-04` 待用户确认，细节问题 `INT-DR-MINOR-02/07/08` |
| §6.1 CXS3 Snapshot 内容/DTO/校验/旧 CXSN 拒绝/空状态拒绝 | §7.1～§7.3、§8.1 | 符合；复用 `ledger` 严格 API，未改已有 DTO/校验语义（除 `DEC-03` 允许的增强） |
| §6.2 原子保存、临时文件清理、目录 fsync UNKNOWN、`lifecycleMu`/`closing` 状态机、旧测试重写 | §7.3、§7.4、§9.3/§9.4 | 符合；目录 fsync sentinel 按 `DEC-03` 待决定；旧 c9 断言明确替换 |
| §6.3 `OpenStrict` 唯一入口、目录预检、同 fd 锁、严格扫描、无截断、Snapshot 持锁校验、恢复步骤 | §7.1、§7.2、§7.5 | 基本符合；`SnapshotValidator` 最小签名 + 返回后持锁读取 `ReadAllRecords` 的组合在锁语义上成立；旧路径测试迁移白名单缺口见 MAJOR-02 |
| §6.4 ADR-022 旧数据不迁移/不删除/不覆盖、字节不变 | §1.2、§7.1、§7.5、§10.1 | 符合；明确拒绝旧 `CXSN`/旧 `CXWL`/未知目录条目、不创建 `.lock`、失败路径字节/目录不变 |
| §7.1～§7.3 基线、专项、FZ 矩阵与证据 | §9.1～§9.5、§10 | 基本符合；全部 FZ 目标名逐项核对一致，NOT COVERED/UNKNOWN 诚实标注；白名单/测试注入/口径细节见问题清单 |
| §8 文件清单与授权边界 | §3.5、§8.1 | 基本符合；新源文件（`matching/management_planner.go`、`engine/management.go`、`engine/recovery.go`）明确列为需 `DEC-08` 批准；白名单遗漏 `wal/append_expected_test.go`、`ValidAssetID` 影响 `ledger/market.go` |

### 4.3 与已审查整改成果（MAJOR-01～MAJOR-07、MINOR-03）的一致性

- **未发现回退**：N-D1 §2.3/§8.3 明确保留 `OpenStrict` 同 fd 锁/错误分类/失败清理/持锁 SnapshotValidator、`wal.ValidClientOrderID`、Snapshot 配置 fail-closed、`matching.CommandMeta` 零/错配 Hash 拒绝与 Cursors 只读校验、`NewGenesisState` 显式参数、`AddMarket` 移除、旧 Reservation 载体拒绝、严格扫描无截断分支与 Snapshot 键顺序裁定。
- **实现基线核实**：`ledger/market.go` 无 `AddMarket`；`ledger/idempotency.go:216` 为 `NewGenesisState(markets []MarketBinding, maxIdempotencyEntries uint64)`；`ledger/snapshot.go` 有 `ErrSnapshotInvalidConfig`；`matching/planner.go:14-118` 有 `CommandMeta`/三类 sentinel/`validateBaseCursorInputs`；`ledger/order.go:13-15` 有 `ErrLegacyReservationCarrier`；`wal/open_strict.go:73-237` 有严格状态机；与 M-D5 审查记录一致。
- **唯一需明确的延伸**：N-D1 使用 `ledger.ValidAssetID` 作为新管理 Planner 的校验 API，但整改基线仅提供内部 `validAssetID`，且白名单未列入 `ledger/market.go` 修改；见 `INT-DR-MAJOR-01`。
- **旧 `SnapshotValidator` 边界**：N-D1 不扩展签名，保留 M-D5 测试；通过在 `OpenStrict` 返回后持锁调用 `ReadAllRecords` 补齐记录 S 边界。该方案不违反 M-D5，且满足规格 §6.3 的持锁要求，属可接受设计；但需在实施时确保 `ReadAllRecords` 失败路径按启动失败关闭 WAL、不写入/不截断。

### 4.4 测试与 FZ 方案

- **目标测试名**：N-D1 §9.2 表格中的 FZ-01～FZ-11 测试函数名与 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` §7.3 逐项一致（已人工/文本核对）；测试目标状态均保持 `NOT COVERED`，不冒充 PASS。
- **非 FZ 专项**：§9.3 覆盖提交协议、幂等并发、管理 Planner/Engine API、Recovery/严格启动、Snapshot 生命周期/Close、HTTP/Server、SIGKILL 子进程、固定种子 Reference、确定性并发矩阵；断言点与规格 §7.2 对应，基本完整。
- **故障边界诚实性**：§9.1 明确区分函数变量级、接口/fake 边界、真实 syscall/OS、子进程 SIGKILL、真实断电/硬件缓存丢失；未把 SIGKILL 冒充断电；真实断电保持 `UNKNOWN`。符合规格。
- **问题**：FZ-10 落位 `wal/append_expected_test.go` 未在白名单（MAJOR-02）；SaveSnapshot 跨包故障注入测试缝隙（MINOR-06）；启动失败无副作用断言口径（MINOR-07）；部分不变量未显式映射到验收项（MINOR-05）。

### 4.5 范围、白名单与禁止列表

- N-D1 §3.5 明确禁止修改 `CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 删除状态、`README.md`、既有 `docs/STAGE3_6_*`、`docs/ARCHITECTURE_DECISIONS.md`、`docs/STAGE3_EVENT_SCHEMA.md`、`docs/STAGE3_TEST_PLAN.md`、`docs/IMPLEMENTATION_STATUS.md`、`docs/STAGE3_ARCHITECTURE.md`、`docs/STAGE3_APPLY_DESIGN.md`、`domain/*`（除另行授权）等，符合 D4/`MAJOR-08` 保持现状要求。
- 白名单 P1～P6 与新增文件（`matching/management_planner.go`、`engine/management.go`、`engine/recovery.go` 及对应 `_test.go`）明确列为需 `DEC-08` 批准，不将设计推荐视为授权，符合流程。
- **缺口**：`wal/append_expected_test.go` 既未被列入测试白名单，也未列入 §9.4 迁移；见 `INT-DR-MAJOR-02`。此外 `ledger.ValidAssetID` 若需实现将触及未列入批准的 `ledger/market.go`；见 `INT-DR-MAJOR-01`。
- 未发现 N-D1 以“实施建议”名义偷偷扩大修改生产范围；其明确未来实施需另行授权，且不修改已有范围外文件。

### 4.6 待决项 `DEC-01`～`DEC-09` 与 UNKNOWN

| 待决项 | 清晰度/评估 |
|---|---|
| `DEC-01` 默认市场与开通流程 | 清晰列出默认 binding 与需要用户决定；但推荐开通序列未显式包含 `CREATE_ACCOUNT(SYSTEM)`，而 `SIMULATED_CREDIT` 强制需要 `SYSTEM+ACTIVE` 清算账户（见 `INT-DR-MINOR-01`） |
| `DEC-02` 旧路径退场形态 | 清晰给出“移除/隔离”二选一及测试影响；但需补充 `wal/append_expected_test.go` 与 `openWAL` 依赖（MAJOR-02） |
| `DEC-03` Snapshot 目录 fsync 失败语义 | 清晰，建议新增 `ErrSnapshotDirSyncUncertain`/不报成功/启动可见性 UNKNOWN；需注意 `ledger/snapshot.go` 增强的测试注入与授权边界 |
| `DEC-04` HTTP 元数据优先级与错误码 | 清晰，保留旧结构/417/400/503/500 并给出推荐；仍需用户作最终选择 |
| `DEC-05` `OpenEngine(path)` 兼容默认配置 | 清晰；建议显式保留兼容包装并新增 `OpenEngineWithConfig`，不提供 nil/0 回退 |
| `DEC-06` fail-stop 后 `SaveSnapshot` | 清晰；当前设计推荐允许保存最后已发布状态，且本审查认为在 WAL 可能已写但未发布时保存旧 published Candidate 是安全的（启动可由 WAL Replay 补齐） |
| `DEC-07` 分阶段实施授权 | 清晰，P0～P6 阶段可独立审查/授权 |
| `DEC-08` 新增源文件白名单 | 清晰，列为用户决定 |
| `DEC-09` FZ 证据 Commit 字段 | 清晰，未授权 Commit 时建议记录 HEAD + diff 指纹并标 `UNVERIFIED_DUE_TO_NO_COMMIT`，不伪造 |
| 未编号 `DEC-UNKNOWN` | 设计第 253 行把“多 SYSTEM 账户选择”写成 `DEC-UNKNOWN`，未纳入 §3.3/§11.2 编号；需定编号/裁定，并明确多个 SYSTEM 账户时选最小 `AccountID` 还是拒绝（见 `INT-DR-MINOR-04`） |

---

## 5. 问题清单

> 严重程度：`BLOCKER` / `MAJOR` / `MINOR` / `INFO`。本次 **0 BLOCKER、2 MAJOR、8 MINOR、2 INFO**；MAJOR 为可实施性/范围完整性缺陷，未发现架构方向或安全正确性方向的 BLOCKER/MAJOR 级设计冲突。

| 编号 | 严重程度 | 问题 | 证据 | 影响 | 建议 |
|---|---|---|---|---|---|
| **INT-DR-MAJOR-01** | MAJOR | **管理 Planner 引用了不存在的导出 API `ledger.ValidAssetID`，且涉及未批准的文件范围**：N-D1 §4.2 要求 `PlanCreateAsset` 前置校验 `ledger.ValidAssetID`；仓库中只有未导出的 `validAssetID`。N-D1 §3.5 A 将 `ledger/market.go` 列为“原则上不改”，仅为 `ledger/state.go`/`ledger/idempotency.go` 留有有限修改空间，且未列出导出 `ValidAssetID` 的 API 变更。 | N-D1 第 241 行；`ledger/state.go:396` 仅 `func validAssetID(value string) bool`；`grep -rn "ValidAsset\|validateAssetID" ledger/ wal/ matching/` 仅见 `TestValidAssetID` 测试名与内部 `validAssetID`；`ledger/market.go` 无导出函数；N-D1 第 180 行白名单。 | P1 `matching/management_planner.go` 若按设计原文实现将无法编译；若复制校验逻辑则偏离规格“统一校验/单一来源”并增加漂移风险；若修改 `ledger/market.go` 则越出白名单。 | 在 N-D3 前二选一并写入白名单/§8.1：①显式新增并批准导出 `ledger.ValidAssetID`（建议置于 `ledger/market.go` 或 `ledger/state.go`，复用 `validAssetID`，补正反测试）；②明确批准共享 helper 的具体位置与 API，并更新白名单和 §8.1；不得静默复制字符集规则。 |
| **INT-DR-MAJOR-02** | MAJOR | **`wal/append_expected_test.go` 未列入测试白名单/迁移清单，但为已跟踪旧测试且被指定为 FZ-10 落位**：N-D1 §9.2 将 FZ-10 目标测试放在 `wal/append_expected_test.go`，但 §3.5 B 与 §9.4 仅列 `wal/wal_test.go`、`wal/open_strict_test.go`、`wal/codec_test.go`；该文件现有测试调用 `openWAL`，而 `openWAL` 在 `wal/wal_test.go:23-29` 调用旧 `wal.Open`。 | N-D1 第 666 行、第 184-207 行、第 694-702 行；`git ls-files --error-unmatch wal/append_expected_test.go` 命中；`wal/append_expected_test.go:22,39,62,84,102,139,158,175,192` 使用 `openWAL`；`wal/wal_test.go:23-25` `openWAL` → `Open(path)`；`wal/wal.go:77` 旧 `Open`。 | 若按 `DEC-02` 推荐移除旧 `wal.Open` 并在白名单内重写 `wal/wal_test.go` 的 helper，`append_expected_test.go` 仍会受影响/需调整，且 FZ-10 目标测试写入该文件构成白名单外修改；P5 验收无法在严格范围下完成。 | 将 `wal/append_expected_test.go` 明确加入 §3.5 B 白名单与 §9.4 迁移清单；说明旧 `openWAL` helper 在移除 `Open` 后如何改用 `OpenStrict`/旧格式 fixture，保留 `AppendExpected` 既有正向测试并为 FZ-10 目标测试提供落位；若决定保留旧 `Open` 隔离，也要明确该测试的调用边界。 |
| **INT-DR-MINOR-01** | MINOR | **`DEC-01` 推荐开通流程遗漏 SYSTEM 清算账户**：推荐流程为 `CREATE_ACCOUNT`/`CREATE_ASSET`/`PREPARE_FUNDS_MODE`/`ACTIVATE_FUNDS_TRADING`/`SIMULATED_CREDIT`，但 `SIMULATED_CREDIT` 前置要求 `Type=SYSTEM && Status=ACTIVE` 的清算账户（无则该命令必被拒绝），且现有测试夹具均显式创建 SYSTEM 账户。 | N-D1 第 132 行（DEC-01 序列）与第 245 行（SIMULATED_CREDIT 前置）；`ledger/journal.go:264-316` 要求 Debit 为 `SYSTEM EXTERNAL_CLEARING`；`ledger/apply.go:180-200` 校验 posting 账户类型/状态；`ledger/snapshot_test.go:56`、`ledger/order_test.go:153` 创建 SYSTEM 账户。 | 按 DEC-01 推荐流程新建数据目录后，`SIMULATED_CREDIT` 无系统账户可用；HTTP/测试开通流程误解；用户决策文本不足以直接指导实现。 | 在 DEC-01 推荐流程补充创建 `SYSTEM` 账户（并约定测试/运维使用的 System AccountID 或选择规则）；在 `engine` 测试 bootstrap helper 与 `main` 启动文档中明确；同时说明是否禁止禁用/冻结系统账户用于清算。 |
| **INT-DR-MINOR-02** | MINOR | **`CancelOrderArgs.OrderID` 公共类型未决**：设计 §5.2 表格写 `OrderID uint64/int64?`，§5.2/§8.1 又说“推荐改用 uint64 或保留 int64 并显式拒绝 <=0 并检查上界”，未给出确定选择；现有代码 `engine/engine.go:73-76` 为 `int64`，HTTP `DELETE` 以 `strconv.ParseInt` 解析。 | N-D1 第 310、320、446、616 行；`engine/engine.go:73-76`；`main.go:269-300`。 | P2/P4 的 API 迁移与 HTTP 参数边界无法冻结；Go 破坏性 API 变更与测试迁移范围不明确；重复撤单/幂等重放的边界行为可能不一致。 | 在 N-D3 前明确选择（建议统一 `uint64` 并明确 HTTP 严格十进制解析、`0`/溢出/负数拒绝，或在保留 `int64` 时证明 >0 与 <=MaxInt64 的边界），更新 §5.2/§8.1/§9.3 与迁移测试；将此决定登记为 DEC 或在设计修订中关闭。 |
| **INT-DR-MINOR-03** | MINOR | **管理 Planner 输入校验未列出 `CreatedAt >= 0`**：§4.2 各 Planner 前置校验表未要求 `CreatedAt >= 0`，而 `ledger.ApplyBatch` 会拒绝 `AccountCreated`/`AssetCreated` 的负 `CreatedAt`（以及 `validateApplyEnvelope` 的 `CreatedAt < 0`）。现有订单 Planner 有类似时间输入检查。 | N-D1 第 237-245 行；`ledger/apply.go:344`（`AccountCreated`）、`:407`（`AssetCreated`）；`ledger/apply.go:23` `validateApplyEnvelope` `CreatedAt < 0`；`matching/planner.go` 订单输入检查 `CreatedAt < 0`。 | 负时间输入会延迟到 Apply 阶段才被拒绝（或 Planner 生成非法 Batch 后被 Engine fail-stop/拒绝），与设计 §4.4 “所有非法输入必须返回确定性错误且不返回部分 Batch” 及 Planner 只读前置校验目标不完全一致；测试覆盖不明确。 | 在 §4.1/§4.2 前置校验明确 `CreatedAt >= 0`（以及整数溢出/负值边界）；在 `matching/management_planner_test.go` 增加负时间用例，断言不返回 Batch/不改变状态。 |
| **INT-DR-MINOR-04** | MINOR | **`DEC-UNKNOWN` 编号/多 SYSTEM 账户选择规则不清**：§4.2 写“取 AccountID 最小者（若不存在则拒绝；多个时选择规则确定并写入错误信息）”，语义可能被读作“多个时拒绝”或“多个时取最小者并记录”；第 253 行引用 `DEC-UNKNOWN`，但未列入 §3.3/§11.2 的编号 DEC 列表。 | N-D1 第 245、253、790-791 行。 | 系统清算账户选择是 `SIMULATED_CREDIT` 确定性核心；实现者可能采用不同规则导致 Planner/Apply/Reference 不一致；待决项追踪缺失。 | 明确规则：建议固定“筛选 `SYSTEM+ACTIVE`，不存在拒绝，多个取最小 AccountID”并写入 §3.3 新 DEC 编号（或 §11.2 明确项）与 `DEC-UNKNOWN` 说明；补无系统/多系统/冻结系统账户的确定性测试；若用户要求固定清算账户 ID，则在 Genesis 配置扩展并另行授权。 |
| **INT-DR-MINOR-05** | MINOR | **关键不变量在验收/测试映射中显式度不足**：`PlacementSeq`/`LastPlacementSeq`、`SettlementGroup`、`Trade`/`OrderBook` 的不变量在 §10 BLOCKER 验收与 §9.3 非 FZ 测试名中未逐项列出，主要依赖 `ledger.ApplyBatch`/`validateInvariants` 既有实现及 `Snapshot+Incremental == Full Replay` 整体深相等；FZ-09 仅在上文提到 `PlacementSeq` 字段冻结。 | N-D1 §10.1/§10.2、§9.3；`ledger/order.go:174-175`（`LastPlacementSeq` 静态不变量）、`:491-494`（OrderOpened 推进）、`ledger/order.go:632`/`ledger/settlement.go:131`（Settlement/Trade 校验）；设计全文仅在 FZ-09 行出现 `PlacementSeq` 关键词。 | 评审/验收时可能未显式检查这些关键不变量；若集成引入直通/篡改状态，仅靠总体深相等虽能发现不一致，但缺少逐项失败定位与验收证据（规格 §7.3 强调逐项）。 | 在 §9.3/§10.1 增加显式验收断言/测试条目：`LastPlacementSeq` 仅随 `OrderOpened` 递增、静态 `LastPlacementSeq == max(order.placementSeq)`、SettlementGroup ID==TradeID 与 Settlement 全字段闭合、Trade/TradeSettlement 与 Orderbook 交叉一致、Snapshot/Replay 重算一致；可放在 `engine/recovery_test.go`/`ledger/order_test.go`/`ledger/settlement_test.go`（保持已有测试文件边界）。 |
| **INT-DR-MINOR-06** | MINOR | **Snapshot 生命周期测试的跨包故障注入缝隙未具体化**：N-D1 §7.3/§7.4 要求 `Engine.SaveSnapshot` 调用 `ledger.SaveSnapshotFile`，并在包内钩子阻塞/注入失败；但 `ledger` 的注入点是包内私有，`engine` 测试无法直接设置；设计 §3.5 A 只写“`ledger/snapshot.go` 包内可注入失败测试点”与“`engine/snapshot.go` 保留最小测试注入钩子”，未明确 engine 侧如何阻塞 `ledger.SaveSnapshotFile` 或调用哪层钩子。 | N-D1 第 551-563、177、562、688 行；`ledger/snapshot.go:2548-2575`（现有 SaveSnapshotFile 无导出注入点）；`engine/snapshot.go:120-188`（旧 `snapshotHooks` 为 engine 包内字段）；包可见性规则。 | `TestStage36SnapshotFaultInjection` 置于 `ledger/snapshot_test.go` 无法验证 Engine 的 `lifecycleMu`/`closing` 线性化；Engine 包内需要可替换的 `saveSnapshotFile` 函数变量或 wrapper，否则测试设计可能不可执行或只能测假实现。 | 明确 engine 包内注入层：例如 `engine` 包变量/字段 `saveSnapshotFileFn` 默认指向 `ledger.SaveSnapshotFile`，测试在不持其他锁时阻塞/返回错误，`defer` 恢复且不并行；`ledger/snapshot_test.go` 负责 ledger 自身的临时文件/fsync/rename 注入，Engine 测试负责生命周期/锁/闭锁状态。补充到 §7.4/§9.3。 |
| **INT-DR-MINOR-07** | MINOR | **`TestStage36ServerStartupNoSideEffects` 的“启动失败无文件副作用”口径与 `OpenStrict` 新建数据目录语义可能冲突**：`runServer` 移除 `MkdirAll` 后，配置校验失败确无副作用；但若配置合法、`OpenStrict` 已创建新 WAL/目录，随后 `net.Listen` 失败，`CloseWithError` 不会（也不要求）删除新 WAL；设计 §9.3 将“启动失败不监听且无文件副作用”作为统一断言，未区分阶段。另 §9.4 对 `server_test.go` 的读取辅助仍留有“应使用独立只读打开？”问句。 | N-D1 第 689 行、第 700 行；`server.go:31-54`；`wal/open_strict.go:117-174`（新建目录/WAL 清理仅限 OpenStrict 自身失败/ErrLocked 例外）。 | 测试设计可能断言过宽导致“正确实现失败”；或实施者为满足无副作用而错误删除已创建 WAL/引入非规格行为。 | 将断言细分为：①配置校验/非法数据/旧格式拒绝阶段无文件副作用；②全新目录成功 OpenStrict 后监听失败不要求回滚已创建 WAL（或明确新增清理策略并写入白名单/规格澄清）；③明确测试 `OpenStrict` 读取路径。删除 §9.4 问句并固定测试实现方式。 |
| **INT-DR-MINOR-08** | MINOR | **§5.2 `GetBook` 条目误引 `DEC-06`**：查询条写作“fail-stop 后查询按 `DEC-06` 以外的只读语义返回最后发布快照（不修改状态）”，但 `DEC-06` 仅涉及 fail-stop 后 `SaveSnapshot`，不属于查询语义；易被误读为查询也受该 DEC 控制。 | N-D1 第 348、377、389 行；§3.3 `DEC-06` 第 137 行。 | 文档语义混淆，可能导致实施者把查询行为与 `SaveSnapshot` 决策绑定。 | 将查询语义独立表述：fail-stop/closed 下 `GetBook` 只读当前 published 快照、不写 WAL/不改变状态（closed 后是否允许按 §5.6 503 处理需明确），删除对 `DEC-06` 的错误引用。 |
| **INT-DR-INFO-01** | INFO | **工作区计数口径**：设计 §2.1 写 `git status --short` 为 44 项；实际直接运行 `git status --short` 为 43 行（`docs/stages/` 折叠），`--untracked-files=all` 才为 44 项。 | 本次 `git status --short` / `--untracked-files=all | wc -l` 输出；N-D1 第 53 行。 | 仅影响证据可复现性，不影响设计事实。 | 后续证据统一注明 `--untracked-files=all` 或注明折叠口径。 |
| **INT-DR-INFO-02** | INFO | **`SnapshotValidator` 最小边界与 N-D1 方案的衔接**：M-D5 `MINOR-REM-08` 指出回调仅含 `snapshotPath`/`walLastSequence`；N-D1 不扩展签名，选择在 `OpenStrict` 返回后仍持锁读取 `ReadAllRecords` 完成边界检查。独立核实锁在该返回路径继续由 `*wal.WAL` 持有，方案可行；注意该路径将 WAL 全量扫描两次（OpenStrict 一次、`ReadAllRecords` 一次），属于可接受的启动成本。 | N-D1 第 104、487-498 行；`wal/open_strict.go:23-44,211-237`；`wal/wal.go:323-341,538-625`。 | 无功能阻塞；未来若新增其他 Recovery 调用方，应继续遵守“OpenStrict 返回后持锁完成读取”的约束；不得在 `SnapshotValidator` 之外重开 WAL。 | 在 §7.1 实施注记中明确锁生命周期/双扫描成本与失败关闭路径，确保实现不在 `OpenStrict` 后提前关闭或重开 WAL；无需修改现有 M-D5 签名。 |

---

## 6. 是否具备进入 N-D3（实施设计/任务拆分）的条件及必要用户决策

**结论：具备“附条件进入 N-D3”的基础，但不具备按 N-D1 原文直接进入 P1/P2 实施的条件。**

进入 N-D3 前应完成：

1. **设计修订/澄清（可由 Design agent 在获得授权后更新 N-D1 或由 N-D3 文档吸收）**：
   - 解决 `INT-DR-MAJOR-01`（`ledger.ValidAssetID` 或批准等效共享 API，并明确文件白名单/§8.1）；
   - 解决 `INT-DR-MAJOR-02`（把 `wal/append_expected_test.go` 纳入白名单/迁移计划，处理 `openWAL` 与旧 `Open` 依赖）；
   - 处理 8 项 MINOR（尤其 DEC-01 SYSTEM 账户、`CancelOrderArgs.OrderID` 类型、`DEC-UNKNOWN` 编号、关键不变量验收、Snapshot 跨包故障注入、启动无副作用口径）。
2. **用户明确决策并记录**（N-D1 §3.3）：
   - `DEC-01` 默认市场/账户资产开通流程（须含 SYSTEM 清算账户）；
   - `DEC-02` 旧路径移除 vs 隔离（影响 `wal/*_test.go` 与 FZ-01 静态检查）；
   - `DEC-03` 目录 fsync 错误语义/`ledger/snapshot.go` 级增强；
   - `DEC-04` HTTP 元数据优先级/错误状态兼容表；
   - `DEC-05` `OpenEngine(path)` 默认兼容配置；
   - `DEC-06` fail-stop 后 `SaveSnapshot` 策略；
   - `DEC-07` 分阶段授权方式（建议按 P1→P6 逐步授权，每阶段独立审查/验收）；
   - `DEC-08` 新增源文件白名单（`matching/management_planner.go`、`engine/management.go`、`engine/recovery.go` 及测试）；
   - `DEC-09` 未提交状态 FZ 证据的 Commit 字段记录方式；
   - 以及 `INT-DR-MINOR-02/04` 对应的 `OrderID` 类型与系统账户选择规则。
3. **实施前授权**：即使 N-D2 为 `CONDITIONAL PASS`，N-D3 的实现/测试修改仍须用户/Maintainer 按 Manifest §7 和 `DEC-07` 另行明确授权；N-D2 审查本身不授予实施、Commit、Push、合并或部署授权。

在完成上述条件后，N-D1 的阶段拆分（P0 决策 → P1 管理 Planner → P2 Engine 核心与严格恢复 → P3 Snapshot 生命周期 → P4 HTTP/Server → P5 旧路径退场/测试收口 → P6 FZ 最终验收）是可审查、可独立授权、风险可控的实施路线；不建议将 P1～P6 合并为一个无中间审查的大范围任务。

---

## 7. 独立性声明、限制与最终声明

### 7.1 独立性声明

- 本报告由独立 Reviewer agent（`reviewer-int`）编写；该 agent 未参与 N-D1 的设计、未参与既有 Stage 3.6 实现/测试编写、未参与整改设计或整改实施，亦未受 Designer/Maintainer/Implementer 结论约束；所有重点结论均以本次实际读取的源码、规格、设计文档、Git 状态与命令输出为依据。
- 本报告仅创建/写入 `docs/stages/stage3/stage3-6/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V1.md`；未修改 N-D1 设计文档、生产代码、测试代码、权威规格或其他文档；未执行 Git Commit/Push/Reset/Checkout/Stash 或修改索引。

### 7.2 限制与无法确认事项

1. **仓库外调用方**：`wal.Open`/`wal.OpenStrict`、`ledger.NewGenesisState`、`matching.Plan*`、`engine.OpenEngine*`、`domain` 旧类型等是否存在仓库外调用方无法从仓库内容确认（`UNKNOWN`）；仓库内已只读 grep/源码核对。
2. **工作区历史 WIP 归因**：工作区含大量既有未提交 WIP 与整改成果；`git diff --stat` 为累计口径，无法仅凭当前工作区证明每行历史代码的原始作者/时间线。本审查以本次 `find`/mtime 确认 2026-12-23 无生产/测试代码修改，仅作为本次审查范围的补充证据。
3. **未执行的设计目标测试**：本次未执行 FZ-01～FZ-11、SIGKILL 子进程、故障注入、固定种子 Reference、真实 OS/磁盘故障或真实断电测试；这些是 N-D1 的未来实施/验收目标，当前状态仍为 `NOT COVERED`/`UNKNOWN`。本次执行的 `go test -count=1 ./...` 与 `go test -race -count=1 ./...` 仅证明现有旧在线路径与已整改低层基线测试可运行，不代表 Stage 3.6 目标实现完成。
4. **规格解释边界**：N-D1 对 `SnapshotValidator` 最小签名、`POST/DELETE` 元数据优先级、旧路径移除/隔离形态、系统清算账户选择等依赖用户决策或后续实现澄清；本报告按当前规格与已审查整改成果评估，不擅自替用户作选择。
5. **审查深度边界**：已逐节阅读 N-D1 全 808 行，并抽查/核对了其引用的关键源码、测试、规格与整改文档；未对全仓历史 Stage 3.1～3.5 代码做逐行重审，也未对设计之外的其他潜在模块做独立安全审计。

### 7.3 最终声明

1. 本报告是 `PE-S36-INT-DR-001` Rev 1 的**独立设计审查报告**，对 N-D1（`PE-S36-INT-001` Rev 1）给出 **`CONDITIONAL PASS`**：设计与规格、已审查整改成果总体一致，覆盖 `BLOCKER-01`～`BLOCKER-06` 与 FZ-01～FZ-11 方案，无 BLOCKER 级架构/安全缺陷，但有 2 项 MAJOR（可实施性/白名单完整性）及 8 项 MINOR、2 项 INFO 需在进入实施前落实/确认。
2. 本报告的结论**不等于**用户验收，**不构成**实施、Commit、Push、合并、部署或修改规格的授权；N-D3 及后续 P1～P6 实施须另行取得用户明确授权。
3. `BLOCKER-01`～`BLOCKER-06` 仍为开放状态；FZ-01～FZ-11 仍为 `NOT COVERED`；真实断电/硬件缓存丢失仍为 `UNKNOWN`；`MAJOR-08` 范围外文件保持现状；本报告未对其作完成或验收声明。
4. 本报告未修改任何代码、测试、N-D1 或其他文档；仅新增本文件；未执行任何 Git 写操作。

---

## 附录：关键证据索引

- 被审查设计（N-D1）：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V1.md`（808 行，`PE-S36-INT-001` Rev 1）
- 权威规格：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（§4～§8、§11 ADR-022）
- 整改成果：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_REMEDIATION_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_REMEDIATION_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_REMEDIATION_V1.md`
- 上级审查/Manifest/决策：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §4～§7、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_REMEDIATION_CONTINUE_V1.md`
- 独立核实源码：`engine/engine.go`、`engine/execution.go`、`engine/persistence.go`、`engine/snapshot.go`、`main.go`、`server.go`、`wal/open_strict.go`、`wal/wal.go`、`wal/codec.go`、`wal/schema.go`、`ledger/apply.go`、`ledger/state.go`、`ledger/cursor.go`、`ledger/idempotency.go`、`ledger/journal.go`、`ledger/market.go`、`ledger/batch_validation.go`、`ledger/snapshot.go`、`ledger/order.go`、`matching/planner.go`
- 独立核实测试：`wal/append_expected_test.go`、`wal/wal_test.go`、`wal/open_strict_test.go`、`wal/codec_test.go`、`ledger/snapshot_test.go`、`engine/snapshot_stage236c_c9_test.go`、`engine/snapshot_test.go`
- 本次实际命令结果见 §2.2；问题证据与条件见 §3～§6。
