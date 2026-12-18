# ARCHITECTURE_DECISIONS.md — 已确定的架构决策

> 文档类型：ADR 索引与冻结决策摘要。  
> 建立日期：2026-12-17。  
> 角色更新：2026-12-18 启用 maintainer 自审（非独立）机制，用户保留最终验收权；Codex maintainer 负责大脑工作，CodeBuddy 负责具体实施。  
> 状态更新：2026-12-18 用户指令暂停 Stage 3.1，CodeBuddy 已确认停工；用户随后授权 maintainer 形成差异报告并完成规格闭合（ADR-024）。`docs/STAGE3_1_SPEC_CLOSURE_REPORT.md` 关闭 D-01～D-10；`docs/STAGE3_1_IMPLEMENTATION_SPEC.md` 更新为“规格闭合版（可实施基线；实施未授权）”；详见 `docs/IMPLEMENTATION_STATUS.md`。  
> 目的：记录已经确定的架构决策，避免反复讨论或擅自修改架构；规范性协议以 `docs/STAGE3_EVENT_SCHEMA.md` 的冻结协议与 2026-12-18 闭合补充为准。  
> 权威关系：Stage 3 规范性条款以 `docs/STAGE3_EVENT_SCHEMA.md` 的“冻结协议总则（Stage 3 V2；规范性条款）”及其“Stage 3.1 契约闭合补充（2026-12-18，规范性）”为唯一来源；其他文档引用该附录时的章节编号不一致问题已由 maintainer 裁定，见本文 §4。源码与设计冲突时先提交差异报告并暂停，不静默改变历史协议。

## 1. 决策状态约定

| 状态 | 含义 |
| --- | --- |
| 已冻结（设计层） | 六份 Stage 3 设计文档已确定，但生产代码/测试尚未实现 |
| Stage 2 V1 已实现 | 当前 `stage3-design` / `dev` 源码中已有能力 |
| 待实施 | 设计已定，需单独授权后实施 |
| 退回修订（未冻结） | 方案已被用户退回修订或存在未决项，不得作为实施依据，需重新审核裁定（ADR-022 历史记录） |
| 最终冻结（可实施，历史状态） | maintainer 依用户授权完成自审并定稿的 Stage 3.1 实施规格（ADR-023；已由 ADR-024 规格闭合接续） |
| 规格闭合（实施未授权） | 差异报告与规格闭合已完成，可实施基线已同步；但 Stage 3.1 开工仍需用户另行明确授权（ADR-024） |
| MAINTAINER REVIEW (NOT INDEPENDENT) | maintainer 自审/差异复核结论，明确非独立验收；最终验收权归用户 |

## 2. 提交协议决策（不可混淆）

~~~mermaid
flowchart TD
  subgraph V1["Stage 2 V1（已实现）"]
    A1[候选 EventBatch 校验] --> A2[WAL Append + fsync] --> A3[ApplyBatch] --> A4[原子发布 StateStore] --> A5[返回结果]
  end
  subgraph V2["Stage 3 V2（设计协议历史基线，未实现；Stage 3.1 规格已闭合、实施未授权）"]
    B1[观察 WAL.NextSequence 得 expected] --> B2[Candidate Apply 使用 expected] --> B3[WAL AppendExpected + fsync] --> B4[核对实际序号] --> B5[发布同一 Candidate] --> B6[返回结果]
  end
~~~

- Stage 2 V1 WAL 只有 `Append(batch)`；`AppendExpected(expected, batch)` 是 V2 必须新增的接口。
- V2 的 expected 是观察值，不是预留凭证；必须在 WAL 自身锁内再次验证 `expected == lastSequence+1`。
- WAL 成功后发布前进程崩溃，重启 Replay 必须包含该 Batch；发布必须是不可失败原子切换，不得 WAL 成功后再运行可能失败的 Apply。
- 任一序号不一致、fsync 结果不确定或发布不确定，Engine fail-stop。
- `docs/STAGE2_2_ORDER_EVENT_MODEL.md` §13.2 明确禁止把 V2 Candidate Apply 协议回写为 Stage 2 已实现。

## 3. 已确定决策索引

