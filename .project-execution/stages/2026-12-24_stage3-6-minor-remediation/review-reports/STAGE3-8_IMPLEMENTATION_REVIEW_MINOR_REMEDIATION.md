# STAGE3-8_IMPLEMENTATION_REVIEW_MINOR_REMEDIATION.md — Stage 3.8（Stage 3.6 最终审查遗留项整改）独立实施审查报告

> **文档性质：INDEPENDENT IMPLEMENTATION REVIEW（独立只读审查）**
>
> - **Task**：Stage 3.8 Stage 3.6 最终审查遗留项整改独立复审（未参与本次整改）。
> - **独立审查主体 / 方式**：独立 Reviewer agent 编写。该 agent **未参与** Stage 3.8 整改实施、测试编写、报告修正及 Stage 3.6 P6 实施/测试/原审查；仅以只读方式检查工作区代码/测试/报告/Git 状态并执行只读验证命令；**仅创建本报告文件**。
> - **审查对象**：工作区未提交改动
>   - `ledger/batch_validation_test.go`、`ledger/idempotency_test.go`、`engine/execution_test.go`
>   - `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_FINAL_FZ_V1.md`（末尾 V2 变更记录）
>   - `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_FINAL_FZ_V1.md`（末尾 V2 变更记录）
>   - `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §14（P6-D1 行）
>   - `.project-execution/stages/2026-12-24_stage3-6-minor-remediation/MANIFEST.md`、`implementation-reports/STAGE3-8_IMPLEMENTATION_REPORT_MINOR_REMEDIATION.md`
> - **被审查的原审查条目**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_FINAL_FZ_V1.md` 的 MINOR-01～05 与 INFO-01（INFO-02/03 为说明性）。
> - **审查日期**：2026-12-24（UTC 2026-12-24T09:12Z 左右；环境时钟）。
> - **范围与限制**：只读检查并只读执行验证命令；未修改任何生产/测试/既有报告/台账文件；未执行任何 Git 写操作（无 Commit/Push/Reset/Checkout/Stash/Clean/修改索引）；唯一写入为本报告文件。

---

## 首屏摘要（面向人）

- **一句话结论**：Stage 3.8 对 Stage 3.6 最终审查遗留的 5 项 MINOR + INFO-01 **全部关闭**，整改断言真实有效、报告计数与现场一致、生产代码零改动；未发现 BLOCKING/MAJOR 问题，发现 3 项 NON-BLOCKING 新问题（测试子用例嵌套重复执行、台账哈希清单遗漏、变更记录行序）。
- **状态**：**PASS**（独立复审通过；不影响 Commit/Push 仍需另行授权；不等同用户验收）。
- **用户需要做什么**：知悉本复审结论与 3 项非阻塞建议；是否修正 NEW-01～03 及是否授权 Commit/Push 由你决定。
- **关键要点**：
  1. MINOR-01 已真实表驱动覆盖 7 类管理 ResultKind 的全部适用字段缺失/值变异，`management_result_extra_branch` 按代码路径确实触达 `ledger/idempotency.go` 的 `unexpected managementResult fields` 分支（`ledger/idempotency.go:431/439/448/456/464/472`），定向运行 7 个管理命令基线均 PASS。
  2. MINOR-02/INFO-01 已修正：现场核对为 25 唯一目标名/27 函数实例、17 个 ledger 顶层目标测试、8 类 ResultKind（9 个命令基线）、26 项结算篡改、7 个 FZ-09 Rejected 子测试；Manifest §14 与两份 P6 报告计数一致且无旧计数残留；角色口径说明清晰。
  3. MINOR-03 已真实断言 `ApplyBatch` 输入 state 指针前后 `EncodeSnapshotPayload` 字节与命令前快照字节一致；MINOR-04 已删除未断言冗余 `ref`/`refMut` 并补充 ClientID/IdempotencyKey/RequestID 元数据敏感性用例与收窄注释；MINOR-05 已新增 `PREPARE_FUNDS_MODE`/`ACTIVATE_FUNDS_TRADING` Scope 拒绝子用例，测试报告 §6 已改为如实表述。
  4. 范围合规：`git diff --name-only -- '*.go' ':!*_test.go'` 为空；无 `*_extra_test.go`；仅 3 个既有测试文件被改；`go test ./... -count=1`、`go vet ./...`、`git diff --check`、`gofmt -l` 均通过；race 子集通过。
