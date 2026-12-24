# STAGE3-6_DESIGN_RETROSPECTIVE_V1.md

> **⚠️ RETROSPECTIVE DESIGN（事后设计 / 反向补写）⚠️**
>
> - **文档性质**：本文件是 **RETROSPECTIVE DESIGN**，不是事前设计文档，也不是设计冻结记录。本文基于既有工作区实现、测试、Git Diff 与权威规格，**反向整理/补写** Stage 3.6 当前已存在实现的设计意图、范围、约束与偏差。
> - **任务标识**：Task ID `PE-S36-RD-001`，Task Revision `1`（仅对该版本有效；输入或范围变化时须重新请求 Maintainer 更新任务）。
> - **补写日期**：2026-12-22。
> - **非事前设计声明**：本文件**不冒充**事前设计，**不追授**实施授权，**不伪造**设计审批、审查结论、时间线或测试结果。当前实现对既有流程的偏离事实见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §1。具体既有实现由谁在何时完成：`UNKNOWN`。
> - **当前实现状态**：`IN_REVIEW` / `USER_DECISION_PENDING`（未完成 Stage 3.6，未经独立设计审查、未经独立实施审查、未经用户验收，未 Commit、未 Push）。
> - **输入 Git 版本**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556`（`Implement Stage 3.5 funded orders, settlement, and matching planner`）；本文依据的是该 HEAD 之上的**未提交脏工作区**（20 个已跟踪文件变更，含 2 个删除；D2 创建前 11 个未跟踪文件，含规格与清单文档；D2 创建后为 12 个，含本文）。
> - **授权依据**：用户 2026-12-22 回复「授权」，确认开始流程偏离补救第 1～2 步并允许实际调用 Design agent / Review agent；本文件交付属于该授权下的事后补写产物（Manifest D2）。
> - **范围限制**：本文不修改任何生产代码、测试代码或其他文档；不构成 Commit、Push、合并、部署或 Stage 3.6 验收。
> - **事后修正记录（2026-12-22，经用户 D4 授权）**：按独立审查 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md` 指出的文档交叉引用/编号错误（`MINOR-01`）修正指向不存在的 `§9.3`、R 编号/章节错位、命令表/FZ 表章节引用及未跟踪文件数时点说明；按审查 `MAJOR-01` 在 §5.5 与 §8.2 补录“新旧 WAL 锁目标不一致”风险（R-13）。本次仅修正文档引用与补录风险，不改变既有实现、审查结论或授权状态。

---

## 1. 补写原因、输入材料与事实口径

### 1.1 补写原因

Stage 3.6 的实施未按 `Design → Maintainer 交接 → Design Review → 用户实施授权 → Implementation → Independent Implementation Review` 流程执行：在工作区已经存在 Stage 3.6 基础代码与文档改动后，直接继续实施了 `ledger` 基础切片、Apply 游标/幂等接线、3.4 兼容分支移除、`matching` Planner 幂等元数据接入及遗留清理；实施前缺少独立设计文档、独立设计审查与分阶段明确事前实施授权。

本文件是该流程偏离后的**事后设计补写**，用途是：

1. 为独立设计审查（Manifest D3）提供可核对的设计基线；
2. 向用户说明当前实现到底做了什么、未做什么、与 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` 的逐项差异与风险；
3. 支撑用户对现有实现作出「保留 / 整改 / 回退」的明确决定（Manifest D4）。

### 1.2 输入材料

| 材料 | 路径 | 用途 |
|---|---|---|
| Stage 3.6 实施规格 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` | 权威规格、目标设计、验收矩阵、ADR-022 |
| 现状调查与流程偏离记录 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` | 偏离事实、交付清单、停止条件 |
| Stage 3 事件 Schema | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` | 字段/类型/枚举/严格编解码唯一规范来源 |
| Stage 3 Apply 设计 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` | Candidate Apply、Clone、幂等、Replay 契约 |
| Stage 3 总体架构 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md` | 单写者、状态域、账务/Reservation/Order 不变量 |
| Stage 3 测试计划 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` | 测试口径、FZ 矩阵 |
| 架构决策记录 | `.project-execution/architecture/ARCHITECTURE_DECISIONS.md` | ADR-020/ADR-022 等治理与迁移边界 |
| 当前实现状态记录 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md` | 工作区状态陈述（存在措辞矛盾，见 §8.3） |
| 工作区代码/Diff/测试 | 本仓库当前未提交工作区 | 本文所有实现结论的实际依据 |

### 1.3 事实 / 推断 / UNKNOWN 口径

- **事实（可复核）**：工作区文件内容、`git status` / `git diff` / `git ls-files --others`、本文作者实际运行并观察到的 `go test` / `go vet` / `go test -race` / `git diff --check` 结果。
- **历史记录（转述）**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` 中记录的更早执行结果（如更早的 `go test -race ./ledger/ ./matching/ ./wal/`）。本文不把未在本轮复跑的历史命令冒充为本轮执行。
- **UNKNOWN**：未在源码/文档中留下可验证依据的事项，包括但不限于：既有未提交实现的最初作者与完成时间线、缺失的事前设计授权/设计审查记录、模块级原始设计意图、各偏差是否已被授权、真实断电/硬件缓存丢失语义、用户对现有实现处理方式的决定。

---

## 2. 目标、非目标与范围

### 2.1 Stage 3.6 规格目标（目标态，不因本文补写而改变）

`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` §1/§3 定义的目标态：

1. 把已实现的 `ledger`、`matching`、`wal` 单 schema 接入在线 Engine 与 HTTP 适配层，使 Engine 在线状态变为 `*ledger.StateStore`；
2. Engine 在单写者命令处理循环内完成：幂等 Lookup → 冲突判断 → Planner 生成 Batch → `ledger.ApplyBatch` 生成 Candidate → `wal.AppendExpected` 写 WAL/fsync → 核对返回序号 → 原子发布同一 Candidate；失败 fail-stop；
3. 引入持久化 `IdempotencyIndex`（ClientID/Scope/Key + RequestHash + 完整结果）与 `Cursors`，随 Candidate 原子发布，永久保留，并有容量上限与准入拒绝；
4. 新增 `CXS3` 全量资金状态 Snapshot 与启动恢复：严格 WAL `OpenStrict`、Snapshot 加载与校验、Snapshot+增量 Replay 或 WAL Full Replay、非法/损坏/旧格式阻止启动且不修改原文件（ADR-022 不迁移）；
5. 移除旧 `domain.StateStore` / 旧在线 Codec / 旧 `Append` 路径与 Stage 3.4 两事件 Reservation 兼容分支；HTTP 既有路由与成功/错误响应结构保持兼容但补齐强制元数据（`accountId`/`clientOrderId`/`X-Account-ID`/`Idempotency-Key`/`X-Client-ID`/`X-Request-ID`）；
6. 完成 FZ-01～FZ-11 最终验收证据；真实断电/硬件缓存丢失保持 UNKNOWN；
7. 实施、验收、Commit、Push、合并与部署均需另行明确授权。

### 2.2 本文的非目标

- 不重新设计 Stage 3.6 目标态；只记录当前实现与规格的对照；
- 不修改任何代码、测试、其他文档、`go.mod`、`Makefile`；
- 不执行、也不声称执行尚未运行的测试、故障注入或验收；
- 不替代独立设计审查（D3）、用户决定（D4）或后续实施审查/验收（D5）；
- 不对旧数据迁移、真实断电语义作任何承诺（ADR-022 明确不迁移；真实断电保持 UNKNOWN）。

### 2.3 当前实现范围（依据工作区实际代码）

**已实现（有源码与测试，仍属未验收未提交）：**

| 模块 | 已实现内容 | 主要代码/测试 |
|---|---|---|
| `wal` | `OpenStrict` 严格非破坏打开入口：目录只读预检、旧/未知快照 magic 识别、同 fd 排他锁与 inode 校验、同 fd 严格全前缀扫描、错误分类、保持同 fd/锁追加；`Close` 对同 fd 锁释放的适配；严格 Codec 对 Batch/幂等结果/部分 payload 的 `requestId`/`idempotencyKey`/`clientId`/`key` 长度与可见 ASCII 约束 | `wal/open_strict.go`、`wal/open_strict_test.go`、`wal/wal.go`、`wal/codec.go` |
| `ledger` | `Cursors`（初始化、校验、静态不变量、推进）；`IdempotencyKey/Record`、字段约束、10 类命令 `RequestHash` 规范编码与固定向量；`MarketsConfigHash`、`NewGenesisState`、`ValidateMarketsConfig`、`Control.ConfigHash` 与 FundsMode `configHash` 一致性；`StateStore` 新字段与 `Clone` 深拷贝嵌套指针；`ApplyBatch` 接入信封/游标/ID 连续性/幂等结果/Index 持久化/容量上限校验；移除 3.4 两事件 Reservation 兼容分支；`SIMULATED_CREDIT` 强制 `SourceID == CreditID`；`CXS3` Snapshot 编解码、严格 JSON 校验、原子文件保存与加载 | `ledger/cursor.go`、`ledger/idempotency.go`、`ledger/batch_validation.go`、`ledger/apply.go`、`ledger/state.go`、`ledger/order.go`、`ledger/snapshot.go` 及对应 `*_test.go` |
| `matching` | `PlaceInput`/`CancelInput` 扩展 `ClientID`/`IdempotencyKey`/`RequestHash`；`PlanLimit`/`PlanMarket`/`PlanCancel` 写入真实幂等元数据、删除 `plan-%d` 与固定零 Hash、生成确定性 `IdempotencyResult`（含 Rejected Summary）；`CANCEL` 强制 `AccountID != 0` 且与订单账户匹配；`clientOrderId` 在 Planner 层校验 1..64 可见 ASCII | `matching/planner.go`、`matching/planner_test.go` |
| 遗留清理 | 删除未被引用的 `orderbook/` 包及测试；删除 `Makefile` 占位 curl 目标；同步 AGENTS/CHANGELOG/状态与设计文档若干 | `git status` / `git diff` |

**未实现（规格要求但工作区不存在）：**

1. **Engine 集成完全未做**：`engine/` 无任何修改；仍使用 `domain.StateStore`、`domain.EventBatch`、`wal.Open`、旧 `wal.Append(domain.EventBatch)`、旧 `CXSN` Snapshot。`engine/persistence.go:16` 定义 `walHandle` 为 `Append(domain.EventBatch)`；`engine/persistence.go:49` 仍调用 `wal.Open(absPath)`；`engine/snapshot.go` 仍为 `CXSN` 格式。
2. **HTTP/Server 适配未做**：`main.go`/`server.go` 无修改，仍绑定旧 Engine 与域名模型；无 `accountId`/`clientOrderId`/`X-Account-ID`/`Idempotency-Key`/`X-Client-ID`/`X-Request-ID` 新契约与 400 校验。
3. **管理/模拟入账/资金模式命令的确定性 Planner 未实现**：`matching/planner.go` 仅提供 `PlanLimit`/`PlanMarket`/`PlanCancel`，无 `CREATE_ACCOUNT`/`CHANGE_ACCOUNT_STATUS`/`CREATE_ASSET`/`CHANGE_ASSET_STATUS`/`SIMULATED_CREDIT`/`PREPARE_FUNDS_MODE`/`ACTIVATE_FUNDS_TRADING` 的 Planner；Planner 未接收 `Cursors` 进行只读分配，仍由输入字段显式传入 ID/序列。
4. **Engine 提交协议/幂等 Lookup/Reply 未实现**：无单写者 Lookup → 冲突 → Planner → Candidate → `AppendExpected` → 核对序号 → 原子发布链路；无 `IdempotentReplay` Reply；无 fail-stop 状态；无查询不可变快照。
5. **启动 Recovery 编排未实现**：`wal.OpenStrict`、`ledger.LoadSnapshotFile`、`ledger.ApplyBatch` 各自存在但**没有任何生产调用方**（`grep` 仅见定义与测试）；无 Snapshot+增量 Replay、无 WAL Full Replay、无 Snapshot S 与 WAL 记录边界校验、无全前缀/增量首条校验、无恢复失败阻断启动路径。
6. **Snapshot 生命周期锁与 Close 语义未实现**：无 `lifecycleMu`/`closing`，未重写 `engine/snapshot_stage236c_c9_test.go` 旧断言；`SaveSnapshotFile` 无 published 状态捕获点与 Engine 级并发串行化。
7. **FZ-01～FZ-11 目标验收测试未创建**：仓库中不存在 `TestStage36FZ*` 测试；FZ 矩阵仍为 `NOT COVERED`（详见 §8）。
8. **旧在线路径未退场**：旧 `wal.Open`/`scanFile` 截断路径、`wal.Append(domain.EventBatch)`、旧 `encodePayload`/`decodePayload`、旧 `engine` `CXSN` Snapshot 仍存在且仍是当前在线路径；旧 `CXSN` 路径仍可被 `engine` 调用（违反规格 §5.2/§6.3/§6.4 的退场目标）。

**明确范围外（Stage 3.6 不做）：**

- Stage 3.5 → Stage 3.6 旧 WAL/旧 Snapshot/旧 domain 数据迁移或兼容恢复（ADR-022）；
- 真实断电/硬件缓存丢失语义（保持 UNKNOWN）；
- 新外部交易业务功能、真实资金接入；
- `README.md` 修改（除非单独授权）；
- Commit / Push / 合并 / 部署。

---

## 3. 当前实际架构与模块职责

### 3.1 总览（当前工作区实际状态）

```text
当前在线路径（未切换，仍是 Stage 3.5 旧架构）:
  main.go / server.go (echo HTTP)
        │  engine.Command / Submit
        ▼
  engine (domain.StateStore, domain.EventBatch)
        │  wal.Open + wal.Append(domain.EventBatch)（旧 Codec）
        │  engine.Snapshot（"CXSN" v1）
        ▼
  domain / 旧 WAL / 旧 Snapshot

Stage 3.6 已实现但尚未接入在线路径的“孤岛”:
  wal.OpenStrict + strict Codec 约束 + AppendExpected/ReadAllRecords
        │
        ▼
  matching.PlanLimit / PlanMarket / PlanCancel（仅订单三命令）
        │  EventBatch（含幂等元数据）
        ▼
  ledger.ApplyBatch（单 schema、Candidate、Cursors、IdempotencyIndex）
        │
        ▼
  ledger CXS3 Snapshot: Encode/Decode/SaveSnapshotFile/LoadSnapshotFile
        │
        ▼
  （无 Recovery 编排；无 Engine/HTTP 调用方）
