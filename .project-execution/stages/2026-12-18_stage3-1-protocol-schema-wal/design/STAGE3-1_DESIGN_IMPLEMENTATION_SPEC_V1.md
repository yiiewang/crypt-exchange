# STAGE3-1_DESIGN_IMPLEMENTATION_SPEC_V1.md — Stage 3.1 实施规格（单一 schema 版）

> 文档类型：Stage 3.1 设计裁定与实施规格（`MAINTAINER REVIEW (NOT INDEPENDENT)`）。
> 现行口径：**单一 schema、无版本概念、无旧数据兼容、无数据迁移**。
> 状态说明：本文描述实施目标与授权边界；代码与测试完成状态见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`。
> 权威性：字段、类型、枚举和严格解码以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` 为唯一规范来源；架构语义以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` 与 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` 为准。
> 本文件不是实施报告、不是独立审查 PASS、不是验收结论，也不构成 Stage 3.1 实施授权。

## 1. 结论摘要

1. Stage 3.1 目标是建立单一 schema 的 DTO、严格 Codec 和 WAL 原子写入能力。
2. 协议中不再有版本字段、版本分派、旧格式读取、数据迁移、Legacy 订单或离线导入命令。
3. 所有命令统一要求非空 `requestId` 与成对存在的幂等元数据。
4. Stage 3.1 不切换在线 `engine/execution.go` 的 `commitBatch`，不实现业务 Apply、资金状态、Snapshot 或迁移子系统。
5. 过渡例外：在线基线 `WAL.Append(domain.EventBatch)`、旧 `encodePayload`/`decodePayload` 与 `scanFile` 在 Stage 3.1 保留，仅因在线 `commitBatch` 不在本阶段范围；Stage 3 新路径只使用单一严格 Codec，旧路径不得新增依赖，后续与在线切换一起移除。
6. 实施、Commit、Push、合并、部署均需另行明确授权。

## 2. 权威来源与裁定原则

| 优先级 | 来源 | 用途 |
|---|---|---|
| 1 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` | 字段、类型、枚举、presence、零值、严格 Codec 的唯一规范来源 |
| 2 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` | 领域语义、账务不变量、Apply 边界 |
| 3 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` | 测试矩阵与 PASS/FAIL/UNKNOWN/NOT COVERED 口径 |
| 4 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md` | 状态记录与治理决策，不覆盖字段契约 |

裁定原则：

- 缺省、`null`、空字符串、空数组和数值 `0` 是不同状态；
- 不得用零值补齐缺失事实；
- 源码与设计契约冲突时先提交差异报告并暂停；
- 本文件不把历史版本化基础设施视为现行目标态证据。

## 3. Stage 3.1 范围边界

### 3.1 允许范围（实施需另行授权）

- 单一 schema 的 DTO 与封闭枚举；
- 单一严格 Decoder/Encoder（仅 Stage 3 新路径；旧在线基线路径见 §3.4 过渡例外）；
- 字段 presence、重复 key、未知字段、整数宽度与溢出检查；
- `WAL.NextSequence` 与 `WAL.AppendExpected(expected,batch)` 原子序号检查、写入、fsync 和实际序号返回；
- 单一 schema 的 WAL 读回入口（`ReadAllRecords`）；
- 上述能力的专项测试和现有回归测试。

### 3.2 明确不在 Stage 3.1 范围

- 不切换 `engine/execution.go` 的在线 `commitBatch`；
- 不删除在线基线过渡路径（见 §3.4）；其移除与在线切换一并留后续阶段；
- 不实现业务 `ApplyBatch`、`AccountVersionChanges` 的业务集合校验、Settlement Group、Ledger/Reservation/Posting 复算；
- 不实现 Account / Asset / Balance 业务功能；
- 不实现 Snapshot 资金状态；
- 不实现旧数据扫描、转换或迁移；
- 不修改 `README.md`、`CHANGELOG.md`；
- 不 Commit、Push、合并、部署或接入真实资金。

### 3.3 为什么 3.1 不切换 `commitBatch`

`AppendExpected` 与 Candidate Apply 是提交协议的两个部分。Candidate Apply 依赖尚未实现的账务、Reservation 和 Settlement 语义。若 3.1 直接改 `commitBatch`，会让在线写路径提前承担未实现语义。

因此 3.1 只把 `AppendExpected` 作为 WAL 层能力交付；Engine 在线切换留到后续阶段另行授权。

### 3.4 在线基线过渡例外（2026-12-19 用户决策）