- **风险**：NON-BLOCKING 级：新增资金模式 Scope 子测试被误放进订单变异循环内，实际重复执行 5 次（`#00`～`#04`），测试报告“4 组子测试”的结构性表述略不精确；`MANIFEST.md` 哈希表未登记同阶段修改的 `BASELINE.md`/`STAGES.md`；`STAGES.md` 变更记录 V3 行排在 V2 行之前。均不影响测试有效性或结论。

---

## 1. 独立性声明

- 本次审查由未参与 Stage 3.8 整改（也未参与 Stage 3.6 P6 实施/测试与原审查）的独立 Reviewer agent 完成。
- 全部结论基于只读检查仓库文件/Git 状态与独立执行命令的结果；未采信实施报告自述作为证据，未修改任何被审查文件。
- 唯一写入为创建本报告文件；未执行任何 Git 写操作。

---

## 2. 输入版本与 SHA-256

| 项目 | 独立核实结果 |
|---|---|
| 分支 / HEAD | `stage3-design` / `63de20ed698c76c9c4cd42e40ff44c48cfae3648` |
| 审查前工作区 | `git status --short --untracked-files=all`：9 个 `M` + 2 个 `??`（两处 `??` 为 Stage 3.8 MANIFEST 与整改报告） |
| `git diff --binary \| sha256sum`（审查前） | `910610c58214a3412e0fef0df5b3e5cd0b29a26d61f1b7ebd404ba0091882e48` |
| `ledger/batch_validation_test.go` | `b847e86846c67e768c2582b0b0f2a87a93b44e1dd00e3b8dafea60ff694d93ab` |
| `ledger/idempotency_test.go` | `197ff51635470e35746ac5fb5cd84cf1e46d3ab6ab9a5770010031a86dbdf9be` |
| `engine/execution_test.go` | `79e254584aa8d33bf9639d7b16f90d171c7b8b34792a4aa16f95564eb83fe748` |
| `STAGE3-6_IMPLEMENTATION_REPORT_FINAL_FZ_V1.md` | `50151464e94b69261f270770de46c6445dd42b5a5c69b125f06343bbe09c0adb` |
| `STAGE3-6_TEST_REPORT_FINAL_FZ_V1.md` | `cc9460fdd46e719874cf969e7f4a9562635fdf70c4f54674107fedd148584910` |
| `STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` | `59562ca3aba8797f6b0c7c1c27f5200f3293c9acd5eb86c770b837b60cb75284` |
| `CHANGELOG.md` | `da4b81767d2a4333e9bf75ec74293e7a21e6a8ab954863252befd433323d6581` |
| `2026-12-24_stage3-6-minor-remediation/MANIFEST.md` | `8b69025fbb03a9c79ff1b4839bb093907222ad16d4070710a7dcf3fe2f40e409` |
| `STAGE3-8_IMPLEMENTATION_REPORT_MINOR_REMEDIATION.md` | `1c04229beb03f6222155d448da21abe15872a530b53f0fa4ed8e7991fd9279a3` |
| 原审查报告 `STAGE3-6_IMPLEMENTATION_REVIEW_FINAL_FZ_V1.md` | `91ac9b18771dcaedd2443cd8dddb29dff176c09ff9e66f988ffcbcb4f7c4f779` |

