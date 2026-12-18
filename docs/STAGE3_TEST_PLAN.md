# Stage 3：Account & Ledger 测试计划

> Stage 3 设计冻结版本；本文是测试规格，不代表测试已经执行。结果分类：PASS / FAIL / UNKNOWN / NOT COVERED。

> **2026-12-18 方案 A 修订**：取消旧数据兼容与 V1→V2 Migration，保留当前 V1 运行代码。`LEGACY` 订单、`MIGRATION_IMPORT`、V1 golden、混合 WAL 与 Migration 专项按方案 A 取消；V2 只接受 `FUNDED`，所有 10 个在线命令统一要求非空 `requestId` 与幂等对。其余账务、Reservation、Settlement 与 Apply 测试要求保持不变。

## 1. 独立参考模型
建立独立 Trading Reference（价格优先/FIFO、生命周期、Trade 汇总）、Ledger Reference（从 Journal/Posting 重建每 Account/Asset/科目余额）、Reservation Reference（独立重放 Entry/Version/Status）、Idempotency Reference（ClientID/Scope/Key/Hash/原始结果）。不得复用生产 Planner、撮合、金额 helper、Balance Apply 或 Reservation Apply。比较订单/成交全字段、OrderBook 顺序、Limit.TotalVolume、所有游标和资金投影。

## 2. 精度与溢出
JSON UseNumber/原始十进制文本；非法精度/tick/lot/非正数拒绝；禁止 float64 主路径；独立 math/big 计算 QuoteAmount；测试乘法溢出、除法余数、最大值；每笔 TradeQuote>0；最小合法价格×数量产生正 Quote 单位；验证限价买累计 BudgetDelta；不同成交拆分最终预算一致；价格改善释放非负；禁止补足和截断。

## 3. Account / Asset / Market
Account ID 非零唯一、创建 Sequence=1、只允许 ACTIVE/FROZEN；FROZEN 禁止新订单/入账但已有订单可成交/撤单；CLOSED 不可进入。Asset Scale 不可变、被引用不可删除。Market Base/Quote 不同且 ACTIVE，精度/Tick/Lot 一致，ConfigHash 覆盖完整配置。同账户自成交在 Planner/Apply 双重拒绝。

## 4. Ledger 模板（断言完整 Posting）
| 业务 | Debit | Credit |
|---|---|---|
| 模拟入账 | SYSTEM EXTERNAL_CLEARING | USER USER_AVAILABLE |
| 冻结 | USER USER_AVAILABLE | USER USER_RESERVED |
| Quote 成交 | BUYER USER_RESERVED | SELLER USER_AVAILABLE；价格改善另 Credit BUYER USER_AVAILABLE |
| Base 成交 | SELLER USER_RESERVED | BUYER USER_AVAILABLE |
| 撤单 | USER USER_RESERVED | USER USER_AVAILABLE |

普通内部 Trade 不得出现 EXCHANGE_CUSTODY。Quote/Base Journal 分别单资产平衡。拒绝不平衡、跨资产抵销、Amount<=0、未知 Account/Asset、科目权限错误、多资产 Journal、非法 ReservationID、重复来源及任意平衡但业务模板错误的 Posting。Ledger Reference 全量重建并逐账户/资产/科目比较 Live Balance。

## 5. Credit 与 Reservation
CreditID 独立；验证账户/资产状态、金额、幂等 Hash，重复请求返回原结果，不同 Hash 冲突；失败无部分账务。Reservation 验证创建冻结、成交消耗、价格改善释放、撤单释放、多次成交 Entry 连续；CREATED Version=1，后续每条金额变化 Version+1；Entry 只追加；唯一键正确；每 Entry 恰好一个 Journal；Journal 最多关联一个 Reservation；共享 Journal 多 Entry 汇总等于 Posting；终态不可变；Remaining 汇总等于 Balance.Reserved。

## 6. Funded Order / 拒绝
Limit Buy 按原始限价数量冻结 Quote，累计预算差分、价格改善和完全成交归零正确。Limit Sell/Market Sell 冻结 Base。Market Buy 先完整 MatchPlan，逐笔 Quote 总和冻结；流动性不足拒绝且不冻结；Apply 独立复算。零 Quote 拒绝。
CommandRejected 不分配 OrderID、不写 WAL、不持久化幂等；OrderRejected 分配 OrderID并持久化结果，但无 Reservation/Journal/资金事实。订单守恒按状态：NEW Original=Remaining；OPEN/PARTIALLY_FILLED Original=Remaining+Filled；FILLED Original=Filled；CANCELED Original=Filled+Canceled；REJECTED Remaining/Filled/Canceled 均为 0、不进簿且无资金事实。

