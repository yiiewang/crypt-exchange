# STAGE3-6_DESIGN_REMEDIATION_V1.md — Stage 3.6 流程偏离整改设计（安全/正确性/测试有效性）

> **文档性质：事前整改设计（PRE-IMPLEMENTATION REMEDIATION DESIGN / DESIGN ONLY）**
>
> - **Task ID / Revision**：`PE-S36-REM-001` / `Rev 1`（仅对当前输入版本与授权范围有效；范围或输入变化须由 Maintainer 更新任务并重新审查）。
> - **设计性质声明**：本文是针对独立事后设计审查报告 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md` 所列 `MAJOR-01`～`MAJOR-07`、`MINOR-03` 的**事前整改设计**，供后续独立设计审查（M-D2）与用户实施授权（M-D3）使用。本文**不是**既有实现的追认，**不是**实施完成报告，**不是**验收通过，也**不构成**任何代码修改、Commit、Push、合并或部署授权。
> - **设计日期**：2026-12-22。
> - **输入 Git 版本**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556`（`Implement Stage 3.5 funded orders, settlement, and matching planner`）+ 未提交脏工作区。创建本文档前 `git status --short` 共 33 项（18 个已跟踪 `M` + 2 个已跟踪删除 `D` + 13 个未跟踪文件）；本文档创建后为 34 项（新增本文档，未修改其他文件）。
> - **授权依据**：用户 2026-12-22 D4 决定方案 2（`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §4）及后续对整改任务启动的「授权」，D5 记录 Task `PE-S36-REM-001` Rev 1（Manifest §6）。本轮授权**仅限**整改设计与只读调查，并仅允许创建/写入本文件 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md`。
> - **权威输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`。
> - **未执行声明**：本文档阶段未修改任何生产代码、测试代码或其他文档；未执行任何 Git 写操作（无 Commit/Push/Reset/Checkout/Stash/修改索引）；未执行整改后测试、race、覆盖率或故障注入验证。文中所有“预期/验收”均是未来实施后的要求，不是已通过结果。

---

## 1. 目标、非目标与问题映射

### 1.1 目标

在**不扩大为完整 Stage 3.6 Engine/HTTP/Recovery 迁移**的前提下，针对独立设计审查确认的以下问题给出可实施、可测试、符合 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` 的整改设计：

| 问题编号 | 主题 | 本文设计章节 |
|---|---|---|
| `MAJOR-01` | 新旧 WAL 排他锁目标不一致（双轨并存绕过单写者） | §4.1 |
| `MAJOR-02` | `clientOrderId` 约束在严格 Codec、Apply、Snapshot 静态不变量中缺失/不一致 | §4.2 |
| `MAJOR-03` | Snapshot 启动配置校验可被 `expectedMarkets == nil` / `expectedMax == 0` 跳过（fail-open） | §4.3 |
| `MAJOR-04` | Planner 幂等元数据契约偏差（零 Hash 回填、未校验 Hash、无 `CommandMeta`、未校验 Cursors） | §4.4 |
| `MAJOR-05` | `AddMarket` 生命周期与 Genesis 不变量宽松（发布后仍可调用、零市场、可变默认上限） | §4.5 |
| `MAJOR-06` | 旧 Reservation 拒绝测试未触达目标分支（缺幂等信封，先因信封失败） | §4.6 |
| `MAJOR-07` | `OpenStrict` 错误分类、失败副作用、测试覆盖不足；Snapshot 校验未持锁执行 | §4.7 |
| `MINOR-03` | 严格扫描保留 `allowTruncate` 截断分支；Snapshot 解码对象键顺序语义未明确 | §4.8 |

### 1.2 明确非目标（本节范围外，不得由本设计声称解决）

以下项目**不在本整改任务范围**，不得在本设计授权的未来实施中顺带实现、修改或验收；需用户另行决定与授权：

