# STAGE3_1_IMPLEMENTATION_SPEC.md — Stage 3.1 设计裁定与实施规格（规格闭合版）

> 文档类型：maintainer 设计裁定 / 实施规格（**非独立审查**）；由 maintainer 依用户授权自行审核定稿。  
> 建立日期：2026-12-18。  
> 当前状态：**2026-12-18 方案 A 修订后的 Stage 3.1 规格**；V2 协议实现与测试已在工作区，旧兼容/迁移部分已移除；最终验收待用户。  
> 证据标记：`MAINTAINER REVIEW (NOT INDEPENDENT)`；用户保留最终验收权。  
> 权威关系：六份 `docs/STAGE3_*.md` 为设计契约；`docs/STAGE3_EVENT_SCHEMA.md` 的 `## 冻结协议总则（Stage 3 V2；规范性条款）`、`## Stage 3.1 契约闭合补充（2026-12-18，规范性）` 及 `### 10`/`### 11` 类型表为规范性来源；`docs/STAGE3_MIGRATION_DESIGN.md` §14 固定迁移交界；`AGENTS.md`、`docs/IMPLEMENTATION_STATUS.md`、`docs/ARCHITECTURE_DECISIONS.md` 为治理与状态记录。本文件与上述闭合条款保持一致。  
> 定稿依据（2026-12-18 用户授权）：用户先指令暂停 Stage 3.1，随后授权 maintainer 形成差异报告并完成规格闭合。`docs/STAGE3_1_SPEC_CLOSURE_REPORT.md` 记录 D-01～D-10 差异及裁定；本轮闭合不授予 Stage 3.1 实施、Commit、Push、合并或部署权限。  
> 本文件是 Stage 3.1 规格闭合版，不是实施报告、不是独立审查 PASS、不是验收结论；用户保留最终验收权。

## 1. 结论摘要

1. **2026-12-18 用户决定方案 A：取消旧数据兼容/迁移，保留当前 V1 运行代码**。本次修订撤销「必须兼容 V1 WAL/Snapshot 与 V1→V2 Migration」的约束：V2 只接受在线 `FUNDED` 订单，不再有 `LEGACY`、`MIGRATION_IMPORT`、V1 兼容命令空 `requestId`/缺省幂等对例外、V1 golden 要求或混合 WAL 要求；当前 Stage 2 V1 代码仍作为现有运行基线保留，Stage 3.1 仍不切换 `engine/execution.go` 的 `commitBatch`。
2. 本版已关闭 Stage 3.1 规格待定项：V2 Batch 类型与 WAL 读路径（§5.7）、完整 payload 字段矩阵（规范性 Schema 闭合补充 §15）、ResultKind 字段矩阵（§5.5）、FZ 验收口径拆分（§7.3），以及 R-01～R-27 的裁定或归属（§3/§8）。
3. R-15～R-19 仍裁定为 **Stage 3.2+/3.6 后续阶段门槛**，不阻塞 Stage 3.1 规格闭合；各阶段实施授权前必须关闭对应门槛，不得提前以未定语义实施。
4. **方案 A 后的 Stage 3.1 协议基础设施与专项测试已在工作区实现**；最终验收权归用户，Commit / Push / 合并 / 部署仍未授权。实施范围以 §4 / §6 / §7 为准。
5. Stage 3.1 不切换 `engine/execution.go` 的在线 `commitBatch`，不引入 V2 领域 Apply、资金状态、V2 Snapshot 或 Migration 子系统；V1 代码保留为当前运行基线。

~~~mermaid
flowchart TD
    A[六份 Stage 3 设计文档] --> B[规范性附录 / 本轮契约补充]
    B --> C[本文件: Stage 3.1 规格闭合版]
    C -. 待用户另行授权 .-> D[CodeBuddy 实施 Stage 3.1 协议基础设施]
    D --> E[maintainer 复核测试证据]
    E --> F[用户最终验收]
    A --> C
~~~

## 2. 权威来源与裁定原则

| 层级 | 内容 |
| --- | --- |
| 1 | `docs/STAGE3_EVENT_SCHEMA.md` 的 `## 冻结协议总则（Stage 3 V2；规范性条款）`、`## Stage 3.1 契约闭合补充（2026-12-18，规范性）` 及 `### 10`/`### 11` 类型表 |
| 2 | `docs/STAGE3_MIGRATION_DESIGN.md`（**方案 A 后仅作为历史设计归档；V1→V2 Migration 目标已取消，不再作为 3.1 实施依据**） |
| 3 | 各文档的 `## 本轮契约补充（优先于本文前述冲突表述）`；`docs/STAGE3_ARCHITECTURE.md` §13 设计冻结结论 |
| 4 | `docs/STAGE3_APPLY_DESIGN.md` §1/§12、`docs/STAGE3_MIGRATION_DESIGN.md` §12/§13、`docs/STAGE3_TEST_PLAN.md` §16 |
| 5 | 早期章节中的「实施前固定 / 待核对 / 具体数值」等残留表述，仅作为历史草案痕迹，不作为实现依据 |

裁定原则：

- 规范性附录与「本轮契约补充」优先于同一文档早期章节；payload 字段的完整优先级另见 §5.3。
- 章节编号顺序不一致只记录为文档缺陷；引用以**标题文本**为准。
- 当前 V1 运行代码的 EventType/CommandType/Scope/IdempotencyResult 保留；方案 A 不再要求 V1 历史字节兼容、V1 golden 或 V1→V2 转换。
- 缺省、null、0 是不同状态；不得用 0 掩盖缺失引用。
- 源码与设计契约冲突时先提交差异报告并暂停，不静默改变历史 V1 数据或本协议。
- 本文件为 Stage 3.1 规格闭合版；规范性 Schema 细节以 `STAGE3_EVENT_SCHEMA.md` 的 2026-12-18 闭合补充为准，实施不得另行解释；用户保留最终验收权。

## 3. 设计裁定矩阵 `MAINTAINER REVIEW (NOT INDEPENDENT)`

> 本表为规格闭合裁定；R-15～R-19 仍归属 Stage 3.2+/3.6 后续阶段门槛（见 §8.1），不阻塞 Stage 3.1 规格闭合；R-21～R-27 记录 2026-12-18 差异闭合结果。

