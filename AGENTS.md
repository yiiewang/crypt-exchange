# AGENTS.md — crypt-exchange 长期工作指导

> 文档类型：长期项目规则与上下文。
> 建立日期：2026-12-17。
> 角色更新：2026-12-18 用户明确没有独立审查者，由 Codex 承担设计、实施与 maintainer 自审（非独立），用户保留最终验收权。
> 现行口径：Stage 3 为**单一 schema、无版本概念、无旧数据兼容、无数据迁移**的目标态。
> 权威关系：`docs/STAGE3_*.md` 定义 Stage 3 目标态设计；`docs/IMPLEMENTATION_STATUS.md` 记录实际完成状态；`docs/ARCHITECTURE_DECISIONS.md` 记录已确定架构决策。源码、设计、实施与验收结论必须分开；发现冲突时先提交差异报告并暂停，不静默改变协议。

## 1. 项目定位

| 项目属性 | 当前情况 |
| --- | --- |
| 项目名称 | crypt-exchange |
| 开发语言 | Go；go.mod module 为 `github.com/cloakscn/crypto-exchange` |
| 代码仓库 | 远端 `git@github.com:yiiewang/crypt-exchange.git` |
| 当前仓库根目录 | `/data/workspace/tmp/crypt-exchange` |
| 当前主开发分支 | `dev` |
| Stage 3 设计分支 | `stage3-design`，当前检出分支 |
| 当前开发阶段 | Stage 3.1/3.2/3.3/3.4/3.5 已本地提交（`fa1a947`/`d4187e4`/`8ab1476`/`4919beb`/本轮，未 Push）并经用户最终验收闭合（2026-12-19）；Stage 3.6 待设计；在线 `commitBatch` 未切换 |
| 项目性质 | 学习、研究、演示交易基础设施 |
| 最终目标 | 构建可验证、可恢复、具备工程说服力的 Go 交易系统 |

本项目不是普通 Go CRUD 应用，也不是订单撮合 Demo；重点是交易正确性、Event Sourcing、WAL、Snapshot、崩溃恢复、账户与资金账务体系。

## 2. 建设目标

1. Single Writer Engine：单写者交易引擎。
2. Order Book：订单簿与撮合机制。
3. Event-Driven Architecture：事件驱动架构。
4. Event Sourcing：事件溯源。
5. WAL：预写日志与崩溃恢复。
6. Snapshot：快照持久化与增量 Replay。
7. Idempotency：幂等处理与请求去重。
8. Account & Ledger：账户、资产与账本。
9. Order Reservation：订单资金冻结与释放。
10. Concurrency Safety：并发一致性与故障恢复。

最终能力要求：交易状态正确；订单与资金账务一致；WAL 与 Snapshot 可靠恢复；幂等跨进程重启；并发不造成状态分叉；关键故障边界有测试证据；架构可完整解释。

## 3. 当前运行基线架构

~~~mermaid
flowchart TD
    H[HTTP API / Command Handler] --> E[Engine — Single Writer]
    E --> M[Matching / Event Generation]
    M --> B[候选 EventBatch]
    B --> W[WAL Append + fsync]
    W --> A[ApplyBatch / StateStore Clone]
    A --> P[原子发布 StateStore]
    S[Snapshot] --> R[启动恢复 Replay]
    W --> R
    P --> Q[只读查询 / 返回结果]
~~~

> 上图只描述当前运行基线，不代表 Stage 3 资金账务架构已经实现。Account、Asset、Balance、Journal、Posting、Reservation、Control 等资金状态在当前 `domain.StateStore` 中尚不存在。

## 4. 核心架构原则

| 原则 | 要求 |
| --- | --- |
| Single Writer | Engine 是交易状态唯一写入者；HTTP Handler 不得直接修改 StateStore、Orderbook、Balance、Journal 或 Reservation |
| Event Sourcing | WAL 是已提交状态变更的持久化事实来源 |
| Atomic Apply | EventBatch 是 WAL 持久化与 Apply 的原子单位 |
| Fail-stop | 持久化或状态不确定时停止接受写操作；不得包装为业务拒绝 |
| Snapshot + Replay | 通过 Snapshot 和 WAL 增量 Replay 恢复状态；Replay 只应用历史事件，不重新撮合、不重新规划、不重算命令结果 |
| Idempotency | 幂等数据必须持久化并参与恢复；第一版永久保留 |
| Fixed Point | 价格、数量、金额使用定点整数 |
| Correctness First | 正确性优先于性能；不允许为通过测试降低断言标准 |

### 当前运行基线提交顺序

```text
候选 EventBatch 校验
       ↓
WAL Append + fsync
       ↓
ApplyBatch
       ↓
原子发布 StateStore
       ↓
返回结果
```

不要把 Stage 3 目标态中的 `Candidate Apply → AppendExpected → 发布同一 Candidate` 语义错误套用到当前运行基线。当前运行基线仍使用直接 Append 流程；`AppendExpected` 已作为 WAL 层能力部分实现，但在线 Engine 尚未接入，旧 Append/旧 Codec 路径按用户 2026-12-19 决策登记为规格 §3.4 过渡例外，后续与在线切换一起移除；切换仍属后续阶段。

