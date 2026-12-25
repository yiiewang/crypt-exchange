# STAGE3-6_DESIGN_REVIEW_REMEDIATION_V1.md — Stage 3.6 流程偏离整改设计独立审查报告

> **文档性质：PRE-IMPLEMENTATION REMEDIATION DESIGN REVIEW（事前整改设计独立审查）**
>
> - **Task ID / Revision**：`PE-S36-REM-DR-001` / `Rev 1`（仅对当前输入版本与授权范围有效；输入或范围变化须由 Maintainer 更新任务并重新审查）。
> - **独立性声明**：本报告由独立 Reviewer agent（`reviewer-rem`）编写；该 agent **未参与** `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md` 的整改设计，**未参与** 既有 Stage 3.6 未提交实现/测试的编写，**未参与** D2 事后设计与 D3 事后设计审查，未接受 Designer/Maintainer 的结论作为替代证据。
> - **审查对象**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md`（Design agent 产出，Task ID `PE-S36-REM-001` / `Rev 1`），针对 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md` 的 `MAJOR-01`～`MAJOR-07` 与 `MINOR-03`。
> - **输入 Git 版本**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556`（`Implement Stage 3.5 funded orders, settlement, and matching planner`）+ 未提交脏工作区（审查对象为 HEAD 之上的当前工作区）。创建本报告前工作区 34 项（18 `M` + 2 `D` + 14 未跟踪，含被审查整改设计文档）。
> - **审查日期**：2026-12-22。
> - **审查范围**：仅只读检查整改设计、上级审查报告、权威规格/Manifest 授权边界、实际源码/测试/Git 状态，并只读执行验证命令；仅创建本报告文件。**未修改任何生产代码、测试代码、被审查设计文档或其他文档；未执行任何 Git 写操作。**
> - **重要声明**：**本报告的审查结论不等于实施授权**；整改实施（M-D3）仍需用户另行明确授权。本报告不构成 Commit、Push、合并、部署或 Stage 3.6 验收授权。

---

## 1. 审查结论

**主结论：`CONDITIONAL PASS`（附条件通过，针对整改设计文档作为 M-D3 实施输入的可接受性）。**

具体含义：

1. 整改设计 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md`（`PE-S36-REM-001` Rev 1）**完整覆盖** `MAJOR-01`～`MAJOR-07` 与 `MINOR-03`，无遗漏；其对当前实现的现状描述、根因与源码行号引用经本次独立源码核实**基本属实**（仅个别行号/表述精度问题，见 `MINOR-REM-09`）。
2. 各整改方案总体**符合** `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（§4～§8）的错误语义、fail-closed、非破坏、单写者与不可变配置要求；**未发现 BLOCKER 级或 MAJOR 级的安全/正确性设计缺陷，未发现严重范围越界**。
3. **附带条件（不改变架构与范围，需在实施前/实施中落实）**：
   - 修正/明确 `MINOR-REM-01`（旧 domain payload 探测在严格扫描错误分类中的调用集成点）；
   - 修正/明确 `MINOR-REM-02`（Planner 新增 `CommandMeta` 校验入口与既有同名函数冲突、`ValidateState` 错误映射）；
   - 修正 `MINOR-REM-03`（`MAJOR-05` 测试中“删除资产仍通过静态不变量”的断言不成立）；
   - 修正 `MINOR-REM-04`（§6.2 定向测试命令的包名/正则与具体测试名不一致）；
   - 处理 `MINOR-REM-05`～`MINOR-REM-09` 所列细节（helper 去重、非普通文件测试可达性、失败清理例外与注入钩子约束、`SnapshotValidator` 边界、行号/现状表述）。
   - `MINOR-03` 的 Snapshot 解码对象键顺序裁定（`INFO-REM-02`）为可接受的规格解释，但应由用户/Maintainer 明确确认并记录；本报告不将其视为已替代规格澄清。
4. 本设计阶段声明“仅只读设计与命令复核、未修改代码/其他文件”经当前工作区 mtime、`git status`、`git diff --stat` 与源码核对**一致**（`INFO-REM-03`）。
5. **不得**将本 `CONDITIONAL PASS` 解读为现有 Stage 3.6 实现符合规格、可验收、可 Commit 或可 Push；`BLOCKER-01`～`BLOCKER-06`、完整 Recovery/Engine/HTTP/管理 Planner/FZ-01～FZ-11 仍未关闭/未实现（见 D3）。

> 本报告只给出独立审查结论与建议；是否授权进入 M-D3 整改实施属于用户决定，本报告不代替该决定，也不修改被审查设计或任何代码/其他文档。

---

## 2. 审查方式、输入版本与实际执行命令

### 2.1 输入版本与审查对象

| 项目 | 独立核实结果 |
|---|---|
| 分支 / HEAD | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556` |
| 被审查文档 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md`（970 行，Task `PE-S36-REM-001` Rev 1，顶部声明“事前整改设计 / DESIGN ONLY”） |
| 上级问题来源 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md` §6 `MAJOR-01`～`MAJOR-07`、`MINOR-03` 与 §8 |
| 授权边界输入 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §4（D4 方案 2）、§5（范围外文件）、§6（D5 整改范围与 M-D1～M-D6） |
| 工作区状态（创建本报告前） | 34 项：20 个已跟踪变更（18 `M` + 2 `D`：`orderbook/orderbook.go`、`orderbook/orderbook_test.go`）+ 14 个未跟踪文件（5 个 `docs/STAGE3_6_*` + `ledger/` 7 个新增 + `wal/` 2 个新增）；创建本报告后增至 35 项（仅新增本报告） |
| 被审查设计自称创建前/后 | 33 项（18 `M` + 2 `D` + 13 未跟踪）/ 34 项（新增设计文档）；与本次观察一致 |

### 2.2 本次实际执行的只读验证命令与结果

以下命令由本次独立 Reviewer 在 `/data/workspace/crypt-exchange` 实际执行（只读），结果如下（创建本报告前执行）：

| 命令 | 实际结果 | 备注 |
|---|---|---|
| `git rev-parse HEAD` / `git branch --show-current` | `dde668f5dc97990a0eec374cf320f4d44f5cf556` / `stage3-design` | 与设计文档输入版本一致 |
| `git status --short \| wc -l` | `34` | 18 `M` + 2 `D` + 14 未跟踪（含被审查整改设计）；设计 §2.1 的数字口径一致 |
| `git diff --stat` | `20 files changed, 665 insertions(+), 2098 deletions(-)` | 与设计 §2.1 声明一致（D3 时为 663 insertions；+2 行无法仅凭当前工作区归因，见 `INFO-REM-03`） |
| `git diff --check` | 无输出，`exit 0` | PASS |
| `go vet ./...` | 无输出，`exit 0` | PASS |
| `go test -count=1 ./...` | PASS：`root 0.413s`、`domain 0.009s`、`engine 2.035s`、`ledger 0.034s`、`matching 0.009s`、`wal 0.344s`，`exit 0` | 实际执行；不代表整改后或 FZ/故障注入结果 |