| ID | 问题 | 裁定 / 当前状态 | 依据 |
| --- | --- | --- | --- |
| R-01 | §12 §4 称 `EventType 为本节第 1/2 节的精确字符串`，但 §12 §1/§2 没有 V2 EventType 清单；§12 §10 又要求只允许本附录明确列出的精确值 | V2 EventType 封闭白名单 = 12 种新增 + 7 种兼容订单事件；`STAGE3_EVENT_SCHEMA.md` 已修正引用并新增 2026-12-18 闭合补充，精确字段与枚举以该补充为准 | `STAGE3_EVENT_SCHEMA.md` §5、冻结协议 §7/§10、Stage 3.1 闭合补充 §15 |
| R-02 | `events={type,data}` 与 V2 Event Envelope 结构关系未定义；Envelope JSON key 未写 | `data` 为 **V2 Event Envelope 序列化对象**；`type` 为外层分发标签，必须等于 `data.eventType`；Envelope JSON key 采用 lowerCamelCase，见 §5.3 | §12 §4；V1 `wal/codec.go` `payloadEvent` |
| R-03 | V1 `IdempotencyResult` 原样保留字段/类型 vs V2「非适用字段缺省」/管理分支 `OrderID=0` 冲突 | V1 Decoder 保持 V1 字节语义完全不变；V2 使用独立 V2 `IdempotencyResult` DTO。管理分支 `OrderID=0` 解释为**领域模型内存零值**，不是 V2 JSON 编码值；逐 ResultKind JSON 字段矩阵见 §5.5（最终裁定） | §12 §3/§10；`domain/events.go` 无 json tag；`wal/codec.go` `payloadBatch` tag |
| R-04 | `QuoteScale` 未定义来源/类型/与 `Asset.Scale` 关系 | `QuoteScale = 10^QuoteAsset.Scale`；用 `math/big`/checked arithmetic 计算；公式量纲见 §5.10（最终裁定） | §7 金额公式、§12 §8/§10 |
| R-05 | V1 `MarketSpec.PriceScale/QtyScale int64` → V2 `uint8` 类型边界未定义 | 保留当前 V1 代码中的 `int64` 字段；V2 DTO 的精度字段使用 `uint8`，范围由 V2 规范单独约束；取消 V1→V2 Migration 后无需迁移 preflight 规则 | §12 §10、`STAGE3_ARCHITECTURE.md` |
| R-06 | Replay 路径 `Apply(current,batch,expected)` 的 expected 来源未定义 | Replay 的 expected = 当前待应用 Batch 的 `WALSequence`，且必须等于 `StateStore.LastAppliedWALSequence + 1`；与 Frame header、payload `walSequence` 三方一致，否则启动失败。Stage 3.1 只记录该裁定，不实现 V2 Apply | `STAGE3_APPLY_DESIGN.md` §1/§10 |
| R-07 | `STAGE3_FINAL_ARCHITECTURE_REVIEW.md` §1/§8 写「待独立审查 / 不是 PASS」，§9 写 `DESIGN FREEZE PASS` | §9 为历史修订记录中的冻结结论；§1/§8 为历史残留。该文档已追加 2026-12-18 闭合说明，当前状态以本文件、差异报告和用户授权为准 | 该文档 §1/§8/§9/§10；`STAGE3_1_SPEC_CLOSURE_REPORT.md` |
| R-08 | §3「V2 封闭命令表……具体数值在实现前固定」 vs §12 §1「字符串协议，不存在数字 enum 编号」 | 不引入数字 enum；全部使用精确字符串白名单，见 §5.4 | §12 §1/§2 |
| R-09 | §3「可选 Migration Metadata」 vs §12 §4 固定 10 字段 DTO | 方案 A 取消 V1→V2 Migration 后不再引入 Migration Metadata/Manifest；V2 EventBatch 固定 10 字段中不含 Migration 元数据 | §12 §2/§4 |
| R-10 | §6「Asset.Scale 范围实施前固定」 vs §12 §10 | 已固定 `uint8 0–18`，创建后不可变 | §12 §10 |
| R-11 | `STAGE3_MIGRATION_DESIGN.md` §7「时间单位实施前核对」 vs §12 §1/§10 | 已固定 `int64 Unix milliseconds`；Frame Timestamp 与 Event Timestamp / Batch.CreatedAt 分离 | §12 §1/§10 |
| R-12 | §7「Entry 来源唯一键不含 ReservationID」 vs 架构 §13 补充 / §12 §5 | 以 `(ReservationID,SourceType,SourceID,SourceOrdinal)` 为准；Journal 来源键独立为 `(JournalSourceType,SourceID,SourceOrdinal)` | 架构 §13、§12 §5 |
| R-13 | 旧 Migration 假设「历史特殊 Batch 若无 CommandSequence 字段」 | 方案 A 取消 Migration 后该假设不再适用；V2 所有成功 Batch 均要求 `commandSequence>=1` | `wal/codec.go`、`engine/execution.go` |
| R-14 | 其他文档称 `STAGE3_EVENT_SCHEMA.md`「第 12 节」，文档标题层级却是 `## 冻结协议总则` 后接 `## 13/14`、`### 10/11` | 以标题文本为准；2026-12-18 闭合补充以独立标题追加，不依赖数字节号；本版引用统一使用标题文本与 §15 补充编号 | `docs/ARCHITECTURE_DECISIONS.md` §4、`STAGE3_EVENT_SCHEMA.md` §15 |
| R-15 | RequestHash canonicalization 未落成命令 DTO | **已裁定归属 3.2+ 后续阶段门槛**（见 §8.1），不阻塞 Stage 3.1；3.1 仅在 DTO 承载 `[32]byte` 结构 | §12 §3 |
| R-16 | `ConfigHash` 覆盖内容与规范化编码未定义 | **已裁定归属 3.2+/3.6 后续阶段门槛**（见 §8.1），不阻塞 Stage 3.1；3.1 仅承载 `[32]byte` 结构、不计算/不校验原像 | §12 §10/§11 |
| R-17 | Migration Marker 等未完全冻结 | **方案 A 取消 V1→V2 Migration 后不再需要 Migration Marker/Manifest/CURRENT**；3.6 仅保留恢复/集成相关能力，待重新规划 | 本次方案 A 裁定 |
| R-18 | V2 Snapshot 格式版本、SchemaVersion、全量 DTO、双路径参考验证未定义 | **已裁定归属 3.6 后续阶段门槛**（见 §8.1），不阻塞 Stage 3.1；3.1 不实现 V2 Snapshot | `STAGE3_FINAL_ARCHITECTURE_REVIEW.md` §9.2 |
| R-19 | 只读 Scanner 错误分类、Offset/Timestamp/原始长度、显式 Frame Timestamp 接口未落成文件级规格 | **方案 A 取消 V1→V2 Migration 后不再需要只读历史 Scanner**；`wal.Open` 保持当前 Stage 2 语义 | 本次方案 A 裁定 |
| R-20 | V2 EventBatch 固定 10 字段的必填/可选矩阵未定义 | 方案 A 统一为：8 字段恒必填；**所有 10 个在线命令**结构上必须同时存在幂等对且 `idempotencyKey` 非空，`requestId` 非空；不再区分 V1 兼容命令例外；`MIGRATION_IMPORT` 移除；禁止 mixed / null / 0 伪装 | STAGE3_EVENT_SCHEMA §15.2 按方案 A 修订 |
| R-21 | 19 种 V2 事件缺少完整 payload JSON 字段、类型、presence、零值和 enum 定义 | 已由 `STAGE3_EVENT_SCHEMA.md` 2026-12-18 闭合补充 §15.1/§15.3/§15.4 固定；3.1 Codec 严格按该表执行 | `STAGE3_1_SPEC_CLOSURE_REPORT.md` D-01；`STAGE3_EVENT_SCHEMA.md` §15 |
| R-22 | V2 Order 事件表 `Origin=FUNDED` 与旧 Migration 的 `LEGACY` 视图冲突 | **方案 A**：取消旧数据迁移后 V2 唯一 Origin 为 `FUNDED`；所有 Order 事件要求 `accountId>=1`，`OrderRejected` 的 `reservationId=0`、其余订单事件 `reservationId>=1`；`LEGACY` 从 V2 协议与 DTO 中删除 | 本次方案 A 裁定；`STAGE3_EVENT_SCHEMA.md` §15.4.1 |
| R-23 | V1 实际允许空 `requestId`，旧 3.1 规格要求 V2 统一非空 | **方案 A**：V2 不再支持 V1 历史迁移，所有 10 个在线命令统一要求非空 `requestId` 与幂等对；不再有 `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL` 历史例外 | 本次方案 A 裁定；`STAGE3_EVENT_SCHEMA.md` §15.1/§15.5 |
| R-24 | 旧 `MIGRATION_IMPORT` 的 `requestId == MigrationID` 无 Manifest 输入 | **方案 A**：`MIGRATION_IMPORT` 命令彻底删除，不再需要 Manifest、MigrationID 或 3.6 Migration 校验 | 本次方案 A 裁定 |
| R-25 | V1 历史 `IdempotencyResult.SchemaVersion=1` 与 V2 `schemaVersion=2`、V1 `MatchesSummary=nil` 与 V2 非 null 数组规则冲突 | **方案 A**：V2 在线结果统一 `schemaVersion=2`；不再有迁移历史结果 `schemaVersion=1` 例外；`matchesSummary` 在 ORDER 分支必须存在且不得为 null（可为 `[]`） | 本次方案 A 裁定 |
| R-26 | V1 `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL` 可无幂等键写入，与 V2 在线命令强制幂等对冲突 | **方案 A**：V2 所有 10 个在线命令统一强制幂等对存在；V1 旧写入规则只保留在未改动的 Stage 2 代码中，不进入 V2 协议 | 本次方案 A 裁定 |
| R-27 | 旧 Migration 的 V1 `IdempotencyResult.WALSequence` 映射冲突 | **方案 A**：取消 V1→V2 Migration 后不再存在 Source→Target WALSequence 映射问题；V2 `idempotencyResult.walSequence` 必须等于所在 Batch 的 `walSequence` | 本次方案 A 裁定 |

## 4. Stage 3.1 范围边界

### 4.1 允许范围（Stage 3.1 规格闭合范围；实施需另行授权）

- V2 Event Envelope / V2 EventBatch DTO 与封闭 enum 白名单。
- V2 严格 Schema Decoder：版本分发、未知字段、重复 JSON key、未知 enum、缺必填、null/0/缺省、整数溢出/宽度。
- V1/V2 WAL Codec 隔离；当前 V1 回归测试保留为运行基线，方案 A 取消 V1 golden 要求。
- `wal.WAL.NextSequence`、`wal.WAL.AppendExpected`（V1）与 `wal.WAL.AppendExpectedV2`（V2）原子序号检查 + fsync + 实际序号返回。
- V2 Batch 类型与 WAL 记录读路径（§5.7）。
- 上述能力的专项测试与 Stage 2 全量回归。

### 4.2 明确不在 3.1 范围

- 不切换 `engine/execution.go` 的在线 `commitBatch` 为 V2 Candidate Apply 协议。
- 不实现 V2 领域 `ApplyBatch`、AccountVersionChanges 业务校验、Settlement Group、Ledger/Reservation/Posting 复算。
- 不实现 Account / Asset / Balance 业务功能、Journal / Posting、Reservation、Funded Order、Trade Settlement、手续费。
- 不实现 V2 Snapshot、V1→V2 Migration（方案 A 已取消该目标）、只读 WAL Scanner、Generation / CURRENT / Marker / Manifest。
- 不进入 Stage 3.2；CodeBuddy 实施时不得修改 `README.md`、`CHANGELOG.md` 或六份 `docs/STAGE3_*.md`（2026-12-18 规格闭合修订由 maintainer 完成，不属于实施动作）。
- 不 Commit、Push、合并、部署、接入真实资金。

### 4.3 为什么 3.1 不切换 `commitBatch`

`AppendExpected` 与 Candidate Apply 是 V2 提交协议的两个部分。V2 Candidate Apply 依赖 V2 领域 Apply / `AccountVersionChanges` / Settlement 等语义，而这些属于 3.2+ 分阶段门槛。若 3.1 直接改 `commitBatch`，会让 V1 在线写路径提前承担尚未实现的 V2 Apply 语义，违反「每阶段独立计划、授权、实施、验收」。