Stage 3.1 不切换在线 `commitBatch`，在线 `domain.EventBatch` 缺少严格 schema 所需字段，因此以下旧路径在 3.1 保留为过渡例外：

- `wal/codec.go` 的 `encodePayload` / `decodePayload`；
- `wal/wal.go` 的 `Append(domain.EventBatch)` 与 `scanFile`；
- 依赖这些入口的现有 Stage 2 回归测试与在线 Engine 基线。

约束：

- 过渡例外不是 Stage 3 目标 schema 或验收证据，不得新增调用方或扩展其字段；
- Stage 3 新路径的 `AppendExpected`、`ReadAllRecords` 与严格 Codec 必须保持单一严格 schema；
- 后续阶段切换在线 `commitBatch` 时一并设计并移除过渡例外。

## 4. 规范性实施规格

### 4.1 DTO 与字段

实施时 DTO 字段、JSON key 与 presence 必须逐字段遵循 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`。核心结构为：

```text
EventBatch:
  walSequence, commandSequence, commandType, requestId,
  idempotencyKey, events, createdAt, idempotencyResult,
  accountVersionChanges

EventEnvelope:
  eventSequence, eventType, scope, market, timestamp, payload
```

固定约束：

- `requestId` 非空；
- `idempotencyKey` 与 `idempotencyResult` 成对出现；
- `events` 非空，元素固定 `{type,data}`；
- `type == data.eventType`；
- `accountVersionChanges` 必须出现，可为 `[]`；
- 所有事件 Envelope 固定 key 必须出现；
- 幂等结果 `expiresAt` 必须存在且为 `null`；
- `retentionPolicy` 固定为 `permanent`。

### 4.2 严格 Decoder

1. 使用 Token 级解析或等价方案；禁止 `float64` 中转。
2. 全文档及嵌套对象检测重复 JSON key；发现即拒绝。
3. 所有对象执行字段白名单；未列字段一律拒绝。
4. 必填字段缺失、错误类型、非法枚举、非法零值、非法引用一律拒绝。
5. `resultKind` 与 `managementResult` 分支唯一匹配。
6. `accountVersionChanges` 按 `accountId` 严格升序，无重复，且 `newSequence == expectedSequence + 1`。
7. 缺省、`null`、空字符串、空数组和数值 `0` 必须区分。

### 4.3 Encoder

编码路径必须在写 WAL 前执行与 Decoder 相同的结构与字段校验，并确认 payload 可按其 `eventType` 严格解析为对应结构。校验失败的 Batch 不得写入，不得改变 WAL 序号或状态。

### 4.4 WAL 接口

目标接口形态：

```go
func (w *WAL) NextSequence() (uint64, error)
func (w *WAL) AppendExpected(expected uint64, batch EventBatch) (uint64, error)
func (w *WAL) ReadAllRecords() ([]Record, error)
```

`Record` 只承载 WAL 帧事实与 Batch：

```go
type Record struct {
    WALSequence    uint64
    FrameTimestamp int64
    Batch          EventBatch
}
```

`AppendExpected` 必须在 WAL 锁内执行：

1. 检查 `closed` / `failed`；
2. 检查序号溢出；
3. 验证 `expected == lastSeq+1`；
4. 验证 `batch.walSequence == expected`；
5. 通过严格 Encoder 生成 payload；
6. 写完整帧并 fsync；
7. 成功更新 `lastSeq` 并返回实际序号；
8. 写或 fsync 失败时标记实例不可用。

`NextSequence` 返回观察值，不是预留凭证。并发竞争同一 expected 时只有一个成功。

### 4.5 Replay expected

Live Commit 与 Replay 使用相同 Apply 语义。Replay 时：

```text
expected = 当前 Batch.WALSequence
         = StateStore.LastAppliedWALSequence + 1
         = Frame header WALSequence
