# IMPLEMENTATION_STATUS.md — 阶段实际完成状态

> 文档类型：状态记录。
> 最后核对：2026-12-18（单一 schema 文档清理后），当前分支 `stage3-design`。
> 核心口径：**设计目标态 ≠ 生产代码完成 ≠ 验收通过**。设计、实施、验收结论必须分开。
> 证据标签：`[已验证]` 本轮 Git / 源码 / 真实命令执行；`[历史记录]` 交接材料、`docs/` 报告与历史 Commit；`[MAINTAINER REVIEW (NOT INDEPENDENT)]` maintainer 自审/差异复核，非独立验收；`[用户最终验收]` 用户保留最终验收权；`[范围外]` 当前阶段未覆盖。

## 1. Git 基线 **[已验证]**

| 项目 | 当前事实 |
| --- | --- |
| 当前分支 | `stage3-design`，跟踪 `origin/stage3-design` |
| HEAD | `8f79e36dbc17ac366bac63ca838922993e2ca8a4`（`feat: implement Stage 3.1 V2 protocol infrastructure`） |
| `origin/stage3-design` | `8f9a23e1491206e3a66dcdf75a3ff3bf39d3032f`；本地 HEAD 领先 1 个提交 |
| `origin/dev` / 本地 `dev` | `508ab4eac3b0c723109b27c3b2a45711501ed142` |
| `dev...stage3-design` | `0 7`，即设计分支比 `dev` 多 7 个提交 |
| 远端 | `git@github.com:yiiewang/crypt-exchange.git` |
| Go module / 工具链 | `github.com/cloakscn/crypto-exchange`；`go.mod` 声明 `go 1.23.3`，历史记录中的本机工具链为 `go1.24.13 linux/amd64` |
| 本轮工作区 | 修改文档：`AGENTS.md` 与 `docs/` 下 Stage 3 设计/规格/报告/治理文档；随后按用户授权完成代码去版本化收敛：修改生产代码、测试代码并删除 V2 专属文件；未改变 HEAD |
| Commit / Push | 未授权、未执行 |

历史 Commit 定位：

- `508ab4e`：Stage 2 代码基线 / `dev`。
- `21a5c1c`：历史设计冻结提交。
- `8f9a23e`：Stage 2 文档整理，`origin/stage3-design` 当前位置。
- `8f79e36`：本地 `stage3-design` HEAD，包含历史版本化协议基础设施；与现行单一 schema 目标态不一致。

## 2. 阶段状态总表

| 阶段 | 历史记录 | 当前源码/文档核对 | 当前状态 |
| --- | --- | --- | --- |
| Stage 0 ～ Stage 2.3.6-C | 各实施/审查/测试报告标记已完成或通过 | 当前运行基线源码与测试文件存在 | **[历史记录] 已完成；历史 PASS 不改写为本轮重新验收** |
| Stage 2 文档整理 | `8f9a23e` 完成 | `docs/STAGE2_*.md` 存在 | **[已验证] 历史文档已入库** |
| Stage 3 六份设计文档 | 历史上曾有设计冻结结论 | 本轮已清理为单一 schema 目标态；`STAGE3_MIGRATION_DESIGN.md` 为历史归档 | **[已验证] 文档目标态已统一；设计结论不等于代码完成** |
| Stage 3.1 Domain / Schema / WAL | 历史 HEAD 含版本化协议基础设施与测试 | 本轮未改代码；HEAD 与现行设计存在差异 | **[已验证] 现行设计待实施；历史证据不代表现行目标态验收** |
| Stage 3.2 Account / Asset / Balance | 待规划 | 当前 StateStore 无资金状态 | [范围外] 未实施 |
| Stage 3.3 Journal / Ledger | 待规划 | 无 Journal / Posting / 账务不变量 | [范围外] 未实施 |
| Stage 3.4 Reservation | 待规划 | 无 Reservation / ReservationEntry | [范围外] 未实施 |
| Stage 3.5 Funded Order / Settlement | 待规划 | 无完整资金结算语义 | [范围外] 未实施 |
| Stage 3.6 Recovery / Integration | 待规划 | 无资金状态 Snapshot 与独立参考验证；无迁移目标 | [范围外] 未实施 |