未执行、未声称执行：`go test -race -count=1 ./...`（本轮审查未执行；设计阶段亦如实未执行）、整改后代码测试、覆盖率、故障注入、SIGKILL、FZ-01～FZ-11、真实断电、任何 Git 写操作。

### 2.3 独立核实的现状事实（与设计文档对照）

| 问题 | 独立核实事实 | 与设计文档一致性 |
|---|---|---|
| `MAJOR-01` | 旧 `wal.Open`（`wal/wal.go:71-140`）在 `:79-93` 锁 `<path>.lock`，`:108` 打开数据文件但从不 `flock` 数据 fd；`OpenStrict`（`wal/open_strict.go:30-146`）在 `:113` 对数据 fd `acquireLock`，`:46-50` 仅允许 `.lock` 条目存在；`wal/lock_unix.go:13-39` 的 `flock` 按 fd 生效 | 一致 |
| `MAJOR-02` | 严格 Codec 的 `clientOrderId` 仅在 `wal/codec.go:990`、`:1131`（Accepted/Rejected 共用分支）、`:1194`、`:1253`、`:1256`、`:1311` 调用 `strictStringField`；严格 Codec 对 `requestId`/`idempotencyKey`/`clientId`/`key` 已使用 `validVisibleASCII`（`:531-543`、`:2216-2222`、`:2459-2470`、`:2590`），仅 `clientOrderId` 缺约束；Apply 侧 `ledger/order.go:434,473,509,561,611,706-711` 仅非空/相等检查；`validateOrderRecord`（`:53-143`）未校验 `ClientOrderID`；Planner 在 `matching/planner.go:329-331,782-784` 校验 1..64 可见 ASCII | 一致（补充：Codec 其他标识符已校验，仅 clientOrderId 缺失，设计方向正确） |
| `MAJOR-03` | `DecodeSnapshotPayload`（`ledger/snapshot.go:976`）在 `:1159` 仅 `expectedMarkets != nil` 时校验、`:1174` 仅 `expectedMaxIdempotencyEntries != 0` 时校验；`DecodeSnapshotRecord`（`:2489-2527`）与 `LoadSnapshotFile`（`:2584-2593`）直接透传；`wal/open_strict.go:159-183` 仅检查 Snapshot 4 字节 magic | 一致；细微差异：非 nil 空 slice 不会“跳过”，会以 `ErrSnapshotInvalidState` 失败（`MINOR-REM-05`） |
| `MAJOR-04` | `PlaceInput`/`CancelInput` 分散字段（`matching/planner.go:13-47`）；零 Hash 回填在 `:333-339`、`:785-788`、`:827-831`；`validateCommandMeta` 既有字符串三参 helper 在 `:49-60`；`buildBatch` 已在 `:247-249` 拒绝零 Hash（无回填）；未读 `state.Cursors`；`Cursors.ValidateState`（`ledger/cursor.go:40-97`）已导出但返回 `ErrInvalidState`；RequestHash 复算函数在 `ledger/idempotency.go:125-145` | 基本一致；两处细节：`buildBatch` 已拒绝零 Hash（非回填）、既有同名 `validateCommandMeta` 冲突（`MINOR-REM-02`/`MINOR-REM-09`） |
| `MAJOR-05` | `AddMarket` 公开可任意调用（`ledger/market.go:105-121`），`validateMarketBinding`（`:45-65`）要求资产存在；仓库内 `AddMarket` 仅 `ledger/market_test.go:5-44` 与 `ledger/order_test.go:9-19` 使用；`NewGenesisState` 可变参数默认上限且允许空市场（`ledger/idempotency.go:213-244`）；`validateMarketBindingStructure`（`:246-260`）；Snapshot 要求 markets 非空（`ledger/snapshot.go:314-316`、`:1018-1020`）；`validateTradingInvariants`（`ledger/order.go:145-201`）不要求资产存在；`validateMarketActive` 在 `ledger/market.go:67-85`、`ledger/order.go:443,764`、`ledger/apply.go:187-200` | 一致；仓库内 `NewGenesisState` 单参/空市场调用为 `ledger/idempotency_test.go:44`、`matching/planner_test.go:64`、`ledger/batch_validation_test.go:11,51`，与设计一致 |
| `MAJOR-06` | `TestLegacyTwoEventReservationBatchRejected`（`ledger/apply_test.go:668-723`）与 `TestLegacyReservationApplyPathRemoved`（`ledger/reservation_test.go:10-47`）的 Batch 缺 `IdempotencyKey`/`IdempotencyResult`，在 `ledger/apply.go:28-30` 或 `ledger/batch_validation.go:27-32` 失败；即使补齐信封，`validateApplyEnvelope` 在 `:80` 先调用 `validateResultAgainstEvents`（`:86-185`），旧两事件载体无 OrderAccepted/Rejected/Canceled 会以 `ErrInvalidIdempotency: result orderId mismatch` 失败；`applyFundedOrderBatch` 白名单在 `ledger/order.go:261-291`；`setupCreditState`（`ledger/journal_test.go:12-30`）产生游标 4/4/4，seq=5 合法 | 一致 |
| `MAJOR-07` | `classifyStrictScanError`（`wal/open_strict.go:185-197`）默认归 `ErrLegacyWALFormat`，且把 `ErrInvalidHeader`/`ErrPayloadTooLarge` 归 `ErrUnsupportedWALFormat`；新路径创建 WAL 后 `acquireLock` 失败（`:79-85`）不删除已建 WAL、`syncDir` 失败（`:86-90`）不删除 WAL/新建目录；`wal/open_strict_test.go` 仅 2 个测试函数（`:42`、`:69`，文件共 147 行）；`validatePartialHeader`（`wal/codec.go:122-141`）对短尾帧可先返回 `ErrInvalidMagic`/`ErrUnsupportedVersion`/`ErrInvalidRecordType`；扫描严格路径未做 Snapshot 完整校验 | 一致；设计引用 `open_strict_test.go:42-155` 行号略超文件长度（`MINOR-REM-09`） |
| `MINOR-03` | `scanStrictFile` 仍含 `allowTruncate` 与 `Truncate+Sync` 分支（`wal/wal.go:526-625`，尤其 `:545-550`、`:561-567`、`:615-621`）；调用点仅 `wal/open_strict.go:126`、`wal/wal.go:316` 均传 `false`；Snapshot 编码为固定 DTO 结构体 + 排序切片后 `json.Marshal`（`ledger/snapshot.go:301-668`、`:660`），解码 `parseStrictNode`（`:725-790`）使用 `map[string]*jnode` 仅拒绝重复 key，不校验对象键顺序 | 一致 |

---

## 3. 逐项审查（MAJOR-01～MAJOR-07、MINOR-03）

状态说明：`可接受` = 方案/测试/验收总体准确、可实施、可验证；`可接受（附条件）` = 需按问题清单小幅修正/补充后方可实施。

### 3.1 MAJOR-01：新旧 WAL 排他锁目标统一

