# IMPLEMENTATION_STATUS.md — 阶段实际完成状态

> 文档类型：状态记录。  
> 最后核对：2026-12-18（方案 A：取消 V1 兼容/迁移；Stage 3.1 实现与测试），当前分支 `stage3-design`。  
> 核心口径：**设计冻结 ≠ 生产代码完成 ≠ 验收通过**。设计、实施、验收结论必须分开。  
> 证据标签：`[已验证]` 本轮 Git / 源码 / 真实命令执行；`[历史记录]` 交接材料、`docs/` 报告与历史 Commit；`[MAINTAINER REVIEW (NOT INDEPENDENT)]` maintainer 自审/差异复核，非独立验收；`[用户最终验收]` 用户保留最终验收权；`[范围外]` 当前阶段未覆盖。

## 1. Git 基线 **[已验证]**

| 项目 | 当前事实 |
| --- | --- |
| 当前分支 | `stage3-design`，跟踪 `origin/stage3-design` |
| HEAD | `8f9a23e1491206e3a66dcdf75a3ff3bf39d3032f` |
| `origin/stage3-design` | 与 HEAD 相同，`HEAD...origin/stage3-design` 为 `0 0` |
| `origin/dev` / 本地 `dev` | `508ab4eac3b0c723109b27c3b2a45711501ed142` |
| `dev...stage3-design` | `0 6`，即设计分支比 `dev` 多 6 个提交 |
| `dev..HEAD` 差异 | 仅 `docs/` 下 21 个文件：15 份 Stage 2 文档整理 + 6 份 Stage 3 设计文档；无生产代码差异 |
| 远端 | `git@github.com:yiiewang/crypt-exchange.git` |
| Go module / 工具链 | `github.com/cloakscn/crypto-exchange`；`go.mod` 声明 `go 1.23.3`，本机 `go1.24.13 linux/amd64` |
| 治理文件建立前工作区 | 干净，无已修改/未跟踪文件；`git status --short --branch` 仅显示 `## stage3-design...origin/stage3-design` |

历史 Commit 定位：

- `508ab4e`：Stage 2 代码基线 / `dev`。
- `21a5c1c`：`docs: complete Stage 3 schema type contract`，交接材料所称设计冻结提交。
- `8f9a23e`：`docs: finalize Stage 2 documentation set`，当前 `stage3-design` HEAD。

## 2. 阶段状态总表

| 阶段 | 历史记录 | 本轮源码核对 | 本轮测试证据 | 当前状态 |
| --- | --- | --- | --- | --- |
| Stage 0 ～ Stage 2.3.6-C | 各实施/审查/测试报告标记已完成或通过 | 对应源码、测试文件与能力存在 | 四条基线命令真实执行 PASS；SIGKILL / 故障注入测试文件存在 | **[历史记录] 已完成；[已验证] 当前基线可用**，但历史 PASS 不改写为本轮重新验收 |
| Stage 2 文档整理 | `8f9a23e` 完成 | `docs/STAGE2_*.md` 共 15 份存在 | 不适用 | **[已验证] 文档已入库** |
| Stage 3 六份设计文档 | `DESIGN FREEZE PASS（仅设计协议层）` | 6 份文件存在，含规范性冻结协议及 2026-12-18 闭合修订 | 实现/测试均 NOT COVERED | **[历史记录] 六份设计文档曾记录 DESIGN FREEZE PASS；[已验证] 未实现生产代码；2026-12-18 已追加 Stage 3.1 规范性闭合补充；Stage 3.2～3.6 门槛 R-15～R-19 待对应阶段关闭，Stage 3 整体尚未完整冻结** |
| Stage 3.1 Domain / Schema / WAL | 方案 A 修订后已实现：V2 DTO/严格 Codec/WAL AppendExpected/Record 读路径/专项测试 | `wal/schema_v2.go`、`wal/codec_v2.go`、`wal/wal.go` 已存在；V1/Migration 兼容已取消 | `go test ./...` / `-race` / `go vet ./...` PASS；wal 53 个顶层测试 PASS | **方案 A 实现工作区 PASS；用户最终验收待定；Commit / Push 未授权** |
| Stage 3.2 Account / Asset / Balance | 待规划 | `domain.StateStore` 无资金状态 | NOT COVERED | [范围外] 未实施 |
| Stage 3.3 Journal / Ledger | 待规划 | 无 Journal / Posting / 账务不变量 | NOT COVERED | [范围外] 未实施 |
| Stage 3.4 Reservation | 待规划 | 无 Reservation / ReservationEntry | NOT COVERED | [范围外] 未实施 |
| Stage 3.5 Funded Order / Settlement | 待规划 | 无 Origin / Funded / Settlement Group | NOT COVERED | [范围外] 未实施 |
| Stage 3.6 Migration / Recovery / Integration | 待规划 | 无只读 Scanner、Generation、CURRENT、Marker、V2 Snapshot | NOT COVERED | [范围外] 未实施 |