因此规格闭合版保留以下边界：

- 3.1 只把 `AppendExpected` / `AppendExpectedV2` 作为 **WAL 层能力 + 确定性并发/故障测试**交付；
- `engine/execution.go` 保持 Stage 2 V1 的 `validateCandidateBatch → WAL.Append → ApplyBatch → atomic publish`；
- 首个在线 V2 命令接入时，再单独授权「Candidate Apply → AppendExpected → 发布同一 Candidate」的 Engine 切换，作为 3.1b 或 3.2 前置子阶段。

## 5. 规范性实施规格（规格闭合版）

> 2026-12-18：V2 payload 的完整字段类型/presence/枚举矩阵以 `STAGE3_EVENT_SCHEMA.md` 的“Stage 3.1 契约闭合补充（2026-12-18，规范性）”§15 为唯一 Schema 来源；本节只固定 Stage 3.1 的 Go 类型、接口和验收口径。

### 5.1 版本分发与 V1 运行代码边界（方案 A 修订）

1. Decoder 先解析最外层 `schemaVersion`；`1` 走当前 V1 DTO，`2` 走 V2 DTO，其他值按版本错误拒绝（原 `ErrUnsupportedSchemaVersion` 语义保留给 V2 帧内未知版本）。
2. 当前 Stage 2 V1 代码保留为运行基线，`wal/codec.go` 的 `payloadBatch` / `payloadEvent` / 7 种事件显式分发 / `json.Unmarshal` 语义不改；不得先解到 V2 DTO 再靠零值补齐。
3. **方案 A 取消要求**：不再要求 V1 golden fixture、V1 历史字节兼容测试、`LEGACY` 迁移表示、`MIGRATION_IMPORT` 命令、V1 兼容命令空 `requestId`/缺省幂等对例外、V1 混合 WAL 与 V1→V2 Migration。现有 V1 回归测试保留，作为 Stage 2 运行基线。
4. V1 与 V2 严格隔离：严格拒绝未知字段、重复 JSON key 等规则仅适用于 V2；V1 路径继续使用原 `json.Unmarshal` 语义，不反向施加 V2 严格规则。

### 5.2 V2 EventBatch DTO 与可选矩阵

Go 类型归属：V2 DTO 位于 `wal/schema_v2.go`（`package wal`），`domain/*` 在 3.1 不修改；Batch 类型为 `wal.V2EventBatch`，WAL 读路径见 §5.7。

固定 JSON 字段（lowerCamelCase）：

```text
schemaVersion, walSequence, commandSequence, commandType, requestId,
idempotencyKey, events, createdAt, idempotencyResult, accountVersionChanges
```

| 字段 | 必填性 | 约束 |
| --- | --- | --- |
| `schemaVersion` | 恒必填 | `=2` |
| `walSequence` | 恒必填 | `uint64 >=1`，由 WAL 权威分配 |
| `commandSequence` | 恒必填 | `uint64 >=1`，成功状态变更 Batch 必须有 |
| `commandType` | 恒必填 | §5.4 封闭字符串 |
| `requestId` | 恒必填 | string；**方案 A 统一要求所有 10 个在线命令 `requestId` 非空**，Stage 3.1 Codec 直接拒绝空值；无 V1 历史兼容例外，无 `MIGRATION_IMPORT` |
| `events` | 恒必填 | 非空数组；元素 `{type,data}` |
| `createdAt` | 恒必填 | `int64 Unix ms`，非负 |
| `accountVersionChanges` | 恒必填 | 数组，可为空 `[]`；不得 null；元素 `{accountId,expectedSequence,newSequence}`（`accountId` 为唯一规范 JSON key，`accountID` 不接受为别名；Go 结构字段名可保留为 `AccountID`，对应 JSON tag 必须为 `accountId`），按 `accountId` 严格升序、无重复；结构要求 `newSequence == expectedSequence+1` 且无溢出 |
| `idempotencyKey` | 恒必填（方案 A） | **所有 10 个在线命令必须同时存在 `idempotencyKey` 与 `idempotencyResult`**，且 `idempotencyKey` 非空；不允许成对缺省；无 `MIGRATION_IMPORT` |
| `idempotencyResult` | 恒必填（方案 A） | 必须与 `idempotencyKey` 成对出现，不得缺省或 null；校验 `key`、`scope`、`resultKind` 与 Batch 映射一致 |

严格解码拒绝：未知字段、重复字段、未知 enum、缺恒必填字段、mixed idempotency pair、null/0 伪装缺省、非法零值、非法引用。**方案 A**：所有 10 个在线命令都要求非空 `requestId`、成对存在且非空的 `idempotencyKey` 与 `idempotencyResult`；不再有 V1 兼容命令例外，不再有 `MIGRATION_IMPORT`。出现幂等结果时须满足 `idempotencyResult.scope == commandType`、`resultKind` 映射一致、`walSequence`/`commandSequence` 一致。

### 5.3 V2 Event Envelope 与 payload 字段优先级

`events` 元素：

```text
{ "type": "<EventType>", "data": { ...V2 Event Envelope... } }
```

`data` 为 V2 Event Envelope 序列化对象，固定 JSON key（全部必须出现，不得缺省）：

```text
eventSequence, schemaVersion, eventType, payloadVersion, scope, market, timestamp, payload
```

约束：

- `type == data.eventType`；
- `schemaVersion=2`、`payloadVersion=1`（第一版）；
- `scope=GLOBAL` 时 `market` 必须存在且值为 `""`（不能省略、不能 null）；`scope=MARKET` 时 `market` 必须非空且存在；
- 禁止根据 `market` 是否为空推断 `scope`；
- `payload` 为事件专属对象，按 `eventType` 使用强类型结构解码，禁止 `map[string]any` 透传；未知字段拒绝；
- `timestamp` 为 `int64`、`eventSequence` 为 `uint64`，负时间戳 / 0 序号拒绝。

**payload 字段来源优先级（2026-12-18 规格闭合）**：

| 优先级 | 来源 | 适用范围 | 冲突处理 |
| --- | --- | --- | --- |
| 1 | `STAGE3_EVENT_SCHEMA.md` “冻结协议总则” + “Stage 3.1 契约闭合补充（2026-12-18，规范性）” §15 | 全部 V2 payload 精确 JSON key、类型、presence、枚举、零值和迁移兼容规则 | 最高优先级；逐字段按 §15.4 执行，不得自行解释 |
| 2 | `STAGE3_EVENT_SCHEMA.md` 冻结协议 `### 10` / `### 11` | 通用类型宽度、Hash 编码和 ManagementResult 类型 | 与 §15 冲突时以 §15 为准 |
| 3 | `STAGE3_MIGRATION_DESIGN.md` | 已按方案 A 标记历史归档 | 不再作为 3.1 实施依据 |
| 4 | 各文档 `## 本轮契约补充` 与早期章节 `STAGE3_ARCHITECTURE.md`/`STAGE3_APPLY_DESIGN.md` | 业务语义、Apply、账务与 Settlement 约束 | 不覆盖 §15 的 V2 结构与枚举；仅补充业务层不变量 |
| 5 | `domain/*` V1 struct / `wal/codec.go` | **仅 schemaVersion=1 的 V1 路径** | 禁止用于 V2 payload 解码、编码或零值补齐 |

按 EventType 的字段来源：

| EventType 组 | 规范字段来源 | V1 `domain` struct 是否适用 |
| --- | --- | --- |
| `OrderAccepted`、`OrderRejected`、`OrderOpened`、`TradeExecuted`、`OrderPartiallyFilled`、`OrderFilled`、`OrderCanceled` 的 V2 版本 | `STAGE3_EVENT_SCHEMA.md` §15.4.1（方案 A 修订）+ 冻结协议 §7 + 本轮契约补充 | 否；V2 唯一 `Origin=FUNDED`，`accountId>=1`；`LEGACY` 已删除 |
| `AccountCreated`、`AccountStatusChanged`、`AssetCreated`、`AssetStatusChanged`、`FundsModePrepared`、`FundsTradingActivated`、`SimulatedCreditApplied`、`JournalPosted`、`ReservationCreated`、`ReservationConsumed`、`ReservationReleased`、`TradeSettled` | 冻结协议总则 §5/§6/§7/§8 + §10/§11 + 本轮契约补充；正文 §6 仅在上述未覆盖字段时补充 | 否；V2 为独立新 DTO |

处理规则：

- 同一字段在多来源出现冲突时，按 1→5 优先级取高者；2026-12-18 闭合后若实施仍发现 §15 内部冲突，必须暂停并提交新的差异报告。
- V1 `payloadEvent.data` 是完整事件 struct（含 `EventMeta`），无 `EventType` 字段；V2 `data` 含 `eventType`。两条路径必须 Codec 隔离，不得共用同一 `decodeEvent` 分发。
- 上表与 `STAGE3_EVENT_SCHEMA.md` §15.4 的精确字段表为最终裁定；不得由实施者自行解释未列字段。

### 5.4 封闭 enum 白名单（解决 R-01 / R-08）

**V2 EventType（12 新增 + 7 兼容订单事件）**