> 状态列中的“已冻结（设计层）”指六份 Stage 3 设计文档的历史基线，不代表 Stage 3 整体已完整冻结：R-15～R-19 已裁定归属 Stage 3.2+/3.6 阶段门槛；Stage 3.1 已完成 2026-12-18 规格闭合（ADR-024），但实施未授权。

| ADR | 决策摘要 | 主要依据 | 状态 |
| --- | --- | --- | --- |
| ADR-001 | Engine 是交易状态唯一写入者；所有写经命令队列，查询读不可变快照；HTTP Handler 不直接改 StateStore / Orderbook / Balance / Journal / Reservation | `STAGE3_ARCHITECTURE.md` §2；`engine/engine.go` | Stage 2 V1 已实现；V2 延续 |
| ADR-002 | EventBatch 是 WAL 持久化与 Apply 的原子单位；WAL 是已提交状态变化事实；Journal/Posting 是不可变账务事实；Balance、Orderbook、Reservation 为派生投影 | `STAGE3_ARCHITECTURE.md` §2–3 | 已冻结（设计层），资金部分待实施 |
| ADR-003 | Stage 2 V1 与 Stage 3 V2 提交协议分离；V2 新增 `AppendExpected` 与 Candidate Apply，发布同一 Candidate | `STAGE3_APPLY_DESIGN.md` §1、§12；`STAGE3_EVENT_SCHEMA.md` 冻结协议 §1/§4 | V1 已实现；V2 待实施 |
| ADR-004 | 持久化或提交结果不确定时 fail-stop；fsync 失败、WAL 后 Apply 失败、内部 panic、序号不一致不得包装为业务拒绝 | 核心原则；`engine/persistence.go`、`engine/execution.go` | Stage 2 V1 已实现；V2 延续 |
| ADR-005 | Snapshot + WAL 增量 Replay 恢复；Replay 只按历史事件 Apply，不重新撮合、不重新规划、不分配新业务 ID；SnapshotState=Apply(WAL[1..SnapshotWALSequence]) | `STAGE3_ARCHITECTURE.md` §2；`STAGE3_MIGRATION_DESIGN.md` §6；`engine/persistence.go` | Stage 2 V1 已实现；V2 Snapshot 待实施 |
| ADR-006 | 幂等身份固定为 `(ClientID, Scope, Key)`；持久化 RequestHash、完整 `IdempotencyResult`、序号与永久保留语义；`ExpiresAt=nil`、`RetentionPolicy=permanent`；Lookup 不过滤过期、无清理路径 | `STAGE3_EVENT_SCHEMA.md` 冻结协议 §1/§3；`domain/events.go`、`domain/store.go` | Stage 2 V1 已实现；V2 扩展待实施 |
| ADR-007 | V1 IdempotencyResult 全部字段和类型原样保留；V2 新增 `ResultKind` 与判别 Union `ManagementResult`；非适用字段缺省而非用 0 表示缺失；`MIGRATION_IMPORT` 不进入在线幂等索引 | `STAGE3_EVENT_SCHEMA.md` 冻结协议 §2–3/§11 | 已冻结（设计层），待实施 |
| ADR-008 | 价格、数量、金额使用定点整数；JSON 边界使用 UseNumber / 原始十进制文本；禁止 float64 主路径、静默舍入、超精度、溢出、非法 tick/lot；`QuoteAmount=floor(PriceTicks*QtyUnits*QuoteScale/(PriceScale*QtyScale))`，用 `math/big` 或 checked arithmetic | `STAGE3_ARCHITECTURE.md` §7；`STAGE3_EVENT_SCHEMA.md` 冻结协议 §10；`domain/decimal.go` | Stage 2 V1 主路径已实现；资金金额复算待实施 |
| ADR-009 | V1/V2 版本隔离：Decoder 先读最外层 `SchemaVersion` 再选择 V1/V2 DTO；禁止把 V1 解到 V2 struct 后靠零值猜历史语义；V2 严格拒绝未知字段、重复 JSON key、未知 enum、缺必填、非法零值；缺省/null/0 区分 | `STAGE3_EVENT_SCHEMA.md` §1/§14、冻结协议 §4 | 已冻结（设计层），待实施 |
| ADR-010 | EventSequence、WALSequence、CommandSequence、OrderID、TradeID、JournalID、ReservationID、CreditID、Account.Sequence、OrderVersion、Reservation.Version、PlacementSeq 各自独立；禁止混用 | `STAGE3_EVENT_SCHEMA.md` §4/冻结协议 §4 | 部分 V1 已实现；V2 新增 ID 待实施 |
| ADR-011 | 普通内部成交是用户子账间直接转移，不经过 `EXCHANGE_CUSTODY`；Quote Journal：Buyer `USER_RESERVED` Debit → Seller `USER_AVAILABLE` Credit，价格改善退回 Buyer `USER_AVAILABLE`；Base Journal：Seller `USER_RESERVED` Debit → Buyer `USER_AVAILABLE` Credit；Quote/Base 分别单资产平衡；Apply 从 Trade/Order/Reservation 独立复算 Posting | `STAGE3_ARCHITECTURE.md` §5/§13；`STAGE3_APPLY_DESIGN.md` §5/§7；`STAGE3_EVENT_SCHEMA.md` 冻结协议 §8 | 已冻结（设计层），待实施 |
| ADR-012 | 每个 Funded Order 恰好一个 Reservation；守恒 `Initial=Remaining+Consumed+Released`；ReservationEntry 只追加；`ReservationCreated` 唯一派生 CREATED Entry；Journal 与 ReservationEntry 使用不同 SourceType 集合与唯一键；模拟入账只产生 Credit + Journal，不产生 Reservation/Entry | `STAGE3_ARCHITECTURE.md` §6/§13；`STAGE3_EVENT_SCHEMA.md` 冻结协议 §5–6 | 已冻结（设计层），待实施 |
| ADR-013 | 每笔 Funded Trade 恰好一个完整 Settlement Group：`TradeExecuted`、`TradeSettled`、Quote Journal、Base Journal、双方 Reservation mutations 与 Maker/Taker Order transitions；`SettlementGroupID=TradeID`；Batch 末尾闭合；`BuyerReleasedQuote=0` 是合法摘要值但不生成零金额 Entry/Posting | `STAGE3_EVENT_SCHEMA.md` §8/§13、冻结协议 §8；`STAGE3_APPLY_DESIGN.md` §7 | 已冻结（设计层），待实施 |
| ADR-014 | V1 历史订单在 V1 兼容视图及 Migration 目标 V2 WAL 中均表示为 `LEGACY`、`AccountID=0`、`ReservationID=0`；V2 Decoder 结构接受 `LEGACY|FUNDED`，V2 在线新单只允许 `FUNDED`，订单生命周期事件显式携带并校验不可变 Origin/AccountID/ReservationID；禁止跨 Origin 撮合；Funds flags 单向 `false,false→true,false→true,true`；激活前无活跃 Legacy | `STAGE3_ARCHITECTURE.md` §8/§13；`STAGE3_EVENT_SCHEMA.md` §15.4.1；`STAGE3_MIGRATION_DESIGN.md` §14.1 | 已冻结（设计层），并由 ADR-024 闭合迁移编码 |
| ADR-015 | Account.Sequence 由 Apply 根据实际 `AffectedAccounts` 计算；每个成功 Batch 中每个受影响既有账户恰好 +1；`AccountVersionChanges` 排序无重复且集合精确一致；新账户在 `AccountCreated` 初始化为 1，不进入变更列表 | `STAGE3_ARCHITECTURE.md` §9/§13；`STAGE3_APPLY_DESIGN.md` §8/§12 | 已冻结（设计层），待实施 |
| ADR-016 | `ApplyBatch` 是确定性纯函数：不访问 WAL、文件、HTTP、外部服务、时钟或随机数；不修改 current；Clone 深拷贝 map/slice/pointer 并保留 Orderbook/Limit/Order 共享引用拓扑；失败时 current 深层状态不变 | `STAGE3_APPLY_DESIGN.md` §2–3；`domain/apply.go`、`domain/store.go` | Stage 2 V1 已实现；V2 扩展待实施 |
| ADR-017 | Migration 使用独立只读 WAL Scanner，禁止使用会截断 torn tail 的 `wal.Open`；目标 WAL 从 1 包含完整转换历史；保留 Source→Target WAL/Event 映射、Frame Timestamp（Unix milliseconds）、`CommandSequence` 接续与完整 IdempotencyResult；Generation/CURRENT 按 fsync → rename → 目录 fsync 发布；CURRENT rename 后目录 fsync 失败为 UNKNOWN；V2 首次成功写入后禁止无条件回滚 | `STAGE3_MIGRATION_DESIGN.md` §1–13；`STAGE3_EVENT_SCHEMA.md` 冻结协议 §1 | 已冻结（设计层），待实施 |
| ADR-018 | 测试必须区分 PASS / FAIL / UNKNOWN / NOT COVERED；建立独立 Trading / Ledger / Reservation / Idempotency Reference，不复用生产 Planner、撮合、金额 helper、Balance Apply 或 Reservation Apply；SIGKILL 只证明进程崩溃，OS 崩溃/真实断电/硬件缓存丢失为 UNKNOWN | `STAGE3_TEST_PLAN.md` §1/§10/§14；`STAGE3_FINAL_ARCHITECTURE_REVIEW.md` §6/§9.3 | 长期规则；Stage 3 专项待实施 |
| ADR-019 | 保留 `stage3-design` 分支，不因切换工具合并到 `dev`；修改生产/测试/正式设计文档、Commit、Push、合并、部署均需分别明确授权；Codex maintainer 负责大脑/计划/复核/报告，CodeBuddy 负责具体实施；无外部独立审查者，采用 maintainer 自审（非独立），用户保留最终验收权 | 用户 2026-12-18 分工；`AGENTS.md` §6–7/§12 | 长期规则，2026-12-18 更新 |
| ADR-020 | V1 七种 EventType、三种 CommandType、三个 IdempotencyScope、V1 EventMeta.Market 非空、`[32]byte` JSON 数组编码、V1 WAL Frame 32B header / CRC32 / Unix-ms Timestamp 均保持历史字节与语义；V2 不得重编号、重命名或重解释 | `STAGE3_EVENT_SCHEMA.md` 冻结协议 §1/§10 | 已冻结（设计层）；V1 基线已实现 |
| ADR-021 | 没有外部独立审查者；所有 Codex maintainer 审查结论标注 `MAINTAINER REVIEW (NOT INDEPENDENT)`，不得写成 `INDEPENDENT REVIEW PASS`；用户保留最终验收权；具体代码实施由 CodeBuddy 在明确授权与 maintainer 文件清单内完成 | 用户 2026-12-18 授权；`AGENTS.md` §6；`docs/IMPLEMENTATION_STATUS.md` §7/§9 | 长期规则，已执行 |
| ADR-022 | 2026-12-18 用户撤销“方案已冻结 / 已验收”结论：`docs/STAGE3_1_IMPLEMENTATION_SPEC.md` 退回修订（补全 V2 Batch 类型与 WAL 读路径、payload 字段优先级表、ResultKind 字段矩阵，拆分 FZ 验收口径，单列 R-15～R-19），Stage 3.1 实施授权暂停 | 用户 2026-12-18 指令；`docs/STAGE3_1_IMPLEMENTATION_SPEC.md`；`docs/IMPLEMENTATION_STATUS.md` §7/§9 | 历史记录；由 ADR-023 接续 |
| ADR-023 | 2026-12-18 用户授权 maintainer 自行审核并输出可落地最终结果：`docs/STAGE3_1_IMPLEMENTATION_SPEC.md` 最终定稿并冻结为 Stage 3.1 可实施规格；最终裁定 R-03/R-04/R-05/R-20/V1 宽松语义/§5.7 类型与错误标识；R-15～R-19 归属 Stage 3.2+/3.6 后续阶段门槛，不阻塞 Stage 3.1；生产代码尚未开始 | 用户 2026-12-18 授权；`docs/STAGE3_1_IMPLEMENTATION_SPEC.md` 历史冻结版；`docs/IMPLEMENTATION_STATUS.md` §7/§10 | 历史记录；由 ADR-024 接续 |
| ADR-024 | 2026-12-18 用户指出 Stage 3.1 仍不能开工，CodeBuddy 确认停工；用户授权形成差异报告并完成规格闭合。关闭 D-01～D-10：固定 19 种 V2 payload JSON 字段/类型/presence/enum；Migration 目标 V2 WAL 以 `LEGACY` 编码历史订单；V2 Decoder 接受 `LEGACY|FUNDED`，在线仅 `FUNDED`；历史 V1 可保留空 `requestId`、缺省幂等对、`IdempotencyResult.SchemaVersion=1`，`MatchesSummary=nil` 语义化为 `[]`；新 V2 在线结果写 `schemaVersion=2`；`MIGRATION_IMPORT.requestId == MigrationID` 与全局唯一归 3.6；`IdempotencyResult.WALSequence` 在映射改变时同步更新并保留 source mapping；`wal.Open` 只截断确认 torn-tail，完整非法帧不截断，`ScanRecords` 永不截断；R-15～R-19 仍为后续阶段门槛；Stage 3.1 实施、Commit、Push、合并、部署仍未授权 | 用户 2026-12-18 授权；`docs/STAGE3_1_SPEC_CLOSURE_REPORT.md`；`docs/STAGE3_EVENT_SCHEMA.md` §15；`docs/STAGE3_MIGRATION_DESIGN.md` §14；`docs/STAGE3_1_IMPLEMENTATION_SPEC.md` 规格闭合版 | 当前有效（规格闭合；实施未授权） |

