# Stage 3 最终架构审查报告

> 文档类型：设计一致性审查记录（`MAINTAINER REVIEW (NOT INDEPENDENT)`）。
> 现行口径：**单一 schema、无版本概念、无旧数据兼容、无数据迁移**。
> 状态说明：本文描述设计协议层审查结论；代码与测试完成状态见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`。无外部独立审查者，用户保留最终验收权。

## 1. 范围与证据边界

审查对象：

- `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`
- `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`
- `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`
- `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`
- `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/retrospective/STAGE3_RETROSPECTIVE_MIGRATION_DESIGN_ARCHIVED_V1.md`（历史归档，不是现行设计契约）
- `.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/design/STAGE3-1_DESIGN_IMPLEMENTATION_SPEC_V1.md`

本文只审查设计一致性，不表示 Stage 3 代码或测试已完成。Stage 2 源码事实只适用于指定历史代码基线；目标设计不能反向描述为现有代码能力。源码与设计冲突时先提交差异报告并暂停，不得静默改协议。

## 2. Stage 2 基线摘要（实施前须复核）

Stage 2 已有交易订单、OrderBook、Trade、幂等索引和交易游标，尚无 Account、Asset、Balance、Journal、Posting、Reservation；命令类型为 `PLACE_LIMIT`、`PLACE_MARKET`、`CANCEL`；WAL 使用直接追加写入；Frame Timestamp 与 DomainEvent.Timestamp/Batch.CreatedAt 独立；Snapshot 不含资金状态；Replay 只 Apply、不撮合。

幂等身份是 `ClientID + Scope + Key`。结果保留 RequestHash、OrderID、ExecutionStatus、OriginalResponseSummary、MatchesSummary 和序号等字段。具体 DTO 与索引结构必须按源码核对，不得用设计文档替代源码事实。

## 3. 设计一致性要求

1. **CRITICAL：成交账务方向。** 普通内部成交是用户间直接资产转移，不经过 EXCHANGE_CUSTODY。Quote：Buyer USER_RESERVED Debit → Seller USER_AVAILABLE Credit，价格改善退回 Buyer USER_AVAILABLE；Base：Seller USER_RESERVED Debit → Buyer USER_AVAILABLE Credit。Quote/Base Journal 各自单资产平衡。Apply 从 Trade/Order/Reservation 独立复算；测试断言完整 Posting。
2. **HIGH：幂等身份。** 保留 `(ClientID,Scope,Key)`、RequestHash 和完整 PersistedCommandResult/MatchesSummary；OriginalResponseSummary 不等于 HTTP 原始字节。
3. **HIGH：系统命令序列。** 所有成功状态变更 Batch 有 CommandSequence；命令与 Scope、ResultKind 一一映射；封闭白名单。
4. **MEDIUM：订单守恒。** REJECTED 的 Remaining/Filled/Canceled=0，不进簿且无资金事实；其他状态分别约束，不能套统一公式。
5. **HIGH：字段级 Schema。** Envelope、Scope、必填字段、零值、ID/引用、唯一键、金额、状态迁移、Apply 复算、Replay 规则和严格解码完整定义。
6. **CRITICAL：Candidate/WAL 时序。** Candidate Apply 使用 expected；`AppendExpected` 在 WAL 锁内验证 `expected==last+1` 并 fsync；返回真实序号；匹配后发布同一 Candidate；不确定时 fail-stop。
7. **HIGH：Snapshot 完整状态。** Snapshot 必须完整保存交易、资金、幂等和 Control 状态，并满足 `SnapshotState=Apply(WAL[1..SnapshotWALSequence])`。

## 4. 架构判断与当前证据

| 维度 | 必须满足 | 当前设计/代码状态 |
|---|---|---|
| Single Writer | 所有写经 Engine | Stage 2 已有基线；Stage 3 关键路径待实施 |
| Ledger | 用户间直接结算、Journal 不可变 | 设计明确；资金代码待实施 |
| Balance | Journal 派生、独立 Reference | 设计明确；资金代码待实施 |
| Reservation | 守恒、追加 Entry、Journal 关联 | 设计明确；资金代码待实施 |
| Settlement | 每 Funded Trade 完整结算组 | 设计明确；资金代码待实施 |
| Idempotency | 复合身份及完整结果 | 设计明确；源码 DTO 待核对 |
| Candidate | Apply→AppendExpected/fsync→同 Candidate 发布 | 需新增/核实 API |
| Snapshot | 完整资金状态及独立参考验证 | 待实施 |

## 5. 核心不变量

Journal 每资产独立平衡；用户 Available/Reserved 从对应科目投影；系统科目独立；`Balance.Reserved = Reservation Remaining` 汇总；`Reservation.Initial = Remaining + Consumed + Released`；每个 Funded Order 一个 Reservation；每笔 Funded Trade 一个完整 Settlement Group；普通成交不经过 EXCHANGE_CUSTODY；订单按状态校验、REJECTED 无资金事实；Account.Sequence 每 Batch 每受影响账户 +1；各类 ID/Sequence/Version 独立；Replay 不撮合；Snapshot 与 WAL 前缀逐字段一致。

## 6. 测试审查门槛

最终实现审查必须逐项标 PASS/FAIL/UNKNOWN/NOT COVERED，并区分设计要求与实际执行。要求独立 Trading/Ledger/Reservation/Idempotency Reference；完整 Posting 对比；精度/溢出/累计预算；Funded Limit/Market/Settlement/Cancel；Candidate 失败不写 WAL、`AppendExpected` 锁内验证、fsync/发布边界；Snapshot 完整状态/并发/目录 fsync；Race、子进程 SIGKILL、固定种子模型测试。

SIGKILL 仅证明进程崩溃，不证明 OS crash/断电/硬件缓存丢失；真实断电应 UNKNOWN。未执行测试不得标 PASS。

## 7. Stage 3.1 实施阻断项

1. 核对 Stage 2 PersistedCommandResult、IdempotencyIndexKey、EventBatch、CommandType、Snapshot DTO；
2. 固定字段类型、EventType/CommandType、Scope、时间戳单位和严格解码；
3. 验证 `AppendExpected` 与 Engine 单写者/Close 并发；
4. 定义 Snapshot 全量字段和独立参考验证；
5. 将测试计划拆分为可执行阶段验收项。

源码与设计冲突时先提交差异报告并暂停，不得静默改协议。

## 8. 结论与权限

**[MAINTAINER REVIEW (NOT INDEPENDENT)]** 现行设计文档已统一为单一 schema 目标态：无版本字段、无版本分派、无旧数据兼容与迁移目标；账务、Reservation、Settlement、幂等、Apply 与测试口径保持一致。

该结论只表示设计协议层一致性复核完成，不表示生产实现、测试、Snapshot 或 WAL 严格 Codec 已通过。设计冻结或复核通过不授予 Stage 3.1 代码/测试实施、合并 dev、部署或真实资金接入权限。Stage 3.1 必须另行授权。

## 9. 验收状态

| 维度 | 设计 | 实现/测试 |
|---|---|---|
| 交易/账务语义 | PASS（设计协议层） | NOT COVERED |
| 字段与枚举 Schema | PASS（设计协议层） | NOT COVERED |
| 幂等永久保留 | PASS（设计协议层） | NOT COVERED |
| Apply/Settlement | PASS（设计协议层） | NOT COVERED |
| Snapshot/Replay | PASS（设计协议层） | NOT COVERED |
| 进程崩溃恢复 | 已定义验收要求 | NOT COVERED |
| OS 崩溃/断电 | UNKNOWN | UNKNOWN |

## 10. 权限边界

本文不宣告生产代码完成，也不构成 Stage 3.1 实施授权。Commit、Push、合并、部署、进入 Stage 3.2 或真实资金接入均需用户另行明确授权。最终验收权归用户。