`docs/STAGE3_TEST_PLAN.md` §16 的 FZ-01～FZ-12 冻结专项验收矩阵明确标注 **NOT COVERED**；该表定义实施后验收，不表示 Stage 3 测试已执行。

## 3. 历史设计冻结记录与实现边界

> 说明：本节“设计冻结”为六份 Stage 3 设计文档的历史记录。2026-12-18 用户曾撤销“方案已冻结 / 已验收”结论并要求退回修订；随后用户指出 Stage 3.1 仍不能开工，CodeBuddy 已确认停工。maintainer 在用户授权下完成 `docs/STAGE3_1_SPEC_CLOSURE_REPORT.md` D-01～D-10 规格闭合，并将 `docs/STAGE3_1_IMPLEMENTATION_SPEC.md` 更新为“规格闭合版（可实施基线；实施未授权）”。R-15～R-19 仍为 Stage 3.2+/3.6 后续阶段门槛，Stage 3 整体设计尚未完整冻结。

**[历史记录]** `docs/STAGE3_FINAL_ARCHITECTURE_REVIEW.md` §9：

- 设计维度：交易/账务语义、V1/V2 Schema、幂等兼容、Apply/Settlement、Snapshot/Replay、Migration/Generation 均为 **PASS（设计协议层）**。
- 实现/测试维度：全部 **NOT COVERED**。
- OS 崩溃 / 断电：**UNKNOWN**；SIGKILL 只证明进程崩溃。
- §9.4：设计冻结不授予 Stage 3.1 代码/测试实施、合并 `dev`、部署或真实资金接入权限。

**[已验证]** 当前源码仍为 Stage 2 V1：

- `domain.StateStore` 只有 `MarketSpecs`、`Orderbooks`、`Orders`、`Trades`、`IdempotencyIndex` 与 6 个游标。
- `domain.EventBatch` / `wal.payloadBatch` / `engine.snapshotPayload` 均为 V1。
- `wal.WAL` 只有 `Append(batch)`；无 `AppendExpected(expected, batch)`。
- `engine.commitBatch` 顺序为候选校验 → WAL Append + fsync → `ApplyBatch` → 原子发布。
- `wal.Open` 对确认的 torn tail 会执行 `Truncate + Sync`；不能作为 Migration 只读扫描工具。
- `engine/snapshot.go` 强制 `SchemaVersionV1`，DTO 不含资金状态。
- `CommandRejected` 不是 DomainEvent；不写 WAL、不分配持久化序号。
- HTTP 主路径使用 `UseNumber()` + `json.Number`；`engine.PlaceOrderArgs` 和部分 Reply/HTTP 输出仍保留 `float64` 兼容表示。

## 4. 本轮真实执行的基线验收 **[已验证]**

| 命令 | 结果 |
| --- | --- |
| `go test ./...` | **PASS**（非沙箱执行；其他包显示 cached） |
| `go test -count=1 ./...` | **PASS**，5 个包全部实际执行 |
| `go test -race ./...` | **PASS** |
| `go vet ./...` | **PASS**（无输出，退出码 0） |