`docs/STAGE3_TEST_PLAN.md` §16 的 FZ-01～FZ-11 验收矩阵均保持 `NOT COVERED`；该表定义实施后验收，不表示 Stage 3 测试已执行。

## 3. 设计目标态与代码差异

**[已验证] 当前设计目标态：**

- 六份 Stage 3 文档已统一为单一 schema：无版本字段、无版本分派、无旧数据兼容、无数据迁移、无离线历史导入；
- 权威字段、类型、枚举、presence 与严格 Codec 契约在 `docs/STAGE3_EVENT_SCHEMA.md`；
- Stage 3.1 目标仅包括单一 schema DTO、严格 Codec、WAL 原子写入与读回入口；
- `STAGE3_MIGRATION_DESIGN.md`、`STAGE3_1_IMPLEMENTATION_REPORT.md`、`STAGE3_1_SPEC_CLOSURE_REPORT.md` 为历史归档；
- 设计不授予实施、Commit、Push、合并或部署权限。

**[已验证] HEAD 历史实现与现行设计差异：**

- HEAD 中的历史协议基础设施仍包含版本字段和版本分派；本轮工作区已按用户授权删除这些字段、分派和 V2 专属文件，但尚未 Commit，故 HEAD 本身未改变；
- 当前在线运行路径仍为 Append 流程，未切换到现行目标态的 `Candidate Apply → AppendExpected → 发布同一 Candidate`；
- 当前 `domain.StateStore` 不含 Account、Asset、Balance、Journal、Posting、Reservation 等资金状态；
- 当前 Snapshot 不含完整资金状态；
- 本轮代码收敛只去掉版本概念并统一 WAL/DTO/测试口径，不实现 Stage 3 资金业务。

## 4. 历史基线证据 **[历史记录]**

历史记录曾显示以下命令在当前运行基线上 PASS：

```bash
go test ./...
go test -count=1 ./...
go test -race ./...
go vet ./...
```

该证据只证明当时、该 Commit、该环境、这组命令下的运行基线可用；不证明 OS 崩溃、真实断电或硬件写缓存丢失，也不构成 Stage 3 目标态实施后的验收结论。本轮仅改文档，未重新执行代码测试。

## 5. 本轮修改范围 **[已验证]**

本轮按用户确认的口径完成文档清理，随后按用户授权完成代码去版本化收敛：

- `AGENTS.md`：长期规则改为单一 schema 目标态，更新当前上下文；
- `docs/STAGE3_ARCHITECTURE.md`：账户与账本架构目标态；
- `docs/STAGE3_EVENT_SCHEMA.md`：单一 schema 字段、类型、枚举、严格 Codec 契约；
- `docs/STAGE3_APPLY_DESIGN.md`：Candidate Apply 与一致性验证目标态；
- `docs/STAGE3_TEST_PLAN.md`：FZ-01～FZ-11 验收矩阵；
- `docs/STAGE3_FINAL_ARCHITECTURE_REVIEW.md`：单一 schema 设计一致性复核；
- `docs/STAGE3_MIGRATION_DESIGN.md`：历史归档；
- `docs/STAGE3_1_IMPLEMENTATION_SPEC.md`：单一 schema Stage 3.1 实施规格；
- `docs/STAGE3_1_IMPLEMENTATION_REPORT.md`：历史报告归档；
- `docs/STAGE3_1_SPEC_CLOSURE_REPORT.md`：历史闭合记录归档；
- `docs/ARCHITECTURE_DECISIONS.md`：现行 ADR 索引；
- `docs/IMPLEMENTATION_STATUS.md`：本文件。

代码去版本化收敛 **[已验证]**：

