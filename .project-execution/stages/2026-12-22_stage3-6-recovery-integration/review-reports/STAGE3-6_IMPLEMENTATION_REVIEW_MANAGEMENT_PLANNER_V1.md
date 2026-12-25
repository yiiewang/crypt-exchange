# STAGE3-6_IMPLEMENTATION_REVIEW_MANAGEMENT_PLANNER_V1.md — Stage 3.6 P1 管理与资金 Planner 独立实施审查报告

> **文档性质：INDEPENDENT IMPLEMENTATION REVIEW（独立实施审查 / P1-D4 产物）**
>
> - **Task ID / Revision**：`PE-S36-INT-P1-IR-001` / `Rev 1`（仅对当前输入版本与授权范围有效；输入或范围变化须由 Maintainer 更新任务并重新审查）。
> - **独立审查主体 / 方式**：独立 Reviewer agent（`reviewer-p1`）编写。该 agent **未参与** P1 实施（`matching/management_planner.go`、`matching/management_planner_test.go`、`ledger/market.go`、`ledger/market_test.go`）、**未参与** V2 设计或既有 Stage 3.6/整改实现/测试/报告的编写，亦未参与此前设计审查；本次以只读方式独立检查 P1 代码/测试、P1-D2/P1-D3 报告、权威设计/规格、既有 Apply/Planner/幂等/游标/Journal/Schema 源码与 Git 状态，并实际执行只读验证命令；**仅创建本报告文件**。
> - **审查对象**：
>   - 代码/测试（Implementation Diff，P1-D1）：`matching/management_planner.go`（新，721 行，SHA-256 `2460d6105c9e0da14722a9f6ac24a52b9db6fa1fd3c2977c3cf38e547d6d3360`）、`matching/management_planner_test.go`（新，1873 行，SHA-256 `d061590f1b76a93e87e90436092bc199280aa73f3a1dfda2520fa4f54079a1f2`）、`ledger/market.go`（仅新增 `ValidAssetID` 薄封装，SHA-256 `8955fa14fa15025242f36ee60c667046581afca465e897f60a77a5f256cf7f8f`）、`ledger/market_test.go`（新增 `TestValidAssetIDExported` + `strings` import，SHA-256 `6079b2249d224715463efc48f81ab693701e2fd3da124e206198b42fd4f7ebfa`）。以上 SHA-256 均由本 Reviewer 于本次审查时点独立计算，与 P1-D3 报告记录值逐字符一致。
>   - 实施报告（P1-D2）：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_MANAGEMENT_PLANNER_V1.md`（175 行；SHA-256 `8a0fb32b409565be97ea564da7bbcff5d9afb4285b0df09da4774e21fa964171`）。
>   - 测试报告（P1-D3）：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_MANAGEMENT_PLANNER_V1.md`（174 行；SHA-256 `5bc82378bf5e67a7a770ee2d1d6b9aed2d944293c296177f99cfaa6d3cefb1ab`）。
> - **权威设计/规格与治理输入**：
>   - `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（`PE-S36-INT-002` Rev 1，独立审查 `PASS`；重点 §3.4 P1、§3.5A/B、§4.1～§4.4、§8.1、§9/§10）；
>   - `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V2.md`（`PE-S36-INT-DR-002` Rev 1，`PASS`；`INT2-DR-MINOR-01` 的管理 Planner sentinel 澄清已由 Manifest §8 固定：`CreatedAt<0` 与非法 `AssetID` 统一包裹 `matching.ErrInvalidCommandMeta`，不新增 `ErrInvalidAssetID`）；
>   - `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（§4、§5.1、§7、§8）、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、既有整改成果 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/*/STAGE3-6_*REMEDIATION_V1.md`（以权威规格与 `wal/schema.go`/`ledger/apply.go`/`ledger/batch_validation.go`/`ledger/idempotency.go`/`ledger/journal.go`/`matching/planner.go` 源码为实际对照）；
>   - `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_DEC_APPROVAL_P1_AUTHORIZATION_V1.md`（`AUTHORIZATION_GRANTED`：用户 2026-12-23「批准全部 DEC 推荐方案，授权 P1」）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §8（Task `PE-S36-INT-P1` Rev 1，P1 白名单与 P1 公共错误约定）。
> - **输入 Git 版本**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区（含既有 WIP、整改成果、N-D1/N-D2、N-D1-V2、P1 决策记录与 P1 产物；保持原状）。
> - **审查日期**：2026-12-23。
> - **审查范围与限制**：只读检查仓库源码/测试/文档/Git 状态/Diff，并只读执行下文列出的验证命令（`go test` 使用 Go 构建缓存；未写入仓库文件）；**仅创建/写入本报告文件**。未修改任何生产代码、测试代码、设计/实施/测试报告或其他文档；未执行任何 Git 写操作（无 Commit/Push/Reset/Checkout/Stash/修改索引）；未删除/覆盖任何既有文件。
> - **重要声明**：**本报告的 `PASS` 仅表示 P1 实施在本次审查范围内符合已批准 V2 设计 §4/§3.4 P1/§3.5 白名单与规格要求，未发现 BLOCKER/MAJOR 级正确性、范围或测试真实性问题；不等于用户验收，不构成 Commit、Push、合并、部署、P2～P6 实施或修改规格/既有文档的授权。** P2～P6、Engine/HTTP/Recovery/旧路径退场、FZ-01～FZ-11 目标测试、SIGKILL 子进程测试与真实断电语义均不在 P1 范围，仍为 `NOT COVERED`/`UNKNOWN`。

---

## 1. 审查结论

**主结论：`PASS`（P1 实施在审查范围内通过；无条件保留，遗留 1 MINOR + 3 INFO，均非阻塞）。**

统计：**0 项 BLOCKER、0 项 MAJOR、1 项 MINOR、3 项 INFO**（详见 §7）。

具体含义：

1. **功能与 V2 §4 逐项一致**：7 类非订单 Planner（`PlanCreateAccount`、`PlanChangeAccountStatus`、`PlanCreateAsset`、`PlanChangeAssetStatus`、`PlanPrepareFundsMode`、`PlanActivateFundsTrading`、`PlanSimulatedCredit`）的输入类型/字段、`CommandMeta` 与 `AccountID` 规则、RequestHash 复算、Cursor 校验、`CreatedAt>=0`、AssetID 单一来源、业务前置、GLOBAL 事件、`ManagementResult`、`AccountVersionChanges`、`IdempotencyResult` 与 `EventBatch` 构造均与 V2 §4.1/§4.2 一致（逐项证据见 §5）。
2. **`ledger.ValidAssetID` 薄封装合规**：新增于 `ledger/market.go:14-18`，仅 `return validAssetID(value)`，委托 `ledger/state.go:396-408` 既有实现；未复制字符集规则、未修改 Genesis/ConfigHash/市场校验逻辑；`matching/management_planner.go` 三处 AssetID 校验均调用 `ledger.ValidAssetID`。
3. **错误语义与 DEC/澄清一致**：`CreatedAt<0` 与非法 `AssetID` 均返回包裹 `matching.ErrInvalidCommandMeta` 的错误；零 Hash 返回 `ErrInvalidCommandMeta`、错配返回 `ErrRequestHashMismatch`、Cursor 失败返回 `ErrCursorMismatch`；业务前置使用既有可 `errors.Is` 判定 ledger sentinel；仅新增已批准的 `matching.ErrNoActiveSystemAccount`（DEC-10）；全仓 grep 无 `ErrInvalidAssetID` 或未批准导出 API。
4. **纯函数与 Apply 对齐成立**：Planner 仅读 `state` 的 Accounts/Assets/Control/Markets/Cursors，无时钟/随机/WAL/文件/I/O，不修改 state、不共享可写引用；测试对合法 Batch 均调用真实 `ledger.ApplyBatch` 并验证账户/资产/Control/Balance/SystemBalance/Credit/Journal/JournalSource/Reservation/Cursors/IdempotencyIndex 与输入状态不变；与 `ledger/apply.go:134-279,330-516,520-558`、`ledger/batch_validation.go:270-360,423-466` 的校验语义逐项吻合。
5. **范围合规、无越权/无测试弱化**：P1 实施窗口（2026-12-23 10:29～10:36:12）内仅新增/修改白名单内 4 个代码/测试文件与 2 份 P1 报告；无禁止列表文件、无 Git 写操作、既有未提交 WIP 保持；`git diff --stat` 相对 V2 基线仅 +41 insertions/-0 deletions（与 `ValidAssetID` 6 行 + `market_test.go` 测试/import 35 行一致）；新增文件名遵循 `a.go→a_test.go`，无 `*_extra_test.go`；未删除/弱化既有测试。
6. **测试真实性与报告一致性经独立复跑确认**：独立实际执行 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`go test -cover -count=1 ./matching/ ./ledger/`、`git diff --check` 与定向测试，全部 exit 0；覆盖率 `matching 87.2%`、`ledger 65.3%`、`matching/management_planner.go` 298/316 statements = 94.3%、`ledger.ValidAssetID` 100% 与 P1-D3 报告完全一致；4 个代码/测试文件 SHA-256 与 `git diff --binary | sha256sum` 指纹均与 P1-D3 报告记录一致，无报告与现场不一致/伪造迹象。
7. **不能误读**：`PASS` 不是用户验收（P1-D5 待用户决定），不授权 Commit/Push/合并/部署，不授权 P2～P6 或任何范围外文件修改；P1 Planner 当前无生产调用方（仅测试调用），符合 P1“不接触 Engine/HTTP”边界；未覆盖项见 §8。

---

## 2. 审查方式与独立执行命令

### 2.1 独立核实的输入基线

| 项目 | 独立核实结果 |
|---|---|
| 分支 / HEAD | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556` |
| `git status --short --untracked-files=all` | 52 行：**23 `M` + 2 `D` + 27 `??`**（较 V2 审查报告基线 46 项新增 6 项：N-D2-V2 报告、P1 决策记录、P1 两份报告、P1 两个新增 Go 文件；逐项核对无其他未跟踪文件） |
| `git diff --stat` | `25 files changed, 2492 insertions(+), 2293 deletions(-)`；相对 V2 §2.1 基线（`25 files changed, 2451 insertions(+), 2293 deletions(-)`）增量为 **+41 insertions / -0 deletions**，与 P1 在既有脏工作区上的加法改动一致 |
| `git diff --check` | 无输出，exit 0 |
| `git diff --binary \| sha256sum` | `9691803f36b79d9db1ed99027cf86d37462972e28b47d51bd7cb3b609f76da34`，与 P1-D3 报告记录值完全一致（已跟踪差异自报告记录时点未变；未跟踪 P1 文件另行以 SHA-256 核对一致） |
| P1 四个代码/测试文件 SHA-256 | `matching/management_planner.go` `2460d610…`、`matching/management_planner_test.go` `d061590f…`、`ledger/market.go` `8955fa14…`、`ledger/market_test.go` `6079b224…`；与 P1-D3 报告 §顶部记录逐项一致 |
| 2026-12-23 当日 mtime 分布（`find … -newermt '2026-12-23 00:00:00'`） | 仅 12 个文件：8 个既有/新增文档（V1 09:59、V1 审查 10:07、V2 10:16、N-D2-V2 审查 10:21、P1 决策记录 10:29、P1-D2 10:35:56、P1-D3 10:36:12、Manifest 10:36:28）+ P1 四个代码/测试文件（`ledger/market.go` 10:31:45、`matching/management_planner.go` 10:32:06、`ledger/market_test.go` 10:32:19、`matching/management_planner_test.go` 10:34:38）；**无其他生产/测试/既有文档在当日被修改** |
| 关键既有文件 mtime（只读） | `matching/planner.go` 2026-12-22 19:43、`matching/planner_test.go` 2026-12-22 19:47、`ledger/state.go`/`ledger/apply.go` 2026-12-22 18:54、`ledger/state_test.go`/`ledger/apply_test.go` 2026-12-22；`wal/schema.go` 2026-12-19；P1 实施窗口内未写入 |
| P1-D2 / P1-D3 报告 | 均已存在可读：P1-D2 175 行 / 22028 字节 / SHA-256 `8a0fb32b…`；P1-D3 174 行 / 12662 字节 / SHA-256 `5bc82378…` |

**Manifest/决策记录观察（范围归属说明）**：P1 决策记录 mtime 10:29:01（早于 P1 代码 10:31:45），内容为 `AUTHORIZATION_GRANTED`；`docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md` mtime 10:36:28（晚于 P1-D3 报告 10:36:12），内容为 P1-D1～D3 `VERIFIED` 与 P1-D4 `IN_PROGRESS` 任务登记。二者均在 Manifest 禁止列表内，但时间与内容对应 P0 授权记录与 P1-D4 任务启动登记（Maintainer/team-lead 工作流）；仅凭文件系统无法确认修改作者。P1 实施窗口（10:31:45～10:36:12）内未修改 Manifest/决策/设计/既有文档，**不判定为 P1 实施越权**，记为审查可追溯性 INFO（见 §7 `INFO-P1-03`）。

### 2.2 本次实际执行的只读命令与结果（均在 `/data/workspace/crypt-exchange` 执行）

| 命令 | 实际结果 |
|---|---|
| `git branch --show-current` / `git rev-parse HEAD` | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556` |
| `git status --short --untracked-files=all` / 计数 | 52 行：`23 M + 2 D + 27 ??`；P1 相关条目：` M ledger/market.go`、` M ledger/market_test.go`、`?? matching/management_planner.go`、`?? matching/management_planner_test.go`、`?? docs/stages/.../implementation-reports/…`、`?? docs/stages/.../test-reports/…` |
| `git diff --stat` | `25 files changed, 2492 insertions(+), 2293 deletions(-)` |
| `git diff --check` | 无输出，exit 0 |
| `git diff --binary \| sha256sum` | `9691803f36b79d9db1ed99027cf86d37462972e28b47d51bd7cb3b609f76da34` |
| `sha256sum`（P1 4 个代码/测试文件 + 2 份报告） | 与 P1-D3 报告 4 项 SHA-256 完全一致；报告哈希见 §顶部 |
| `go test -count=1 ./...` | **exit 0**：`root 0.415s`、`domain 0.006s`、`engine 2.140s`、`ledger 0.070s`、`matching 0.045s`、`wal 0.452s` 全部 `ok`（与报告时间差异属正常波动，代码哈希一致） |
| `go test -race -count=1 ./...` | **exit 0**：`root 1.445s`、`domain 1.030s`、`engine 4.266s`、`ledger 1.290s`、`matching 1.194s`、`wal 2.903s` 全部 `ok` |
| `go vet ./...` | 无输出，**exit 0** |
| `go test -cover -count=1 ./matching/ ./ledger/` | **exit 0**：`matching coverage: 87.2% of statements`；`ledger coverage: 65.3% of statements`（与报告一致） |
| `go test -coverprofile=/tmp/p1_cover.out -count=1 ./matching/ ./ledger/` + `go tool cover -func` + coverprofile 统计 | **exit 0**；`matching/management_planner.go` **298/316 statements = 94.3%**；`ledger/market.go:18 ValidAssetID 100.0%`；函数覆盖率与报告 §2.4 列举值一致（`PlanCreateAccount 91.7%`、`PlanChangeAccountStatus 97.3%`、`PlanCreateAsset 95.8%`、`PlanChangeAssetStatus 97.1%`、`PlanPrepareFundsMode 96.7%`、`PlanActivateFundsTrading 96.7%`、`PlanSimulatedCredit 92.7%`、`selectActiveSystemAccount 100%`、`validateFundsControlState 100%` 等） |
| 定向 `go test -count=1 -v ./matching/ -run 'TestStage36(PlanManagementCommands|ManagementPlanRejectsNegativeCreatedAt|ManagementPlannerMetaAndHashValidation|ManagementPlannerCursorValidation|ManagementPlannerBusinessPreconditions|SimulatedCreditPlannerDeterministicSystemAccount|CreateAssetRejectsInvalidAssetID)|TestManagementPlanner'` | **exit 0**；9 个顶层测试全部 PASS、0 FAIL：`TestStage36PlanManagementCommands`（7 子测试）、`TestStage36ManagementPlanRejectsNegativeCreatedAt`（7）、`TestStage36ManagementPlannerMetaAndHashValidation`（7）、`TestStage36ManagementPlannerCursorValidation`（7 类 × 16 子测试 + `simulated_credit` 额外 9 子测试含 `two_event_sequence_overflow_guard`）、`TestStage36ManagementPlannerBusinessPreconditions`（7）、`TestStage36SimulatedCreditPlannerDeterministicSystemAccount`（7，含 `deterministic_repeated_200_times`）、`TestStage36CreateAssetRejectsInvalidAssetID`（18 个正反例子测试）、`TestManagementPlannerRejectsNilState`（7）、`TestManagementPlannerPureAndIndependentBatches`（7） |
| 定向 `go test -count=1 -v ./ledger/ -run 'TestValidAssetID\|TestMarketBindingConfigHashAndGenesis\|TestNewGenesisStateRequiresExplicitNonEmptyConfig'` | **exit 0**：`TestMarketBindingConfigHashAndGenesis` PASS、`TestNewGenesisStateRequiresExplicitNonEmptyConfig`（8 子测试）PASS、`TestValidAssetIDExported` PASS、既有 `TestValidAssetID` PASS |
| `gofmt -l matching/management_planner.go matching/management_planner_test.go ledger/market.go ledger/market_test.go` | 无输出，exit 0（格式干净） |
| `find . -name '*_extra_test.go' -not -path './.git/*'` | 无输出（无额外命名测试文件） |
| `grep -nE "t\.Skip\|t\.Parallel\|time\.Sleep\|math/rand\|rand\.\|os\." matching/management_planner_test.go ledger/market_test.go` | 无匹配（无跳过/并行/睡眠/随机/文件 I/O） |
| `grep -rn "ErrInvalidAssetID\|ErrNoActiveSystemAccount\|ValidAssetID\|PlanCreateAccount\|…" --include='*.go' .` | 新增 API 仅存在于 P1 代码/测试与 `ledger/market.go`/`ledger/market_test.go`；无其他生产调用方；无 `ErrInvalidAssetID`；既有内部 `validAssetID` 与 `wal/codec.go` 包内实现未改动 |
| 未执行项（如实声明） | 未执行 SIGKILL 子进程、故障注入、固定种子 Reference、真实 OS/磁盘故障或真实断电测试；本次仅执行上述只读命令与 Go 测试；未执行任何 Git 写操作 |

---

## 3. 文件范围核对（白名单 vs 禁止列表，既有 WIP 区分）

### 3.1 本轮 P1 白名单与证据

| 文件 | 允许动作 | 独立核实 | 判定 |
|---|---|---|---|
| `matching/management_planner.go` | 新增（DEC-08） | 未跟踪新文件；721 行；mtime 10:32:06；SHA-256 与 P1-D3 一致 | 合规 |
| `matching/management_planner_test.go` | 新增（DEC-08，命名 `a.go→a_test.go`） | 未跟踪新文件；1873 行；mtime 10:34:38；9 个顶层测试；SHA-256 一致 | 合规 |
| `ledger/market.go` | 仅新增 `ValidAssetID` 导出薄封装 + 文档注释 | 与 HEAD 的累计 diff 含任务前既有整改 WIP（`buildMarketBindings` 等）；本次 P1 相对 V2 基线新增仅 6 行（L14-18 注释与 `func ValidAssetID(value string) bool { return validAssetID(value) }`）；未改 `MarketBinding.ConfigHash`/`buildMarketBindings`/`validateMarketActive`/`validatePriceQty`/`ErrMarket`；未新增/修改其他导出符号 | 合规 |
| `ledger/market_test.go` | 新增导出测试（V2 §3.5B） | 相对 V2 基线累计仅 +35 insertions / -0 deletions；新增 `strings` import 与 `TestValidAssetIDExported`（L98-130）；既有 `TestMarketBindingConfigHashAndGenesis`、`TestNewGenesisStateRequiresExplicitNonEmptyConfig` 均保留并 PASS；无删减/弱化既有测试的证据 | 合规 |
| `docs/stages/stage3/stage3-6/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_MANAGEMENT_PLANNER_V1.md`（P1-D2） | 新增报告 | 未跟踪新文件；mtime 10:35:56；内容见 §6 | 合规 |
| `docs/stages/stage3/stage3-6/test-reports/STAGE3-6_TEST_REPORT_MANAGEMENT_PLANNER_V1.md`（P1-D3） | 新增报告 | 未跟踪新文件；mtime 10:36:12；内容见 §6 | 合规 |

### 3.2 禁止列表 / 既有 WIP 核对

- **未改动**（mtime 均早于 2026-12-23 或当日无变化，且当日 `find` 清单无其项）：`matching/planner.go`、`matching/planner_test.go`、`ledger/state.go`、`ledger/apply.go`、`ledger/idempotency.go`、`ledger/journal.go`、`ledger/order.go`、`ledger/batch_validation.go`、`ledger/cursor.go`、`ledger/snapshot.go`、`wal/*`（`wal/schema.go` 2026-12-19；`wal/open_strict.go` 等既有 WIP 2026-12-22）、`engine/*`、`main.go`、`server.go`、`domain/*`、`orderbook/*`（保持 HEAD 的已删除/工作区状态，未恢复）、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`README.md`、既有 `docs/STAGE3_6_*` 根文档、`docs/ARCHITECTURE_DECISIONS.md`、`docs/STAGE3_EVENT_SCHEMA.md`、`docs/STAGE3_TEST_PLAN.md`、`docs/IMPLEMENTATION_STATUS.md`、V1/V2 设计、既有审查报告。
- **既有未提交 WIP 保持**：`git status --short --untracked-files=all` 中的 23 `M` + 2 `D` + 既有 `??`（`ledger/batch_validation.go`、`ledger/cursor.go`、`ledger/idempotency.go`、`ledger/snapshot.go`、`wal/open_strict.go` 等）与 V2 §2.1/既有整改基线一致，未被本轮回退或覆盖；本审查未将其误判为 P1 越权。
- **Git 写操作**：无 Commit/Push/Reset/Checkout/Stash/Clean/索引写操作证据；分支 `stage3-design` 与 HEAD 保持 `dde668f5dc97990a0eec374cf320f4d44f5cf556`。
- **测试命名**：`management_planner.go → management_planner_test.go`、`market.go → market_test.go`；无 `*_extra_test.go`。

---

## 4. 独立核实的关键契约与既有 Apply/校验语义

| 契约点 | 规格/V2 要求 | 现场源码/测试证据 | 判定 |
|---|---|---|---|
| 输入类型 | 7 个 Input 含 `Meta CommandMeta`、`WALSequence`、`CommandSequence`、`FirstEventSequence`、`CreatedAt int64`；`SimulatedCreditInput` 额外 `FirstCreditID`、`FirstJournalID`；复用既有 `CommandMeta` 不改 `planner.go` | `matching/management_planner.go:17-93`；`matching/planner.go:23-30` 未改（mtime 12-22） | 一致 |
| `CreatedAt` | 7 类公共前置 `>=0`；`<0` 拒绝且零 Batch/状态不变；`0` 合法；仅等值写入事件/幂等结果；不参与 RequestHash | `validateManagementCreatedAt` L95-100 在每类 Planner 入口最先（nil state 之后）调用；测试 `TestStage36ManagementPlanRejectsNegativeCreatedAt` 对 7 类断言 `-1→ErrInvalidCommandMeta`、`0` 成功且 ApplyBatch 成功/确定性；`RequestHash` 计算仅用 `RequestHashMeta{ClientID, IdempotencyKey, RequestID}`（`ledger/idempotency.go:76-189`） | 一致 |
| `Meta` 规则 | `Scope==CommandType`；`CREATE_ACCOUNT`/`CHANGE_ACCOUNT_STATUS`/`SIMULATED_CREDIT` 的 `Meta.AccountID>=1` 且等于目标；其余 4 类必须 `0`；ClientID/Key/RequestID 可见 ASCII 64/128/128；RequestHash 非零 | `validateManagementCommandMeta` L106-127 调用 `validateCommandMetaIdentity`（`matching/planner.go:60-71`）+ `ledger.ValidVisibleASCII` 上限（`ledger/idempotency.go:13-17,33-43`）；`requireAccount` 分支检查 `==0`/`!=target`，其余检查 `!=0`；测试 `TestStage36ManagementPlannerMetaAndHashValidation` 覆盖零/错配 Hash、错误 Scope、AccountID 规则、非法/边界标识符并核对 Batch 复制 | 一致 |
| RequestHash | 调用对应 `ledger.*RequestHash`，不匹配 `ErrRequestHashMismatch`；不自动回填 | 7 处 `verifyManagementRequestHash`：`PlanCreateAccount` L282-285、`ChangeAccountStatus` L327-330、`CreateAsset` L383-386、`ChangeAssetStatus` L428-431、`PrepareFundsMode` L486-489、`ActivateFundsTrading` L543-546、`SimulatedCredit` L621-624；参数顺序与 `ledger/idempotency.go:149-189` 签名一致；测试使用 `ledger.*RequestHash` 生成并翻转 bit 断言 mismatch（符合 V2 §4.4 “直接调用 `ledger.*RequestHash`”） | 一致 |
| Cursor | 首调 `validateBaseCursorInputs`（含 `Cursors.ValidateState`，失败映射 `ErrCursorMismatch`）；`FirstCreditID/FirstJournalID==Next*ID`；Credit/Journal 均 >=1 非溢出；`FirstEventSequence != MaxUint64`（两事件） | 7 类均调用 `validateBaseCursorInputs`（`matching/planner.go:118-138`，包装 `ErrCursorMismatch`）；Credit 额外在 L628-644 核对 NextCreditID/NextJournalID、非 0/Max、两事件溢出；`Cursors.ValidateState`（`ledger/cursor.go:40-95`）校验 `Next*ID == max+1`；测试覆盖 offset/0/Max、状态 Cursor 不一致、WAL/Command/Event 耗尽、Credit/Journal ID 偏移、`LastAppliedEventSequence=MaxUint64-1` 两事件溢出 | 一致（验证顺序差异见 INFO-P1-02） |
| 资产 ID 单一来源 | `ledger.ValidAssetID` 委托 `validAssetID`；Planner 调用；不复制规则；非法包裹 `ErrInvalidCommandMeta` | `ledger/market.go:14-18`；`ledger/state.go:396-408`；`matching/management_planner.go:377-379`（CreateAsset）、`:416-418`（ChangeAssetStatus）、`:615-617`（SimulatedCredit）；`ledger/market_test.go:98-130` 与内部 `validAssetID` 逐项对比 | 一致 |
| 管理事件/载荷 | 事件 GLOBAL、`Market=""`、`Timestamp=CreatedAt`、`EventSequence` 连续、`Event.Type==Envelope.EventType`；payload 字段与 Schema 一致 | `globalEventBuilder` L187-211；各 payload 构造与 `wal/schema.go:355-415` 字段一致（`AccountCreated`/`AccountStatusChanged`/`AssetCreated`/`AssetStatusChanged`/`FundsModePrepared`/`FundsTradingActivated`/`SimulatedCreditApplied`/`JournalPosted`）；测试 `assertManagementBatchEnvelope` 逐事件断言类型/Scope/Market/Sequence/Timestamp/Payload 非 nil、payload 逐字段 `DeepEqual` | 一致 |
| `ManagementResult` | 仅分支适用字段，非适用字段 nil；与 Apply `expectedManagementResult` 精确一致 | Planner L300/362/401/458/517-522/574-579/715-718；`ledger/batch_validation.go:270-360` 从 payload 重建期望结果；所有成功测试均真实 `ApplyBatch` 通过（Apply 的 `reflect.DeepEqual` 校验） | 一致 |
| `AccountVersionChanges` | 非 nil；`CREATE_ACCOUNT`/`CREATE_ASSET`/`CHANGE_ASSET_STATUS`/`PREPARE`/`ACTIVATE` 空数组；`CHANGE_ACCOUNT_STATUS` 单元素 `{id, seq, seq+1}` + 溢出检查；`SIMULATED_CREDIT` 受影响账户 `{AccountID, systemAccountID}` 升序去重 + 溢出检查 | 空数组由 `buildManagementBatch` L230-231 拷贝非 nil 切片；状态变更 L345-348 调用 `managementAccountVersionChange` L152-159（`Sequence==MaxUint64→ErrAccountVersionMismatch`）；Credit L161-185 去重排序并逐账户检查，L666-669 传入；Apply `applyAccountVersionChanges` L520-558 校验精确集合/严格升序/`+1`；测试覆盖单元素、双账户两种大小顺序、空数组非 nil、用户/系统 Sequence 溢出 | 一致 |
| `IdempotencyResult`/Batch | Batch 字段齐全，`IdempotencyKey` 非 nil、`AccountVersionChanges` 非 nil；Result 字段来自 Meta，`ExecutionStatus=SUCCEEDED`、`OriginalResponseSummary={200,"OK",""}`、`OrderID=nil`、`MatchesSummary=nil`、`ExpiresAt=nil`、`RetentionPolicy=Permanent`、`ResultKind` 映射、EventSequenceStart/End 与 Batch 一致 | `buildManagementBatch` L213-264；`IdempotencyKey: &key` L240；ResultKind 7 类映射分别传入；测试 `assertManagementBatchEnvelope` 全字段断言；`ledger/batch_validation.go:11-87` 与 `ledger/idempotency.go:314-383` 校验通过 | 一致 |
| `SIMULATED_CREDIT` 2 事件与 Posting | 事件① `SimulatedCreditApplied`（CreditID/AccountID/AssetID/Amount/JournalID/SourceType=SIMULATED_CREDIT/SourceID=CreditID/SourceOrdinal=1/RequestID）；事件② `JournalPosted`（JournalID 同源字段/ReservationID=0/Postings 严格先 Debit SYSTEM `EXTERNAL_CLEARING` 后 Credit USER `USER_AVAILABLE`，金额相等） | Planner L670-709；`ledger/journal.go:264-316 validateSimulatedCreditJournal` 校验 2 postings、Debit 为 `SYSTEM+EXTERNAL_CLEARING`、Credit 为 `USER+USER_AVAILABLE` 且 `AccountID==credit.AccountID`、金额等于 credit.Amount；`ledger/apply.go:134-279` 校验 RequestID/字段/FundsMode/账户/资产/JournalSource/Credits/Cursors；测试 `simulated_credit` 逐字段断言并 ApplyBatch 两次连续 Credit（NextCreditID/NextJournalID 推进、余额累计 1250、系统 DebitTotal=1000、Credits/Journals/JournalSources、无 Reservation/Entry） | 一致 |
| SYSTEM 清算账户选择（DEC-10） | 扫描全部账户取 `Type=SYSTEM && Status=ACTIVE` 最小 `AccountID`；无则 `ErrNoActiveSystemAccount`（错误信息含筛选条件）；不依赖 map 顺序、不提前 return | `selectActiveSystemAccount` L587-603 遍历全部 `state.Accounts` 比较最小值，错误信息 `type=SYSTEM status=ACTIVE`；`PlanSimulatedCredit` L662-665 使用；测试无 SYSTEM/仅 USER、仅 FROZEN SYSTEM、单 ACTIVE、多 ACTIVE 取最小、最小冻结改取次小、用户 ID 小于系统 ID、重复 200 次确定性且 State 深比较不变 | 一致 |
| 资金模式 flags/ControlVersion/ConfigHash | `PREPARE` 要求 `{false,false}`→`{true,false}`；`ACTIVATE` 要求 `{true,false}`→`{true,true}`；`ControlVersion != MaxUint64` 且 payload=current+1；`ConfigHash==state.Control.ConfigHash` 且等于 `MarketsConfigHash` | Planner L463-468 校验 `Control.ConfigHash==ledger.MarketsConfigHash(state.Markets)`（失败 `ErrInvalidState`）；L496-502 / L553-559 校验 flags 与 `ControlVersion != MaxUint64`；payload/result 字段与 `ledger/apply.go:452-516` 一致；测试覆盖重复 prepare/activate、flags 前置、MaxUint64 溢出、ConfigHash 不匹配、Apply 后 Control 字段与 ConfigHash | 一致 |
| 业务前置 sentinel | 使用既有可 `errors.Is` 判定 ledger sentinel：`ErrAccountExists`/`ErrAccountNotFound`/`ErrAssetExists`/`ErrAssetNotFound`/`ErrInvalidTransition`/`ErrInvalidBatch`/`ErrFundsModeDisabled`/`ErrAccountVersionMismatch`/`ErrInvalidState`；拒绝返回零 Batch 且不修改 state | Planner 各分支见 §5；拒绝测试统一 `expectManagementPlanRejected` 断言 `errors.Is`、`batch==wal.EventBatch{}`、`state.Clone()` 深比较不变 | 一致 |
| 纯函数/无共享可写引用 | 不修改 state、不访问 WAL/文件/时钟/随机；每次调用新分配 Payload/Result/Key/slice | Imports 仅 `errors/fmt/math/sort/ledger/wal`；仅读 state 字段；`buildManagementBatch` 拷贝 Events/Changes 切片；测试 `TestManagementPlannerPureAndIndependentBatches` 断言同输入两次输出 `DeepEqual`、Payload/IdempotencyResult/ManagementResult/IdempotencyKey 指针不同、修改返回 Changes 不影响第二次输出/state；成功/拒绝路径均核对 state 深比较 | 一致 |
| `ledger.ValidAssetID` 行为 | 与既有 `validAssetID` 一致（1..32 字节 `A-Z0-9_.-`） | `ledger/state.go:396-408`；`ledger/market_test.go:98-130` 覆盖空/小写/`BTC/USD`/空格/控制字符/非 ASCII/33/64 字节、1/32 字节与 `_-.` 边界，并逐项与 `validAssetID` 比较；既有 `ledger/state_test.go:182` 用例为其子集；`ledger/market.go` 100% 覆盖 | 一致 |
| 未新增未批准 API | 仅新增 `matching.ErrNoActiveSystemAccount`（DEC-10）、7 个 Input/Plan、`ledger.ValidAssetID`；无 `ErrInvalidAssetID` 等 | 全仓 grep 核实；无其他生产调用方（P1 边界：不接触 Engine/HTTP） | 一致 |

---

## 5. 7 类 Planner 与 V2 §4.2 逐项核对

| Planner / 命令 | 校验与构造核对（源码行号） | 成功/拒绝/Apply 测试核对 | 判定 |
|---|---|---|---|
| `PlanCreateAccount`（`CREATE_ACCOUNT`） | L266-303：`CreatedAt`（L270）→ Meta `AccountID>=1` 且等于目标（L273）→ `AccountType∈{USER,SYSTEM}`（L279）→ Hash（L282）→ Cursor（L286）→ `Accounts[AccountID]` 不存在（L289）；事件 `AccountCreated{AccountID, AccountType, Status:ACTIVE, CreatedAt}`（L293-295）；`ResultKind=ACCOUNT_CREATED`、`ManagementResult{AccountID, AccountType}`（L300-302）、空 `AccountVersionChanges`；不消耗 Next*ID。存在不可达的 `in.AccountID==0` 防御分支（L276-278，见 INFO-P1-01） | `TestStage36PlanManagementCommands/create_account` 断言 envelope/payload/空 Changes、ApplyBatch 后账户 `{ID:10,USER,ACTIVE,Sequence:1,CreatedEventSequence:first}`、Cursors 全部推进/Next*ID 保持 1、IdempotencyIndex；`TestStage36ManagementPlannerBusinessPreconditions/create_account` 覆盖 AccountID=0（实际由 Meta 拒绝并返回 `ErrInvalidCommandMeta`，与澄清一致）、非法类型 `ErrInvalidBatch`、重复账户 `ErrAccountExists`；负 CreatedAt/0、Meta/Hash、Cursor、nil state、纯函数由通用 harness 覆盖 | 一致（非阻塞代码整洁性见 INFO-P1-01） |
| `PlanChangeAccountStatus`（`CHANGE_ACCOUNT_STATUS`） | L305-365：`CreatedAt`→Meta（必填/等于目标）→`ExpectedStatus/NewStatus∈{ACTIVE,FROZEN}`（L315-320）→`Reason!=""`（L321）→`Actor∈{CLIENT,SYSTEM}`（L324）→Hash（L327）→Cursor（L331）→`Expected==New` 拒绝 `ErrInvalidTransition`（L334）→账户存在（L337）→当前状态==Expected（L341）→Sequence 溢出检查/生成字节变更（L345）→事件 `AccountStatusChanged{AccountID, ExpectedStatus, NewStatus, Reason, Actor}`（L350-355）→`ManagementResult{AccountID, PreviousStatus:Expected, NewStatus}`（L362）、单元素 `AccountVersionChanges`（L364） | 成功测试断言 payload/单元素 Changes `{10,1,2}`、ApplyBatch 后 `Status=FROZEN, Sequence=2`、Cursors；业务测试覆盖不存在账户、非法状态枚举、相同状态、状态不符、空 Reason、非法 Actor `ROOT`、账户 Sequence=MaxUint64→`ErrAccountVersionMismatch`；Apply `applyAccountStatusChanged` 返回 `{id: existing sequence}` 与 Planner 单元素一致 | 一致 |
| `PlanCreateAsset`（`CREATE_ASSET`） | L367-404：`CreatedAt`→Meta `AccountID==0`（L374）→`ledger.ValidAssetID`（L377，失败 `ErrInvalidCommandMeta`）→`Scale<=18`（L380）→Hash（L383）→Cursor（L387）→资产不存在（L390）；事件 `AssetCreated{AssetID, Scale, Status:ACTIVE, CreatedAt}`（L394-396）；`ResultKind=ASSET_CREATED`、`ManagementResult{AssetID, Scale}`、空 Changes | 成功测试断言 envelope/payload/空 Changes、ApplyBatch 后 `Asset{ID: BTC, Scale:8, ACTIVE, CreatedEventSequence:first}`；业务测试覆盖 Scale=19/255 拒绝、Scale=18 接受且状态不变、重复资产 `ErrAssetExists`、`Meta.AccountID=1` 拒绝；`TestStage36CreateAssetRejectsInvalidAssetID` 18 组正反例验证 `ledger.ValidAssetID` 与 Planner/Apply 一致 | 一致 |
| `PlanChangeAssetStatus`（`CHANGE_ASSET_STATUS`） | L406-461：`CreatedAt`→Meta `AccountID==0`（L413）→`ledger.ValidAssetID`（L416，`ErrInvalidCommandMeta`）→状态枚举（L419-424）→`Reason!=""`（L425）→Hash（L428）→Cursor（L432）→`Expected==New` 拒绝 `ErrInvalidTransition`（L435）→资产存在（L438）→当前状态匹配（L442）；事件 `AssetStatusChanged{AssetID, ExpectedStatus, NewStatus, Reason}`（L447-452，Schema 无 Actor）；`ManagementResult{AssetID, PreviousStatus, NewStatus}`（L458）、空 Changes | 成功测试断言 payload/空 Changes、ApplyBatch 后 `Status=DISABLED` 且 `CreatedEventSequence` 不变；业务测试覆盖资产不存在、非法枚举、相同状态/状态不符、空 Reason；`TestStage36CreateAssetRejectsInvalidAssetID` 同时验证非法 AssetID 返回 `ErrInvalidCommandMeta`；Apply `applyAssetStatusChanged` 返回空 map 与空 Changes 一致 | 一致 |
| `PlanPrepareFundsMode`（`PREPARE_FUNDS_MODE`） | L470-525：`CreatedAt`→Meta `AccountID==0`（L477）→`Reason!=""`（L480）→`Actor`（L483）→Hash（L486）→Cursor（L490）→`validateFundsControlState`（L493，`ConfigHash==MarketsConfigHash`，失败 `ErrInvalidState`）→flags 必须 `{false,false}`（L496）→`ControlVersion!=MaxUint64`（L499）→payload `FundsModePrepared{ControlVersion+1, ExpectedPrevious:{false,false}, New:{true,false}, ConfigHash, Reason, Actor}`（L505-512）；`ResultKind=FUNDS_MODE_PREPARED`、`ManagementResult{ControlVersion, ConfigHash, FundsModeEnabled:true, FundsTradingEnabled:false}`、空 Changes | 成功测试断言 payload/Result/空 Changes、ApplyBatch 后 Control 四字段与 ConfigHash 一致；业务测试覆盖空 Reason、非法 Actor、已 prepare、已 activate 后 prepare、ControlVersion=MaxUint64、ConfigHash 不匹配；Apply `applyFundsModePrepared` 校验 flags/ControlVersion/ConfigHash 与 Planner 输出一致 | 一致 |
| `PlanActivateFundsTrading`（`ACTIVATE_FUNDS_TRADING`） | L527-582：`CreatedAt`→Meta `AccountID==0`（L534）→`Reason!=""`（L537）→`Actor`（L540）→Hash（L543）→Cursor（L547）→`validateFundsControlState`（L550）→flags 必须 `{true,false}`（L553）→`ControlVersion!=MaxUint64`（L556）→payload `FundsTradingActivated{ControlVersion+1, ExpectedPrevious:{true,false}, New:{true,true}, ConfigHash, Reason, Actor}`（L562-569）；`ResultKind=FUNDS_TRADING_ACTIVATED`、`ManagementResult{ControlVersion, ConfigHash, fundsModeEnabled:true, fundsTradingEnabled:true}`、空 Changes | 成功测试断言 payload/Result/空 Changes、ApplyBatch 后 Control 四字段；业务测试覆盖空 Reason、非法 Actor、未 prepare 直接 activate、重复 activate、ControlVersion=MaxUint64、ConfigHash 不匹配；Apply `applyFundsTradingActivated` 语义一致 | 一致 |
| `PlanSimulatedCredit`（`SIMULATED_CREDIT`） | L605-721：`CreatedAt`→Meta（必填/等于目标）→`ledger.ValidAssetID`（L615，`ErrInvalidCommandMeta`）→`Amount>0`（L618）→Hash（L621）→Cursor（L625）→`FirstCreditID==NextCreditID`、`FirstJournalID==NextJournalID`（L628-635）→Credit/Journal 非 0/Max 范围检查（L636-641，防御分支覆盖见 MINOR-P1-01）→`FirstEventSequence!=MaxUint64`（L642）→`FundsModeEnabled`（L645，`ErrFundsModeDisabled`）→目标账户存在且 `USER+ACTIVE`（L648-654）→资产存在且 `ACTIVE`（L655-661）→`selectActiveSystemAccount`（L662）→升序去重 Changes（L666-669）→事件①/②（L670-709）→`ManagementResult{CreditID, JournalID, AccountID, AssetID, Amount}`（L715-718）；`ResultKind=CREDIT_APPLIED`；消耗 Credit/Journal（由 Apply 推进） | 成功测试（含第二次连续 Credit 使用 NextCreditID/NextJournalID=2）断言两事件 payload 逐字段、Changes `[1,2]` 升序、ApplyBatch 后用户 Available=1250、系统 `EXTERNAL_CLEARING DebitTotal=1000`、Credits/Journals/JournalSources、无 Reservation/Entry、Cursors Credit/Journal=3/3 与 LastApplied 推进；业务测试覆盖 Amount=0/-1/-1000、FundsMode 未开启、账户不存在、SYSTEM 目标账户、冻结 USER、资产不存在/非 ACTIVE、用户/系统 Sequence 溢出、无 SYSTEM/仅冻结 SYSTEM/多 SYSTEM 最小/最小冻结改选/用户 ID 小于系统 ID/200 次确定性；Apply `applySimulatedCreditBatch`/`validateSimulatedCreditJournal` 全项校验通过 | 一致 |

---

## 6. P1-D2 / P1-D3 报告一致性与诚实性核对

| 核对项 | 报告声明 | 独立核实结果 | 判定 |
|---|---|---|---|
| 交付文件与哈希 | P1-D3 记录 4 个代码/测试文件 SHA-256 与 `git diff --binary \| sha256sum` | 4 个 SHA-256 与指纹均逐字符一致；P1-D2 描述与源码实现逐项核对无实质偏差 | 一致 |
| 范围声明 | 仅改白名单 4 文件 + 2 报告；既有 WIP 保持；无 Git 写操作 | `find` 当日 mtime、`git diff --stat` 增量（+41/-0）、状态清单与报告一致（Manifest 10:36:28 的 P1-D4 登记另见 INFO-P1-03） | 一致 |
| 测试命令与结果 | `go test -count=1 ./...`、`-race -count=1`、`go vet`、`go test -cover`、`git diff --check`、定向测试全部通过 | 本次全部独立复跑通过；包级通过状态一致；耗时属正常波动（代码哈希未变） | 一致 |
| 覆盖率 | matching 87.2%、ledger 65.3%；Planner 298/316=94.3%；ValidAssetID 100%；各函数覆盖率列表 | 独立 coverprofile 统计 **完全一致**（含各函数百分比）；未覆盖块位于防御性/不可达分支及 L636-641（MINOR-P1-01） | 一致 |
| 测试覆盖声明 | V2 §4.4 所列项均已覆盖（7 类成功/拒绝、CreatedAt -1/0、Meta/Hash、Cursor、业务前置、AssetID 正反例、SYSTEM 无/USER/FROZEN/单/多/最小冻结/≥100 次、Pure、Apply 对齐、nil state） | 逐项核对测试函数与断言，均存在且有效；重复次数为 200（≥100）；无跳过/随机/睡眠/伪造；所有正向 Batch 真实经 `ledger.ApplyBatch`（`matching/management_planner_test.go:85,427,1042,1559,1582,1606,1629,1705`） | 一致 |
| 诚实标注未覆盖项 | 标注 P2～P6、Engine/HTTP/Recovery、FZ-01～FZ-11、SIGKILL、真实断电、仓库外调用方、P2 错误映射为 `NOT COVERED`/`UNKNOWN`；Commit 字段 `UNVERIFIED_DUE_TO_NO_COMMIT` | 报告 §7/§6 均如实标注，无范围外完成/验收声明；P1-D2 明确“不构成用户验收、P1-D4/P1-D5 待执行” | 一致 |
| 声称未改代码/未执行项 | 未执行 FZ 目标测试/SIGKILL/真实断电；未执行 Git 写操作 | 现场无 FZ/新增 engine 测试文件；本次只读确认无矛盾 | 一致 |

---

## 7. 问题清单

> 严重程度：`BLOCKER` / `MAJOR` / `MINOR` / `INFO`。本次 **0 项 BLOCKER、0 项 MAJOR、1 项 MINOR、3 项 INFO**；均为非阻塞，不影响 P1 实施审查 `PASS`。

| 编号 | 严重程度 | 问题 | 证据 | 影响 | 建议 |
|---|---|---|---|---|---|
| **IR-P1-MINOR-01** | MINOR | **`SIMULATED_CREDIT` 的 CreditID/JournalID 上界溢出防御分支未被直接测试**：`PlanSimulatedCredit` 在 `FirstCreditID/FirstJournalID == 0 || == math.MaxUint64` 时返回 `ErrCursorMismatch`，但测试仅传入与默认 `NextCreditID/NextJournalID=1` 不等的值，实际先被“等于 Next*ID”检查拒绝；coverprofile 显示 L636-638 与 L639-641 两个块未覆盖。 | `matching/management_planner.go:628-641`；`matching/management_planner_test.go:1216-1236`（`firstCreditID`/`firstJournalID` 值集合 `{0, next-1, next+1, MaxUint64}`，在 `next=1` 时 0 重复且 Max 与 Next 不等）；本次 coverprofile 输出 `636.65,638.3`、`639.67,641.3` count=0；`ledger/cursor.go:40-95` 在 `NextCreditID=MaxUint64` 且存在 `MaxUint64-1` 实体时可通过状态校验。 | 当前代码守卫存在且正确（纵深防御，Apply `checkCursorIDs` 同语义）；未覆盖仅为极端合成状态下的防御分支，不影响已测合同行为或 P1 验收；但 V2 §4.2/§4.4 明确要求 Credit/Journal ID “>=1 且非溢出”，测试证据不完整。 | 在后续 P2 补充或独立小修中增加定向测试：构造 `NextCreditID/NextJournalID` 为 `MaxUint64` 的一致状态（含 ID=`MaxUint64-1` 的 Credit/Journal 或等价单元夹具），断言 Planner 返回 `ErrCursorMismatch` 且零 Batch/状态不变；若不愿构造该状态，可在设计/实现报告中明确该分支为不可达防御并记录。 |
| **IR-P1-INFO-01** | INFO | **`PlanCreateAccount` 存在不可达防御分支且 sentinel 与元数据检查不一致**：`if in.AccountID == 0` 返回 `ledger.ErrInvalidBatch`，但 `validateManagementCommandMeta(..., true, in.AccountID)` 已要求 `Meta.AccountID>=1 == in.AccountID`，因此该分支在任何调用下不可达；`TestStage36ManagementPlannerBusinessPreconditions/create_account` 中 `AccountID=0` 用例实际由 Meta 检查返回 `ErrInvalidCommandMeta`（与 Manifest 澄清一致）。 | `matching/management_planner.go:106-119,273,276-278`；`matching/management_planner_test.go:1252-1255`；coverprofile L276-278 未覆盖。 | 无行为影响；当前对外语义符合澄清（`ErrInvalidCommandMeta`），仅代码整洁性/可读性；报告中“未覆盖主要为防御性分支”的描述基本准确但未精确列举此分支。 | 后续代码整理时删除该死分支或统一返回 `ErrInvalidCommandMeta`；不建议因此阻塞 P1。 |
| **IR-P1-INFO-02** | INFO | **验证顺序与 V2 §4.1 文字“先调用 `validateBaseCursorInputs`”存在表述差异**：实现顺序为 `CreatedAt → Meta → 业务字段格式/枚举 → RequestHash → validateBaseCursorInputs → 业务存在性/状态前置`；RequestHash 校验在 Cursor 校验之前，业务格式校验也在 Cursor 之前。 | `matching/management_planner.go:270-288`、`:309-333`、`:371-389`、`:410-434`、`:474-492`、`:531-549`、`:609-627`；V2 第 293 行。 | 所有失败路径均为纯确定性错误、零 Batch、状态不变，`errors.Is` 语义与测试合同不受影响；仅当输入同时违反 Hash 与 Cursor 时返回错误优先级与文字顺序不同，V2 未规定多重错误优先级。 | 无需修改代码；后续设计/文档可明确“除 `CreatedAt` 与元数据外，各纯校验顺序不构成合同”，避免实现/Reference 对多重错误的优先级分歧。 |
| **IR-P1-INFO-03** | INFO | **Manifest 在 P1 报告之后被修改（范围可追溯性）**：`docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md` mtime 10:36:28，晚于 P1-D3（10:36:12）与代码（10:31:45～10:34:38），内容为 P1-D1～D3 `VERIFIED`、P1-D4 `IN_PROGRESS`；该文件位于 P1 禁止列表。 | `stat` mtime 与文件 §8（第 130-139 行）；`find -newermt '2026-12-23 00:00:00'` 清单；`git status` 显示 Manifest 为未跟踪（既有文档）。 | 与 P1 实施窗口不重叠，内容属 P1-D4 启动/状态登记（Maintainer/team-lead 工作流），非 P1 代码改动；但仅凭工作区无法确认修改作者/授权人，影响范围审计的可追溯性，不影响代码/测试结论。 | Maintainer/team-lead 在后续状态记录中确认该 Manifest 更新归属与授权；P1 实施审查不将 Manifest/决策/设计/既有文档改动归因于 Implementer。 |

---

## 8. 测试与未覆盖项分类

### 8.1 P1 范围测试状态

| 项目 | 状态 | 证据/说明 |
|---|---|---|
| 7 类 Planner 成功路径、Batch/Event/IdempotencyResult/ManagementResult/AccountVersionChanges 逐字段、真实 `ApplyBatch` 与状态断言 | **PASS** | `TestStage36PlanManagementCommands` 7 子测试 + `assertManagementBatchEnvelope` + `applyAndCheckManagementIdempotency`；本次定向复跑通过 |
| 7 类 `CreatedAt=-1` 拒绝、`CreatedAt=0` 合法并 Apply（状态不变/确定性） | **PASS** | `TestStage36ManagementPlanRejectsNegativeCreatedAt` 7 子测试；本次通过 |
| 零 Hash/错配 Hash/错误 Scope/Meta.AccountID 规则/可见 ASCII 边界 | **PASS** | `TestStage36ManagementPlannerMetaAndHashValidation` 7 子测试；本次通过 |
| Cursor 偏移/0/Max/耗尽/状态不一致、Credit/Journal ID 偏移、两事件溢出保护 | **PASS（含 1 项测试缺口，见 MINOR-01）** | `TestStage36ManagementPlannerCursorValidation` 7 类 + credit 额外子测试；本次通过；`NextCreditID/NextJournalID==MaxUint64` 分支未直接测试 |
| 7 类业务前置失败（重复/缺失/枚举/状态/Reason/Actor/Scale/Funds/ConfigHash/Amount/账户类型/资产状态/Sequence 溢出） | **PASS** | `TestStage36ManagementPlannerBusinessPreconditions` 7 子测试；本次通过 |
| `SIMULATED_CREDIT` 系统账户选择（无/仅 USER/仅 FROZEN/单/多取最小/最小冻结改选/ID 排序/200 次确定性） | **PASS** | `TestStage36SimulatedCreditPlannerDeterministicSystemAccount` 7 子测试；本次通过 |
| AssetID 正反例、Planner 拒绝与 `ledger.ValidAssetID`/`ApplyBatch` 一致性 | **PASS** | `TestStage36CreateAssetRejectsInvalidAssetID` 18 子测试 + `ledger/market_test.go TestValidAssetIDExported`；本次通过 |
| nil state、纯函数/确定性/不共享引用/无状态修改 | **PASS** | `TestManagementPlannerRejectsNilState`、`TestManagementPlannerPureAndIndependentBatches`；本次通过 |
| 既有基线回归（`go test ./...`、`-race`、`vet`、`git diff --check`） | **PASS** | 本次全部 exit 0；`ledger` 既有 `TestValidAssetID`、市场/Genesis 测试保持 PASS |
| 覆盖率观察值 | **PASS（非验收指标）** | matching 87.2%、ledger 65.3%、Planner 94.3%（298/316）、ValidAssetID 100%；与报告一致 |

### 8.2 未覆盖 / 范围外 / UNKNOWN

| 项目 | 状态 | 说明 |
|---|---|---|
| P2～P6（Engine 单写者/幂等运行时/管理内部 API、HTTP/Server 适配、严格 Recovery/Snapshot 生命周期、旧路径退场、FZ 最终证据） | **NOT COVERED** | 不在 P1 授权范围；未实现、未修改相关文件；P1 Planner 当前无生产调用方 |
| FZ-01～FZ-11 目标测试（含 FZ-06/FZ-07 相关 Planner 侧总检验、FZ-10 并发/崩溃） | **NOT COVERED** | P1 只提供管理 Planner 单元与内存 Apply 对齐；FZ 目标测试名未创建，未声称 PASS |
| SIGKILL 子进程、故障注入、固定种子 Reference、真实 syscall/OS 故障 | **NOT COVERED** | 未执行；按 V2 §9/§10 属后续阶段 |
| 真实断电 / 硬件缓存丢失语义 | **UNKNOWN** | 不可由当前测试证明；保持 `UNKNOWN` |
| 仓库外调用方对新增导出 API（7 类 Plan/Input、`ErrNoActiveSystemAccount`、`ValidAssetID`）的兼容性 | **UNKNOWN** | 仓库内 grep 确认除测试外无调用方；仓库外无法确认 |
| P2 Engine 对 Planner 错误（`ErrNoActiveSystemAccount`/`ErrInvalidCommandMeta` 等）的命令级拒绝映射、不写 WAL/不 fail-stop | **NOT COVERED / UNKNOWN** | 待 P2 实现与验证 |
| `NextCreditID/NextJournalID == MaxUint64` 时 `PlanSimulatedCredit` 的 `ErrCursorMismatch` 直接断言 | **NOT COVERED（缺陷级别：MINOR 测试缺口）** | 代码存在守卫；测试未构造该状态（IR-P1-MINOR-01） |

---

## 9. 独立性声明、限制与最终声明

### 9.1 独立性声明

- 本报告由独立 Reviewer agent（`reviewer-p1`）编写；该 agent 未参与 P1 实施、未参与 V2 设计或既有 Stage 3.6/整改实现/测试/报告编写、未参与此前设计审查，亦未受 Implementer/Maintainer/Designer 结论约束；所有结论均基于本次实际读取的源码、测试、报告、设计、规格、Git 状态与命令输出。
- 本报告仅创建/写入 `docs/stages/stage3/stage3-6/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_MANAGEMENT_PLANNER_V1.md`；未修改任何生产代码、测试代码、设计/实施/测试报告或其他文档；未执行 Git Commit/Push/Reset/Checkout/Stash 或任何索引写操作；未删除/覆盖任何既有文件。

### 9.2 限制与无法确认事项

1. **既有 WIP 归因**：工作区含大量既有未提交 WIP 与整改成果，`git diff --stat` 为累计口径；P1 加法改动依据 V2 基线差值（+41/-0 insertions）、当日 mtime 窗口、文件 SHA-256 与报告一致性综合判断。对 `ledger/market.go`/`ledger/market_test.go` 相对任务前基线的逐行归属，依据 P1-D2/P1-D3 说明、V2 基线记录与 +41/-0 增量推断，无法从 Git 历史直接分离（既有 WIP 未提交）。
2. **Manifest/决策作者归属**：Manifest 10:36:28 与决策记录 10:29:01 的修改作者/授权记录无法从文件系统单独确认；仅确认其时间与内容分别对应 P0 授权记录和 P1-D4 启动登记，且不在 P1 实施窗口内。
3. **对照范围**：本次完整阅读 P1 源码/测试、P1-D2/P1-D3、V2 §3～§4、§8.1/§8.3 与 §9 关键部分、Manifest §8、决策记录、`matching/planner.go` 公共校验部分、`ledger/apply.go`/`batch_validation.go`/`idempotency.go`/`journal.go`/`cursor.go`/`state.go`/`market.go` 与 `wal/schema.go` 相关结构；未逐行重读 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` 与 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` 全文，Schema 字段以 `wal/schema.go` 与 V2 §4.2 对照为准。
4. **审查深度**：未执行除上述 Go 测试/静态检查以外的运行时或故障注入验证；未对仓库外调用方、真实文件系统/断电行为作结论；未对历史 Stage 3.1～3.5 代码做重审。
5. **报告时间与结果**：本报告命令结果为本 Reviewer 2026-12-23 实际执行输出；测试耗时与 P1-D3 记录略有差异属正常环境波动，代码/测试文件 SHA-256 与工作区 diff 指纹与报告一致，未发现伪造或替换。

### 9.3 最终声明

1. 本报告是 `PE-S36-INT-P1-IR-001` Rev 1 的**独立实施审查报告**，对 P1 实施（`PE-S36-INT-P1` Rev 1：`matching/management_planner.go`、`matching/management_planner_test.go`、`ledger/market.go`、`ledger/market_test.go` 及 P1-D2/P1-D3 报告）给出 **`PASS`**：实现与已批准 V2 §4/§3.4 P1/§3.5 白名单、DEC-01～DEC-11 推荐方案及 Manifest §8 公共错误约定一致；测试真实有效、报告与实际一致；无范围越权/回归/伪造；遗留 1 项 MINOR（Credit/Journal ID 上界防御分支未直接测试）与 3 项 INFO（均为非阻塞）。
2. 本报告的结论**不等于**用户验收（P1-D5 仍由用户决定），**不构成** Commit、Push、合并、部署、修改规格/既有文档或任何 P2～P6 实施授权；P1 后续是否验收、是否授权 P2 由用户/Maintainer 按 Manifest §8 决定。
3. P2～P6、Engine/HTTP/Recovery/Snapshot 生命周期/旧路径退场、FZ-01～FZ-11 目标测试、SIGKILL/故障注入/固定种子 Reference 仍为 `NOT COVERED`；真实断电/硬件缓存丢失语义仍为 `UNKNOWN`；`MAJOR-08` 范围外文件保持现状；本报告未对其作完成或验收声明。
4. 本报告未修改任何代码、测试、设计/实施/测试报告或其他文档；仅新增本文件；未执行任何 Git 写操作。

---

## 附录：关键证据索引

- 被审查 P1 代码/测试：`matching/management_planner.go`（721 行；SHA-256 `2460d610…`）、`matching/management_planner_test.go`（1873 行；SHA-256 `d061590f…`）、`ledger/market.go`（L14-18 `ValidAssetID`；SHA-256 `8955fa14…`）、`ledger/market_test.go`（L98-130 `TestValidAssetIDExported`；SHA-256 `6079b224…`）
- P1 报告：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_MANAGEMENT_PLANNER_V1.md`（SHA-256 `8a0fb32b…`）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_MANAGEMENT_PLANNER_V1.md`（SHA-256 `5bc82378…`）
- 设计/审查/治理：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（§3.4/§3.5/§4/§8.1/§9）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V2.md`（`INT2-DR-MINOR-01`）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_DEC_APPROVAL_P1_AUTHORIZATION_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §8
- 权威规格/基线源码：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（§4/§5.1/§7/§8）、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、`matching/planner.go`（L14-167）、`ledger/apply.go`（L134-279、L311-558）、`ledger/batch_validation.go`（L11-87、L270-360、L423-466）、`ledger/idempotency.go`（L13-260、L314-487）、`ledger/journal.go`（L264-316）、`ledger/cursor.go`（L10-95）、`ledger/state.go`（L27-408）、`ledger/market.go`、`wal/schema.go`（L90-415）
- 本次实际命令与结果见 §2.2；逐项契约核对见 §4～§5；报告一致性见 §6；问题见 §7；未覆盖分类见 §8。
