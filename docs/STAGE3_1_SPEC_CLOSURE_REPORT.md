# STAGE3_1_SPEC_CLOSURE_REPORT.md — Stage 3.1 差异报告与契约闭合记录

> 文档类型：maintainer 差异报告与契约闭合记录（非独立复核）。  
> 建立日期：2026-12-18。  
> 当前状态：**Stage 3.1 契约闭合记录已形成；生产代码尚未开始；Stage 3.1 实施仍未授权**。  
> 证据标签：`[MAINTAINER REVIEW (NOT INDEPENDENT)]`、`[已验证]`、`[范围外]`。  
> 权威关系：本报告记录差异、裁定依据和闭合结果，不替代源码、实施报告或用户最终验收；规范性结论已同步到 `docs/STAGE3_EVENT_SCHEMA.md` 的 Stage 3.1 契约闭合补充、`docs/STAGE3_MIGRATION_DESIGN.md` 和 `docs/STAGE3_1_IMPLEMENTATION_SPEC.md`。

## 1. 背景与证据基线

2026-12-18 用户指出 Stage 3.1 仍不能开工。maintainer 按 `AGENTS.md` 执行只读调查，并在用户授权后形成本报告和对应文档闭合修订。

**[已验证] Git / 源码基线**

| 项目 | 事实 |
| --- | --- |
| 当前分支 | `stage3-design`，跟踪 `origin/stage3-design` |
| HEAD / `origin/stage3-design` | `8f9a23e1491206e3a66dcdf75a3ff3bf39d3032f` |
| `origin/dev` / 本地 `dev` | `508ab4eac3b0c723109b27c3b2a45711501ed142` |
| 工作区 | 本报告建立前，仅有未跟踪的治理与规格文件；无生产代码/测试代码修改 |
| 核对源码 | `domain/events.go`、`domain/model.go`、`domain/apply.go`、`wal/codec.go`、`wal/wal.go`、`engine/execution.go`、`main.go` |

## 2. 差异与闭合结果总表

**[MAINTAINER REVIEW (NOT INDEPENDENT)]**

