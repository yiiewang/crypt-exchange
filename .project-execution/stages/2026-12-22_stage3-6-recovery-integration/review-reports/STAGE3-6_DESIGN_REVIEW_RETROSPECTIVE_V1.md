# STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md

> **RETROSPECTIVE DESIGN REVIEW（事后设计审查）**
>
> - **文档性质**：本文件是对 Stage 3.6 事后设计文档与既有未提交实现的**独立事后设计审查报告**，不是事前设计审查，也不是实施验收或提交批准。
> - **Task ID / Revision**：`PE-S36-DR-001` / `Rev 1`（仅对本版本输入有效；输入或范围变化须由 Maintainer 更新任务后重新审查）。
> - **审查主体 / 执行方式**：独立 Reviewer agent；未参与 Stage 3.6 设计或实施；仅执行只读检查与只读验证命令，仅创建本审查报告文件。本报告不修改任何生产代码、测试代码、设计文档或其他既有文件。
> - **审查对象**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`（Designer D2，Task ID `PE-S36-RD-001` / Rev 1）及 `/data/workspace/crypt-exchange` 当前未提交工作区。
> - **输入 Git 版本**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556`（`Implement Stage 3.5 funded orders, settlement, and matching planner`）；审查对象为 HEAD 之上的未提交脏工作区。
> - **审查日期**：2026-12-22。
> - **权威输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（含 ADR-022）、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md`。
> - **重要声明**：**本审查不追溯性授予原实施行为任何授权，不替代用户对现有实现的处理决定，不替代用户最终验收，也不构成 Commit、Push、合并或部署授权。**

---

## 1. 审查结论

**主结论：`CONDITIONAL PASS`（附条件通过，仅针对 D2 事后设计文档作为审查基线的可接受性）。**

具体含义：

1. `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md` 已显著标注 **RETROSPECTIVE DESIGN / 非事前设计声明 / 反向补写**，结构完整，绝大多数关于当前实现的陈述经本次独立源码、Diff 与命令核实属实；它没有把未实现的 Engine/HTTP/Recovery、幂等运行时、FZ-01～FZ-11 或现有工作区冒充为已完成。
2. 该文档可作为下一步用户决定（D4：保留 / 整改 / 回退）的审查基线，但需先修正本报告列出的**文档内部交叉引用/编号错误**，并补充一项设计遗漏风险：**新 `wal.OpenStrict` 使用数据 fd 锁，与旧 `wal.Open` 使用 `.lock` 文件的锁目标不一致，双轨并存时存在跨路径并发写风险**（见 `MAJOR-01`）。
3. **附带条件**：不得把本 `CONDITIONAL PASS` 解读为现有实现符合 Stage 3.6 规格、可验收、可 Commit 或可 Push；也不得把 D2 文档视为事前设计授权。
4. **既有 Stage 3.6 实现符合性结论：`FAIL`（未达到 Stage 3.6 规格目标态，不能验收/提交）**。独立核实确认存在 `BLOCKER-01`～`BLOCKER-06` 共 6 项阻断级问题，以及多项 `MAJOR` 整改项。

> 本审查只给出审查结论与建议；对现有实现最终选择“保留 / 整改 / 回退”属于用户决定（Manifest D4），本审查不代替该决定。

---

## 2. 审查范围、输入版本与证据方法

### 2.1 输入版本与审查对象

| 项目 | 独立核实结果 |
|---|---|
| 分支 / HEAD | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556` |
| 已跟踪工作区变更 | 20 个文件条目：18 个修改（`M`）+ 2 个删除（`D`：`orderbook/orderbook.go`、`orderbook/orderbook_test.go`） |
| 未跟踪文件（审查开始、创建本报告前） | 12 个：`docs/STAGE3_6_IMPLEMENTATION_SPEC.md`、`docs/STAGE3_6_RETROSPECTIVE_DESIGN.md`、`docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md`、`ledger/{batch_validation,batch_validation_test,cursor,idempotency,idempotency_test,snapshot,snapshot_test}.go`、`wal/{open_strict,open_strict_test}.go` |
| `git diff --stat` | 20 files changed, 663 insertions(+), 2098 deletions(-) |
| 被审查 D2 版本 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`（Task ID `PE-S36-RD-001` / Rev 1；文件顶部声明 `RETROSPECTIVE DESIGN`） |
| 审查报告路径 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md` |

说明：D2 文档 §11.2 记录的“创建前 31 项（18 M + 2 D + 11 未跟踪）、创建后 32 项”与本审查开始时实际 32 项（18 M + 2 D + 12 未跟踪，含 D2）一致；本报告创建后将增加本报告这一未跟踪文件，但本报告不修改其他文件。

### 2.2 审查方式与独立性

- 审查由独立 Reviewer agent 执行，未参与 D2 事后设计，也未参与既有源码/测试编写；未接受 Designer、Maintainer 或实施者的结论作为替代证据。
- 所有实现符合性结论均以本次读取的实际源码、实际 `git status` / `git diff` / `go test` / `go vet` 输出、以及权威规格为依据；D2 文档中的历史命令记录仅作为待核实对象的陈述，不当成本次已执行证据。
- 未执行任何 Git 写操作（无 Commit / Push / Reset / Checkout / Stash / 修改索引），未修改被审查对象，仅创建本文件。

### 2.3 本次实际执行命令与结果

以下命令由本次独立 Reviewer 在 `/data/workspace/crypt-exchange` 实际执行并观察到结果：