补充：在默认沙箱下首次 `go test ./...` 时，根包两个 HTTP 监听测试因 `listen tcp 127.0.0.1:0: socket: operation not permitted` 失败；这是**环境限制导致的 FAIL/UNKNOWN**，不是代码失败。获授权后在非沙箱环境重跑为 PASS。测试缓存与临时目录重定向到 `/data/tmp`，前后 `git status --short --branch` 均为干净状态。

上述结果只证明本轮该 Commit、该环境、这组命令下的基线可用；不证明 OS 崩溃、真实断电或硬件写缓存丢失，也不构成 Stage 3 实施后的验收结论。

## 5. 现有测试覆盖形态 **[已验证]**

- Go 代码约 19,873 行，含 157 个 `Test*` 顶层测试函数、92 处 `t.Run`。
- 覆盖类别：`domain` Apply/Decimal、`engine` 单写者/并发/fail-stop/持久化/Snapshot/真实子进程 SIGKILL、`wal` Frame/Codec/锁/部分写/fsync、`main`/`server` HTTP 精度/幂等/重启/关闭顺序。
- 未发现 `AppendExpected`、`SchemaVersionV2`、`PayloadVersion`、`AccountVersionChanges`、`ResultKind`、`ManagementResult`、V2 严格解码或 duplicate JSON key 的生产代码/测试代码。

## 6. Stage 3 设计与代码差异报告状态

**[已验证]** 2026-12-17 只读接管报告已完成并输出以下差异：

- V2 Candidate Apply / `AppendExpected` 协议 vs V1 WAL Append → Apply 顺序；
- V2 Envelope / EventBatch / 严格 Decoder vs V1 `EventMeta` / `payloadBatch` / `json.Unmarshal`；
- V1/V2 Codec 隔离与 V1 黄金数据兼容 vs 单一 V1 解码路径；
- 只读 Migration Scanner vs 会截断的 `wal.Open`；
- V2 Snapshot / 资金状态 / Result Union / 新 Scope / Migration Generation 均未实现；
- `STAGE3_EVENT_SCHEMA.md` 的规范性条款被其他文档称为“第 12 节”，但文档标题层级中同时出现 `## 13`、`## 14` 和 `### 10`、`### 11`，交叉引用编号需确认。

**[MAINTAINER REVIEW (NOT INDEPENDENT)] 2026-12-18 maintainer 差异复核**

- 复核对象：2026-12-17 只读接管报告第 4 节差异表、六份 Stage 3 冻结文档与当前 V1 源码。
- 复核结论：上述六类差异成立；该次复核未发现新的源码/设计冲突。后续 2026-12-18 D-01～D-10 为再次只读核对发现并闭合的新差异，见本节下方及 `STAGE3_1_SPEC_CLOSURE_REPORT.md`。
- 编号引用裁定：规范性来源以 `docs/STAGE3_EVENT_SCHEMA.md` 的 `## 冻结协议总则（Stage 3 V2；规范性条款）` 及其后续 `### 10. 规范字段类型与编码（冻结）`、`### 11. ManagementResult Union 字段类型` 的**标题文本**为准；`## 13`、`## 14` 为后续补充章节；编号顺序不一致仅作为文档缺陷记录，不改变冻结协议内容，也不修改六份正式设计文档。
- 边界：本结论是 maintainer 自审，**不是独立审查 PASS**；最终验收权归用户。CodeBuddy 后续实施若发现新冲突，必须暂停并提交差异报告，不得静默改变历史 V1 数据或冻结协议。

**[MAINTAINER REVIEW (NOT INDEPENDENT)] 2026-12-18 Stage 3.1 规格闭合（D-01～D-10）**