- **设计裁定评估**：保持 `OpenStrict` 同 fd 锁（符合规格 §6.3），同时让旧 `wal.Open` 在保留 `.lock` 的基础上额外对数据 fd `acquireLock`，使数据 fd 成为共同互斥对象。该方案关闭双轨并存期间跨入口同时打开/追加的绕过风险，且不引入锁顺序反转/死锁（两者均非阻塞，`OpenStrict` 从不获取 `.lock`）。`Close` 伪代码显式覆盖 `lockFile == file`（严格实例）与 `lockFile != file`（旧实例）两种所有权，不重复释放。**可接受**。
- **兼容性核实**：仓库内旧 `wal.Open` 调用方为 `engine/persistence.go:49` 与旧测试；设计新增数据 fd 锁对单实例行为不变，现有 `wal/wal_test.go:135`（`.lock` 存在）、`:798-801`（双开 `ErrLocked`）、`:822-882`（跨进程 Ready 协议）语义保持。设计未修改 Engine/旧入口退场（属 `BLOCKER-01`/`BLOCKER-03`，范围外，声明正确）。
- **测试/验收**：双向互斥（两个打开顺序）、关闭后可重开、并发唯一胜出、`.lock` 兼容回归、可选跨进程测试；验收项明确。**可接受**。
- **风险提示（非阻塞）**：与旧二进制（仅锁 `.lock`）混跑时 `OpenStrict` 仍无法感知旧二进制持锁，这属于混合版本部署固有边界，本整改范围外；设计已声明旧入口仅过渡、不新增调用方。

### 3.2 MAJOR-02：`clientOrderId` 统一约束

- **设计裁定评估**：在 `wal/codec.go` 新增 `MaxClientOrderIDLength`/`ValidClientOrderID`/`strictClientOrderIDField`，复用已有 `validVisibleASCII` 语义，覆盖 7 类事件共 8 个字段（Accepted/Rejected/Opened/TradeExecuted 双字段/PartiallyFilled/Filled/Canceled）；`encodeStrictPayload`（`wal/codec.go:1776-1792`）已 marshal 后调用 `decodeStrictPayload`，编码路径自动覆盖；Apply 侧在 7 个 apply 函数 + `validateOrderRecord` 同步校验，Snapshot/Replay 经 `validateInvariants`→`validateOrderRecord` 自动覆盖；Planner 改调共享 helper。**覆盖完整、分层正确**。
- **核实细节**：严格 Codec 对 `requestId`/`idempotencyKey`/`clientId`/`key` 已存在 `validVisibleASCII` 校验，本次补 `clientOrderId` 与现有模式一致；`OrderFilledPayload` 复用 `applyOrderFill` 与 `validateStrictFillPayload`，无需额外分支。旧 `encodePayload`/`decodePayload` 不改，符合范围控制。
- **测试/验收**：7 类事件正反用例（含 1/64 字节、`!~` 边界；空/65/空格/控制/非 ASCII/`\x7f`/中文）、TradeExecuted 单字段污染、Apply 状态不变、`validateOrderRecord`、Snapshot 解码拒绝；断言 `ErrInvalidPayload`/`ErrInvalidOrder` 明确。**可接受**（仅 §6.2 定向命令包名问题见 `MINOR-REM-04`）。

### 3.3 MAJOR-03：Snapshot 退出 fail-open

- **设计裁定评估**：不新增宽松 API，保持三个入口签名不变，改为强制非空/合法/去重 expected markets 与 `>=1` expected max，否则在任何解析前返回新增 `ErrSnapshotInvalidConfig`；配置合法但不匹配时保留现有 `ErrSnapshotInvalidState`（Market 不匹配）/`ErrSnapshotInvalidPayload`（上限不匹配）。`LoadSnapshotFile` 先校验配置再读文件。与 `MAJOR-07` 通过 Snapshot 校验 hook 联动。**可接受**。
- **错误优先级与迁移**：设计显式选择“配置校验最前”，并识别出 `ledger/snapshot_test.go:139`（`DecodeSnapshotRecord([]byte("CXSNlegacy"), nil, 10)`）需迁移，另补无配置/空/零/重复/非法配置测试与合法配置下仍返回 `ErrSnapshotLegacyFormat` 的测试；`snapshot_test.go` 其余 Decode/Load 调用均传合法配置（独立 grep 核实），不会回归。**诚实、可验证**。
- **问题**：`validateExpectedSnapshotConfig`（§4.3.2 草拟）与 `buildMarketBindings`（§4.5.2 草拟）存在结构校验/去重逻辑重复，且 §4.3.2 声称复用但代码示意未复用（`MINOR-REM-05`）；§4.3.1 “nil/空跳过”表述不精确（仅 nil 跳过；非 nil 空 slice 当前会进入 `ValidateMarketsConfig` 报 `ErrSnapshotInvalidState`）。

### 3.4 MAJOR-04：Planner 幂等元数据与 Cursors 契约

- **设计裁定评估**：新增 `CommandMeta{ClientID, IdempotencyKey, Scope, RequestID, RequestHash, AccountID}` 作为 `PlaceInput`/`CancelInput` 唯一元数据来源，删除分散字段（独立 grep 确认仓库内除 `matching/planner_test.go` 外无调用方）；统一校验 Scope/AccountID/标识符/非零 Hash，按规格 §4.2 复算并拒绝不一致（`ErrRequestHashMismatch`）；只读校验 `state.Cursors.ValidateState` 与输入 WAL/Command/Event 序列及 Order/Reservation/Trade/Journal ID 与 Cursors 精确匹配；不修改状态；`OriginalResponseSummary` 继续确定性映射。**与规格 §5.1/§5.2 一致，未越界实现 Engine Lookup/Replay**。
- **可实施性问题**：
  1. 现有 `wal`/`matching` 已有函数名 `validateCommandMeta(clientID, key, requestID string)`（`matching/planner.go:49-60`，被 `buildBatch` `:246`、`planOrder` `:327`、`planRejectedMarket` `:779`、`PlanCancel` `:824` 调用）；Go 不支持重载，设计的同名新函数需明确替换/改名及调用方迁移（`MINOR-REM-02`）。
  2. `state.Cursors.ValidateState(state)` 失败返回 `ErrInvalidState`（`ledger/cursor.go:40-97`），而 §7.4 验收要求返回 `ErrCursorMismatch`；需明确包装映射（`fmt.Errorf("%w: %v", ErrCursorMismatch, err)`）或调整断言（`MINOR-REM-02`）。
  3. 设计 §4.4.2 称“移除/收紧 buildBatch 的冗余回填逻辑”，但 `matching/planner.go:247-249` 现有实现已拒绝零 hash、无回填；现状表述需修正（`MINOR-REM-09`）。
- **测试/验收**：零/篡改 Hash、非法元数据、Cursors 偏移/0/MaxUint64、Cancel 账户不匹配、状态/输入不变性、元数据透传与拒绝摘要断言均明确。**可接受（附条件：解决 MINOR-REM-02）**。