| 命令 | 实际结果 | 备注 |
|---|---|---|
| `git status --short` | 20 个已跟踪变更（18 `M` + 2 `D`）+ 12 个未跟踪文件 | 分支/HEAD 见 §2.1；未执行任何 Git 写命令 |
| `git rev-parse HEAD` / `git branch --show-current` | `dde668f5dc97990a0eec374cf320f4d44f5cf556` / `stage3-design` | 与 D2 输入版本一致 |
| `git diff --stat` | 20 files changed, 663 insertions(+), 2098 deletions(-) | 含 `orderbook/` 删除与 7 个文档修改 |
| `git diff --check` | PASS（无输出，exit 0） | 未发现空白错误 |
| `go test -count=1 ./...` | PASS：root、`domain`、`engine`、`ledger`、`matching`、`wal` 全部 `ok`，exit 0 | 实际执行；不含 FZ/故障注入/SIGKILL/断电测试 |
| `go vet ./...` | PASS（无输出，exit 0） | 实际执行 |
| `go test -race -count=1 ./ledger/ ./matching/ ./wal/` | PASS：三个包全部 `ok`，exit 0 | 实际执行 |
| `go test -race -count=1 ./...` | PASS：root、`domain`、`engine`、`ledger`、`matching`、`wal` 全部 `ok`，exit 0 | **本次审查补充执行**；D2 记录其未执行全量 race，这里仅作为本次审查证据 |
| `go test -cover -count=1 ./ledger/ ./matching/ ./wal/` | `ledger` 50.3%、`matching` 79.0%、`wal` 73.8%，exit 0 | 本次重新执行；与 D2 观察值一致；与 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md` 中旧值 54.5%/79.9% 不一致 |
| `grep -rn "TestStage36FZ\\|FZ-0\\|FZ-1" --include='*.go' .` | 无匹配 | FZ-01～FZ-11 目标测试不存在 |
| `grep -rn "OpenStrict\\|LoadSnapshotFile\\|SaveSnapshotFile\\|ApplyBatch(" --include='*.go' .`（排除 `_test.go`） | 仅有定义；`engine/persistence.go:140` 与 `engine/execution.go:211` 调用的是旧 `domain`/旧 Engine 的 `ApplyBatch`，不是 `ledger.ApplyBatch` | 证明 `wal.OpenStrict`、`ledger.LoadSnapshotFile`、`ledger.ApplyBatch` 无生产调用方 |
| `grep -rn "isLegacy\\|applyReservationBatch" ledger/*.go` | 无匹配 | 3.4 旧分支函数已从 `ledger` 移除 |
| `grep -rn "plan-%d" --include='*.go' .` | 无匹配 | Planner 不再伪造 `plan-%d` Key |
| `grep -rn "orderbook" --include='*.go' .` | 无对被删除 `orderbook` 包的 import；`main.go` 仅 `OrderbookRep` DTO；`ledger/orderbook.go` 等为 ledger 内部投影 | `go test ./...` PASS 佐证删除无编译依赖残留 |

未执行、未声称执行：FZ-01～FZ-11 目标测试、SIGKILL 子进程测试、故障注入测试、真实断电/硬件缓存丢失测试、固定种子随机模型测试、人工/独立实施验收、任何 Git 写操作。

---

## 3. D2 事后设计文档完整性、合理性评估

### 3.1 满足事后设计要求的部分（已核实）

1. **显著标记与性质声明**：D2 顶部明确标记 `RETROSPECTIVE DESIGN（事后设计 / 反向补写）`，声明非事前设计、不追授授权、不伪造审批/时间线/测试结果。
2. **任务与版本信息**：写明 Task ID `PE-S36-RD-001` / Rev 1、补写日期、输入 Git 版本、授权依据与范围限制。
3. **事实/推断/UNKNOWN 区分**：§1.3 定义可复核事实、历史记录转述与 UNKNOWN；对“既有未提交实现的最初作者与时间线”“缺失事前设计授权/审查记录”“真实断电语义”“用户处理决定”等保持 UNKNOWN。
4. **补写原因与流程偏离记录**：明确说明 Stage 3.6 未按 `Design → Maintainer 交接 → Design Review → 用户实施授权 → Implementation → Independent Implementation Review` 流程执行，且未把补写文档当作合规化追授。
5. **设计内容覆盖**：目标/非目标/范围、当前架构与模块职责、数据结构与不变量、状态转换/提交/恢复/错误/并发、与权威规格逐项矩阵、测试设计对照、风险/偏差/整改项、验收标准、用户决策选项与回滚边界、交付清单与证据索引均存在。
6. **事实准确性（抽查核实）**：
   - D2 关于 `wal.OpenStrict`、`wal.AppendExpected`、`ledger.ApplyBatch`、`Cursors`、`IdempotencyIndex`、`RequestHash`、`CXS3` Snapshot、`matching` Planner 的描述与本次源码读取基本一致；
   - D2 关于“Engine/HTTP/Recovery 未迁移、仍使用 `domain.StateStore` + `wal.Open` + 旧 `CXSN`”的 B-01/B-03 结论经源码核实属实；
   - D2 关于 `clientOrderId` 仅 Planner 校验、Snapshot `expectedMarkets=nil`/`expectedMax=0` 可跳过的 R-02/R-03 结论经源码核实属实；
   - D2 关于旧 Reservation 拒绝测试未触达目标分支的 R-07 结论经测试源码核实属实；
   - D2 关于 FZ-01～FZ-11 无目标测试的结论经全仓 grep 核实属实。
7. **未越界声明**：D2 明确其不修改代码/其他文档、不构成 Commit/Push/部署或验收；本次检查 D2 实际未修改其他文件（仅新增其自身未跟踪文档与 Manifest 记录差异，详见 §5）。

### 3.2 D2 文档自身的问题

D2 存在若干**不影响主体结论、但影响可读性与审查追溯的缺陷**，详见问题清单 `MINOR-01`、`MINOR-02`：

- 引用不存在的 `§9.3`（实际流程偏离与范围越界在 `§8.3`，`§9` 只有 `§9.1`/`§9.2`）；
- 将 R 编号映射错位（例如把 `clientOrderId` 记为 `§9.2 R-06`，实际风险表在 `§8.2` 且为 `R-02`；把 Snapshot fail-open 记为 `R-05`，实际为 `R-03`；把旧 Reservation 测试弱点记为 `R-09`，实际为 `R-07`；把临时文件风险记为 `R-11`，实际为 `R-09`）；
- `§6` 矩阵中把执行命令指向 `§8.3`（实际命令表在 `§7.4`），把 FZ 表指向 `§8.2`（实际在 `§7.2`）；
- 顶部/§2.3 对未跟踪文件数量的“11”未注明是创建 D2 前的时点；创建 D2 后当前为 12（含 D2），建议明确时点口径；
- 部分矩阵状态 `符合` 是“对应低层子项符合”而非“Stage 3.6 整体符合”，需要读者结合行内说明与定义理解，避免把 `ApplyBatch 接线` 的 `符合` 误读为 Engine 已完成接线。

### 3.3 D2 设计遗漏的独立发现

本次独立检查发现 D2 未识别的关键风险：**`wal.OpenStrict` 与旧 `wal.Open` 的排他锁目标不同**（见 `MAJOR-01`）。D2 §5.5 声称“同进程并发打开同一 WAL 会因 flock 失败返回 `ErrLocked`”，该结论仅在两次调用都使用 `OpenStrict`（都锁数据 fd）时成立；旧 `Open` 锁的是 `<path>.lock` 文件，`OpenStrict` 锁的是 WAL 数据 fd 本身。当前工作区正处于双轨并存阶段，因此这是设计文档需要补充记录与验收的架构风险。

---

## 4. 既有实现符合性逐项核对

状态定义：`符合` = 本次独立核实该子项主体与规格/事后设计描述一致；`部分符合` = 主体存在但存在未关闭缺口/偏差；`未实现` = 代码不存在或未接入；`偏差` = 实现方向/契约与规格不一致；`未验收` = 无目标验收证据。

| 规格/设计要求 | 独立核实事实 | 判定 | 关键证据 |
|---|---|---|---|
| `ledger.Cursors` 字段、初始化、推进、静态 `Next*ID == max+1`、溢出拒绝 | `Cursors` 结构、`NewCursors`、`ValidateState`、`AdvanceCursors` 存在；`finishApply` 按批内事件 ID 连续性校验并推进；测试通过；但 Planner 不读取 Cursors，ID/序列由输入显式提供 | 部分符合 | `ledger/cursor.go:10-130`、`ledger/batch_validation.go:291-395`、`ledger/apply.go:12-82`、`ledger/idempotency_test.go:59-75` |
| `IdempotencyIndex` 数据结构、字段约束、永久保留、容量上限、Apply 写入与 Snapshot 保留 | 结构、`ValidVisibleASCII`、10 类 `RequestHash`、Index 写入、重复 Key 拒绝、`MaxIdempotencyEntries`/`ErrResourceLimit`、Snapshot 编解码均存在；`ExpiresAt` 必须 nil、`RetentionPolicy == permanent`；但无 Engine Lookup/冲突回放/并发同 Key 单次 WAL 语义 | 部分符合 | `ledger/idempotency.go:22-56,319-388`、`ledger/batch_validation.go:70-79`、`ledger/apply.go:352-395`、`ledger/snapshot.go:1136-1144` |
| `RequestHash` 规范化编码与固定向量 | 10 命令函数实现；`TestRequestHashVectors` 的 V1/V2 摘要实际 PASS；其余 8 命令无固定向量/直接测试 | 符合（编码层）；覆盖不足 | `ledger/idempotency.go:76-189`、`ledger/idempotency_test.go:9-24` |
| `MarketBinding` 结构校验、`MarketsConfigHash`、`NewGenesisState`、`Control.ConfigHash`、`ValidateMarketsConfig` | 实现存在，两个 ConfigHash 向量与 Genesis 测试 PASS；但 `NewGenesisState` 使用可变参数默认上限、允许零市场，`Snapshot` 要求市场非空；`AddMarket` 仍可在任意状态调用 | 部分符合 | `ledger/idempotency.go:191-282`、`ledger/market.go:105-121`、`ledger/snapshot.go:1018-1020`、`ledger/order.go:147-158` |
| `ApplyBatch` 信封/幂等结果/事件范围/结果与事件匹配/新 Key 唯一/容量检查 | `validateApplyEnvelope`、`validateResultAgainstEvents`、`validateBatchEvents`、`finishApply` 存在；`Apply` 只在 Clone 上修改，失败不改 current；已有 Key 一律拒绝（无 Replay 分支）；旧分支删除 | 部分符合 | `ledger/apply.go:12-82,84-108`、`ledger/batch_validation.go:11-289,352-395`、`ledger/batch_validation_test.go` |
| `Cursors`/ID 消耗规则：OrderRejected 仅 OrderID、CANCEL 沿用既有 OrderID、SIMULATED_CREDIT `SourceID == CreditID`、管理命令不消耗 ID | `collectConsumedIDs` 只统计 OrderAccepted/OrderRejected、ReservationCreated、TradeExecuted、JournalPosted、SimulatedCreditApplied；`validateResultAgainstEvents` 从 OrderCanceled/OrderRejected 取结果 OrderID；`applySimulatedCreditBatch` 强制 `SourceID == CreditID`、`SourceOrdinal == 1`；测试覆盖游标连续性、SourceID 单元用例 | 符合（已有代码路径）；覆盖不完整 | `ledger/batch_validation.go:86-185,291-395`、`ledger/apply.go:134-275`、`ledger/batch_validation_test.go:10-48,124-135` |
| PlacementSeq 仅 `OrderOpened` 递增、Apply 校验、Snapshot 保存 | `applyOrderOpened` 校验 `p.PlacementSeq == working.LastPlacementSeq+1` 并推进；`validateTradingInvariants` 检查 `LastPlacementSeq == max`；Snapshot 编解码字段存在；Planner 仍按输入/状态写 `OrderOpened` 事件，不读 Cursors | 部分符合 | `ledger/order.go:496-524`、`ledger/order.go:147-176`、`ledger/snapshot.go:566,1131-1135`、`matching/planner.go:765-773` |
| `CXS3` Snapshot 格式、严格 JSON 解码、字段/排序/空数组、CRC/长度、旧 `CXSN` 拒绝、原子保存加载 | 16B 头、64MiB 上限、Token 级 `json.Decoder UseNumber`、重复 key/尾随 token/非法数字/未知字段校验、全量 DTO 编解码、CRC、临时文件+Sync+Rename+目录 Sync 均存在；测试 round-trip 与拒绝用例 PASS；但 `expectedMarkets == nil` / `expectedMax == 0` 跳过配置校验；`LoadSnapshotFile` 先 `os.ReadFile` 再判大小；无 WAL 记录边界校验；`SaveSnapshotFile` 无生命周期锁 | 部分符合 | `ledger/snapshot.go:301-668,709-925,976-1179,2489-2593`、`ledger/snapshot_test.go:86-260` |
| Snapshot 与 WAL 边界/恢复联动（`SnapshotWALSequence` 对应真实记录 S、前缀连续、增量首条 S+1、Full Replay 对比） | 仅有 snapshot 自身 `snapshotWalSequence == cursors.lastAppliedWALSequence` 与 `>=1` 校验；无 WAL 记录 S 的 `CommandSequence`/末尾 `EventSequence` 对比，无恢复编排，无 Full Replay；`LoadSnapshotFile` 无生产调用方 | 未实现 | `ledger/snapshot.go:976-1179`、`wal/open_strict.go:159-183`、`engine/persistence.go:49,98-152` |
| `wal.OpenStrict` 目录只读预检、同 fd 排他锁、同 fd 严格全前缀扫描、残尾不截断、错误分类、保持锁追加 | `OpenStrict` 实现上述主流程：目录白名单、旧/未知 snapshot magic 检查、同 fd flock、inode 校验、严格扫描、同 fd seek 追加；测试 fresh/reopen、未知条目、CXSN snapshot、残尾不截断 PASS；但**不是唯一入口**，旧 `wal.Open` 仍被 Engine 调用；仅 magic 检查 Snapshot；错误分类把严格 payload 错误默认归入 `ErrLegacyWALFormat`；新建 WAL 后锁/目录同步失败未清理；与旧 `Open` 锁目标不同 | 部分符合 | `wal/open_strict.go:30-197`、`wal/wal.go:429-629`、`wal/open_strict_test.go:42-155`、`engine/persistence.go:49` |
| `AppendExpected(expected, batch)` 锁内 expected 校验、严格编码、fsync、失败置 failed | 实现存在且 `append_expected_test.go` 通过；严格写路径与旧 `Append` 并存；`scanStrictFile` 仍保留 `allowTruncate` 参数与截断分支（当前调用均传 false，但属未来误用风险） | 符合（API 层）；未接入 Engine | `wal/wal.go:192-263,526-625`、`wal/append_expected_test.go` |
| 3.4 两事件 Reservation 兼容分支移除 | `ledger/apply.go` 中 `isLegacyReservationBatch`/`applyReservationBatch` 已删除；`applyFundedOrderBatch` 白名单不含旧两事件载体；但新增/替换的两个拒绝测试的 Batch 缺少 `IdempotencyKey`/`IdempotencyResult`，在信封校验阶段即失败，未证明事件白名单拒绝路径 | 部分符合 | `ledger/apply.go` diff（旧函数删除）、`ledger/apply_test.go:668-723`、`ledger/reservation_test.go:10-46` |
| `matching` Planner 订单三命令幂等元数据、真实结果、废 `plan-%d`、CANCEL 账户校验、`clientOrderId` 约束 | `PlaceInput`/`CancelInput` 增加 `ClientID`/`IdempotencyKey`/`RequestHash`；`buildBatch` 写真实元数据/Result/ResponseSummary/非 nil MatchesSummary；`PlanCancel` 要求 `AccountID != 0` 且匹配订单账户；Planner 校验 `clientOrderId`；但仍自动回填零 Hash、不校验传入非零 Hash 与字段一致性、不读 Cursors；无管理/模拟入账/资金模式 Planner | 部分符合 / 偏差 | `matching/planner.go:13-60,240-345,778-890`、`matching/planner_test.go:171-215` |
| Engine 在线状态切换为 `*ledger.StateStore`、单写者 Lookup→Planner→Apply→AppendExpected→核对→原子发布、fail-stop、查询只读快照 | `engine/` 未修改：仍使用 `domain.StateStore`、`domain.EventBatch`、`wal.Open`、旧 `Append(domain.EventBatch)`、旧 `CXSN` Snapshot；`ledger.ApplyBatch`/`wal.OpenStrict`/`ledger.LoadSnapshotFile` 无生产调用方 | 未实现 | `engine/persistence.go:16,49,98-152`、`engine/execution.go`、`engine/snapshot.go:22`、`main.go:12-13,53,163-165` |
| HTTP/Server 适配：`accountId`/`clientOrderId`/`X-Account-ID`/`Idempotency-Key`/`X-Client-ID`/`X-Request-ID`、400 校验、新 Engine/精度 | `main.go`/`server.go` 未修改，无新字段/新头/400 前置校验；仍绑定旧 Engine/domain 模型 | 未实现 | `main.go`、`server.go`、`git status --short`（两者不在变更列表） |
| Snapshot 生命周期锁 `lifecycleMu`/`closing`、Close 等待进行中 Snapshot、等待中 SaveSnapshot 返回 closed、重写旧 Close 语义断言 | 无 `lifecycleMu`/`closing`；`SaveSnapshotFile` 无互斥/线性化；`engine/snapshot.go:172` 仍用 `snapshotMu`；`engine/snapshot_stage236c_c9_test.go:294-305` 仍测试“Close 不等待 SaveSnapshot” | 未实现 | `ledger/snapshot.go:2531-2574`、`engine/snapshot.go:172`、`engine/snapshot_stage236c_c9_test.go:294-305` |
| 启动 Recovery 编排（Snapshot+Incremental 或 WAL Full Replay、损坏/越界拒绝启动、旧数据不迁移/不修改） | 上述函数各自存在但没有生产调用方；无 Agent/Engine Recovery 编排；旧 `wal.Open` 仍含 `scanFile` 截断路径与旧 `CXSN` 加载；新旧路径并存 | 未实现/部分符合 | `wal/open_strict.go`、`ledger/snapshot.go:2584-2593`、`engine/persistence.go:49,121-165`、`wal/wal.go:71-140,429-524` |
| FZ-01～FZ-11 目标测试与最终验收证据 | 全仓不存在 `TestStage36FZ*`；`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` FZ 表仍 `NOT COVERED`；无 SIGKILL/故障注入/固定种子模型测试 | 未实现 | grep 无匹配；`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` FZ 表 |

---

## 5. 流程偏离、缺失产物与越权改动核实

### 5.1 流程偏离事实

经 D2、Manifest 与工作区核实，以下事实成立：

1. 工作区在 `dde668f` 之上存在大量未提交 Stage 3.6 相关实现/测试/文档改动；D2/Manifest 记录的“实施前缺少独立设计文档、独立设计审查与分阶段明确事前授权”与可观察材料一致；但既有未提交代码的**最初作者、具体完成时间线与当时授权依据**无法从仓库内容验证，属 `UNKNOWN`。
2. 当前 D2 是事后补写设计，不是事前冻结设计；本审查（D3）是事后设计审查，不是事前设计审查；两者都不能追溯性合法化此前实施行为。
3. 工作区无 Stage 3.6 Commit，当前仍在未提交状态；D2/Manifest 对此的陈述与实际 `git status` 一致。
4. Manifest 的 D2/D3 状态表尚未同步更新：D2 文件已实际存在但 Manifest 仍写 `IN_PROGRESS`，D3 在 Manifest 仍写 `NOT_CREATED`（本报告生成后应更新，但不属于本审查权限）；D4/D5 尚未创建。

### 5.2 缺失阶段与产物核实

| 流程阶段/产物 | 实际核实 | 状态 |
|---|---|---|
| 事前独立设计文档、独立设计审查、分阶段实施授权 | 仓库无 Stage 3.6 事前设计/审查/授权记录可验证；D2 仅事后补写 | 缺失（历史，`UNKNOWN` 具体时间线） |
| D1 现状调查与流程偏离记录 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §1（Manifest 自述 SUBMITTED） | 文档存在；其状态表需同步 |
| D2 事后设计文档 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md` 实际存在、可读 | 已交付（本审查对象） |
| D3 独立设计审查报告 | 本文件 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md` | 本次交付 |
| D4 用户对现有实现处理方式决定 | 未创建；等待用户决定 | 未创建 |
| D5 整改/实施审查/验收/基线记录 | 未创建 | 未创建 |
| 既有 Stage 3.6 完整实现（Engine/HTTP/Recovery/管理 Planner/旧路径退场） | 未实现（`BLOCKER-01`～`BLOCKER-06`） | 未实现 |
| FZ-01～FZ-11 目标测试与最终验证证据 | 无目标测试/无逐项证据 | 缺失 / `NOT COVERED` |

### 5.3 文件范围偏差与疑似越权改动

相对 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` §3.2 明确不在范围（`不修改 README.md、CHANGELOG.md（除非单独授权）`）与 §8 文件清单，本次 `git diff --stat` / `git status --short` 核实到以下范围外或清单外改动：

| 文件/变更 | 核实事实 | 授权状态 | 本审查判断 |
|---|---|---|---|
| `CHANGELOG.md` | 已修改，加入 Stage 3.6 多条“Added/Removed”描述 | 规格明确“除非单独授权”；可审材料中未见该单独授权 | 越权/范围偏差，待用户确认（`MAJOR-08`） |
| `AGENTS.md` | 已修改：取消“无独立审查者/单一 agent”限制、仓库根路径改为 `/data/workspace/crypt-exchange`、阶段授权规则修订等 | 部分条目与 2026-12-22 治理调整记录相关；但不属于规格 §8 文件清单 | 治理范围偏差，需确认授权范围 |
| `Makefile` | 删除占位 `curl` 目标（4 行） | 规格 §8 未列出；无单独授权证据 | 范围外清理，待确认 |
| `orderbook/orderbook.go`、`orderbook/orderbook_test.go` | 已删除（384 + 488 行）；全仓无该包 import，测试 PASS | 规格 §8 未列出；无单独授权证据 | 范围外删除，待确认（与清理说明一致但需用户确认） |
| `.project-execution/architecture/ARCHITECTURE_DECISIONS.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md` | 已修改（ADR-020/ADR-022、FZ/严格打开规则、状态记录等） | 治理/规格同步可能属本轮授权，但不在 §8 文件清单；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md` 仍有矛盾 | 需确认范围并修正文档矛盾 |
| `docs/STAGE3_6_IMPLEMENTATION_SPEC.md` | 未跟踪新增文件（审查输入，非本次修改） | 作为补救阶段输入；创建时间线 `UNKNOWN` | 保留为审查输入；时间线不可考 |
| `README.md` | 未修改 | 符合规格 §3.2 范围外约束 | 无偏差 |
| `ledger/market.go` | 规格 §8 预期承载 Genesis/Market 校验变更，但实际未修改；相关新逻辑放在 `ledger/idempotency.go` | 属实现放置偏差，不是越权 | 功能已实现但文件放置与规格清单不一致，需在设计/实施审查说明 |
| `engine/*`、`main.go`、`server.go`、`wal/schema.go` | 规格 §8 预期变更，但完全未修改 | 属于未实现（非越权） | 功能缺失（`BLOCKER-01` 等） |

结论：存在明确的**范围外文件改动与未证实的单独授权**（尤其 `CHANGELOG.md`、`orderbook/` 删除、`Makefile`、`AGENTS.md`、部分 `docs/*`）。是否保留或回退必须由用户决定；本审查不修改这些文件，也不替用户追认。

---

## 6. 问题清单

| 编号 | 严重程度 | 问题 | 证据 | 影响 | 建议动作 |
|---|---|---|---|---|---|
| **BLOCKER-01** | BLOCKER | **Engine/HTTP/Recovery 完全未迁移，Stage 3.6 核心目标未达成**：在线仍使用 `domain.StateStore`、`domain.EventBatch`、`wal.Open`、旧 `Append`、旧 `CXSN` Snapshot；`wal.OpenStrict`/`ledger.LoadSnapshotFile`/`ledger.ApplyBatch` 无生产调用方；`main.go`/`server.go` 无新契约 | `engine/persistence.go:16,49,98-152`、`engine/snapshot.go:22`、`main.go:12-13,53,163-165`、`git status --short`、grep 无调用方 | 当前不能宣称 Stage 3.6 完成或验收；新旧双轨并存违反规格 §5.2/§6.3/§6.4；在线行为与 Stage 3.6 目标不一致 | 保持暂停；由用户决定后另行授权迁移 Engine/HTTP/Recovery；在未完成前不得 Commit 为 Stage 3.6 完成 |
| **BLOCKER-02** | BLOCKER | **幂等运行时语义缺失**：无单写者上下文幂等 Lookup、同 Key/Hash 返回持久化原结果、Hash 冲突拒绝、`IdempotentReplay`；`ApplyBatch` 对已有 Key 一律拒绝；无并发同 Key 仅 1 条 WAL/1 次 Apply 实现 | `ledger/batch_validation.go:70-79`、`engine/` 未修改、规格 §4.2/§5.2、grep `IdempotentReplay`/Lookup 无实现 | 阻断 FZ-02/03/04、幂等重放、并发屏障与 Engine 提交协议验收 | 在 Engine 单写者循环中实现 Lookup/冲突判断/Replay 与并发测试；补同 Key 并发屏障测试 |
| **BLOCKER-03** | BLOCKER | **启动 Recovery 与严格打开未成为唯一路径**：`OpenStrict` 不是唯一入口，旧 `wal.Open`/`scanFile` 截断路径仍被 Engine 调用；`OpenStrict` 只检查 Snapshot magic；无 Snapshot 与 WAL 记录 S 的 `CommandSequence`/末尾 `EventSequence` 边界校验、无前缀缺口/增量首条 S+1 校验、无 Full Replay 对比、无损坏/越界阻断启动的真实路径 | `wal/open_strict.go:30-197`、`engine/persistence.go:49`、`wal/wal.go:71-140,429-524`、`ledger/snapshot.go:976-1179,2584-2593` | 阻断 Recovery/ADR-022/崩溃恢复验收；旧格式数据可能被旧路径继续使用/截断；Snapshot 与 WAL 边界不一致无法在启动时拒绝 | 先实现并测试严格恢复编排；移除/隔离旧 `Open`/`scanFile` 在线路径；将 Snapshot 严格校验纳入持锁启动流程；补 FZ/旧数据/边界拒绝测试 |
| **BLOCKER-04** | BLOCKER | **Snapshot 生命周期锁/Close 语义未实现，旧测试断言未重写**：无 `lifecycleMu`/`closing`；`SaveSnapshotFile` 无 published 状态捕获/并发串行化；`engine/snapshot_stage236c_c9_test.go` 仍保留“Close 不等待 SaveSnapshot”旧断言 | `ledger/snapshot.go:2531-2574`、`engine/snapshot.go:172`、`engine/snapshot_stage236c_c9_test.go:294-305`、规格 §6.2 | 阻断 Snapshot/Close 并发、旧状态覆盖新状态、等待中 SaveSnapshot 返回 closed 等验收 | 按规格 §6.2 实现 `lifecycleMu` + `closing` 状态机；重写被取代的旧 Close 测试；补并发/线性化测试 |
| **BLOCKER-05** | BLOCKER | **FZ-01～FZ-11 与最终验证全部 `NOT COVERED`**：无 `TestStage36FZ*` 目标测试；无 SIGKILL 子进程、故障注入、固定种子模型、并发屏障、旧数据 SHA-256 不变等证据；`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` FZ 表仍 `NOT COVERED` | 全仓 grep 无 `TestStage36FZ`/`FZ-0`/`FZ-1`；`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` FZ 表 | 阻断 Stage 3.6 验收；禁止以 `go test ./...` 整体通过替代逐项 FZ 证据 | 按规格 §7.3 目标测试名落位并逐项记录测试名/命令/输出/Commit/故障边界；真实断电继续保持 `UNKNOWN` |
| **BLOCKER-06** | BLOCKER | **管理/模拟入账/资金模式 Planner 与 10 类 CommandType Engine API 缺失**：`matching` 仅 `PlanLimit`/`PlanMarket`/`PlanCancel`；无 7 类非订单命令 Planner；`engine` 未增加内部命令类型/处理分支 | `matching/planner.go`（仅 3 个公开 Plan 函数）、`engine/` 未修改、规格 §5.1/§7.3 | 阻断规格 §5.1 全命令覆盖与 FZ-05/06 等验收；管理/模拟入账/资金模式无法经新架构提交 | 实现确定性管理/模拟入账/资金模式 Planner（GLOBAL Batch）与 Engine 内部 API；补 Result/ManagementResult 与事件一致性测试 |
| **MAJOR-01** | MAJOR | **新旧 WAL 排他锁目标不一致（D2 未识别）**：旧 `wal.Open` 锁 `<path>.lock` 文件，`wal.OpenStrict` 锁 WAL 数据 fd 本身；两种入口同时打开同一路径时可在不同锁对象上同时成功，`OpenStrict` 允许 `.lock` 条目存在但不获取它 | `wal/wal.go:79-93,108-121`、`wal/open_strict.go:46-50,113`、`wal/lock_unix.go:14-29` | 双轨并存期间可能绕过单写者约束，导致并发写/扫描/截断或数据损坏；D2 §5.5 仅称 OpenStrict 并发返回 `ErrLocked`，遗漏跨入口风险 | 在设计中登记；统一锁目标（例如严格路径同样锁 `.lock` 或明确禁止旧入口/检测 `.lock`）并加并发打开测试；切换前确保旧路径不可再用 |
| **MAJOR-02** | MAJOR | **`clientOrderId` 约束在严格 Codec 与 ledger Apply 中缺失**：Planner 校验 1..64 可见 ASCII；`wal/codec.go` 仅 `strictStringField`（未做可见 ASCII/长度）；`ledger/order.go` 仅检查非空字符串 | `matching/planner.go:329-331,782-784`、`wal/codec.go:990,1131,1194,1311`、`ledger/order.go:434,473,702` 等 | 直接构造 Batch、旧 WAL/Replay 或调用方绕过 Planner 时可进入空/超长/非法字符 `clientOrderId`；FZ-01/标识符约束不满足 | 在严格 Codec 解码/编码与 Apply 中同步校验 `clientOrderId` 为非空 1..64 可见 ASCII；补正反用例 |
| **MAJOR-03** | MAJOR | **Snapshot 启动配置校验可被调用方跳过（fail-open）**：`DecodeSnapshotPayload`/`LoadSnapshotFile` 仅在 `expectedMarkets != nil`、`expectedMaxIdempotencyEntries != 0` 时校验；`OpenStrict` 仅检查 Snapshot 4 字节 magic；无强制启动配置校验入口 | `ledger/snapshot.go:1159-1177,2584-2593`、`wal/open_strict.go:159-183` | 调用方传入 nil/0 可接受与启动配置不一致的 Markets/MaxIdempotencyEntries；配置双源/启动配置不匹配风险未关闭；FZ Snapshot 配置拒绝项不完整 | 设计统一强制 expected 配置的 Recovery API（或禁止直接暴露 fail-open 入口）；与 WAL 记录 S 校验联动；补 nil/0/不匹配拒绝测试 |
| **MAJOR-04** | MAJOR | **Planner 幂等元数据契约偏差**：`RequestHash` 为零时 Planner 自动回填；不校验传入非零 Hash 是否与命令字段一致；Planner 不读 Cursors，ID/序列由输入显式给定；无 Engine `CommandMeta` 统一构造/校验入口 | `matching/planner.go:326-340,782-788,827-830`、`PlaceInput`/`CancelInput`、规格 §5.1/§5.2 | Engine 集成后可能接受伪造/不一致 Hash 或重复/错误 ID/序列进入 WAL；与“Planner 不得填写零 Hash、Engine 传入元数据并只读 Cursors 分配”的规格要求不一致 | 设计明确元数据唯一来源：建议由 Engine 构造并校验 `CommandMeta`，Planner 拒绝零 Hash 或校验非零 Hash 与字段一致；统一 Cursors 只读注入；补元数据透传/篡改/缺失拒绝测试 |
| **MAJOR-05** | MAJOR | **`AddMarket` 生命周期与 Genesis 不变量宽松**：`AddMarket` 仍为公开方法且要求资产存在；`validateTradingInvariants` 仅做市场结构校验，不要求 Markets 引用的 Base/Quote Asset 存在；`NewGenesisState` 允许零市场且参数为可变默认；Snapshot 要求 `genesis.markets` 非空 | `ledger/market.go:105-121`、`ledger/order.go:147-158`、`ledger/idempotency.go:213-244`、`ledger/snapshot.go:1018-1020` | 发布后仍可调用 `AddMarket` 破坏不可变 Genesis 语义；静态不变量与 Snapshot/运行期资产校验口径不一致；Genesis 空市场状态无法生成 Snapshot | 限制 `AddMarket` 仅 Genesis 初始化阶段可用（或移除在线可见性）；统一 Genesis/Snapshot 市场非空与配置参数契约；明确市场资产缺失/停用的静态与运行时边界并补测试 |
| **MAJOR-06** | MAJOR | **旧 Reservation 拒绝测试未触达目标分支**：`TestLegacyTwoEventReservationBatchRejected` 与 `TestLegacyReservationApplyPathRemoved` 的 Batch 缺少 `IdempotencyKey`/`IdempotencyResult`，在 `ApplyBatch` 信封校验阶段即因幂等元数据缺失失败，不能证明删除旧分支后事件白名单/旧载体被拒绝 | `ledger/apply_test.go:668-723`、`ledger/reservation_test.go:10-46`、`ledger/apply.go:25-36` | 测试通过不构成“旧两事件载体被正确拒绝”的有效证据；Replay 仍可能存在未验证接受路径 | 构造带完整幂等信封、合法事件序号与 `AccountVersionChanges` 的旧载体 Batch，断言错误来自事件/命令校验、状态不变，并补两类旧载体（Created/Consumed/Released）用例 |
| **MAJOR-07** | MAJOR | **`OpenStrict` 错误分类、失败副作用与测试覆盖不足**：`classifyStrictScanError` 默认把严格 payload/schema 解码错误归入 `ErrLegacyWALFormat`；新建 WAL 后 `acquireLock`/`syncDir` 失败遗留已创建 WAL 文件；测试仅 2 个测试函数（含子用例），缺旧 WAL、不支持版本/类型/flags、完整帧 CRC/序号缺口、未知 snapshot magic、并发打开/inode 变化/空文件/锁错误等路径；Snapshot 完整校验未在持锁期间执行 | `wal/open_strict.go:65-97,159-197`、`wal/open_strict_test.go:42-155`、`wal/wal.go:526-625` | 错误分类不可验收/可能误报旧格式为新损坏或其他类型；失败路径“目录不变”不成立；测试覆盖不足以证明非破坏严格打开状态机 | 明确严格 payload 错误、旧格式与损坏的分类矩阵并修正 `classifyStrictScanError`；失败时清理新建文件或记录并测试；补齐规格 §6.3/§7.2 测试矩阵与 SHA-256/目录不变断言 |
| **MAJOR-08** | MAJOR | **范围外/疑似未授权改动**：`CHANGELOG.md` 被修改（规格 §3.2 明确除非单独授权不修改）；`AGENTS.md`、`Makefile`、`orderbook/` 删除、多个 `docs/*` 不在规格 §8 文件清单；`ledger/market.go` 未按清单承载 Genesis 校验而放在 `ledger/idempotency.go`；可审材料未找到这些改动的逐项单独授权 | `git status --short` / `git diff --stat`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` §3.2/§8、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md` §8.3 | 范围控制/审计链条不完整；用户可能未批准 CHANGELOG 修改、orderbook 删除或 Makefile/AGENTS 变更；后续 Commit 若包含这些文件可能超出授权 | 由用户/ Maintainer 逐项确认保留或回退；在 D4 决定与后续实施授权中明确列出；不要由 agent 自行 Git 回退或修改 |
| **MINOR-01** | MINOR | **D2 文档内部交叉引用/编号错误**：引用不存在的 `§9.3`；R 编号/章节错位（`clientOrderId` 应为 `§8.2 R-02` 而非 `§9.2 R-06`；Snapshot fail-open 应为 `R-03` 而非 `R-05`；旧 Reservation 测试应为 `R-07` 而非 `R-09`；临时文件应为 `R-09` 而非 `R-11`）；命令表应为 `§7.4` 而非 `§8.3`；FZ 表应为 `§7.2` 而非 `§8.2`；未跟踪文件数“11”未标明时点 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md:39,180,251,341,363,411,483,485`、§7.2/§7.4/§8.2/§8.3 | 降低审查追溯效率；读者可能按错误 R 编号找到错误风险项 | 修正 D2 文档交叉引用/编号与时点说明后再作为最终 D4 输入（本审查不修改 D2） |
| **MINOR-02** | MINOR | **状态文档自相矛盾/数值陈旧**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md:4` 称“Apply 游标/幂等接线尚未完成”，但 `:47/:134/:215/:219` 称已完成；`:139` 仍写旧覆盖率 54.5%/79.9% 与旧 race 范围；与本次实际 50.3%/79.0%/73.8%、全量 race PASS 不一致 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md:4,47,134,139,215,219`、本次命令输出 | 审查/验收口径不一致，可能误读当前完成度 | 由 Maintainer/用户决定统一文案与证据标签；状态文档不应保留互相矛盾的当前事实陈述 |
| **MINOR-03** | MINOR | **严格扫描函数保留截断分支 / 快照键顺序未校验**：`wal/wal.go:615-621` 的 `scanStrictFile` 仍含 `allowTruncate` 触发 `Truncate+Sync` 的代码（当前调用传 false）；Snapshot 严格解码不校验对象键顺序（规格要求确定性编码，解码仅要求字段/类型/唯一性） | `wal/wal.go:526-625`（尤其 `:615-621`）、`ledger/snapshot.go:709-925` | 当前未触发，但未来改动可能误用截断路径；对象键顺序是否需作为解码拒绝条件需在设计/验收中明确 | 移除非严格参数/分支或加编译级隔离；明确 Snapshot 解码是否要求键顺序并补测试/说明 |
| **MINOR-04** | MINOR | **Manifest/D2 状态未同步**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` 仍将 D2 标为 `IN_PROGRESS`、D3 标为 `NOT_CREATED`；与 D2 实际已交付、本 D3 已生成不一致 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §2/§3 | 交付清单与阶段状态不一致，影响流程审计 | Maintainer 在 D2/D3 交付后同步 Manifest 状态与 §3 阶段结束更新；不由 Reviewer 修改 |
| **INFO-01** | INFO | **设计文档未执行全量 race，但本次独立执行 PASS**：D2 §7.4 如实记录未执行 `go test -race -count=1 ./...`；本审查额外执行全量 race 全部 PASS | 本次 `go test -race -count=1 ./...` 输出 | 补充了当前代码的 race 证据，但仍不覆盖 FZ/SIGKILL/故障注入/模型测试；不能据此替代 FZ 验收 | 在后续最终验证记录中纳入实际执行的命令与范围；保持 FZ 与故障注入缺口为 `NOT COVERED`/`UNKNOWN` |

---

## 7. 测试与未覆盖项状态

### 7.1 本次实际执行结果

- `go test -count=1 ./...`：PASS（root、`domain`、`engine`、`ledger`、`matching`、`wal`）。
- `go vet ./...`：PASS。
- `git diff --check`：PASS。
- `go test -race -count=1 ./ledger/ ./matching/ ./wal/`：PASS。
- `go test -race -count=1 ./...`：PASS（本次补充执行）。
- `go test -cover -count=1 ./ledger/ ./matching/ ./wal/`：`ledger` 50.3%、`matching` 79.0%、`wal` 73.8%。覆盖率仅为观察值，不是验收门槛。

### 7.2 按验收状态分类

| 项目 | 状态 | 核实说明 |
|---|---|---|
| 基线命令（`go test -count=1 ./...`、`go vet ./...`、`git diff --check`） | **PASS** | 本次实际执行、实际输出通过 |
| 局部 race（`ledger`/`matching`/`wal`） | **PASS** | 本次实际执行通过 |
| 全量 race（`./...`） | **PASS（本次补充执行）** | D2 未执行；本审查执行通过；仍不等于 FZ/实施验收通过 |
| 既有/新增单元测试（`ledger`/`matching`/`wal` 等） | **PASS** | `go test -count=1 ./...` 通过；但存在测试目标未触达的弱点（`MAJOR-06`） |
| 旧 Reservation 拒绝测试的真实路径覆盖 | **部分 PASS / 未达目标** | 测试通过，但 `ledger/apply_test.go:668-723`、`ledger/reservation_test.go:10-46` 缺少幂等信封，在信封校验阶段即失败，未证明事件白名单/旧分支拒绝 |
| FZ-01 单一 schema 严格 Codec | **NOT COVERED** | 无 `TestStage36FZ01*`；`clientOrderId` 约束缺失（`MAJOR-02`）；旧在线路径仍可达（`BLOCKER-03`） |
| FZ-02 幂等永久保留 | **NOT COVERED** | 无目标测试；无 Engine Lookup/Replay/Snapshot 重启路径 |
| FZ-03 Command/Scope | **NOT COVERED** | V1/V2 RequestHash 向量已有单测 PASS，但无 10 命令矩阵与未知 Scope 的 FZ 目标测试 |
| FZ-04 Result Union | **NOT COVERED** | 无 FZ 目标测试；无完整 Result Union/字段/事件匹配 FZ 证据 |
| FZ-05 Envelope Scope | **NOT COVERED** | 无 Stage 3.6 新 FZ 测试；局部既有单测不替代 FZ |
| FZ-06 模拟入账 | **NOT COVERED** | 有局部 Apply 测试，但无 FZ 目标测试；伪造 ReservationEntry 拒绝路径待补 |
| FZ-07 Funding CREATED | **NOT COVERED** | 无 FZ 目标测试 |
| FZ-08 零值 | **NOT COVERED** | 无目标测试 |
| FZ-09 Funded Order | **NOT COVERED** | 无 FZ 目标测试 |
| FZ-10 AppendExpected | **NOT COVERED** | 有 WAL 层 `append_expected_test.go`，但无 Engine `FailedAppendNoPublish`/`PublishSameCandidate`（Engine 未迁移） |
| FZ-11 来源唯一键 | **NOT COVERED** | 有局部 `TestReservationSourceKeysIncludeReservationID`，但无 FZ 目标测试 |
| Engine/HTTP/Recovery 集成测试 | **NOT COVERED** | 代码未迁移，无测试 |
| Snapshot 生命周期/Close/并发线性化测试 | **NOT COVERED** | 无 `lifecycleMu`/`closing`；旧 Close 断言仍在 |
| Snapshot 故障注入/临时文件/目录 fsync 失败/超大文件 | **NOT COVERED** | 无故障注入测试；`LoadSnapshotFile` 先读全文件再判大小 |
| Snapshot+Incremental vs WAL Full Replay 深相等 | **NOT COVERED** | 无恢复编排与对比实现/测试 |
| SIGKILL 子进程边界 | **NOT COVERED** | 无 Stage 3.6 目标测试 |
| 确定性同步并发/同 Key 并发屏障/HTTP cancel 并发 | **NOT COVERED** | 无 Engine 迁移与并发测试 |
| 固定种子随机模型 + 独立 Reference | **NOT COVERED** | 无 Stage 3.6 模型测试 |
| 真实断电/硬件缓存丢失语义 | **UNKNOWN** | 未验证，且规格要求保持 `UNKNOWN`；`SIGKILL` 也不等于真实断电 |
| 既有未提交实现的最初作者/时间线、事件发生时的具体授权 | **UNKNOWN** | 仓库无足够可验证记录 |

### 7.3 测试缺口摘要

- **WAL/OpenStrict**：仅两个测试函数（`TestOpenStrictFreshAndReopen`、`TestOpenStrictRejectsWithoutModifyingDirectory` 及其子用例），未覆盖旧 WAL payload、不支持 magic/version/recordType/flags、完整帧 CRC/序号缺口/重复/乱序、未知 Snapshot magic、旧 CXSN 与 WAL 组合、空文件、锁竞争、inode 替换、目录不变 SHA-256 断言等。
- **Codec**：新增 `requestId`/`idempotencyKey`/`clientId`/`key` 可见 ASCII 约束缺少专项正反测试；`clientOrderId` 无 Codec/Apply 测试。
- **Ledger Apply**：旧 Reservation 拒绝测试未触达事件分支；无 Replay 路径、无同 Key/Hash 重放/冲突测试（Engine 未实现）；无 8 个管理命令 RequestHash 固定向量测试。
- **Matching Planner**：测试辅助函数 `normalizePlaceInput`/`normalizeCancelInput` 会重置 `RequestHash`、自动填充元数据；现有测试覆盖“零 Hash 回填”路径，未覆盖显式元数据透传、非法元数据、非零 Hash 与字段不一致、Cursors 只读分配。
- **Snapshot**：缺 `expectedMarkets=nil` / `expectedMax=0` fail-open 行为测试、启动配置不匹配 Engine 场景、WAL 记录 S 边界/前缀缺口/增量 S+1 测试、全 DTO 边界值 round-trip、故障注入、Close 并发、多 Snapshot 顺序、对象键顺序校验测试。
- **Engine/HTTP/Recovery/FZ**：整体缺失，详见 §7.2。

---

## 8. 现有实现处理建议（供用户决定，不代替决定）

> 本节仅提供审查建议；最终“保留 / 整改 / 回退”由用户决定并由 Maintainer 写入 D4 记录。

### 8.1 若选择“保留并继续整改”

建议条件：

1. 明确保留现有未提交工作区作为 WIP，不得当前标记 Stage 3.6 完成、验收或 Commit；
2. 先关闭 `BLOCKER-01`～`BLOCKER-06`，并整改 `MAJOR-01`～`MAJOR-08`，或由用户对每项作出书面接受/范围决定；
3. 优先处理：`MAJOR-01`（新旧锁目标统一/旧路径退场）、`MAJOR-02`（`clientOrderId` 同步校验）、`MAJOR-03`（Snapshot 强制配置校验）、`MAJOR-04`（Planner 元数据契约）、`MAJOR-05`（`AddMarket`/Genesis 边界）、`MAJOR-06`（旧分支拒绝测试补正）、`MAJOR-07`（OpenStrict 错误分类/失败清理/测试）、`MAJOR-08`（范围外文件确认）；
4. 规划并执行 Engine/HTTP/Recovery/管理 Planner 完整迁移与 FZ-01～FZ-11 逐项证据；真实断电保持 `UNKNOWN`；
5. 修正 D2 内部引用错误与状态文档矛盾（`MINOR-01`、`MINOR-02`、`MINOR-04`）。

### 8.2 若选择“有条件保留 + 先整改再决定”

可保留现有低层代码作为后续参考，但明确不将其视为已授权完成版本；先完成范围与安全/正确性相关整改，再由用户决定是否继续进入 Engine/HTTP/Recovery 实施。注意 `MAJOR-01` 在双轨并存状态下尤其需要先处理或禁止新路径在旧引擎运行时启用。

### 8.3 若选择“回退”

- 当前所有 Stage 3.6 改动均在 `dde668f` 之上的未提交工作区，技术上回退边界限于工作区；但回退会同时影响：
  - 未跟踪的规格/治理文档（保留它们需单独决定，避免丢失审查输入）；
  - `ledger` 状态结构/测试夹具对 Stage 3.1～3.5 的适配及 `Control.ConfigHash` 初始化语义；
  - 已修改的 `AGENTS.md`/`CHANGELOG.md`/`Makefile`/`docs/*` 与删除的 `orderbook/`。
- 本审查不执行任何 Git 写操作；回退范围、是否保留 D1/D2/D3 文档、是否重新走完整流程，均由用户决定并由 Maintainer/授权执行者操作。

### 8.4 不建议的做法

- 不建议在 B-01～B-06 未关闭前 Commit 为“Stage 3.6 完成”；
- 不建议以 `go test ./...`、`go vet ./...` 或局部 race PASS 替代 FZ-01～FZ-11 逐项验收证据；
- 不建议把本事后设计审查或 D2 文档当作对既有实施的追授授权；
- 不建议在未处理 `MAJOR-01` 的情况下让 `OpenStrict` 与旧 `wal.Open` 在同一数据目录并行运行。

---

## 9. 独立性声明与限制

### 9.1 独立性声明

- 本报告由独立 Reviewer agent 编写；该 agent 未参与 D2 事后设计、未参与既有 Stage 3.6 源码/测试编写、未接受实施者/Designer 的结论作为替代证据。
- 所有 PASS/FAIL/UNKNOWN/NOT COVERED 判定均基于本次实际读取的源码、测试、Git 状态与本次实际执行命令输出；未执行或无法确认的内容明确标为 `UNKNOWN`/`NOT COVERED`。

### 9.2 限制与无法确认事项

1. **历史事实**：既有未提交实现的最初作者、完成时间线、当时是否取得任何口头/会话授权、缺失的事前设计/审查记录，无法从仓库内容独立确认，标 `UNKNOWN`。
2. **范围外改动授权**：`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 删除及部分 `docs/*` 改动是否有独立授权，仓库内无可验证记录，标 `UNKNOWN`（`MAJOR-08`）。
3. **未执行的系统性验证**：FZ-01～FZ-11、SIGKILL 子进程、故障注入、固定种子模型、真实断电/硬件缓存丢失未执行；真实断电语义保持 `UNKNOWN`。
4. **审查深度边界**：本审查对关键源码、Diff、测试与命令输出进行了独立复核；未对全部既有 Stage 3.1～3.5 历史实现做全量逐行重审，仅审查与 Stage 3.6 集成及本次未提交改动相关的行为与证据。
5. **测试输出范围**：`go test -race -count=1 ./...` 为本次补充执行，结果仅代表本次运行环境；不得替代规格要求的 FZ 专项证据或用户验收。

---

## 10. 最终声明

1. **本审查是 RETROSPECTIVE DESIGN REVIEW（事后设计审查）**，不是事前设计审批，不改变历史流程偏离事实。
2. **本审查不追溯性授予任何原实施行为授权**，也不授权后续修改、Commit、Push、合并、部署。
3. **本审查不替代用户对现有实现处理方式的决定（D4）**，不替代独立实施审查/验收（D5），不构成 Stage 3.6 验收通过。
4. 当前可确认的结论是：D2 事后设计文档作为审查基线基本准确、内容完整，可在修正 `MINOR-01` 并补充 `MAJOR-01` 后继续作为用户决策输入；**现有 Stage 3.6 实现远未达到规格目标态，存在 6 项 BLOCKER 与多项 MAJOR，当前不得验收、不得 Commit 为完成版本**。

---

## 附录：关键证据索引

- D2 事后设计：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`
- 规格：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`
- 清单：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md`
- 既有实现关键源码：
  - `wal/open_strict.go`、`wal/wal.go`、`wal/codec.go`、`wal/lock_unix.go`
  - `ledger/apply.go`、`ledger/batch_validation.go`、`ledger/cursor.go`、`ledger/idempotency.go`、`ledger/snapshot.go`、`ledger/state.go`、`ledger/order.go`、`ledger/market.go`
  - `matching/planner.go`
  - `engine/persistence.go`、`engine/snapshot.go`、`engine/engine.go`
  - `main.go`、`server.go`
- 测试证据：
  - `wal/open_strict_test.go`、`wal/append_expected_test.go`、`wal/codec_test.go`
  - `ledger/idempotency_test.go`、`ledger/batch_validation_test.go`、`ledger/snapshot_test.go`、`ledger/apply_test.go`、`ledger/reservation_test.go`
  - `matching/planner_test.go`
  - `engine/snapshot_stage236c_c9_test.go`
- 文档/状态：
  - `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`
  - `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`