```

结论：**当前 Stage 3.6 是“低层持久化/账务/快照能力切片 + 未接线的库存”，不是可运行的 Stage 3.6 在线系统**。在线系统仍完全运行旧路径，双轨并存。

### 3.2 `wal` 包职责

- **严格 Codec**：`wal/codec.go` 提供单 schema 严格编码/解码（`encodeStrictEventBatch`/`decodeStrictEventBatch`、`validateStrictPayload`、Result Union 校验等，均为既有基线；本轮新增标识字段约束）：
  - Batch `requestId`、`idempotencyKey`：1..128 字节可见 ASCII `0x21..0x7E`；
  - IdempotencyResult `clientId`：1..64；`key`：1..128；均可见 ASCII；
  - 各事件 payload 中的 `requestId` 通过 `strictRequestIDField` 同受约束。
  - 位置：`wal/codec.go:501`、`:1085`、`:2459`、`:2471`。
- **严格打开入口 `OpenStrict`**（`wal/open_strict.go:30`）：
  1. 解析绝对路径；`readDataDir` 读取数据目录（不存在视为全新目录）；
  2. 目录存在时做只读白名单预检：只允许 `<wal>`、`<wal>.snapshot`、`<wal>.lock` 三个条目名，其他条目返回 `ErrUnexpectedDataDirEntry`；
  3. 对存在的 Snapshot 仅读取前 4 字节 magic：`CXSN`→`ErrLegacySnapshotFormat`，非 `CXS3`→`ErrUnsupportedSnapshotFormat`；空文件→`ErrUnsupportedSnapshotFormat`；
  4. 无 WAL 但有 Snapshot 时拒绝（`ErrUnexpectedDataDirEntry`）；全新目录才 `MkdirAll`、`O_CREATE|O_EXCL|O_RDWR` 创建 WAL 并加排他锁；
  5. 既有 WAL：`O_RDWR` 打开（不带 create/trunc/append）→ `file.Stat()` 校验 regular → 同 fd 获取排他锁 → `os.Stat` 与 `os.SameFile` 校验路径 inode 一致 → 同 fd 调用 `scanStrictFile(file, false, nil)` 全前缀严格扫描（帧头 magic/version/recordType/flags、CRC、payload 严格单 schema 解码、WAL 序列 `1..N` 连续；失败直接返回，不写不截断）→ seek 到文件尾，同一 fd/锁切换追加；
  6. 错误分类：`ErrTruncatedRecord/ErrCRCMismatch/ErrSequence*` → `ErrCorruptWAL`；`ErrInvalidMagic/ErrUnsupportedVersion/ErrInvalidRecordType/ErrInvalidHeader/ErrPayloadTooLarge` → `ErrUnsupportedWALFormat`；其他（含严格 payload 解码失败）→ `ErrLegacyWALFormat`。
  - 位置：`wal/open_strict.go:30-197`；扫描实现 `wal/wal.go:526-629`。
- **追加协议**：`AppendExpected(expected, batch)` 在 WAL 锁内校验 `expected == lastSeq+1` 与 `batch.WALSequence == expected`，严格编码后写帧并 fsync；失败置 `failed`（仅写/fsync 失败）并返回；`Close` 释放同 fd 锁。位置：`wal/wal.go:192-231`、`:253-263`、`:368-395`。
- **旧路径仍存在**：`Open(path)`（`wal/wal.go:71`）带 `scanFile` 截断残尾逻辑（`wal/wal.go:429-524`）；`Append(domain.EventBatch)`（`:145`）仍使用旧 `encodePayload`/双 Codec 过渡例外；`engine` 仍调用这些路径。

### 3.3 `ledger` 包职责

- **状态模型**：`StateStore`（`ledger/state.go:27-47`）在 Stage 3.5 字段基础上新增 `Cursors`、`IdempotencyIndex`、`MaxIdempotencyEntries`；`NewStateStore` 初始化 `Cursors=NewCursors()`、空 Index、默认上限 `1<<20`、`Control.ConfigHash=MarketsConfigHash(nil)`。
- **游标与分配**：`ledger/cursor.go` 定义 `Cursors`、`NewCursors`、`Validate`、`ValidateState`（静态不变量）、`AdvanceCursors`；`batch_validation.go` 校验 Batch 使用的各类 ID 从 `Next*ID` 起严格连续并推进游标。
- **幂等**：`ledger/idempotency.go` 定义键/记录、字段长度/字符集校验、10 类命令 `RequestHash` 规范编码、`MarketsConfigHash`、`NewGenesisState`、`ValidateMarketsConfig`、Index 与 Result 字段校验；`batch_validation.go` 在 Apply 前校验信封与 Result 一致性，在 `finishApply` 中把幂等记录写入 Candidate。
- **Apply**：`ledger/apply.go:12` 的 `ApplyBatch` 校验 `current` 不变量/expected/Batch 信封/事件序列 → 克隆 `current` → 按 CommandType 分派（模拟入账/订单撤单/管理命令）→ `finishApply`（ID 连续性、游标推进、Index 写入、`validateInvariants`）→ 返回新 Candidate；不修改 `current`。
- **交易/账务**：`ledger/order.go` 负责 Funded Order/Settlement/Cancel Apply 与交易不变量；`ledger/journal.go`/`reservation.go`/`settlement.go`/`market.go`/`orderbook.go` 为 Stage 3.3-3.5 既有实现（本轮仅拆分 MarketBinding 结构校验与移除 3.4 兼容分支）。
- **Snapshot**：`ledger/snapshot.go` 提供完整 `CXS3` Snapshot 编解码、严格 Token 级 JSON 解码、不变量/配置校验、原子文件保存与加载（详见 §4.5）。

### 3.4 `matching` 包职责

- 现有公开 API 为函数 `PlanLimit`/`PlanMarket`/`PlanCancel`（`matching/planner.go:805/809/813`），**不存在名为 `Planner` 的结构体**；规格中的“matching.Planner”在当前实现中即该包规划函数集合。
- 仅支持 `PLACE_LIMIT`、`PLACE_MARKET`、`CANCEL` 三种命令；管理/模拟入账/资金模式命令规划未实现。
- 输入结构 `PlaceInput`/`CancelInput` 已扩展 `ClientID`/`IdempotencyKey`/`RequestHash`；`validateCommandMeta` 校验 `clientId`（≤64）、`idempotencyKey`（≤128）、`requestId`（≤128）可见 ASCII；`planOrder`/`planRejectedMarket`/`PlanCancel` 在 `RequestHash` 为零值时**自行计算**并写入 Batch；`buildBatch` 构造真实 `IdempotencyResult`、`ResponseSummary`（成功 `200/OK`；`OrderRejected` 为 `400/REJECTED/INSUFFICIENT_LIQUIDITY`）、`ResultKind=ORDER`、非 nil `matchesSummary` 空数组。
- `PlanCancel` 强制 `in.AccountID != 0` 且 `order.AccountID == in.AccountID`（不再把 0 当通配）。

### 3.5 `domain` / `engine` / HTTP（尚未迁移）

- `domain/` 未修改，仍承载旧状态机（`domain.StateStore`、`domain.EventBatch`、旧事件与旧 Snapshot）。
- `engine/` 未修改：`engine/persistence.go` 的 `walHandle` 要求 `Append(domain.EventBatch) error` 等旧接口；`OpenEngineWithMarketSpecs` 仍 `wal.Open`；`loadStartupState` 加载旧 `engine` Snapshot 并全量/增量 Replay `domain.StateStore`。
- `main.go` / `server.go` 未修改：HTTP Handler 仍解析旧请求并提交给旧 `engine.Engine`；无新市场精度配置、无强制幂等元数据、无 `accountId`/`clientOrderId` 契约、无 `X-Account-ID`。
- 因此当前在线系统与 Stage 3.6 规格目标态之间仍隔着完整的 Engine/HTTP/Recovery 集成工作。

### 3.6 删除的遗留 `orderbook` 包

`orderbook/orderbook.go` 与 `orderbook/orderbook_test.go` 已被删除；全仓 `grep` 未发现对该包的 import（`main.go` 中的 `OrderbookRep` 是 HTTP 响应 DTO，不是该包）。`go test ./...` 通过可证明无编译依赖残留。该项属于规格文件清单之外的遗留清理，需在审查中确认是否为授权范围内的变更（见 §8.3）。

---

## 4. 数据结构与不变量

### 4.1 `Cursors`（`ledger/cursor.go`）

```go
type Cursors struct {
    LastAppliedWALSequence     uint64
    LastAppliedEventSequence   uint64
    LastAppliedCommandSequence uint64
    NextOrderID                uint64
    NextTradeID                uint64
    NextReservationID          uint64
    NextJournalID              uint64
    NextCreditID               uint64
}
```

- **初始化**：`NewCursors()` 令全部 `LastApplied* = 0`、`Next*ID = 1`；`NewStateStore()` 默认使用该值。
- **基础校验**：`Cursors.Validate()` 拒绝任一 `Next*ID == 0`（`ErrInvalidState`）。
- **静态不变量**：`Cursors.ValidateState(s)` 计算 `Orders/Trades/Reservations/Journals/Credits` 集合最大 ID，要求 `Next*ID == max+1`；集合为空时 `Next*ID == 1`；`max == math.MaxUint64` 或不等即拒绝。
- **推进**：`AdvanceCursors(current, counts)` 按类别数量做溢出检查（`count > MaxUint64-cursor`）后递增；实际使用由 `finishApply` 结合 `checkCursorIDs` 完成。
- **Batch 连续性校验**（`ledger/batch_validation.go:54-69`）：
  - `expected >= 1` 且 `batch.WALSequence == expected`；
  - `batch.WALSequence == current.Cursors.LastAppliedWALSequence + 1`（防溢出）；
  - `batch.CommandSequence == current.Cursors.LastAppliedCommandSequence + 1`；
  - 首事件 `EventSequence == current.Cursors.LastAppliedEventSequence + 1`；批内事件序列严格 +1（`ledger/apply.go:84-107`）。
- **ID 消耗校验**（`batch_validation.go:291-395`）：`collectConsumedIDs` 按事件提取：
  - `OrderAccepted`/`OrderRejected` → `order`；
  - `ReservationCreated` → `reservation`；
  - `TradeExecuted` → `trade`；
  - `JournalPosted` → `journal`；
  - `SimulatedCreditApplied` → `credit`。
  `checkCursorIDs` 要求每类 ID 序列从当前 `Next*ID` 起严格连续（重复/跳号/耗尽拒绝）；`finishApply` 依据实际消耗数量推进并更新 `LastApplied*` 到 Batch 末尾，然后写 `Cursors` 到 Candidate。
- **语义核对（与规格 §4.1 ID 表一致）**：
  - `PLACE_LIMIT`/`PLACE_MARKET` 成功：消耗 Order（OrderAccepted）、Reservation（ReservationCreated）、Journal（Funding + TradeSettled Quote/Base Journals 的 `JournalPosted` 事件）、每笔成交 Trade；
  - `PLACE_MARKET` 仅流动性不足 `OrderRejected`：只出现 `OrderRejected` 事件 → 只消耗 `OrderID`，不产生 Reservation/Trade/Journal ID；
  - `CANCEL` 成功：只出现 `OrderCanceled` + `ReservationReleased` + `JournalPosted` → 只消耗 `JournalID`，幂等结果 `OrderID` 在 `validateResultAgainstEvents` 中取 `OrderCanceled.OrderID`（沿用既有订单 ID，不分配新 OrderID）；
  - `SIMULATED_CREDIT` 成功：消耗 `CreditID` + `JournalID`，`applySimulatedCreditBatch` 强制 `SourceID == CreditID`、`SourceOrdinal == 1`；
  - 管理命令：无上述 ID 事件，`Next*ID` 不变。
- **PlacementSeq**：既有 `applyOrderOpened`（`ledger/order.go:496-524`）校验 `p.PlacementSeq == working.LastPlacementSeq + 1` 并推进；`validateTradingInvariants` 校验 `LastPlacementSeq == max(orders.PlacementSeq)`。该规则为既有 Stage 3.5 实现，Stage 3.6 的游标框架未改变它；Snapshot 保存/恢复 `LastPlacementSeq`。
- **未覆盖/偏差**：
  - 规格要求“Planner 只读 Cursors 分配事件序号与业务 ID”；当前 Planner 不读取 Cursors，ID/序列由调用方在 `PlaceInput`/`CancelInput` 显式传入，未实现 Engine 侧统一注入；
  - 规格要求的“启动恢复完成后以及每批提交前 `Cursors.LastAppliedWALSequence == WAL.LastWALSequence()`”在当前实现只存在于 Runner/Engine 目标协议，**尚未实现任何启动/提交断言**。

### 4.2 `IdempotencyIndex` 与字段约束（`ledger/idempotency.go`）

```go
type IdempotencyKey struct {
    ClientID string
    Scope    wal.CommandType
    Key      string
}

type IdempotencyRecord struct {
    RequestHash [32]byte
    Result      wal.IdempotencyResult
}