| ID | 发现 | 阻断原因 | 闭合裁定 | 同步文件 |
| --- | --- | --- | --- | --- |
| D-01 | V2 严格 Codec 已要求强类型 payload 校验，但 19 种 V2 事件缺少完整 JSON 字段表、类型、presence、零值和枚举定义 | CodeBuddy 必须在实现时自行发明字段、类型或 enum，违反“实施不得另行解释” | 在 `STAGE3_EVENT_SCHEMA.md` 增加 Stage 3.1 规范性 Schema 闭合补充，逐项固定 19 种事件的 lowerCamelCase 字段、类型与结构规则；补充 `Side`、`OrderType`、`Actor`、`OrderRejectedReason`、`OrderCanceledReason` 等封闭枚举；补充记录：`accountVersionChanges` 的规范 JSON key 固定为 `accountId`，`accountID` 不接受为别名（Go 结构字段名可保留为 `AccountID`，对应 JSON tag 必须为 `accountId`；`STAGE3_EVENT_SCHEMA.md` §4/§15.2、`STAGE3_1_IMPLEMENTATION_SPEC.md` §5.2）；`matchesSummary` 数组元素结构固定为 `{makerOrderId, price, size}`，`STAGE3_EVENT_SCHEMA.md` §15.3 为该结构的规范来源 | `STAGE3_EVENT_SCHEMA.md`、`STAGE3_1_IMPLEMENTATION_SPEC.md` |
| D-02 | 冻结协议 V2 Order 事件表把 `Origin` 写为 `FUNDED`，但 Migration 要求 V1 历史订单迁移后为 `LEGACY` | V2 Decoder 无法判断迁移后的历史订单应如何编码；若拒绝 `LEGACY`，3.6 Migration 将被迫修改 3.1 Codec | 明确目标 V2 WAL 中的历史订单以 V2 `LEGACY` 事件编码并保留原语义；V2 Decoder 结构性接受 `LEGACY` 与 `FUNDED`，在线新单只允许 `FUNDED` 由后续命令/Apply 层约束 | `STAGE3_EVENT_SCHEMA.md`、`STAGE3_MIGRATION_DESIGN.md`、`STAGE3_1_IMPLEMENTATION_SPEC.md` |
| D-03 | `MIGRATION_IMPORT` 要求 `requestId == MigrationID`，但 3.1 的 `V2EventBatch`、`AppendExpectedV2` 没有 MigrationID/Manifest 输入 | 3.1 Codec 无法执行已冻结的相等性校验；若偷偷跳过，违反规格 | 3.1 只校验 `MIGRATION_IMPORT` 的 `requestId` 为非空字符串；`requestId == Manifest.MigrationID` 与全局唯一性由 3.6 Manifest/preflight 校验 | `STAGE3_1_IMPLEMENTATION_SPEC.md`、`STAGE3_MIGRATION_DESIGN.md` |
| D-04 | V1 实际允许 `requestId` 为空字符串；3.1 规格此前统一要求 V2 `requestId` 非空 | 迁移若保留 V1 历史事实会无法通过 V2 Decoder；若伪造 requestId 会污染历史审计语义 | Stage 3.1 Codec 对 `MIGRATION_IMPORT` 和 7 个 V2 新增管理命令拒绝空 `requestId`，并要求 7 个新增管理命令具有结构性幂等对及非空 `idempotencyKey`；对历史迁移兼容 Batch 的 `PLACE_LIMIT`、`PLACE_MARKET`、`CANCEL` 允许保留空 `requestId` 与幂等对同时缺省。在线 V2 使用 `PLACE_LIMIT`、`PLACE_MARKET`、`CANCEL` 时，Stage 3.2+ 命令/Apply 必须拒绝空 `requestId` 并强制幂等对存在。`MIGRATION_IMPORT` 在 Stage 3.1 Codec 只校验非空，与 `Manifest.MigrationID` 相等及 `MigrationID` 全局唯一性归 3.6；`SimulatedCreditApplied` payload 的 `requestId` 保持非空 | `STAGE3_EVENT_SCHEMA.md`、`STAGE3_MIGRATION_DESIGN.md`、`STAGE3_1_IMPLEMENTATION_SPEC.md` |
| D-05 | 冻结协议对 V2 `IdempotencyResult` 存在“保留全部 V1 字段”和“非适用字段 JSON 缺省”的文字张力；EventType 引用还指向不存在的“本节第 1/2 节” | 实施者无法确定管理分支的 JSON 形状和 EventType 来源 | 明确 V2 使用独立 `V2IdempotencyResult`：公共字段全分支存在，`ORDER` 分支包含 `orderId`/`matchesSummary`，管理分支在 JSON 中缺省二者并仅保留对应 `managementResult`；`OrderID=0` 只是领域内存零值。EventType 来源改以精确白名单表为准 | `STAGE3_EVENT_SCHEMA.md`、`STAGE3_1_IMPLEMENTATION_SPEC.md` |
| D-06 | `wal.Open` 的 torn-tail 截断、`ScanRecords` “不截断”和 V1/V2 混合 WAL 的追加方向未分清调用边界 | 实施者可能让完整损坏帧触发截断、让 `ScanRecords` 隐式写入，或允许 V1 append 继续扩展含 V2 记录的 WAL | 明确：`wal.Open` 仅对确认 torn-tail 截断，完整非法帧/未知版本/CRC/解码失败不截断；`ScanRecords`/`ReadAllRecords` 只读且永不截断；V1 `Append`/`AppendExpected` 只能写空或纯 V1 WAL，遇已有 V2 记录返回 `ErrBatchSchemaMismatch` 且不写；`AppendExpectedV2` 可写 V1 尾部形成混合 WAL，随后由 `Record` 读路径读取；Migration 只读 Scanner 仍属 3.6 | `STAGE3_1_IMPLEMENTATION_SPEC.md`、`STAGE3_MIGRATION_DESIGN.md` |
| D-07 | “最终冻结”规格与治理文件尚未进入 Git 基线 | 实施无法绑定到可审计的规格提交；文件可能在实施前漂移 | 记录为发布/交接缺口；在用户授权 Commit 前不得把当前工作区称为不可变实施基线。引入实现不代表 Commit 授权 | 本报告、`IMPLEMENTATION_STATUS.md` |
| D-08 | 迁移设计要求完整保留 V1 `IdempotencyResult.SchemaVersion=1`，3.1 规格此前要求 V2 `IdempotencyResult.schemaVersion=2`；V1 `MatchesSummary=nil` 与 V2 非 null 数组规则也不一致 | 若强制改成 2/null 规范化，会改变迁移历史结果事实；若保留 V1 形状，则 V2 Decoder 会拒绝 | 新 V2 在线结果写 `schemaVersion=2`；迁移历史 V1 结果保留源值 `1`；`MatchesSummary=nil` 语义化为 V2 `[]` 并明确为唯一 JSON presence 规范化 | `STAGE3_EVENT_SCHEMA.md`、`STAGE3_MIGRATION_DESIGN.md`、`STAGE3_1_IMPLEMENTATION_SPEC.md` |
| D-09 | Stage 2 的 `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL` 允许无幂等键写入，但 3.1 规格要求在线命令必有幂等对 | 迁移历史中旧命令类型的无幂等 Batch 会被 V2 严格 Decoder 拒绝 | 3.1 结构校验对上述三种兼容命令允许幂等对同时缺省；7 种 V2 新增管理命令和 3.2+ 在线命令校验必须要求幂等对；`MIGRATION_IMPORT` 恒缺省 | `STAGE3_EVENT_SCHEMA.md`、`STAGE3_MIGRATION_DESIGN.md`、`STAGE3_1_IMPLEMENTATION_SPEC.md` |
| D-10 | 迁移要求保留完整 V1 `IdempotencyResult.WALSequence`，但又允许 Source→Target WALSequence 映射改变；V2 结构校验还要求 `idempotencyResult.walSequence == batch.walSequence` | 映射改变时会出现结果指向旧序号、无法通过 V2 校验或指向错误 Batch | 默认一对一迁移保留历史 `WALSequence`；若拆分/合并导致目标序列变化，则结果中的 `walSequence`（以及对应 event sequence 引用）必须更新为目标 Batch 边界，源值记录在 Source→Target 映射/Manifest；不得静默保留悬空引用 | `STAGE3_EVENT_SCHEMA.md`、`STAGE3_MIGRATION_DESIGN.md`、`STAGE3_1_IMPLEMENTATION_SPEC.md` |