```text
AccountCreated, AccountStatusChanged, AssetCreated, AssetStatusChanged,
FundsModePrepared, FundsTradingActivated, SimulatedCreditApplied,
JournalPosted, ReservationCreated, ReservationConsumed,
ReservationReleased, TradeSettled,
OrderAccepted, OrderRejected, OrderOpened, TradeExecuted,
OrderPartiallyFilled, OrderFilled, OrderCanceled
```

**V2 在线 CommandType（10）**

```text
PLACE_LIMIT, PLACE_MARKET, CANCEL,
CREATE_ACCOUNT, CHANGE_ACCOUNT_STATUS,
CREATE_ASSET, CHANGE_ASSET_STATUS,
SIMULATED_CREDIT, PREPARE_FUNDS_MODE, ACTIVATE_FUNDS_TRADING
```

离线内部命令：**方案 A 取消**（原 `MIGRATION_IMPORT` 删除；V2 CommandType 白名单只保留 10 个在线命令）。

**V2 Idempotency Scope（3 V1 + 7 V2）**

```text
PLACE_LIMIT, PLACE_MARKET, CANCEL,
CREATE_ACCOUNT, CHANGE_ACCOUNT_STATUS,
CREATE_ASSET, CHANGE_ASSET_STATUS,
SIMULATED_CREDIT, PREPARE_FUNDS_MODE, ACTIVATE_FUNDS_TRADING
```

**ResultKind（8）**

```text
ORDER, ACCOUNT_CREATED, ACCOUNT_STATUS_CHANGED, ASSET_CREATED,
ASSET_STATUS_CHANGED, CREDIT_APPLIED, FUNDS_MODE_PREPARED,
FUNDS_TRADING_ACTIVATED
```

**Event Envelope Scope**：`GLOBAL`、`MARKET`。  
**JournalSourceType**：`ORDER_FUNDING`、`TRADE_SETTLEMENT`、`ORDER_CANCELLATION`、`SIMULATED_CREDIT`。  
**ReservationEntry.SourceType**：`ORDER_FUNDING`、`TRADE_SETTLEMENT`、`ORDER_CANCELLATION`。  
**MutationType**：`CREATED`、`CONSUMED`、`RELEASED`。  
**ReservationEntry.Reason**：`ORDER_FUNDING`、`TRADE_SETTLEMENT`、`ORDER_CANCELLATION`、`PRICE_IMPROVEMENT`。管理事件审计 `reason` 为非空字符串，不套用该闭集。  
**Direction**：`DEBIT`、`CREDIT`。  
**LedgerAccountCode**：`USER_AVAILABLE`、`USER_RESERVED`、`EXCHANGE_CUSTODY`、`EXTERNAL_CLEARING`、`FEE_REVENUE`。  
**Side**：`BID`、`ASK`。  
**OrderType**：`LIMIT`、`MARKET`。  
**OrderRejectedReason**：`INSUFFICIENT_LIQUIDITY`。  
**OrderCanceledReason**：`CANCELED`。  
**Actor**：`CLIENT`、`SYSTEM`、`MIGRATION`。  
**Order Origin**：**方案 A 只保留 `FUNDED`**；`LEGACY` 从 V2 协议与 DTO 中删除，V2 订单事件一律要求 `origin=FUNDED`、`accountId>=1`，`OrderRejected` 的 `reservationId=0`，其余订单事件 `reservationId>=1`。

未知值一律拒绝；V1 EventType/CommandType/Scope 字符串值与语义不得重命名、重编号或重解释。

### 5.5 V2 IdempotencyResult DTO 与 ResultKind 字段矩阵（解决 R-03，最终裁定）

- V1 `domain.IdempotencyResult` 保持原 Go struct、无 json tag、Go 默认字段名、`[32]byte` 数组、`ExpiresAt *int64`、`MatchesSummary []MatchSummary` 的全部字节语义。
- V2 使用独立 DTO `wal.V2IdempotencyResult`，不复用 V1 struct 直接编码。V2 JSON key 统一使用 lowerCamelCase；嵌套对象同样使用 lowerCamelCase（V1 的 `HTTPStatus`/`Outcome`/`Message`/`MakerOrderID`/`Price`/`Size` 等 Go 默认字段名仅用于 V1 路径）。
- `executionStatus` 仍为 `SUCCEEDED` / `REJECTED`；`expiresAt=null`、`retentionPolicy=permanent`；不做过期过滤或清理。
- `requestHash` 与 `configHash` 为 `[32]byte`，JSON 编码为恰好 32 个 `0..255` 整数数组，禁止 hex/base64 字符串。

**公共字段（所有 ResultKind 恒必填）**：

```text
clientId, key, scope, requestHash, executionStatus, originalResponseSummary,
walSequence, eventSequenceStart, eventSequenceEnd, commandSequence,
createdAt, expiresAt, retentionPolicy, schemaVersion, resultKind
```

**嵌套对象字段固定（A-03 补全）**：

- `originalResponseSummary`：必填对象 `{httpStatus, outcome, message}`，三字段必填、类型分别为 int32 / 非空 string / string，未知字段拒绝；它不是 HTTP 原始响应字节。
- `matchesSummary`：必填数组（允许 `[]`，不得 null）；每个元素固定 `{makerOrderId, price, size}`，三字段必填、不得 null、未知字段拒绝；`makerOrderId` 为 `uint64 >0`，`price` 为 `int64`（PriceTicks，>0），`size` 为 `int64`（QtyUnits，>0）。该结构与 V1 `MatchSummary` 语义对应，但 V2 使用 lowerCamelCase JSON key。

其中 `expiresAt` 必须存在且为 `null`；`retentionPolicy` 必须为 `"permanent"`；**方案 A 下 V2 在线结果一律 `schemaVersion=2`，不再保留 `schemaVersion=1` 的历史迁移例外**；`scope` 只允许 §5.4 的 V2 Idempotency Scope 值。

**分支字段存在性矩阵（逐 ResultKind 固定）**：

| ResultKind | `orderId` | `matchesSummary` | `managementResult` |
| --- | --- | --- | --- |
| `ORDER` | 必填，`uint64 >0` | 必填，JSON 数组（允许空 `[]`，不得 null） | 必须缺省（不得出现，也不得为 null） |
| `ACCOUNT_CREATED` | 必须缺省 | 必须缺省 | 必填对象，仅匹配 `ACCOUNT_CREATED` 分支 |
| `ACCOUNT_STATUS_CHANGED` | 必须缺省 | 必须缺省 | 必填对象，仅匹配 `ACCOUNT_STATUS_CHANGED` 分支 |
| `ASSET_CREATED` | 必须缺省 | 必须缺省 | 必填对象，仅匹配 `ASSET_CREATED` 分支 |
| `ASSET_STATUS_CHANGED` | 必须缺省 | 必须缺省 | 必填对象，仅匹配 `ASSET_STATUS_CHANGED` 分支 |
| `CREDIT_APPLIED` | 必须缺省 | 必须缺省 | 必填对象，仅匹配 `CREDIT_APPLIED` 分支 |
| `FUNDS_MODE_PREPARED` | 必须缺省 | 必须缺省 | 必填对象，仅匹配 `FUNDS_MODE_PREPARED` 分支 |
| `FUNDS_TRADING_ACTIVATED` | 必须缺省 | 必须缺省 | 必填对象，仅匹配 `FUNDS_TRADING_ACTIVATED` 分支 |

管理分支 `OrderID=0`、`MatchesSummary` 为空只作为**领域模型内存零值**存在，不出现于 V2 JSON；管理分支不得编码 `orderId`、`matchesSummary` 的 0/[]/null/空字符串来伪装缺失。

**ManagementResult 判别 Union 字段矩阵**（全部字段必填、仅允许本表字段；JSON key 为 lowerCamelCase）：

| ResultKind | `managementResult` 字段及约束 |
| --- | --- |
| `ACCOUNT_CREATED` | `accountId` (uint64 >0)、`accountType` (`USER`/`SYSTEM`) |
| `ACCOUNT_STATUS_CHANGED` | `accountId` (uint64 >0)、`previousStatus`、`newStatus` (`ACTIVE`/`FROZEN`) |
| `ASSET_CREATED` | `assetId` (string)、`scale` (uint8, 0–18) |
| `ASSET_STATUS_CHANGED` | `assetId` (string)、`previousStatus`、`newStatus` (`ACTIVE`/`DISABLED`) |
| `CREDIT_APPLIED` | `creditId`、`journalId`、`accountId` (uint64 >0)、`assetId` (string)、`amount` (int64 >0) |
| `FUNDS_MODE_PREPARED` | `controlVersion` (uint64)、`configHash` ([32]byte 整数数组)、`fundsModeEnabled=true`、`fundsTradingEnabled=false` |
| `FUNDS_TRADING_ACTIVATED` | `controlVersion` (uint64)、`configHash` ([32]byte 整数数组)、`fundsModeEnabled=true`、`fundsTradingEnabled=true` |

分支匹配规则：Strict Decoder 先读取 `resultKind`；`resultKind=ORDER` 时 `managementResult` 必须缺省；其他 ResultKind 时 `managementResult` 必须存在，且其字段集合必须与对应分支字段（必填字段全部存在，不得出现其他分支字段）完全一致。`resultKind` 本身恒必填，不得缺省。