// StateStore 字段
IdempotencyIndex      map[IdempotencyKey]IdempotencyRecord
MaxIdempotencyEntries uint64
```

- **字段限制**（`ValidVisibleASCII`）：非空且长度上限内，仅 ASCII `0x21..0x7E`（禁止空格、控制字符、非 ASCII）：
  - `clientId` ≤ 64；
  - `key` / `idempotencyKey` ≤ 128；
  - `requestId` ≤ 128；
  - `clientOrderId` 上限 64 的校验目前**仅存在于 Planner**（`matching/planner.go:329`、`:782`），严格 Codec 与 `ledger.ApplyBatch` 尚未校验其字符集/长度（见 §8.2 R-02）。
- **`Scope`**：必须为 10 种合法 `wal.CommandType` 之一（`validCommandType`）。
- **字段一致性不变量**（`validateIdempotencyRecordRecord` / `validateIdempotencyResultFields`）：
  - `record.RequestHash == result.RequestHash` 且非零；
  - `key.ClientID == result.ClientID`、`key.Scope == result.Scope == Batch.CommandType`、`key.Key == result.Key == *Batch.IdempotencyKey`；
  - `ExecutionStatus ∈ {SUCCEEDED, REJECTED}`；
  - `OriginalResponseSummary.Outcome` 非空；`WALSequence`/`CommandSequence` 与 Batch 一致且 `>=1`；`EventSequenceStart >=1` 且 `End >= Start` 且与 Batch 首末事件一致；
  - `CreatedAt >= 0` 且与 Batch 一致；`ExpiresAt` 必须存在且为 `nil/null`；`RetentionPolicy == permanent`；
  - `ResultKind` 与 CommandType 一一映射；`ORDER` 要求非 nil `OrderID(>=1)` 与非 nil `MatchesSummary`（可为空数组），禁止 `ManagementResult`；管理结果要求精确字段集合与 `ManagementResult` 与事件 payload 逐项一致；`FUNDS_MODE_PREPARED` 要求 `fundsModeEnabled=true, fundsTradingEnabled=false`，`FUNDS_TRADING_ACTIVATED` 要求均 true。
  - 注：`validateIdempotencyResultFields` 对 `EventSequenceEnd >= Start` 仅在信封中做精确匹配；对 `OrderRejected` 的判定由 `validateResultAgainstEvents` 完成（仅 `PLACE_MARKET`、单事件、`ExecutionStatus=REJECTED`、去重摘要 `400/REJECTED/INSUFFICIENT_LIQUIDITY`）。
- **`OriginalResponseSummary` 映射**（`batch_validation.go:150-182`）：
  - `PLACE_LIMIT`/`PLACE_MARKET` 成功与 `CANCEL` 成功：`{200, "OK", ""}`；
  - `OrderRejected`：`{400, "REJECTED", <reason string>}`；
  - 管理命令与 `SIMULATED_CREDIT` 成功：`{200, "OK", ""}`。
- **容量与准入**：`validateApplyEnvelope` 在已有 Key 命中时返回 `ErrInvalidIdempotency: duplicate idempotency key`；若 `len(current.IdempotencyIndex) >= current.MaxIdempotencyEntries` 返回 `ErrResourceLimit`（不写 WAL、不改状态）。`validateIdempotencyIndex` 与 `StateStore.validateInvariants` 共同校验 Index 非 nil、条目数不超上限、每个键/记录合法。
- **永久保留**：无过期过滤/清理代码；`ExpiresAt` 必须为 nil；Index 随 Candidate 写入并随 Snapshot 保存（`ledger/snapshot.go:627-649`、`:2153-2205`）。
- **尚未实现**：Engine 单写者上下文中的幂等 Lookup、同 Key/Hash 返回原结果、不同 Hash 冲突拒绝、`IdempotentReplay` Reply、并发同 Key 仅 1 条 WAL/1 次 Apply。

### 4.3 `RequestHash` 规范编码

实现位置：`ledger/idempotency.go:76-189`。

- 拼接顺序：`ASCII("CX3REQHASH1")` → 通用字段 `commandType`、`clientId`、`idempotencyKey`、`requestId`、`scope`（= commandType）→ 按 CommandType 的业务字段。
- 原语：字符串/枚举 = `u32be(len) || raw bytes`（不做大小写/空白/Unicode 归一化）；整数（u8/u32/u64/i64）= 8 字节大端（i64 转 `uint64` 二补码，u8/u32 零扩展）；`bool` 1 字节（未使用但 helper 存在）；`[32]byte` 原始 32 字节。
- 业务字段顺序（与规格 §4.2 对齐）：
  - `PLACE_LIMIT`: market, accountId, side, price, quantity, clientOrderId
  - `PLACE_MARKET`: market, accountId, side, quantity, clientOrderId
  - `CANCEL`: market, accountId, orderId
  - `CREATE_ACCOUNT`: accountId, accountType
  - `CHANGE_ACCOUNT_STATUS`: accountId, expectedStatus, newStatus, reason, actor
  - `CREATE_ASSET`: assetId, scale
  - `CHANGE_ASSET_STATUS`: assetId, expectedStatus, newStatus, reason
  - `SIMULATED_CREDIT`: accountId, assetId, amount
  - `PREPARE_FUNDS_MODE`: reason, actor
  - `ACTIVATE_FUNDS_TRADING`: reason, actor
- **固定测试向量**：`TestRequestHashVectors`（`ledger/idempotency_test.go:9-24`）实际断言并 PASS：
  - V1 `PLACE_LIMIT` = `7ed03e04005a3d80dda99d616a0205c0fa8a0a5a9cb64e81cd2b3d5b37c47662`
  - V2 `CANCEL` = `5ea8c30654aba102cdbefcb088009dd1469f5fa06a8efef9483c874a3d144395`
- **偏差**：Planner 在 `RequestHash` 为零值时自行调用上述函数回填（`matching/planner.go:334-340`、`:786-788`、`:827-830`），与规格“Engine 传入元数据、Planner 不得填充零 Hash”不完全一致；且 Planner 不校验调用方传入的非零 Hash 是否与命令字段匹配，存在伪造/误用空间（下游目前无 Engine 调用，故尚未产生线上后果）。

### 4.4 Genesis、`MarketBinding` 与配置哈希

- `MarketBinding.ConfigHash()`（`ledger/market.go:24-43`，既有实现）：`SHA-256(u64be(len(str))||str ... || u64be(PriceScale)||u64be(QtyScale)||u64be(TickSize)||u64be(LotSize))`。
- `MarketsConfigHash(markets)`（`ledger/idempotency.go:191-209`）：`SHA-256("CX3MARKETS1" || u32be(count) || concat(sorted by Market name bytes of binding.ConfigHash()))`。
- `NewGenesisState(markets []MarketBinding, maxIdempotencyEntries ...uint64)`（`ledger/idempotency.go:213-244`）：
  - 默认 `MaxIdempotencyEntries = DefaultMaxIdempotencyEntries (1<<20)`；显式传入 0 拒绝；多于一个参数拒绝；
  - 校验每个 binding 的结构（`validateMarketBindingStructure`：市场名非空、AssetID 合法、Base != Quote、四项数值 >0）；
  - 为每个市场创建空 `Orderbook`；
  - `Control.ConfigHash = MarketsConfigHash(state.Markets)`；校验 Cursors 与 `validateInvariants()`。
  - **偏差/待审查**：规格规定签名 `NewGenesisState(markets, maxIdempotencyEntries)` 并要求配置为 Genesis 一部分；当前使用可变参数默认值，省略时不会报错而是采用 1<<20，属于 API 宽松化（`待审查`）。
  - `NewGenesisState(nil)` 允许零市场（测试中使用）；但 Snapshot 编解码要求 `genesis.markets` 非空（`ledger/snapshot.go:1018`、`:314`），两者口径不完全统一（`待审查/低风险`）。
- `StateStore.validateInvariants` 新增：
  - `MaxIdempotencyEntries != 0`；
  - `Control.ConfigHash == MarketsConfigHash(s.Markets)`；
  - `Cursors.ValidateState(s)`；
  - `validateIdempotencyIndex(...)`；
  - 位置：`ledger/state.go:195-219`。
- `order.go` 的 `validateTradingInvariants` 改为只调用 `validateMarketBindingStructure`（`ledger/order.go:147-158`），不再要求市场引用的 Base/Quote Asset 存在于 `state.Assets`；运行时订单/模拟入账等仍在 Apply 中调用 `validateMarketActive` / 显式资产存在且 ACTIVE 校验（如 `ledger/order.go:443`、`:764`、`ledger/apply.go:198-205`），符合规格“Genesis 结构校验与运行时资产校验拆分”的方向。
- `FundsModePrepared` / `FundsTradingActivated` Apply 改为要求 payload `ConfigHash == state.Control.ConfigHash`，不再在事件中覆盖 `Control.ConfigHash`（`ledger/apply.go:473-484`、`:506-517`）。
- `ValidateMarketsConfig`（`ledger/idempotency.go:264-282`）：比较市场数量、每个 binding 完全相等及 `ConfigHash` 复算、整体 `MarketsConfigHash` 相等。目前仅被 Snapshot 解码在 `expectedMarkets != nil` 时调用，**没有 Engine 启动配置比对路径**。
- **遗留风险**：`AddMarket`（`ledger/market.go:105-121`）仍可在任意已发布状态上调用，未限制为“仅 Genesis 初始化阶段”；规格 §5.2 要求发布后禁止调用，当前未实现该限制（`未实现/待整改`）。

### 4.5 `CXS3` Snapshot 格式与校验（`ledger/snapshot.go`）

**文件头**（16 字节，大端）：

| Offset | Size | 字段 | 实现约束 |
|---|---|---|---|
| 0 | 4 | magic | `"CXS3"`；旧 `"CXSN"` 返回 `ErrSnapshotLegacyFormat` |
| 4 | 1 | formatVersion | 必须为 1 |
| 5 | 1 | recordType | 必须为 1 |
| 6 | 2 | flags | 必须为 0 |
| 8 | 4 | payloadLength | `1 <= len <= 64 MiB`（`MaxSnapshotPayloadSize = 1<<26`） |
| 12 | 4 | crc32 | IEEE CRC32，覆盖 `header[0..12)` + payload |

- 文件总长度必须严格等于 `16 + payloadLength`（截断/尾字节拒绝）。
- **payload 顶层**：固定字段 `snapshotWalSequence`（u64 >=1）、`genesis`、`state`；无 `schemaVersion`。
- **`genesis`**：`markets`（非空、按 `market` 字节升序的 `MarketDTO{market,baseAssetId,quoteAssetId,priceScale,qtyScale,tickSize,lotSize,configHash}`）、`marketsConfigHash`、`maxIdempotencyEntries`（>=1）。`configHash` 必须与按 §4.4 复算值相等；`MarketsConfigHash(state.Markets) == marketsHash`；`Control.ConfigHash == marketsHash`。
- **`state`**：全部集合必填且为数组（空为 `[]`，拒绝 `null`/缺省），包含：
  - `accounts`、`assets`、`balances`、`systemBalances`、`journals`、`journalSources`、`credits`、`reservations`、`reservationEntries`、`reservationEntrySources`、`orders`、`trades`（含完整 `settlement`）、`orderbooks`（bids 降序/asks 升序、FIFO `orderIds`）、`lastPlacementSeq`、`idempotencyIndex`、`control`、`cursors`；
  - 排序键与规格 §6.1 一致；解码逐项校验严格升序。
- **严格解码**（`strictDecodeJSON` / `parseStrictNode`，`ledger/snapshot.go:709-925`）：
  - 使用 `json.Decoder` + `UseNumber`，Token 级解析，拒绝重复键、非法数字 token（仅允许十进制整数，拒绝小数/指数/前导零），只允许单个顶层值并检查 EOF，拒绝尾随 token；
  - 通过 `node.object(required...)` 强制字段集合精确匹配（未知字段/缺字段拒绝）；`hash32` 要求 32 个 0..255 整数；`uint8` 范围校验；`int64` 使用 `strconv.ParseInt`；字符串严格 `kind=='s'`。
  - 特殊：`expiresAt` 必须是 JSON `null`；`ResultKind` 分支字段集精确校验（`decodeIdempotencyResultNode`、`decodeManagementResultNode`，`ledger/snapshot.go:2153-2480`）；解码后调用 `validateIdempotencyResultFields`、`validateIdempotencyRecordRecord`、`validateIdempotencyIndex`（经 `validateInvariants`）。
- **解码静态校验**（`DecodeSnapshotPayload`，`:976-1179`）：
  - `snapshotWalSequence >= 1` 且等于 `state.Cursors.LastAppliedWALSequence`；
  - `MarketDTO.configHash`、`marketsConfigHash`、`control.configHash` 一致；
  - `state.validateInvariants()` 与 `Cursors.ValidateState(state)`；
  - 若 `expectedMarkets != nil`：`ValidateMarketsConfig`；若 `expectedMaxIdempotencyEntries != 0`：要求相等；
  - 注意：`expectedMarkets == nil` 或 `expectedMaxIdempotencyEntries == 0` 时对应检查**被跳过**（API 允许，存在 fail-open 风险，见 §8.2 R-03）。
- **编码**（`EncodeSnapshotPayload`，`:301-668`）：先做 `validateInvariants`、`Cursors.ValidateState`、`LastAppliedWALSequence >= 1`、市场非空、市场结构与 configHash、`Control.ConfigHash`、`MaxIdempotencyEntries >=1`；按所有集合的 ID/Key 排序生成 DTO；使用 `json.Marshal`（结构体无 map，字段顺序固定；`[32]byte` 输出为 32 整数数组；所有切片显式 `make(...,0,...)` 输出 `[]`）；再次检查 payload 不超过 64 MiB。`EncodeSnapshotRecord` 添加 16 字节头与 CRC。
- **原子保存** `SaveSnapshotFile`（`:2531-2574`）：
  - 同目录 `os.CreateTemp(dir, base+".tmp-*")` → 写完整 → `Sync` → `Close` → `Rename(tmp, path)` → 打开父目录 `Sync`/`Close`；
  - 写/同步/关闭/重命名失败时清理临时文件并返回错误；rename 后目录 fsync 失败返回错误（未显式标记“UNKNOWN”，但未误报成功）；
  - 无内部互斥锁、无 Engine 的 `published` 状态线性化点/`lifecycleMu`/`closing` 检查；并发语义依赖调用方传入一致不可变状态。
- **加载** `LoadSnapshotFile`（`:2584-2593`）：`os.ReadFile` 后先判断 `len > MaxSnapshotFileSize`（注意：读取本身未做流式大小限制，超大文件会先占用内存再拒绝），再 `DecodeSnapshotRecord`。
- **未实现/缺口**：
  - Snapshot 与 WAL 的边界一致性校验（`SnapshotWALSequence` 对应 WAL 真实记录 S、该记录 `CommandSequence`/末尾 `EventSequence` 与 Cursors 一致、`1..S` 前缀完整、增量首条严格 S+1）**只在规格/测试目标中，代码中无此逻辑**；
  - Snapshot+Incremental Replay 与 WAL Full Replay 逐字段比较未实现；
  - `OpenStrict` 仅检查 Snapshot 4 字节 magic，未在持锁期间调用 `LoadSnapshotFile` 做完整严格校验；
  - Snapshot 生命周期锁、Close 等待、等待中的 SaveSnapshot 返回 closed 均未实现；旧 `engine` Snapshot（`CXSN`）仍在线使用。

### 4.6 `StateStore`、`Clone` 与旧分支移除

- `StateStore` 新增 `Cursors`、`IdempotencyIndex`、`MaxIdempotencyEntries`（`ledger/state.go:27-47`）。
- `Clone()`（`ledger/state.go:104-193`）：
  - 值复制 `Cursors`、`Control`、`MaxIdempotencyEntries`；
  - 对 `IdempotencyIndex` 逐条调用 `cloneIdempotencyRecord`/`cloneIdempotencyResult`/`cloneManagementResult`，深拷贝 `OrderID`、`MatchesSummary` 指针及其切片、`ManagementResult` 内全部指针字段、`ExpiresAt`；
  - 延续既有对 Journals（Postings 切片）、Trades（Settlement 指针）、Orderbooks（PriceLevel.OrderIDs 切片）的深拷贝。
- `ApplyBatch` 仅在克隆出的 `working` 上修改（包括 `finishApply` 写入 Cursors 与 IdempotencyIndex），不修改输入 `current`；`applySimulatedCreditBatch`/`applyFundedOrderBatch`/管理命令均先 `current.Clone()`。
- 移除 Stage 3.4 兼容分支：`isLegacyReservationBatch`/`applyReservationBatch` 等已删除（`git diff ledger/apply.go`）；现有 `applyFundedOrderBatch` 的事件白名单不含旧两事件载体。`ledger/reservation_test.go` 旧 Reservation 流程测试被替换为旧路径拒绝用例与来源键单测。
- **测试弱点**：`TestLegacyTwoEventReservationBatchRejected`（`ledger/apply_test.go:668`）与 `TestLegacyReservationApplyPathRemoved`（`ledger/reservation_test.go:10`）构造的 Batch **缺少 `IdempotencyKey`/`IdempotencyResult`**，会在 `ApplyBatch` 的信封校验阶段先被拒绝，并未真正走到“事件白名单/旧分支拒绝”路径；仍需补带完整幂等信封的拒绝用例（见 §8.2 R-07）。

---

## 5. 状态转换、提交/恢复语义、错误处理与并发约束

### 5.1 Apply 状态转换（当前已实现部分）

`ledger.ApplyBatch(current, batch, expected)` 流程（`ledger/apply.go:12-82`）：

1. `current == nil` / `expected == 0` / `batch.WALSequence != expected` / `AccountVersionChanges == nil` / `IdempotencyResult == nil` / 无事件 → 拒绝；
2. `current.validateInvariants()` 不通过 → 拒绝；
3. `validateApplyEnvelope`（`batch_validation.go:11-84`）：校验 `expected>=1`、WAL/Command/Event 序列接续游标、`CreatedAt>=0`、CommandType 白名单、`RequestID` 1..128 可见 ASCII、`IdempotencyKey` 非 nil 且 1..128 可见 ASCII、`IdempotencyResult` 与 Batch 一致、`ResultKind`/字段集合/`OriginalResponseSummary`/事件范围、`ValidateIdempotencyKey`、Index 中不存在同 Key、未超过 `MaxIdempotencyEntries`（`ErrResourceLimit`）、`validateResultAgainstEvents`（Order/Management 结果与事件逐项匹配）；
4. `validateBatchEvents`：Event.Type 与 Envelope EventType 一致、EventSequence 连续、幂等事件范围一致；
5. 分派：
   - `SIMULATED_CREDIT` → `applySimulatedCreditBatch`（两事件、GLOBAL、funding flags、`SourceID==CreditID`、Credit/Journal、账户/资产状态、账本平衡、AccountVersionChanges）→ `finishApply`；
   - `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL` → `applyFundedOrderBatch`（MARKET scope、市场存在、事件白名单与计数要求、克隆后逐事件应用 Order/Reservation/Trade/Settlement/Journal、目标订单终态检查、重建 Orderbook、AccountVersionChanges）→ `finishApply`；
   - 其余管理命令 → 单事件、GLOBAL/空 market、Command/Event 映射、克隆、`applyManagementEvent`、AccountVersionChanges → `finishApply`；
6. `finishApply`（`batch_validation.go:352-395`）：`collectConsumedIDs` → 逐类 `checkCursorIDs` → `AdvanceCursors` + 写到 Batch 末尾的 LastApplied* → 写入 `IdempotencyIndex[key] = {RequestHash, clone(result)}` → `working.validateInvariants()` → 返回 Candidate。
- 纯函数/无 I/O：`ApplyBatch` 不访问 WAL/文件/HTTP/时钟/随机数；输入 Batch 必须携带全部时间、ID、元数据。
- 失败路径：所有错误在 `Clone` 后的 `working` 上返回，`current` 不变（现有测试如 `TestApplyBatchCursorContinuityAndAdvance`、`TestApplyBatchIdempotencyIndexPersistenceAndLimit`、`TestApplyBatchResultValidationAndFieldLimits`、旧分支拒绝测试均断言状态未被修改）。
- 边界语义：`OrderRejected` 仅允许出现在 `PLACE_MARKET` 且为唯一事件；`CANCEL` 仅允许活动 Limit Order（Planner 与 Apply 双重约束）；`SIMULATED_CREDIT` 要求 `SourceID == CreditID`。

### 5.2 Commit 协议（规格目标 vs 当前实际）

| 规格 §5.2 步骤 | 目标要求 | 当前实际 |
|---|---|---|
| 前置条件 | 启动/每批断言 `Cursors.LastAppliedWALSequence == WAL.LastWALSequence()`；`expected` 双一致；fail-stop | **未实现**（Engine 无相关断言） |
| 1 | 单写者上下文幂等 Lookup；命中返回原结果不写 WAL；Hash 冲突拒绝 | **未实现**（无 Engine Lookup；`Apply` 对已有 Key 一律拒绝） |
| 2 | 读取 published StateStore 与 expected | **未实现**（无 published Candidate 指针） |
| 3 | Planner 只读生成 Batch（元数据由 Engine 传入） | **部分**：Planner 可生成订单三命令 Batch，但不读 Cursors、不自校验传入 Hash、零 Hash 时自行回填；管理命令 Planner 缺失 |
| 4 | `ledger.ApplyBatch(current,batch,expected)` | **已实现**（ledger 层纯函数） |
| 5 | Candidate 内含完整幂等结果 | **已实现**（`finishApply` 写 Index） |
| 6 | `wal.AppendExpected(expected,batch)` 锁内校验 + 写 + fsync | **已实现 API**（`wal/wal.go:192`），但**无 Engine 调用方** |
| 7-8 | 序号竞争/写入/fsync 失败或返回序号不一致 fail-stop | **未实现** Engine fail-stop；WAL 层只返回错误/置 failed |
| 9 | 原子发布同一 Candidate | **未实现**（Engine 仍发布 domain.State + 旧 Snapshot） |
| 10 | fail-stop 后写命令确定性拒绝 | **未实现**（Engine 无该状态） |
| 并发 | 单写者串行化；同 Key 并发仅 1 WAL/1 Apply | **未实现**（Engine 未迁移；`matching`/`ledger` 层无并发保护） |
| Candidate 所有权 | 深拷贝/写时复制、发布后只读、查询返回只读快照、`AddMarket` 发布后不可用 | **部分**：Apply/Clone 深拷贝已实现（含嵌套幂等指针）；查询快照、发布后只读约束、`AddMarket` 禁用均未实现 |

### 5.3 持久化与恢复语义（当前实际）

- **WAL 持久化**：`AppendExpected` 提供严格单 schema 写入与 fsync；`Append` 仍为旧 `domain.EventBatch` 路径（在线引擎在用）；`ReadAllRecords` 可严格读回（测试 `TestOpenStrictFreshAndReopen`）。
- **严格打开**：`OpenStrict` 实现目录只读预检、同 fd 锁、同 fd 全前缀扫描、残尾不截断、错误分类、保持同 fd/锁追加；但：
  - **不是唯一入口**：`engine/persistence.go:49` 仍调用旧 `wal.Open`（带截断逻辑）；
  - Snapshot 完整严格校验未在 `OpenStrict` 持锁期间执行（仅 magic 检查），`LoadSnapshotFile` 独立存在但无调用方；
  - 未实现规格 §6.3 恢复步骤 2-7（Snapshot 加载、与 WAL 记录 S 边界校验、增量 Replay 首条严格 S+1、无 Snapshot 走 Genesis+Full Replay、恢复后游标等式断言）；
  - 未实现“Snapshot 规范建议加载”与“Snapshot+Incremental vs Full Replay 逐字段比较”验证模式。
- **快照持久化**：`CXS3` 编解码与原子保存/加载实现完整度较高，但不接 Engine；无生命周期锁；无故障注入/目录 fsync 失败 UNKNOWN 状态标记；临时文件崩溃残留会被 `OpenStrict` 的目录白名单识别为 `ErrUnexpectedDataDirEntry`（fail-closed，但可能造成启动需人工清理——见 §8.2 R-09）。
- **失败处理语义差异**：
  - WAL 层：写失败/fsync 失败置 `failed` 后后续 `ensureWritable` 返回 `ErrUnusable`；锁内 expected 错误不置 failed；严格扫描错误不写不截断。
  - Ledger 层：确定性错误，不改 `current`；`ErrResourceLimit` 不触发 fail-stop（只是拒绝该 Batch）。
  - Snapshot 层：`SaveSnapshotFile` 写路径失败清理临时文件；rename 后目录 fsync 失败返回错误；`LoadSnapshotFile` 拒绝旧/损坏/不一致并返回 typed error。
  - Engine 层：上述错误**尚未接入**任何 fail-stop/closed 状态机；当前在线错误语义仍为旧 Engine 语义。

### 5.4 错误类型摘要（已实现部分）

| 包 | 关键错误 | 来源 |
|---|---|---|
| `wal` | `ErrCorruptWAL`、`ErrLegacyWALFormat`、`ErrUnsupportedWALFormat`、`ErrLegacySnapshotFormat`、`ErrUnsupportedSnapshotFormat`、`ErrUnexpectedDataDirEntry`；既有 `ErrTruncatedRecord`/`ErrCRCMismatch`/`ErrSequence*`/`ErrPayloadTooLarge`/`ErrLocked`/`ErrWriteFailed`/`ErrSyncFailed` 等 | `wal/open_strict.go:11-18`、`wal/wal.go` |
| `ledger` | `ErrInvalidState`、`ErrNilState`、`ErrInvalidBatch`、`ErrUnsupportedCommand`、`ErrUnsupportedEvent`、`ErrInvalidIdempotency`、`ErrResourceLimit`、`ErrMarket`、`ErrInvalidOrder`、`ErrInvalidJournal`、`ErrInvalidReservation`、`ErrInvalidTransition`、`ErrAccountVersionMismatch` 等 | `ledger/state.go:12-25`、`ledger/idempotency.go:20`、`ledger/market.go:12` 等 |
| `ledger` Snapshot | `ErrSnapshotInvalidMagic`、`ErrSnapshotUnsupportedVersion`、`ErrSnapshotUnsupportedType`、`ErrSnapshotInvalidFlags`、`ErrSnapshotInvalidLength`、`ErrSnapshotTooLarge`、`ErrSnapshotCRCMismatch`、`ErrSnapshotInvalidPayload`、`ErrSnapshotInvalidState`、`ErrSnapshotLegacyFormat` | `ledger/snapshot.go:29-40` |

### 5.5 并发与一致性约束（当前状态）

- **WAL**：`AppendExpected` 在 `WAL.mu` 内串行化；`OpenStrict` 在 WAL fd 上持排他锁并校验 inode；两次 `OpenStrict` 并发打开同一 WAL 会因 flock 失败返回 `ErrLocked`（实现依赖既有 `acquireLock`，尚无 OpenStrict 并发打开测试）。**补充风险（独立审查 MAJOR-01）**：旧 `wal.Open` 锁 `<path>.lock` 文件，而 `OpenStrict` 锁 WAL 数据 fd 本身，两个入口使用不同锁对象；双轨并存时旧新入口可同时打开同一路径并绕过单写者约束，存在并发写/扫描/截断与数据损坏风险，须在设计中登记并整改（见 §8.2 R-13，双轨期间禁止同时启用两路径）。
- **Ledger**：`ApplyBatch` 与 `Clone` 为纯内存操作，无锁；Candidate 各字段由调用方独占；当前 `ApplyBatch` 内部对 `current` 只读、对 `working` 修改。
- **Snapshot**：`SaveSnapshotFile` 的文件写入是串行单线程流程，但无并发互斥；多调用方并发保存会有旧状态覆盖新状态的可能（无 `lifecycleMu`/线性化顺序），且临时文件名随机但最终 rename 竞态取决于调用方；Engine 接入前不满足规格 §6.2。
- **Engine/HTTP**：完全未迁移，仍为 Stage 3.5 单写者旧实现；Stage 3.6 要求的请求并发、Close 与快照并发、HTTP cancel 并发、同 Key 并发屏障、SIGKILL 边界均未接入/未验证。

---

## 6. 与 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` 的逐项对照矩阵

