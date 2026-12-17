# Stage 3 最终架构审查报告

> 审查对象：Stage 3 五份设计文档
> 基线：dev @ 508ab4eac3b0c723109b27c3b2a45711501ed142
> 结论：CONDITIONAL PASS（设计基线候选）
> 实施授权：未授予
> 本报告是设计审查，不是代码验收报告。

## 1. 审查范围

- STAGE3_ARCHITECTURE.md
- STAGE3_EVENT_SCHEMA.md
- STAGE3_APPLY_DESIGN.md
- STAGE3_MIGRATION_DESIGN.md
- STAGE3_TEST_PLAN.md

审查维度：架构边界、交易正确性、Ledger、Reservation、序列、幂等、Candidate Apply、WAL、Snapshot、Migration、并发和测试质量。

## 2. Stage 2 源码基线摘要

以 dev 提交 508ab4eac3b0c723109b27c3b2a45711501ed142 为基线：
- StateStore 有 MarketSpecs、Orderbooks、Orders、Trades、IdempotencyIndex 和各类游标；
- 尚无 Account、Asset、Balance、Journal、Posting、Reservation；
- Orderbook/Limit/Order 存在共享指针引用拓扑；
- DomainEvent 当前 Market 非空，CommandType 仅 PLACE_LIMIT、PLACE_MARKET、CANCEL；
- Stage 2 commitBatch 是轻量候选校验 → WAL Append/fsync → ApplyBatch → Store；
- ApplyBatch 使用 Clone、逐事件 Apply 和不变量校验；
- Legacy Trade Apply 存在 TradeExecuted → Maker 状态 → Taker 状态顺序约束；
- Replay 只 Apply 事件，不重新撮合；
- WAL Frame 为 32-byte header + JSON payload，CRC32 IEEE，WALSequence 连续；
- Snapshot 使用临时文件、文件 fsync、rename、目录 fsync；
- 普通启动使用 Snapshot + 增量 Replay，未强制完整 WAL 前缀等价验证。

上述是 Stage 2 基线，不表示 Stage 3 代码已存在。

## 3. 总体结论

CONDITIONAL PASS。Stage 3 采用单机 Single Writer、Event Sourcing、WAL、Snapshot、Candidate Apply、Double-entry Ledger 和 Reservation 的方向与现有架构兼容。第一版无需分布式共识或多节点撮合。

五份设计文档是新编制的设计基线候选。实施前仍须按真实源码核对所有接口细节；本报告不能替代源码核对和测试执行。

## 4. 核心决策

### 4.1 权威关系
WAL 是持久化事实；Journal/Posting 是不可变账务事实；Balance 是账本派生投影；Reservation 表示订单资金占用生命周期；ReservationEntry 是不可变审计投影；Orderbook 是订单投影；Snapshot 是恢复检查点。

### 4.2 Candidate Apply
Stage 3 顺序必须为 Candidate Apply → 完整领域校验 → WAL Append/fsync → 发布同一 Candidate。不得 WAL 后再执行可能失败的完整 Apply。Candidate Apply 错误不得增长 WAL。WAL 成功后发布前崩溃由 Replay 恢复。

### 4.3 金额精度
价格、数量、金额使用定点整数。限价买采用累计预算差分。每笔 QuoteAmount 必须大于零，不得补足。

### 4.4 Legacy/Funded
历史 Legacy 不补造账务事实。Funded Order 必须有 Reservation；Funded Trade 必须完整结算。禁止跨 Origin 撮合。资金激活前必须无活跃 Legacy 订单。

## 5. 四项关键修订的最终决策

### R1：EventSequence / Migration
历史 EventSequence、CommandSequence、OrderID、TradeID 和历史引用保留。迁移初始化事件追加在历史最大 EventSequence 之后。目标 WALSequence 独立从 1 连续分配并保留 Source→Target 映射。默认历史事件一对一转换；若扩展事件数量，必须逐事件映射并同步所有引用，否则禁止迁移。

### R2：GLOBAL / MARKET Scope
v1 固定历史 Market-scoped 解码。v2 每事件显式 EventScope。GLOBAL 要求 Market 为空；MARKET 要求 Market 非空且存在。不允许零值推断。混合 Scope Batch 按 EventSequence Apply。

### R3：Journal / ReservationEntry
Journal SourceType 与 ReservationEntry SourceType 是独立 enum/命名空间。Journal 最多关联一个 Reservation；每条 Entry 必须且只能关联一个 Journal；一个 Journal 可对应同一 Reservation 的多条 Entry。Journal.ReservationID 必须与 Entry.ReservationID 一致。Quote Journal 关联 Buyer Reservation；Base Journal 关联 Seller Reservation。Buyer Consumed + Released Entry 金额之和等于 Buyer Reserved Debit。Reservation Version 创建为 1，CREATED 不额外递增。