## 3. 关键闭合口径

### 3.1 完整 V2 payload 契约

`STAGE3_EVENT_SCHEMA.md` 新增“Stage 3.1 契约闭合补充（2026-12-18，规范性）”后，Stage 3.1 的严格 Decoder/Encoder 按该补充执行：

- 19 种 V2 EventType 的 payload JSON 字段、类型、必填性、零值规则和 enum 全部固定；
- `ReservationEntry.Reason` 保持封闭枚举；管理事件中的审计 `reason` 是非空字符串，不再误套 ReservationEntry enum；
- `Side` 固定为 `BID`/`ASK`，`OrderType` 固定为 `LIMIT`/`MARKET`；
- `OrderRejected.Reason` 固定为 `INSUFFICIENT_LIQUIDITY`；`OrderCanceled.Reason` 固定为 `CANCELED`；
- `Actor` 固定为 `CLIENT`/`SYSTEM`/`MIGRATION`；
- Stage 3.1 只校验字段级结构、类型、enum、presence 和字段内零值；跨事件引用、账务平衡、Settlement Group 闭合和 `AccountVersionChanges` 与受影响账户集合相等仍由后续 Apply 层验证。

### 3.2 Legacy 迁移表示

Migration 目标 V2 WAL 中，V1 历史 Batch 转换为 `schemaVersion=2` 的 V2 记录并保留原始 `EventSequence`、`CommandSequence`、实体 ID、事件时间与业务语义：