状态定义：**符合** = 该规格子项在对应层已实现且行为/边界与规格一致；**部分符合** = 已实现主体但存在明确缺口/弱化；**未实现** = 代码中不存在；**偏差** = 实现与规格要求方向/约束不一致；**待审查** = 事实已列明但接受性需设计审查/用户裁定。

| 规格条目 | 规格要求摘要 | 当前实现证据 | 状态 | 说明 / 偏差与缺口 |
|---|---|---|---|---|
| §3.1 `ledger` Cursors | 字段、Genesis 初始化、每批推进、静态 Next*ID 不变量、溢出拒绝 | `ledger/cursor.go`、`ledger/batch_validation.go:291-395`、`ledger/state.go:214` | 符合 | 游标基础实现完整；Planner 未读 Cursors 另列 §5.1 |
| §3.1 `ledger` IdempotencyIndex | 键/记录、字段约束、Index 不变量、永久保留 | `ledger/idempotency.go`、`ledger/state.go:217`、`ledger/snapshot.go:627-649` | 部分符合 | 数据结构/校验/Apply 写入/快照保留完成；Engine Lookup、重放与并发协议未实现 |
| §3.1 `ledger` Snapshot DTO | CXS3 全量 DTO/严格 encode/decode/不变量 | `ledger/snapshot.go:301-1179`、`:2153-2480` | 部分符合 | 编解码与自校验较完整；缺 WAL 边界校验、增量/全量一致性、生命周期、Engine 接入 |
| §3.1 `ledger` ApplyBatch 接线 | 游标/幂等/结果一致性/容量/失败不修改输入 | `ledger/apply.go:12-82`、`ledger/batch_validation.go` | 符合 | 现有测试覆盖部分正反例；测试完整性另见 §8 |
| §3.1 Engine 替换状态 | `*ledger.StateStore`、`matching` 生成全部 Batch、AppendExpected 接入、fail-stop、只读查询 | `engine/` 未修改；`engine/persistence.go:16/49/98` | 未实现 | 在线仍为 `domain.StateStore` + `wal.Open` + 旧 Snapshot |
| §3.1 Snapshot/Recovery | 新 Snapshot 文件、启动 Snapshot+增量或 Full Replay、损坏/游标超尾阻断启动 | `ledger.LoadSnapshotFile`/`wal.OpenStrict` 无调用方；`engine/persistence.go:98-152` 仍旧逻辑 | 未实现 | 仅有孤立 API，无启动编排与阻断路径 |
| §3.1 HTTP/Server 适配 | `main.go`/`server.go` 新 Engine/精度；强制元数据；保持既有路由与响应结构 | `main.go:12/53/138-165`、`server.go` 未改 | 未实现 | 无 `accountId`/`clientOrderId`/`X-Account-ID`/幂等头校验与 400 |
| §3.1 最终验证 | FZ-01～FZ-11、Race、SIGKILL、确定性并发、固定种子模型 | 仅 `go test ./...`、`vet`、局部 race PASS；无 FZ/SIGKILL/模型测试 | 未实现 | 见 §8 |
| §3.1 旧路径退场 | 移除旧在线 Append/旧 Codec/过渡例外 | `wal/wal.go:71 Open`、`:145 Append(domain.EventBatch)`、`engine/persistence.go:49` | 未实现 | 旧路径仍是当前在线路径 |
| §4.1 Cursors 表：ID 消耗规则 | 按 5 类 ID 严格连续分配/推进；OrderRejected 仅 OrderID；CANCEL 沿用 OrderID；SimulatedCredit SourceID=CreditID；管理命令不消耗 ID | `ledger/batch_validation.go:291-395`、`ledger/order.go:496-524`、`ledger/apply.go:178-185` | 符合 | 与规格表一致（已有测试覆盖游标 continuity/advance 与 sourceId 校验；CANCEL 沿用 OrderID 通过事件+结果校验体现） |
| §4.1 PlacementSeq | 仅 OrderOpened 递增，Planner 只读赋值，Apply 校验推进 | `ledger/order.go:496-524`、`:165-170`、`ledger/snapshot.go:566/1131` | 部分符合 | Apply/Snapshot 符合；Planner 仍由输入给定 `OrderOpened` 事件字段、未显式读取 Cursors/LastPlacementSeq（`matching` 现有 `FirstEventSequence` 等由调用方传入） |
| §4.1 启动/提交前 WAL 等式 | `LastAppliedWALSequence == WAL.LastWALSequence()`；expected 双一致；运行期 fail-stop | 无 Engine 集成 | 未实现 | 无任何调用方断言 |
| §4.1 Snapshot 边界不变量 | S>=1 且等于 Cursors；S 对应真实 WAL 记录且前缀连续；增量首条=S+1 | `ledger/snapshot.go:995/1146` 仅自校验 S/Cursors；无 WAL 关联逻辑 | 部分符合 | S>=1 与 S==Cursors 符合；与 WAL 记录边界/前缀/增量的关联未实现 |
| §4.2 幂等字段/上限/永久保留 | 字段长度/字符集、Scope、永久保留、容量上限 | `ledger/idempotency.go`、`wal/codec.go:532/542/2217-2230`、`ledger/batch_validation.go:70-79` | 部分符合 | 核心字段与容量/永久语义符合；`clientOrderId` 约束缺失（仅 Planner）；Lookup/同 Key 返回原结果未实现 |
| §4.2 RequestHash 规范编码与向量 | 见规格 §4.2/§4.3 | `ledger/idempotency.go:76-189`、`ledger/idempotency_test.go:9-24` | 符合 | 实现与两个向量测试 PASS；其他 8 命令无固定向量测试（覆盖不足，但编码路径统一） |
| §4.2 Apply 幂等校验 | 字段/Union/序号/结果与事件匹配/新 Key 唯一/重复 Key 处理 | `ledger/batch_validation.go:80-289` | 部分符合 | 主要校验符合；对已有 Key 采取“一律拒绝”，未实现规格对 Replay/重放验证路径的“一致则通过或拒绝”区分（当前选择拒绝且无 Replay 路径） |
| §4.2 OriginalResponseSummary 映射 | 成功 200/OK；OrderRejected 400/REJECTED/原因；管理 200/OK | `matching/planner.go:280-286`、`ledger/batch_validation.go:150-182` | 符合 | Planner 与 Apply 双向校验一致 |
| §4.2 资源边界 | MaxIdempotencyEntries 属 Genesis；超限 `ErrResourceLimit`；Snapshot 64MiB；无清理 | `ledger/idempotency.go:284-303`、`ledger/batch_validation.go:77-79`、`ledger/snapshot.go:25/664` | 部分符合 | 容量与 64MiB 已实现；Genesis 配置来自可变参数/默认；Snapshot 与启动配置一致性只在调用方传入非零参数时检查 |
| §4.2 Snapshot 含 Index 与 Max | 全量保存/恢复/对比 | `ledger/snapshot.go:48-52/80/627-649/2153-2205` | 符合 | 编解码 round-trip 测试通过；无 Full Replay 对比路径 |
| §5.1 Engine 状态与查询快照 | `*ledger.StateStore`，查询不可变快照 | `engine/` 无改动 | 未实现 | 仍为 `domain.StateStore` |
| §5.1 管理/模拟入账/资金模式 Planner | 7 类非订单命令确定性生成 GLOBAL Batch | `matching/planner.go` 无对应函数 | 未实现 | 仅 `PlanLimit`/`PlanMarket`/`PlanCancel` |
| §5.1 幂等元数据契约 | Engine 构造并传入 CommandMeta；Planner 不伪造 Key/不填零 Hash/不硬编码 Summary | `matching/planner.go:240-315/334-340/786-788/827-830` | 偏差 | 已删 `plan-%d`/零 Hash/固定 summary 硬编码的大部分，但 Planner **在零 Hash 时自行回填**，未强制由 Engine 传入；不校验传入 Hash 与字段一致；无 Engine 调用方 |
| §5.1 订单输入契约 | `accountId`/`clientOrderId` 必填非零/非空；Cancel AccountID 非零且匹配；AccountID/ClientOrderID 入 RequestHash；clientOrderId 1..64 可见 ASCII | `matching/planner.go:99-160/813-845`、`ledger/idempotency.go:131-147` | 部分符合 | Cancel AccountID 校验已实现；Planner 校验 clientOrderId；**wal Codec 与 ledger Apply 未校验 clientOrderId 字符集/长度**（仅要求非空 string） |
| §5.1 HTTP 元数据传递 | POST body `accountId`/`clientOrderId`；DELETE `X-Account-ID`；强制 `Idempotency-Key`/`X-Client-ID`/`X-Request-ID`；缺失/非法 400 | `main.go`/`server.go` 未改 | 未实现 | 无新请求解析/校验 |
| §5.1 结果与响应不变量 | `Reply` 返回序号/OrderID/ManagementResult/IdempotentReplay；Apply 逐项断言 | `ledger/batch_validation.go:86-289` 已断言结果与事件；`engine/` Reply 未扩展 | 部分符合 | Ledger 层结果断言符合；Engine Reply 未实现 |
| §5.1 10 种 CommandType Engine API | 内部命令类型与处理分支（管理命令不新增 HTTP） | `engine/` 未改 | 未实现 | 仅旧命令 |
| §5.1 MarketBinding 权威性 | 不可变 Genesis 配置；WAL 不含市场创建/修改事件；启动配置比对 | `ledger/idempotency.go:213-282`；`wal` 无市场管理事件（既有 schema） | 部分符合 | Genesis/哈希/结构校验已实现；无 Engine 启动比对，无“WAL 中市场事件拒绝”的启动测试；`AddMarket` 发布后未禁止 |
| §5.1 Genesis 初始化与不变量拆分 | `NewGenesisState` 构造空状态；结构校验与运行时资产校验拆分 | `ledger/idempotency.go:213-260`、`ledger/order.go:147-158`、`ledger/order.go:443/764` | 部分符合 | 主体符合；`NewGenesisState` 可变参数默认值、零市场与 Snapshot 非空市场约束不完全一致；`AddMarket` 未限 Genesis |
| §5.1 移除 3.4 兼容分支 | 删除 `isLegacyReservationBatch`/`applyReservationBatch`；Replay 旧载体拒绝；旧测试更新 | `ledger/apply.go` 已删函数；`ledger/apply_test.go:668`、`ledger/reservation_test.go:10`、`ledger/apply_test.go` diff | 部分符合 | 代码分支已删；拒绝测试因缺幂等信封提前失败，未证明真实事件路径拒绝（测试弱） |
| §5.2 Commit 协议 | 单写者 Lookup→Planner→Apply→AppendExpected→核对→发布；失败 fail-stop | 无 Engine 集成；WAL/ledger 仅提供 API | 未实现 | 见 §5.2 对照表 |
| §5.2 Candidate 所有权 | 深拷贝/写时复制；查询只读；`AddMarket` 发布后禁止；Clone 深拷贝幂等嵌套指针 | `ledger/state.go:104-193`、`ledger/cursor.go:132-217`、`ledger/apply.go:12-82` | 部分符合 | Apply/Clone 深拷贝符合；无查询快照/发布只读/AddMarket 限制；无 Engine Candidate 发布路径 |
| §5.2 旧 Append/旧 Codec 移除或隔离 | 在线/启动路径不得调用；不得新增调用方；旧 Open 截断不用于严格路径 | `wal/wal.go:71/145`；`engine/persistence.go:49` | 未实现 | 旧路径仍是当前唯一在线路径；OpenStrict 不使用 truncate 路径但未替换旧路径 |
| §5.3 HTTP/Server | 新 Engine、实例精度、既有路由/响应兼容、强制元数据、幂等重放、Close/cancel 并发 | `main.go`/`server.go`/`engine` 未改 | 未实现 | 全部待做 |
| §5.4 配置哈希向量 | binding 与单市场 `MarketsConfigHash` 固定值 | `ledger/idempotency_test.go:26-57`（实际断言） | 符合 | 两个向量测试 PASS；NewGenesisState Control.ConfigHash 断言 PASS |
| §6.1 Snapshot 内容/格式 | 16B CXS3 头、64MiB、严格 JSON、固定 DTO 字段表、排序/空数组、旧 CXSN/CXS3 不兼容 | `ledger/snapshot.go:20-1179/2489-2527` | 部分符合 | 格式与往返/拒绝测试较完整；`expectedMarkets`/`expectedMax` 可选跳过；无 WAL 记录 S 校验；`strictDecodeJSON` 未验证对象键顺序（仅编码确定） |
| §6.1 恢复静态校验 | S==Cursors>=1；S 对应 WAL 记录 S 的 Command/末尾 Event；Cursor 静态不变量；genesis/control configHash；Invariants | `ledger/snapshot.go:976-1178`、`ledger/cursor.go` | 部分符合 | S==Cursors/静态不变量/configHash 符合；WAL 记录 S 对应校验未实现 |
| §6.1 Snapshot+增量 vs Full Replay 对比 | 正式启动不做，但测试/验收必做 | 无相关测试/API | 未实现 | 无对比逻辑 |
| §6.2 原子保存 | 临时→write→fsync→close→rename→dir fsync；失败清理；临时文件不影响旧 Snapshot | `ledger/snapshot.go:2531-2574`、`ledger/snapshot_test.go:183-204` | 部分符合 | 主流程与成功无残留测试通过；无故障注入测试、无目录 fsync 失败 UNKNOWN 处理；崩溃残留临时文件会触发 OpenStrict 白名单拒绝 |
| §6.2 Snapshot 生命周期锁 | `lifecycleMu`+`closing`；Save/Close 状态机；Close 等待进行中 Snapshot；替换旧 Close 断言 | 无 `lifecycleMu`/`closing`；`engine/snapshot_stage236c_c9_test.go` 未改 | 未实现 | 全部待做；`SaveSnapshotFile` 不自带锁 |
| §6.3 严格 WAL 打开 | 唯一入口 `OpenStrict`；目录只读预检；同 fd 锁+扫描+追加；残尾不截断；错误分类；非破坏 | `wal/open_strict.go`、`wal/wal.go:526-629`、`wal/open_strict_test.go` | 部分符合 | 主体实现较好；非唯一入口（engine 仍 `wal.Open`）；Snapshot 完整校验未在持锁时执行；测试覆盖仅 2 个用例（缺旧 WAL/不支持格式/CRC/并发打开/inode 变化/空文件/锁错误等） |
| §6.3 恢复步骤 1-7 | Snapshot 加载+边界校验、Genesis+Full Replay、增量严格 S+1、任一步失败阻断、恢复后等式、对比可选 | 无 Engine/Recovery 编排；仅存在孤立函数 | 未实现 | 无调用方 |
| §6.4 旧数据 ADR-022 | 不迁移/不兼容；旧格式识别并拒绝；原文件字节/目录不变；全新目录初始化 | `wal/open_strict.go:40-55/159-183`、`open_strict_test.go:69-126`；ADR-022 文档已冻结 | 部分符合 | OpenStrict 侧实现了旧 magic/未知目录条目/残尾不截断及目录不变测试；旧 `engine` 路径仍读 `CXSN`（`engine/snapshot.go`），旧 `wal.Open` 仍可截断；缺旧 WAL/旧 Snapshot 全量启动拒绝测试 |
| §7.1 基线命令 | `go test ./...`、`-count=1`、`-race`、`vet`、`git diff --check` | 本轮实际执行见 §7.4；独立审查 D3 补充执行全量 race PASS | 部分符合 | Designer 轮已执行并 PASS（全量 race 未在 D2 轮执行，独立审查 D3 已补充执行 PASS）；无 FZ 专项 |
| §7.2 专项测试 | WAL/Candidate/发布、幂等并发、Snapshot/生命周期/故障注入、旧数据、并发/SIGKILL/模型 | 见 §8 | 未实现 | 绝大多数 NOT COVERED |
| §7.3 FZ-01～FZ-11 | 每项可执行测试名、命令、输出、Commit、故障边界；禁止以整体测试替代 | 无 `TestStage36FZ*`；`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` FZ 表仍 NOT COVERED | 未实现 | 全部 NOT COVERED；详见 §7.2 |
| §8 文件清单 | 指定文件动作（含 `ledger/market.go`、`engine/*`、`main.go`、`server.go`、`wal/schema.go` 等） | 实际改动文件见 `git status` | 偏差/待审查 | 规格清单外修改：`CHANGELOG.md`、`AGENTS.md`、`Makefile`、删除 `orderbook/`、`docs/*`（部分为规格/治理同步需要但需审查）；清单内 `ledger/market.go` 未改而功能放在 `ledger/idempotency.go`；`engine`/`main.go`/`server.go` 完全未改 |
| §9 风险控制 | 各风险的控制措施 | 见 §5/§9 | 部分符合 | 已实现控制：Apply 纯函数/Candidate 深拷贝、AppendExpected 锁内 expected、严格 WAL 扫描、Snapshot 严格解码、配置哈希不变量、请求哈希向量；未实现控制：Engine 串行化、fail-stop、生命周期锁、恢复编排、旧路径退场、FZ 证据 |
| §11 ADR-022 | 不迁移/不兼容恢复，旧目录不初始化，新版自身持久化与恢复验收必做 | ADR-022 文档已改；OpenStrict 部分；Snapshot/Replay 无集成 | 部分符合 | 文档与 OpenStrict 预检符合；旧路径仍在线使“Stage 3.6 新架构使用全新数据目录”尚未成为运行现实；新架构自身持久化/恢复尚未端到端验收 |

