# AGENTS.md — crypt-exchange 长期工作指导

> 文档类型：长期项目规则与上下文。
> 建立日期：2026-12-17。
> 角色更新：2026-12-22 取消「无独立审查者 / 单一 agent」限制，支持多 agent 角色分工与独立审查；用户保留最终验收权。
> 现行口径：Stage 3 为**单一 schema、无版本概念、无旧数据兼容、无数据迁移**的目标态。
> 权威关系：`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` 定义 Stage 3 目标态设计；`.project-execution/project-management/IMPLEMENTATION_STATUS.md` 记录实际完成状态；`.project-execution/architecture/ARCHITECTURE_DECISIONS.md` 记录已确定架构决策。源码、设计、实施与验收结论必须分开；发现冲突时先提交差异报告并暂停，不静默改变协议。

## 1. 项目定位

| 项目属性 | 当前情况 |
| --- | --- |
| 项目名称 | crypt-exchange |
| 开发语言 | Go；go.mod module 为 `github.com/cloakscn/crypto-exchange` |
| 代码仓库 | 远端 `git@github.com:yiiewang/crypt-exchange.git` |
| 当前仓库根目录 | `/data/workspace/crypt-exchange` |
| 当前主开发分支 | `dev` |
| Stage 3 设计分支 | `stage3-design`，当前检出分支 |
| 当前开发阶段 | Stage 3.1/3.2/3.3/3.4/3.5 已本地提交（`fa1a947`/`d4187e4`/`8ab1476`/`4919beb`/`dde668f`，未 Push）并经用户最终验收闭合（2026-12-19）；Stage 3.6 实施进行中（`wal.OpenStrict`、`ledger` 游标/幂等/Genesis/CXS3 Snapshot 基础切片已有未提交代码与测试；Apply 游标/幂等接线、3.4 兼容分支移除与 matching Planner 幂等元数据已完成；管理命令 Planner、engine/HTTP 切换与 Recovery 未完成，未验收）；在线 `commitBatch` 未切换 |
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

“已完成”是历史阶段记录，不代表后续实施者接手后可以跳过 Git、源码和测试核验；文档中的 PASS 属于历史证据，除非本轮真实执行，不得写成当前刚验证。

### 5.2 Stage 3 设计

六份 Stage 3 文档：

1. `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`
2. `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`
3. `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`
4. `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/retrospective/STAGE3_RETROSPECTIVE_MIGRATION_DESIGN_ARCHIVED_V1.md`（历史归档，不是现行设计契约）
5. `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`
6. `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/review-reports/STAGE3_DESIGN_REVIEW_ARCHITECTURE_CONSISTENCY_V1.md`

现行设计已统一为单一 schema 目标态：无版本字段、无版本分派、无旧数据兼容、无数据迁移、无离线历史导入。Stage 3.1、Stage 3.2、Stage 3.3 与 Stage 3.4 首版已按规格实施并经用户最终验收闭合（2026-12-19）；Stage 3.5 首版实现完成并已由用户最终验收（2026-12-19）闭合；Stage 3.6 实施进行中（基础切片已完成并测试通过，未验收、未 Commit）；实际状态以 `.project-execution/project-management/IMPLEMENTATION_STATUS.md` 为准。

### 5.3 后续路线建议（历史建议，不代表已授权）

1. Stage 3.1 — Domain / Schema / WAL：单一 schema DTO、严格 Codec、WAL 原子写入能力；已按 §3.4 调整范围完成并经用户最终验收闭合（payload DTO、`AssetID` 校验已修正；旧在线路径为过渡例外），已本地 Commit `fa1a947`、未 Push，在线 Engine 接入与过渡例外移除待后续授权。
2. Stage 3.2 — Account / Asset / Balance：首版实现完成（`ledger` 包：Account/Asset/SystemControl/ApplyBatch），已本地提交 `d4187e4`、未 Push，并经用户最终验收（2026-12-19）闭合；Balance 空投影，Journal/Posting 与余额派生留 3.3。
3. Stage 3.3 — Journal / Ledger：首版实现完成（`ledger` 包：Journal/Posting/Credit、模拟入账 Batch、用户/系统余额投影），已本地提交 `8ab1476`、未 Push，并经用户最终验收（2026-12-19）闭合。
4. Stage 3.4 — Reservation：首版实现完成（`ledger` 包：Reservation/ReservationEntry、Funding/Cancel 模板、Consumed/Released/Cancel、`Balance.Reserved` 汇总），已本地提交 `4919beb`、未 Push，并经用户最终验收（2026-12-19）闭合。
5. Stage 3.5 — Funded Order / Settlement：首版实现完成（`ledger` 交易状态与 Settlement Apply + `matching` Planner），已本地提交 `dde668f`、未 Push，并经用户最终验收（2026-12-19）闭合。
6. Stage 3.6 — Recovery / Integration：规格已确认用于实现（`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`），基础切片（`wal.OpenStrict`、`ledger` Cursors/Idempotency/RequestHash/Genesis/CXS3 Snapshot）已有未提交代码与测试；Apply 游标/幂等接线、3.4 兼容分支移除与 matching Planner 幂等元数据已完成；管理命令 Planner、engine/HTTP 切换与 Recovery 待实施，未验收；无迁移目标。

## 6. 角色与审查机制（支持多 agent 分工）