- V1 订单事件转换为带 `origin=LEGACY`、`accountId=0`、`reservationId=0` 的 V2 订单事件；
- V1 `TradeExecuted` 转换为 `origin=LEGACY` 的 V2 事件；
- 不补造 `TradeSettled`、Reservation、Journal、Posting 或 Account 资金事实；
- V1 幂等结果存在时转换为 V2 `IdempotencyResult`，固定 `resultKind=ORDER` 并逐字段保留原结果与 `permanent` 语义；
- V1 幂等结果的 `SchemaVersion=1` 作为历史结果事实保留；仅新产生的 V2 在线结果写 `schemaVersion=2`；V1 `MatchesSummary=nil` 语义化编码为 V2 `[]`；
- 历史 V1 Batch 的原始 `requestId` 与幂等对存在性原样保留，因此允许空 `requestId` 和幂等对同时缺省；在线 V2 命令与 `MIGRATION_IMPORT` 必须满足各自的非空/幂等规则。
- 默认一对一迁移保留 `IdempotencyResult.WALSequence`；若拆分/合并改变目标 WALSequence，必须更新结果中的 WALSequence 及对应 event sequence 边界，并保留 Source→Target 映射，确保结果始终指向实际所在 Batch。

### 3.3 `MIGRATION_IMPORT` 身份边界

- Stage 3.1 只要求 `commandType=MIGRATION_IMPORT` 时 `idempotencyKey`/`idempotencyResult` 同时缺省，且 `requestId` 为非空字符串；
- Stage 3.1 不实现 Manifest，也不声称校验 `requestId == MigrationID` 或全局唯一性；
- Stage 3.6 Migration preflight 必须验证每个 `MIGRATION_IMPORT` Batch 的 `requestId` 等于 Manifest 中的 `MigrationID`，并验证 `MigrationID` 全局唯一。

### 3.4 幂等结果字段矩阵

- V2 使用独立 `V2IdempotencyResult` DTO；V1 DTO 与历史字节不变；
- 公共字段在所有分支均存在，`resultKind` 恒必填；
- `ORDER` 分支要求 `orderId` 与 `matchesSummary`，禁带 `managementResult`；
- 管理分支要求对应的 `managementResult`，禁带 `orderId` 与 `matchesSummary`；
- 管理场景中领域内存里的 `OrderID=0`、空 `MatchesSummary` 不编码到 JSON。

## 4. 对实施范围的影响

**[范围外]** 本闭合不改变 Stage 3.1 的代码边界：

- 不切换 `engine/execution.go` 的 `commitBatch`；
- 不实现 V2 Apply、Account/Asset/Balance、Journal/Ledger、Reservation、Funded Order/Settlement；
- 不实现 V2 Snapshot、只读 Scanner、Generation/CURRENT/Marker/Manifest；
- 不修改生产代码或测试代码；
- 不授权 Stage 3.1 实施、Commit、Push、合并或部署。

本轮文档同步范围：新建本报告；修订 `AGENTS.md`、`docs/ARCHITECTURE_DECISIONS.md`、`docs/IMPLEMENTATION_STATUS.md`、`docs/STAGE3_1_IMPLEMENTATION_SPEC.md`、`docs/STAGE3_EVENT_SCHEMA.md`、`docs/STAGE3_MIGRATION_DESIGN.md`、`docs/STAGE3_ARCHITECTURE.md`、`docs/STAGE3_APPLY_DESIGN.md`、`docs/STAGE3_FINAL_ARCHITECTURE_REVIEW.md`。

## 5. 复核与验收状态

| 项目 | 状态 |
| --- | --- |
| 差异报告 | **已形成（MAINTAINER REVIEW，非独立）** |
| V2 payload Schema / enum / presence 闭合 | **已完成文档闭合** |
| Legacy 迁移编码、空 `requestId` 与缺省幂等对兼容 | **已完成文档闭合** |
| 历史 `IdempotencyResult` 转换、WALSequence 映射与混合 WAL 追加边界 | **已完成文档闭合** |
| `MIGRATION_IMPORT` 的 3.1/3.6 验证边界 | **已完成文档闭合** |
| Stage 3.1 实施规格同步 | **已完成文档闭合；待用户重新决定是否授权实施** |
| 生产代码 / 测试代码 | **未修改；Stage 3.1 未实施** |
| 自动化测试执行 | **不适用（本轮仅文档闭合）** |
| Git Commit / Push | **未授权、未执行** |

**结论：差异报告与契约闭合已完成（MAINTAINER REVIEW，非独立）；Stage 3.1 规格可作为后续实施讨论基线，但当前仍处于未授权实施状态。** 用户保留最终验收权，任何 Commit、Push、Stage 3.1 开工或后续阶段进入均需另行明确授权。