- 复核触发：用户指出 Stage 3.1 仍不能开工；maintainer 只读调查发现 19 种 V2 payload 字段/枚举缺失、Legacy 迁移编码冲突、`MIGRATION_IMPORT` 校验无法在 3.1 执行、空 `requestId`/无幂等键历史兼容、历史结果 `SchemaVersion`/`MatchesSummary=nil`/WALSequence 映射转换以及 WAL 截断与混合追加边界歧义；
- 用户授权形成差异报告并完成规格闭合；CodeBuddy 已确认停工，不执行文件或代码操作；
- 已新建 `docs/STAGE3_1_SPEC_CLOSURE_REPORT.md`，并同步修订 `docs/STAGE3_EVENT_SCHEMA.md` §15、`docs/STAGE3_MIGRATION_DESIGN.md` §14、`docs/STAGE3_1_IMPLEMENTATION_SPEC.md`、`docs/STAGE3_FINAL_ARCHITECTURE_REVIEW.md` §10、`docs/ARCHITECTURE_DECISIONS.md` ADR-024 与本文件；
- 闭合结果：19 种 V2 事件 payload/枚举已固定；Migrated Legacy 以 V2 `LEGACY` 编码；V2 Decoder 结构接受 `LEGACY|FUNDED`、在线仅 `FUNDED`；历史 `PLACE_*`/`CANCEL` 允许空 `requestId` 与缺省幂等对；新 V2 在线结果 `schemaVersion=2`、迁移历史结果保留 `1`、V1 `MatchesSummary=nil` 语义化为 `[]`；映射改变时同步更新 `IdempotencyResult.WALSequence` 并保留源映射；`MIGRATION_IMPORT.requestId == MigrationID` 与全局唯一性归 3.6；`wal.Open` 只截断确认 torn-tail，完整非法帧不截断，`ScanRecords` 永不截断；
- 范围：本轮只修改文档；未修改生产代码/测试代码；未授权或执行 Stage 3.1 实施、Commit、Push、合并、部署；不是独立审查 PASS，最终验收权仍归用户。

## 7. 当前阻塞与待决事项

| 项目 | 状态 |
| --- | --- |
| Stage 3.1 实施状态 | 用户已授权直接实施；方案 A 修订后的 V2 协议基础设施与测试已落在工作区；最终验收待用户，Commit/Push 未授权 |
| 方案闭合状态 | **方案 A 已生效**：取消 V1 兼容/迁移；`STAGE3_1_IMPLEMENTATION_SPEC.md`、`STAGE3_EVENT_SCHEMA.md` 已按方案 A 修订；`STAGE3_MIGRATION_DESIGN.md` 仅作历史归档 |
| 外部独立审查者 | **无**；采用 maintainer 自审（非独立）机制，用户保留最终验收权 |
| `STAGE3_EVENT_SCHEMA.md` 编号引用 | **已由 maintainer 闭合**：以标题文本为准，并新增独立标题的 Stage 3.1 契约闭合补充 §15；编号历史缺陷不再作为实施歧义来源 |
| Maintainer 差异复核与闭合 | **已完成（非独立）**；见 §6 与 `STAGE3_1_SPEC_CLOSURE_REPORT.md`。D-01～D-10 已闭合并同步到冻结协议、迁移设计、3.1 规格与治理文件 |
| 实施分工 | 本会话按用户指令由 Codex 直接完成方案 A 设计与实现测试；不向 CodeBuddy 发送消息 |
| 用户最终验收 | 方案 A 实现与测试结果待用户审阅；最终验收权归用户 |
| `AppendExpected` 是否同批改造 `Engine.commitBatch` / Candidate Apply | **闭合裁定**：3.1 不改 `commitBatch`；Candidate Apply 切换为后续 3.1b/3.2 前置子阶段；见规格 §4.3 |
| V2 DTO 文件位置 | **方案 A 后固定**：`wal/schema_v2.go`、`wal/codec_v2.go`、`wal/schema_v2_test.go`、`wal/codec_v2_test.go`、`wal/codec_v2_compat_test.go`、`wal/append_expected_test.go`；V1 golden fixture（`wal/testdata/v1_*`）与 `wal/codec_v1_golden_test.go` 已按方案 A 删除；含 §5.7 的 `V2EventBatch`/`AppendExpectedV2`/`Record`/`ScanRecords`/`ReadAllRecords` 及导出错误标识 |
| V2 payload / 兼容 | **方案 A 已生效**：19 种 payload 字段/枚举固定；V2 只接受 `FUNDED`；所有在线命令统一要求非空 `requestId` 与幂等对；`LEGACY`、`MIGRATION_IMPORT`、V1 golden、混合 WAL、V1→V2 Migration 已删除 |
| R-15～R-19 后续阶段门槛 | **方案 A 后缩减**：RequestHash 规范化（3.2+）、ConfigHash 编码（3.2+/3.6）、V2 Snapshot（3.6）保留；Migration Marker / 只读 Scanner 随 Migration 取消 |
| `README.md` | 仍为早期项目描述，与当前架构不一致；修正需单独授权 |
| Commit / Push / 合并 / 部署 | 均未授权、均未执行 |