### 3.5 MAJOR-05：`AddMarket` 生命周期与 Genesis/市场不变量

- **设计裁定评估**：移除导出 `AddMarket` 及仅为其服务的 `validateMarketBinding`（独立 grep 确认仅 `market_test.go`/`order_test.go` 使用）；不引入未持久化生命周期字段，保持 `StateStore`/Clone/Snapshot/DeepEqual 语义；`NewGenesisState` 改为显式 `markets []MarketBinding, maxIdempotencyEntries uint64`，拒绝空市场/重复/结构非法/零上限；新增 `buildMarketBindings`；明确静态不变量只做结构+orderbook 对应，运行时 `validateMarketActive`/模拟入账资产 ACTIVE 校验保留。**安全合理，比生命周期标记更简单且符合“Genesis 不可变”语义；对残余风险（`Markets` 导出 map 仍可被直接修改）已记录**。
- **调用方/测试影响核实**：仓库内 `NewGenesisState` 调用点与设计所列一致（`ledger/idempotency_test.go:44`、`matching/planner_test.go:64` 单参；`ledger/batch_validation_test.go:11,51` 传 nil；`snapshot_test.go` 均合法）；`AddMarket` 测试迁移文件在 §3.1 白名单内。仓库外调用方未知已标 `UNKNOWN`（§8.2），诚实。文件放置偏差（规格 §8 期望 `ledger/market.go` 承载 `NewGenesisState`，实际在 `ledger/idempotency.go`）设计明确不强制迁移以避免扩大 diff，可接受。
- **测试/验收问题（需修正）**：`TestMarketAssetDisabledRejectsNewTradingButKeepsHistory` 行写“将资产置 DISABLED/删除后验证静态不变量与全局快照校验”，预期“静态/历史状态校验不因停用失败”。经核实，**删除**被历史 Journal 引用的资产会导致 `projectJournal`（`ledger/journal.go:192`）以“asset not found”失败（`ledger/state.go:358-367`），且系统无删除资产事件（`ledger/apply.go:422-451` 仅状态切换）；另外 Genesis 无账户时运行时错误先是 `ErrAccountNotFound` 而非 `ErrAssetNotFound`。需将测试限定为 DISABLED 场景，或明确删除断言为拒绝并构造账户/资产夹具（`MINOR-REM-03`）。
- `TestNoExportedAddMarket` 非可执行测试，实际依赖 §6.3 grep + 编译/`go vet`，可接受但建议在报告中明确其为审查项而非自动化测试（`INFO-REM-05`）。

### 3.6 MAJOR-06：旧 Reservation 拒绝测试补正

- **设计裁定评估**：在 `validateApplyEnvelope` 中、`validateResultAgainstEvents` 之前加入命令级事件集合/旧载体前置校验，旧两事件载体返回 `ErrLegacyReservationCarrier`（包装 `ErrInvalidBatch`），合法批次不命中；保留 `applyFundedOrderBatch` 白名单作为纵深防御；测试使用完整合法幂等信封/游标/AccountVersionChanges，断言 `ErrLegacyReservationCarrier` & `ErrInvalidBatch` 且非 `ErrInvalidIdempotency`，状态 DeepEqual 不变，并覆盖 Created/Consumed/Released 与合法批次回归。**方案正确、测试触达目标分支、状态不变断言合理**。
- **核实依据**：`setupCreditState` 游标确为 4/4/4（`ledger/journal_test.go:12-30`），seq=5 信封与结果字段与 `validateApplyEnvelope`（`ledger/batch_validation.go:11-84`）匹配；旧载体事件组合与 `validateOrderCommandEventSet` 判定吻合；`ErrInvalidBatch` 定义于 `ledger/state.go:15`（同包可引用，无需改 `state.go`）。错误优先级变化已在设计 §4.6.3 记录并有测试断言。**可接受**。
- 细微建议：`validateOrderCommandEventSet` 的合法白名单与 `applyFundedOrderBatch`（`ledger/order.go:261-291`）保持同步，建议实现时直接复用同一 helper 减少漂移（设计已建议）；不阻塞。

### 3.7 MAJOR-07：`OpenStrict` 错误分类、失败清理、Snapshot 持锁校验与测试矩阵

- **设计裁定评估**：给出完整错误矩阵并消除“严格解码失败默认归旧格式”问题；定义只读、确定性的旧 domain payload 形状探测（顶层无 `accountVersionChanges`、旧 `payloadBatch` 键集子集、事件 `data`/`idempotencyResult` 含大写旧字段），与旧 `payloadBatch`（`wal/codec.go:143-152`）、`encodePayload`（`:2855-2884`）、`domain/events.go`（无 json tag，字段大写；`EventBatch:232-241`）实际形状吻合；不调用旧 `decodePayload`、不修改文件。部分头规则（短尾帧包装 `ErrTruncatedRecord` 归 `ErrCorruptWAL`）明确；`ErrUnsupportedWALFormat` 仅用于完整帧头 magic/version/recordType。方向与规格 §6.3 一致。**可接受（附条件）**。
- **Snapshot 持锁校验**：新增 `SnapshotValidator`/`StrictOpenOption`/`WithSnapshotValidator`/`ErrSnapshotValidationRequired`，在 `OpenStrict` 持 WAL 排他锁、扫描后、`SeekEnd` 前调用 validator；无 validator 时对 CXS3 Snapshot fail-closed。回调方式避免 `wal`→`ledger` 循环依赖，合理。**需注意**：hook 仅传 `(snapshotPath, walLastSequence)`，无法在回调内检查规格 §6.1/§6.3 要求的 WAL 记录 `S` 的 `CommandSequence`/末尾 `EventSequence` 边界；设计已明确完整 Recovery 属 `BLOCKER-03` 范围外，但应记录未来接口需扩展（`MINOR-REM-08`）。
- **失败清理**：既有 WAL 拒绝路径不创建文件/不修改字节；新路径 `syncDir`/非锁 `acquireLock` 失败清理新建 WAL 与新建目录；`ErrLocked` 并发例外不 unlink 文件（避免破坏他人持锁 inode），设计明确记录例外并需测试。**安全性优先合理**，但该例外与规格 §6.3“失败路径目录条目不变”的字面要求存在差异，应作为显式接受的例外记录；清理顺序（先 unlink 再释放锁 vs 关闭释放）应固定；包级可变注入变量需约束（`MINOR-REM-07`）。
- **可实施性问题**：
  1. 现有 `classifyStrictScanError(err error)`（`wal/open_strict.go:185-197`）在 `OpenStrict` 调用处（`:126-131`）**已拿不到原始 payload**；而旧 domain 探测需要 payload。设计未指定在 `scanStrictFile` 的 `decodeStrictEventBatch` 失败处（`wal/wal.go:578-581`，此处 `payload` 可用）进行探测/包装，还是扩展错误类型携带 payload。这是实现前必须明确的集成点（`MINOR-REM-01`）。
  2. “非普通 WAL 文件 → `ErrUnsupportedWALFormat`”的测试：现有 `open_strict.go:100-112` 先 `os.OpenFile(absPath, O_RDWR)` 再检查 `IsRegular`；若测试用目录占位，`O_RDWR` 打开目录会先返回 `EISDIR` OS 错误而非 `ErrUnsupportedWALFormat`。需指定可打开的非普通文件（如 FIFO）或明确目录场景错误分类（`MINOR-REM-06`）。
  3. `wal/open_strict_test.go:42-155` 行号引用略超实际文件（147 行）（`MINOR-REM-09`）。