> 上述前 7 个文件的 SHA-256 与 Stage 3.8 `MANIFEST.md`「变更文件哈希（整改后）」表完全一致（`MANIFEST.md` 另列 `CHANGELOG.md` 亦一致；未列 `BASELINE.md`/`STAGES.md`，见 NEW-02）。

---

## 3. 实际执行的只读命令与结果（均在 `/data/workspace/crypt-exchange`）

| # | 命令 | 退出码 | 实际结果 |
|---|---|---|---|
| 1 | `git status --short --untracked-files=all` | 0 | 9 `M` + 2 `??`；无已暂存改动 |
| 2 | `git diff --name-only -- '*.go' ':!*_test.go'` | 0 | 无输出（生产代码零改动） |
| 3 | `find . -name '*_extra_test.go' -not -path './.git/*'` | 0 | 无输出 |
| 4 | `git diff --check` | 0 | 无输出 |
| 5 | `gofmt -l ledger engine wal matching domain *.go` | 0 | 无输出 |
| 6 | `go vet ./...` | 0 | 无输出 |
| 7 | `go test ./... -count=1` | 0 | `ok root 1.329s; domain 0.006s; engine 3.536s; ledger 0.232s; matching 0.038s; wal 0.517s` |
| 8 | `go test -race -count=1 ./ledger ./engine -run 'TestStage36FZ0[345]\|TestStage36FZ10PublishSameCandidate'` | 0 | `ok ledger 1.160s; ok engine 1.228s`（复核整改报告所述 race 子集） |
| 9 | `go test -count=1 -v ./ledger/ -run 'TestStage36FZ\|TestStage36PlacementSeqInvariant\|TestStage36SettlementTradeOrderbookCrossInvariant'` | 0 | **17 个顶层测试**全部 PASS（15 个 FZ 目标函数 + 2 个 §9.3 不变量；含全部子测试） |
| 10 | `go test -count=1 -v ./ledger/ -run 'TestStage36FZ04ResultUnionValidation'` | 0 | PASS；9 个命令基线子测试 PASS，管理分支逐字段出现 `missing_*`/`value_mismatch_*` 与 `management_result_extra_branch` |
| 11 | `go test -count=1 -v ./ledger/ -run 'TestStage36FZ05EnvelopeScopeIsolation'` | 0 | PASS；观察到 `funds_mode_global_batch_scope_mutations` 位于 `funded_order_market_batch_scope_mutations` 下并出现 `#00`～`#04` 共 5 次（见 NEW-01） |
| 12 | `go test -count=1 -v ./engine/ -run 'TestStage36FZ10PublishSameCandidate'` | 0 | PASS（0.04s） |
| 13 | 独立 Python 盘点目标测试名与函数实例 | 0 | `unique_targets=25 instances=27`；`missing=[]`；双落位 `TestStage36FZ04ResultSequenceHashMatch`×2、`TestStage36FZ08ZeroValuePreservation`×2；`extra_fz=[]` |
| 14 | `grep` 旧计数残留（26 目标名 / 18 FZ / 9 类 ResultKind / 25 项篡改 / 8 子测试 / 12 个 / 14 个） | 0 | `NO_STALE_COUNTS` |
| 15 | 代码阅读核对：`ledger/settlement_test.go` mutationCases、`ledger/order_test.go` FZ-09 Rejected、`ledger/idempotency.go` 校验分支、`ledger/batch_validation.go` 调用顺序、`engine/engine.go` `StateSnapshot` | 0 | 26 项篡改、7 个 `t.Run` 子测试、`unexpected managementResult fields` 6 处分支及调用顺序均现场确认 |
| 16 | `sha256sum` 整改文件与 SHA 表核对 | 0 | 与 Stage 3.8 `MANIFEST.md` 所列逐项一致 |

**未执行/未声称**：真实断电/硬件缓存/OS 崩溃语义（保持 `UNKNOWN`）；仓库外调用方；Git 写操作；未创建/修改除本报告外的任何文件。