```

三方不一致即启动失败，不跳过、不自动修复。Stage 3.1 仅记录该口径，不修改业务 Replay 实现。

### 4.6 金额公式

```text
QuoteScale  = 10^QuoteAsset.Scale
QuoteAmount = floor(PriceTicks * QtyUnits * QuoteScale / (PriceScale * QtyScale))
```

使用 `math/big` 或 checked arithmetic。溢出、负值、超精度、零 TradeQuote 一律拒绝。

## 5. 实施文件清单（本文件不实施代码）

| 文件 | Stage 3.1 允许动作（若恢复授权） |
|---|---|
| `wal/schema.go` | 单一 schema DTO、事件 Envelope、幂等结果、管理结果、来源变更 DTO 与类型常量 |
| `wal/codec.go` | 新增单一严格 Encoder/Decoder；旧在线基线 Codec 按 §3.4 保留为过渡例外 |
| `wal/wal.go` | `NextSequence`、`AppendExpected`、严格 `Record` 读路径；旧在线 `Append`/`scanFile` 按 §3.4 保留为过渡例外 |
| `wal/*_test.go` | 新增严格 Codec、字段矩阵、WAL expected 与故障注入专项测试 |
| 现有 `*_test.go` | 全部保留，不降低断言，仅回归运行 |
| `engine/*`、`domain/*`、`main.go`、`server.go` | Stage 3.1 不修改，除非另行授权 |

## 6. 测试规格与验收矩阵

### 6.1 基线命令（实施完成后必须真实执行）

```bash
go test ./...
go test -count=1 ./...
go test -race ./...
go vet ./...
```

本文件不声明这些命令已为 Stage 3.1 通过；历史基线 PASS 不能替代目标态验收。

### 6.2 专项断言

- 单一 schema 严格解码：未知字段、重复 JSON key、未知枚举、缺必填、错误类型、`null`/`0`/缺省混用、整数溢出；
- 19 种事件的字段、presence、Scope、Market 与 payload round-trip；
- 所有命令的非空 `requestId` 与成对幂等元数据；
- ResultKind 与 ManagementResult 唯一匹配；
- `ORDER` 分支 `matchesSummary` 为数组，不得 `null`；
- `accountVersionChanges` 排序、唯一和递增关系；
- `AppendExpected` 并发竞争、序号错位、部分写、短写、fsync 失败；
- WAL 写入后按单一 schema 读回；
- 现有 Stage 2 回归测试不降级；
- 在线基线过渡例外不纳入 3.1 单一路径验收；其移除由后续在线切换阶段验收。

### 6.3 FZ 子项拆分

| FZ | 3.1 可验收部分 | 3.1 范围外 |
|---|---|---|
| FZ-01 严格 Codec | 字段、类型、枚举、presence、重复 key、未知字段 | 账务语义 |
| FZ-02 幂等永久保留 | 结构编码中 `expiresAt=null`、`retentionPolicy=permanent` | 在线 Lookup、Snapshot 保留 |
| FZ-03 Command/Scope | 白名单、映射、非空 `requestId`、幂等对结构 | 在线索引写入与冲突 |
| FZ-04 Result Union | 字段矩阵与唯一匹配 | ID/金额语义与持久化原结果 |
| FZ-05 Envelope Scope | GLOBAL/MARKET 与 Market 匹配 | Market 存在性与 Apply 语义 |
| FZ-06 模拟入账 | 无 | 全部归后续 Apply 阶段 |
| FZ-07 Funding CREATED | 无 | 全部归后续 Apply 阶段 |
| FZ-08 零值 | Envelope/Result 字段级零值 | 账务零值语义 |
| FZ-09 Funded Order | 字段结构 | 生命周期与资金事实复算 |
| FZ-10 AppendExpected | WAL 层并发与失败注入 | Engine Candidate Apply 接入 |
| FZ-11 来源唯一键 | 无 | 全部归后续 Apply 阶段 |

禁止把 3.1 范围外的子项标为 PASS。

## 7. 风险与控制

| 风险 | 控制 |
|---|---|
| 字段口径自行发挥 | 以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` 为唯一来源 |
| 历史版本化基础设施被误认为现行目标 | 本文件与 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md` 明确标记其非目标态 |
| 旧在线路径与严格路径并存 | 按 §3.4 仅作过渡例外，禁止新增调用方；后续阶段与在线切换一起移除 |
| `AppendExpected` 提前引入业务语义 | 3.1 不改 `commitBatch` |
| Codec 与 WAL 状态不一致 | 编码校验失败不写、不推进序号、不改实例状态 |
| 测试证据过期 | 实施完成后真实执行四条基线命令和专项测试 |
| 无外部独立审查者 | 标注 `MAINTAINER REVIEW (NOT INDEPENDENT)`，用户最终验收 |

## 8. 结论

本文件定义 Stage 3.1 的单一 schema 实施目标：严格 DTO/Codec 与 WAL 原子写入能力；在线基线旧路径按 §3.4 作为过渡例外保留。它不证明代码已实现，不证明测试已通过，不授予实施、Commit、Push、合并或部署权限。最终验收权归用户。