- `CHANGELOG.md`：在 `[Unreleased]` 段补充本次去版本化收敛条目；
- `domain/events.go`、`domain/apply.go`、`domain/store.go`、`domain/errors.go`：删除 `SchemaVersionV1`、`EventMeta.SchemaVersion`、`GetSchemaVersion()`、批次/幂等结果的版本字段与全部版本校验；
- `engine/execution.go`、`engine/persistence.go`：删除事件/批次版本赋值与校验，幂等请求哈希去掉 `v1|` 前缀；
- `engine/snapshot.go`：删除 `schemaVersion` payload 字段、`ErrSnapshotUnsupportedSchema`、header 第五字节的 schema 校验，改为保留零值；
- `wal/codec.go`、`wal/wal.go`：删除 WAL payload 的 `schemaVersion`，删除 V2 写入、`ScanRecords`/`ReadAllRecords`、版本分派和纯 V1/V2 检查，统一为单一 EventBatch 读写路径；
- 删除 `wal/schema_v2.go`、`wal/codec_v2.go`、`wal/schema_v2_test.go`、`wal/codec_v2_test.go`、`wal/codec_v2_compat_test.go`；
- `domain/apply_test.go`、`wal/codec_test.go`、`wal/append_expected_test.go`、`engine/snapshot_test.go`、`engine/snapshot_stage236c_matrix_test.go`、`engine/state_assert_test.go`：删除版本字段赋值和版本专属断言，其他断言保留；
- `go test -count=1 ./...`、`go test -race ./...`、`go vet ./...` 全部通过。

未修改 `README.md` 或 `CHANGELOG.md`；未改变 HEAD；未执行 Commit、Push、合并或部署。

## 6. 当前阻塞与待决事项

| 项目 | 状态 |
| --- | --- |
| 现行设计目标态 | 文档已统一；实现未授权 |
| HEAD 历史协议基础设施 | HEAD 未变仍含历史版本化代码；工作区已按授权完成代码层去版本化收敛，未 Commit |
| Stage 3.1 实施状态 | 去版本化代码收敛已完成并通过严格测试；Stage 3.1 完整实施/验收仍需另行授权 |
| 外部独立审查者 | 无；采用 maintainer 自审（非独立），用户保留最终验收权 |
| 自动化测试 | 本轮仅改文档，未执行；实施后必须重新真实执行四条基线命令与专项测试 |
| `AppendExpected` 是否接入 Engine | 现行规格规定 Stage 3.1 不切换在线 `commitBatch`；后续阶段另行授权 |
| `README.md` | 仍为早期项目描述，与当前架构不一致；修正需单独授权 |
| Commit / Push / 合并 / 部署 | 均未授权、均未执行 |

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

- **[2026-12-17 用户授权]** 建立 `AGENTS.md`、`docs/IMPLEMENTATION_STATUS.md`、`docs/ARCHITECTURE_DECISIONS.md`。
- **[2026-12-18 用户授权]** 更新治理文件，启用 maintainer 自审（非独立）机制；用户保留最终验收权。
- **[2026-12-18 用户确认]** 按单一 schema 口径清理设计、规格、报告与治理文档；本轮只改文档，不改代码，不 Commit/Push。
- **[2026-12-18 用户授权]** 取消 Codex / CodeBuddy 角色分工：由同一 agent（Codex）承担设计与实施，保留 maintainer 自审（非独立）机制与用户最终验收权。
- **[2026-12-18 用户授权]** 修改生产代码、测试代码、正式设计文档改为默认允许，不再逐次申请授权；Commit、Push、合并、部署仍需明确授权。
- **[2026-12-18 用户决策]** 选择方案二：把单一 schema 切换并入 Stage 3.1，允许同时改 `domain`、`engine`、Snapshot 与在线 `commitBatch`。

## 9. 当前结论

**[已验证]** 本轮先完成文档层清理：Stage 3 目标态已统一为单一 schema；历史版本化协议、迁移、Legacy、离线导入与相关报告均已转为历史归档或删除现行效力。随后按用户授权完成代码层去版本化收敛：删除版本字段、版本校验、V2 基础设施和版本分派，WAL 统一为单一路径；严格测试通过。HEAD 未改变，未 Commit/Push。

**[MAINTAINER REVIEW (NOT INDEPENDENT)]** 现行设计目标态与 HEAD 代码仍存在差异；历史协议基础设施不能作为现行目标态已实现或已验收的证据。最终验收权归用户，Commit/Push/合并/部署均未授权。