---

## 4. 逐项关闭表（MINOR-01～05 / INFO-01）

| 原条目 | 结论 | 独立核实证据 |
|---|---|---|
| **MINOR-01** 管理结果逐字段表驱动与额外分支触达 | **关闭** | ① `ledger/batch_validation_test.go:295-360` `fz04ManagementMutations` 以合法基线的每个存在字段生成 `missing_<field>` 与 `value_mismatch_<field>`，覆盖 AccountID/AccountType/PreviousStatus/NewStatus/AssetID/Scale/CreditID/JournalID/Amount/ControlVersion/ConfigHash/FundsModeEnabled/FundsTradingEnabled；`:368-512` 在 9 个命令基线上逐项执行并断言 `ErrInvalidIdempotency`、无状态变更。② `management_result_extra_branch`（`:467-471`）基于合法基线克隆（`fz04CloneManagementResult` `:255`）后仅由 `fz04SetExtraManagementField`（`:269-290`）对 6 类管理 ResultKind 注入 1 个非适用字段（均保留全部必填字段）；`ledger/batch_validation.go:51` 先调用 `validateIdempotencyResultFields` 再于 `:83/:247` 做事件匹配，故 `ledger/idempotency.go:431/439/448/456/464/472` 的 `unexpected managementResult fields` 分支按代码路径确实被触达（测试断言只检查 sentinel error，未断言错误文本，分支归属由调用顺序与分支条件静态确认）。③ 定向测试（命令 #10）全部 PASS：`management_result_extra_branch` 在 CREATE_ACCOUNT/CHANGE_ACCOUNT_STATUS/CREATE_ASSET/CHANGE_ASSET_STATUS/SIMULATED_CREDIT/PREPARE_FUNDS_MODE/ACTIVATE_FUNDS_TRADING 7 个管理基线均 PASS，且各基线出现对应字段的 `missing_*`/`value_mismatch_*` 子测试 PASS。 |
| **MINOR-02** 报告/Manifest 计数与现场一致 | **关闭** | ① 目标名/实例：独立盘点 `25` 唯一名 / `27` 函数实例（双落位 2 个），实施报告 `:19`、测试报告变更记录 `:179`、Manifest §14 P6-D1 `:227` 均改为 25/27（P1～P5 9 / 本轮 16 名称 18 实例）。② 顶层测试：命令 #9 实际 17 个顶层 PASS，测试报告 `:43` 已改为 17。③ ResultKind：`wal/codec_test.go` 列 8 类，`buildFZ04ValidBatches` 9 个命令基线（7 管理 + 2 订单），实施报告 `:34` 已改为“8 类 ResultKind / 9 个命令基线”。④ 篡改项：`ledger/settlement_test.go:133-199` `mutationCases` 实读 26 项，实施报告 `:39` 与测试报告 `:101` 均已改为 26。⑤ FZ-09 Rejected：`ledger/order_test.go:1446-1496` 为 2 个 extraEvents + 5 个字段用例 = 7 个 `t.Run`，测试报告 `:84` 已改为“7 个 t.Run 子测试”。⑥ 旧计数 grep 无残留（命令 #14）。 |
| **MINOR-03** FZ-10 输入 state 指针前后字节断言 | **关闭** | `engine/execution_test.go:479-564`：`applyFn` 保存输入 `state` 指针并在 `ApplyBatch` 前后分别 `EncodeSnapshotPayload(state)`（`:492`、`:542`），断言 `inputPostBytes == inputPreBytes`（`:546`）且 `inputPreBytes == beforePayload`（`:539`，`before` 来自 `eng.StateSnapshot()`，`engine/engine.go:291-297` 确认为深拷贝）；同时断言发布态不同于旧快照（`:553`）且保留旧断言。定向运行（命令 #12）PASS。 |
| **MINOR-04** 删除冗余 `ref`/`refMut`、补元数据敏感用例、收窄注释 | **关闭** | `ledger/idempotency_test.go` 已删除逐命令未断言的 `ref`/`refMut` 赋值（`grep refMut` 无残留）；`:228-244` 新增 `metadata_field_sensitivity` 子测试，逐一验证 ClientID/IdempotencyKey/RequestID 变化会改变 `PlaceLimitRequestHash`；注释 `:114-119` 已收窄为“changing a tested business field ... and changing each metadata field (ClientID/IdempotencyKey/RequestID)”，与断言一致；10 命令独立 SHA-256 复算断言保留并在全量/定向测试中 PASS。 |
| **MINOR-05** 资金模式 Scope 用例与 §6 措辞 | **关闭** | `ledger/batch_validation_test.go:719-776` 新增 `PREPARE_FUNDS_MODE`（`prepare_market_scope_with_market`、`prepare_global_nonempty_market`）与 `ACTIVATE_FUNDS_TRADING`（`activate_market_scope_with_market`、`activate_global_nonempty_market`）拒绝且状态不变子用例；命令 #11 实际执行 PASS。测试报告 §6 `:142` 已由“未发现注释声称范围超出断言证明范围的情况”改为如实记录 MINOR-01/03/04 非阻塞精度差异及整改；FZ-05 行 `:73` 增补资金模式描述。**结构性瑕疵**（子测试嵌套重复执行、报告“4 组子测试”表述）另列 NEW-01（NON-BLOCKING），不影响本条目整改目标达成。 |
| **INFO-01** Manifest/注释角色口径 | **关闭** | 实施报告 `:61` 增补角色口径说明（“未修改 Manifest”指 Implementer 未直接编辑；P6 Manifest 状态更新由 Maintainer 按 L2-DOC 完成），`:81` FZ-10 行明确 Engine 侧 5 个既有测试补注释、`wal/append_expected_test.go` 注释来自 P5；两份 P6 报告均追加 `## 变更记录` V2。口径清晰、可消除越权/重复改动误读。 |