## 8. Stash 记录（用户决定：保留，不处理）

**[已验证] 元数据**

- 引用：`stash@{0}`
- Stash Commit：`21b4f1d8a7053354b1729ac3235c539be46e8a2c`
- 父 Commit：`508ab4eac3b0c723109b27c3b2a45711501ed142`、`ed9b7f9adb16a27864a1afea89942f7967948096`
- 时间：`2026-12-17 19:46:57 +0800`
- 说明：`WIP on dev: 508ab4e feat: complete event-sourced matching engine persistence`

**[已验证] `git stash show --stat`**

```text
 CHANGELOG.md                |   3 +
 domain/store.go             |   2 +-
 engine/snapshot.go          |  10 +
 orderbook/orderbook.go      | 384 ----------------------------------
 orderbook/orderbook_test.go | 488 --------------------------------------------
 5 files changed, 14 insertions(+), 873 deletions(-)
```

**[用户决定]** 保留，不处理，先记录进状态文档。

**[执行边界]** 本轮及后续未经明确授权不得 Apply、Pop、Drop、改写或基于该 stash 创建分支；它不是当前工作区修改，但属于未澄清的历史未完成工作。清理或关联分支需另行授权。

## 9. 治理文件建立与更新记录

**[用户授权，2026-12-17]**

> 授权建立 `AGENTS.md`、`docs/IMPLEMENTATION_STATUS.md`、`docs/ARCHITECTURE_DECISIONS.md`；不得修改生产代码、测试代码或 Stage 3 正式设计文档，不得 Commit、Push、合并、部署。

**[本轮执行]**

- 新建 `AGENTS.md`：长期规则、项目定位、架构原则、权限、测试要求、审查机制。
- 新建 `docs/IMPLEMENTATION_STATUS.md`：本文件，记录阶段实际完成状态与 stash 决定。
- 新建 `docs/ARCHITECTURE_DECISIONS.md`：已冻结架构决策索引。
- 未修改生产代码、测试代码、六份 `docs/STAGE3_*.md`、`README.md`、`CHANGELOG.md`。
- 未执行 Commit、Push、合并、部署；未进入 Stage 3.2。

**[用户授权，2026-12-18]**

> 授权修改 `AGENTS.md`、`docs/IMPLEMENTATION_STATUS.md`、`docs/ARCHITECTURE_DECISIONS.md`，采用 maintainer 自审（非独立）机制，用户保留最终验收权；不得修改生产代码、测试代码或 Stage 3 正式设计文档，不得 Commit、Push、合并、部署。Stage 3.1 暂不授权，先完成治理文件更新和 maintainer 差异复核。你还是负责大脑的活，具体干活让 CodeBuddy 做。

**[本轮更新]**