1. `BLOCKER-01`：Engine 在线状态迁移至 `*ledger.StateStore`、HTTP/Server 适配、`main.go`/`server.go` 改造；
2. `BLOCKER-02`：幂等运行时 Lookup、同 Key/Hash 重放、Hash 冲突拒绝、并发同 Key 单写者屏障；
3. `BLOCKER-04`：Engine/ledger Snapshot 生命周期锁 `lifecycleMu`/`closing`、Close 等待进行中 Snapshot 与旧 `snapshot_stage236c_c9_test.go` 断言重写；
4. `BLOCKER-05`：FZ-01～FZ-11 目标测试、SIGKILL/故障注入/固定种子模型/最终验收证据；
5. `BLOCKER-06`：管理/模拟入账/资金模式 Planner 与 10 类 CommandType Engine 内部 API；
6. `BLOCKER-03` 的完整 Recovery 编排（Snapshot+Incremental vs Full Replay、WAL 记录 S 边界/前缀缺口/增量首条 S+1、启动恢复集成）；本设计仅覆盖其中属于 `OpenStrict` 安全边界与 `MAJOR-03`/`MAJOR-07` 的最小部分，**不声称完成 Recovery**；
7. `MAJOR-08`：`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 删除、既有 `docs/*` 等范围外文件/改动保持现状，未获再次授权前**禁止设计修改或回退**；
8. `MINOR-01`、`MINOR-02`、`MINOR-04` 等其他文档类问题（D2 已在上一轮按 D4 修正 `MINOR-01`；状态文档/Manifest 由 Maintainer 维护），本设计不授权修改它们；
9. 真实断电/硬件缓存丢失语义（保持 `UNKNOWN`）；旧 Stage 3.5 数据迁移/兼容读取（ADR-022 明确不迁移）；
10. Commit、Push、合并、部署，以及任何范围外生产/测试代码改动。

### 1.3 设计原则

- 最小化改动：优先复用现有函数/错误语义，不引入不必要的新持久化字段或 schema 变更；
- 规格优先：严格遵守 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` §4/§5/§6/§7 的约束；若审查问题与规格存在解释空间，在本文显式记录裁定与理由；
- 失败关闭（fail-closed）：无法证明配置一致、格式明确或校验完成时拒绝，不静默跳过、不自动修复、不截断、不覆盖旧文件；
- 可测试性：每个整改项给出具体测试用例、错误断言、文件/目录不变或状态不变断言；
- 独立可验证：所有结论以源码行号与命令证据标注；无法确认的标 `UNKNOWN`。

---

## 2. 输入版本、现状核查与已执行命令

### 2.1 本次设计阶段实际执行的只读命令与结果

以下命令本次在 `/data/workspace/crypt-exchange` 实际执行（只读）：

| 命令 | 实际结果 |
|---|---|
| `git status --short` / `git status --short \| wc -l` | 33 项：18 `M` + 2 `D`（`orderbook/orderbook.go`、`orderbook/orderbook_test.go`）+ 13 未跟踪（4 个 `docs/STAGE3_6_*` 输入 + `ledger/{batch_validation,batch_validation_test,cursor,idempotency,idempotency_test,snapshot,snapshot_test}.go` + `wal/{open_strict,open_strict_test}.go`） |
| `git rev-parse HEAD` / `git branch --show-current` | `dde668f5dc97990a0eec374cf320f4d44f5cf556` / `stage3-design` |
| `git diff --stat` | `20 files changed, 665 insertions(+), 2098 deletions(-)` |
| `go test -count=1 ./...` | PASS（`ok`：root `0.424s`、`domain` `0.006s`、`engine` `2.092s`、`ledger` `0.033s`、`matching` `0.008s`、`wal` `0.326s`） |
| `go vet ./...` | PASS（无输出，exit 0） |
| `git diff --check` | PASS（无输出，exit 0） |

未执行、不得声称执行：整改后任何测试、`go test -race -count=1 ./...`（本轮设计阶段）、覆盖率、故障注入、SIGKILL、FZ-01～FZ-11、任何 Git 写操作。审查报告 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md` §2.3 记录的既有 race/coverage 为审查阶段证据，不作为本设计阶段已执行结果。

### 2.2 关键现状与根因证据（源码行号）

| 问题 | 现状/根因证据 |
|---|---|
| `MAJOR-01` | 旧 `wal.Open` 在 `wal/wal.go:79-93` 打开并锁 `<path>.lock`，随后 `wal/wal.go:108` 打开数据文件，从不 `flock` 数据 fd；新 `wal.OpenStrict` 在 `wal/open_strict.go:113` 对数据 fd 执行 `acquireLock(file)`，但 `wal/open_strict.go:46-50` 仅允许 `.lock` 条目存在而不获取其锁。`wal/lock_unix.go:13-39` 的 `flock` 针对发起调用的 fd 生效，因此两种入口锁对象不同，可同时成功。 |
| `MAJOR-02` | Planner 在 `matching/planner.go:329-331`、`:782-784` 校验 `ValidVisibleASCII(ClientOrderID,64)`；严格 Codec 在 `wal/codec.go:990`、`:1131`、`:1194`、`:1253`、`:1256`、`:1311` 仅调用 `strictStringField`（`wal/codec.go:775-781` 只校验 JSON 字符串，不校验长度/字符集）；Apply 在 `ledger/order.go:434`、`:473`、`:509`、`:561`、`:611`、`:711` 等仅做非空或字段相等检查，无 1..64 可见 ASCII 约束；`validateOrderRecord`（`ledger/order.go:53-143`）也不校验 `ClientOrderID`。 |
| `MAJOR-03` | `ledger/snapshot.go:1159-1173` 仅在 `expectedMarkets != nil` 时比较 Markets；`ledger/snapshot.go:1174-1177` 仅在 `expectedMaxIdempotencyEntries != 0` 时比较上限；`LoadSnapshotFile`（`ledger/snapshot.go:2584-2593`）与 `DecodeSnapshotRecord`（`ledger/snapshot.go:2489-2527`）直接透传参数，调用方传 `nil/0` 即跳过校验（fail-open）。`wal.OpenStrict` 仅通过 `inspectSnapshotFormat`（`wal/open_strict.go:159-183`）检查 Snapshot 4 字节 magic，不解析 payload/配置。 |
| `MAJOR-04` | `matching/planner.go:333-339`（`planOrder`）、`:786-788`（`planRejectedMarket`）、`:827-831`（`PlanCancel`）在 `RequestHash == [32]byte{}` 时自动回填 hash；非零 hash 从未与命令字段复算比较；`PlaceInput`/`CancelInput`（`matching/planner.go:13-47`）字段分散，无统一 `CommandMeta` 类型/校验入口；Planner 不读取 `state.Cursors` 校验输入序列/ID，只在 `matching/planner.go:770` 计算 `PlacementSeq`。 |
| `MAJOR-05` | `ledger/market.go:105-121` 的 `AddMarket` 是公开方法，可在任意状态调用，且 `ledger/market.go:45-65` 要求资产已存在；`NewGenesisState`（`ledger/idempotency.go:213-244`）使用可变参数 `maxIdempotencyEntries ...uint64` 默认 `DefaultMaxIdempotencyEntries`，允许 `markets` 为空；`ledger/snapshot.go:1018-1020` 与 `:314-316` 却要求 markets 非空；`validateTradingInvariants`（`ledger/order.go:145-201`）只做结构校验、不要求市场资产存在（规格 §5.1 要求拆分为静态结构校验与运行时资产校验，但边界未文档化/测试不足）。 |
| `MAJOR-06` | `TestLegacyTwoEventReservationBatchRejected`（`ledger/apply_test.go:668-723`）与 `TestLegacyReservationApplyPathRemoved`（`ledger/reservation_test.go:10-47`）构造的 Batch 无 `IdempotencyKey`/`IdempotencyResult`，在 `ledger/apply.go:28-30` 即因 `idempotencyResult missing` 失败；即使补齐信封，`validateApplyEnvelope`（`ledger/batch_validation.go:11-84`）先执行 `validateResultAgainstEvents`（`ledger/batch_validation.go:80`、`:86-185`），对无 `OrderAccepted/OrderRejected/OrderCanceled` 的旧载体仍会在结果校验阶段以 `ErrInvalidIdempotency` 失败，无法触达 `applyFundedOrderBatch` 的事件白名单/计数校验（`ledger/order.go:261-291`）。 |
| `MAJOR-07` | `wal/open_strict.go:185-197` 的 `classifyStrictScanError` 将未匹配错误默认归为 `ErrLegacyWALFormat`，会把严格 payload/schema 解码错误（`ErrInvalidPayload`、`ErrUnknownJSONField`、`ErrDuplicateJSONField`、`ErrInvalidJSONInteger`）及 IO 错误误分类；`wal/open_strict.go:65-97` 新建 WAL 后 `acquireLock`/`syncDir` 失败未清理已创建 WAL/目录；`wal/open_strict_test.go:42-155` 仅 2 个测试函数，缺旧 WAL、不支持头、CRC/序号、未知 Snapshot magic、并发、inode、空文件、锁错误等覆盖；Snapshot 完整校验未在持锁期间执行。 |
| `MINOR-03` | `scanStrictFile`（`wal/wal.go:526-625`）仍有 `allowTruncate` 参数及 `wal/wal.go:545-550`、`:561-567`、`:615-621` 的截断/同步分支；当前调用 `wal/open_strict.go:126` 与 `wal/wal.go:316` 均传 `false`。`ledger/snapshot.go:709-790`（尤其 `parseStrictNode` `:733-757`）将对象解码为 `map[string]*jnode`，不校验对象键顺序；编码 `EncodeSnapshotPayload`（`ledger/snapshot.go:301-668`）使用固定 DTO 结构体字段顺序与排序后的切片，输出确定。 |

---

## 3. 文件范围白名单与禁止列表

### 3.1 未来整改实施（M-D3）允许修改的文件白名单（经 M-D2 审查与用户授权后生效）

> 本清单以 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §6 潜在范围为基础，并说明每个文件对应整改项；未列出的文件一律禁止修改。**本设计阶段不执行这些修改。**

| 文件 | 允许动作 / 整改项 |
|---|---|
| `wal/open_strict.go` | `MAJOR-01`（仅注释/边界，不改变同 fd 锁）、`MAJOR-07`（错误分类矩阵、失败清理、Snapshot 校验 hook/`ErrSnapshotValidationRequired`）、`MINOR-03`（移除 `allowTruncate` 调用参数） |
| `wal/wal.go` | `MAJOR-01`（旧 `Open` 在保留 `.lock` 的同时对数据 fd 获取排他锁，`Close` 释放数据锁）、`MAJOR-07`（旧入口不改变旧格式扫描/截断语义，仅共享锁目标）、`MINOR-03`（`scanStrictFile` 移除 `allowTruncate` 参数与截断分支；`ReadAllRecords` 调用更新） |
| `wal/codec.go` | `MAJOR-02`（新增 `MaxClientOrderIDLength`/`ValidClientOrderID`/`strictClientOrderIDField`，在严格编解码所有 `clientOrderId`/`takerClientOrderId`/`makerClientOrderId` 字段校验）；不修改旧 `encodePayload`/`decodePayload` 的旧格式行为 |
| `ledger/idempotency.go` | `MAJOR-05`（`NewGenesisState` 改为显式 `markets []MarketBinding, maxIdempotencyEntries uint64`，拒绝空市场/零上限；复用市场构建校验）；不新增持久化字段 |
| `ledger/market.go` | `MAJOR-05`（移除公开 `AddMarket` 及仅为其服务的 `validateMarketBinding`；提供 Genesis/启动配置共用的市场结构校验 helper） |
| `ledger/order.go` | `MAJOR-02`（所有订单/成交/撤单事件 payload 与 `validateOrderRecord` 的 `clientOrderId` 校验，复用 `wal.ValidClientOrderID`）；`MAJOR-06`（定义 `ErrLegacyReservationCarrier`；`applyFundedOrderBatch` 复用事件集合校验 helper）；`MAJOR-05`（补充市场资产静态/运行时边界注释与不变量说明，必要时测试辅助） |
| `ledger/snapshot.go` | `MAJOR-03`（新增 `ErrSnapshotInvalidConfig`，`DecodeSnapshotPayload`/`DecodeSnapshotRecord`/`LoadSnapshotFile` 强制非空 expected markets 与非零 expected max，移除 nil/0 跳过分支）；`MAJOR-02`（通过 `validateOrderRecord` 的静态不变量覆盖 Snapshot 订单校验）；`MINOR-03`（明确对象键顺序语义与确定性编码测试支持；不要求改解码器拒绝键顺序，除非测试需要辅助校验） |
| `ledger/batch_validation.go` | `MAJOR-06`（在 `validateApplyEnvelope` 中先执行命令事件集合/旧载体校验再执行 `validateResultAgainstEvents`，返回 `ErrLegacyReservationCarrier`/`ErrInvalidBatch`；提供事件集合校验 helper） |
| `matching/planner.go` | `MAJOR-04`（新增 `CommandMeta`、统一元数据校验入口、拒绝零/不匹配 `RequestHash`、Planner 只读校验 `state.Cursors` 与输入序列/ID 一致、错误 sentinel；`OriginalResponseSummary` 保持规格 §4.2 确定性派生而非调用方输入） |
| `wal/open_strict_test.go` | `MAJOR-01`/`MAJOR-07`/`MINOR-03` 的 WAL 专项测试 |
| `wal/wal_test.go` | `MAJOR-01` 旧入口锁兼容/互斥回归测试（`.lock` 文件存在断言保持） |
| `wal/codec_test.go` | `MAJOR-02` 严格 Codec `clientOrderId` 正反用例（不改变旧 codec 测试语义） |
| `ledger/apply_test.go`、`ledger/reservation_test.go` | `MAJOR-06` 旧 Reservation 载体拒绝测试补正（完整幂等信封/合法序号/AccountVersionChanges）；必要时 `MAJOR-02` Apply 拒绝用例 |
| `ledger/batch_validation_test.go`、`ledger/idempotency_test.go` | `MAJOR-05` 测试调用适配（`NewGenesisState` 提供合法市场/显式上限）；`MAJOR-02` 订单 Apply 拒绝用例可放对应测试文件 |
| `ledger/market_test.go`、`ledger/order_test.go` | `MAJOR-05` 移除 `AddMarket` 后的测试迁移；市场结构/运行时资产边界与 `clientOrderId` 校验测试 |
| `ledger/snapshot_test.go` | `MAJOR-03` 配置 nil/空/零/不匹配拒绝测试；`MINOR-03` 键顺序接受与重编码确定性测试；`MAJOR-02` Snapshot 非法 `clientOrderId` 拒绝测试 |
| `matching/planner_test.go` | `MAJOR-04` 元数据/校验/Cursors 测试与测试辅助更新（不再重置/回填零 Hash） |
| `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md` | 本文档（当前设计阶段唯一允许写入文件） |

补充：
- `ledger/state.go` **不在**白名单：本设计不新增 `StateStore` 未持久化字段（不引入 `sealed`/`genesisOpen` 等字段），避免 Clone/Snapshot/DeepEqual 语义变化。
- `wal/schema.go`、`wal/lock_unix.go` **不在**白名单：无 schema/锁原语改动需求；`wal/lock_unix.go` 的 `acquireLock` 直接复用。
- 后续阶段文档产物（如 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_REMEDIATION_V1.md`、实施报告、状态记录）由对应任务与授权单独允许，不在本设计授权内。

### 3.2 明确禁止修改/回退的文件（D4/MAJOR-08/范围外）

以下文件/变更保持工作区现状，本设计与后续整改实施均**禁止**触碰（除非用户逐项再次书面授权）：

- `CHANGELOG.md`、`AGENTS.md`、`Makefile`；
- `orderbook/orderbook.go`、`orderbook/orderbook_test.go`（已删除状态保持现状，不恢复、不进一步删除）；
- `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`、`README.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`；
- `engine/*`、`main.go`、`server.go`、`domain/*`、`ledger/apply.go`、`ledger/journal.go`、`ledger/reservation.go`、`ledger/settlement.go`、`ledger/orderbook.go`、`ledger/cursor.go`（除非 M-D2 发现必须并由用户另行扩围；本设计当前不需要修改这些文件）。

---

## 4. 逐项整改设计

> 每项包含：根因/现状、修改方案（接口/错误/校验点/清理）、兼容性与测试影响、测试设计与预期结果。

### 4.1 MAJOR-01：新旧 WAL 排他锁目标统一（单写者跨入口互斥）

#### 4.1.1 问题与设计裁定

- 规格 §6.3 明确 `wal.OpenStrict(path)` 是 Stage 3.6 唯一强制入口，并要求严格路径在**同一数据 fd** 上获取 `flock(LOCK_EX)`、在同一 fd 上扫描并保持同一 fd/锁追加，不得关闭重开。
- 当前旧 `wal.Open` 只锁 `<path>.lock` 文件，严格路径只锁数据 fd，双轨并存会导致两个入口同时成功。
- **裁定**：保持 `OpenStrict` 的同 fd 锁语义（不改为仅锁 `.lock`，避免违反规格 §6.3），同时让旧 `wal.Open` **额外获取数据 fd 的排他 `flock`**，使数据 fd 成为两条入口共同遵守的互斥对象。旧 `wal.Open` 的 `.lock` 文件创建与加锁保留（既有 `wal/wal_test.go:135` 断言 `.lock` 存在、`wal/wal_test.go:791-899` 锁互斥/跨进程测试兼容），并继续作为旧入口自身的第一道锁；数据 fd 锁使其与 `OpenStrict` 互斥。
- 说明：这**不是**把旧入口合法化为 Stage 3.6 在线路径，也不替代 `BLOCKER-03` 的旧路径退场；仅在 Engine 未迁移、双轨暂时并存期间关闭跨入口并发绕过风险。旧入口标记为过渡性（代码注释 `Deprecated`/过渡说明），不得新增调用方；完整移除旧 `wal.Open`/旧 `scanFile` 截断路径仍属 `BLOCKER-03`/范围外。

#### 4.1.2 修改方案

**A. `wal/wal.go` 旧 `Open` 与 `Close`**

1. `Open(path)` 保持现有目录/路径解析与 `.lock` 获取流程（`wal/wal.go:71-97`），保持 `os.OpenFile(absPath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0600)`（`:108`）。
2. 打开数据文件后、任何扫描/目录同步/写入之前，调用 `acquireLock(file)`（复用 `wal/lock_unix.go` 的非阻塞 `flock(LOCK_EX|LOCK_NB)`）：
   - 若返回 `ErrLocked`：关闭 `file`，执行 `cleanupLock()` 释放/关闭 `.lock`，返回 `fmt.Errorf("%w: %s", ErrLocked, absPath)`；
   - 若返回其他错误：同样关闭 `file` 并 `cleanupLock()`，返回 `fmt.Errorf("wal: lock data file: %w", err)`；
   - 成功后才执行 `if !existed { syncDir(...) }` 和 `scanFile(file, true, nil)`。
   - 注意：旧入口失败时可能已创建 `.lock`（既有行为）；本项不要求清理 `.lock` 文件，避免在持锁不足/竞争下删除他人可能使用的路径；但必须保证数据 fd 锁失败时不会继续扫描/追加。
3. `WAL` 结构体不新增持久化字段；现有 `file` 即数据 fd。`Close()`（`wal/wal.go:368-395`）调整释放顺序以显式覆盖两种锁：
   ```go
   // 伪代码意图说明（非最终代码）
   if w.file != nil {
       releaseLock(w.file)      // 释放数据 fd 锁（严格实例的 lockFile==file 也只释放一次）
       w.file.Close()
   }
   if w.lockFile != nil && w.lockFile != w.file {
       releaseLock(w.lockFile)  // 旧入口额外释放 .lock
       w.lockFile.Close()
   }
   ```
   保持 `Close` 幂等（`w.closed` 标记）与错误聚合语义；避免对同一 fd 重复释放。
4. 旧 `Append`/`scanFile` 的旧格式/截断行为不变（本项只统一锁目标；旧路径退场由 `BLOCKER-03` 处理）。

**B. `wal/open_strict.go`**

- 保持 `OpenStrict` 的同 fd 锁、同 fd 扫描、同 fd 追加逻辑不变（`wal/open_strict.go:100-146`）；不额外创建或锁定 `.lock`（目录预检继续允许已存在的 `.lock` 条目，见 `:47-50`）。
- 仅补充注释明确：`OpenStrict` 的同 fd 锁与旧 `wal.Open` 新增的数据 fd 锁互斥；严格路径永不写 `.lock` 文件（除非未来明确授权变更规格）。
- 保持拒绝路径无副作用（见 §4.7 清理策略）。

#### 4.1.3 兼容性与调用方/测试影响

- 现有旧 `wal.Open` 调用方（`engine/persistence.go:49` 及大量旧测试）行为不变（仍创建 `.lock`、仍可打开旧数据并截断旧尾帧），只增加数据 fd 锁；单实例测试仍通过 `.lock` 先失败返回 `ErrLocked`。
- 新增跨入口互斥后，若既有测试同时打开同一路径的旧/新入口，将按预期得到 `ErrLocked`；仓库现有 `OpenStrict` 测试与旧 `wal.Open` 测试不共享路径实例，无直接冲突。
- 双轨期间顺序：
  1. 旧 `Open` 先成功（`.lock` + 数据 fd 锁）→ `OpenStrict` 试图 `flock(data fd)` 失败 → `ErrLocked`；
  2. `OpenStrict` 先成功（数据 fd 锁）→ 旧 `Open` 拿到 `.lock` 后打开数据文件、`flock(data fd)` 失败 → 清理 `.lock`/数据 fd 返回 `ErrLocked`（可能留下 `.lock` 文件；不修改数据文件）；
  3. 两者关闭后另一入口可正常打开。
- 不修改 Engine 调用点，不进行旧入口迁移；`BLOCKER-01`/`BLOCKER-03` 仍开放，须在后续任务关闭。

#### 4.1.4 测试设计与预期结果（`wal/open_strict_test.go`、`wal/wal_test.go`）

| 测试 | 步骤 | 预期 |
|---|---|---|
| `TestOpenStrictRejectsLegacyOpenLock` | `Open` 打开新路径（空 WAL）→ 调用 `OpenStrict(path)` | 返回错误 `errors.Is(err, ErrLocked)`；旧实例关闭后 `OpenStrict` 成功，读记录 0 条（`.lock` 白名单允许） |
| `TestLegacyOpenRejectsOpenStrictLock` | `OpenStrict(path)` 打开新路径 → 调用 `Open(path)` | 返回错误 `errors.Is(err, ErrLocked)`；数据文件字节不变；关闭 `OpenStrict` 后旧 `Open` 成功 |
| `TestOpenStrictConcurrentSingleWinner` | 预置合法空 WAL 文件（先 `OpenStrict` 再 `Close`）→ 多 goroutine 同时 `OpenStrict(path)`（barrier/`sync.WaitGroup`） | 恰好 1 个成功，其余均 `errors.Is(err, ErrLocked)`；成功后关闭，文件内容不变 |
| `TestOpenAndCloseKeepLockFileCompatibility` | 现有 `wal_test.go` 锁相关测试扩展断言：旧 `Open` 后 `.lock` 存在、双开返回 `ErrLocked`、关闭后可再开 | 现有测试语义全部保持 PASS |
| 跨进程（可选加强） | 子进程持旧 `Open`/新 `OpenStrict`，父进程尝试另一入口 | 返回 `ErrLocked`；关闭后恢复；不引入 flaky sleep 依赖（复用现有 Ready 文件协议） |

---

### 4.2 MAJOR-02：`clientOrderId` 统一约束（严格 Codec + Apply + 快照静态不变量）

#### 4.2.1 问题与约束

规格 §5.1/§7.2 要求 `clientOrderId` 为非空、1..64 字节、可见 ASCII `0x21..0x7E`（不含空格、控制字符、非 ASCII）。所有包含该概念的事件 payload 字段必须同步校验，不仅 Planner。

涉及字段（`wal/schema.go`）：
- `OrderAcceptedPayload.ClientOrderID`（`schema.go:274`）
- `OrderRejectedPayload.ClientOrderID`（`:287`）
- `OrderOpenedPayload.ClientOrderID`（`:301`）
- `TradeExecutedPayload.TakerClientOrderID`、`MakerClientOrderID`（`:323-324`）
- `OrderPartiallyFilledPayload.ClientOrderID`（`:329`）
- `OrderFilledPayload`（类型别名同 `OrderPartiallyFilledPayload`，`:340`）
- `OrderCanceledPayload.ClientOrderID`（`:344`）
- 以及 `ledger.Order.ClientOrderID`（`ledger/order.go:26`）静态记录。

#### 4.2.2 修改方案

**A. `wal/codec.go`：单一校验实现**

新增（放在 `wal/codec.go`，不修改 `wal/schema.go`）：
```go
const MaxClientOrderIDLength = 64

// ValidClientOrderID reports whether value is 1..64 bytes of visible ASCII 0x21..0x7E.
func ValidClientOrderID(value string) bool { ... } // 与 validVisibleASCII(value, MaxClientOrderIDLength) 等价

func strictClientOrderIDField(fields map[string]json.RawMessage, name string) (string, error) {
    value, err := strictStringField(fields, name)
    if err != nil { return "", err }
    if !ValidClientOrderID(value) {
        return "", fmt.Errorf("%w: %s invalid", ErrInvalidPayload, name)
    }
    return value, nil
}
```
修改所有严格校验点：
- `validateStrictFillPayload`（`wal/codec.go:990`，覆盖 `OrderPartiallyFilled` 与 `OrderFilled`）：`strictClientOrderIDField(fields, "clientOrderId")`；
- `validateStrictPayload` 的 `EventOrderAccepted`/`EventOrderRejected`（`:1131`）：`strictClientOrderIDField(fields, "clientOrderId")`；
- `EventOrderOpened`（`:1194`）：同上；
- `EventTradeExecuted`（`:1253`、`:1256`）：`takerClientOrderId`、`makerClientOrderId` 均使用 `strictClientOrderIDField`；
- `EventOrderCanceled`（`:1311`）：同上。
- 因为 `encodeStrictPayload`（`wal/codec.go:1776-1792`）会先 `json.Marshal` 再调用 `decodeStrictPayload` 校验，以上解码校验自动覆盖严格编码路径（`AppendExpected` 的 `encodeStrictEventBatch`）；无需在两处重复逻辑，但测试必须同时覆盖 `encodeStrictEventBatch`/严格 Codec round-trip 与 decode。

错误语义：严格 Codec 解码/编码失败统一包 `ErrInvalidPayload`（`errors.Is(err, ErrInvalidPayload)` 为 true），保持与现有字段校验一致。

**B. `ledger/order.go`：Apply 与静态记录校验**

- 在 `ledger/order.go` 增加调用 `wal.ValidClientOrderID`（不重复定义字符集逻辑）：
  - `applyOrderAccepted`（`ledger/order.go:429-436`）：字段条件追加 `!wal.ValidClientOrderID(p.ClientOrderID)` → 返回 `fmt.Errorf("%w: OrderAccepted clientOrderId invalid", ErrInvalidOrder)`；
  - `applyOrderRejected`（`:471-476`）：同上；
  - `applyOrderOpened`（`:496-510`）：校验 `p.ClientOrderID` 并显式保持与 order 相等（当前 `:509` 已有相等校验，追加格式校验以防未来独立调用/直接状态）；
  - `applyTradeExecuted`（`:529-562`）：校验 `p.TakerClientOrderID`、`p.MakerClientOrderID`（除现有 `:561-562` 相等校验外追加格式校验）；
  - `applyOrderFill`（`:600-616`，覆盖 `OrderPartiallyFilled`/`OrderFilled`）：校验传入 `clientOrderID`；
  - `applyOrderCanceled`（`:700-714`）：校验 `p.ClientOrderID`；
  - `validateOrderRecord`（`:53-57` 附近）：增加 `!wal.ValidClientOrderID(order.ClientOrderID)` → `ErrInvalidOrder`。这样 Snapshot 解码后 `validateInvariants`（`ledger/state.go:195-268` → `validateTradingInvariants` → `validateOrderRecord`）自动拒绝非法 `clientOrderId` 的订单，Replay 与初始状态校验同样覆盖。
- `matching/planner.go:329-331`、`:782-784` 可改为调用 `wal.ValidClientOrderID`（保持语义一致）；Planner 仍做输入快速拒绝，但不作为唯一防线。

**C. 不改范围**

- 不修改旧 `encodePayload`/`decodePayload`（旧 domain 格式路过渡路径保留现状，待 `BLOCKER-03` 退场）；不修改 `wal/schema.go` 字段类型/JSON tag。

#### 4.2.3 兼容性与测试影响

- 严格 Codec 新校验会拒绝空/超长/含空格/非 ASCII 的 `clientOrderId`；现有合法测试夹具（如 `"c1"`、`"client-order-1"`、`"maker-bid"`）均满足 1..64 可见 ASCII，不应受影响；若发现既有测试使用非法示例（例如空格），须核对其是否本应被拒绝并在测试设计范围内更正用例（不得放宽校验）。
- Apply 侧对合法输入行为不变；不改变事件 schema/字段，不改变 Snapshot 格式。
- Planner 报错语义保持拒绝；共享 helper 后字符集规则完全一致。

#### 4.2.4 测试设计与预期结果

| 测试 | 用例 | 预期 |
|---|---|---|
| `TestStrictClientOrderIDValidation`（`wal/codec_test.go`） | 对 7 类事件（Accepted/Rejected/Opened/TradeExecuted 两字段/PartiallyFilled/Filled/Canceled）分别用合法值：1 字节 `"a"`、64 字节 `strings.Repeat("a",64)`、边界可见字符 `"!~"`；非法值：`""`、65 字节、含空格 `"a b"`、控制字符 `"\x00"`/`"\n"`、非 ASCII `"\x7f"`/`"中"` | 合法值严格 Codec `encodeStrictEventBatch`→`decodeStrictEventBatch` round-trip 成功且字段保持；非法值编码与解码均失败并 `errors.Is(err, ErrInvalidPayload)`；`TradeExecuted` 分别单独污染 `takerClientOrderId`/`makerClientOrderId` 均被拒绝 |
| `TestApplyRejectsInvalidClientOrderID`（`ledger/order_test.go` 或 `ledger/apply_test.go`） | 基于现有合法订单/成交/撤单夹具，分别把 `OrderAccepted`/`OrderRejected`/`OrderOpened`/`TradeExecuted`（taker/maker）/`OrderPartiallyFilled`/`OrderFilled`/`OrderCanceled` payload 的 clientOrderId 设为 `""`/`"bad id"`/65 字节/非 ASCII；调用 `ApplyBatch` | 每次均返回错误且 `errors.Is(err, ErrInvalidOrder)`；输入 `current` 状态不被修改（`reflect.DeepEqual(current, cloneBefore)`）；未被接受的批次不进入后续状态 |
| `TestValidateOrderRecordRejectsInvalidClientOrderID`（`ledger/order_test.go`） | 构造含非法 `Order.ClientOrderID` 的状态调用 `validateOrderRecord`/`validateInvariants` | 返回 `ErrInvalidOrder`/`ErrInvalidState` |
| `TestSnapshotRejectsInvalidOrderClientOrderID`（`ledger/snapshot_test.go`） | 从合法 Snapshot payload 字节替换订单 `clientOrderId` 为非法值后重算 CRC/长度解码 | `DecodeSnapshotRecord` 返回错误（`ErrSnapshotInvalidState` 或 `ErrSnapshotInvalidPayload`，通过错误链断言）；合法 round-trip 不回归 |

---

### 4.3 MAJOR-03：Snapshot 启动配置强制校验（消除 fail-open）

#### 4.3.1 问题与裁定

- 当前 `DecodeSnapshotPayload`（`ledger/snapshot.go:976`）、`DecodeSnapshotRecord`（`:2489`）、`LoadSnapshotFile`（`:2584`）均接受 `expectedMarkets []MarketBinding, expectedMaxIdempotencyEntries uint64`，但在 `expectedMarkets == nil`/空或 `expectedMax == 0` 时跳过比较（`:1159-1177`），属 fail-open。
- **裁定**：不新增第二套“宽松 API”；保持函数名与参数形态（兼容现有签名与调用方），但**改为 fail-closed**：`expectedMarkets` 必须非 nil 且非空、每个 binding 结构合法且市场名不重复；`expectedMaxIdempotencyEntries` 必须 `>= 1`；否则在解码前返回专用错误 `ErrSnapshotInvalidConfig`。所有通过此入口加载的 Snapshot 都必须与启动配置完全一致（集合、字段、精度、TickSize、LotSize、`marketsConfigHash`、`control.configHash`、`maxIdempotencyEntries`）。
- 与 `MAJOR-07` 联动：`wal.OpenStrict` 带 Snapshot 时要求提供 Snapshot 校验 hook（见 §4.7），避免“只检查 magic 就放行”；完整 Recovery（WAL 记录 S 边界/前缀连续性/增量 Replay）仍属 `BLOCKER-03` 范围外。

#### 4.3.2 修改方案（`ledger/snapshot.go`、`ledger/market.go`）

1. 在 `ledger/snapshot.go` 错误变量区新增：
   ```go
   ErrSnapshotInvalidConfig = errors.New("ledger snapshot: invalid or missing startup configuration")
   ```
2. 新增内部 helper（校验 expected 启动配置并返回规范化 map）：
   ```go
   func validateExpectedSnapshotConfig(expectedMarkets []MarketBinding, expectedMax uint64) (map[string]MarketBinding, error) {
       if len(expectedMarkets) == 0 {
           return nil, fmt.Errorf("%w: expected markets are required", ErrSnapshotInvalidConfig)
       }
       if expectedMax == 0 {
           return nil, fmt.Errorf("%w: expected maxIdempotencyEntries must be >=1", ErrSnapshotInvalidConfig)
       }
       expectedMap := make(map[string]MarketBinding, len(expectedMarkets))
       for _, binding := range expectedMarkets {
           if err := validateMarketBindingStructure(binding); err != nil {
               return nil, fmt.Errorf("%w: %v", ErrSnapshotInvalidConfig, err)
           }
           if _, exists := expectedMap[binding.Market]; exists {
               return nil, fmt.Errorf("%w: duplicate expected market %q", ErrSnapshotInvalidConfig, binding.Market)
           }
           expectedMap[binding.Market] = binding
       }
       return expectedMap, nil
   }
   ```
   - 该 helper 只做结构校验（不要求资产存在，符合规格 §5.1 的静态/运行时拆分）。
3. 公共入口均先校验配置（保证确定性错误优先级、禁止跳过）：
   - `DecodeSnapshotPayload(payload, expectedMarkets, expectedMax)`：函数开头（在空 payload/大小检查前或紧随大小检查后；建议先校验配置以实现任何调用都不能绕过）调用 `expectedMap, err := validateExpectedSnapshotConfig(...)`，后续删除 `:1159-1177` 的条件分支，**无条件**执行：
     ```go
     if err := ValidateMarketsConfig(state.Markets, expectedMap); err != nil { ... ErrSnapshotInvalidState }
     if state.MaxIdempotencyEntries != expectedMax { ... ErrSnapshotInvalidPayload or ErrSnapshotInvalidConfig? }
     ```
     建议不匹配保留 `ErrSnapshotInvalidPayload`（现有测试断言该错误），配置缺失/非法返回 `ErrSnapshotInvalidConfig`。注意：`state.Markets` 已由 payload 严格解码校验非空；expectedMap 非空。
   - `DecodeSnapshotRecord(record, expectedMarkets, expectedMax)`：入口先调用 `validateExpectedSnapshotConfig`（或在 `DecodeSnapshotPayload` 前调用；错误优先级建议：配置校验在最前，保证 `CXSN` 旧格式测试须提供合法配置；若希望保留旧格式优先，可先做 `CXSN` magic 检查再配置校验，**设计选择**：配置校验在最前，测试显式传合法配置，符合 fail-closed 且调用契约清晰）。对 `CXSN`/magic/长度/CRC 的检查顺序不变（在配置通过之后）。
   - `LoadSnapshotFile(path, expectedMarkets, expectedMax)`：入口先校验配置再 `os.ReadFile`（避免无效配置时读大文件；大小上限行为保持现状），随后 `DecodeSnapshotRecord`。
4. 错误语义汇总：
   - nil/空 `expectedMarkets`、重复/结构非法 expected market、`expectedMax == 0` → `errors.Is(err, ErrSnapshotInvalidConfig)`；
   - Snapshot 内配置与 expected 不一致 → 市场不匹配 `ErrSnapshotInvalidState`（沿用现有 `ValidateMarketsConfig` 包装）、上限不匹配 `ErrSnapshotInvalidPayload`（沿用现有）；测试可同时断言具体 sentinel。
5. 不修改 Snapshot 文件格式/DTO/schema；不新增字段。`EncodeSnapshotPayload` 保持 markets 非空/seq>=1 校验不变。

#### 4.3.3 兼容性与调用方/测试影响

- 现有仓库调用方仅测试：`ledger/snapshot_test.go` 以下调用需迁移：
  - `snapshot_test.go:139`：`DecodeSnapshotRecord([]byte("CXSNlegacy"), nil, 10)` 当前依赖 legacy 检查先于配置校验；迁移为传 `[]MarketBinding{snapshotTestGenesisBinding()}` 并断言 `ErrSnapshotLegacyFormat`；另增 nil/empty/0 测试断言 `ErrSnapshotInvalidConfig`；
  - 其他 `DecodeSnapshotRecord`/`LoadSnapshotFile` 调用均已传合法 markets/max，应保持 PASS；
  - 新增 `TestSnapshotRejectsMissingStartupConfig`：对 `DecodeSnapshotPayload`、`DecodeSnapshotRecord`、`LoadSnapshotFile` 分别传 `nil`、`[]MarketBinding{}`、`0`、重复市场、结构非法市场、错误上限，断言 `ErrSnapshotInvalidConfig`（或期望具体错误）。
- 未来 Engine/Recovery 调用必须显式构造启动配置；无默认值、无 nil 跳过。`wal.OpenStrict` 的 Snapshot 校验 hook（§4.7）将调用 `ledger.LoadSnapshotFile` 或等价严格入口并传入显式配置；在 Recovery 未实现前，`OpenStrict` 遇到 CXS3 Snapshot 无 validator 时 fail-closed（`ErrSnapshotValidationRequired`）。

#### 4.3.4 测试设计与预期结果

| 测试 | 用例 | 预期 |
|---|---|---|
| `TestSnapshotRejectsMissingStartupConfig`（`ledger/snapshot_test.go`） | 合法 payload/record/file 分别传入 `nil`、`[]MarketBinding{}`、`expectedMax=0`、重复市场、非法 binding | 全部返回非 nil 且 `errors.Is(err, ErrSnapshotInvalidConfig)`；不返回 state；`LoadSnapshotFile` 不因读取文件产生副作用 |
| `TestSnapshotConfigMismatchStillRejected` | 已有 `TestSnapshotCXS3Rejections` 中市场不一致/上限不一致用例保留 | 分别 `ErrSnapshotInvalidState`/`ErrSnapshotInvalidPayload`（与迁移前一致）；确保修改后未放宽比较 |
| `TestSnapshotLegacyFormatRequiresConfigStillClassified` | 用合法配置加载 `CXSN` record 与旧 Snapshot 文件 | `ErrSnapshotLegacyFormat`；无配置时返回 `ErrSnapshotInvalidConfig`（验证 fail-closed 优先） |
| `TestLoadSnapshotFileValidConfigRoundTrip` | 现有 `TestSaveAndLoadSnapshotFile` 保持 | 正常 round-trip PASS |

---

### 4.4 MAJOR-04：Planner 幂等元数据与 Cursors 契约收紧

#### 4.4.1 问题与设计边界

- 规格 §5.1/§5.2：Engine 在单写者循环内完成 Lookup 后构造并校验 `CommandMeta{ClientID, IdempotencyKey, Scope, RequestID, RequestHash, AccountID}`，只读传入 Planner；Planner 不得填充零 Hash、不得伪造 Key、不得硬编码 `OriginalResponseSummary`；Planner 只读 Cursors 分配事件序号/业务 ID，不修改状态。
- 当前 Planner（`matching/planner.go`）没有 `CommandMeta` 类型，字段分散在 `PlaceInput`/`CancelInput`，零 Hash 自动回填，未校验非零 Hash 与字段一致，也未校验输入 Cursors/ID 与 `state.Cursors` 一致。
- **边界**：本任务**不实现 Engine 单写者命令循环/管理 Planner/并发屏障**（`BLOCKER-02/06` 范围外），仅收紧 `matching.Planner` 的输入/校验契约与测试，为未来 Engine 接入提供唯一元数据入口；Planner 仍不访问 WAL、不修改 StateStore、不分配/修改 Cursors。

#### 4.4.2 修改方案（`matching/planner.go`）

**A. 新增 `CommandMeta` 并纳入输入**

```go
type CommandMeta struct {
    ClientID       string
    IdempotencyKey string
    Scope          wal.CommandType
    RequestID      string
    RequestHash    [32]byte
    AccountID      uint64
}

type PlaceInput struct {
    Meta               CommandMeta
    Market             string
    Side               wal.Side
    Price              int64
    Quantity           int64
    ClientOrderID      string
    OrderID            uint64
    ReservationID      uint64
    WALSequence        uint64
    CommandSequence    uint64
    FirstEventSequence uint64
    FirstTradeID       uint64
    FirstJournalID     uint64
    CreatedAt          int64
}

type CancelInput struct {
    Meta               CommandMeta
    Market             string
    OrderID            uint64
    WALSequence        uint64
    CommandSequence    uint64
    FirstEventSequence uint64
    FirstJournalID     uint64
    CreatedAt          int64
}
```
- 移除 `PlaceInput`/`CancelInput` 中散落的 `AccountID`、`ClientID`、`IdempotencyKey`、`RequestID`、`RequestHash` 字段（避免双来源不一致）；所有 Planner 内部改读 `in.Meta.AccountID` 等。仓库内除 `matching/planner_test.go` 外无调用方（已核实 grep）；未来 Engine 按规格直接复用 `CommandMeta`。

**B. 统一元数据校验入口与错误 sentinel**

在 `matching/planner.go` 定义：
```go
var (
    ErrInvalidCommandMeta  = errors.New("matching: invalid command metadata")
    ErrRequestHashMismatch = errors.New("matching: request hash mismatch")
    ErrCursorMismatch      = errors.New("matching: cursor mismatch")
)
```
实现：
- `validateCommandMeta(meta CommandMeta, expectedScope wal.CommandType) error`
  - `meta.Scope != expectedScope` → `ErrInvalidCommandMeta`（`PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL` 分别校验）；
  - `meta.AccountID == 0` → `ErrInvalidCommandMeta`；
  - `wal.ValidVisibleASCII`/`ledger.ValidVisibleASCII` 校验 `ClientID`(1..64)、`IdempotencyKey`(1..128)、`RequestID`(1..128)（可复用 `ledger.ValidVisibleASCII` 或 `wal` helper，保持与 Codec/Apply 一致）；
  - `meta.RequestHash == ([32]byte{})` → `ErrInvalidCommandMeta`（**不再回填**）。
- `verifyRequestHash(meta CommandMeta, command wal.CommandType, input fields...) error`
  - 用 `ledger.RequestHashMeta{ClientID: meta.ClientID, IdempotencyKey: meta.IdempotencyKey, RequestID: meta.RequestID}` 按规格 §4.2 复算：
    - `PLACE_LIMIT`: `ledger.PlaceLimitRequestHash(meta, in.Market, meta.AccountID, in.Side, in.Price, in.Quantity, in.ClientOrderID)`
    - `PLACE_MARKET`: `ledger.PlaceMarketRequestHash(meta, in.Market, meta.AccountID, in.Side, in.Quantity, in.ClientOrderID)`
    - `CANCEL`: `ledger.CancelRequestHash(meta, in.Market, meta.AccountID, in.OrderID)`
  - 若 `meta.RequestHash != computed` → 返回 `ErrRequestHashMismatch`；
  - 不修改 `in`/`meta`（值传递、只读比较）。
- `validateCursorInputs(state *ledger.StateStore, ... ) error`
  - 先调用 `state.Cursors.ValidateState(state)`（ledger 已导出）校验状态游标一致；再检查：
    - 通用：`state.Cursors.LastAppliedWALSequence != math.MaxUint64` 且 `WALSequence == LastAppliedWALSequence+1`；`CommandSequence == LastAppliedCommandSequence+1`；`FirstEventSequence == LastAppliedEventSequence+1`（均做 `math.MaxUint64` 溢出防护）；
    - Place：`OrderID == state.Cursors.NextOrderID`；`ReservationID == state.Cursors.NextReservationID`；`FirstJournalID == state.Cursors.NextJournalID`；`FirstTradeID == state.Cursors.NextTradeID`（即使 `OrderRejected`/无成交也要求 Engine 传入当前 `NextTradeID`，与规格“Engine 将 Cursors 值传入”一致）；
    - Cancel：`OrderID` 为被撤订单既有 ID（不要求等于 `NextOrderID`，但要求订单存在且 `order.AccountID == meta.AccountID`）；`FirstJournalID == state.Cursors.NextJournalID`。
  - 任一不匹配返回 `ErrCursorMismatch`；Planner 不写 `state.Cursors`/任何状态字段（仅 `PlacementSeq` 在生成事件时使用 `state.LastPlacementSeq+1`，仍不修改 state）。
- 删除 `planOrder`（`:333-339`）、`planRejectedMarket`（`:786-788`）、`PlanCancel`（`:827-831`）的零 Hash 回填分支；改为调用上述校验，失败即返回错误，不进入构建 Batch。
- `buildBatch`（`matching/planner.go:240-306`）：保持只读，使用传入 `batchMeta`；移除/收紧 `meta.requestHash == zero` 的冗余回填逻辑为验证（若仍保留检查，仅拒绝非零失败）；`OriginalResponseSummary` 继续按规格 §4.2 的确定性映射由 `ExecutionStatus`/拒绝原因派生（成功 `{200,"OK",""}`；`OrderRejected` `{400,"REJECTED",reason}`），不接收调用方伪造摘要，并增加断言测试；`CreatedAt` 透传输入。
- `validatePlace`（`matching/planner.go:99-130`）改为使用 `in.Meta.AccountID`；其余订单/账户/资产/交易规则保持。
- 保留现有错误信息可读性；新增 sentinel 用 `fmt.Errorf("%w: ...", Err...)` 包装，便于测试精确断言。

**C. 兼容性/测试影响**

- `PlaceInput`/`CancelInput` 结构变更属于内部 API 调整：已核实仓库内仅 `matching/planner_test.go` 调用 `PlanLimit`/`PlanMarket`/`PlanCancel`（grep 结果仅定义 + 测试 helper），无生产调用方（Engine 未迁移）。测试辅助 `normalizePlaceInput`/`normalizeCancelInput`（`matching/planner_test.go:161-192`）目前清空 `RequestHash` 并自动补默认元数据，必须重写为：
  - 填充 `Meta` 默认 `ClientID`/`IdempotencyKey`/`Scope`/`RequestID`/`AccountID`（Scope 由调用目标决定或测试显式传入）；
  - 按处理后字段计算并设置真实 `RequestHash`（用 `ledger.PlaceLimitRequestHash`/`PlaceMarketRequestHash`/`CancelRequestHash`），不再允许零 Hash；
  - 所有 `PlaceInput`/`CancelInput` 字面量中 `AccountID: N` 迁移为 `Meta: CommandMeta{AccountID: N, ...}` 或辅助构造；现有行为断言（交易、余额、订单状态）应保持全部通过。
- 不修改 Engine，不实现幂等 Lookup/Replay；仅修复 Planner 契约偏差与测试弱点（同时覆盖审查 R-08 所述测试辅助盲区）。

#### 4.4.3 测试设计与预期结果

| 测试 | 用例 | 预期 |
|---|---|---|
| `TestPlannerRejectsZeroAndMismatchedRequestHash` | 构造合法 `PlanLimit`/`PlanMarket`/`PlanCancel` 输入：`RequestHash` 为零；或篡改非零 hash；或修改命令字段（price/quantity/accountId/clientOrderId/market/orderId）但保留旧 hash | 零 hash → `errors.Is(err, ErrInvalidCommandMeta)`；非零不一致 → `errors.Is(err, ErrRequestHashMismatch)`；state 未被修改（`reflect.DeepEqual` 或关键字段断言） |
| `TestPlannerAcceptsExplicitCommandMeta` | 显式计算 hash 传入，覆盖 limit resting/crossing、market fill/reject、cancel；断言 Batch/IdempotencyResult 中 `ClientID/Key/Scope/RequestHash/OrderID/MatchesSummary/OriginalResponseSummary` 与输入一致 | 成功；元数据透传不变；`OrderRejected` 摘要/状态符合规格；`CreatedAt` 保持 |
| `TestPlannerRejectsInvalidCommandMeta` | 空/超长/含空格/非 ASCII 的 `ClientID`、`IdempotencyKey`、`RequestID`；零 `AccountID`；错误 `Scope`（如 CANCEL 传入 PlanLimit）；非法 `ClientOrderID` | 均返回 `errors.Is(err, ErrInvalidCommandMeta)`（clientOrderID 保持现有明确错误） |
| `TestPlannerValidatesCursorsReadOnly` | 分别将 `WALSequence`/`CommandSequence`/`FirstEventSequence`/`OrderID`/`ReservationID`/`FirstTradeID`/`FirstJournalID` 偏移 +1/-1、置 0、置 `MaxUint64`；以及 Cancel 的 `FirstJournalID`/序列错误、`Meta.AccountID != order.AccountID` | 返回 `errors.Is(err, ErrCursorMismatch)` 或账户不匹配错误；状态不变；所有合法用例输入与 `state.Cursors` 精确一致时成功 |
| `TestPlannerDoesNotMutateStateOrInput` | 调用前后对 deep clone 做 `reflect.DeepEqual`；修改输入切片/字段后不影响已生成 Batch 中的元数据 | 状态与输入无副作用；Batch 元数据独立（值拷贝） |

---

### 4.5 MAJOR-05：`AddMarket` 生命周期与 Genesis/市场不变量边界

#### 4.5.1 问题与裁定

- 规格 §5.1：MarketBinding 属于不可变 Genesis 配置；WAL 不得存在运行时创建/修改/删除市场事件；`AddMarket` 等原地修改入口仅允许 Genesis 初始化阶段调用，发布后禁止调用；`NewGenesisState` 构造的 Genesis 须通过结构校验并与 Snapshot 要求（markets 非空）一致。
- 当前 `AddMarket` 公开可调用（`ledger/market.go:105-121`），`NewGenesisState` 使用可变默认上限且允许空 markets（`ledger/idempotency.go:213-244`），Snapshot 却要求非空（`ledger/snapshot.go:314-316`、`:1018-1020`）。
- **裁定**：
  1. **移除导出的 `(s *StateStore) AddMarket(binding MarketBinding) error`**（以及仅为其服务的 `validateMarketBinding`，后者把资产存在性耦合进结构入口，与规格 §5.1 拆分不符）；市场只能通过 `NewGenesisState`（及 Snapshot 严格解码/恢复）产生。不引入未持久化生命周期字段，保持 `StateStore` 结构与 Clone/Snapshot/DeepEqual 语义不变。
  2. `NewGenesisState` 改为显式参数并要求非空市场、非零上限；`DefaultMaxIdempotencyEntries` 仅保留为 `NewStateStore` 的底层测试默认值，不再作为 Genesis 默认。
  3. 明确静态/运行时边界：`StateStore` 静态不变量对 Markets 只校验结构、市场与空 Orderbook 一一对应（允许 Genesis 尚无 Assets）；Base/Quote Asset 存在且 ACTIVE 的运行时校验保留在订单/Reservation/模拟入账 Apply 路径（`validateMarketActive`，`ledger/market.go:67-85`、`ledger/order.go:443`、`:764`、`ledger/apply.go:187-200`）。补充测试证明缺失/停用资产不能用于新交易/模拟入账，但历史订单/快照静态状态不因资产事后停用或尚未创建而失效。

#### 4.5.2 修改方案

**A. `ledger/market.go`**

- 删除 `func (s *StateStore) AddMarket(binding MarketBinding) error`（`:105-121`）。
- 删除 `func validateMarketBinding(binding MarketBinding, assets map[string]Asset) error`（`:45-65`，删除 AddMarket 后无调用方，避免保留与拆分原则冲突的死代码；如 M-D2 认为需保留可改为注释/但默认删除）。
- 新增 Genesis/启动配置共用 helper（结构校验、非空、去重、返回副本 map）：
  ```go
  func buildMarketBindings(markets []MarketBinding) (map[string]MarketBinding, error) {
      if len(markets) == 0 {
          return nil, fmt.Errorf("%w: at least one market is required", ErrMarket)
      }
      out := make(map[string]MarketBinding, len(markets))
      for _, binding := range markets {
          if err := validateMarketBindingStructure(binding); err != nil {
              return nil, err
          }
          if _, exists := out[binding.Market]; exists {
              return nil, fmt.Errorf("%w: duplicate market %q", ErrMarket, binding.Market)
          }
          out[binding.Market] = binding
      }
      return out, nil
  }
  ```
  - 可被 `ledger/snapshot.go` 的 `validateExpectedSnapshotConfig` 复用（只取 map，不要求资产存在），避免两套结构校验；错误包装按调用上下文转为 `ErrSnapshotInvalidConfig`。
- 保留 `validateMarketBindingStructure`（`:246-260`，当前在 `ledger/idempotency.go`，可留在原处或移至 `market.go`——为控制 diff，**不强制迁移**；若移动则仅在两文件白名单内且同步测试）。本设计建议保留在 `idempotency.go`，仅在 `market.go` 引用；文件职责偏差（审查 MAJOR-08 提及）不在本整改授权内强制修正。
- `validateMarketActive` 保持不变。

**B. `ledger/idempotency.go`**

- 修改 `NewGenesisState` 签名与校验：
  ```go
  func NewGenesisState(markets []MarketBinding, maxIdempotencyEntries uint64) (*StateStore, error) {
      if maxIdempotencyEntries == 0 {
          return nil, fmt.Errorf("%w: maxIdempotencyEntries must be >=1", ErrInvalidIdempotency)
      }
      marketMap, err := buildMarketBindings(markets) // 非空/结构/重复校验
      if err != nil { return nil, err }
      state := NewStateStore()
      state.MaxIdempotencyEntries = maxIdempotencyEntries
      state.Markets = marketMap
      state.Orderbooks = make(map[string]*Orderbook, len(marketMap))
      for name := range marketMap {
          state.Orderbooks[name] = &Orderbook{Market: name, Bids: []PriceLevel{}, Asks: []PriceLevel{}}
      }
      state.Control.ConfigHash = MarketsConfigHash(state.Markets)
      ... ValidateState / validateInvariants
  }
  ```
  - 删除可变参数与 `DefaultMaxIdempotencyEntries` 回退分支；`set Control.ConfigHash` 与已有实现一致。
  - 函数注释声明：Genesis 配置不可变；发布后禁止任何市场新增/修改（本函数是唯一公开构造入口）。
- `DefaultMaxIdempotencyEntries` 保留供 `NewStateStore` 初始化（`ledger/state.go:99`）；测试若需底层空状态可用 `NewStateStore()`（但 Genesis/Snapshot 仍要求显式上限/非空市场）。

**C. 静态/运行时边界文档与校验**

- `validateTradingInvariants`（`ledger/order.go:145-156`）保持结构校验 + `len(Orderbooks)==len(Markets)`；不要求 Assets 存在（支持 Genesis 空资产与规格 §5.1）。可补注释说明边界；若要实现更强静态检查（如每个市场都有对应 orderbook key 且非 nil）可检查 orderbook map key/market 一致性（`validateOrderbooks` 已做部分），不改变 schema。
- 运行时入口继续调用 `validateMarketActive`（订单/Reservation 创建）与模拟入账资产 ACTIVE 校验（`ledger/apply.go:194-200`）；无需新增字段。
- `StateStore.Markets` 仍是导出 map（既有结构），本整改不改变结构封装；通过移除公开修改方法和测试契约保证契约；直接 map 修改风险作为残余风险记录（§8）。

#### 4.5.3 兼容性与测试影响

- 调用方影响（已核实仓库内无生产调用方）：
  - `NewGenesisState` 单参数调用（`ledger/idempotency_test.go:44`、`matching/planner_test.go:64`）需补显式上限值（如 `10` 或 `ledger.DefaultMaxIdempotencyEntries`）；双参数调用保持。
  - `NewGenesisState(nil, 10)`（`ledger/batch_validation_test.go:11`、`:51`）需改为提供至少一个合法 `MarketBinding`（不影响管理命令 Apply 断言），或使用专用测试 helper；
  - `ledger/market_test.go:5-44` 与 `ledger/order_test.go:9-19` 使用 `AddMarket`，需迁移：
    - `market_test.go`：保留 `ConfigHash` 确定性测试；改用 `NewGenesisState` 验证重复市场、Base==Quote、非正精度、空市场、零上限拒绝；不再测试 AddMarket；
    - `order_test.go`：改为 `NewGenesisState([]MarketBinding{...}, 10)` 构造带市场状态，再按需设置 `Assets`/`Accounts` 于状态中（或先用 Genesis 创建空状态并直接填充测试 map）。
- 无 Snapshot 格式变化；无 `StateStore` 字段变化；Snapshot round-trip/DeepEqual 不受影响。
- 可能影响仅依赖 `NewStateStore()` 空 Markets 的测试：保留 `NewStateStore` 默认行为（空 Markets 仍可构造底层状态并用于管理命令单测），`validateInvariants` 不强制 Markets 非空；Genesis/Snapshot 入口强制。文档/测试需明确该区别，避免误认为可对空市场状态生成 Snapshot（`EncodeSnapshotPayload` 已拒绝）。

#### 4.5.4 测试设计与预期结果

| 测试 | 用例 | 预期 |
|---|---|---|
| `TestNewGenesisStateRequiresExplicitNonEmptyConfig`（`ledger/snapshot_test.go` 或 `market_test.go`） | `NewGenesisState(nil,10)`、空 slice、空市场字符串、重复市场、Base==Quote、PriceScale/QtyScale/TickSize/LotSize <=0、`max=0`；合法单/多市场 | 非法全部非 nil（结构/空市场 `errors.Is(err, ErrMarket)`；零上限 `ErrInvalidIdempotency`）；合法成功，Markets/Orderbooks 对应、`Control.ConfigHash == MarketsConfigHash`、Cursors 初始 Next*=1 |
| `TestGenesisEmptyAssetsAllowedAndRuntimeRejectsTrading` | Genesis 有市场无 Assets：`validateInvariants()` 通过；构造该市场订单/Reservation/模拟入账 Apply 批次 | 静态通过；运行时 Apply 返回 `ErrAssetNotFound`（或对应错误）；状态不变 |
| `TestMarketAssetDisabledRejectsNewTradingButKeepsHistory` | 构造含 ACTIVE 资产与历史订单的状态 → 将资产置 DISABLED/删除后验证静态不变量与全局快照校验；再尝试新订单/模拟入账 | 静态/历史状态校验不因停用失败（符合规格历史数据按 Genesis binding 解释）；新订单/模拟入账被 `validateMarketActive`/资产 ACTIVE 校验拒绝；状态不变 |
| `TestNoExportedAddMarket`（代码审查/编译性验证，可写成调用不存在即无法编译；在测试中用文档性断言或保持 `go vet`） | 评审 diff 确认 `ledger/market.go` 无 `AddMarket` 导出方法；仓库 grep `AddMarket` 无匹配（测试注释记录） | 编译通过且无调用；不得留下公开可变入口 |
| 现有测试迁移 | `market_test`/`order_test`/`batch_validation_test`/`idempotency_test`/`planner_test` 调用适配 | 全包 PASS；未删除既有有效测试语义（仅迁移 AddMarket/空 Genesis 夹具） |

---

### 4.6 MAJOR-06：旧 Reservation 拒绝测试补正（触达事件/旧载体拒绝分支）

#### 4.6.1 问题与关键设计点

- 旧测试缺少完整幂等信封（`IdempotencyKey`/`IdempotencyResult`），在 `ApplyBatch`（`ledger/apply.go:28-30`）即失败；补全信封后，由于 `validateApplyEnvelope` 内先调用 `validateResultAgainstEvents`（`ledger/batch_validation.go:80`），旧两事件载体不含 `OrderAccepted`/`OrderRejected`/`OrderCanceled`，会在结果校验阶段返回 `ErrInvalidIdempotency: result orderId mismatch`，仍未证明事件集合/旧载体被拒绝。
- **裁定**：在 `validateApplyEnvelope` 中增加**命令级事件集合/旧载体前置校验**（纯函数、不依赖状态），置于 `validateResultAgainstEvents` 之前；对旧两事件 Reservation 载体返回专用哨兵 `ErrLegacyReservationCarrier`（包装 `ErrInvalidBatch`）；保留后续 `validateResultAgainstEvents` 与 `applyFundedOrderBatch` 白名单校验作为纵深防御（不删除旧分支已删除的现状）。这样测试构造完整合法信封后，错误明确来自事件集合/旧载体校验，而不是幂等信封。

#### 4.6.2 修改方案

**A. `ledger/order.go` 定义旧载体错误**

```go
var ErrLegacyReservationCarrier = fmt.Errorf("%w: legacy two-event reservation carrier is not supported", ErrInvalidBatch)
```
（`errors.Is(err, ErrLegacyReservationCarrier)` 与 `errors.Is(err, ErrInvalidBatch)` 均为 true；使用 `%w` 包装 `ErrInvalidBatch`。）

**B. `ledger/batch_validation.go` 新增事件集合前置校验**

实现（`validateOrderCommandEventSet(batch wal.EventBatch) error`，仅对 `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL` 调用）：
1. 旧两事件 Reservation 载体识别（优先返回专用哨兵）：
   - 计算事件类型集合/计数；
   - 若 `batch.CommandType` 为订单命令，且 batch 含 `EventJournalPosted` 且含任一 `EventReservationCreated`/`EventReservationConsumed`/`EventReservationReleased`，且：
     - `PLACE_LIMIT`/`PLACE_MARKET`：不含 `EventOrderAccepted`（旧载体无 `OrderAccepted`）；或
     - `CANCEL`：不含 `EventOrderCanceled`（旧载体无 `OrderCanceled`）；
   - 返回 `fmt.Errorf("%w: %s events [%s]", ErrLegacyReservationCarrier, batch.CommandType, eventTypes)`。
   - 说明：正常新格式订单批次包含 `OrderAccepted`（Place*）或 `OrderCanceled`（Cancel）与完整 Funding/Settlement 事件，不会命中此判定；`OrderRejected` 单事件不含 Journal/Reservation，不命中。
2. 通用事件白名单/必需计数（与 `applyFundedOrderBatch` `ledger/order.go:261-291` 保持一致，抽取/复用避免漂移）：
   - `PLACE_LIMIT`：仅允许 `{OrderAccepted, OrderOpened, TradeExecuted, OrderPartiallyFilled, OrderFilled, TradeSettled, ReservationCreated, ReservationConsumed, ReservationReleased, JournalPosted}`；要求 `OrderAccepted==1`、`ReservationCreated==1`；
   - `PLACE_MARKET`：不允许 `OrderOpened`，允许集合同上（去掉 OrderOpened）；要求 `OrderAccepted==1`、`ReservationCreated==1`；`OrderRejected` 特例：仅当 `CommandType==PLACE_MARKET` 且 `len(Events)==1` 时单独允许（在通用计数前处理）；
   - `CANCEL`：仅允许 `{OrderCanceled, ReservationReleased, JournalPosted}`；要求三者计数均为 1；
   - 不符合 → `fmt.Errorf("%w: ...", ErrInvalidBatch)`。
   - `SIMULATED_CREDIT` 与 6 类管理命令的既有事件结构校验可保留在 `ledger/apply.go`/`order.go` 现有分支（本项不扩大其范围）；helper 可跳过这些 command 类型。
3. 调用位置：在 `validateApplyEnvelope`（`ledger/batch_validation.go:11-84`）完成信封基础字段/游标/idempotency 字段/`ValidateIdempotencyKey`/容量/重复 Key 检查后、调用 `validateResultAgainstEvents`（`:80`）**之前**调用 `validateOrderCommandEventSet(batch)`。这样：
   - 基础信封/幂等字段仍按原顺序校验（旧测试若缺信封仍失败）；旧测试补全后进入事件集合校验并得到 `ErrLegacyReservationCarrier`；
   - `validateResultAgainstEvents` 仅对通过事件集合的合法批次运行；现有合法的成功/拒绝订单批次事件集合满足 helper，无行为变化。
4. `applyFundedOrderBatch`（`ledger/order.go:261-291`）的现有白名单/计数检查保留作为纵深防御（或调用同一个 helper；建议调用 helper，删除重复逻辑但保留函数内状态相关检查，减少漂移）。若保留重复逻辑，不影响前置校验结果。

**C. 测试补正（`ledger/apply_test.go`、`ledger/reservation_test.go`）**

构造统一测试 helper（same package）`legacyReservationCarrierBatch(state *StateStore, command wal.CommandType, variant string) wal.EventBatch`：
- 状态：使用现有 `setupCreditState(t)`（游标：WAL=4、Command=4、Event=4；之后新建 seq=5 批次合法）；
- CommandType 使用 `PLACE_LIMIT`（覆盖旧载体原场景；可另加 `PLACE_MARKET`/`CANCEL` 变体）；
- Events：合法序号连续（5、6），Scope `MARKET`、Market `"BTCUSDT"`、Timestamp `100`、payload 与现有旧测试相同（`JournalPosted` + `ReservationCreated`/`ReservationConsumed`/`ReservationReleased` 三类分别断言）；
- `IdempotencyKey`：非空合法（如 `key-5`）；`RequestID`：`req-legacy`（合法可见 ASCII）；
- `IdempotencyResult` 完整合法（满足 `validateIdempotencyResultFields`）：
  - `ClientID:"client-1"`, `Key:"key-5"`, `Scope: wal.CommandPlaceLimit`, `RequestHash: [32]byte{1}`, `ExecutionStatus: wal.ExecutionSucceeded`, `OriginalResponseSummary:{200,"OK",""}`, `OrderID:&700`, `MatchesSummary:&[]wal.MatchSummary{}`, `WALSequence:5`, `EventSequenceStart:5`, `EventSequenceEnd:6`, `CommandSequence:5`, `CreatedAt:100`, `ExpiresAt:nil`, `RetentionPolicy: wal.RetentionPolicyPermanent`, `ResultKind: wal.ResultOrder`；
- `AccountVersionChanges`: 合法有序列表，例如 `[]wal.AccountVersionChange{{AccountID:1, ExpectedSequence:1, NewSequence:2}}`（写账户与 Journal postings 账户 1 对应；注意旧测试当前 Journal postings 账户 1；确保 AccountVersionChanges 非 nil、字段合法，即使最终被事件校验拒绝）；
- 调用 `ApplyBatch(state, batch, 5)`：
  - 断言 `err != nil`；
  - `errors.Is(err, ErrLegacyReservationCarrier)` 为 true；
  - `errors.Is(err, ErrInvalidBatch)` 为 true；
  - `errors.Is(err, ErrInvalidIdempotency)` 为 **false**（证明未在幂等信封/结果校验失败，确实进入事件/旧载体拒绝）；
  - `reflect.DeepEqual(state, base)` 为 true（状态不变；`base := state.Clone()`）。
- 两个测试函数更新（可保留原名以维持测试追溯，或改为调用公共 helper；`TestLegacyTwoEventReservationBatchRejected` 与 `TestLegacyReservationApplyPathRemoved` 均需覆盖 Created/Consumed/Released 三载体；避免只覆盖一种）。
- 额外回归：新增/保留一个合法 `PLACE_LIMIT` 事件批次（含 OrderAccepted+ReservationCreated+JournalPosted 等）通过 `validateOrderCommandEventSet` 并成功 Apply 的测试（可复用 planner/apply 现有测试执行）以证明前置校验未误拒合法批次。

#### 4.6.3 兼容性与风险

- 错误优先级变化：对“事件集合非法且结果字段不匹配”的畸形批次，将先返回 `ErrLegacyReservationCarrier`/`ErrInvalidBatch` 而非 `ErrInvalidIdempotency`；现有测试需检查是否依赖旧优先级（设计预期有效测试不依赖；实施后跑全量 `go test` 验证）。该变化符合测试目标：非法事件集合先被拒绝，且状态不变。
- 合法订单批次事件集合未变，行为不变。
- 不修改 `ledger/apply.go`（旧分支已删除），只在 `batch_validation.go`/`order.go` 改动；若实施时发现 `applyFundedOrderBatch` 与 helper 重复导致维护问题，优先在 `ledger/order.go` 内调用 helper。

#### 4.6.4 测试设计与预期结果

| 测试 | 用例 | 预期 |
|---|---|---|
| `TestLegacyTwoEventReservationBatchRejected`（更新） | 表驱动三类旧载体（Created/Consumed/Released），完整合法幂等信封/序号/AccountVersionChanges，`PLACE_LIMIT` 批次 seq=5 | 全部返回 `ErrLegacyReservationCarrier` & `ErrInvalidBatch`，非 `ErrInvalidIdempotency`；`ErrorsIs` 检查；state DeepEqual 不变 |
| `TestLegacyReservationApplyPathRemoved`（更新） | 至少 Created 载体 + 可覆盖 `PLACE_MARKET` 或 `CANCEL` 变体；完整信封；合法序号 | 同上；确保两个测试函数都非因缺幂等元数据失败 |
| `TestLegacyReservationCarrierWithIncompleteEnvelopeStillFails`（可选保留） | 去掉 `IdempotencyResult` 的旧 batch | 仍失败（`ErrInvalidBatch`/`ErrInvalidIdempotency`），说明信封基础校验仍存在，不因前置事件校验丢失 |
| `TestValidFundedOrderBatchPassesEventSetValidation` | 合法 limit/market 批次（含 OrderAccepted/Reservation/Journal 等） | `validateOrderCommandEventSet` 通过，Apply 成功；无回归 |

---

### 4.7 MAJOR-07：`OpenStrict` 错误分类矩阵、失败副作用清理、Snapshot 持锁校验与测试补全

#### 4.7.1 错误分类矩阵（对照规格 §6.3）

**裁定解释**：规格 §6.3 同时要求“严格单 schema 解码失败或旧 domain schema/事件类型 → `ErrLegacyWALFormat`”与“CRC/帧结构/严格解码损坏 → `ErrCorruptWAL`”。本设计用**旧 domain payload 形状探测**消除歧义：只有可识别为旧 `domain` schema 的 payload 才归 `ErrLegacyWALFormat`；其他新格式 WAL 帧上的严格解码/校验失败归 `ErrCorruptWAL`。矩阵如下：

| 场景/检查点 | 错误 sentinel（`errors.Is` 可判定） | 备注 |
|---|---|---|
| 空 path / `filepath.Abs` 失败 / 目录读取/创建/打开/stat/read/seek 等 OS 错误 | 原始 OS 错误包装（不归格式错误） | 不把 IO 错误误报为旧格式 |
| 目录存在非白名单条目；无 WAL 但存在 Snapshot | `ErrUnexpectedDataDirEntry` | 目录只读预检先于任何创建/锁；目录与文件字节不变（现有 `open_strict.go:44-55`、`:66-69` 保持） |
| 数据文件存在但不是普通文件 | `ErrUnsupportedWALFormat` | 保持 `open_strict.go:109-112` |
| 旧 Snapshot magic `CXSN` | `ErrLegacySnapshotFormat` | `inspectSnapshotFormat` 保持 |
| Snapshot 为空或 magic 非 `CXS3`/`CXSN` | `ErrUnsupportedSnapshotFormat` | 保持 `open_strict.go:173-181`；空 Snapshot 亦归不支持 |
| Snapshot 存在且为 `CXS3` 但未提供校验 hook | `ErrSnapshotValidationRequired`（新增） | fail-closed；见 §4.7.3 |
| Snapshot 校验 hook 返回错误（如 `ErrSnapshotInvalidConfig`、`ErrSnapshotCRCMismatch`、`ErrSnapshotInvalidPayload`、`ErrSnapshotInvalidState`、`ErrSnapshotLegacyFormat`） | 原错误链保留（外层 `fmt.Errorf("wal: validate snapshot: %w", err)`） | 不重新归类；关闭文件/锁，无写入 |
| 新/旧入口锁竞争 | `ErrLocked` | `acquireLock` 返回；`OpenStrict` 不 unlink 已存在文件 |
| 打开后路径 inode 与 fd inode 不同 | `ErrCorruptWAL`（当前 `open_strict.go:120-125`） | 关闭/释放，无写入 |
| 严格扫描：不完整头/不完整 payload | `ErrCorruptWAL`（包装 `ErrTruncatedRecord`） | 部分头校验失败也统一归 `ErrTruncatedRecord`（见下） |
| 严格扫描：CRC 不匹配 | `ErrCorruptWAL`（包装 `ErrCRCMismatch`） | 不截断 |
| 严格扫描：完整帧头 magic 不匹配 / version != 1 / recordType != 1 | `ErrUnsupportedWALFormat`（包装 `ErrInvalidMagic`/`ErrUnsupportedVersion`/`ErrInvalidRecordType`） | 规格“magic/version/recordType 不符” |
| 严格扫描：header flags != 0、短 header、payloadLength > `MaxPayloadLength` | `ErrCorruptWAL`（包装 `ErrInvalidHeader`/`ErrPayloadTooLarge`） | 规格“帧结构损坏”；修正当前归 `ErrUnsupportedWALFormat` 的映射 |
| 严格扫描：header 与 payload `walSequence` 不一致、序号 gap/duplicate/out-of-order/exhausted | `ErrCorruptWAL`（包装 `ErrSequenceMismatch`/`ErrSequenceGap`/`ErrSequenceDuplicate`/`ErrSequenceOutOfOrder`） | 保持；不截断 |
| 严格 payload 解码失败（`ErrInvalidPayload`/`ErrUnknownJSONField`/`ErrDuplicateJSONField`/`ErrInvalidJSONInteger` 等，或无效 JSON）且 payload 可识别为旧 `domain` schema | `ErrLegacyWALFormat` | 探测规则见 §4.7.2 |
| 严格 payload 解码失败且无法识别为旧 domain 形状（新格式 schema 字段缺失/未知/类型错/非法值/无效 JSON） | `ErrCorruptWAL` | 修正当前默认归 Legacy 的问题 |
| 严格扫描返回未知内部错误（非上述已知错误） | 保持原错误包装（`wal: strict scan: %w`），不归为 `ErrLegacyWALFormat` | 默认 fallback 不再是 Legacy |

**部分头规则**：`scanStrictFile` 中当 `remaining < HeaderSize` 时，即使 `validatePartialHeader` 返回 `ErrInvalidMagic`/`ErrUnsupportedVersion`/`ErrInvalidRecordType`，严格路径也应视为不完整尾帧并在错误中包装 `ErrTruncatedRecord`（例如 `fmt.Errorf("%w: partial header ...: %w", ErrTruncatedRecord, err)` 或外层记录截断），由 `classifyStrictScanError` 统一归 `ErrCorruptWAL`；不得因不完整尾帧部分字节导致 `ErrUnsupportedWALFormat` 或截断。

#### 4.7.2 旧 domain payload 探测（只读、确定性）

在 `wal/open_strict.go`（或 `wal/codec.go` 内部）实现 `looksLikeLegacyDomainPayload(payload []byte) bool`，仅在严格 payload 解码失败后调用：
1. 用 `encoding/json` 严格 token/对象解析器确认 payload 为合法 JSON 对象（重复键/未知结构/尾部 token 等解析失败 → false，最终归 `ErrCorruptWAL`）；只读，不修改 payload。
2. 旧 `encodePayload(domain.EventBatch)` 形状特征（依据 `wal/codec.go:143-152`、`:2850-2884`、`domain/events.go:232-241` 与旧 domain 事件结构）：
   - 顶层为对象且**不包含** `accountVersionChanges`（旧 `payloadBatch` 无该字段），且顶层键集合为旧 `payloadBatch` 键集合的子集：`walSequence`、`commandSequence`、`commandType`、`requestId`、`idempotencyKey`、`events`、`createdAt`、`idempotencyResult`；
   - `events` 为非空数组；每个元素有 `type` 字符串且 `data` 为对象；至少一个事件的 `data` 含旧 domain 字段形态（去 JSON tag 的导出字段名，例如 `EventSeq`、`Timestamp`、`Market`、`OrderID`、`ClientOrderID`、`RequestID`、`Side` 等；旧 `domain` 事件 `json.Marshal` 产生这些大写字段，而严格新 schema 全是小写驼峰）；或 `idempotencyResult` 对象含旧 domain 大写字段（如 `ClientID`、`RequestHash`、`ExpiresAt`、`RetentionPolicy`）。
3. 满足以上特征 → 判定旧 domain payload（返回 `ErrLegacyWALFormat` 包装原始解码错误）；否则 → `ErrCorruptWAL` 包装原始解码错误（并带 offset/walSeq 上下文）。
4. 该探测仅用于错误归类，不影响接受/拒绝（所有严格解码失败都拒绝，绝不加载旧数据、不迁移）；不调用旧 `decodePayload`，不修改文件。

#### 4.7.3 Snapshot 严格校验 hook（持锁期间执行）

`wal` 包不能 import `ledger`（循环依赖），但规格 §6.3 要求 Snapshot 在持有 WAL 排他锁期间严格校验。设计如下最小边界：

- `wal/open_strict.go` 增加：
  ```go
  type SnapshotValidator func(snapshotPath string, walLastSequence uint64) error

  type StrictOpenOption func(*strictOpenOptions)

  func WithSnapshotValidator(v SnapshotValidator) StrictOpenOption

  func OpenStrict(path string, opts ...StrictOpenOption) (*WAL, error)
  ```
  - 变参保持 `OpenStrict(path)` 调用兼容；
  - `strictOpenOptions` 内部仅存 validator。
- 行为：
  - 完成目录预检、取得 WAL 锁、严格扫描 WAL（并校验 inode/seek 前）后，若 Snapshot 存在：
    - Snapshot magic 已在预检识别（旧/未知 magic 仍按原错误拒绝）；
    - 若 magic 为 `CXS3`：
      - 未提供 validator → 释放锁/关闭 fd，返回 `fmt.Errorf("%w: %s", ErrSnapshotValidationRequired, snapshotPath)`；不得返回可用 WAL；
      - 提供 validator → 在**仍持有 WAL 数据 fd 排他锁、尚未 SeekEnd/尚未返回 WAL**时调用 `validator(snapshotPath, res.lastSeq)`；若返回错误 → 释放锁/关闭 fd，返回 `fmt.Errorf("wal: validate snapshot: %w", err)`；不写文件、不截断、不创建文件；
    - 若 Snapshot 不存在：不调用 validator。
  - 完整 Snapshot 严格校验由未来 Recovery/Engine 传入 `func(path string, lastSeq uint64) error { ... ledger.LoadSnapshotFile(path, expectedMarkets, expectedMax) ... }` 完成；在 Recovery 未实现（`BLOCKER-03` 范围外）期间，`wal` 层保证“有 CXS3 Snapshot 而无严格校验 hook 就不能成功打开”，为 fail-closed 边界。测试在 `wal` 包内用假 validator 验证调用时机、持锁性、失败无副作用；真实 `ledger.LoadSnapshotFile` 校验由 `ledger/snapshot_test.go` 覆盖，端到端 Recovery 整合留给 `BLOCKER-03` 任务（不声称完成）。
- 注意：`validator` 回调内允许只读访问 Snapshot；禁止在回调内调用 `OpenStrict` 同一路径（会返回 `ErrLocked`，测试可据此证明锁持有）或写入 WAL；文档/注释明确回调约束。

#### 4.7.4 失败副作用与清理策略

**A. 既有 WAL 路径失败（扫描/分类/Snapshot 校验/seek 失败）**

- 不创建任何文件（不创建 `.lock`、临时文件）；仅关闭 fd 并释放锁；不写入、不截断、不 `Sync`。
- 拒绝路径必须保持目录条目列表与原文件 SHA-256/字节完全不变；测试断言（包括旧 WAL/未知 Snapshot magic/损坏帧/Snapshot validator 拒绝）。
- `wal.OpenStrict` 预检发生的 `os.Open(snapshotPath)` 只读，不改变 mtime/内容。

**B. 全新数据目录初始化失败（无既有 WAL）**

`OpenStrict` 新路径流程：目录预检 →（必要时创建目录）→ `O_CREATE|O_EXCL|O_RDWR` 创建 WAL → `acquireLock` → `syncDir` 成功返回。需处理失败清理：
1. 记录本次调用创建的目录链（如 `dir` 不存在时通过逐级创建/记录新创建目录；不要用无跟踪的 `MkdirAll` 直接丢失信息），以及 `createdWAL=true`。
2. `acquireLock` 失败：
   - 若 `ErrLocked`：该文件刚由本调用创建但已被并发打开的其它实例取得锁；为避免 `unlink` 正在被其它进程使用的 inode 造成目录状态竞态，**不删除 WAL 文件**，关闭 fd 后返回 `ErrLocked`（文件归属于成功竞争者，故失败路径不保证目录不变；测试需明确此并发例外）；对于非 `ErrLocked` 的锁错误（注入模拟），关闭 fd、删除本次创建的 WAL、清理本次创建的空目录后返回错误。
   - 说明：`syncDir` 成功前尚未返回 WAL；无扫描/写入。
3. `syncDir` 失败：此时本实例仍持有数据 fd 排他锁且无人能并发持有；执行清理：关闭/释放锁（或先 unlink 持有锁再释放）、删除本次创建的 WAL 文件、逆序删除本次创建且为空的目录，返回 `fmt.Errorf("wal: sync data directory: %w", err)`（清理错误可通过 `errors.Join` 附带，但不得掩盖原错误/`ErrLocked` 可判定性）。清理后目录/文件系统状态与调用前一致（若原目录存在且为空，则保留空目录）。
4. 成功创建后不清理；返回 WAL 持有同一 fd 与锁。

**C. 测试注入点**

为确定性测试失败路径，在 `wal/open_strict.go` 添加仅包内可用的未导出注入变量（非导出 API，不影响外部调用；默认指向真实实现）：
```go
var (
    strictAcquireLock = acquireLock
    strictSyncDir     = syncDir
    strictRemove      = os.Remove
    strictOpenHook    func(stage string, path string) // nil by default, tests can set
)
```
- `strictAcquireLock`/`strictSyncDir` 可替换为返回指定错误的测试函数（模拟接口/边界注入，测试文档须标明是函数级注入，不冒充真实 syscall/OS 故障）；
- `strictOpenHook` 可在“打开文件/加锁后、inode 检查前”等阶段触发测试替换路径文件（inode 变化测试），使用后必须 defer 复位（测试串行，避免 race）；
- 生产默认变量不可被外部设置；不新增导出测试 API。
- 失败注入不足：对真实 syscall 错误（如权限/磁盘满）保持 `UNKNOWN`/非本测试命题；测试只证明代码路径的清理逻辑。

#### 4.7.5 兼容性与测试影响

- `OpenStrict` 变参兼容现有调用 `OpenStrict(path)`；新增 `WithSnapshotValidator` 用于未来 Recovery；现有测试无 CXS3 Snapshot，新增 `ErrSnapshotValidationRequired` 不影响现有用例。
- 严格错误分类修正可能改变某些非法输入返回的 sentinel（如严格 payload 损坏从 `ErrLegacyWALFormat` 改为 `ErrCorruptWAL`）；现有 `open_strict_test.go` 的 `corrupt_tail_not_truncated` 断言 `ErrCorruptWAL` 保持 PASS。
- 旧 `wal.Open` 仅增加数据 fd 锁，不改变旧格式扫描/截断错误语义。
- 新错误 var 与 option 均为 `wal` 包内新增导出项，属于新增 API，不删除现有 API；需要在设计审查中确认可接受。

#### 4.7.6 测试设计与预期结果（`wal/open_strict_test.go`、`wal/wal_test.go`）

| 测试/子用例 | 构造 | 预期 |
|---|---|---|
| 现有 `TestOpenStrictFreshAndReopen` | 保持 | PASS；fresh 空 WAL 可写、reopen 读取 1 条 |
| 空文件合法 | 预创建 0 字节 WAL 文件 → `OpenStrict` | 成功，`LastWALSequence()==0`，`ReadAllRecords()` 空；不写入 |
| `TestOpenStrictDirectoryRejections` | 非白名单文件、旧 `CXSN` Snapshot、未知 magic Snapshot、空 Snapshot、Snapshot 无 WAL、非普通 WAL 文件 | 分别 `ErrUnexpectedDataDirEntry`/`ErrLegacySnapshotFormat`/`ErrUnsupportedSnapshotFormat`（空/未知）/`ErrUnexpectedDataDirEntry`/`ErrUnsupportedWALFormat`；目录条目/文件字节 SHA-256 不变 |
| `TestOpenStrictLegacyWALClassification` | 用旧 `wal.Open` + `Append` 生成旧 domain 格式 WAL（或直接写带合法 CXWL v1 帧+旧 payload）；另构造带旧 domain payload 的尾帧 | `OpenStrict` 返回 `ErrLegacyWALFormat`；文件字节/SHA 不变（不截断/不迁移） |
| `TestOpenStrictHeaderAndCorruptionMatrix` | 表驱动：magic 错、version=2、recordType=2 → `ErrUnsupportedWALFormat`；flags!=0、payloadLength>1MiB、截断头、截断 payload、CRC 错、seq gap（首条 2）、duplicate、乱序、完整合法帧但 payload 非 JSON、合法 JSON 但新 schema 缺字段/未知字段/非法 `clientOrderId` → `ErrCorruptWAL`；旧形状 payload → `ErrLegacyWALFormat` | 每个子用例精确 `errors.Is(err, want)`；原文件字节与 SHA-256 不变；无 `.lock`/临时文件产生 |
| `TestOpenStrictSnapshotValidatorHook` | 构造合法目录（空 WAL + 合法 CXS3 Snapshot 头部占位） | (a) `OpenStrict(path)` 无 validator → `ErrSnapshotValidationRequired`，目录字节不变；(b) 提供返回错误的 validator → 原错误链保留（如 `ErrSnapshotInvalidConfig`），无副作用；(c) 提供记录 `(snapshotPath, lastSeq)` 并在回调内尝试 `OpenStrict(path)` 的 validator → 回调收到正确路径/lastSeq，内部试图打开得到 `ErrLocked`（证明持锁），validator 返回 nil 后 `OpenStrict` 成功，`lastSeq` 正确 |
| `TestOpenStrictFailureCleanup` | 使用 `strictSyncDir` 注入错误，分别在“目录不存在”“空目录存在”场景调用 `OpenStrict`；使用 `strictAcquireLock` 注入非锁错误；使用注入返回 `ErrLocked` 验证并发例外策略 | `syncDir` 失败：返回原始错误；新建 WAL 被删除，创建的空目录被删除（原本存在的空目录保留），目录条目与调用前一致；非锁 acquire 失败同样清理；`ErrLocked` 例外下文件保留且返回 `ErrLocked`（按设计记录） |
| `TestOpenStrictInodeReplacement` | 利用 `strictOpenHook` 在打开 fd 后替换路径为另一 inode 文件 → 调用 `OpenStrict` | 返回 `ErrCorruptWAL`；新路径文件未被修改；原/新文件内容可断言；锁释放后可重新打开 |
| `TestOpenStrictLockContention` | 两个 `OpenStrict` 依次/并发（见 §4.1.4） | 第二个 `ErrLocked`；关闭后可打开；并发唯一胜出 |
| `TestStrictScanNeverTruncates`（MINOR-03） | 合法 WAL 尾部附加不完整帧/垃圾字节 → `OpenStrict` 与 `ReadAllRecords`（需先打开？打开会失败；可对通过 `OpenStrict` 成功后的实例读取合法文件再？使用内部 `scanStrictFile` 直接测试或注入只读文件） | 严格扫描返回 `ErrTruncatedRecord`/`ErrCorruptWAL`；文件字节长度与 SHA 不变；调用前后无 `Truncate`；`scanStrictFile` 签名不含 `allowTruncate` |

---

### 4.8 MINOR-03：严格扫描移除截断分支；Snapshot 对象键顺序语义明确

#### 4.8.1 严格扫描 `allowTruncate` 移除

- 修改 `wal/wal.go:526-625`：
  - 签名改为 `func scanStrictFile(f *os.File, visit func(Record) error) (scanResult, error)`（无 `allowTruncate` 参数）；
  - 删除所有 `if !allowTruncate`/截断分支及末尾 `if res.truncatedBytes > 0 { f.Truncate(...); f.Sync() }`；遇到不完整头/payload 一律返回 `ErrTruncatedRecord`（部分头错误规则见 §4.7.1）；`scanResult.truncatedBytes` 可删除或保持 0（建议删除字段/保持结构兼容若其他函数使用；`scanFile` 旧路径不受影响，可保留 `scanResult.truncatedBytes` 供 `scanFile` 使用）。
  - 更新调用方：`wal/open_strict.go:126` 改为 `scanStrictFile(file, nil)`；`wal/wal.go:316`（`ReadAllRecords`）改为 `scanStrictFile(w.file, func(record Record) error {...})`。
- 不修改旧 `scanFile`（`wal/wal.go:429-524`）的旧路径截断行为（旧 `wal.Open`/`ReadFrom`/`Scan` 属于过渡旧路径；完整移除是 `BLOCKER-03`）。
- 测试：
  - `TestStrictScanNoTruncateSignatureAndBehavior`：内部测试直接调用 `scanStrictFile`（无截断参数，编译即证明 API 移除）对含截断尾的临时文件；断言返回 `ErrTruncatedRecord`、文件长度/字节/SHA 不变；
  - 在 `OpenStrict` 现有 `corrupt_tail_not_truncated` 基础上增加空文件、纯截断头、截断 payload 变体；断言文件长度/内容不变；
  - 代码审查验收项：搜索 `wal/open_strict.go` 与 `wal/wal.go` 的严格路径无 `Truncate`/`allowTruncate` 调用（`grep -n "allowTruncate\\|Truncate" wal/*.go` 仅旧 `scanFile` 可命中，严格函数不命中）。

#### 4.8.2 Snapshot 解码对象键顺序决策

- **现状**：`EncodeSnapshotPayload`（`ledger/snapshot.go:301-668`）通过固定 DTO 结构体字段顺序 + 排序后的集合切片输出确定性字节（不使用 Go map 编码，无随机顺序）；`parseStrictNode`（`:733-757`）用 `map[string]*jnode` 存储对象，拒绝重复 key/未知字段/缺字段/尾随 token，但不要求对象键按升序出现。
- **规格解读**：规格 §6.1 要求 payload 为“严格 JSON 顶层对象（确定性键排序；禁止未知字段、重复 key、缺省/类型错误、非法枚举与越界值；严格 Token 级解码...）”，同时强调“解码严格校验 shape/字段/enum/金额/引用”。JSON 对象键顺序在语义上不承载值；且 Go 结构体编码顺序为字段声明顺序而非字典序，若解码强制键顺序将把传输格式绑定到实现字段顺序。权衡后裁定：
  - **编码确定性**：保持现有确定性编码（固定字段顺序/排序集合）是强制的；同状态编码字节必须完全一致。
  - **解码键顺序**：不将对象键顺序作为拒绝条件；解码必须拒绝重复 key、未知字段、缺字段、类型/范围错误、尾随 token、数组未排序/重复等；对合法但键顺序不同的对象接受，并在重新编码时输出规范确定性字节（与原始规范编码字节相等）。
  - 若未来独立审查要求解码也强制键顺序，应视为规格变更/新增约束，另行设计并明确预期错误类型；本设计不偷偷实施扩大化。
- 测试：
  - `TestSnapshotDecoderAcceptsPermutedObjectKeyOrder`：将合法 payload 的顶层/`genesis`/`state`/`market`/`order` 等对象键重排为另一顺序（保持值与数组顺序合法），重算 CRC 构造 record；断言 `DecodeSnapshotRecord` 成功且 `DecodeSnapshotPayload`/`EncodeSnapshotPayload` 对重新编码结果字节一致（规范化确定性）；同时保留 duplicate_key、unknown_field、missing_field、null_array、float_number 等拒绝用例不变。
  - 若字段重排但数组顺序破坏（如 markets/orders 未升序）仍拒绝（现有 `:1035-1037` 等断言覆盖，增加对应键顺序无关键）。

---

## 5. 实施顺序与依赖（供 M-D3 参考，不授权实施）

建议按以下顺序在一个授权的整改实施任务中完成，减少中间不兼容：

1. **基础校验与错误定义**（无行为扩散）：`wal/codec.go`（MAJOR-02 helper）、`ledger/order.go`（`ErrLegacyReservationCarrier`/clientOrderId 校验/validateOrderRecord）、`ledger/market.go` + `ledger/idempotency.go`（MAJOR-05 `buildMarketBindings`/`NewGenesisState`/移除 `AddMarket`）、`ledger/snapshot.go`（MAJOR-03 配置 fail-closed + MINOR-03 决策）。
2. **Apply 事件前置校验与旧测试补正**（MAJOR-06）：`ledger/batch_validation.go` + `ledger/order.go` 复用 helper；更新 `apply_test.go`/`reservation_test.go`。
3. **Planner 契约**（MAJOR-04）：`matching/planner.go` + `planner_test.go`（依赖第一步 helper/常量）。
4. **WAL 安全边界**（MAJOR-01/07/MINOR-03）：`wal/wal.go` 旧入口数据锁与 `scanStrictFile` 签名；`wal/open_strict.go` 分类矩阵/清理/hook；补测试。
5. **测试夹具迁移与全量验证**：更新受影响的 ledger 测试调用（NewGenesisState/AddMarket/配置 fail-closed）；执行 §6 命令并记录证据（由实施者另行产出实施报告，不在本设计阶段执行）。

依赖：
- `MAJOR-06` 测试依赖 `MAJOR-05`/`MAJOR-03` 的测试夹具变更（NewGenesisState 非空/显式上限、Snapshot 配置），但逻辑相互独立；
- `MAJOR-03` 与 `MAJOR-07` 在 `wal.OpenStrict` Snapshot 校验 hook 处衔接；
- `MAJOR-02` 的共享 `wal.ValidClientOrderID` 被 Planner/Codec/Apply/Snapshot 静态不变量复用。

---

## 6. 统一验证计划（未来实施后必须实际执行并记录）

> 本设计阶段未执行整改后验证；以下为实施阶段（M-D3/M-D4）的强制验证命令与验收记录要求。任何未执行项必须标 `NOT COVERED`/`UNKNOWN`，禁止以 `go test ./...` 整体通过替代逐项/逐命令证据。

### 6.1 基线命令

```bash
go test ./...
go test -count=1 ./...
go test -race ./...
go test -race -count=1 ./...
go vet ./...
git diff --check
```

预期：全部 exit 0，无输出/失败；若因环境无法执行某项须记录原因与 `UNKNOWN`/`NOT COVERED`。

### 6.2 针对性验证

```bash
go test -count=1 -v ./wal/ -run 'TestOpenStrict|TestOpenStrictAndLegacy|TestLegacyOpenRejectsOpenStrict|TestStrictScanNeverTruncates'
go test -count=1 -v ./ledger/ -run 'TestStrictClientOrderID|TestApplyRejectsInvalidClientOrderID|TestSnapshotRejects|TestNewGenesisState|TestMarket|TestLegacy|TestValidFunded'
go test -count=1 -v ./matching/ -run 'TestPlanner|TestLimit|TestMarket|TestPlan'
go test -race -count=1 ./wal/ ./ledger/ ./matching/
```

### 6.3 代码范围与静态检查

```bash
git status --short
git diff --stat
git diff --name-only
grep -rn "AddMarket" --include='*.go' .
grep -rn "allowTruncate" wal/*.go
grep -rn "Truncate" wal/open_strict.go
```

验收要求：
- `git diff --name-only`/`git status --short` 仅包含 §3.1 白名单文件（外加后续授权产物），不得包含 §3.2 范围外文件改动或回退；
- `AddMarket` 在 `*.go` 无残留引用/导出（如实现阶段采用替代方案须在设计审查记录并由用户批准）；
- `wal/open_strict.go` 与严格扫描路径不含 `Truncate`/`allowTruncate` 截断分支（旧 `scanFile` 的 `Truncate` 保留允许，需在报告中说明属旧路径范围外）；
- `go test -race -count=1 ./...` 通过（即使本任务不改 Engine，也作为回归）；
- 覆盖率仅作观察记录，不作为唯一验收门槛；不得虚构测试输出、不得把未执行的 FZ/SIGKILL/真实断电标 PASS。

### 6.4 明确不在本整改验证范围

- FZ-01～FZ-11 目标测试名称、SIGKILL 子进程、真实断电、固定种子模型、Engine/HTTP/Recovery 集成测试：继续 `NOT COVERED`/范围外（`BLOCKER-05`、`BLOCKER-01` 等）；
- 真实 syscall 故障注入：本设计 §4.7 的失败注入为函数变量级确定性注入，报告中必须如实标注故障边界类型，不冒充 OS/硬件故障。

---

## 7. 验收标准（逐项对应审查问题编号）

### 7.1 MAJOR-01

- [ ] 旧 `wal.Open` 在保留 `.lock` 锁行为的同时，对数据 fd 获取排他 `flock`；失败时关闭/释放并返回 `ErrLocked`（锁竞争场景）；
- [ ] `wal.OpenStrict` 仍满足规格 §6.3：同一数据 fd 排他锁、同 fd 严格扫描、同 fd 追加，不创建 `.lock`；
- [ ] 双向测试证明 `Open`↔`OpenStrict` 同路径互斥（两顺序均 `ErrLocked`），关闭后另一入口可打开；并发 `OpenStrict` 恰好一个成功；
- [ ] 既有旧锁测试（`.lock` 存在、双开 `ErrLocked`、跨进程锁）保持 PASS；
- [ ] 设计/实现明确旧入口仅过渡、不新增调用方，未声称完成旧路径退场/Engine 迁移。

### 7.2 MAJOR-02

- [ ] `wal/codec.go` 对 7 类事件全部 `clientOrderId` 字段（含 TradeExecuted 两字段）执行非空、1..64、`0x21..0x7E` 严格编码与解码校验，错误链可用 `errors.Is(..., ErrInvalidPayload)` 判定；
- [ ] `ledger/order.go` 的 `applyOrderAccepted`/`applyOrderRejected`/`applyOrderOpened`/`applyTradeExecuted`/`applyOrderFill`（含 PartiallyFilled/Filled）/`applyOrderCanceled` 及 `validateOrderRecord` 同步校验，非法值返回 `ErrInvalidOrder`（静态不变量包装为 `ErrInvalidState`）；
- [ ] Snapshot 解码/Replay 经 `validateOrderRecord` 拒绝非法 `clientOrderId` 的订单；
- [ ] 边界用例：1/64 字节合法、`!~` 合法；空/65/空格/控制/非 ASCII 拒绝；每类事件正反测试与状态不变断言通过。

### 7.3 MAJOR-03

- [ ] `DecodeSnapshotPayload`/`DecodeSnapshotRecord`/`LoadSnapshotFile` 在 `expectedMarkets` 为 `nil`/空、存在重复/非法结构、`expectedMax == 0` 时均返回错误且 `errors.Is(err, ErrSnapshotInvalidConfig)`，不再存在任何跳过分支；
- [ ] 配置合法但 Snapshot Markets/ConfigHash/Max 不一致仍按现有错误路径拒绝（`ErrSnapshotInvalidState`/`ErrSnapshotInvalidPayload`）；
- [ ] `DecodeSnapshotRecord`/`LoadSnapshotFile` 使用显式配置；旧 `CXSN`、未知 magic 等拒绝行为保持且需有效配置（测试已迁移）；
- [ ] 测试覆盖 nil/空/零/重复/非法 expected 配置及合法 round-trip；无 schema 变更。

### 7.4 MAJOR-04

- [ ] `matching.CommandMeta` 定义并作为 `PlaceInput`/`CancelInput` 唯一元数据来源；无分散重复字段；
- [ ] Planner 对 `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL`：拒绝零 `RequestHash`（`ErrInvalidCommandMeta`）、拒绝与命令字段复算不一致的非零 Hash（`ErrRequestHashMismatch`）、拒绝非法 ClientID/Key/RequestID/AccountID/Scope；
- [ ] Planner 只读校验 `state.Cursors.ValidateState` 及输入 WAL/Command/Event 序列/ID 与 Cursors 精确匹配（`ErrCursorMismatch`），不修改 StateStore/输入；
- [ ] 测试辅助不再清空/回填 Hash，现有 planner 流程测试全部在显式合法元数据路径通过；新增透传/篡改/缺失/Cursors/状态不变测试；
- [ ] `OriginalResponseSummary` 保持规格确定性映射并有成功/拒绝用例验证（未引入调用方伪造字段）；
- [ ] 未实现/未声称实现 Engine Lookup/Replay/并发屏障（范围外）。

### 7.5 MAJOR-05

- [ ] `StateStore.AddMarket`（及无调用方的 `validateMarketBinding`）已移除；`AddMarket` 无仓库引用/导出入口；
- [ ] `NewGenesisState(markets []MarketBinding, maxIdempotencyEntries uint64)` 拒绝空/nil 市场、重复市场、非法结构、零上限；不再有可变默认上限；合法 Genesis 通过不变量与 Cursor 校验；
- [ ] 静态与运行时边界明确：Genesis 无 Assets 通过静态不变量；缺失/停用资产用于新订单/模拟入账被运行时校验拒绝；历史/静态状态不因资产停用被误拒；
- [ ] 相关测试完成迁移（market/order/batch_validation/idempotency/planner 的调用适配），全量测试 PASS；无 `StateStore` 字段/schema 变化。

### 7.6 MAJOR-06

- [ ] 旧 Reservation 两事件载体拒绝测试构造的 Batch 具有完整 `IdempotencyKey`/`IdempotencyResult`（与事件/序号/游标匹配）、合法 `AccountVersionChanges` 与合法事件序号；
- [ ] Created/Consumed/Released 三类旧载体均覆盖；断言 `errors.Is(err, ErrLegacyReservationCarrier)` 与 `errors.Is(err, ErrInvalidBatch)`，且 **不是** `ErrInvalidIdempotency`（证明越过信封/结果早期失败、触达事件/旧载体校验）；
- [ ] 断言 `reflect.DeepEqual(state, stateBeforeClone)` 状态不变；错误优先级变更不破坏其他 Apply/Planner 测试；
- [ ] 合法订单批次仍通过事件集合校验与 Apply，无回归；
- [ ] 未声称完成 Replay/Engine 幂等（范围外）。

### 7.7 MAJOR-07

- [ ] `classifyStrictScanError` 实现 §4.7.1 完整矩阵，无默认归 `ErrLegacyWALFormat`；严格 payload 损坏与新 schema 非法归 `ErrCorruptWAL`，旧 domain 形状 payload 归 `ErrLegacyWALFormat`；magic/version/recordType 归 `ErrUnsupportedWALFormat`；CRC/截断/序号/flags/头结构归 `ErrCorruptWAL`；
- [ ] 旧 domain payload 探测只读、确定性，不调用旧 `decodePayload`，不改变文件；不完整尾帧不因部分头字节被误归为 Unsupported；
- [ ] 目录预检/旧格式/未知 Snapshot/损坏/锁/inode 变化等拒绝路径保持目录条目与原文件 SHA-256 不变（不创建 `.lock`/临时文件、不截断/不删除/不覆盖）；
- [ ] 新建 WAL 后 `acquireLock`/`syncDir` 失败清理已创建 WAL 与本次创建的目录（`ErrLocked` 并发例外按设计记录并有注入测试）；清理失败不掩盖主错误；
- [ ] `OpenStrict` 支持 `WithSnapshotValidator`；存在 `CXS3` Snapshot 且无 validator 时返回 `ErrSnapshotValidationRequired`；validator 在持锁期间被调用、失败无副作用且错误链保留；测试证明 `OpenStrict`/`Open` 持锁互斥；
- [ ] 测试矩阵覆盖旧 WAL、不支持 magic/version/recordType、flags/头结构/CRC/截断/序号缺口重复乱序、未知/旧/空 Snapshot、空文件、锁竞争（含并发/inode 替换/失败注入）；故障注入类型在报告中如实标注；
- [ ] 端到端 Recovery/完整 Snapshot+WAL 边界校验仍归 `BLOCKER-03`，未在本项声称完成。

### 7.8 MINOR-03

- [ ] `scanStrictFile` 签名无 `allowTruncate` 参数，严格路径无 `Truncate`/`Sync` 截断分支；调用方 `open_strict.go`/`ReadAllRecords` 更新；旧 `scanFile` 旧路径语义未变；
- [ ] 测试证明严格扫描/`OpenStrict` 遇不完整尾帧拒绝且文件长度/字节/SHA 不变；
- [ ] Snapshot 解码对象键顺序语义按 §4.8.2 明确并通过测试：重排对象键仍可解码且重新编码为规范确定性字节；重复/未知/缺失/类型/排序错误仍拒绝；确定性编码测试保持 PASS。

### 7.9 全局验收（M-D3/M-D4 阶段）

- [ ] 仅修改 §3.1 白名单文件；未触碰 §3.2 范围外文件/删除项；未执行 Git 写操作（Commit/Push 等另行授权）；
- [ ] §6 所列基线/race/vet/diff 命令在最终代码上实际执行并记录（含输出摘要/环境/时间）；未执行项标 `NOT COVERED`/`UNKNOWN`；
- [ ] 无新的越权声明、无伪造测试结果、无把 `BLOCKER-01～06` 或 FZ 目标测试标为完成；
- [ ] 独立设计审查（M-D2）通过并取得用户实施授权（M-D3）后，才可开始代码修改。

---

## 8. 风险、未决问题、UNKNOWN 与回滚边界

### 8.1 主要风险与缓解

| 风险 | 说明 | 控制/验证 |
|---|---|---|
| 旧 `wal.Open` 增加数据 fd 锁影响旧 Engine/测试 | 旧入口仍创建 `.lock`；若旧路径期望“仅 `.lock`”或与其它进程共享数据 fd 不受锁保护，新增锁会拒绝并发旧打开 | 保留 `.lock` 语义，补双向互斥/跨进程测试；旧引擎单实例行为不变；不新增旧调用方 |
| `OpenStrict` Snapshot 校验改为 fail-closed | 在 Recovery/Engine 尚未传入 validator 前，带 `CXS3` Snapshot 的目录无法通过无参 `OpenStrict` 打开（这是有意的安全边界） | 测试覆盖 `ErrSnapshotValidationRequired`；文档明确需传 `WithSnapshotValidator`；完整 Recovery 接线留待授权任务 |
| 移除 `AddMarket`/改变 `NewGenesisState` 签名 | 仓库外是否有调用方未知；仓库内测试需迁移 | 已核实仓库内无生产调用方、仅 2 个测试文件用 `AddMarket`、若干测试调用 `NewGenesisState`；实施后全量编译/测试；外部未知标 `UNKNOWN` |
| Planner 结构体 API 变更 | 未来 Engine 需按新契约构造 `CommandMeta`；当前无生产调用方 | 统一 `CommandMeta` + hash 复算测试 + 现有 planner 测试迁移；范围外 Engine 另行实施 |
| 校验顺序变化（MAJOR-06） | 某些畸形批次错误 sentinel 优先级改变 | 明确 `validateOrderCommandEventSet` 先于 `validateResultAgainstEvents`；全量测试验证；新测试断言 `ErrLegacyReservationCarrier` 非 `ErrInvalidIdempotency` |
| 严格扫描错误探测依赖旧 JSON 形状 | 极端/混合损坏 payload 可能被判为 `ErrCorruptWAL` 或 `ErrLegacyWALFormat` 边界情况；需确定性测试 | 定义明确特征（顶层无 `accountVersionChanges`、旧键集、旧 domain 大写字段）；表驱动测试覆盖旧 payload、新 schema 损坏、无效 JSON；全部拒绝且不修改文件；不保证猜测历史字节来源 |
| 失败清理与并发竞争 | 新建 WAL 后 `ErrLocked` 并发例外可能留下文件；清理失败可能残留目录 | 明确不可 unlink 他人持锁 inode 的安全优先；测试仅对可控注入断言；真实 OS 故障保持 `UNKNOWN` |
| Snapshot 解码键顺序选择 | 规格文字“确定性键排序”可能被读作解码必须拒绝非规范顺序 | 本设计显式裁定并记录理由 + 测试；若审查坚持拒绝需规格澄清/另立任务 |
| `StateStore.Markets` 仍为导出 map | 移除 `AddMarket` 不能阻止包外代码直接改 map；完全封装属架构/schema 变更 | 记录残余风险；未来 Engine 契约只读/深拷贝；本任务不扩大范围；测试/审查重点不在公开 map 封装 |

### 8.2 未决问题与 UNKNOWN（需审查/用户明确）

1. `UNKNOWN`：仓库外是否存在调用 `ledger.NewGenesisState`、`AddMarket`、`matching.Plan*`、`wal.Open` 的外部模块（当前仓库内已核实无相关生产调用方，但无法证明仓库外）。
2. `UNKNOWN`：旧 Stage 3.5 数据目录的实际分布与运维备份流程；本设计仅保证严格入口识别并拒绝旧格式且不修改，不提供迁移。
3. `UNKNOWN`：真实断电/硬件缓存丢失语义；本设计所有失败清理/文件不变断言均针对进程内正常返回/函数注入路径，不代表断电保证。
4. `UNKNOWN`：在特定文件系统（网络/共享 FS）上 `flock` 语义与 inode 替换行为；测试基于本地临时目录。
5. 待 M-D2 审查确认：`OpenStrict` 新增变参 option/`SnapshotValidator` API 是否可接受；`ErrSnapshotValidationRequired` 错误名/行为；`ErrSnapshotInvalidConfig`、`ErrLegacyReservationCarrier`、matching 错误 sentinel 命名；`NewGenesisState` 签名破坏是否需保留兼容包装（当前倾向直接改，因仓库内调用方可迁移且规格要求显式配置）。
6. 待审查确认：MINOR-03 对象键顺序“解码接受/编码确定”的裁定是否满足验收口径；若要求解码拒绝键顺序，需明确规格变更与实现（当前未设计）。
7. 待确认：`MAJOR-06` 错误优先级调整是否影响既有外部错误映射（当前无生产调用方，测试范围内验证）。

### 8.3 回滚边界

- **本设计阶段**：未修改任何生产/测试/其他文档，未执行 Git 写操作；本文档为唯一新增文件 `docs/STAGE3_6_REMEDIATION_DESIGN.md`。回滚仅需由用户/授权维护者移除该文件；不得由 agent 执行 `git reset/checkout/stash/clean` 或删除既有文件。
- **未来实施阶段（另行授权后）**：所有改动应限制在 §3.1 白名单内且保持未提交工作区；回滚边界为白名单文件的本次 diff（不触碰既有 WIP/范围外文件/文档）。因既有工作区本身包含大量未提交改动（18 M + 2 D + 13 未跟踪），不得以 Git 全局 reset/checkout 作为回滚手段；需由授权执行者按文件/补丁审核回退。若实施需要范围外文件修改或规格变更，应停止并报告用户，不得自行扩围。

---

## 9. 交付物与证据索引

### 9.1 本任务交付物

- 唯一交付文件：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md`（本文件）；
- 未生成/修改其他任何文件；未执行代码实施或 Git 写操作。

### 9.2 证据索引

- 权威规格：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（§4 Cursors/Idempotency、§5 Engine 集成、§6 Snapshot/Recovery、§7 测试/验收、§8 文件范围）；
- 独立审查报告：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md`（§6 问题清单 `MAJOR-01`～`MAJOR-08`/`MINOR-03`、§8 建议）；
- 事后设计与 Manifest：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`（§5.5/§8.2 R-13 等）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md`（§4 D4、§5 范围外、§6 D5）；
- 既有实现关键源码：
  - `wal/open_strict.go`、`wal/wal.go`、`wal/codec.go`、`wal/lock_unix.go`、`wal/schema.go`；
  - `ledger/idempotency.go`、`ledger/market.go`、`ledger/order.go`、`ledger/apply.go`、`ledger/batch_validation.go`、`ledger/snapshot.go`、`ledger/state.go`、`ledger/cursor.go`；
  - `matching/planner.go`；
  - `domain/events.go`（旧 domain 形状对照）；
- 既有测试：`wal/open_strict_test.go`、`wal/wal_test.go`、`wal/codec_test.go`、`ledger/apply_test.go`、`ledger/reservation_test.go`、`ledger/batch_validation_test.go`、`ledger/idempotency_test.go`、`ledger/market_test.go`、`ledger/order_test.go`、`ledger/snapshot_test.go`、`matching/planner_test.go`；
- 本设计阶段实际命令证据见 §2.1。

---

## 10. 最终声明

1. 本文是 `PE-S36-REM-001` Rev 1 的**事前整改设计文档**，针对 `MAJOR-01`～`MAJOR-07` 与 `MINOR-03` 提出最小可实施、可测试、符合 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` 的整改方案；不构成代码实施、验收、Commit、Push 或部署授权。
2. 本文未修改任何代码、测试或其他文档，也未执行任何 Git 写操作；所有“预期/验收”项须在后续 M-D2 独立审查、用户实施授权（M-D3）及实际执行验证后才能标 PASS。
3. `BLOCKER-01`、`BLOCKER-02`、`BLOCKER-04`、`BLOCKER-05`、`BLOCKER-06`、完整 Recovery/Engine/HTTP/管理 Planner/FZ 验收，以及 `MAJOR-08` 范围外文件处理均**不在本任务范围**，本文不声称解决或验收；范围外文件保持工作区现状，未经用户逐项再次授权不得修改或回退。
4. 对本文中的设计裁定（特别是 `MAJOR-01` 同 fd 锁 + 旧入口数据 fd 锁、`MAJOR-03` fail-closed 约定、`MAJOR-05` 移除 `AddMarket`/显式 Genesis 参数、`MINOR-03` Snapshot 解码键顺序决策）存在不同意见时，应由独立 Reviewer/Maintainer 记录为问题并交用户决定，不得在实施中擅自扩大范围或修改规格。
