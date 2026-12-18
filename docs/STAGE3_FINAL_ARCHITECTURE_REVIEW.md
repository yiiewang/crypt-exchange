# Stage 3 最终架构审查报告（修订候选）

> 审查对象：Stage 3 五份设计文档。代码基线：dev @ 508ab4eac3b0c723109b27c3b2a45711501ed142。
> 状态：待独立审查；本报告不是 PASS 验收结论。Stage 3 实施授权：未授予。

> **2026-12-18 方案 A 修订**：用户决定取消旧数据兼容/迁移，保留当前 V1 运行代码。本报告中 `Migration`/`LEGACY`/`MIGRATION_IMPORT` 相关审查项按方案 A 取消；V2 只接受 `FUNDED`，所有在线命令统一要求非空 `requestId` 与幂等对。其余 V2 Schema、Apply 与测试口径保持不变。

## 1. 范围与证据边界
审查文件：STAGE3_ARCHITECTURE.md、STAGE3_EVENT_SCHEMA.md、STAGE3_APPLY_DESIGN.md、STAGE3_MIGRATION_DESIGN.md、STAGE3_TEST_PLAN.md。本文审查设计一致性，不表示 Stage 3 代码或测试已完成。Stage 2 源码事实只适用于指定 dev commit；文档设计不能反向描述为现有代码能力。

## 2. Stage 2 基线摘要（实施前须复核）
Stage 2 StateStore 有交易订单、OrderBook、Trade、幂等索引和交易游标，尚无 Account、Asset、Balance、Journal、Posting、Reservation。历史 DomainEvent Market 非空；CommandType 为 PLACE_LIMIT、PLACE_MARKET、CANCEL；WAL Codec 显式分发历史事件；Frame Timestamp 与 DomainEvent.Timestamp/Batch.CreatedAt 独立；Snapshot V1 不含资金状态；Replay 只 Apply、不撮合。幂等身份是 ClientID+Scope+Key，结果保留 RequestHash、OrderID、ExecutionStatus、OriginalResponseSummary、MatchesSummary、序号和版本等字段，须以真实 PersistedCommandResult/索引结构为准。

## 3. 本轮必须关闭的缺陷
1. **CRITICAL：成交账务方向。** 普通内部成交是用户间直接资产转移，不经过 EXCHANGE_CUSTODY。Quote：Buyer USER_RESERVED Debit→Seller USER_AVAILABLE Credit，价格改善退回 Buyer USER_AVAILABLE；Base：Seller USER_RESERVED Debit→Buyer USER_AVAILABLE Credit。Quote/Base Journal 各自单资产平衡。Apply 从 Trade/Order/Reservation 独立复算；测试断言完整 Posting。
2. **HIGH：幂等身份。** 保留 (ClientID,Scope,Key)、RequestHash 和完整 PersistedCommandResult/MatchesSummary；OriginalResponseSummary 不等于 HTTP 原始字节。
3. **HIGH：只读 Scanner。** 不使用会截断 torn tail 的 wal.Open；只读 Frame Scanner 暴露 WALSequence、Timestamp、Batch、Offset；Header/Payload/CRC/序列/解码错误分类明确。
4. **HIGH：系统命令序列。** 所有成功状态变更 Batch 有 CommandSequence；V1 三命令编码不变；V2 管理/资金/Migration 命令封闭定义；Migration 初始化命令接续历史最大值+1。
5. **MEDIUM：订单守恒。** REJECTED Remaining/Filled/Canceled=0，不进簿且无资金事实；其他状态分别约束，不能套统一公式。
6. **HIGH：字段级 Schema。** Envelope、Scope、PayloadVersion、必填字段、零值、ID/引用、唯一键、金额、状态迁移、Apply 复算、Replay 规则和 V1/V2 Decoder 完整定义。
7. **CRITICAL：Candidate/WAL 时序。** Candidate Apply 使用 expected；AppendExpected 在 WAL 锁内验证 expected==last+1 并 fsync；返回真实序号；匹配后发布同一 Candidate；不确定时 fail-stop。
8. **HIGH：Migration 完整前缀。** 目标 WAL 从 1 包含完整历史；Source→Target WAL 映射、Event 映射、CommandSequence 衔接和 Frame Timestamp 保留；Snapshot cursor 指向真实 Batch；CURRENT rename 后 dir fsync 失败 UNKNOWN；V2 首次写入后禁止无条件回滚。