- **测试/验收**：矩阵覆盖旧 WAL、不支持 magic/version/recordType、flags/头结构/CRC/截断/序号缺口重复乱序、未知/旧/空 Snapshot、空文件、锁竞争/并发/inode 替换/失败注入、目录与 SHA-256 不变、validator 持锁性；覆盖较完整。**可接受（附条件：解决 MINOR-REM-01/06/07）**。

### 3.8 MINOR-03：移除严格扫描截断分支与 Snapshot 键顺序语义

- **设计裁定评估**：`scanStrictFile` 去掉 `allowTruncate` 参数与截断分支，调用点更新（独立核实仅 2 处调用 `wal/open_strict.go:126`、`wal/wal.go:316`）；旧 `scanFile` 旧路径截断保留（属旧路径范围外）。Snapshot 解码接受任意合法对象键顺序、重复/未知/缺失/类型/排序错误仍拒绝、编码保持规范确定性字节；测试覆盖重排键可解码且重编码字节一致。**可接受**。
- **规格解释提示**：规格 §6.1 文字“确定性键排序”可能被读作解码必须拒绝非规范顺序；设计选择“编码确定性强制、解码不因键顺序拒绝”并在 §4.8.2/§8.2 明确请求确认，未偷偷扩大实现，处理诚实。作为审查意见：该解释合理（JSON 对象键顺序无语义、Go 结构体编码顺序为字段声明序），但应由用户/Maintainer 确认并记录为设计裁定（`INFO-REM-02`）；若要求解码强制键顺序，应另立规格澄清/任务，不在本整改内擅自实现。

---

## 4. 范围控制与文件白名单审查

### 4.1 范围控制