## 7. Trade Settlement Group
每 Funded Trade 恰好一个 TradeExecuted、TradeSettled、Quote Journal、Base Journal 和双方 Reservation mutations。验证 Trade/Account/Reservation/Asset/Amount/Journal ID 全部一致；Quote Journal 关联 Buyer Reservation，Base Journal 关联 Seller Reservation；Buyer Consumed+Released Entry 可共享 Quote Journal，金额和等于 Buyer USER_RESERVED Debit；Seller Debit 等于 Seller Consumed；Seller Base Released=0。缺失/重复/错关联/篡改均拒绝。同 Batch 同账户多 Trade 的 Account.Sequence 只加一次。

## 8. Cancel / Legacy
仅活动订单全量撤单，释放剩余 Reservation；Journal、Entry、OrderCanceled 同 Batch；Filled 不可撤，Canceled 不重复释放。V1 Legacy Replay 无资金事实；Legacy/Funded 不跨 Origin；V2 新单显式 FUNDED；Funds flags 单向；激活前无活跃 Legacy；不得为 Legacy Trade 补账务。

## 9. Candidate / WAL
非法 Batch 在 Append 前拒绝，WAL/State 不变；Apply 失败 current 深层状态及共享引用拓扑不变；Clone 保留引用拓扑；expected 过期时 AppendExpected 锁内拒绝；Append 返回值与 Candidate expected 不同不得发布且 fail-stop；fsync 成功发布同一 Candidate；WAL 成功发布前 SIGKILL 后 Replay 包含 Batch；Replay 不重新撮合；AccountVersionChanges 与 AffectedAccounts 精确一致；Planner 篡改金额/Posting 被独立复算拒绝；SettlementGroup 不完整拒绝。

## 10. WAL 故障分类
| 注入点 | 预期 |
|---|---|
| Candidate/Append 前失败 | 不增长 WAL、不发布 |
| 部分 Frame 写入 | 按真实恢复协议验证，不能泛称断电 |
| fsync 失败 | 不发布、Engine fail-stop |
| WAL 成功发布前 SIGKILL | 重启 Replay 包含 Batch（仅进程崩溃） |
| Replay 非法 Batch | 启动失败，不跳过 |
| HTTP 响应丢失 | 同 Key/Hash 返回原结果 |
必须记录注入是否处于真实 syscall/接口边界；模拟错误不能冒充 OS 故障。

## 11. Snapshot
SnapshotState=Apply(WAL[1..SnapshotWALSequence])。完整保存 Trading、Account、Asset、Journal/Posting、Balance 科目投影、Reservation/Entry、Idempotency、Control 和游标。覆盖临时文件写失败、文件 fsync、Close、Rename 前后、目录 fsync、Snapshot 与命令并发、多 Snapshot、SaveSnapshot 与 Close、损坏 Snapshot、非法状态、cursor 超尾部、资金/幂等恢复。Rename 后目录 fsync 失败 UNKNOWN。Snapshot+Incremental 与 WAL Full Replay 逐字段比较，并用独立 Ledger/Reservation Reference 复算。

## 12. Migration
Scanner 只读且源字节不变；Header/Payload 不完整、CRC、Frame 非法、序列缺口、解码失败均停止。验证 Offset/Timestamp；V1 Full Replay 与 Snapshot+Incremental 一致；历史 EventSequence 保留；目标 WAL 从 1 包含完整历史前缀；Source→Target WAL 映射完整；CommandSequence 接续；Frame Timestamp 保留；V2 两条恢复路径一致；V1/V2 Legacy 等价；Marker digest/ConfigHash；CURRENT.tmp fsync/rename/root dir fsync；rename 后 fsync 失败 UNKNOWN；V2 首次成功写入后禁止无条件回滚。

## 13. 并发、Race、子进程
多 Submit、查询写入、Snapshot 与命令、多 Snapshot、Snapshot 与 Close、WAL Close 与读写、HTTP cancel 与已入队命令、幂等并发。用确定性同步，不依赖 Sleep/随机时序。执行 go test -race ./...。子进程在确定性边界暂停后 SIGKILL，重启比较 Full Replay 与 Snapshot+Incremental；仅证明进程崩溃。固定种子独立 Reference 随机序列并输出最小复现；随机测试不替代确定性测试。