### R4：Order / Reservation 终态
Funded NEW/OPEN/PARTIALLY_FILLED 必须有 ACTIVE Reservation 且 Remaining>0；Funded FILLED/CANCELED 必须 Remaining=0；Funded REJECTED 不得遗留 Reservation 或资金事实；Legacy 不要求 Reservation。Filled 不得撤单释放；Canceled 不得继续成交。订单与 Reservation 终态同 Batch 验证。

## 6. 其他决策

- Account.Sequence 是账户聚合版本，每 Batch 每受影响账户恰好 +1；
- 新账户创建时 Sequence=1；
- 第一版 Account 仅 ACTIVE/FROZEN，不开放 CLOSED；
- FROZEN 禁止新订单/入账，但已有订单可成交、可撤单；
- 第一版不支持手续费、冲正、部分撤单、真实链上提现；
- 每个 Funded Order 恰好一个 Reservation；
- 第一版禁止同 Account 自成交；
- Journal 每资产独立平衡；
- SYSTEM AccountID 显式非零；
- 模拟入账使用独立 CreditID；
- 幂等结果进入 WAL 和 Snapshot。

## 7. Migration 持久化风险

源 WAL Scanner 必须只读；目标 WAL 必须包含从 Sequence 1 开始的完整转换历史前缀；Snapshot Full Replay 与 Incremental Replay 逐字段比较；Frame timestamp 保留；CURRENT rename 后根目录 fsync 失败为 UNKNOWN；v2 首次成功写入后禁止无条件回滚。真实断电和硬件缓存丢失不能由 SIGKILL 证明。

## 8. 测试审查门槛

必须建立独立 Trading、Ledger、Reservation、Idempotency Reference。不得只依赖 ValidateInvariants。覆盖精度/溢出、Ledger 模板、Reservation 生命周期、Funded Limit/Market、Settlement Group、Cancel、Legacy/Funded 隔离、Candidate Apply、WAL 故障、Snapshot 边界、Migration 双重 Replay、Race、子进程崩溃和固定种子随机模型测试。

## 9. 状态矩阵

| 项目 | 设计审查状态 | 说明 |
|---|---|---|
| Single Writer | PASS | 架构约束明确 |
| Ledger 模型 | PASS | 账务权威关系明确 |
| Reservation 守恒 | PASS | 生命周期规则明确 |
| Trade Settlement | PASS | 结算组和摘要明确 |
| Candidate Apply | PASS | 提交顺序明确 |
| EventScope | PASS | v1/v2 规则明确 |
| EventSequence Migration | CONDITIONAL | 需实现和测试映射 |
| WALSequence Migration | CONDITIONAL | 需验证完整前缀 |
| Snapshot/Migration | CONDITIONAL | 需实现级故障注入 |
| Race | NOT YET EXECUTED | 无 Stage 3 实测证据 |
| 子进程 SIGKILL | NOT YET EXECUTED | 无 Stage 3 实测证据 |
| 真实断电 | UNKNOWN | 当前环境无法证明 |
| Stage 3 生产代码 | NOT IMPLEMENTED | 未授权实施 |

## 10. 实施前源码核对

1. EventBatch、DomainEvent、EventType、Codec 真实结构；
2. v1/v2 Decoder 分流和未知字段策略；
3. WALSequence 分配权威和 Append 返回值；
4. Engine 如何保存 Candidate 并发布同一对象；
5. StateStore Clone 完整引用拓扑；
6. Trade pendingStage 严格顺序；
7. Snapshot DTO、SchemaVersion 和资金状态持久化；
8. WAL Scanner 是否只读；
9. Frame timestamp 读写能力；
10. Snapshot/Close 并发和目录 fsync 平台行为。

任一源码事实与设计冲突，停止实施并提交差异报告，不得静默改变协议。

## 11. 实施拆分建议

Domain/Schema v2 → Account/Asset/Ledger → Reservation → Funded Order → Trade Settlement → Cancel → Snapshot/Recovery → Migration → Final Verification。每阶段单独计划、授权、实施和验收。批准设计不等于批准全部阶段实施。

## 12. 最终结论与权限

设计结论：CONDITIONAL PASS，作为 Stage 3 设计基线候选。关闭文档交叉问题并完成源码核对后，可申请 Stage 3.1 实施授权。

本报告不授予生产代码修改、测试代码修改、合并 dev 或部署权限。本次授权仅涵盖六份文档写入 stage3-design 分支并创建一次文档 Commit。