## 4. 架构判断与当前证据
| 维度 | 必须满足 | 当前状态 |
|---|---|---|
| Single Writer | 所有写经 Engine | Stage 2 已有基线；V2 未实现 |
| Ledger | 用户间直接结算、Journal 不可变 | 设计明确；无代码证据 |
| Balance | Journal 派生、独立 Reference | 设计明确；无测试证据 |
| Reservation | 守恒、追加 Entry、Journal 关联 | 设计明确；无代码证据 |
| Settlement | 每 Funded Trade 完整结算组 | 设计明确；无测试证据 |
| Idempotency | 复合身份及完整结果 | 需源码 DTO 核对 |
| Candidate | Apply→AppendExpected/fsync→同 Candidate 发布 | 需新增/核实 API |
| Snapshot | 完整资金状态及双路径比较 | 未实现 |
| Migration | 只读 Scanner、完整前缀、Generation 发布 | 未实现 |

## 5. 核心不变量
Journal 每资产独立平衡；用户 Available/Reserved 从对应科目投影；系统科目独立；Balance.Reserved=Reservation Remaining 汇总；Reservation Initial=Remaining+Consumed+Released；每 Funded Order 一个 Reservation；每 Funded Trade 一个完整 Settlement Group；普通成交不经过 EXCHANGE_CUSTODY；订单按状态校验、REJECTED 无资金事实；Account.Sequence 每 Batch 每受影响账户 +1；各类 ID/Sequence/Version 独立；Replay 不撮合；Snapshot 与 WAL 前缀逐字段一致。

## 6. 测试审查门槛
最终实现审查必须逐项标 PASS/FAIL/UNKNOWN/NOT COVERED，并区分设计要求与实际执行。要求独立 Trading/Ledger/Reservation/Idempotency Reference；完整 Posting 对比；精度/溢出/累计预算；Funded Limit/Market/Settlement/Cancel；Candidate 失败不写 WAL、AppendExpected 锁内验证、fsync/发布边界；Snapshot 完整状态/并发/目录 fsync；Migration 原始字节只读、完整前缀、映射、Timestamp、双路径 Replay；Race、子进程 SIGKILL、固定种子模型测试。
SIGKILL 仅证明进程崩溃，不证明 OS crash/断电/硬件缓存丢失；真实断电应 UNKNOWN。未执行测试不得标 PASS。

## 7. Stage 3.1 实施阻断项
1. 核对 Stage 2 PersistedCommandResult、IdempotencyIndexKey、EventBatch、CommandType、Snapshot DTO；
2. 固定 V2 Schema/EventType/CommandType 数值、PayloadVersion、时间戳单位和严格解码；
3. 验证 AppendExpected 与 Engine 单写者/Close 并发；
4. 定义 V1 历史 CommandSequence 到 Migration 命令衔接；
5. 固定只读 Scanner 错误分类、Frame Timestamp 和完整目标 WAL；
6. 定义 V2 Snapshot 全量字段和双路径参考验证；
7. 将测试计划拆分为可执行阶段验收项。
源码与设计冲突时先提交差异报告并暂停，不得静默改协议。

## 8. 结论与权限
本文件是待独立审查的修订候选，不宣称 Stage 3 设计已 PASS。独立审查关闭阻断项后才可更新设计结论。即使设计通过，也不自动授予 Stage 3.1 生产代码/测试代码修改、合并 dev、部署或发布权限。

## 本轮独立交叉审查补充
必须关闭并在实现前落实以下一致性条件：
- ReservationEntry.SourceType 不含 SIMULATED_CREDIT；模拟入账没有资金冻结生命周期，故无 ReservationEntry。
- ReservationCreated 是 CREATED Entry 的唯一来源；Entry 的来源唯一键包含 ReservationID，Journal 来源索引独立。
- V2 所有 Order 生命周期事件显式携带并验证 Origin/AccountID/ReservationID；不能以零值推断 LEGACY/FUNDED。
- TradeSettled 的 BuyerReleasedQuote=0 是合法摘要值，但零金额 Posting/Entry 不合法；二者不可混淆。
- Stage 2 幂等 Scope 和 IdempotencyResult 的字段、类型、语义逐项兼容；V2 新增 Scope 必须封闭并有 CommandType 映射。
本补充不代表 Stage 3 设计已 PASS，也不代表生产实现或测试已执行。Stage 3.1 仍未获实施授权。


## 9. 最终设计冻结审查

**结论：DESIGN FREEZE PASS（仅设计协议层）。**

此结论只表示六份文档的架构决策、V1 兼容、V2 字段契约、账务来源、幂等语义、Apply 约束、Migration 规则和测试验收口径已经形成统一基线；不表示生产实现、测试、Snapshot、Migration 或 WAL V2 Codec 已通过。

### 9.1 已冻结决策