---

## 7. 测试设计对照（现有资产、覆盖与缺口）

### 7.1 现有相关测试资产（实际存在）

| 测试文件 | 测试函数（节选/全部相关） | 覆盖内容 | 证据标签 |
|---|---|---|---|
| `wal/open_strict_test.go` | `TestOpenStrictFreshAndReopen`、`TestOpenStrictRejectsWithoutModifyingDirectory`（子用例 `unexpected_directory_entry`/`legacy_snapshot_no_side_effects`/`corrupt_tail_not_truncated`） | 全新 WAL 创建/追加/重开；未知目录条目拒绝且目录不变；CXSN snapshot 拒绝且无副作用；残尾拒绝且不截断 | 本轮 `go test` PASS |
| `wal/codec_test.go` | `TestDecodeStrictEventBatchRejectsInvalid`、`TestEncodeStrictEventBatchRejectsInvalidDTO`、`TestStrictBatchJSONFixture`、`TestStrictResultUnionAllKindsRoundTrip` 等（既有 + 本轮约束扩展） | 严格 Codec 单 schema/字段/Result Union/标识字段约束（现有测试主要验证既有字段；新增可见 ASCII 约束缺少专门新用例，见 §7.2） | 本轮 `go test` PASS |
| `wal/append_expected_test.go`（基线） | 既有 `AppendExpected` 并发/expected 校验测试 | WAL 层 expected 锁内校验、并发单赢家、失败不写入（非 Engine 发布路径） | 本轮 `go test` PASS（未新增 Stage 3.6 改动） |
| `ledger/idempotency_test.go` | `TestRequestHashVectors`、`TestMarketsConfigHashVectorsAndGenesis`、`TestCursorValidation` | §4.3 两 RequestHash 向量；§5.4 Markets/ConfigHash 向量与 Genesis 默认值/Control 哈希/空状态；Cursors 静态不变量正反例 | 本轮 PASS |
| `ledger/batch_validation_test.go` | `TestApplyBatchCursorContinuityAndAdvance`、`TestApplyBatchIdempotencyIndexPersistenceAndLimit`、`TestApplyBatchResultValidationAndFieldLimits`、`TestApplyBatchSimulatedCreditSourceIDMustEqualCreditID` | WAL/Command/Event 游标连续性拒绝、管理命令不改 Next*ID；Index 持久化、重复 Key 拒绝、容量超限 `ErrResourceLimit`；ResponseSummary/ManagementResult/RequestID/key/clientId 拒绝；SourceID==CreditID | 本轮 PASS |
| `ledger/snapshot_test.go` | `TestSnapshotCXS3RoundTripAndDeterminism`、`TestSnapshotCXS3Rejections`、`TestSaveAndLoadSnapshotFile`、`TestSnapshotRejectsGenesisWithoutWALSequence`、`TestNewGenesisStateValidateInvariants`、`TestFundsModeConfigHashMustMatchGenesis` | CXS3 编码确定性/round-trip 深相等；旧 CXSN/尾字节/CRC/市场精度不一致/maxEntries 不一致/未知字段/尾随 token/重复 key/缺字段/浮点/`null` 数组/零 S 拒绝；原子保存加载无临时残留；Genesis 不变量与 0 上限/非法市场拒绝；FundsMode configHash 不一致拒绝 | 本轮 PASS |
| `ledger/apply_test.go`（修改） | `TestApplyBatchAccountCreated`、`...AccountStatusChanged`、`...AssetLifecycle`、`...SystemControl`、`...ValidationErrors`、`...SimulatedCredit*`、`TestLegacyTwoEventReservationBatchRejected` 等 | 既有管理/模拟入账 Apply + 本轮幂等结果断言适配；旧兼容载体拒绝（但测试构造缺幂等信封，未触达事件分支） | 本轮 PASS（含测试弱点） |
| `ledger/journal_test.go`、`reservation_test.go`、`state_test.go`（修改） | `TestIndependentLedgerReference`、`TestJournalFieldsAndTemplateValidation`、`TestLegacyReservationApplyPathRemoved`、`TestReservationSourceKeysIncludeReservationID`、`TestNewStateStoreAndClone`、`TestValidateInvariantsRejectsInvalidState` | 既有 Ledger Reference/模板校验/Clone/不变量适配新字段；旧路径删减后的来源键单测；游标字段导致测试夹具调整 | 本轮 PASS |
| `matching/planner_test.go`（修改） | `TestLimitRestingAndCancelFlow`、`TestLimitCrossingSettlementPriceImprovement`、`TestMarketOrderRejectAndFill`、`TestLimitPricePriorityAndFIFO`、`TestPlanRejectsSelfTradeAndInsufficientFunds`、`TestLimitSellAgainstMakerBid`、`TestMarketSellAgainstMakerBid` | 既有撮合规划流程适配真实幂等元数据与新 Genesis/Control hash；测试辅助 `normalizePlaceInput`/`normalizeCancelInput` 会自动填充元数据并把 `RequestHash` 清零，未专门断言调用方传入元数据、伪造 Hash 或缺失元数据拒绝 | 本轮 PASS（覆盖范围有限） |