**本矩阵与此前裁定的关系（规格闭合裁定）**：`STAGE3_EVENT_SCHEMA.md` 的 2026-12-18 闭合补充 §15.3 已同步本矩阵，消除了冻结协议 §3 的文字张力。公共字段保留；`orderId`/`matchesSummary` 在管理分支仅在内存为零/空，不在 JSON 出现。按本矩阵和 §15.3 执行，不得另行解释。

### 5.6 V2 严格 Decoder

1. `json.Decoder` + `UseNumber()` 或等价 Token 级解析；**禁止经 `float64` 中转**。
2. 先读最外层 `schemaVersion`，再分发 V1/V2 DTO。
3. 重复 JSON key 检测：对象级 Token/原始扫描，**覆盖整个 V2 文档及所有嵌套对象**（含 `events[].data`、`payload`、`idempotencyResult`、`managementResult`、`accountVersionChanges[]`）；发现重复立即拒绝；不能依赖 `json.Unmarshal` 的最后值覆盖语义。
4. V2 使用 `DisallowUnknownFields` 或等价白名单校验；`payload`、`idempotencyResult` 内部同样拒绝未知字段。
5. 整数字段：
   - `uint64`：非负、无小数/指数形式、<= MaxUint64；
   - `int64`：无小数/指数形式、>= MinInt64 且 <= MaxInt64；业务金额再按 §12 §6 要求 >0；
   - `uint8` / `uint32` / `[32]byte` 数组元素按各自宽度检查；
   - 溢出、负值、超精度、零 TradeQuote、非法零值一律拒绝。
6. 缺省 / null / 0 区分：非适用字段必须缺省；可空字段 `expiresAt` 第一版必须存在且为 `null`；不能用 `0` 掩盖缺失引用；Envelope 固定 key 全部必须出现（`GLOBAL` 时 `market` 为 `""`）。
7. `type == data.eventType`；`accountVersionChanges` 排序、无重复且每项 `newSequence == expectedSequence+1`（3.1 只校验结构；与 `AffectedAccounts` 集合一致留待 3.2+ Apply）。
8. 拒绝规则以 §5.2/§5.3/§5.5/§5.6、冻结协议 §10/§11 及 `STAGE3_EVENT_SCHEMA.md` §15 为准；未明确允许的 JSON key 在 V2 对象中一律视为未知字段拒绝。
9. **presence 语义（A-02 补全）**：V2 Decoder 必须以 Token 级 key 存在性跟踪与原始值检查区分“缺省 / 显式 null / 空字符串 / 空数组 / 0”，不得依赖 Go 指针/slice 的默认解组结果；V2 编码路径同样必须执行 §5.2/§5.3/§5.5/§5.6 的结构与 payload 强类型校验，见 §5.7。

### 5.7 V2 Batch 类型与 WAL 读路径（修订补全）

**问题背景**：`domain/*` 在 3.1 不修改，V2 DTO 归属 `wal/schema_v2.go`（`package wal`）。因此 `domain.EventBatch` 无法承载 V2 字段（`accountVersionChanges`、Envelope `eventType/scope/payloadVersion`、V2 订单 `origin/accountId/reservationId` 等）；也不能用 `AppendExpected(expected, batch domain.EventBatch)` 通过 `batch.SchemaVersion` 分发 V2 编码。现有 `wal.Open/Scan/ReadAll/ReadFrom` 也只调用 V1 `decodePayload` 并返回 `domain.EventBatch`，V2 记录写入后无法重新打开或读回。修订如下：

**V2 类型（`wal/schema_v2.go`）**：

```go
type V2EventBatch struct {
    SchemaVersion         uint8
    WALSequence           uint64
    CommandSequence       uint64
    CommandType           string
    RequestID             string
    IdempotencyKey        *string              // nil 仅表示缺省；方案 A 下所有在线命令必须非 nil
    Events                []V2Event            // 非空；元素 {Type, Data}，Data 为 V2EventEnvelope
    CreatedAt             int64
    IdempotencyResult     *V2IdempotencyResult // nil 表示缺省；与 IdempotencyKey 成对
    AccountVersionChanges []AccountVersionChange
}

type V2Event struct {
    Type string            // 必须 == Data.EventType
    Data V2EventEnvelope
}

type V2EventEnvelope struct {
    EventSequence  uint64
    SchemaVersion  uint8
    EventType      string
    PayloadVersion uint8
    Scope          string
    Market         string
    Timestamp      int64
    Payload        json.RawMessage // 按 EventType 严格解码为对应强类型 payload 结构
}

type AccountVersionChange struct {
    AccountID       uint64
    ExpectedSequence uint64
    NewSequence     uint64
}
```

`V2EventBatch` 的 JSON tag 与 §5.2 固定字段一一对应；缺省/空值由指针与严格 Decoder 区分，不允许用零值补齐。`V2IdempotencyResult`、payload 强类型结构同样定义在 `wal/schema_v2.go`（或同包内分文件），不进入 `domain` 包。

**presence 与编码校验规则（A-02 补全）**：

1. 指针与 slice 只是 Go 内存表示，不得依赖 `encoding/json` 默认解组区分缺省/null/空值；V2 Decoder 必须使用 Token 级 key 存在性跟踪与原始值检查，明确拒绝：缺省恒必填字段、显式 null（`idempotencyKey`、`idempotencyResult`、`events`、`accountVersionChanges`、`matchesSummary` 等）、空字符串伪装缺省（**所有 10 个在线命令的 `requestId` 必须非空；`SimulatedCreditApplied` payload 的 `requestId` 必须非空；出现的 `idempotencyKey` 必须非空**）、空数组伪装 `events`。`accountVersionChanges` 允许 `[]` 但 key 必须存在。**方案 A 下所有 10 个在线命令必须同时存在 `idempotencyKey` 与 `idempotencyResult`；不再有 V1 兼容命令缺省例外和 `MIGRATION_IMPORT`。**
2. V2 编码路径必须先执行与 Decoder 相同的结构性校验（§5.2/§5.3/§5.5/§5.6、冻结协议 §10/§11 及 `STAGE3_EVENT_SCHEMA.md` §15），包括按 `EventType` 将 `Payload` 严格解码/校验为强类型结构，再 `json.Marshal`；`AppendExpectedV2` 对校验失败的 Batch 返回 `ErrInvalidPayload`（wrapped）且不写入、不改变 `lastSeq`/`failed`；不得跳过校验直接落盘。
3. V1 路径保持原 V1 encoder 语义，不套用 V2 校验；V2 encoder 不得接受 `schemaVersion != 2`。

**WAL API（`wal/wal.go`）**：

```go
// 观察接口：返回 lastSeq+1，不预留序号。
func (w *WAL) NextSequence() (uint64, error)

// V1 路径：仅接受 domain.EventBatch（schemaVersion=1）。
func (w *WAL) AppendExpected(expected uint64, batch domain.EventBatch) (uint64, error)

// V2 路径：仅接受 V2EventBatch（schemaVersion=2）。
func (w *WAL) AppendExpectedV2(expected uint64, batch V2EventBatch) (uint64, error)

// 版本化读路径：按文件顺序返回带版本标签的记录；不做截断。
func (w *WAL) ScanRecords(fn func(Record) error) error
func (w *WAL) ReadAllRecords() ([]Record, error)
```

```go
type Record struct {
    WALSequence    uint64
    FrameTimestamp int64
    SchemaVersion  uint8
    V1             *domain.EventBatch // schemaVersion=1 时非 nil
    V2             *V2EventBatch      // schemaVersion=2 时非 nil
}
```

**导出错误标识（A-01 固定）**：

```go
var (
    ErrUnsupportedSchemaVersion = errors.New("wal: unsupported batch schema version")
    ErrBatchSchemaMismatch      = errors.New("wal: batch schema version does not match API")
    ErrExpectedSequenceMismatch = errors.New("wal: batch wal sequence does not match expected")
)
```

- `ErrUnsupportedSchemaVersion`：未知或不受支持的 `schemaVersion`（非 1/2，或在 V1/V2 帧内声明不支持的值）；`Open`、`ScanRecords`/`ReadAllRecords` 与 Append 路径明确失败。
- `ErrBatchSchemaMismatch`：V1 API（`Append`、`AppendExpected`、`Scan`、`ReadAll`、`ReadFrom`）传入 V2 记录、读取含 V2 记录的文件或在含 V2 记录的 WAL 上尝试 V1 追加；或 V2 API（`AppendExpectedV2`）传入 V1 记录。不得静默跳过或跨版本兜底。
- `ErrExpectedSequenceMismatch`：`AppendExpected` / `AppendExpectedV2` 中 `batch.WALSequence != expected`。
- 既有 `ErrSequenceMismatch` 继续仅表示 Frame header 与 payload `walSequence` 不一致，不得复用。

读路径规则：