## 14. 命令与结果分类
~~~bash
go test ./...
go test -count=1 ./...
go test -race ./...
go vet ./...
~~~
另执行 WAL/Snapshot/Migration/Subprocess 专项。
PASS=实际执行且断言通过；FAIL=执行失败；UNKNOWN=环境/故障模型无法证明（如真实断电/硬件缓存丢失）；NOT COVERED=无测试或验证手段。未执行不得标 PASS；关键交易/账务/恢复/迁移不得 NOT COVERED。

## 15. 分阶段门槛
Domain/Schema → Account/Asset/Ledger → Reservation → Funded Order → Settlement → Cancel → Snapshot/Recovery → Migration → Final Verification。每阶段独立计划、授权、实施、验收；设计审查不自动授予实施权限。

## 本轮新增专项断言
1. 模拟入账只产生 Credit 与 Journal，Journal.ReservationID=0；不得产生 Reservation 或 ReservationEntry；伪造 SIMULATED_CREDIT ReservationEntry 必须拒绝。
2. ReservationCreated 必须且只能派生一条 CREATED Entry，校验 EventSequence、CommandSequence、ORDER_FUNDING 来源、OrderID、SourceOrdinal=1、Amount/Before/After、Version=1、FundingJournalID；重复 CREATED 必须拒绝。
3. ReservationEntry 来源唯一键按 ReservationID 作用域隔离；Journal SourceType 与 ReservationEntry SourceType 分开验证。
4. BuyerReleasedQuote=0 时 TradeSettled 显式记录 0，但不创建零金额 Released Entry；零金额 Posting/Entry/Mutation 一律拒绝。
5. V2 每种 Order 事件均显式 Origin/AccountID/ReservationID；Funded 生命周期归属不可变；Funded REJECTED 无 Reservation；V1 Legacy 仅由 V1 Decoder 恢复。
6. V1 Idempotency Scope 仅 PLACE_LIMIT/PLACE_MARKET/CANCEL，迁移后逐字段比较完整 IdempotencyResult；V2 新 Scope 使用封闭枚举，未知值拒绝。


## 16. 设计冻结专项验收矩阵

| ID | 测试主题 | 强制断言 | 当前状态 |
|---|---|---|---|
| FZ-01 | V1 兼容 | 七种 EventType、三种 CommandType、三个 Scope、V1 DTO/Market 语义保持不变 | NOT COVERED |
| FZ-02 | 幂等永久保留 | ExpiresAt=nil、RetentionPolicy=permanent；Lookup 不过滤过期；Snapshot/Replay 全量保留；无清理路径 | NOT COVERED |
| FZ-03 | V2 Scope/Command | 在线命令与 Scope 一一映射；未知值拒绝；MIGRATION_IMPORT 不进入幂等索引 | NOT COVERED |
| FZ-04 | Result Union | ResultKind 与 ManagementResult 唯一匹配；非适用字段缺省；ID/金额/Hash/序号校验 | NOT COVERED |
| FZ-05 | Envelope Scope | GLOBAL/MARKET 与 Idempotency Scope 完全隔离；GLOBAL Market 为空、MARKET 非空 | NOT COVERED |
| FZ-06 | 模拟入账 | Credit+Journal；Journal.ReservationID=0；无 Reservation/Entry；伪造模拟入账 Entry 拒绝 | NOT COVERED |
| FZ-07 | Funding CREATED | ReservationCreated 唯一派生 CREATED；字段完整；Funding Journal 双向闭合；重复/缺失/错绑拒绝 | NOT COVERED |
| FZ-08 | 零值 | BuyerReleasedQuote=0 显式保留且无零 Entry；零 Posting/Entry/Mutation 拒绝 | NOT COVERED |
| FZ-09 | Funded Order | 每种订单事件按冻结字段表验证 Origin/AccountID/ReservationID；Funded REJECTED 无资金事实 | NOT COVERED |
| FZ-10 | AppendExpected | 并发竞争同一 expected 只有一个成功；失败不发布；成功发布同一 Candidate | NOT COVERED |
| FZ-11 | 来源唯一键 | Journal/ReservationEntry SourceType 分离；Entry 来源键包含 ReservationID | NOT COVERED |
| FZ-12 | Migration 保真 | V1 IdempotencyResult 全字段保留；Frame Timestamp 保留；源 WAL 字节不变 | NOT COVERED |

本表定义实施后验收，不表示 Stage 3 测试已经执行。OS 崩溃、真实断电及硬件缓存丢失保持 UNKNOWN；SIGKILL 只能证明进程崩溃。
