# Stage 3：Account & Ledger 测试计划

> 状态：设计基线候选（CONDITIONAL PASS）
> 本文是验收计划，不表示测试已经执行。

## 1. 原则与测试层次

正确性优先；关键不变量由独立参考模型复算，不能只调用生产 ValidateInvariants。Live Apply 和 Recovery Replay 共用事件应用核心。故障注入标明真实边界。结果分 PASS、FAIL、UNKNOWN、NOT COVERED。SIGKILL 只证明进程崩溃，不证明 OS crash 或真实断电。

测试层次：Unit、Property/Model、Integration、Recovery、Fault Injection、Subprocess、Race。

## 2. 独立参考模型

- Trading Reference：独立实现价格优先、同价 FIFO、撮合数量、订单生命周期、Trade 汇总；不得复用生产 Planner/Orderbook 方法。
- Ledger Reference：从 Journal/Posting 独立重建每 Account/Asset 科目余额和用户 Available/Reserved；不得复用生产 Balance projection。
- Reservation Reference：独立重放 Entry，重建金额、Version、Status，验证 Entry 链和来源唯一键。
- Idempotency Reference：独立记录 Key、RequestHash、原始结果，验证重启和 Snapshot 后语义。

比较 Order/Trade 全字段、Orderbook 顺序、Limit.TotalVolume、所有游标和资金投影。

## 3. 数值精度与预算

- JSON 使用 UseNumber/原始十进制文本；
- 非法小数位、超精度、非正数、非法 Tick/Lot、溢出拒绝；
- 禁止 float64 主路径；
- math/big 独立计算 QuoteAmount；
- 测边界值、最大值、乘法溢出和除法余数；
- 最小合法价格×数量必须产生正 Quote 最小单位；
- 每笔 TradeQuote>0；
- 验证累计限价买 BudgetDelta；
- 不同成交拆分下相同累计数量最终预算一致且 Reservation 归零；
- 价格改善释放非负且公式一致；
- 不允许舍入补足或静默截断。

## 4. Account / Asset / Market

- AccountCreated Sequence=1，ID 非零唯一；
- ACTIVE/FROZEN 转换规则；
- FROZEN 禁止新订单/入账，但已有订单可成交和撤单；
- CLOSED 第一版不可创建或进入；
- Asset Scale 创建后不可修改，被引用 Asset 不可删除；
- Market Base/Quote 不同、存在且 ACTIVE；
- Market 精度、Tick/Lot 与 Asset Scale 一致；
- ConfigHash 覆盖全部配置；
- 同 Account 自成交在 Planner 和 Apply 均拒绝。

## 5. Ledger 模板

分别验证：
- 模拟入账：SYSTEM EXTERNAL_CLEARING Debit / USER USER_AVAILABLE Credit；
- 冻结：USER USER_AVAILABLE Debit / USER USER_RESERVED Credit；
- 买方 Quote：USER USER_RESERVED Debit / SYSTEM EXCHANGE_CUSTODY Credit；
- 卖方 Base：SYSTEM EXCHANGE_CUSTODY Debit / USER USER_RESERVED Credit；
- 撤单释放：USER USER_RESERVED Debit / USER USER_AVAILABLE Credit。

拒绝不平衡、跨资产抵销、Amount<=0、未知 Account/Asset、科目权限错误、多资产 Journal、非法 ReservationID、重复来源、任意平衡但业务模板错误的 Posting。

## 6. 模拟入账

CreditID 独立分配，不复用 OrderID/TradeID。验证幂等 Key/Hash、重复请求原始结果、不同 Hash 冲突。Account FROZEN、Asset INACTIVE、金额非法时拒绝。失败不产生部分 Journal/Posting/Balance。Replay 和 Snapshot 恢复一致。

## 7. Reservation 生命周期

测试创建冻结、成交消耗、价格改善释放、撤单释放、多次成交 Entry 连续、CREATED Version=1、每条后续金额变化 Entry Version +1、首条必须 CREATED、Entry 不可更新删除、Journal 最多关联一个 Reservation、一 Journal 多 Entry 汇总与 Posting 一致、终结 Reservation 不可变、Remaining 汇总等于 Balance.Reserved。

## 8. Funded Order

Limit Buy：按原始限价/数量冻结 Quote，多笔成交累计预算差分，价格改善释放，完全成交归零。

Limit Sell：冻结 Base 数量，部分成交后剩余 Reservation 正确，完全成交归零。

Market Sell：冻结原始 Base 数量，all-or-nothing。

Market Buy：先生成完整 MatchPlan，按所有 Trade QuoteAmount 之和冻结；流动性不足拒绝且不冻结；Planner 与 Apply 独立复算一致；任一 Trade 金额为零则拒绝。

CommandRejected 不分配 OrderID、不写 WAL；OrderRejected 分配 OrderID 并持久化原始结果。业务拒绝不能留下部分资金状态。

## 9. Trade Settlement Group

每个 Funded Trade 恰好一个 TradeExecuted、TradeSettled、Quote Journal、Base Journal，买卖双方 Reservation mutations 完整。

验证摘要：Buyer/Seller Account、Reservation、Base/Quote Asset、BaseAmount、QuoteAmount、BuyerConsumedQuote、BuyerReleasedQuote、SellerConsumedBase、QuoteJournalID、BaseJournalID。