1. `wal.Open` 必须用版本分发器校验每个完整帧（`schemaVersion=1` 走 V1 Decoder，`schemaVersion=2` 走 V2 严格 Decoder）。只有确认不完整尾记录沿用 Stage 2 的截断语义；完整帧的未知 `schemaVersion` 返回 `ErrUnsupportedSchemaVersion`，CRC/解码/结构错误直接失败，且**不截断**文件。
2. `ScanRecords` / `ReadAllRecords` 在已打开 WAL 上只读解码并产出 `Record`，**永不截断文件**；`V1` 与 `V2` 必须恰好一个非 nil，且与 `SchemaVersion` 一致；`FrameTimestamp` 为 Frame header 的 Unix-ms 时间戳。
3. 既有 `Append(batch)`、`Scan(fn)`、`ReadAll()`、`ReadFrom(startSeq)` **保持 V1 签名与语义**，但只能读取纯 V1 WAL；遇到 `schemaVersion=2` 记录时返回 `ErrBatchSchemaMismatch`；遇到未知版本返回 `ErrUnsupportedSchemaVersion`；不得静默跳过。
4. `AppendExpected`（V1）遇到 `batch.SchemaVersion != 1` 返回 `ErrBatchSchemaMismatch`；`AppendExpectedV2`（V2）遇到 `batch.SchemaVersion != 2` 返回 `ErrBatchSchemaMismatch`；两者不得互相兜底编码。
5. `NextSequence`/`AppendExpected*`/`ScanRecords` 在 `closed` 时返回 `ErrClosed`，在写入/fsync 失败后的 `failed` 状态返回 `ErrUnusable`；`LastWALSequence` 只读语义不变。
6. **方案 A：不再支持 V1→V2 混合 WAL 追加**。`wal.Open` 对已有 WAL 逐帧做版本分发并把 `schemaVersion=1/2` 都解码为 `Record`（读取兼容仅用于诊断当前文件），但任何**写入**路径不得向已有 WAL 追加另一 schema 的记录：`Append`/`AppendExpected`（V1）只能写空 WAL 或纯 V1 WAL，`AppendExpectedV2` 只能写空 WAL 或纯 V2 WAL；schema 不一致返回 `ErrBatchSchemaMismatch` 且不写、不推进 `lastSeq`。不再有“V1 尾部继续追加 V2 形成混合 WAL”的要求，测试不再把该路径标为 PASS。

### 5.8 `AppendExpected` / `NextSequence`

`wal.WAL` 新增 §5.7 所列接口。`AppendExpected(expected uint64, batch domain.EventBatch)` 与 `AppendExpectedV2(expected uint64, batch V2EventBatch)` 在 `w.mu` 锁内执行：

1. 检查 `closed` / `failed`；
2. 检查序号溢出（`w.lastSeq == math.MaxUint64` 时拒绝，不得回绕）；
3. 验证 `expected == w.lastSeq+1`；不一致时按既有 `Append` 分类返回明确序号错误（`expected == lastSeq` 且 `lastSeq != 0` → `ErrSequenceDuplicate`；`expected < lastSeq+1` → `ErrSequenceOutOfOrder`；`expected > lastSeq+1` → `ErrSequenceGap`）；
4. 验证 `batch.WALSequence == expected`，不一致返回 `ErrExpectedSequenceMismatch`（不得静默修改 expected）；
5. 通过对应版本 encoder 编码 payload（V1 走原 V1 encoder，V2 走 V2 encoder，不跨版本分发）；V2 encoder 必须先执行 §5.7 的结构校验与 payload 强类型校验，失败返回 `ErrInvalidPayload`（wrapped），不写入、不置 `failed`、不推进 `lastSeq`；
6. `buildRecord` 使用在线自动生成 Frame Timestamp；不再引入 Migration 历史 Frame Timestamp 接口；
7. `writeAll` 完整写入；`syncFn()` fsync；
8. 任一 write/fsync 失败置 `failed=true`，返回 `ErrWriteFailed` / `ErrSyncFailed`，不推进 `lastSeq`；
9. 成功更新 `lastSeq`、`records`，返回**实际序号**。

`NextSequence()` 在 `w.mu` 锁内返回 `lastSeq+1`：`closed` 返回 `ErrClosed`，`failed` 返回 `ErrUnusable`，`lastSeq == math.MaxUint64` 返回 `ErrSequenceOutOfOrder`（sequence exhausted）。该返回值只是观察值，不是预留凭证。

并发竞争同一 `expected`：只有一个成功；其余返回明确序号错误，且不修改 WAL `records`/`lastSeq`。Candidate/StateStore 不发布属于 3.1b/3.2 Engine 接入后的断言，3.1 WAL 层不得声称已覆盖 FZ-10b。V1 `Append(batch)` 保留且行为不变（Stage 2 运行基线）；`wal.Open` 的确认 torn-tail truncate 行为不变。

### 5.9 Replay expected（裁定记录，3.1 不实现 V2 Apply）

Live Commit 与 Replay 使用相同事件 Apply 语义。Replay 时：

```text
expected = 当前 Batch.WALSequence
         = StateStore.LastAppliedWALSequence + 1
         = Frame header WALSequence
```

三方不一致即启动失败，不跳过、不自动修复。Stage 3.1 仅记录该口径，不修改 `domain/apply.go` 或 `engine/persistence.go` 的 V1 Replay 行为。

### 5.10 QuoteScale / 类型迁移（裁定记录，3.1 不实现资金复算）

```text
QuoteScale = 10^QuoteAsset.Scale
QuoteAmount = floor(PriceTicks * QtyUnits * QuoteScale / (PriceScale * QtyScale))
```

- `PriceTicks` / `QtyUnits` 与 Stage2 `domain.PriceTicks` / `domain.QtyUnits` 一致，为 `int64`；
- V2 `Asset.Scale`、`Market PriceScale`、`QtyScale` 为 `uint8`，`Asset.Scale` 0–18；
- `QuoteScale` 为 `10^QuoteAsset.Scale` 的中间量，使用 `math/big` 或 checked arithmetic；`10^18` 在 `int64` 范围内，但中间乘积仍需溢出检查；
- V1 `MarketSpec` 的 `int64` scale 保留在当前 V1 运行代码；**方案 A 取消 V1→V2 Migration 后不再有迁移 preflight 规则**，V2 的 `uint8` 精度字段按自身协议约束；
- 本裁定与 `STAGE3_EVENT_SCHEMA.md` §15 的量纲一致；实施中若发现新冲突，必须先提交差异报告并暂停。

### 5.11 V1/V2 Codec 隔离

- V1 Codec：原始 `payloadBatch`、`payloadEvent`、7 事件显式分发、`json.Unmarshal` 语义；当前 V1 运行代码保留、不改字节；不再要求 V1 golden fixture 测试。
- V2 Codec：独立 V2 DTO（`V2EventBatch`/`V2EventEnvelope`/`V2IdempotencyResult` 等）、严格 Decoder、封闭 enum、`{type,data}`、ResultKind 字段矩阵。
- 共享的只有：最外层 `schemaVersion` 版本分发、WAL Frame v1 32B header / CRC32 / Unix-ms Timestamp、`AppendExpected*` 写入路径、`Record` 读路径的版本标签封装。
- 禁止把 V1 JSON 解到 V2 DTO 后靠零值补齐；禁止 V2 重编号、重命名或重解释 V1 字符串；禁止 V1 API 静默跳过 V2 记录。

## 6. 实施文件清单（本文件不实施代码）

| 文件 | 3.1 允许动作（若恢复授权） |
| --- | --- |
| `wal/schema_v2.go`（新增） | V2 DTO、`V2EventBatch`、`V2EventEnvelope`、`V2IdempotencyResult`、`Record`、封闭 enum、严格 decode helper、重复 key / 整数 Token 检查 |
| `wal/codec_v2.go`（新增） | V2 encode/decode、版本分发入口（V1/V2） |
| `wal/codec.go` | 保留当前 V1 运行代码，不改语义；方案 A 取消 V1 golden 证明要求 |
| `wal/wal.go` | 新增 `NextSequence`、`AppendExpected`、`AppendExpectedV2`、`ScanRecords`、`ReadAllRecords` 及导出错误标识 `ErrUnsupportedSchemaVersion`、`ErrBatchSchemaMismatch`、`ErrExpectedSequenceMismatch`；`Open` 接入版本分发校验；保留 `Append` / `Scan` / `ReadAll` / `ReadFrom` / `Close` 的 V1 行为 |
| `engine/persistence.go` | 仅在 3.1b/3.2 接入 V2 时扩展 `walHandle`；3.1 主体不改 |
| `engine/execution.go` | 3.1 **不改**；V1 `commitBatch` 保持 |
| `domain/*` | 3.1 **不改**；V1 `EventBatch` / `StateStore` / `ApplyBatch` 保持 |
| `engine/snapshot.go` | 3.1 **不改**；V2 Snapshot 属 3.6 |
| `main.go` / `server.go` | 3.1 **不改** |
| `wal/schema_v2_test.go`、`wal/codec_v2_test.go`、`wal/append_expected_test.go`（新增） | 3.1 专项测试（含 V2 Batch/读路径、ResultKind 矩阵、payload 字段优先级测试）；删除 `wal/testdata/v1_*` 与 `wal/codec_v1_golden_test.go`（方案 A） |
| 现有 `*_test.go` | 全部保留、不降低断言、不改测试代码；仅回归运行 |

## 7. 测试规格与验收矩阵

### 7.1 基线命令（实施完成后必须重新真实执行）

```bash
go test ./...
go test -count=1 ./...
go test -race ./...
go vet ./...
```

本文件不声明这些命令已为 Stage 3.1 通过；2026-12-17 的 PASS 只属于当前 V1 基线证据。

### 7.2 Stage 3.1 专项