## 5. 阶段进度

### 5.1 已完成阶段（历史记录）

| 阶段 | 内容 | 历史结论 |
| --- | --- | --- |
| Stage 0 | 基础测试与撮合逻辑修复 | 已完成 |
| Stage 1 | Single Writer Engine | 已完成 |
| Stage 2.1 | 持久化架构设计 | 已完成 |
| Stage 2.2 | 订单事件模型设计 | 已完成 |
| Stage 2.3.1 | Domain Model 与 ApplyBatch | 已完成 |
| Stage 2.3.2 | 事件化订单执行 | 已完成 |
| Stage 2.3.3 | WAL 基础设施 | 已完成 |
| Stage 2.3.4 | Engine 持久化接入 | 已完成 |
| Stage 2.3.5 | Snapshot 与启动恢复 | 已完成 |
| Stage 2.3.6-A | 测试基础设施 | 已完成 |
| Stage 2.3.6-B | WAL 故障与真实子进程崩溃恢复测试 | 已通过 |
| Stage 2.3.6-C | Snapshot 持久化边界与崩溃恢复测试 | 已完成 |

“已完成”是历史阶段记录，不代表 Codex 接手后可以跳过 Git、源码和测试核验；文档中的 PASS 属于历史证据，除非本轮真实执行，不得写成当前刚验证。

### 5.2 Stage 3 设计

六份 Stage 3 文档：

1. `docs/STAGE3_ARCHITECTURE.md`
2. `docs/STAGE3_EVENT_SCHEMA.md`
3. `docs/STAGE3_APPLY_DESIGN.md`
4. `docs/STAGE3_MIGRATION_DESIGN.md`（历史归档，不是现行设计契约）
5. `docs/STAGE3_TEST_PLAN.md`
6. `docs/STAGE3_FINAL_ARCHITECTURE_REVIEW.md`

现行设计已统一为单一 schema 目标态：无版本字段、无版本分派、无旧数据兼容、无数据迁移、无离线历史导入。Stage 3.1、Stage 3.2、Stage 3.3 与 Stage 3.4 首版已按规格实施并经用户最终验收闭合（2026-12-19）；Stage 3.5 首版实现完成并已由用户最终验收（2026-12-19）闭合；Stage 3.6 待设计；实际状态以 `docs/IMPLEMENTATION_STATUS.md` 为准。

### 5.3 后续路线建议（历史建议，不代表已授权）

1. Stage 3.1 — Domain / Schema / WAL：单一 schema DTO、严格 Codec、WAL 原子写入能力；已按 §3.4 调整范围完成并经用户最终验收闭合（payload DTO、`AssetID` 校验已修正；旧在线路径为过渡例外），已本地 Commit `fa1a947`、未 Push，在线 Engine 接入与过渡例外移除待后续授权。
2. Stage 3.2 — Account / Asset / Balance：首版实现完成（`ledger` 包：Account/Asset/SystemControl/ApplyBatch），已本地提交 `d4187e4`、未 Push，并经用户最终验收（2026-12-19）闭合；Balance 空投影，Journal/Posting 与余额派生留 3.3。
3. Stage 3.3 — Journal / Ledger：首版实现完成（`ledger` 包：Journal/Posting/Credit、模拟入账 Batch、用户/系统余额投影），已本地提交 `8ab1476`、未 Push，并经用户最终验收（2026-12-19）闭合。
4. Stage 3.4 — Reservation：首版实现完成（`ledger` 包：Reservation/ReservationEntry、Funding/Cancel 模板、Consumed/Released/Cancel、`Balance.Reserved` 汇总），已本地提交 `4919beb`、未 Push，并经用户最终验收（2026-12-19）闭合。
5. Stage 3.5 — Funded Order / Settlement：首版实现完成（`ledger` 交易状态与 Settlement Apply + `matching` Planner），已本地提交（本轮）、未 Push，并经用户最终验收（2026-12-19）闭合。
6. Stage 3.6 — Recovery / Integration：恢复与集成能力待规划；无迁移目标。

## 6. 角色与审查机制（maintainer 自审，非独立）

| 角色 | 责任 |
| --- | --- |
| Codex（设计、实施与 maintainer 自审） | 维护项目背景与架构原则；负责调查、差异复核、实施计划、授权范围内的文档/代码实施与测试、验收口径、测试证据审查和报告；结论标注 `MAINTAINER REVIEW (NOT INDEPENDENT)`，不充当独立审查者 |
| 用户 / 最终验收者 | 保留最终验收权；授权或拒绝实施、Commit、Push、合并、部署；接收 maintainer 自审与实施报告 |