- 更新 `AGENTS.md` §6/§7/§13：角色改为 Codex maintainer（大脑）/ CodeBuddy 执行者（具体干活）/ 用户最终验收者；移除 ChatGPT 独立审查者，启用 `MAINTAINER REVIEW (NOT INDEPENDENT)`。
- 更新本文件 §6/§7/§10：记录 maintainer 差异复核、编号裁定、Stage 3.1 未授权状态与执行分工。
- 更新 `docs/ARCHITECTURE_DECISIONS.md` §1/§4/§5 与 ADR-019，并新增 ADR-021：maintainer 自审与 CodeBuddy 执行分工。
- 未修改生产代码、测试代码、六份 `docs/STAGE3_*.md`、`README.md`、`CHANGELOG.md`；未 Commit、Push、合并、部署；`stash@{0}` 仍保留、不处理。

**[用户最终验收与实施授权，2026-12-18]**

> 最终验收 `docs/STAGE3_1_IMPLEMENTATION_SPEC.md` 的裁定；授权 CodeBuddy 按该规格实施 Stage 3.1 协议基础设施，范围以 §4/§6/§7 为准；不得修改六份 Stage 3 正式设计文档，不进入 Stage 3.2，不 Commit、Push、合并、部署。

**[本轮状态更新]**

- 记录用户最终验收：R-01～R-20 裁定、§4.3 的 3.1 边界、R-04 `QuoteScale`、R-20 可选矩阵均由用户验收通过。
- 记录 CodeBuddy 的 Stage 3.1 实施授权；范围严格为 `docs/STAGE3_1_IMPLEMENTATION_SPEC.md` §4 允许范围、§6 文件清单、§7 测试规格与验收矩阵。
- 更新本文件 §7 阻塞项与 §10 结论；未修改 `AGENTS.md`、`docs/ARCHITECTURE_DECISIONS.md`、`docs/STAGE3_1_IMPLEMENTATION_SPEC.md`、六份 `docs/STAGE3_*.md`、生产代码/测试代码。
- 未 Commit、Push、合并、部署；未进入 Stage 3.2；`stash@{0}` 仍保留、不处理。
- Codex maintainer 等待 CodeBuddy 实施结果，随后做 `MAINTAINER REVIEW (NOT INDEPENDENT)` 证据复核；最终验收权仍归用户。

**[用户指令，2026-12-18] 撤销冻结/验收结论、规格退回修订、暂停实施授权**

> 撤销“方案已冻结 / 已验收”结论，将 `docs/STAGE3_1_IMPLEMENTATION_SPEC.md` 退回修订：补全 V2 Batch 类型与 WAL 读路径、payload 字段优先级表、ResultKind 字段矩阵，拆分 FZ 验收口径；单列 R-15～R-19 未决项；暂停 Stage 3.1 实施授权，待重新审核和用户裁定后再冻结。

**[本轮更新]**

- 修订 `docs/STAGE3_1_IMPLEMENTATION_SPEC.md`：状态改为退回修订稿；撤销此前“已冻结 / 已验收 / 已授权”结论；补全 §5.7 V2 Batch 类型与 WAL 读路径、§5.3 payload 字段优先级表、§5.5 ResultKind 字段矩阵、§7.3 FZ 验收口径拆分；§8.1 单列 R-15～R-19 未决缺口；§8.2 单列新增待裁定项。
- 按审核意见 A-01～A-03 补充修订规格：固定 `wal` 新导出错误标识（`ErrUnsupportedSchemaVersion` / `ErrBatchSchemaMismatch` / `ErrExpectedSequenceMismatch`）及语义；补充 V2 presence 与编码校验规则；补全 `matchesSummary` 嵌套字段；本文件 §2 历史状态表述按 A-06 同步。
- 更新本文件 §2/§3/§7/§9/§10：记录方案未冻结、Stage 3.1 实施授权暂停、此前最终验收与授权记录已撤销。
- 更新 `AGENTS.md` §1/§5.2/§5.3/§13 与 `docs/ARCHITECTURE_DECISIONS.md` §1/§3/§5（新增 ADR-022）同步当前状态。
- 未修改六份 `docs/STAGE3_*.md`、生产代码/测试代码、`README.md`、`CHANGELOG.md`；未 Commit、Push、合并、部署；`stash@{0}` 仍保留、不处理。

**[用户授权自审并输出可落地最终结果，2026-12-18]**