| 主题 | 强制断言 |
| --- | --- |
| V1 运行基线（方案 A） | 保留现有 Stage 2 V1 回归测试；不再要求 V1 golden fixture、历史字节兼容测试或新 V1 数据编码要求 |
| V2 严格解码与 payload 闭合 | 未知字段、重复 JSON key（含嵌套对象）、未知 enum/版本/PayloadVersion、缺恒必填、mixed idempotency pair、null/0/缺省、整数溢出、超 32 数组 Hash、GLOBAL/MARKET 与 Market 匹配、`type == data.eventType`、Envelope 固定 key 必须存在；19 种 EventType 按 `STAGE3_EVENT_SCHEMA.md` §15.4 全字段 round-trip 与拒绝用例；`Side`/`OrderType`/`Actor`/Order reason 等闭合枚举；`accountVersionChanges` 排序、唯一且 `new==expected+1` |
| V2 Order 结构 | 7 个订单事件与 `TradeExecuted` 结构只接受 `Origin=FUNDED`；`accountId>=1`；`OrderRejected` 的 `reservationId=0`，其余订单事件 `reservationId>=1`；`LEGACY` 被拒绝 |
| V2 幂等矩阵 | 10 个在线命令 Scope/ResultKind 映射；**所有 10 个在线命令**结构必填幂等对且 `idempotencyKey` 非空、`requestId` 非空（Stage 3.1 Codec 直接拒绝空值）；无 V1 兼容命令例外、无 `MIGRATION_IMPORT`；`SimulatedCreditApplied` payload 的 `requestId` 非空 |
| ResultKind 与幂等结果 | 8 个 ResultKind 与 `managementResult` 唯一匹配；管理分支 `orderId`/`matchesSummary` 必须缺省；ORDER 分支 `managementResult` 必须缺省；管理分支未知字段/错误分支字段拒绝；`requestHash`/`configHash` 32 整数数组校验；V2 结果一律 `schemaVersion=2`，不再有 `schemaVersion=1` 迁移例外 |
| V2 Batch 类型与 WAL 读路径 | `AppendExpectedV2` 写入 V2 后 `Open` 成功；`ScanRecords`/`ReadAllRecords` 返回带版本标签 Record 且永不截断；V1 `Scan`/`ReadAll`/`ReadFrom` 遇 V2 记录明确报错不跳过；纯 V2 WAL 可正常读回；V1 与 V2 不得混写（`ErrBatchSchemaMismatch`）；未知 `schemaVersion`/完整损坏帧失败且不截断；确认 torn-tail 时 `Open` 保持原截断语义 |
| V1/V2 Codec 隔离 | 不得先解 V1 到 V2 DTO；未知 SchemaVersion 拒绝；V1 Replay 不补资金事实；V1/V2 编码路径互不兜底 |
| AppendExpected 并发 | 同一 expected 只有一个成功；失败不写/不发布；成功返回实际序号；锁内 `expected==last+1`；V1/V2 API schemaVersion 错配拒绝 |
| WAL 故障注入 | 部分写入、短写、fsync 失败、序号竞争、Close 与写入并发；失败实例 `ErrUnusable`；`NextSequence` closed/failed/溢出行为；写/fsync 不确定时 fail-stop 语义由后续 Engine 接入验证 |
| Stage 2 回归 | 现有 157 个顶层测试全部保留；Snapshot/Replay、幂等永久保留、真实子进程 SIGKILL、HTTP 重启与精度测试不得降级 |

### 7.3 FZ 验收口径拆分（解决与原 FZ-10/FZ-04/FZ-05 范围冲突）

原 `STAGE3_TEST_PLAN.md` §16 的 FZ 项混合了 WAL/Schema 层与 Engine/Apply 层断言。Stage 3.1 仅按以下拆分后的子项验收：

| 原 FZ | 3.1 可验收子项（**必须 PASS 才允许声称该子项通过**） | 3.1 范围外（`NOT COVERED`，不得声称 PASS） |
| --- | --- | --- |
| FZ-01 V1 兼容 | **方案 A 取消**：不再要求 V1 golden 字节兼容或 V1→V2 迁移兼容；保留当前 Stage 2 V1 回归测试作为运行基线 | 无 |
| FZ-02 幂等永久保留 | FZ-02a：V2 IdempotencyResult 中 `expiresAt=null`、`retentionPolicy=permanent` 的结构编码/解码；V2 结果一律 `schemaVersion=2`；现有 Stage 2 幂等回归不降级 | FZ-02b：V2 Apply/Lookup/Snapshot 全量幂等保留与无清理路径（归 3.2+/3.6） |
| FZ-03 V2 Scope/Command | FZ-03a：10 个在线 CommandType 与 V2 Idempotency Scope/ResultKind 映射白名单；未知值拒绝；**所有 10 个在线命令**结构必填幂等对且 `requestId`/`idempotencyKey` 非空（含拒绝用例）；`SimulatedCreditApplied` payload 的 `requestId` 非空校验 | FZ-03b：在线索引写入/查询、业务幂等索引冲突、永久保留查询（归 3.2+） |
| FZ-04 Result Union | FZ-04a：§5.5 与 `STAGE3_EVENT_SCHEMA.md` §15.3 的 ResultKind/ManagementResult 字段矩阵、唯一匹配、非适用字段缺省、未知字段/错误分支拒绝、Hash 32 数组与字段宽度校验 | FZ-04b：ID/金额/序号与幂等索引/Apply 的语义校验、持久化原结果返回（归 3.2+） |
| FZ-05 Envelope Scope | FZ-05a：Event Envelope Scope（GLOBAL/MARKET）与 Idempotency Scope 类型/字段隔离；GLOBAL `market=""`、MARKET 非空且 key 必现；未知 Scope 拒绝 | FZ-05b：MARKET 存在性/引用校验、Apply 语义校验（归 3.2+） |
| FZ-06 模拟入账 | 无 | 全部归 3.2+，3.1 `NOT COVERED` |
| FZ-07 Funding CREATED | 无 | 全部归 3.2+/3.4，3.1 `NOT COVERED` |
| FZ-08 零值 | 无 | 全部归 3.2+，3.1 `NOT COVERED` |
| FZ-09 Funded Order | 无 | 全部归 3.2+/3.5，3.1 `NOT COVERED` |
| FZ-10 AppendExpected | FZ-10a：WAL 层并发竞争同一 expected 仅一个成功；失败不写/不发布；成功返回实际序号；V1/V2 锁内 `expected==last+1` 校验；部分写/短写/fsync 失败 fail-stop（V1 用于当前运行基线，V2 用于新协议） | FZ-10b：Engine Candidate Apply → AppendExpected → 核对实际序号 → 发布同一 Candidate；发布不确定 fail-stop（归 3.1b/3.2） |
| FZ-11 来源唯一键 | 无 | 全部归 3.2+，3.1 `NOT COVERED` |
| FZ-12 Migration 保真 | **方案 A 取消**：不实现 V1→V2 Migration，相关验收项删除 | 无 |
| OS 崩溃 / 真实断电 / 硬件写缓存丢失 | 无 | 始终 `UNKNOWN`；SIGKILL 只证明进程崩溃 |

**禁止项**：Stage 3.1 验收**不得**把 FZ-03/FZ-04/FZ-05/FZ-10 的整体项标为 `PASS`；只能按上表子项标 `PASS`，范围外部分标 `NOT COVERED`，并在报告中引用拆分后的子项 ID。结果分类严格执行 `PASS / FAIL / UNKNOWN / NOT COVERED`；未执行不得标 PASS；模拟错误不得冒充真实 syscall / OS 故障。

## 8. R-15～R-19 后续阶段门槛与 Stage 3.1 已关闭裁定

### 8.1 R-15～R-19：后续阶段门槛（不阻塞 Stage 3.1）

| ID | 门槛内容 | 归属阶段 | 对 Stage 3.1 的约束 | 对应阶段实施前关闭要求 |
| --- | --- | --- | --- | --- |
| R-15 | RequestHash canonicalization 未落成命令 DTO | 3.2+ 在线命令接入 | Stage 3.1 不计算 RequestHash，仅在 DTO 承载 `[32]byte` 结构 | 3.2 命令 DTO 冻结前固定字段顺序、整数单位、字符串规范化与版本；禁止 Hash 原始 JSON 字节 |
| R-16 | `ConfigHash` 覆盖内容与规范化编码未定义 | 3.2+ 资金配置命令 / 3.6 | Stage 3.1 仅承载 `[32]byte` 结构，不计算、不校验原像 | 对应阶段实施前明确 Asset、MarketAssetBinding、Market 精度、系统科目账户配置的 canonical 编码与 SHA-256 输入范围 |
| R-17 | 旧 Migration Marker 未定义 | **方案 A 取消 V1→V2 Migration 后不再需要**（不再归属 3.6 门槛） | 不再实现 Migration Marker/Manifest/CURRENT |
| R-18 | V2 Snapshot 格式版本、SchemaVersion、全量 DTO、双路径参考验证 | 3.6 Snapshot/Recovery | Stage 3.1 不实现 V2 Snapshot | 3.6 实施前形成 V2 Snapshot 全量 DTO 与独立参考验证规格 |
| R-19 | 旧只读 Scanner 接口未定义 | **方案 A 取消 V1→V2 Migration 后不再需要**（不再归属 3.6 门槛） | `wal.Open` 保持当前 Stage 2 语义 |

