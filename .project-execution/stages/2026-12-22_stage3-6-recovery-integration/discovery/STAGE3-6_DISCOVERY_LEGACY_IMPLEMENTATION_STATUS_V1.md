# STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md — 阶段实际完成状态
> [LEGACY/ARCHIVED 迁移注记 2026-12-24] 本文件原路径 `docs/IMPLEMENTATION_STATUS.md` 已按 Stage 3.7 文档迁移任务归档至当前路径；旧路径仅作历史追溯，现行状态见 `.project-execution/project-management/IMPLEMENTATION_STATUS.md`。

> 文档类型：状态记录。
> 最后核对：2026-12-22（Stage 3.5 已提交；Stage 3.6 处于流程偏离补救后的 **`REVISION_REQUIRED`**：D1 现状记录、D2 事后设计（RETROSPECTIVE DESIGN）、D3 独立事后设计审查（RETROSPECTIVE DESIGN REVIEW）与 D4 用户决定已记录；独立审查对既有实现结论为 FAIL（6 BLOCKER + 8 MAJOR），用户 D4 选择方案 2「有条件保留 + 先整改再决定」；整改代码实施范围尚未获授权，当前仅完成 D4 记录与经授权的 D2 文档修正；所有 Stage 3.6 实现仍未验收、未 Commit），当前分支 `stage3-design`。
> 核心口径：**设计目标态 ≠ 生产代码完成 ≠ 验收通过**。设计、实施、验收结论必须分开。
> 证据标签：`[已验证]` 本轮 Git / 源码 / 真实命令执行；`[历史记录]` 交接材料、`docs/` 报告与历史 Commit；`[MAINTAINER REVIEW (NOT INDEPENDENT)]` maintainer 自审/差异复核，非独立验收；`[用户最终验收]` 用户保留最终验收权；`[范围外]` 当前阶段未覆盖。

## 1. Git 基线 **[已验证]**

| 项目 | 当前事实 |
| --- | --- |
| 当前分支 | `stage3-design`，跟踪 `origin/stage3-design` |
| HEAD | `dde668f5dc97990a0eec374cf320f4d44f5cf556`（`Implement Stage 3.5 funded orders, settlement, and matching planner`） |
| `origin/stage3-design` | `8f9a23e1491206e3a66dcdf75a3ff3bf39d3032f`；本地 HEAD 领先 7 个提交 |
| `origin/dev` / 本地 `dev` | `508ab4eac3b0c723109b27c3b2a45711501ed142` |
| `dev...stage3-design` | `0 13`，即设计分支比 `dev` 多 13 个提交 |
| 远端 | `git@github.com:yiiewang/crypt-exchange.git` |
| Go module / 工具链 | `github.com/cloakscn/crypto-exchange`；`go.mod` 声明 `go 1.23.3`，历史记录中的本机工具链为 `go1.24.13 linux/amd64` |
| 本轮工作区 | 去版本化、Stage 3.1、Stage 3.2、Stage 3.3、Stage 3.4、Stage 3.5 均已在本地提交；Stage 3.6 除规格草案外，已有未提交基础实现（`wal/open_strict.go`、`ledger/cursor.go`、`ledger/idempotency.go`、`ledger/snapshot.go` 及对应 Codec/State/Genesis 调整） |
| Commit / Push | 去版本化、Stage 3.1、Stage 3.2、Stage 3.3、Stage 3.4、Stage 3.5 已在本地 Commit；Stage 3.6 未 Commit；Push 未授权、未执行 |

历史 Commit 定位：

- `508ab4e`：Stage 2 代码基线 / `dev`。
- `21a5c1c`：历史设计冻结提交。
- `8f9a23e`：Stage 2 文档整理，`origin/stage3-design` 当前位置。
- `8f79e36`：历史 Stage 3.1 V2 协议基础设施；已被 `3171d68` 取代，不再是现行目标态证据。
- `3171d68`：完成代码去版本化收敛。
- `fa1a947`：提交 Stage 3.1 严格 Codec/WAL 规格内实现、用户验收闭合文档与过渡例外登记。
- `d4187e4`：提交 Stage 3.2 `ledger` 首版实现（Account/Asset/SystemControl/ApplyBatch）、3.2 规格与状态文档。
- `8ab1476`：提交 Stage 3.3 `ledger` 首版实现（Journal/Posting/Credit、模拟入账、余额投影）、3.3 规格与状态文档。
- `4919beb`：提交 Stage 3.4 `ledger` 首版实现（Reservation/ReservationEntry、Funding/Cancel 模板、Consumed/Released/Cancel、Reserved 汇总）、3.4 规格与状态文档。
- `dde668f`：本地 `stage3-design` HEAD，提交 Stage 3.5 `ledger` 交易状态与 Settlement Apply、`matching` Planner、3.5 规格与状态文档。

## 2. 阶段状态总表