- 设计 §1.2 明确排除：`BLOCKER-01`（Engine/HTTP）、`BLOCKER-02`（幂等运行时 Lookup/Replay/并发屏障）、`BLOCKER-04`（lifecycleMu/Close 语义）、`BLOCKER-05`（FZ-01～FZ-11/SIGKILL/故障注入/模型）、`BLOCKER-06`（管理/模拟入账/资金模式 Planner 与 10 类命令 Engine API）、`BLOCKER-03` 完整 Recovery 编排（仅覆盖 `OpenStrict` 安全边界与 Snapshot 校验 hook 最小部分并明确不声称完成 Recovery）、`MAJOR-08` 范围外文件（`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 删除、既有 `docs/*`）、`MINOR-01/02/04` 文档类问题、真实断电语义（`UNKNOWN`）、Commit/Push/部署。**与 Manifest §6 授权边界一致，未见隐藏扩围**。
- 经核实，方案未要求修改 `engine/*`、`main.go`、`server.go`、`domain/*`、旧 `ledger/apply.go` 分支、`main.go`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` 等；未声称完成 BLOCKER/Recovery/FZ。**范围控制通过**。
- 设计明确“旧入口仅过渡、不新增调用方”，未借 MAJOR-01 把旧 `wal.Open` 合法化为 Stage 3.6 在线路径；BLOCKER-03 旧路径退场仍开放。**正确**。

### 4.2 文件白名单 vs 禁止列表

- 白名单与 Manifest §6 潜在清单对比：列入 `wal/open_strict.go`、`wal/wal.go`、`wal/codec.go`、`ledger/idempotency.go`、`ledger/market.go`、`ledger/order.go`、`ledger/snapshot.go`、`ledger/batch_validation.go`、`matching/planner.go` 及对应测试文件；**未列入 `ledger/state.go`**，理由为不新增未持久化字段、不改变 Clone/Snapshot/DeepEqual 语义；Manifest §6 标注“待 M-D1 明确”，本设计已明确说明，且经核实本整改确无修改 `state.go` 的必要（`ErrInvalidBatch` 等 sentinel 在同包 `state.go:15` 可直接引用，`validateOrderRecord` 在 `order.go`，不变量聚合在 `state.go:195-268,374` 无需变更）。**接受该排除**。
- 白名单文件逐个存在性已核实（`wal/open_strict.go`、`wal/wal.go`、`wal/codec.go`、`ledger/idempotency.go`、`ledger/market.go`、`ledger/order.go`、`ledger/snapshot.go`、`ledger/batch_validation.go`、`matching/planner.go`、`wal/open_strict_test.go`、`wal/wal_test.go`、`wal/codec_test.go`、`ledger/apply_test.go`、`ledger/reservation_test.go`、`ledger/batch_validation_test.go`、`ledger/idempotency_test.go`、`ledger/market_test.go`、`ledger/order_test.go`、`ledger/snapshot_test.go`、`matching/planner_test.go` 均存在）。
- 白名单未包含 `wal/append_expected_test.go`、`ledger/journal_test.go` 等；经核实这些文件不因本整改需变更（`append_expected_test.go` 不调用 `OpenStrict`/`scanStrictFile`；`journal_test.go` 的 `setupCreditState` 仅被复用）。**无遗漏**。
- 禁止列表覆盖 §3.2 范围外文件（`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/*`、既有 `docs/*`、`engine/*`、`main.go`、`server.go`、`domain/*`、`ledger/apply.go` 等），与 Manifest §6/MAJOR-08 一致。**通过**。
- 注意：§3.1 表格将 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md` 列为“当前设计阶段唯一允许写入文件”，其实现阶段应不再改动（补充说明已写“后续阶段文档产物由对应任务与授权单独允许”），建议 M-D3 实施时不要把设计文档混入实现 diff（`INFO-REM-06`）。

### 4.3 设计阶段未修改代码/其他文档的核实

- `git status --short` 与设计 §9.1 声明一致：设计阶段只新增 `docs/STAGE3_6_REMEDIATION_DESIGN.md`；`ls -lt` 显示设计文档 mtime（2026-12-22T19:32:12）晚于所有被审查源码/测试文件（最新 `matching/planner.go` 18:56:55、`ledger/batch_validation.go` 18:56:06、`ledger/idempotency.go`/`order.go` 18:54:41、`ledger/snapshot.go` 18:46:59、`wal/*` 17:32、`ledger/market.go` 2026-12-19），未发现设计阶段修改源码的迹象。
- `git diff --stat` 20 files / 665 insertions / 2098 deletions 与设计 §2.1 一致；D3 审查记录为 663 insertions，差异 2 行无法仅凭当前工作区独立归因（与 D4 授权更新 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md` 的时间线相符，但不能排除其它 docs 更新），仅作观察记录，不据此认定设计越权（`INFO-REM-03`）。
- 本报告仅新增 `docs/STAGE3_6_REMEDIATION_DESIGN_REVIEW.md`；未修改设计文档、源码、测试、其他文档；未执行 Git 写操作。

---

## 5. 问题清单

> 严重程度：`BLOCKER` / `MAJOR` / `MINOR` / `INFO`。本次审查 **0 项 BLOCKER、0 项 MAJOR**；以下均为 MINOR/INFO，不改变整体架构与范围。

| 编号 | 严重程度 | 问题 | 证据 | 影响 | 建议动作 |
|---|---|---|---|---|---|
| **MINOR-REM-01** | MINOR | **`MAJOR-07` 旧 domain payload 探测与错误分类的集成点未指定**：矩阵要求按 payload 形状区分 `ErrLegacyWALFormat`/`ErrCorruptWAL`，但现有 `classifyStrictScanError(err error)` 只接收 error，`OpenStrict` 调用处已无 payload；设计未说明在 `scanStrictFile` 的 `decodeStrictEventBatch` 失败处（payload 可用）探测并包装，还是让错误类型携带 payload | `wal/open_strict.go:126-131,185-197`、`wal/wal.go:569-581`、设计 §4.7.2 | 实现者可能误分类或把探测放到错误位置，导致旧格式/新格式损坏错误 sentinel 不可预测，影响验收断言 | 在设计或实施前明确：在 `scanStrictFile` 严格 payload 解码失败处调用只读探测并按结果包装 `ErrLegacyWALFormat`/`ErrCorruptWAL`（或定义携带 payload 的内部错误），`classifyStrictScanError` 再按 sentinel 归类；补对应表驱动断言 |
| **MINOR-REM-02** | MINOR | **`MAJOR-04` Planner 新校验入口与既有函数重名、`ValidateState` 错误映射不一致**：`matching/planner.go:49-60` 已有 `validateCommandMeta(clientID, key, requestID string)`（被 `:246` 等调用），设计新函数同名且签名不同（Go 不支持重载）；`validateCursorInputs` 计划调用 `state.Cursors.ValidateState(state)`，其失败返回 `ErrInvalidState`（`ledger/cursor.go:40-97`），与 §7.4 要求的 `ErrCursorMismatch` 不一致 | `matching/planner.go:49-60,246,327,779,824`、`ledger/cursor.go:40-97`、设计 §4.4.2/§7.4 | 直接照搬可能编译失败；若仅按 sentinel 断言，状态游标不一致场景的错误不是 `ErrCursorMismatch`，验收可能失败 | 明确规定替换/重命名旧 helper（并同步 `buildBatch` 等调用），或新 helper 采用不同名；将 `ValidateState` 错误包装为 `ErrCursorMismatch`（保留原因）或在验收中明确该场景断言语义 |
| **MINOR-REM-03** | MINOR | **`MAJOR-05` 测试用例“删除资产仍通过静态/快照校验”不成立**：历史 Journal 引用的资产被删除会触发 `projectJournal` “asset not found” 使 `validateInvariants` 失败；系统也无删除资产事件（仅 `CHANGE_ASSET_STATUS` 切换 ENABLED/DISABLED）；此外 Genesis 无账户时运行时交易先报 `ErrAccountNotFound` 而非 `ErrAssetNotFound` | 设计 §4.5.4 `TestMarketAssetDisabledRejectsNewTradingButKeepsHistory`/`TestGenesisEmptyAssetsAllowedAndRuntimeRejectsTrading`；`ledger/state.go:358-367`、`ledger/journal.go:192`、`ledger/apply.go:422-451`、`ledger/market.go:67-85` | 测试预期与实现不一致，可能出现“正确实现导致测试失败”，或验收范围被误解 | 将历史保留场景限定为资产 DISABLED（静态/快照仍通过，新交易被拒）；删除场景若要保留，应断言静态/解码拒绝；Genesis 运行时交易测试先通过合法管理事件创建账户，再断言 `ErrAssetNotFound`（或明确接受 `ErrAccountNotFound`） |
| **MINOR-REM-04** | MINOR | **§6.2 定向测试命令的包名/正则与测试名不匹配**：`TestStrictClientOrderIDValidation` 设计放在 `wal/codec_test.go`（§4.2.4），但 `./ledger/ -run` 列表包含 `TestStrictClientOrderID` 而 `./wal/` 列表未包含；`TestOpenStrictAndLegacy` 无对应测试名；`TestStrictScanNoTruncateSignatureAndBehavior`（§4.8.1）不被 `TestStrictScanNeverTruncates` 覆盖；`TestValidateOrderRecordRejectsInvalidClientOrderID`（§4.2.4）未在 ledger 正则中明确列出 | 设计 §4.2.4、§4.7.6、§4.8.1、§6.2 | 实施后按 §6.2 执行可能漏跑新测试，产生虚假“已验证”印象 | 按实际测试名与所在包逐一对齐 §6.2 正则，确保覆盖全部新增测试（含 wal 的 Codec/MINOR-03 测试与 ledger 的 order 记录测试），删除不存在名称 |
| **MINOR-REM-05** | MINOR | **`MAJOR-03` helper 重复与现状表述小误差**：§4.3.2 `validateExpectedSnapshotConfig` 与 §4.5.2 `buildMarketBindings` 重复实现结构校验/去重，§4.3.2 文字称可复用但示例未复用；§4.3.1 称 `expectedMarkets == nil/空` 均“跳过比较”，实际非 nil 空 slice 不跳过，会进入 `ValidateMarketsConfig` 返回 `ErrSnapshotInvalidState`（仅 `nil` 跳过） | 设计 §4.3.1/§4.3.2/§4.5.2；`ledger/snapshot.go:1159-1172` | 两套校验存在漂移风险；现状描述不精确可能误导测试/审查 | 统一为一个 helper（例如 Snapshot 配置校验调用 `buildMarketBindings` 并转换错误为 `ErrSnapshotInvalidConfig`）；修正现状表述，明确新行为下 nil 与空 slice 均返回 `ErrSnapshotInvalidConfig` |
| **MINOR-REM-06** | MINOR | **`MAJOR-07` “非普通 WAL 文件”测试预期对目录不可达**：`OpenStrict` 先 `os.OpenFile(absPath, O_RDWR)`，目录占位会先返回 `EISDIR` OS 错误，无法到达 `info.Mode().IsRegular()` 的 `ErrUnsupportedWALFormat` 分支 | `wal/open_strict.go:100-112`、设计 §4.7.1/§4.7.6 | 按目录构造测试会得到 OS 错误而非断言的 `ErrUnsupportedWALFormat`，测试设计需澄清 | 明确测试使用可 `O_RDWR` 打开的非普通文件（如 FIFO/特殊文件）或设计对目录路径给出明确分类；在矩阵与测试行写清构造方式与期望 sentinel |
| **MINOR-REM-07** | MINOR | **`MAJOR-07` 失败清理例外与测试注入钩子细节**：(a) 新路径 `acquireLock` 返回 `ErrLocked` 时不删除已创建 WAL、目录不保证不变，与规格 §6.3“失败路径目录条目/字节不变”字面不符（设计以“不 unlink 他人持锁 inode”解释）；(b) `syncDir` 失败清理顺序写作“先 unlink 持有锁再释放 / 或关闭释放锁”两可；(c) 生产文件新增包级可变注入变量 `strictAcquireLock`/`strictSyncDir`/`strictRemove`/`strictOpenHook` | 设计 §4.7.4 B.2/C；规格 §6.3 步骤 4；`wal/open_strict.go:65-97` | 例外未明确接受会导致验收口径分歧；清理顺序不确定影响确定性测试；全局可变钩子在并行/`race` 下可能污染或竞争 | 在设计/验收中显式记录 `ErrLocked` 并发例外为已接受规则并配测试断言；固定并写明清理顺序（建议持锁 unlink→释放→关闭→移除本次新建空目录）；保证测试 `defer` 复位且不并行，或在设计中说明为何不采用 option/结构注入 |
| **MINOR-REM-08** | MINOR | **`SnapshotValidator(path, walLastSequence)` 无法覆盖完整 Recovery 边界校验**：规格 §6.1/§6.3 要求 Snapshot 游标命中 WAL 真实记录 `S` 且记录 `CommandSequence`/末尾 `EventSequence` 与 Cursors 一致，而回调仅获 `lastSeq` 与路径，拿不到已扫描 WAL 记录 | 设计 §4.7.3；规格 §6.1/§6.3 | 本整改范围内可接受（设计已声明完整 Recovery 属 `BLOCKER-03` 范围外），但未来 Recovery 接入时该 hook 需扩展，否则无法在持锁回调中完成边界校验 | 在设计中明确标注该 hook 为“仅 Snapshot 自身严格校验 + 尾序号”的最小边界，完整 WAL 记录边界校验与回调接口扩展归 `BLOCKER-03` 另行设计/授权；避免把当前签名误认为最终 Recovery 契约 |
| **MINOR-REM-09** | MINOR | **少量现状/行号引用不精确**：(a) `wal/open_strict_test.go:42-155` 实际文件 147 行（测试函数在 `:42`、`:69`）；(b) 设计 §4.4.2 称 `buildBatch` 存在零 Hash “回填逻辑”，实际 `matching/planner.go:247-249` 已拒绝零 Hash、无回填；(c) 部分 `ledger/order.go` 行号（如 `:711`）落在函数内约 5 行偏差 | 设计 §2.2、§4.4.2、§4.7.6；`wal/open_strict_test.go`（147 行）、`matching/planner.go:247-249` | 轻微影响追溯精度，不影响结论 | 实施/修订文档时修正行号与现状描述 |
| **INFO-REM-01** | INFO | **新增导出 API 供确认**：`wal.SnapshotValidator`/`StrictOpenOption`/`WithSnapshotValidator`/`ErrSnapshotValidationRequired`/`MaxClientOrderIDLength`/`ValidClientOrderID`、`ledger.ErrSnapshotInvalidConfig`/`ErrLegacyReservationCarrier`、`matching.CommandMeta`/`ErrInvalidCommandMeta`/`ErrRequestHashMismatch`/`ErrCursorMismatch` | 设计 §3.1、§4.2.2、§4.3.2、§4.4.2、§4.6.2、§4.7.3、§8.2 第 5 项 | 属于新增导出 API，不删除现有 API；需记录设计审查/用户接受 | 在实施授权或状态记录中记录这些新增 API 已获接受；如用户要求最小导出面，可在实施前再收敛命名 |
| **INFO-REM-02** | INFO | **`MINOR-03` Snapshot 解码键顺序裁定需确认**：设计选择“编码确定性强制、解码接受键重排、重编码规范字节一致”，对规格 §6.1“确定性键排序”作解释性裁定 | 设计 §4.8.2、§8.2 第 6 项；规格 §6.1 | 若被用户/Maintainer 读作解码必须拒绝非规范键顺序，则需规格澄清/另立任务；当前未擅自扩大 | 在 M-D3 授权记录中明确接受该裁定；如不接受则先澄清规格，不在实施中静默改变 |
| **INFO-REM-03** | INFO | **基线/只读合规与 diff 差异观察**：实际 `git diff --stat` 为 665 insertions（设计 §2.1 一致），D3 记录为 663；所有源码 mtime 早于设计文档 | 本次命令输出；`ls -lt`；D3 §2.1 | 2 行差异无法仅凭当前工作区归因（时间线与 D4 授权更新状态文档相符）；未发现设计阶段修改源码迹象 | 若需完全审计，由 Maintainer 在状态记录中说明 D3→当前工作区的文档变更来源；本审查不据此提出越权结论 |
| **INFO-REM-04** | INFO | **残余风险已记录但仍在**：移除 `AddMarket` 后 `StateStore.Markets` 仍为导出 map，包外/直接 map 修改不被阻止；`Markets` 在 Snapshot 中仅为校验副本 | 设计 §4.5.2/§8.1；`ledger/state.go:44`、`ledger/market.go` | 不可变 Genesis 契约主要靠 API 移除+测试+审查，而非类型级封装 | 在设计/实施报告中保留该残余风险声明；后续 Engine/架构任务评估只读封装，不在本整改扩大范围 |
| **INFO-REM-05** | INFO | **`TestNoExportedAddMarket` 不是可执行断言**：设计承认其为“代码审查/编译性验证”，实际依赖 `grep -rn "AddMarket"` 与编译/`go vet` | 设计 §4.5.4；§6.3 | 验收证据需以 §6.3 grep 输出为准，避免误以为存在自动化测试 | 报告中把该验收项标为静态检查项；保持 §6.3 grep 为验收依据 |
| **INFO-REM-06** | INFO | **§3.1 白名单混入设计文档本身**：表格列出 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md`（当前设计阶段唯一允许写入），补充说明后续文档由单独任务授权 | 设计 §3.1 表格及补充 | M-D3 diff 不应包含设计文档改动，否则与“仅实现代码/测试”范围混淆 | 实施阶段 `git diff --name-only` 验收时明确排除设计文档自身，只核对实施白名单文件 |

---

## 6. 测试设计与验收标准可验证性评估

1. **覆盖度**：`MAJOR-01`～`MAJOR-07` 与 `MINOR-03` 均有对应测试设计（表驱动/具体构造/错误 sentinel/状态或文件不变断言），并给出 §6 基线命令与 §6.2 定向命令、§6.3 范围/静态 grep 验收；总体**可验证**。
2. **错误语义断言**：主要使用 `errors.Is` 断言 sentinel（`ErrLocked`、`ErrCorruptWAL`、`ErrLegacyWALFormat`、`ErrUnsupportedWALFormat`、`ErrSnapshotInvalidConfig`/`State`/`Payload`、`ErrInvalidPayload`、`ErrInvalidOrder`、`ErrLegacyReservationCarrier`、`ErrInvalidBatch`、`ErrInvalidCommandMeta`/`ErrRequestHashMismatch`/`ErrCursorMismatch`），可执行且清晰；`MINOR-REM-02`/`04` 需修正两处映射/命令。
3. **非破坏/失败清理断言**：明确要求目录条目列表、文件字节/SHA-256 不变、无 `.lock`/临时文件产生；`ErrLocked` 并发例外需按 `MINOR-REM-07` 显式记录并测试。
4. **验收清晰区分“预期”与“已执行”**：设计顶部及 §2.1、§6、§7、§9.1 均声明本阶段未执行整改后测试/race/故障注入；§6 命令为实施后强制要求，未执行项要求标 `NOT COVERED`/`UNKNOWN`；符合诚实性要求。
5. **未越界声称**：未声称完成 Engine/HTTP/Recovery/管理 Planner/FZ-01～FZ-11；未把 `go test ./...` 作为 FZ 替代；真实断电保持 `UNKNOWN`；符合 D3 §8.4 建议。

---

## 7. 是否允许进入实施（仅审查建议）

- **审查建议**：本整改设计可在落实 §5 中 `MINOR-REM-01`～`MINOR-REM-07` 的条件后进入 M-D3 整改实施；这些条件均为实现细节/测试设计/文档澄清，不要求扩大 §3.1 文件白名单，不改变总体架构方向，不要求修改规格（`INFO-REM-02` 需确认）。
- **程序要求**：实施前仍须取得用户对 M-D3（整改实施）的**明确授权**（Manifest D5 要求“M-D2 通过及范围确认”）；本报告的 `CONDITIONAL PASS` **不构成实施授权**，也不构成 Commit/Push/合并/部署授权。
- **建议实施前置确认项**：
  1. 用户/Maintainer 确认接受 §4 所列新增导出 API（`INFO-REM-01`）与 `MINOR-03` 键顺序裁定（`INFO-REM-02`）；
  2. 用户/Maintainer 记录接受 `MAJOR-07` 新目录初始化的 `ErrLocked` 并发例外（`MINOR-REM-07`）；
  3. Implementer 在实施前按 `MINOR-REM-01`/`02` 明确集成点与函数命名/错误映射，按 `MINOR-REM-03`/`04`/`05`/`06` 修正测试设计与覆盖命令。
- **实施验收关注点**：实施后必须实际执行 §6 全部基线/定向/race 命令并逐项记录；任何未执行项标 `NOT COVERED`/`UNKNOWN`；`git diff --name-only` 仅含 §3.1 实施白名单文件；不得触碰 §3.2 范围外文件或回退 `MAJOR-08` 所列改动。

---

## 8. 独立性、限制与未确认事项

### 8.1 独立性声明

- 本报告由独立 Reviewer agent 编写，独立于整改设计（Design agent）、Maintainer 与未来 Implementer；未参与被审查设计的起草、讨论或代码/测试编写；未接受设计文档的现状陈述作为替代证据，所有关键现状均以本次实际源码/测试/命令核实。
- 本审查仅只读访问仓库与执行只读命令（见 §2.2），仅创建本报告文件；未修改 `docs/STAGE3_6_REMEDIATION_DESIGN.md`、任何源码、测试或其他文档；未执行 Git 写操作。

### 8.2 限制与无法确认事项

1. **仓库外调用方**：`AddMarket`/`NewGenesisState`/`matching.Plan*`/`wal.Open`/`wal.OpenStrict`/`ledger.LoadSnapshotFile` 的仓库外调用方无法从仓库内容确认（`UNKNOWN`）；仓库内已 grep 核实（设计 §8.2 已记录）。
2. **历史 diff 归因**：D3 到当前工作区 `git diff --stat` 相差 2 insertions，无法仅凭当前工作区独立归因（时间线与 D4 授权文档更新相符）；不影响本审查对整改设计的结论（`INFO-REM-03`）。
3. **未执行的验证**：本审查未执行 race/覆盖率/故障注入/SIGKILL/FZ/真实断电测试；未验证整改后行为（尚无实施）；本报告仅评估设计文档、现状与验证计划的合理性与可验证性。
4. **设计裁定覆盖面**：`MINOR-03` 键顺序解释、新增导出 API 命名/接口面、`ErrLocked` 并发例外、`SnapshotValidator` 未来扩展等属需用户/Maintainer 确认或后续任务处理的事项，本报告已列为 INFO/MINOR，不擅自视为已批准。
5. **审查深度边界**：对与本整改相关的源码、规格、测试与命令进行了独立复核；未对全部 Stage 3.1～3.5 历史实现做全量逐行重审。

---

## 9. 最终声明

1. 本报告是 `PE-S36-REM-DR-001` Rev 1 的**独立整改设计审查报告**，结论为 **`CONDITIONAL PASS`**（附条件通过），仅表示 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md` 在落实所列 MINOR 条件后可接受为 M-D3 实施输入。
2. 本报告**不构成**整改实施授权、Commit/Push/合并/部署授权或 Stage 3.6 验收通过；实施授权需由用户另行明确给出。
3. `BLOCKER-01`、`BLOCKER-02`、`BLOCKER-04`、`BLOCKER-05`、`BLOCKER-06`、完整 Recovery（`BLOCKER-03`）、`MAJOR-08` 范围外文件处理、FZ-01～FZ-11 等仍不在本整改范围，本报告未对其作出任何完成或验收声明。
4. 本报告未修改被审查设计、生产代码、测试代码或其他文档；仅新增本文件 `docs/STAGE3_6_REMEDIATION_DESIGN_REVIEW.md`。

---

## 附录：关键证据索引

- 被审查整改设计：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md`（970 行，Task `PE-S36-REM-001` Rev 1）
- 上级问题来源：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md` §6 `MAJOR-01`～`MAJOR-07`、`MINOR-03`
- 授权/范围：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §4/§5/§6
- 权威规格：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（§4～§8、ADR-022）、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`
- 独立核实源码：`wal/open_strict.go`、`wal/wal.go`、`wal/codec.go`、`wal/lock_unix.go`、`ledger/market.go`、`ledger/idempotency.go`、`ledger/order.go`、`ledger/apply.go`、`ledger/batch_validation.go`、`ledger/snapshot.go`、`ledger/state.go`、`ledger/cursor.go`、`matching/planner.go`、`domain/events.go`、`engine/persistence.go:49`
- 独立核实测试：`wal/open_strict_test.go`、`wal/wal_test.go`、`wal/codec_test.go`、`ledger/apply_test.go`、`ledger/reservation_test.go`、`ledger/batch_validation_test.go`、`ledger/idempotency_test.go`、`ledger/market_test.go`、`ledger/order_test.go`、`ledger/snapshot_test.go`、`ledger/journal_test.go`、`matching/planner_test.go`
- 本次实际命令结果见 §2.2；未执行项见 §2.2 末尾声明。