## 4. 已知文档引用问题（maintainer 裁定）

**[MAINTAINER REVIEW (NOT INDEPENDENT)] 2026-12-18 maintainer 裁定**

`STAGE3_APPLY_DESIGN.md`、`STAGE3_ARCHITECTURE.md`、`STAGE3_MIGRATION_DESIGN.md` 多处引用 `STAGE3_EVENT_SCHEMA.md` “第 12 节”或“第 10/11 节”；该文件实际标题层级中：

- 规范性附录标题为 `## 冻结协议总则（Stage 3 V2；规范性条款）`，未显式编号 12；
- 其后出现 `## 13. 事件顺序与批末闭合`、`## 14. V2 Decoder 与版本隔离`；
- 再后出现 `### 10. 规范字段类型与编码（冻结）`、`### 11. ManagementResult Union 字段类型`。

因此本文与 `AGENTS.md` 引用时以**标题文本**为准：规范性来源为 `## 冻结协议总则（Stage 3 V2；规范性条款）`、2026-12-18 新增的 `## Stage 3.1 契约闭合补充（2026-12-18，规范性）` 及 `### 10`/`### 11` 类型表。原有标题层级不因闭合修订重排；新增补充使用独立标题，避免依赖数字节号。

该裁定是 maintainer 自审结论，标注 `MAINTAINER REVIEW (NOT INDEPENDENT)`，**不是独立审查 PASS**；最终验收权归用户。2026-12-18 用户已明确授权形成差异报告并完成规格闭合，因此已对 `STAGE3_EVENT_SCHEMA.md`、`STAGE3_MIGRATION_DESIGN.md`、`STAGE3_FINAL_ARCHITECTURE_REVIEW.md` 追加闭合修订；CodeBuddy 后续实施仍不得自行修改正式设计文档。