验证 Quote/Base Journal 分别单资产平衡；Quote Journal 仅关联 Buyer Reservation；Base Journal 仅关联 Seller Reservation；买方 Consumed+Released Entry 可共享 Quote Journal；Buyer Reserved Debit 等于两条 Entry 总额；Seller Reserved Debit 等于 Seller Consumed Entry；Seller Base Released=0。缺失/重复事件、错误关联、金额篡改、Journal ID 错误均拒绝。同 Batch 多笔 Trade 同账户只使 Account.Sequence +1。

## 10. Cancel

仅活动订单允许撤单；只支持全部撤单。释放剩余 Reservation。Journal、Entry、OrderCanceled 同 Batch。Filled 不得撤单；Canceled 不得重复释放；释放金额与剩余 Reservation 完全一致。WAL/Apply/Replay 结果一致。

## 11. Legacy / Funded 隔离

v1 Legacy Replay 不要求资金事实；Legacy/Funded 不互相撮合；v2 新命令不能隐式 Legacy；FundsMode/Trading 单向状态；激活前无活跃 Legacy 订单；激活后只允许 Funded；不得为历史 Legacy Trade 补造 Journal/Reservation/TradeSettled。

## 12. Candidate Apply

- 非法 Batch 在 WAL Append 前拒绝；
- Apply 错误后原 State 完全不变；
- 深拷贝不泄漏可变指针；
- EventSequence、CommandSequence、WALSequence 独立连续；
- AccountVersionChanges 与 AffectedAccounts 精确相等；
- Planner 金额篡改时 Apply 独立复算拒绝；
- Settlement Group 缺失/重复拒绝；
- Journal/Reservation/Balance/Orderbook 不变量验证；
- WAL Append/fsync 成功后发布同一 Candidate；
- Replay 只 Apply，不重新撮合。

## 13. WAL / Engine 故障矩阵

| 注入点 | 预期 |
|---|---|
| Candidate Apply 失败 | WAL 不增长、State 不变 |
| WAL Append 前失败 | 不发布 |
| 部分写入 | 按既有 torn-tail 规则恢复 |
| WAL fsync 失败 | 不发布、Engine fail-stop |
| WAL 成功、发布前 SIGKILL | 重启 Replay 包含该 Batch |
| 发布后 HTTP 响应丢失 | 幂等重试返回原结果 |
| Replay 中途失败 | 启动失败，不跳过 |

必须记录注入点是否真实处于 syscall/接口边界，不能用模拟错误冒充 OS 故障。

## 14. Snapshot

覆盖临时文件写入失败、文件 fsync 失败、Close 失败、Rename 前失败、Rename 后目录 fsync 失败、Snapshot 与命令提交并发、多次 Snapshot 并发、SaveSnapshot 与 Close 并发、Snapshot 损坏、领域状态非法、cursor 超 WAL 尾部、幂等索引和资金状态恢复。

Rename 成功但目录 fsync 失败是持久化不确定，不能假定旧或新 Snapshot 已可靠持久化。

## 15. Migration

- 源只读 Scanner 不截断；
- v1 Full Replay 与 Snapshot+Incremental 逐字段一致；
- v1→v2 历史 EventSequence 保留；
- 目标 WALSequence 从 1 连续且映射完整；
- CommandSequence 保留；
- Frame timestamp 保留；
- v2 Full Replay 与 Snapshot+Incremental 一致；
- v1/v2 Legacy 语义等价；
- 目标 WAL 完整前缀；
- Marker digest/ConfigHash 校验；
- CURRENT.tmp 写入/fsync/rename/根目录 fsync 故障；
- CURRENT rename 后 fsync 失败标记 UNKNOWN；
- v2 首次写入后禁止无条件回滚。

## 16. 并发与 Race

多命令并发 Submit、查询与写入并发、SaveSnapshot 与命令提交、多次 SaveSnapshot、SaveSnapshot 与 Close、WAL Close 与并发读写、HTTP Context cancel 与已入队命令、幂等重复请求并发。使用确定性同步原语，不依赖 Sleep/随机时序证明顺序。执行 go test -race ./...。

## 17. 子进程崩溃与随机模型

子进程在确定性持久化边界暂停，父进程 SIGKILL，重启后比较 WAL Full Replay 与 Snapshot+Incremental Replay。明确这是进程崩溃，不是 OS crash、断电或硬件缓存丢失。

固定种子独立参考模型生成下单、成交、撤单、入账、冻结、重启、Snapshot、幂等重试序列。失败输出种子、命令、事件和最小复现。随机测试不能替代确定性测试。

## 18. 验收命令与结果分类

~~~bash
go test ./...
go test -count=1 ./...
go test -race ./...
go vet ./...
~~~

另执行专项 WAL、Snapshot、Migration、Subprocess 测试。

- PASS：实际执行且断言通过；
- FAIL：执行且断言失败；
- UNKNOWN：当前环境无法证明，如真实断电/硬件缓存丢失；
- NOT COVERED：没有测试或验证手段。

不得将未执行测试标记 PASS。Stage 3 最终验收无未解释 FAIL；关键交易、账务、恢复、迁移测试不得 NOT COVERED。真实断电保持 UNKNOWN。

## 19. 分阶段验收

建议顺序：Domain/Schema → Account/Asset/Ledger → Reservation → Funded Order → Settlement → Cancel → Snapshot/Recovery → Migration → Final Verification。每阶段独立计划、授权、实施和验收，不得一次性塞入巨型实现批次。