上述 R-15～R-19 已最终裁定归属后续阶段，**不阻塞 Stage 3.1 实施与冻结**；但在各对应阶段实施授权前必须关闭，不得提前以未定语义实施，也不得将这些门槛误写为 Stage 3.1 待办或已通过。

### 8.2 Stage 3.1 最终裁定（已关闭）

| 项 | 最终裁定 |
| --- | --- |
| R-03 / §5.5 | 按 §5.5 的逐 ResultKind 字段矩阵执行：公共字段全分支保留；`ORDER` 分支要求 `orderId`/`matchesSummary` 且 `managementResult` 缺省；管理分支要求 `managementResult` 且 `orderId`/`matchesSummary` 缺省；`resultKind` 恒必填；`originalResponseSummary` 全分支保留；嵌套对象使用 lowerCamelCase |
| R-04 / §5.10 | `QuoteScale = 10^QuoteAsset.Scale`，`QuoteAmount = floor(PriceTicks * QtyUnits * QuoteScale / (PriceScale * QtyScale))`；使用 `math/big` 或 checked arithmetic，溢出/负值/零 TradeQuote 拒绝 |
| R-05 / §5.10 | 保留当前 V1 `MarketSpec.int64` 运行代码；V2 精度字段按 V2 协议单独约束；方案 A 不再有 V1→V2 Migration preflight |
| R-20 / §5.2 | V2 EventBatch 8 个字段恒必填；所有 10 个在线命令必须同时存在幂等对；`requestId`、`idempotencyKey` 均非空；无 V1 历史例外，无 `MIGRATION_IMPORT`；禁止 mixed/null/0 伪装 |
| D-03 / D-04 / D-09 | 方案 A 取消：`MIGRATION_IMPORT`、V1 兼容命令空 `requestId` 与缺省幂等对例外全部删除；10 个在线命令统一强校验 |
| D-08 | 方案 A：V2 在线结果一律 `schemaVersion=2`；不再有迁移历史 `schemaVersion=1` 例外；ORDER 分支 `matchesSummary` 必须非 null 数组（可为 `[]`） |
| D-10 | 方案 A 取消：不再有 V1→V2 WALSequence 映射；`idempotencyResult.walSequence == batch.walSequence` 由 V2 结构校验保证 |
| §5.1 / §5.11 | V1 路径保留 `json.Unmarshal` 宽松语义与历史字节兼容；严格拒绝未知字段/重复 JSON key 仅适用于 V2；V1/V2 Codec 严格隔离 |
| §5.7 | 闭合固定 `V2EventBatch`、`V2Event`、`V2EventEnvelope`、`V2IdempotencyResult`、`AccountVersionChange`、`Record` 类型，以及 `NextSequence`、`AppendExpected`（V1）、`AppendExpectedV2`（V2）、`ScanRecords`、`ReadAllRecords` 接口和导出错误 `ErrUnsupportedSchemaVersion`、`ErrBatchSchemaMismatch`、`ErrExpectedSequenceMismatch`；`ErrSequenceMismatch` 仅表示 Frame header 与 payload `walSequence` 不一致 |

## 9. 风险与阻塞

| 风险 | 控制 |
| --- | --- |
| 收紧 V1 解码导致当前 V1 运行基线被破坏 | V1/V2 Codec 隔离；V1 保持 `json.Unmarshal` 宽松语义，严格拒绝仅适用于 V2；方案 A 取消 golden fixture 与 V1 迁移兼容要求 |
| V2 DTO/字段/枚举自行发挥 | `STAGE3_EVENT_SCHEMA.md` §15.1～§15.6 与本节 §5.2～§5.7 固定；CodeBuddy 不得自行选择其他解释 |
| 方案 A 取消旧数据兼容 | 删除 `LEGACY`、`MIGRATION_IMPORT`、V1 兼容命令空 `requestId`/缺省幂等对例外、V1 golden fixture、混合 WAL 追加要求和 V1→V2 Migration 目标；当前 V1 运行代码保留 |
| V2 Batch 类型与 V1 `domain.EventBatch` 混淆 | §5.7 明确分离 `AppendExpected`（V1）与 `AppendExpectedV2`（V2）；读路径使用 `Record`；V1 accessor 不得静默跳过 V2 |
| `AppendExpected` 提前拖入 V2 Engine 语义 | §4.3 明确 3.1 不改 `commitBatch` |
| ResultKind 矩阵与冻结协议 §3 文字张力 | `STAGE3_EVENT_SCHEMA.md` §15.3 与本节 §5.5 已同步闭合，按闭合矩阵执行 |
| `QuoteScale` 量纲 | §5.10 / §8.2：保留 V1 `int64` 运行代码，V2 使用自身精度字段与 `math/big`/checked arithmetic；方案 A 无 Migration preflight |
| R-15～R-19 被误认为阻塞 Stage 3.1 | §8.1 明确归属 3.2+/3.6 阶段门槛，不阻塞 Stage 3.1；不得提前以未定语义实施 |
| 测试环境回环监听限制 | 验收需记录执行环境；沙箱失败不得写成代码 PASS |
| 缺少外部独立审查者 | 所有结论标注 `MAINTAINER REVIEW (NOT INDEPENDENT)`，用户最终验收 |

当前阻塞：

1. **方案 A 的 Stage 3.1 实现与测试已在工作区完成；最终验收与 Commit 授权待用户决定**。
2. 方案 A 规格与实现文件尚未进入 Git Commit；在用户授权 Commit 前，不能作为不可变实施基线（D-07）。
3. Stage 3.2～3.6 的剩余门槛（R-15/R-16/R-18）须在各对应阶段实施前关闭。
4. Commit / Push / 合并 / 部署仍逐项单独授权。

## 10. 结论与下一步

**结论**：本文件为 **2026-12-18 方案 A 修订后的 Stage 3.1 规格**：取消 V1 旧数据兼容与 V1→V2 Migration 要求，保留当前 Stage 2 V1 运行代码；V2 只接受 `FUNDED` 订单、统一要求所有在线命令的非空 `requestId` 与幂等对、不再有 `LEGACY` / `MIGRATION_IMPORT` / V1 golden / 混合 WAL / 历史幂等结果例外。R-15～R-19 中与 Migration 相关的旧门槛按方案 A 不再适用，其余后续门槛仍待各自阶段关闭。

下一步：

1. 等待用户审阅方案 A 修订后的规格、实现与测试证据；
2. 用户若授权，可将方案 A 文档与实现作为一次独立 Commit 固化基线（Commit 需单独明确授权）；
3. 用户最终验收后，再进行 3.1b/3.2 的 V2 Engine Candidate Apply 切换；
4. R-15/R-16/R-18 等剩余门槛在各自 3.2+/3.6 阶段实施前按 §8.1 关闭；Commit / Push / 合并 / 部署继续逐项单独授权。

## 11. 修订与授权记录

| 日期 | 事项 | 状态 |
| --- | --- | --- |
| 2026-12-18 | 用户授权建立 `docs/STAGE3_1_IMPLEMENTATION_SPEC.md`，输出 Stage 3.1 设计裁定与实施规格 | 历史记录 |
| 2026-12-18 | 用户曾最终验收本文件初版并授权 CodeBuddy 按 §4/§6/§7 实施 Stage 3.1 | **已撤销（历史记录）** |
| 2026-12-18 | 用户指令：撤销“方案已冻结 / 已验收”结论；本文件退回修订，补全 V2 Batch 类型与 WAL 读路径、payload 字段优先级表、ResultKind 字段矩阵，拆分 FZ 验收口径；单列 R-15～R-19 未决项；暂停 Stage 3.1 实施授权 | 历史记录 |
| 2026-12-18 | 按审核意见 A-01～A-03 完成规格小修：固定 WAL 新导出错误标识与错误语义、补充 V2 presence 与编码校验规则、补全 `matchesSummary` 嵌套字段；A-06 状态表述同步至 `docs/IMPLEMENTATION_STATUS.md` | 历史修订记录 |
| 2026-12-18 | 用户授权由 maintainer 自行审核定稿；发布 Stage 3.1 最终冻结版，关闭全部待定项，明确 R-15～R-19 为后续阶段门槛（§8） | 历史记录；由 2026-12-18 规格闭合版接续 |
| 2026-12-18 | 用户指出 Stage 3.1 仍不能开工；发布停工指令，CodeBuddy 确认暂停；maintainer 只读复核发现 D-01～D-10 | 历史记录 |
| 2026-12-18 | 用户授权形成差异报告并完成规格闭合；同步修订 `STAGE3_EVENT_SCHEMA.md`、`STAGE3_MIGRATION_DESIGN.md`、本规格与治理状态；关闭 D-01～D-10；Stage 3.1 实施仍未授权 | 历史记录（由方案 A 修订接续） |
| 2026-12-18 | 用户决定方案 A：取消旧数据兼容/迁移，保留当前 V1 运行代码；删除 `LEGACY`、`MIGRATION_IMPORT`、V1 golden、V1 兼容命令例外、混合 WAL 追加、V1→V2 Migration；V2 所有在线命令统一强校验 | **当前有效（方案 A 修订）** |

**本文件是 2026-12-18 方案 A 修订后的 Stage 3.1 规格，不是实施报告，不是独立审查 PASS，不是验收结论，也不构成 Stage 3.1 实施、Commit、Push、合并或部署授权。**