| 阶段 | 历史记录 | 当前源码/文档核对 | 当前状态 |
| --- | --- | --- | --- |
| Stage 0 ～ Stage 2.3.6-C | 各实施/审查/测试报告标记已完成或通过 | 当前运行基线源码与测试文件存在 | **[历史记录] 已完成；历史 PASS 不改写为本轮重新验收** |
| Stage 2 文档整理 | `8f9a23e` 完成 | `docs/STAGE2_*.md` 存在 | **[已验证] 历史文档已入库** |
| Stage 3 六份设计文档 | 历史上曾有设计冻结结论 | 本轮已清理为单一 schema 目标态；`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/retrospective/STAGE3_RETROSPECTIVE_MIGRATION_DESIGN_ARCHIVED_V1.md` 为历史归档 | **[已验证] 文档目标态已统一；设计结论不等于代码完成** |
| Stage 3.1 Domain / Schema / WAL | 历史 HEAD 含版本化协议基础设施与测试 | 去版本化与严格 Codec/WAL 已在本地提交（`fa1a947`），payload DTO 与 `AssetID` 校验已修正；旧在线 Append/旧 Codec 登记为过渡例外；四条基线命令均通过 | **[用户最终验收] Stage 3.1 已闭合（按 §3.4 调整范围）；已本地 Commit、未 Push；完整 Stage 3 FZ 矩阵仍 NOT COVERED** |
| Stage 3.2 Account / Asset / Balance | 规格 `.project-execution/stages/2026-12-19_stage3-2-account-asset-balance/design/STAGE3-2_DESIGN_IMPLEMENTATION_SPEC_V1.md` 已确认并完成首版实现 | 新增 `ledger` 包：Account/Asset/SystemControl、Clone/不变量、`ApplyBatch` 与专项测试；Balance 只保留空投影；`domain`/`engine`/`wal` 未修改 | **[用户最终验收] Stage 3.2 已闭合（2026-12-19 用户最终验收）；已本地 Commit `d4187e4`；未 Push；完整 Stage 3 FZ 矩阵仍 NOT COVERED** |
| Stage 3.3 Journal / Ledger | 规格 `.project-execution/stages/2026-12-19_stage3-3-journal-ledger/design/STAGE3-3_DESIGN_IMPLEMENTATION_SPEC_V1.md` 已确认并完成首版实现 | 新增 `ledger/journal.go` 与扩展 `state.go`/`apply.go`：Journal/Posting/Credit、来源唯一键、模拟入账双向闭合、用户/系统余额投影、独立 Ledger Reference 与专项测试 | **[用户最终验收] Stage 3.3 已闭合（2026-12-19 用户最终验收）；已本地 Commit `8ab1476`；未 Push；完整 Stage 3 FZ 矩阵仍 NOT COVERED** |
| Stage 3.4 Reservation | 规格 `.project-execution/stages/2026-12-19_stage3-4-reservation/design/STAGE3-4_DESIGN_IMPLEMENTATION_SPEC_V1.md` 已确认并完成首版实现 | 新增 `ledger/reservation.go` 与扩展 `state.go`/`apply.go`/`journal.go`：Reservation/ReservationEntry、CREATED 唯一派生、Funding/Cancel 模板、Consumed/Released/Cancel 状态机、来源唯一键、Reserved 汇总与独立 Reference 测试 | **[用户最终验收] Stage 3.4 已闭合（2026-12-19 用户最终验收）；已本地 Commit `4919beb`；未 Push；完整 Stage 3 FZ 矩阵仍 NOT COVERED** |
| Stage 3.5 Funded Order / Settlement | 规格 `.project-execution/stages/2026-12-19_stage3-5-funded-order-settlement/design/STAGE3-5_DESIGN_IMPLEMENTATION_SPEC_V1.md` 已确认并完成首版实现 | 扩展 `ledger`：MarketBinding、Order、Trade/TradeSettlement、OrderBook 投影、完整 Funded Order/Settlement/Cancel Apply；新增 `matching` 包确定性 Limit/Market/Cancel Planner；保留 3.4 两事件 Reservation 兼容分支 | **[用户最终验收] Stage 3.5 已闭合（2026-12-19 用户最终验收）；已本地 Commit `dde668f`；未 Push；完整 Stage 3 FZ 矩阵仍 NOT COVERED** |
| Stage 3.6 Recovery / Integration | 规格已确认；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`、ADR-022、D1～D4 产物已存在 | 未提交工作区含 `wal.OpenStrict`、Codec 幂等标识约束、`ledger` Cursors/IdempotencyIndex/RequestHash/Genesis/CXS3 Snapshot/Apply 接线、3.4 兼容分支移除、matching Planner 幂等元数据及测试；独立事后设计审查实现符合性 FAIL（BLOCKER-01～06、MAJOR-01～08）；management Planner/engine/HTTP/Recovery/FZ-01～FZ-11 未完成 | [REVISION_REQUIRED] D4 方案 2：保留 WIP 作为参考、先整改再决定；整改实施未授权；未验收、未 Commit |

`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` §16 的 FZ-01～FZ-11 验收矩阵仍保持 `NOT COVERED`（该表描述完整 Stage 3 目标）；Stage 3.1 按调整后范围只覆盖规格 §6.3 列出的可验收子项，已在 `wal/*_test.go` 补充专项测试；Stage 3.2 首版实现只覆盖 Account/Asset/SystemControl Apply，不改变完整 FZ 矩阵状态；不得把范围外 FZ 子项写成 PASS。2026-12-19 用户最终验收覆盖 Stage 3.1 调整后范围与 Stage 3.2 首版范围，不代表完整 Stage 3 已验收。

## 3. 设计目标态与代码差异

**[已验证] 当前设计目标态：**

- 六份 Stage 3 文档已统一为单一 schema：无版本字段、无版本分派、无旧数据兼容、无数据迁移、无离线历史导入；
- 权威字段、类型、枚举、presence 与严格 Codec 契约在 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`；
- Stage 3.1 目标仅包括单一 schema DTO、严格 Codec、WAL 原子写入与读回入口；
- `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/retrospective/STAGE3_RETROSPECTIVE_MIGRATION_DESIGN_ARCHIVED_V1.md`、`.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/implementation-reports/STAGE3-1_IMPLEMENTATION_REPORT_VERSIONED_PROTOCOL_ARCHIVED_V1.md`、`.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/retrospective/STAGE3-1_RETROSPECTIVE_SPEC_CLOSURE_ARCHIVED_V1.md` 为历史归档；
- 设计不授予实施、Commit、Push、合并或部署权限。

**[已验证] 当前实施状态与过渡例外：**

- 本地当前 HEAD `dde668f` 已包含去版本化（`3171d68`）、Stage 3.1 严格 Codec/WAL（`fa1a947`）、Stage 3.2/3.3/3.4/3.5 `ledger` 与 `matching` 首版实现；Stage 3.6 规格、D1～D4 补救产物与基础实现位于未提交工作区，当前状态 `REVISION_REQUIRED`（D4 方案 2，未验收）；
- **过渡例外（已登记）：双 Codec / 双 WAL 路径**。`wal/codec.go` 仍保留旧 `encodePayload`/`decodePayload`，`wal/wal.go` 仍保留 `Append(domain.EventBatch)` 与 `scanFile`；`ReadAllRecords` 严格读回不读取在线 `Append` 写出的旧格式记录。按用户 2026-12-19 决策，旧路径作为在线基线过渡例外写入规格 §3.4，不是 Stage 3 目标 schema，不得新增调用方；后续阶段切换在线 `commitBatch` 时一并设计并移除；
- **已修正项 2：Payload DTO 已接入编解码**。`EventEnvelope.Payload` 改为封闭的 `EventPayload` 强类型接口；严格 Decoder 按 `eventType` 返回 19 类 payload DTO，严格 Encoder 从 DTO 序列化并用同一严格解码路径回验，不再透传 `json.RawMessage`；
- **已修正项 3：`AssetID` 规范校验已补齐**。`validAssetID` 统一校验 1–32 字节 ASCII 大写及 `A-Z`、`0-9`、`_`、`-`、`.`，覆盖事件、Posting 与 ManagementResult，并补充正向/拒绝测试；
- 当前在线运行路径仍保留 `domain.EventBatch` 的 `Append` 流程，未切换到 `Candidate Apply → AppendExpected → 发布同一 Candidate`；规格明确 Stage 3.1 不切换在线 `commitBatch`；
- 当前 `domain.StateStore` 不含 Account、Asset、Balance、Journal、Posting、Reservation 等资金状态；当前 Snapshot 不含完整资金状态；资金业务、Snapshot 资金状态、Migration 属于后续阶段。

## 4. 验证证据 **[已验证]**

Stage 3.1 按调整后范围实施后在本轮工作树真实执行以下命令，均 PASS：

```bash
go test ./...
go test -count=1 ./...
go test -race ./...
go test -race -count=1 ./...
go vet ./...
git diff --check
```

以上结果证明当前工作树、当前环境的 Go 测试、竞态检查、vet 与 diff 格式检查通过；第 2、3 项已有对应实现和测试覆盖。在线基线过渡例外按规格 §3.4 不纳入 3.1 单一路径验收，其移除留待后续在线切换阶段。该证据不证明 OS 崩溃、真实断电或硬件写缓存丢失；验收结论见用户最终验收记录。历史基线 PASS 仍只属于当时 Commit。

## 5. 本轮修改范围 **[已验证]**

本轮按用户确认的口径完成文档清理，随后按用户授权完成代码去版本化收敛：

- `AGENTS.md`：长期规则改为单一 schema 目标态，更新当前上下文；
- `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`：账户与账本架构目标态；
- `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`：单一 schema 字段、类型、枚举、严格 Codec 契约；
- `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`：Candidate Apply 与一致性验证目标态；
- `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`：FZ-01～FZ-11 验收矩阵；
- `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/review-reports/STAGE3_DESIGN_REVIEW_ARCHITECTURE_CONSISTENCY_V1.md`：单一 schema 设计一致性复核；
- `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/retrospective/STAGE3_RETROSPECTIVE_MIGRATION_DESIGN_ARCHIVED_V1.md`：历史归档；
- `.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/design/STAGE3-1_DESIGN_IMPLEMENTATION_SPEC_V1.md`：单一 schema Stage 3.1 实施规格；
- `.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/implementation-reports/STAGE3-1_IMPLEMENTATION_REPORT_VERSIONED_PROTOCOL_ARCHIVED_V1.md`：历史报告归档；
- `.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/retrospective/STAGE3-1_RETROSPECTIVE_SPEC_CLOSURE_ARCHIVED_V1.md`：历史闭合记录归档；
- `.project-execution/architecture/ARCHITECTURE_DECISIONS.md`：现行 ADR 索引；
- `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`：本文件。

代码去版本化收敛 **[已验证]**：

- `CHANGELOG.md`：在 `[Unreleased]` 段补充本次去版本化收敛条目；
- `domain/events.go`、`domain/apply.go`、`domain/store.go`、`domain/errors.go`：删除 `SchemaVersionV1`、`EventMeta.SchemaVersion`、`GetSchemaVersion()`、批次/幂等结果的版本字段与全部版本校验；
- `engine/execution.go`、`engine/persistence.go`：删除事件/批次版本赋值与校验，幂等请求哈希去掉 `v1|` 前缀；
- `engine/snapshot.go`：删除 `schemaVersion` payload 字段、`ErrSnapshotUnsupportedSchema`、header 第五字节的 schema 校验，改为保留零值；
- `wal/codec.go`、`wal/wal.go`：删除 WAL payload 的 `schemaVersion`，删除 V2 写入、`ScanRecords`/`ReadAllRecords`、版本分派和纯 V1/V2 检查，去版本化收敛本身不保留 V2 分支；Stage 3.1 严格路径与旧路径并存的问题按 §3.4 登记为过渡例外；
- 删除 `wal/schema_v2.go`、`wal/codec_v2.go`、`wal/schema_v2_test.go`、`wal/codec_v2_test.go`、`wal/codec_v2_compat_test.go`；
- `domain/apply_test.go`、`wal/codec_test.go`、`wal/append_expected_test.go`、`engine/snapshot_test.go`、`engine/snapshot_stage236c_matrix_test.go`、`engine/state_assert_test.go`：删除版本字段赋值和版本专属断言，其他断言保留；
- `go test -count=1 ./...`、`go test -race ./...`、`go vet ./...` 全部通过。

Stage 3.1 严格 Codec 规格内实现（调整后范围；第 2、3 项已修正；过渡例外已登记；已由 `fa1a947` 本地提交）：

- `wal/schema.go`：新增单一 schema DTO、封闭枚举、19 类 payload DTO 与 `EventPayload` 封闭接口，无 `schemaVersion`、`payloadVersion` 或 `origin`；
- `wal/codec.go`：新增 Token 级严格对象/字段/整数解析，字段白名单、重复 key 与未知字段拒绝、Result Union 与 19 类 payload 校验；严格 Decoder 返回 19 类 payload DTO，严格 Encoder 从 DTO 序列化并回验；补齐 `validAssetID` 并对事件、Posting、ManagementResult 生效；旧 `encodePayload`/`decodePayload` 按规格 §3.4 保留为在线基线过渡例外；
- `wal/wal.go`：新增 `Record`、`AppendExpected`、`ReadAllRecords`；`AppendExpected` 在锁内校验 expected/batch 序号、严格编码、写帧 fsync，写失败标记不可用；旧 `Append(domain.EventBatch)` 与 `scanFile` 路径按规格 §3.4 保留为在线基线过渡例外；
- `wal/schema_test.go`、`wal/codec_test.go`、`wal/append_expected_test.go`：新增/扩展严格 Codec、字段矩阵、Result Union、19 类事件、payload DTO 往返、`AssetID` 正反例、AppendExpected 并发与故障注入测试；
- 本阶段未修改 `engine/execution.go`、`domain/`、`main.go`、`server.go`、`README.md` 或 `CHANGELOG.md`；未切换在线 `commitBatch`；已由 `fa1a947` 本地提交，未 Push。

去版本化收敛 `3171d68`、Stage 3.1 严格 Codec/WAL `fa1a947`、Stage 3.2 `ledger` 首版实现 `d4187e4`、Stage 3.3 `ledger` 首版实现 `8ab1476`、Stage 3.4 `ledger` 首版实现 `4919beb` 与 Stage 3.5 首版实现 `dde668f` 已在本地提交；当前工作区未提交改动包含 Stage 3.6 规格/补救治理文档（`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md`）、基础实现（`wal/open_strict.go`、`ledger/cursor.go`、`ledger/idempotency.go`、`ledger/snapshot.go`、`ledger/batch_validation.go` 及对应测试与 Codec/State/Genesis/Planner 调整）；全程未 Push、合并或部署。

## 6. 当前阻塞与待决事项

| 项目 | 状态 |
| --- | --- |
| 现行设计目标态 | 文档已统一；Stage 3.1 按 §3.4 调整范围规格内实施完成 |
| HEAD 历史协议基础设施 | 已由 `3171d68` 去版本化、`fa1a947` 提交 Stage 3.1；不再含历史版本分派与 V2 专属文件 |
| Stage 3.1 实施状态 | 已闭合（按 §3.4 调整范围，2026-12-19 用户最终验收）；第 2、3 项已修正；旧在线 Append/旧 Codec 已登记为过渡例外；已本地 Commit `fa1a947`；未 Push |
| Stage 3.2 实施状态 | 已闭合（2026-12-19 用户最终验收）；首版实现完成（`ledger` 包：Account/Asset/SystemControl/ApplyBatch）；Balance 仍为空投影；`domain`/`engine`/`wal` 未修改；已本地 Commit `d4187e4`；未 Push |
| Stage 3.3 实施状态 | 已闭合（2026-12-19 用户最终验收）；首版实现完成（`ledger` 包：Journal/Posting/Credit、Journal 来源唯一键、模拟入账 Batch、用户/系统余额投影）；`domain`/`engine`/`wal` 未修改；已本地 Commit `8ab1476`；未 Push |
| Stage 3.4 实施状态 | 已闭合（2026-12-19 用户最终验收）；首版实现完成（`ledger` 包：Reservation/ReservationEntry、CREATED 唯一派生、Funding/Cancel 模板、Consumed/Released/Cancel 状态机、Reserved 汇总）；`domain`/`engine`/`wal` 未修改；已本地 Commit `4919beb`；未 Push |
| Stage 3.5 实施状态 | 已闭合（2026-12-19 用户最终验收）；首版实现完成（`ledger` 包：MarketBinding/Order/Trade/OrderBook/Settlement Apply；`matching` 包确定性 Planner）；`domain`/`engine`/`wal` 未修改；已本地 Commit `dde668f`；未 Push |
| Stage 3.6 实施状态 | `REVISION_REQUIRED`（D4 方案 2，未验收、未 Commit）：工作区已实现 WAL `OpenStrict`、Codec 幂等标识约束、`ledger` Cursors/IdempotencyIndex/RequestHash/Genesis/CXS3 Snapshot/Apply 游标与幂等接线、3.4 兼容分支移除、matching Planner 幂等元数据；独立审查符合性 FAIL（BLOCKER-01～06、MAJOR-01～08），管理命令 Planner、engine/HTTP 切换、Recovery 与 FZ-01～FZ-11 未完成；整改代码实施范围尚未获用户授权 |
| 在线基线过渡例外 | 已按规格 §3.4 登记；旧 Append/旧 Codec 保留，禁止新增调用方；后续阶段与在线切换一起移除 |
| 在线 `commitBatch` 切换 | 未做；规格明确排除，留待后续阶段 |
| 资金业务 / Snapshot / Migration | `ledger` CXS3 Snapshot 严格编解码与原子文件读写已实现（未接入 Engine）；Engine/HTTP 资金业务与 Recovery 未做；Migration 不做（ADR-022） |
| 外部独立审查者 | 2026-12-22 起取消限制，可按需启用多 agent 独立审查；同一 agent 自审仍标注非独立；用户保留最终验收权 |
| 自动化测试 | 当前工作区经独立 Reviewer 实测：`go test -count=1 ./...`、`go vet ./...`、`go test -race -count=1 ./...`、`go test -race -count=1 ./ledger/ ./matching/ ./wal/` 与 `git diff --check` 全部 PASS；实际覆盖率 `ledger` 50.3%、`matching` 79.0%、`wal` 73.8%；现有单测未覆盖 FZ-01～FZ-11 目标矩阵（全部 NOT COVERED），无 SIGKILL/故障注入/固定种子模型/真实断电测试（真实断电 UNKNOWN）；不得以单测 PASS 替代 Stage 3.6 验收 |
| `AppendExpected` 是否接入 Engine | 现行规格规定 Stage 3.1 不切换在线 `commitBatch`；后续阶段另行授权 |
| `README.md` | 仍为早期项目描述，与当前架构不一致；修正需单独授权 |
| 状态文档同步 | 已同步 Stage 3.1～3.5 验收事实；2026-12-22 同步补救治理产物与阶段状态：D1/D2/D3/D4 已记录、独立事后设计审查结论、D4 方案 2 与授权边界、`REVISION_REQUIRED`；已按授权修正 D2 文档引用/编号并补录 MAJOR-01 锁目标风险（R-13）；范围外文件（`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 删除、其他 `docs/*`）保留现状待逐项核对授权 |
| Commit / Push / 合并 / 部署 | 去版本化、Stage 3.1、Stage 3.2、Stage 3.3、Stage 3.4、Stage 3.5 已本地 Commit（`3171d68`、`fa1a947`、`d4187e4`、`8ab1476`、`4919beb`、`dde668f`）；Stage 3.6 未 Commit；Push、合并、部署未授权、未执行 |

## 7. Stash 记录（用户决定：保留，不处理）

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

**[用户决定]** 保留，不处理，先记录进状态文档。未经明确授权不得 Apply、Pop、Drop、改写或基于该 stash 创建分支。

## 8. 治理文件建立与更新记录

- **[2026-12-17 用户授权]** 建立 `AGENTS.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`。
- **[2026-12-18 用户授权]** 更新治理文件，启用 maintainer 自审（非独立）机制；用户保留最终验收权。
- **[2026-12-18 用户确认]** 按单一 schema 口径清理设计、规格、报告与治理文档；本轮只改文档，不改代码，不 Commit/Push。
- **[2026-12-18 用户授权]** 取消 Codex / CodeBuddy 角色分工：由同一 agent（Codex）承担设计与实施，保留 maintainer 自审（非独立）机制与用户最终验收权。
- **[2026-12-18 用户授权]** 修改生产代码、测试代码、正式设计文档改为默认允许，不再逐次申请授权；Commit、Push、合并、部署仍需明确授权。（**2026-12-22 修订**：该默认授权仅限当次阶段范围，不构成后续长期授权；阶段实施须取得明确授权，见 `AGENTS.md` §7）
- **[2026-12-18 用户决策]** 选择方案二：把单一 schema 切换并入 Stage 3.1，允许同时改 `domain`、`engine`、Snapshot 与在线 `commitBatch`。
- **[2026-12-19 状态修正]** 撤回“Stage 3.1 规格内实施完成”错误结论；当时 Stage 3.1 尚未闭合，记录三项缺口与边界：基线测试通过、在线 `commitBatch` 未切换、资金业务/Snapshot/Migration 未做、未 Commit/Push；状态文档已按此同步（该时点结论，后由同日用户决策方案 2 调整）。
- **[2026-12-19 修正记录]** 第 2 项 payload DTO 接入严格编解码、第 3 项 `AssetID` 规范校验已实现并通过全量测试/race/vet/diff check；按用户决定第 1 项双 Codec/WAL 路径遗留后续阶段；当时 Stage 3.1 仍未闭合；未 Commit/Push（该时点结论，后由同日用户决策方案 2 调整）。
- **[2026-12-19 用户决策]** 选择方案 2：将旧在线 Append/旧 Codec 正式登记为 Stage 3.1 过渡例外并写入规格 §3.4；Stage 3.1 按调整后范围规格内实施完成，过渡例外移除留待后续在线切换阶段。
- **[2026-12-19 用户最终验收]** Stage 3.1 按 §3.4 调整范围经用户最终验收通过并闭合；该验收仅覆盖 Stage 3.1 调整后范围，不覆盖完整 Stage 3 后续范围；该时点未 Commit/Push。
- **[2026-12-19 Commit]** Stage 3.1 已在本地提交 `fa1a947`（未 Push）。
- **[2026-12-19 Stage 3.2 实施记录]** 用户确认 3.2 规格并开始实现：新增 `ledger` 包（Account/Asset/SystemControl/Clone/不变量/`ApplyBatch`）及专项测试；全量测试/race/vet/diff check 通过，`ledger` 覆盖率 91.6%；该时点待用户最终验收、未 Commit/Push（后于同日提交 `d4187e4` 并由用户最终验收闭合）。
- **[2026-12-19 Commit]** Stage 3.2 已在本地提交 `d4187e4`（未 Push）。
- **[2026-12-19 Stage 3.3 规格草案]** 用户指示继续后撰写 `.project-execution/stages/2026-12-19_stage3-3-journal-ledger/design/STAGE3-3_DESIGN_IMPLEMENTATION_SPEC_V1.md`；该时点待用户确认、尚无实现或 Commit（后经用户确认两条规则并完成首版实现，见同日实施记录）。
- **[2026-12-19 用户最终验收]** Stage 3.2 首版实现经用户最终验收通过并闭合；该验收仅覆盖 Stage 3.2 范围，不覆盖 Stage 3.3+；未 Push。
- **[2026-12-19 Stage 3.3 实施记录]** 用户确认两条规则（模拟入账要求 `FundsModeEnabled=true`；`SimulatedCreditApplied.RequestID == Batch.RequestID`）后实现：新增 `ledger/journal.go`，扩展 `state.go`/`apply.go` 支持 Journal/Posting/Credit、来源唯一键、模拟入账双事件闭合、用户/系统余额投影与独立 Ledger Reference 测试；全量测试/race/vet/diff check 通过，`ledger` 覆盖率 83.7%；该时点待用户最终验收、未 Commit/Push（后经用户最终验收闭合并本地提交）。
- **[2026-12-19 用户最终验收]** Stage 3.3 首版实现经用户最终验收通过并闭合；该验收仅覆盖 Stage 3.3 范围（模拟入账、Journal/Posting/Credit、用户/系统余额投影），不覆盖 Reservation/Entry、其他来源 Journal、订单/结算/Snapshot；未 Push。
- **[2026-12-19 Commit]** Stage 3.3 已在本地提交 `8ab1476`（未 Push）。
- **[2026-12-19 Stage 3.4 规格草案]** 用户指示开始 3.4 设计后撰写 `.project-execution/stages/2026-12-19_stage3-4-reservation/design/STAGE3-4_DESIGN_IMPLEMENTATION_SPEC_V1.md`；该时点待用户确认、尚无实现或 Commit（后经用户确认开始实现，见同日实施记录）。
- **[2026-12-19 Stage 3.4 实施记录]** 新增 `ledger/reservation.go`，扩展 `state.go`/`apply.go`/`journal.go` 实现 Reservation/ReservationEntry、CREATED 唯一派生、Funding/Cancel 模板、Consumed/Released/Cancel 状态机、来源唯一键、`Balance.Reserved` 汇总与独立 Reference 测试；全量测试/race/vet/diff check 通过，`ledger` 覆盖率 79.9%；该时点待用户最终验收、未 Commit/Push（后经用户最终验收闭合并本地提交）。
- **[2026-12-19 用户最终验收]** Stage 3.4 首版实现经用户最终验收通过并闭合；该验收仅覆盖 Stage 3.4 范围（Reservation/Entry、Funding/Cancel 模板、Consumed/Released/Cancel、Reserved 汇总），不覆盖订单/成交/SettlementGroup/Snapshot；未 Push。
- **[2026-12-19 Commit]** Stage 3.4 已在本地提交 `4919beb`（未 Push）。
- **[2026-12-19 Stage 3.5 规格草案]** 用户指示开始 3.5 设计后撰写 `.project-execution/stages/2026-12-19_stage3-5-funded-order-settlement/design/STAGE3-5_DESIGN_IMPLEMENTATION_SPEC_V1.md`；该时点待用户确认、尚无实现或 Commit（后经用户确认开始实现，见同日实施记录）。
- **[2026-12-19 Stage 3.5 实施记录]** 新增 `ledger/market.go`、`order.go`、`orderbook.go`、`settlement.go` 与 `matching/planner.go`，扩展 `state.go`/`apply.go`/`reservation.go`/`journal.go` 实现 Funded Order、Trade、OrderBook 与 Settlement Group Apply 及确定性 Planner/MatchPlan；保留 3.4 两事件 Reservation 兼容分支；全量测试/race/vet/diff check 通过，`ledger` 覆盖率 54.5%、`matching` 覆盖率 79.9%；该时点待用户最终验收、未 Commit/Push（后经用户最终验收闭合并本地提交）。
- **[2026-12-19 用户最终验收]** Stage 3.5 首版实现经用户最终验收通过并闭合；该验收仅覆盖 Stage 3.5 范围（Funded Order/Trade/OrderBook/Settlement/Cancel Apply 与 matching Planner），不覆盖 Engine 切换、IdempotencyIndex、Snapshot/Recovery；未 Push。
- **[2026-12-19 Commit]** Stage 3.5 已在本地提交 `dde668f`（未 Push）。
- **[2026-12-19 Stage 3.6 规格草案]** 用户指示开始 3.6 设计后撰写 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`；待用户确认，尚无实现或 Commit。
- **[2026-12-22 文档维护]** 修正 `AGENTS.md` 仓库根目录为 `/data/workspace/crypt-exchange`；修订授权规则：阶段实施须取得明确授权，历史默认授权仅限当次阶段范围。
- **[2026-12-22 Stage 3.6 规格修订]** 按评审意见与一致性审查修订 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`：明确幂等 Lookup 串行化、Cursor/ID 推进、RequestHash 规范编码与向量、非破坏性严格 WAL 打开、Snapshot `CXS3` 格式与边界、Genesis Market 配置权威性、Candidate 不可变性、Snapshot/Close 生命周期锁、移除 3.4 兼容分支、旧数据 ADR-022；同步 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`（新增 ADR-022）；未实施代码、未 Commit。
- **[2026-12-22 Stage 3.6 基础实施进展]** 工作区新增并完成测试：`wal.OpenStrict` 严格非破坏打开与错误分类；严格 Codec 字段约束；`ledger.Cursors`/`IdempotencyKey`/`RequestHash`/`MarketsConfigHash`/`NewGenesisState`；Genesis/Control.ConfigHash 不变量与 FundsMode configHash 校验；`ledger.CXS3` Snapshot 严格编解码与原子保存加载（`ledger/snapshot.go`、`ledger/snapshot_test.go`）。`go test ./...`、`go vet ./...`、`go test -race ./ledger/ ./wal/`、`git diff --check` 通过；尚未接入 ApplyBatch 游标/幂等、matching/engine/HTTP 与 Recovery；未 Commit、未 Push、未验收。
- **[2026-12-22 治理调整]** 用户指示取消项目中「无独立审查者 / 单一 agent」限制性描述：`AGENTS.md` §6 与授权规则改为支持多 agent 角色分工与独立审查（独立审查须由未参与设计/实施的不同 agent 承担，同一 agent 自审仍标注非独立）；同步修订 `.project-execution/architecture/ARCHITECTURE_DECISIONS.md` ADR-020。
- **[2026-12-22 冻结复审修订]** 按独立冻结复审 7 项阻断项修订文档：补齐 HTTP/Engine `accountId`/`clientOrderId` 契约、唯一强制 `wal.OpenStrict` 同锁同句柄状态机与非破坏尾帧策略、ConfigHash 精确编码/测试向量与 Genesis `Control.ConfigHash`、Snapshot 完整 payload DTO 与游标/记录 S 校验、`lifecycleMu`+`closing` 状态机、Cursor 表 OrderRejected/SourceID/PlacementSeq 规则、旧目录只读预检与错误分类；同步修订 Event Schema/Test Plan/ADR；仍未实施代码、未 Commit。
- **[2026-12-22 流程偏离补救（Retrospective Governance）]** 用户指出 Stage 3.6 实施跳过了事前设计、独立设计审查与分阶段实施授权流程。Maintainer 按 `retrospective-governance.md` 暂停新增修改、保留工作区现状，建立 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md`（D1），实际调用 Design agent 产出 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`（D2，`RETROSPECTIVE DESIGN`），再调用独立 Reviewer agent 产出 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md`（D3，`RETROSPECTIVE DESIGN REVIEW`）。独立审查结论：D2 事后设计 `CONDITIONAL PASS`；既有实现符合性 `FAIL`（BLOCKER-01～06、MAJOR-01～08）。审查独立执行 `go test -count=1 ./...`、`go vet ./...`、`go test -race -count=1 ./...`、`git diff --check` 通过，覆盖率 `ledger` 50.3%/`matching` 79.0%/`wal` 73.8%；FZ-01～FZ-11 全部 NOT COVERED。未修改生产/测试代码，未 Commit/Push。
- **[2026-12-22 用户 D4 决定]** 用户明确决定：（1）现有实现处理方式为方案 2「有条件保留 + 先整改再决定」：保留现有低层代码作为参考，不视为已授权完成版本；先完成范围与安全/正确性整改，再由用户决定是否继续 Engine/HTTP/Recovery 实施；MAJOR-01 双轨锁目标风险需优先处理或禁止新路径与旧引擎并行。（2）授权修正 D2 文档交叉引用/编号并补录 MAJOR-01 风险（已完成，仅修改 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`）。（3）范围外文件（`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 删除、其他 `docs/*` 等）保留现状，先逐项核对授权，未经再次授权不修改。阶段状态记为 `REVISION_REQUIRED`；整改代码实施范围尚未获授权，待整改任务规格与明确授权。

## 9. 当前结论

**[已验证]** 文档目标态已统一；`3171d68` 已提交去版本化收敛，`fa1a947` 已提交 Stage 3.1 严格 Codec/WAL。Stage 3.1 按调整后范围规格内实施完成：严格 Codec 与 `WAL.NextSequence`/`AppendExpected`/`ReadAllRecords` 已有；第 2 项 payload DTO 已接入严格编解码，第 3 项 `AssetID` 规范校验已补齐并通过正向/拒绝测试；第 1 项旧在线 Append/旧 Codec 已按规格 §3.4 正式登记为过渡例外，不在 3.1 单一路径验收范围内，留待后续在线切换阶段移除。四条基线命令与 `git diff --check` 通过。Stage 3.1 已本地 Commit、未 Push；在线 `commitBatch` 未切换，资金业务/Snapshot/Migration 未做。

**[已验证] Stage 3.2 首版实现**：新增独立 `ledger` 包，实现 Account/Asset/SystemControl 状态、Clone/不变量与 `ApplyBatch`，覆盖 AccountCreated/AccountStatusChanged/AssetCreated/AssetStatusChanged/FundsModePrepared/FundsTradingActivated；Balance 仍为空投影，未引入 Journal/Posting/Reservation/订单/Settlement/Snapshot 资金状态。全量测试、race、vet、`git diff --check` 通过，`ledger` 覆盖率 91.6%；已本地提交 `d4187e4`，未 Push；2026-12-19 用户最终验收通过并闭合。

**[已验证] Stage 3.3 首版实现**：扩展 `ledger` 包，新增 Journal/Posting/Credit、Journal 来源唯一键、模拟入账双事件闭合与用户/系统余额投影；模拟入账要求 `FundsModeEnabled=true` 且 `SimulatedCreditApplied.RequestID == Batch.RequestID`；含独立 Ledger Reference 与拒绝用例。全量测试、race、vet、`git diff --check` 通过，`ledger` 覆盖率 83.7%；未引入 Reservation/Entry、其他来源 Journal、订单/结算/Snapshot；2026-12-19 用户最终验收通过并闭合，已本地提交 `8ab1476`，未 Push。

**[已验证] Stage 3.4 首版实现**：扩展 `ledger` 包，新增 Reservation/ReservationEntry、CREATED 唯一派生、Funding/Cancel 模板、Consumed/Released/Cancel 状态机、Journal 关联与来源唯一键、`Balance.Reserved` 汇总与独立 Reservation Reference 测试；3.4 使用现有命令的最小 Reservation 事件载体，不实现订单/成交/SettlementGroup。全量测试、race、vet、`git diff --check` 通过，`ledger` 覆盖率 79.9%；2026-12-19 用户最终验收通过并闭合，已本地提交 `4919beb`，未 Push。

**[已验证] Stage 3.5 首版实现**：扩展 `ledger` 包，新增 MarketBinding、Order、Trade/TradeSettlement、OrderBook 投影与完整 Funded Order/Settlement/Cancel Apply；新增 `matching` 包实现 Limit/Market/Cancel 确定性 Planner/MatchPlan；保留 3.4 两事件 Reservation 兼容分支。全量测试、race、vet、`git diff --check` 通过，`ledger` 覆盖率 54.5%、`matching` 覆盖率 79.9%；2026-12-19 用户最终验收通过并闭合，已本地提交 `dde668f`，未 Push。

**[REVISION_REQUIRED] Stage 3.6 流程偏离补救与既有实现**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` 已确认（含 ADR-022）；工作区已实现 `wal.OpenStrict`、Codec 幂等标识约束、`ledger` Cursors/IdempotencyIndex/RequestHash/Genesis/CXS3 Snapshot/Apply 游标与幂等接线、3.4 兼容分支移除与 matching Planner 幂等元数据，但**缺少事前设计与独立审查，当前按 `retrospective-governance.md` 补救**。D1/D2（`RETROSPECTIVE DESIGN`）/D3（`RETROSPECTIVE DESIGN REVIEW`）已完成；独立审查结论：D2 `CONDITIONAL PASS`，既有实现符合性 `FAIL`（BLOCKER-01～06、MAJOR-01～08）；管理命令 Planner、engine/HTTP 切换、Recovery 与 FZ-01～FZ-11 未完成。2026-12-22 用户 D4 决定方案 2「有条件保留 + 先整改再决定」，授权修正 D2 文档引用/编号并补录 MAJOR-01（已完成），范围外文件保留现状待逐项核对授权；整改代码实施范围尚未授权，当前未验收、未 Commit。

**[用户最终验收]** 2026-12-19 用户确认 Stage 3.1 按 §3.4 调整范围最终验收通过并闭合；同日用户确认 Stage 3.2 首版实现、Stage 3.3 首版实现、Stage 3.4 首版实现与 Stage 3.5 首版实现最终验收通过并闭合。五次验收均不覆盖完整 Stage 3 最终目标（FZ 全量矩阵仍 NOT COVERED、在线 `commitBatch` 未切换、Stage 3.6 Recovery/Integration/Snapshot/IdempotencyIndex/Migration 未做）。

**[MAINTAINER REVIEW (NOT INDEPENDENT)]** 此前“规格内实施完成”的错误结论已撤回；当前结论按用户 2026-12-19 方案 2 的范围调整及最终验收成立，Stage 3.1 已闭合（调整后范围）、Stage 3.2 已闭合（首版范围）、Stage 3.3 已闭合（首版范围）、Stage 3.4 已闭合（首版范围）、Stage 3.5 已闭合（首版范围）；2026-12-22 Stage 3.6 流程偏离后按 `retrospective-governance.md` 补救：D2 事后设计 `CONDITIONAL PASS`、独立审查对既有实现 `FAIL`（BLOCKER-01～06、MAJOR-01～08），用户 D4 选择方案 2（`REVISION_REQUIRED`，有条件保留 + 先整改再决定），整改代码实施尚未授权。Push、合并、部署均未授权。