### 7.2 按规格 FZ 矩阵的验收状态（严禁把局部单测等同 FZ PASS）

| FZ | 目标测试名（规格 §7.3） | 当前是否有对应测试/证据 | 当前状态 | 说明 |
|---|---|---|---|---|
| FZ-01 单一 schema 严格 Codec | `TestStage36FZ01StrictSchemaCodecRoundTrip`、`TestStage36FZ01OldOnlinePathUnreachable`、`TestStage36FZ01IdentifierLimitsRejected` | 无这些目标测试；既有 `wal/codec_test.go` 覆盖部分严格 Codec；旧路径仍在线 | **NOT COVERED** | 缺标识字段上限专门拒绝用例（`requestId`/`idempotencyKey`/`clientId`/`key` 新约束无新测试；`clientOrderId` 未校验）；旧路径不可达性不成立 |
| FZ-02 幂等永久保留 | `TestStage36FZ02IdempotencyRetentionPermanent`、`...SurvivesSnapshotReplayRestart` | 无目标测试；`ledger/batch_validation_test.go`/`snapshot_test.go` 局部涉及 Index 持久化与快照保留 | **NOT COVERED** | 无“无过期过滤/无清理路径”专项断言；无 Snapshot/Replay/重启路径（Engine 未迁移） |
| FZ-03 Command/Scope | `TestStage36FZ03CommandScopeMatrix`、`...RejectUnknownCommandScope`、`...RequestHashVectors` | 无目标测试；`TestRequestHashVectors` 已覆盖 V1/V2；`ledger` 字段校验覆盖部分 Scope/ResultKind；10 命令矩阵未见 | **NOT COVERED** | 仅 V1/V2 向量 PASS；缺 10 命令完整矩阵与未知 Scope 拒绝专项（代码 `validCommandType` 存在但无对应 FZ 证据） |
| FZ-04 Result Union | `TestStage36FZ04ResultUnionValidation`、`TestStage36FZ04ResultSequenceHashMatch` | 无目标测试；既有 `wal/codec_test.go` Result Union 单测 + `batch_validation_test.go` 部分管理结果/Summary 校验 | **NOT COVERED** | 无 FZ 级别全 Union/字段/事件匹配完整覆盖证据 |
| FZ-05 Envelope Scope | `TestStage36FZ05EnvelopeScopeIsolation`、`TestStage36FZ05IdempotencyScopeIndependent` | 既有 `wal/codec_test.go` `TestValidateStrictEventScope` 等；无 Stage 3.6 新 FZ 测试 | **NOT COVERED** | 局部既有单测不能替代 FZ 验收 |
| FZ-06 模拟入账 | `TestStage36FZ06SimulatedCreditNoReservation`、`...RejectForgedReservationEntry` | 既有 `ledger/apply_test.go` 模拟入账正反例 + 本轮 `SourceID==CreditID` 测试；无 FZ 目标测试 | **NOT COVERED** | 需独立 FZ 测试名与证据；伪造 ReservationEntry 拒绝路径待补 |
| FZ-07 Funding CREATED | `TestStage36FZ07FundingCreatedUniqueAndBalanced` 等 | 既有 Stage 3.5 `order`/`planner` 测试间接覆盖；无 Stage 3.6 FZ 目标测试 | **NOT COVERED** | — |
| FZ-08 零值 | `TestStage36FZ08*` | 无目标测试 | **NOT COVERED** | — |
| FZ-09 Funded Order | `TestStage36FZ09*` | 既有 Stage 3.5 测试覆盖部分；无 FZ 目标测试 | **NOT COVERED** | — |
| FZ-10 AppendExpected | `TestStage36FZ10*` | 既有 `wal/append_expected_test.go` 覆盖 WAL 层 expected 并发；无 `FailedAppendNoPublish`/`PublishSameCandidate`（Engine 未迁移） | **NOT COVERED** | 不能以 WAL 层单测冒充 Engine fail-stop/发布证据 |
| FZ-11 来源唯一键 | `TestStage36FZ11SourceTypeUniqueness`、`...IncludesReservationID` | `ledger/reservation_test.go` 有 `TestReservationSourceKeysIncludeReservationID`；无 FZ 目标测试 | **NOT COVERED** | 局部单测非 FZ 验收证据 |

### 7.3 其他测试缺口（按规格 §7.2 对照）

- **WAL OpenStrict 专项不足**：现有仅覆盖 fresh+reopen、未知目录条目、CXSN snapshot、残尾 CRC/不截断；未覆盖：
  - 旧 WAL payload schema/旧事件类型 → `ErrLegacyWALFormat`；
  - 不支持 magic/version/recordType/flags → `ErrUnsupportedWALFormat`；
  - 完整帧 CRC 损坏、序号缺口/重复/乱序（除残尾外）→ `ErrCorruptWAL`；
  - 旧 CXSN 与现有 WAL 组合、未知 Snapshot magic（非 CXS3/CXSN）→ `ErrUnsupportedSnapshotFormat`；
  - 并发打开同一 WAL（TOCTOU / inode 替换 / flock 竞争）；不存在目录/空目录/仅有 `.lock` 等目录状态；
  - 失败路径断言原文件 SHA-256 与目录列表逐字节不变（现有测试只比较字符串内容与条目数，未做 SHA-256；部分路径只验证单文件）。
- **Codec 新增约束缺测试**：`wal/codec_test.go` 未新增针对 `requestId`/`idempotencyKey`/`clientId`/`key` 长度与可见 ASCII 的正反用例；`clientOrderId` 约束完全无 Codec/Apply 测试。
- **Snapshot 缺口**：
  - 无导出字段/所有 DTO 字段逐一 round-trip 断言（仅整个 StateStore `DeepEqual` 经一个较全状态，但缺少大量边界值如空集合全 `[]`、极大 u64、负 int64 等）；
  - 无 `expectedMarkets=nil`/`expectedMax=0` 行为测试（当前会跳过检查）；无“传入启动配置不匹配拒绝”的 Engine 场景；
  - 无 WAL 记录边界 S/增量首条 S+1/游标超尾/前缀缺口/快照游标与 Cursors 字段不一致等恢复联动测试；
  - 无 `SaveSnapshotFile` 故障注入（临时文件创建/写/Sync/Close/Rename/目录 fsync 失败，旧 Snapshot 保留）；无 Close 与 Snapshot 并发/线性化/`lifecycleMu` 测试；无多 Snapshot 顺序测试；无 fsync 目录失败 UNKNOWN 语义测试；
  - 无 Snapshot+Incremental 与 Full Replay 深相等测试；
  - 无 `OrderRejected`/管理类结果在 snapshot 中的分支覆盖专项（仅 `TestSnapshotCXS3RoundTrip...` 中 CreateAccount 一条 Index 记录）。
- **Engine/HTTP/Recovery/故障注入**：无任何测试（代码未迁移）。
- **并发与子进程**：无 Stage 3.6 同 Key 并发屏障、Submit/查询写入/Snapshot 并发、HTTP cancel/已入队、WAL Close、SIGKILL 子进程边界、固定种子随机模型与独立 Reference 测试。
- **测试结果分类**：以上缺口统一为 `NOT COVERED` / `UNKNOWN`，不得以 `go test ./...` 整体通过替代。

### 7.4 本轮实际执行命令与结果（Designer 只读复跑）

在 `/data/workspace/crypt-exchange`（分支 `stage3-design`，HEAD `dde668f...`，未提交工作区）执行：