## 5. 实施边界

- 本文件只记录已确定决策和已裁定引用问题，不构成 Stage 3.1 实施授权。
- 2026-12-18 用户曾撤销 Stage 3.1 实施规格的冻结/验收结论（ADR-022）；经多轮自审后，用户指令暂停 Stage 3.1，并授权 maintainer 完成 D-01～D-10 规格闭合（ADR-024）。当前状态为“规格闭合版（可实施基线；实施未授权）”；R-15～R-19 仍属 3.2+/3.6 阶段门槛；生产代码尚未开始。
- 设计冻结不等于生产代码完成；`docs/IMPLEMENTATION_STATUS.md` 记录实际状态。
- Codex maintainer 负责大脑工作（架构、计划、差异复核、测试证据审查、报告与把关），不直接写具体代码；CodeBuddy 在明确授权和 maintainer 文件清单内负责具体实施。
- maintainer 自审结论标注 `MAINTAINER REVIEW (NOT INDEPENDENT)`，不能替代用户最终验收。
- 实施时若发现源码与冻结协议不符，必须暂停并提交差异报告，不得静默改变历史 V1 数据或本协议。
- 未经授权不进入 Stage 3.2，不实现 Account/Asset/Balance 业务功能、Journal/Posting、Reservation、Funded Order、Trade Settlement、V2 Snapshot、V1→V2 Migration 或真实资金接入。