**没有外部独立审查者。** 采用 `MAINTAINER REVIEW (NOT INDEPENDENT)` 机制：maintainer 可做结构化自审、差异复核和证据审查，但所有此类结论必须明确标注“非独立”，不得写成 `INDEPENDENT REVIEW PASS`。设计与实施由同一 agent（Codex）承担，因此实施报告不能作为独立审查结论。设计、实施、验收结论必须分开记录；最终验收权归用户。

## 7. 授权规则

| 操作 | 默认权限 |
| --- | --- |
| 查看代码 | 允许 |
| 查看 Git 状态 | 允许 |
| 阅读设计文档 | 允许 |
| 只读架构分析 | 允许 |
| 制定实施计划 | 允许 |
| 修改生产代码 | 允许 |
| 修改测试代码 | 允许 |
| 修改正式设计文档 | 允许 |
| Git Commit | 需要明确授权 |
| Git Push | 需要明确授权 |
| 合并分支 | 需要明确授权 |
| 部署 | 需要明确授权 |

权限层级：

- 修改生产代码、测试代码、正式设计文档默认允许，无需逐次申请授权。
- 实施完成，不代表 Commit 授权。
- Commit 完成，不代表 Push 授权。
- 工具/沙箱权限放开，不等于项目规则中的实施授权。
- 每阶段独立计划、实施、验收；验收结论仍需真实测试证据。
- 具体代码实施由 Codex 在明确授权下完成；设计与实施由同一 agent 承担，差异复核和测试证据审查结论标注非独立。
- 没有独立审查者时，maintainer 自审结论标注 `MAINTAINER REVIEW (NOT INDEPENDENT)`，不能替代用户最终验收。

## 8. 测试验收规则

所有测试报告必须区分：

- **PASS**：实际执行且断言通过，记录命令、环境、Commit 与输出。
- **FAIL**：实际执行失败。
- **UNKNOWN**：环境或故障模型无法证明。
- **NOT COVERED**：无测试或验证手段。

故障边界示例：

| 故障场景 | SIGKILL 测试是否足够 |
| --- | --- |
| 进程异常退出 | 可以测试 |
| OS 崩溃 | 不能直接证明 |
| 真实断电 | 不能证明 |
| 硬件写缓存丢失 | 不能证明 |

不能把普通进程崩溃测试写成真实断电测试；模拟错误不能冒充真实 syscall / OS 故障；Rename 成功不等于目录项持久化。未执行命令不得标 PASS；关键交易、账务、恢复不得在最终验收中标 NOT COVERED。

## 9. 数值精度

- 价格和数量使用定点整数。
- JSON 输入保留原始十进制文本；HTTP 主路径使用 `UseNumber()`。
- 不使用 `float64` 作为价格、数量或金额主路径。
- 拒绝精度超限、非法 tick/lot、溢出、静默舍入和截断。
- 缺省、null、0 是不同状态，不得混用。

## 10. 当前已知上下文

- 当前分支为 `stage3-design`，本轮提交后本地 HEAD 领先 `origin/stage3-design` 7 个提交；Stage 3.5 已验收闭合并随本轮提交，Stage 3.6 待设计。
- Stage 3.1 已由 `fa1a947` 本地提交并经用户最终验收（2026-12-19）闭合；payload DTO 与 `AssetID` 校验已修正，旧 Append/旧 Codec 按 §3.4 登记为过渡例外。
- Stage 3.2 首版实现新增 `ledger` 包：Account/Asset/SystemControl、Clone/不变量与 `ApplyBatch`；Balance 仍为空投影；未修改 `domain`/`engine`/`wal`；已本地提交 `d4187e4`、未 Push，并经用户最终验收（2026-12-19）闭合。
- 全量测试、race、vet 与 `git diff --check` 已实际通过，`ledger` 覆盖率 54.5%、`matching` 覆盖率 79.9%；Stage 3.3 首版实现完成并已由用户最终验收（2026-12-19）闭合、已本地提交 `8ab1476`；Stage 3.4 首版实现完成并已由用户最终验收（2026-12-19）闭合、已本地提交 `4919beb`；Stage 3.5 首版实现完成并已由用户最终验收（2026-12-19）闭合、随本轮本地提交；在线 `commitBatch` 切换未做（规格明确排除），Snapshot/Recovery/IdempotencyIndex 与 Migration 仍未完成。
- `docs/STAGE3_MIGRATION_DESIGN.md`、`docs/STAGE3_1_IMPLEMENTATION_REPORT.md`、`docs/STAGE3_1_SPEC_CLOSURE_REPORT.md` 均为历史归档，不是现行契约或验收证据。
- `docs/IMPLEMENTATION_STATUS.md` 记录当前代码、测试和工作区真实状态；`docs/ARCHITECTURE_DECISIONS.md` 记录现行决策。
- `README.md` 仍为早期项目描述，与当前架构不一致；修正需要单独授权。
- 2026-12-18 起采用 maintainer 自审（非独立）机制，用户保留最终验收权；Codex 同时承担设计与实施，不再区分 Codex / CodeBuddy 角色。

**最重要的原则：先理解，再设计；先验证，再实施；未经授权，不扩大范围；交易正确性优先。**