---

## 5. 范围与仓库纪律检查

| 检查项 | 结果 | 证据 |
|---|---|---|
| 生产代码零改动 | 合规 | `git diff --name-only -- '*.go' ':!*_test.go'` 无输出 |
| 无新增 `*_extra_test.go` | 合规 | `find` 无结果；工作区仅 3 个既有测试文件被修改 |
| 测试文件命名纪律 | 合规 | `ledger/batch_validation_test.go`、`ledger/idempotency_test.go`、`engine/execution_test.go` 为既有白名单测试文件，无新增测试文件 |
| 其他被改文件 | 观察 | 除审查对象外，工作区还修改了 `CHANGELOG.md`、`.project-execution/project-management/BASELINE.md`（V4）、`STAGES.md`（stage3-8 行）——均为 Stage 3.8 台账/日志记录，无生产/设计/决策文件被改 |
| 全量测试 / vet / diff check / gofmt | 合规 | 命令 #4～#7 全部退出码 0 |
| 测试资产保护 | 合规 | 未删除/合并既有测试；三份测试文件仅加强断言、补子用例与清理冗余 helper；`git diff` 核对无断言删除（除 MINOR-04 要求删除的未断言 `ref`/`refMut` 构造外） |

---

## 6. 新发现问题

> 均为 **NON-BLOCKING**；不改变本次主结论 `PASS`。本 Reviewer 未修改任何代码/报告。