> 不用询问用户意见，由 maintainer 自行审核并直接输出可以落地的最终结果。

**[本轮定稿更新]**

- 发布 `docs/STAGE3_1_IMPLEMENTATION_SPEC.md` 最终冻结版：关闭全部 Stage 3.1 待定项；§8.2 逐项最终裁定 R-03、R-04、R-05、R-20、V1 宽松语义及 §5.7 类型/接口/错误标识；§8.1 将 R-15～R-19 明确为 Stage 3.2+/3.6 后续阶段门槛，不阻塞 Stage 3.1。
- 更新本文件 §2/§3/§7/§9/§10：记录 Stage 3.1 最终冻结（可实施）、生产代码尚未开始、Stage 3 整体尚未完整冻结。
- 更新 `AGENTS.md` §1/§5.2/§5.3/§13 与 `docs/ARCHITECTURE_DECISIONS.md` §1/§3/§5（新增 ADR-023，ADR-022 转为历史记录）。
- 未修改六份 `docs/STAGE3_*.md`、生产代码/测试代码、`README.md`、`CHANGELOG.md`；未 Commit、Push、合并、部署；`stash@{0}` 仍保留、不处理。

**[用户指令与授权，2026-12-18] Stage 3.1 停工、差异报告与规格闭合**

> 用户指出 Stage 3.1 仍不能开工，要求 maintainer 向 CodeBuddy 发送停工指令；CodeBuddy 确认不执行任何文件修改、Git 操作或代码调查。随后用户同意 maintainer 完成差异报告与规格闭合。

**[本轮闭合更新]**

- CodeBuddy 已收到并确认停工；当前无运行中的实施任务。
- 新建 `docs/STAGE3_1_SPEC_CLOSURE_REPORT.md`，记录并关闭 D-01～D-10。
- 修订 `docs/STAGE3_EVENT_SCHEMA.md`：新增规范性 §15，补齐 19 种 V2 事件 payload 精确字段、类型、presence、枚举、Legacy 迁移编码、空 `requestId`/缺省幂等对、历史结果转换和 WAL 边界。
- 修订 `docs/STAGE3_MIGRATION_DESIGN.md`：新增 §14，固定目标 V2 WAL 的 V1 历史转换与 `MIGRATION_IMPORT` Phase 边界。
- 修订 `docs/STAGE3_ARCHITECTURE.md` 与 `docs/STAGE3_APPLY_DESIGN.md`：同步 V2 Decoder 结构化接受 `LEGACY|FUNDED`、迁移历史显式 `LEGACY` 与禁止从零值推断的表述。
- 修订 `docs/STAGE3_1_IMPLEMENTATION_SPEC.md`：更新为规格闭合版（可实施基线；实施未授权），同步 §3/§5/§7/§8/§9/§10/§11。
- 修订 `docs/STAGE3_FINAL_ARCHITECTURE_REVIEW.md`：追加 §10 闭合说明。
- 修订 `docs/ARCHITECTURE_DECISIONS.md`：新增 ADR-024，并更新相关 ADR 状态。
- 更新 `AGENTS.md` 与本文件状态。
- 未修改生产代码/测试代码；未执行代码测试；未 Commit、Push、合并、部署；未恢复 Stage 3.1 实施授权；`stash@{0}` 仍保留、不处理。

## 10. 当前结论

**[已验证]** 2026-12-18 方案 A 修订后：V2 协议基础设施（`wal/schema_v2.go`、`wal/codec_v2.go`、`wal/wal.go`）与专项测试已写入工作区；`go test ./...`、`go test -count=1 ./...`、`go test -race ./...`、`go vet ./...` PASS；wal 53 个顶层测试 PASS。

**[MAINTAINER REVIEW (NOT INDEPENDENT)]** 方案 A 已按用户决定生效：取消 V1 旧数据兼容与 V1→V2 Migration，保留当前 V1 运行代码；`STAGE3_MIGRATION_DESIGN.md` 仅作历史归档。最终验收权归用户，Commit/Push/合并/部署仍未授权。