| 命令 | 实际结果 | 备注 |
|---|---|---|
| `go test -count=1 ./...` | 全部包 PASS：根、domain、engine、ledger、matching、wal | 未使用缓存；未包含 FZ/SIGKILL/故障注入 |
| `go vet ./...` | PASS（无输出） | — |
| `git diff --check` | PASS（无输出） | — |
| `go test -race -count=1 ./ledger/ ./matching/ ./wal/` | 三个包 PASS | 未对根/domain/engine 跑 race |
| `go test -cover ./ledger/ ./matching/ ./wal/` | `ledger` 50.3%、`matching` 79.0%、`wal` 73.8% | 仅观察值；与 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md` 记录的旧覆盖数值（54.5%/79.9%）不同，属文档陈旧，不作为验收门槛 |

**未执行且不声称执行**：`go test -race -count=1 ./...`（全量 race）、任何 FZ-01～FZ-11 目标测试（不存在）、SIGKILL/子进程崩溃测试、故障注入测试、真实断电测试、`go test` 之外的人工审查、Commit/Push。更早 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` 记载的 `go test ./...`/`go vet ./...`/更早 race 结果作为历史记录引用，不冒充本轮命令。

---

## 8. 关键风险、已知缺陷与流程偏离影响

> 以下风险按“对 Stage 3.6 验收/设计审查的影响”排列。标注「阻断」者表示在解决前不应把 Stage 3.6 视为完成或提交验收；不表示 designer 已修改代码。

### 8.1 阻断项（Blocking for Stage 3.6 acceptance）

| ID | 风险/缺陷 | 代码/文档证据 | 影响与建议 |
|---|---|---|---|
| B-01 | **Engine/HTTP/Recovery 完全未迁移，Stage 3.6 核心目标未达成**：在线仍是 `domain.StateStore` + 旧 `wal.Open` + 旧 `Append(domain.EventBatch)` + 旧 `CXSN` Snapshot；`OpenStrict`/`LoadSnapshotFile`/`ApplyBatch` 无生产调用方；无单写者幂等 Lookup、无 `AppendExpected` 接线、无发布/fail-stop、无启动恢复 | `engine/persistence.go:16/49/98-152`、`engine/engine.go`、`main.go`、`server.go`、`grep` 无调用方 | 当前不能宣称 Stage 3.6 完成；旧路径与新路径双轨并存违反规格 §5.2/§6.3/§6.4。需在用户明确实施授权下完成 Engine/HTTP/Recovery 集成 |
| B-02 | **幂等核心运行时语义缺失**：无 Lookup/冲突判断/原结果重放/`IdempotentReplay`；`ApplyBatch` 对已有 Key 一律拒绝，无法实现“同 Key/Hash 返回原结果不写 WAL”；无并发同 Key 只 1 条 WAL/1 次 Apply | `ledger/batch_validation.go:70-79`、`engine/` 未改、规格 §4.2/§5.2 | 阻断幂等 FZ-02/03/04 与 Engine 并发验收；当前只能验证离线 Index/字段不变量 |
| B-03 | **启动恢复/严格打开未成为唯一路径**：`OpenStrict` 不是唯一入口；旧 `wal.Open` 截断路径仍被 Engine 调用；Snapshot 仅 magic 检查、无 WAL 记录 S 边界/增量 S+1/前缀连续性/Full Replay 对比；无损坏/超尾阻断启动的真实路径 | `wal/open_strict.go:30`、`engine/persistence.go:49`、`wal/wal.go:71/429`、`ledger/snapshot.go:2584`；无恢复编排代码 | 阻断 Recovery/ADR-022/崩溃恢复验收；存在旧格式数据被旧路径继续使用/截断的架构风险 |
| B-04 | **Snapshot 生命周期/Close 语义未实现且旧测试断言未重写**：无 `lifecycleMu`/`closing`；`SaveSnapshotFile` 无 published 状态捕获/并发线性化；`engine/snapshot_stage236c_c9_test.go` 仍保留旧 Close 语义；Close 与进行中 Snapshot 并发语义未满足规格 §6.2 | `ledger/snapshot.go:2531-2574`、`engine/` 无改动 | 阻断 Snapshot/Close 并发与快照覆盖风险验收 |
| B-05 | **FZ-01～FZ-11 与最终验证全部 NOT COVERED**：无目标测试名、无逐项证据、无 SIGKILL/故障注入/固定种子模型/并发屏障；`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` FZ 表仍 `NOT COVERED` | 全仓 `grep TestStage36\|FZ0\|FZ1` 无结果；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` | 阻断 Stage 3.6 验收；禁止以 `go test ./...` 替代 |
| B-06 | **管理/模拟入账/资金模式 Planner 与 10 类 Command Engine API 缺失** | `matching/planner.go` 仅 3 个规划函数；`engine/` 未改 | 阻断规格 §5.1 完整命令覆盖与 FZ-05/06 等 |

### 8.2 高/中风险与需整改项

| ID | 风险/缺陷 | 证据 | 级别/建议 |
|---|---|---|---|
| R-01 | **Planner 幂等元数据契约偏差**：零 `RequestHash` 时 Planner 自动计算而非拒绝；不校验调用方传入的非零 Hash 是否与命令字段匹配；Planner 不读取 `Cursors`，仍依赖输入显式 ID/序列；无 Engine 传入 `CommandMeta` 的统一入口 | `matching/planner.go:326-340/779-789/824-830`、`PlaceInput`/`CancelInput`、规格 §5.1/§5.2 | 整改：Engine 集成时由 Engine 构造并校验元数据；Planner 应拒绝零 Hash 或明确由谁计算（需设计审查裁定）。否则存在伪造/不一致 Hash 进入 WAL 的风险 |
| R-02 | **`clientOrderId` 约束不一致**：规格 §5.1/§7.2 要求非空 1..64 可见 ASCII；当前只有 Planner 校验（`ValidVisibleASCII(in.ClientOrderID,64)`），`wal/codec.go` 只检查 `strictStringField(fields,"clientOrderId")`（允许空/超长/非法字符），`ledger` Apply 只检查非空，未检查字符集/长度 | `matching/planner.go:329/782`、`wal/codec.go:990/1131/1194/1311`、`ledger/order.go:434/476` 等 | 整改：严格要求“严格 Codec 与 Apply 同步校验”，否则旧 WAL/直接构造 Batch/Replay 可引入非法 `clientOrderId`，FZ-01 不满足 |
| R-03 | **Snapshot 配置检查可被调用方跳过**：`DecodeSnapshotPayload`/`LoadSnapshotFile` 仅在 `expectedMarkets != nil` 与 `expectedMaxIdempotencyEntries != 0` 时校验启动配置；传 nil/0 即 fail-open；`OpenStrict` 只检查 Snapshot magic；无启动配置校验强制入口 | `ledger/snapshot.go:1159-1177`、`:2584-2593`、`wal/open_strict.go:159-183` | 整改：Recovery API 应强制要求 expected 配置（或显式 safe API），并与 WAL 记录 S 校验联动；记录为设计审查项 |
| R-04 | **Snapshot 与 WAL 边界/恢复联动缺失**：无 WAL 记录 S 的 Command/EventSequence 对比、无前缀缺口/游标超尾/增量首条 S+1 校验、无 Snapshot+Incremental vs Full Replay 比较 | `ledger/snapshot.go` 仅 S==Cursors；`engine` 未迁移 | 整改：实现恢复编排与测试（规格 §6.3/§7.2） |
| R-05 | **`AddMarket` 发布后仍可调用 / Genesis 不变量宽松**：`AddMarket` 仍是公开方法且要求资产已存在；状态不变量只做结构校验；`NewGenesisState` 允许零市场与默认上限参数；与“不可变 Genesis、发布后禁止 AddMarket、启动配置一致”目标不完全一致 | `ledger/market.go:105-121`、`ledger/idempotency.go:213-244`、`ledger/order.go:147-158` | 整改/待审查：限定 `AddMarket` 仅初始化阶段可用（或移除在线可见性）；统一 Genesis/Snapshot 市场非空与配置参数契约 |
| R-06 | **OpenStrict 分类/覆盖与副作用细节**：`classifyStrictScanError` 将未知错误/严格 payload 解码错误统一归入 `ErrLegacyWALFormat`，可能把“新格式严格 schema 非法”误报为“旧格式”（规格要求区分的错误分类需可验收）；现有 OpenStrict 测试未覆盖多数错误类型/并发/空文件；`OpenStrict` 创建新 WAL 后 acquireLock/syncDir 失败会留下已创建的 WAL 文件（未清理，非“拒绝路径原目录不变”）；Snapshot 只在 OpenStrict 预检 magic，未严格校验 | `wal/open_strict.go:65-97/185-197`、`open_strict_test.go` | 评审确认错误分类语义；补充失败路径无副作用/清理策略测试；Snapshot 校验整合 |
| R-07 | **测试弱点：旧 Reservation 分支拒绝测试未触达旧分支**：`TestLegacyTwoEventReservationBatchRejected` 与 `TestLegacyReservationApplyPathRemoved` 构造 Batch 缺少 `IdempotencyKey`/`IdempotencyResult`，在信封校验即失败；无法证明旧两事件载体被事件白名单/旧逻辑删除后正确拒绝 | `ledger/apply_test.go:668-722`、`ledger/reservation_test.go:10-46`、`ledger/apply.go:25-36` | 整改：补齐带完整幂等信封、合法 event sequence/AccountVersionChanges 的旧载体拒绝用例，并验证错误原因与状态不变 |
| R-08 | **Planner 测试辅助重置 RequestHash 并自动填充**：`normalizePlaceInput`/`normalizeCancelInput` 将 `RequestHash` 置零、自动补 ClientID/Key/ID/序列，导致现有 planner 测试只覆盖“零 Hash 回填”路径，未覆盖“传入元数据被保留”“Hash 与字段不一致拒绝/校验”“缺失元数据拒绝”“Cursors 只读分配” | `matching/planner_test.go:122-216` | 整改：增加显式元数据/非法元数据/非零 Hash 透传/篡改检测测试；待 Engine 接入后补并发/重放测试 |
| R-09 | **Snapshot 内存/崩溃残留运营风险**：`LoadSnapshotFile` 先 `os.ReadFile` 再判 64MiB，超大文件会先占内存；`SaveSnapshotFile` 崩溃残留 `.tmp-*` 文件会使下次 `OpenStrict` 返回 `ErrUnexpectedDataDirEntry`（fail-closed，但需人工清理，且规格未定义恢复清理策略）；rename 后目录 fsync 失败无显式 UNKNOWN 状态字段 | `ledger/snapshot.go:2539-2593`、`wal/open_strict.go:46-50` | 记录为运维/设计审查项；建议流式/先 stat 限额读取；明确崩溃残留临时文件处理规则与 fsync 失败状态报告方式 |
| R-10 | **回复/响应/HTTP 契约完全缺位**：无 `Reply` 扩展（WALSequence/CommandSequence/EventSequenceStart/End/OrderID/ManagementResult/IdempotentReplay/OriginalResponseSummary）；无 HTTP 400 前置拒绝；无 `X-Account-ID`/`X-Client-ID`/`X-Request-ID`/`Idempotency-Key` 处理 | `engine/engine.go`/`execution.go` 未改；`main.go`/`server.go` 未改；规格 §5.1/§5.3 | 整改/未实现（同 B-01/B-06） |
| R-11 | **错误码/阶段状态措辞与文档不一致**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md` 顶部与状态表声称“Apply 游标/幂等接线尚未完成/未完成”，但同文件 §5/§6/§9 与 CHANGELOG 又说已完成；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` 记述未跟踪 10 项（实际现为 11 项含清单自身，属时点差异）；文档中覆盖率仍写旧值 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md:4/47/134/215`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md:16`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md:140` 与本轮 coverage 输出 | 需 Maintainer/用户决定是否统一文档叙述；不影响代码事实，但影响审查可读性与证据口径 |
| R-12 | **`StateStore.validateInvariants` 对市场资产存在性的放宽需确认**：结构校验拆分后，状态中 `Markets` 引用不存在/停用资产时 `validateInvariants` 可仍通过（Genesis 空资产设计允许）；需确认 Snapshot 加载/Replay 在资产缺失/停用情况下不会被接受用于新交易，且历史资产停用仅影响新交易 | `ledger/order.go:147-158`、`ledger/market.go:45-65`、`ledger/order.go:443/764`、`ledger/apply.go:198-205` | 评审确认“静态不变量”与“运行时 ACTIVE 校验”边界；补针对停用/缺失资产订单/模拟入账拒绝测试 |
| R-13 | **新旧 WAL 排他锁目标不一致（独立审查 MAJOR-01，D2 补录）**：旧 `wal.Open` 锁 `<path>.lock` 文件，新 `wal.OpenStrict` 锁 WAL 数据 fd 本身；两入口同时打开同一路径可在不同锁对象上同时成功，`OpenStrict` 仅允许目录存在 `.lock` 条目而不获取该锁 | `wal/wal.go:79-93,108-121`、`wal/open_strict.go:46-50,113`、`wal/lock_unix.go:14-29`；独立审查报告 MAJOR-01 | 双轨并存期间可能绕过单写者约束，造成并发写/扫描/截断或数据损坏；属于安全/正确性风险，整改前不得让新旧路径并行处理同一数据目录 | 统一锁目标（例如严格路径同样锁 `.lock` 或明确禁止旧入口/检测 `.lock`），补并发打开测试；切换前确保旧在线路径不可再用；本轮仅补录设计风险，待后续整改授权 |

### 8.3 流程偏离影响与范围越界（需独立审查/用户裁定）