### NEW-01（NON-BLOCKING）：`funds_mode_global_batch_scope_mutations` 被嵌套在订单变异循环内，重复执行 5 次
- **证据**：`ledger/batch_validation_test.go:707-756` 中 `t.Run("funds_mode_global_batch_scope_mutations", ...)` 位于 `for _, tc := range mutations` 循环体内、`t.Run(tc.name, ...)` 之后，而非 `funded_order_market_batch_scope_mutations` 的 `t.Run` 顶层同级。运行 `go test -count=1 -v ./ledger/ -run 'TestStage36FZ05EnvelopeScopeIsolation'` 实际观察到其以 `#00`～`#04`（共 5 次）重复执行，每次都完整跑 4 个资金模式子用例。
- **影响**：功能断言仍真实执行且 PASS，但重复 5 倍执行造成冗余耗时/日志噪声；测试报告 `:73` 称“4 组子测试 PASS”在结构上并不准确（实际 3 个顶层组 + 嵌套于订单组内的重复资金模式组）。
- **建议**：将 `funds_mode_global_batch_scope_mutations` 的 `t.Run` 移出 `for _, tc := range mutations` 循环（放到 `funded_order_market_batch_scope_mutations` 的 `t.Run` 之后），并可同步精确描述为 4 个逻辑子组 / 4 个顶层 `t.Run`。

### NEW-02（NON-BLOCKING）：Stage 3.8 `MANIFEST.md` 哈希清单遗漏 `BASELINE.md` 与 `STAGES.md`
- **证据**：`.project-execution/stages/2026-12-24_stage3-6-minor-remediation/MANIFEST.md:55-65`「变更文件哈希（整改后）」列出 3 个测试文件、两份 P6 报告、Retrospective Manifest 与 `CHANGELOG.md`，但工作区同阶段还修改了 `.project-execution/project-management/BASELINE.md`（新增 V4 行）与 `.project-execution/project-management/STAGES.md`（新增 stage3-8 行），二者未登记哈希。
- **影响**：不影响代码/测试结论，但阶段产物清单与证据指纹不完整，审计复核时需额外查 Git 状态。
- **建议**：在 Stage 3.8 `MANIFEST.md` 哈希表补登记 `BASELINE.md` 与 `STAGES.md` 的 SHA-256（或说明其为项目台账随附更新）。

### NEW-03（NON-BLOCKING）：`STAGES.md` 变更记录行序异常
- **证据**：`.project-execution/project-management/STAGES.md` 变更记录表新增的 `V3` 行位于原有 `V2` 行之前（`git diff` 显示 `+ | V3 | ...` 插入在 V2 上方），版本顺序倒置。
- **影响**：纯文档可读性/一致性瑕疵，无功能影响。
- **建议**：调整变更记录表行序为 V1→V2→V3。

---

## 7. 结论

**主结论：`PASS`**

- 原审查 MINOR-01～MINOR-05 与 INFO-01 **全部关闭**，逐项有现场代码/运行证据支撑；INFO-02/INFO-03 为说明性，无需整改。
- 统计：**0 项 BLOCKING、0 项 MAJOR、3 项 NON-BLOCKING 新发现**（NEW-01～03）；无测试造假、无断言弱化、无生产代码改动、无范围越权、无 Git 写操作。
- 实际验证：`go test ./... -count=1` 全包 PASS；`go vet ./...`、`git diff --check`、`gofmt -l` 干净；受改测试 race 子集 PASS；目标测试名 25 唯一/27 实例现场一致；报告计数与 Manifest §14 一致且无旧计数残留。
- **不能误读**：本次 `PASS` 仅表示 Stage 3.8 整改满足原审查遗留项关闭要求且未引入阻断问题；**不构成用户验收/阶段验收，不授权 Commit/Push/合并/部署**。真实断电/硬件缓存/OS 持久化语义仍为 `UNKNOWN`（沿用 Stage 3.6 报告口径）。NEW-01～03 为建议性修正，可在后续任意时机处理。

---

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 新建 Stage 3.8 独立实施审查报告：逐项核验 MINOR-01～05、INFO-01、范围纪律与全量/定向测试，记录 3 项 NON-BLOCKING 新发现，结论 PASS | 用户/流程要求对 Stage 3.6 遗留项整改做独立只读复审 | 本审查报告文件 | 独立 Reviewer 出具；待用户知悉 |