1. Stage 2 V1 EventType、CommandType、IdempotencyScope、IdempotencyIndexKey、IdempotencyResult、EventBatch 保持原语义。
2. 幂等永久保留；V1 Engine 写 permanent/ExpiresAt=nil，Lookup 不做过期过滤，Snapshot 保留完整索引；V2 不引入清理。
3. V2 在线 CommandType 与 Scope 使用封闭一一映射；MIGRATION_IMPORT 仅为离线迁移身份。
4. Event Envelope Scope 与 Idempotency Scope 分离。
5. SimulatedCredit 只产生 Credit 与 Journal，不产生 Reservation/Entry；Journal 与 ReservationEntry 使用不同 SourceType 集合。
6. ReservationCreated 唯一派生 CREATED Entry；Funding Journal 与 Reservation 在 Batch 末尾闭合。
7. V2 新订单一律 FUNDED，订单事件显式携带 Origin/AccountID/ReservationID；Funded REJECTED 无资金事实。
8. 金额零值、Settlement Posting、Source 唯一键、Account.Sequence、Candidate/WAL 提交顺序形成统一契约。
9. V1 WAL AppendExpected 尚不存在，V2 实施必须新增原子 expected 校验接口。
10. Migration 使用独立只读 Scanner，不使用会截断 torn tail 的 wal.Open；Frame Timestamp 以 Unix milliseconds 原样保留。

### 9.2 实施阻断项（不是设计待决项）

- 实现 V2 EventBatch/Event DTO、严格 Decoder 和 V2 WAL Codec。
- 实现 AppendExpected 原子 expected 校验与 fsync。
- 实现 Account/Asset/Ledger/Reservation/Settlement/Idempotency V2 Apply。
- 实现完整 Snapshot DTO、恢复与独立参考验证。
- 实现只读 WAL Scanner、迁移转换、Manifest/Marker/CURRENT Generation 发布。
- 按 STAGE3_TEST_PLAN.md 执行专项测试、race/vet、子进程故障测试。
- OS 崩溃/真实断电/硬件缓存丢失无法由普通 SIGKILL 证明，相关结论保持 UNKNOWN。

### 9.3 验收状态

| 维度 | 设计 | 实现/测试 |
|---|---|---|
| 交易/账务语义 | PASS | NOT COVERED |
| V1/V2 Schema | PASS | NOT COVERED |
| 幂等兼容/保留 | PASS | NOT COVERED |
| Apply/Settlement | PASS | NOT COVERED |
| Snapshot/Replay | PASS | NOT COVERED |
| Migration/Generation | PASS | NOT COVERED |
| 进程崩溃恢复 | 已定义验收要求 | NOT COVERED |
| OS 崩溃/断电 | UNKNOWN | UNKNOWN |

### 9.4 权限边界

设计冻结不授予 Stage 3.1 代码/测试实施、合并 dev、部署或真实资金接入权限。Stage 3.1 必须另行授权。CodeBuddy 不得依据本报告自行开始实现。

## 10. 2026-12-18 Stage 3.1 契约闭合说明（非独立复核）

**[MAINTAINER REVIEW (NOT INDEPENDENT)]** 本文 §1、§7、§8 中“待独立审查 / 阻断项未关闭”等表述是 2026-12-17 修订候选阶段的历史记录；§9 也是设计历史结论，不表示生产实现或测试已通过。

2026-12-18 用户指出 Stage 3.1 仍不能开工，CodeBuddy 已收到并确认停工指令。maintainer 随后完成 `docs/STAGE3_1_SPEC_CLOSURE_REPORT.md`，关闭 D-01～D-10：

- 完整 V2 payload 字段/类型/presence/enum 已写入 `STAGE3_EVENT_SCHEMA.md` §15；
- V1 历史订单在目标 V2 WAL 中使用 `Origin=LEGACY`，V2 Decoder 结构上接受 `LEGACY|FUNDED`，在线新单仅 `FUNDED`；
- V1 空 `requestId`、缺省幂等对、历史结果 `SchemaVersion=1` 与 `MatchesSummary=nil` 的迁移转换已固定；
- `MIGRATION_IMPORT` 的 `requestId == Manifest.MigrationID` 与全局唯一性归 3.6 校验，3.1 只校验非空；
- 映射改变时同步更新 `IdempotencyResult.WALSequence` 并保留 Source→Target 映射；
- `IdempotencyResult` 分支矩阵、Reason 枚举、混合 WAL 追加方向和 WAL 截断边界已同步闭合。

本说明不构成 Stage 3.1 实施授权，也不改变 §9.4 权限边界。Stage 3.1 开工、Commit、Push、合并或部署仍需用户另行明确授权；生产代码与测试代码当前均未改动。
