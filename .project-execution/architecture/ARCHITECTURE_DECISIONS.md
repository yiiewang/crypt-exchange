# ARCHITECTURE_DECISIONS.md — 已确定的架构决策

> 文档类型：ADR 索引与现行决策摘要。
> 现行口径：Stage 3 为**单一 schema、无版本概念、无旧数据兼容、无数据迁移**的目标态。
> 状态说明：本文记录设计决策；实际代码与测试完成状态见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`。设计决策不构成实施、Commit、Push、合并或部署授权。

## 1. 决策状态约定

| 状态 | 含义 |
|---|---|
| 已冻结（设计层） | 设计文档已形成统一目标态，生产代码/测试未完成 |
| 当前运行基线 | 当前源码中已有能力，实际以状态文档和源码核对为准 |
| 待实施 | 设计已定，需单独授权后实施 |
| 历史归档 | 已被现行决策取代，不作为实施依据 |
| MAINTAINER REVIEW (NOT INDEPENDENT) | maintainer 自审/差异复核，非独立验收，用户保留最终验收权 |

## 2. 现行决策索引

| ADR | 决策摘要 | 状态 |
|---|---|---|
| ADR-001 | Engine 是交易状态唯一写入者；所有写经 Engine 命令队列，查询读不可变快照；HTTP Handler 不直接改 StateStore、Orderbook、Balance、Journal 或 Reservation | 当前运行基线 + Stage 3 延续 |
| ADR-002 | EventBatch 是 WAL 持久化与 Apply 的原子单位；WAL 是已提交状态事实；Journal/Posting 是不可变账务事实；Balance、Orderbook、Reservation 是派生投影 | 已冻结（设计层），资金部分待实施 |
| ADR-003 | Stage 3 使用单一 schema；不保留版本字段、版本分派、旧格式兼容、数据迁移和离线历史导入 | 已冻结（设计层） |
| ADR-004 | 提交协议为 Candidate Apply → 观察 WALSequence expected → WAL 锁内验证并 AppendExpected/fsync → 核对实际序号 → 原子发布同一 Candidate | 待实施 |
| ADR-005 | 持久化或提交结果不确定时 fail-stop；fsync 失败、序号不一致、WAL 后 Apply 失败不得包装为业务拒绝 | 当前运行基线 + Stage 3 延续 |
| ADR-006 | Snapshot + WAL 增量 Replay 恢复；Replay 只 Apply 历史事件，不重新撮合、不重新规划、不分配新业务 ID；`SnapshotState=Apply(WAL[1..SnapshotWALSequence])` | 当前运行基线；资金状态待实施 |
| ADR-007 | 幂等身份固定为 `(ClientID,Scope,Key)`；持久化 RequestHash、完整结果、序号与永久保留语义；`expiresAt=null`、`retentionPolicy=permanent`，Lookup 不过滤过期 | 当前运行基线 + Stage 3 延续 |
| ADR-008 | 所有在线命令强制非空 `requestId` 与成对幂等元数据；命令、Scope 与 ResultKind 使用封闭白名单和一一映射 | 已冻结（设计层），待实施 |
| ADR-009 | 幂等结果使用 ResultKind 判别 Union；非适用字段缺省，不得用零值、空数组或 `null` 伪装缺失 | 已冻结（设计层），待实施 |
| ADR-010 | 价格、数量、金额使用定点整数；JSON 边界用 UseNumber/原始十进制文本；禁止 float64 主路径、静默舍入、超精度、溢出和非法 tick/lot | 当前运行基线；资金复算待实施 |
| ADR-011 | 普通内部成交是用户子账间直接转移，不经过 EXCHANGE_CUSTODY；Quote/Base Journal 分别单资产平衡；Apply 从 Trade/Order/Reservation 独立复算 Posting | 已冻结（设计层），待实施 |
| ADR-012 | 每个 Funded Order 恰好一个 Reservation；守恒 `Initial=Remaining+Consumed+Released`；ReservationEntry 只追加；ReservationCreated 是 CREATED Entry 唯一来源 | 已冻结（设计层），待实施 |
| ADR-013 | 每笔 Funded Trade 恰好一个完整 Settlement Group：TradeExecuted、TradeSettled、Quote Journal、Base Journal、双方 Reservation mutations 与订单状态转移；Batch 末尾闭合 | 已冻结（设计层），待实施 |
| ADR-014 | 模拟入账只产生 Credit 与 Journal，Journal.ReservationID=0；不得创建 Reservation/Entry；伪造 SIMULATED_CREDIT Entry 必须拒绝 | 已冻结（设计层），待实施 |
| ADR-015 | Account.Sequence 由 Apply 根据实际 AffectedAccounts 计算；每个成功 Batch 中每个受影响既有账户恰好 +1；AccountVersionChanges 排序无重复且集合精确一致 | 已冻结（设计层），待实施 |
| ADR-016 | ApplyBatch 是确定性纯函数：不访问 WAL、文件、HTTP、外部服务、时钟或随机数；不修改 current；Clone 保留共享引用拓扑；失败时 current 不变 | 当前运行基线 + Stage 3 延续 |
| ADR-017 | 所有 ID/Sequence/Version、AssetID、Amount、Scale、Hash 和 enum 类型以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` 为准；转换/累加前必须检查溢出；缺省、null、0 必须区分 | 已冻结（设计层），待实施 |
| ADR-018 | 测试必须区分 PASS/FAIL/UNKNOWN/NOT COVERED；建立独立 Trading/Ledger/Reservation/Idempotency Reference；SIGKILL 只证明进程崩溃，OS 崩溃/真实断电/硬件缓存丢失为 UNKNOWN | 长期规则 |
| ADR-019 | 保留 `stage3-design` 分支；修改生产/测试/正式设计文档、Commit、Push、合并、部署均需分别明确授权 | 长期规则 |
| ADR-020 | 支持多 agent 角色分工与独立审查；独立审查由未参与设计/实施的不同 agent 承担，同一 agent 自审仍标注非独立；用户保留最终验收权 | 长期规则（2026-12-22 修订） |
| ADR-021 | 旧版本化协议、旧数据转换、离线导入、历史序列映射和迁移发布决策全部归档，不属于现行 Stage 3 设计或实施范围 | 历史归档 |
| ADR-022 | Stage 3.6 不提供 Stage 3.5 → Stage 3.6 的旧格式持久化数据迁移与兼容恢复；新架构使用全新数据目录初始化；启动识别旧格式数据并明确报错拒绝启动，不将旧目录当作空目录、不自动删除/覆盖/重建旧 WAL 和 Snapshot；不影响新架构自身持久化与恢复验收 | 已冻结（设计层），待实施 |

## 3. 规范性来源

- 字段、类型、枚举、presence、严格 Codec：`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`；
- 账务与状态域架构：`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`；
- Apply 与一致性：`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`；
- 测试口径：`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`；
- Stage 3.1 实施规格：`.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/design/STAGE3-1_DESIGN_IMPLEMENTATION_SPEC_V1.md`；
- 实际完成状态：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`。

## 4. 实施边界

- 本文件只记录决策，不构成实施授权；
- 设计冻结不等于生产代码完成；
- 源码与设计冲突时必须暂停并提交差异报告；
- 未经明确授权不得进入后续阶段、Commit、Push、合并、部署或真实资金接入。