1. **已发生的流程偏离**（Manifest §1）：实施前无独立设计文档/设计审查/分阶段事前授权；本文只是事后补写，不能追授合法性。当前工作区不得被视为已验收或可自动提交。
2. **文件范围偏差**（相对规格 §8 文件清单与 §3.2 约束）：
   - 规格 §3.2 明确“不修改 `CHANGELOG.md`（除非单独授权）”，但工作区 `CHANGELOG.md` 已修改；是否有单独授权：`UNKNOWN`；
   - 规格 §8 未列出 `AGENTS.md`、`Makefile`、`orderbook/` 删除、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` 新增、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md` 等治理/清理改动；`README.md` 未改（符合范围外约束）；
   - 规格 §8 预期 `ledger/market.go` 承载 Genesis/Market 校验变更，实际新增逻辑位于 `ledger/idempotency.go`（文件放置偏差，功能已实现）；
   - 规格 §8 预期 `engine/*`、`main.go`、`server.go`、`wal/schema.go` 等变更：`engine/*`、`main.go`、`server.go`、`wal/schema.go` 未改（功能未实现，非仅放置偏差）；
   - 规格 §8 预期 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` 为既有输入，但它是未跟踪新增文件（属补救阶段产物）；流程时间线不可考。
3. **流程影响**：当前所有 Stage 3.6 改动都在工作区未提交状态；任何回退/保留/整改都可能影响现有 Stage 3.1-3.5 已验收基线（尤其 `ledger` 状态结构、测试夹具、Control.ConfigHash 初始化变更）。因尚未 Commit，回退边界清晰但必须由用户明确决定，不能由 agent 自行执行 Git 操作。

---

## 9. 验收标准

### 9.1 本文档（D2）的验收标准

- [x] 文件实际存在且可读：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`；
- [x] 显著标注 `RETROSPECTIVE DESIGN` 与非事前设计声明；
- [x] 包含任务 ID/版本、补写原因、依据实现与缺失流程产物、输入 Git 版本；
- [x] 覆盖目标/非目标/范围、当前架构与模块职责、数据结构与不变量、状态转换/提交/恢复/错误/并发、与规格逐项矩阵、测试设计对照、风险/偏差/整改项、验收标准、回滚/整改边界与建议、交付清单与证据索引；
- [x] 所有已实现/未实现/风险结论均有源码、测试或文档依据；未把未实现项写成已完成；未虚构测试/审查/授权结果；
- [ ] 独立设计审查（D3）通过（未完成，依赖 Reviewer agent）；
- [ ] 用户对现有实现处理方式作出决定（D4）（未完成）。

### 9.2 Stage 3.6 当前实现的验收状态

**当前结论：不通过 / 未到验收阶段（IN_REVIEW, USER_DECISION_PENDING）。**

当前仅可确认：

- 局部低层能力存在且可编译、既有测试与新增单元测试通过（见 §7.4）；
- 仍存在 B-01～B-06 阻断项与 R-01～R-12 整改/审查项；
- 无 FZ-01～FZ-11 逐项验收证据；
- 无独立设计审查/实施审查/用户最终验收/Commit。

后续若继续实施，建议至少满足以下验收条件（需用户明确授权，且不构成本文自动授权）：

1. B-01～B-06 全部关闭：Engine/HTTP/Recovery 完成迁移；旧在线路径/旧 Codec/旧 Open 截断/旧 `CXSN` 不再可达；幂等 Lookup/重放/并发单写者与 fail-stop 落地；Snapshot 生命周期/Close 语义按规格实现；管理命令 Planner 与 10 类 Command 内部 API 完成；FZ-01～FZ-11 目标测试按 §7.3 名称落位并逐项记录测试名、命令、输出、提交与故障边界；
2. R-01～R-12 经设计审查确认关闭或有用户接受的书面决定（尤其 `clientOrderId` 同步校验、Snapshot expected 配置强制、Planner 元数据来源、旧 Reservation 拒绝测试补正、文档/范围偏差处理）；
3. 基线命令全部在最终代码上实际执行并记录：`go test ./...`、`go test -count=1 ./...`、`go test -race ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`git diff --check`，以及 SIGKILL/模型测试等（区分真实 syscall 与接口注入，真实断电保持 UNKNOWN）；
4. 文档同步无矛盾（修正 `IMPLEMENTATION_STATUS` 记录矛盾等），范围外文件改动获得用户确认或回退；
5. 按用户决定完成后续实施审查/验收/Commit（另行授权）。

---

## 10. 后续整改 / 回滚边界与建议（建议 ≠ 用户决定）

### 10.1 用户需作出的决定（Manifest D4）

对当前未提交的 Stage 3.6 工作区，用户需明确选择并记录（由 Maintainer 写入状态记录）：

- **保留并继续整改**：保留现有低层实现作为 WIP；明确后续实施范围/授权，要求先关闭阻断项与整改项后再进入实施审查/验收；不得当前就 Commit/验收；
- **有条件保留 + 先整改再决定**：先针对 R-01～R-10 中影响范围/正确性的项目整改（如 `clientOrderId` 校验、Snapshot fail-open、测试补正、范围外文件处理），再决定是否继续；
- **回退**：放弃/回退部分或全部未提交改动，并在保留权威规格/治理记录的前提下重新按流程执行（Design → 交接 → Design Review → 用户授权 → Implementation → Independent Review → 验收）。

### 10.2 Designer 建议（仅供参考，不是决定）

1. **不建议**在 B-01～B-06 关闭前把 Stage 3.6 标记完成、Commit 为“Stage 3.6 完成”或进行验收；
2. 建议优先处理“安全/正确性相关”的 R 项：R-02（`clientOrderId` 与严格 Codec/Apply 一致性）、R-03（Snapshot expected 配置强制校验）、R-01（Planner 元数据契约）、R-07/R-08（测试真实触达被删分支/元数据路径）、R-05（`AddMarket` 生命周期）；
3. 建议对范围外改动（`CHANGELOG.md`、`AGENTS.md`、`Makefile`、删除 `orderbook/`、`docs/*`）单独确认是否保留，或在后续授权中明确纳入范围；
4. 建议在继续 Engine 集成前先明确 Snapshot 崩溃残留临时文件与 fsync 目录失败的运维/状态语义（R-09），以及 `OpenStrict` 错误分类（R-06）是否满足验收口径；
5. 建议 Maintainer/用户统一 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md` 的当前叙述（R-11），避免审查时把“基础设施完成”误读为“Apply 接线未完成”或反之。

### 10.3 回滚边界说明（概念性，不执行任何 Git 操作）

- 所有 Stage 3.6 改动位于 `dde668f` 之上的**未提交工作区**（20 个已跟踪文件变更 + 11 个未跟踪文件）；没有 Stage 3.6 Commit，因此“回退代码”在技术上限于工作区，但会同时影响：
  - 新增规格/治理文档（未跟踪，若回退可能丢失当前规格与偏离记录）；
  - `ledger` 状态结构/测试夹具对 Stage 3.1-3.5 测试的适配（若只回退部分文件需谨慎）；
  - `Control.ConfigHash` 初始化语义变化（旧测试已适配）。
- Designer **未执行**任何破坏性/改写性 Git 操作；回退范围、保留文档与否、是否重新走流程均由用户决定并经 Maintainer 记录。

---

## 11. 交付清单与证据索引

### 11.1 本任务交付物

| ID | 交付物 | 路径 | 状态 |
|---|---|---|---|
| D2 | Stage 3.6 事后设计文档（`RETROSPECTIVE DESIGN`） | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`（本文件） | DELIVERED（待独立设计审查） |

> 说明：D3（独立设计审查报告）、D4（用户决定记录）、D5（整改/实施审查/验收）不在本任务范围；本任务未创建/修改其他文件。

### 11.2 代码/文档证据索引（关键位置）

**Git/工作区状态：**

- 分支/HEAD：`stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556`；
- `git status --porcelain`：**本文件创建前** 31 项（18 修改、2 删除、11 未跟踪）；**本文件创建后** 32 项（新增本文件 1 个未跟踪文档，未修改其他文件）；未跟踪文件含 `docs/STAGE3_6_IMPLEMENTATION_SPEC.md`、`docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md`、`ledger/{batch_validation,batch_validation_test,cursor,idempotency,idempotency_test,snapshot,snapshot_test}.go`、`wal/{open_strict,open_strict_test}.go`；
- 已删除：`orderbook/orderbook.go`、`orderbook/orderbook_test.go`。

**核心实现：**

- `wal/open_strict.go`：`:11-18` 错误定义、`:30-146` `OpenStrict`、`:148-157` `readDataDir`、`:159-183` `inspectSnapshotFormat`、`:185-197` `classifyStrictScanError`；
- `wal/wal.go`：`:71` `Open`（旧截断路径）、`:145` `Append(domain.EventBatch)`、`:178` `NextSequence`、`:192` `AppendExpected`、`:230-263` 写/fsync、`:368-395` `Close`、`:429` `scanFile`、`:526-629` `scanStrictFile`；
- `wal/codec.go`：`:501` `decodeStrictEventBatch`、`:1085` `validateStrictPayload`、`:2217-2230` 幂等 `clientId/key` 约束、`:2459` `validVisibleASCII`、`:2471-2488` `encodeStrictEventBatch`、`:2587-2597` `encodeStrictIdempotencyResult`；
- `ledger/cursor.go`：`:10-19` `Cursors`、`:21-37` 初始化/校验、`:40-95` `ValidateState`、`:99-130` `AdvanceCursors`、`:132-217` 幂等结果深拷贝；
- `ledger/idempotency.go`：`:22-31` 键/记录、`:33-56` 字段校验、`:76-189` RequestHash 编码与 10 命令函数、`:191-209` `MarketsConfigHash`、`:213-260` `NewGenesisState`/结构校验、`:264-282` `ValidateMarketsConfig`、`:284-492` Index/Result/ManagementResult 校验；
- `ledger/batch_validation.go`：`:11-84` `validateApplyEnvelope`、`:86-185` `validateResultAgainstEvents`、`:199-289` `expectedManagementResult`、`:291-395` ID 收集/游标校验/`finishApply`；
- `ledger/apply.go`：`:12-82` `ApplyBatch`、`:134-275` `applySimulatedCreditBatch`、`:473-517` FundsMode configHash 校验；旧分支已删除；
- `ledger/state.go`：`:27-47` 字段、`:81-102` 初始化、`:104-193` `Clone`、`:195-268` 不变量；
- `ledger/order.go`：`:147-158` 市场结构校验拆分、`:219-420` `applyFundedOrderBatch`、`:429-444` OrderAccepted/`validateMarketActive`、`:496-524` OrderOpened/PlacementSeq；
- `ledger/snapshot.go`：`:20-40` 常量/错误、`:42-283` DTO、`:301-668` 编码、`:671-698` 记录头、`:709-925` 严格 JSON 解码、`:976-1179` payload 解码与校验、`:1181-2151` 各集合解码、`:2153-2480` Index/Result/ManagementResult 解码、`:2489-2527` `DecodeSnapshotRecord`、`:2531-2574` `SaveSnapshotFile`、`:2584-2593` `LoadSnapshotFile`；
- `matching/planner.go`：`:13-60` 输入/元数据校验、`:240-315` `buildBatch`、`:317-345` `planOrder` 元数据与零 Hash 回填、`:778-803` `planRejectedMarket`、`:813-850` `PlanCancel`（AccountID 校验）、`:805-811` 公开入口；
- `engine/persistence.go`：`:16` `walHandle`、`:39-55` `OpenEngineWithMarketSpecs`/`wal.Open`、`:98-152` `loadStartupState`/旧 Replay；
- `engine/snapshot.go`：`:22` `SnapshotMagic = "CXSN"`（旧格式在线仍用）；
- `main.go`：`:12/53/138-165` 旧 domain/engine 绑定；`server.go` 未改。

**测试：**

- `wal/open_strict_test.go`（全部）；
- `ledger/idempotency_test.go`、`ledger/batch_validation_test.go`、`ledger/snapshot_test.go`（全部）；
- `ledger/apply_test.go:668`、`ledger/reservation_test.go:10`、`matching/planner_test.go:122-216` 及既有测试；
- FZ 目标测试全仓不存在（`grep` 证据）。

**文档/流程：**

- `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（全文；重点 §4/§5/§6/§7/§8/§9）；
- `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §1/§2；
- `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md:4/47/134/215`（口径矛盾）；
- `.project-execution/architecture/ARCHITECTURE_DECISIONS.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`（事件/幂等/严格 Codec 条款）、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`（FZ 表仍 NOT COVERED）、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`（Apply/Clone/幂等/Replay 契约）。

### 11.3 本轮执行命令证据（Designer 实际执行）

```text
go test -count=1 ./...
  -> ok root, domain, engine, ledger, matching, wal (全部 PASS)

go vet ./...
  -> PASS（无输出）

git diff --check
  -> PASS（无输出）

go test -race -count=1 ./ledger/ ./matching/ ./wal/
  -> ok ledger, matching, wal (PASS)

go test -cover ./ledger/ ./matching/ ./wal/
  -> ledger 50.3%, matching 79.0%, wal 73.8%

git status --short / git diff --stat / git ls-files --others --exclude-standard
  -> 18 M + 2 D tracked changes; 11 untracked (含规格/清单/新增代码与测试)
```

未执行（Designer 轮）：全量 `go test -race -count=1 ./...`、FZ 目标测试、SIGKILL/故障注入/固定种子模型测试、真实断电测试、任何 Commit/Push/Reset/Checkout/Stash 操作。补充：独立审查 D3 已另行执行全量 `go test -race -count=1 ./...` 并 PASS（见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md`），但不替代 FZ/故障注入验收。

---

## 12. 事后设计结论（供独立审查与用户决定）

1. 当前工作区实现了 Stage 3.6 的**一部分底层基础能力**（严格 WAL 打开、幂等字段与 RequestHash/配置哈希/Genesis、Cursors/IdempotencyIndex Apply 接线、CXS3 Snapshot 编解码与原子文件读写、3.4 旧分支删除、有限 Planner 幂等元数据），现有单元测试与基线命令 PASS。
2. 该实现**远未达到 Stage 3.6 规格目标态**：Engine/HTTP/Recovery/Snapshot 生命周期/管理命令 Planner/旧路径退场/FZ-01～FZ-11 均未完成；在线系统仍是旧 `domain` + 旧 WAL + 旧 `CXSN` Snapshot。
3. 存在若干需要审查/整改的偏差与风险（`clientOrderId` 同步约束、Snapshot expected 配置 fail-open、Planner 零 Hash 回填、OpenStrict 错误分类/测试覆盖、旧 Reservation 拒绝测试未触达分支、范围外文件改动、文档口径矛盾，以及新旧 WAL 锁目标不一致 MAJOR-01/R-13 等）。
4. 本文是 **RETROSPECTIVE DESIGN**，只能作为独立审查与用户决定的输入，**不能**替代事前设计/授权/审查/验收；在用户明确决定（保留/整改/回退）并完成相应审查/验收前，不应继续扩大 Stage 3.6 范围或执行 Commit/Push/部署。