| 角色 | 责任 |
| --- | --- |
| Maintainer | 维护项目背景与架构原则；负责调查、协调、差异复核、实施计划、授权范围内任务分配与报告 |
| Designer / Implementer | 在授权范围内完成设计、文档/代码实施与测试；可同时由 Maintainer 或独立 agent 承担 |
| Reviewer | 独立审查交付物与测试证据；由不同 agent 承担时方可视为独立审查 |
| 用户 / 最终验收者 | 保留最终验收权；授权或拒绝实施、Commit、Push、合并、部署；接收审查与实施报告 |

**支持多 agent 角色分工与独立审查。** 独立审查必须由未参与该交付物设计或实施的不同 agent 完成，结论方可标注 `INDEPENDENT REVIEW`；同一 agent 自审只能标注 `MAINTAINER REVIEW (NOT INDEPENDENT)`，不得冒充独立审查。设计、实施、审查、验收结论必须分开记录；最终验收权归用户。不强制每次任务都启用多 agent，按任务风险与规模决定。

## 7. 授权规则

| 操作 | 默认权限 |
| --- | --- |
| 查看代码 | 允许 |
| 查看 Git 状态 | 允许 |
| 阅读设计文档 | 允许 |
| 只读架构分析 | 允许 |
| 制定实施计划 | 允许 |
| 修改生产代码 | 需要明确的阶段实施授权（获授权后在批准规格范围内实施，无需逐项再申请） |
| 修改测试代码 | 需要明确的阶段实施授权（同上） |
| 修改正式设计文档 | 需要明确的评审/文档修订授权（获授权后在批准范围内修改） |
| Git Commit | 需要明确授权 |
| Git Push | 需要明确授权 |
| 合并分支 | 需要明确授权 |
| 部署 | 需要明确授权 |

权限层级：

- 任何阶段实施（生产代码、测试代码及对应设计文档变更）必须取得用户明确的阶段实施授权；未获授权时只允许只读分析、评审与计划，不得修改生产代码或启动该阶段实施。
- 历史授权记录（包括 2026-12-18「修改生产代码、测试代码、正式设计文档默认允许」）仅在其当次明确授权的阶段和范围内有效，不构成后续阶段的长期默认授权；与当前会话或当前项目规则冲突时，以当前明确指令和本表为准。
- 实施完成，不代表 Commit 授权。
- Commit 完成，不代表 Push 授权。
- 工具/沙箱权限放开，不等于项目规则中的实施授权。
- 每阶段独立计划、实施、验收；验收结论仍需真实测试证据。
- 具体代码实施由获得授权的 agent 完成；可拆分为独立 Design/Implement/Review agent。
- 独立审查由未参与设计/实施的不同 agent 完成；同一 agent 自审结论仍标注 `MAINTAINER REVIEW (NOT INDEPENDENT)`，均不能替代用户最终验收。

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

- 当前分支为 `stage3-design`，HEAD 为 `dde668f`（Stage 3.5 提交），比 `origin/stage3-design` 领先 7 个提交；Stage 3.6 规格与基础实现位于未提交工作区（`wal/open_strict.go`、`ledger/cursor.go`、`ledger/idempotency.go`、`ledger/snapshot.go` 等），尚未验收。
- Stage 3.1 已由 `fa1a947` 本地提交并经用户最终验收（2026-12-19）闭合；payload DTO 与 `AssetID` 校验已修正，旧 Append/旧 Codec 按 §3.4 登记为过渡例外。
- Stage 3.2 首版实现新增 `ledger` 包：Account/Asset/SystemControl、Clone/不变量与 `ApplyBatch`；Balance 仍为空投影；未修改 `domain`/`engine`/`wal`；已本地提交 `d4187e4`、未 Push，并经用户最终验收（2026-12-19）闭合。
- 全量测试、race、vet 与 `git diff --check` 已实际通过，`ledger` 覆盖率 54.5%、`matching` 覆盖率 79.9%；Stage 3.3 首版实现完成并已由用户最终验收（2026-12-19）闭合、已本地提交 `8ab1476`；Stage 3.4 首版实现完成并已由用户最终验收（2026-12-19）闭合、已本地提交 `4919beb`；Stage 3.5 首版实现完成并已由用户最终验收（2026-12-19）闭合、已本地提交 `dde668f`；Stage 3.6 基础实现完成（`wal.OpenStrict`、Codec 标识约束、`ledger` Cursors/IdempotencyIndex/RequestHash/Genesis 配置一致性、CXS3 Snapshot 编解码与原子保存，测试通过）；管理命令 Planner、engine/HTTP 切换、Recovery 与 Migration 仍未完成；在线 `commitBatch` 切换未做。
- `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/retrospective/STAGE3_RETROSPECTIVE_MIGRATION_DESIGN_ARCHIVED_V1.md`、`.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/implementation-reports/STAGE3-1_IMPLEMENTATION_REPORT_VERSIONED_PROTOCOL_ARCHIVED_V1.md`、`.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/retrospective/STAGE3-1_RETROSPECTIVE_SPEC_CLOSURE_ARCHIVED_V1.md` 均为历史归档，不是现行契约或验收证据。
- `.project-execution/project-management/IMPLEMENTATION_STATUS.md` 记录当前代码、测试和工作区真实状态；`.project-execution/architecture/ARCHITECTURE_DECISIONS.md` 记录现行决策。
- `README.md` 仍为早期项目描述，与当前架构不一致；修正需要单独授权。
- 2026-12-22 起取消「无独立审查者 / 单一 agent」限制，支持多 agent 角色分工与独立审查；同一 agent 自审仍须标注非独立；用户保留最终验收权。

**最重要的原则：先理解，再设计；先验证，再实施；未经授权，不扩大范围；交易正确性优先。**
