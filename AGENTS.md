# AGENTS.md — crypt-exchange 长期工作指导

> 文档类型：长期项目规则与迁移上下文。  
> 建立日期：2026-12-17。  
> 角色更新：2026-12-18 用户明确“没有独立审查者了，你就是 maintainer；你还是负责大脑的活，具体干活让 CodeBuddy 做”，采用 maintainer 自审（非独立）机制，用户保留最终验收权。  
> 证据边界：本文件记录项目背景、架构原则、阶段进度、实施权限、测试要求和审查机制；不替代 `docs/STAGE3_*.md` 的冻结设计协议，不构成实施报告或验收结论。  
> 权威关系：`docs/STAGE3_*.md` 定义 Stage 3 设计契约；`docs/IMPLEMENTATION_STATUS.md` 记录实际完成状态；`docs/ARCHITECTURE_DECISIONS.md` 记录已冻结架构决策。源码、设计、实施与验收结论必须分开；发现冲突时先提交差异报告并暂停，不静默改变历史协议。

## 1. 项目定位

| 项目属性 | 当前情况 |
| --- | --- |
| 项目名称 | crypt-exchange |
| 开发语言 | Go；go.mod module 为 `github.com/cloakscn/crypto-exchange` |
| 代码仓库 | 远端 `git@github.com:yiiewang/crypt-exchange.git` |
| 原工作目录 / 当前仓库根目录 | `/data/workspace/tmp/crypt-exchange` |
| 当前主开发分支 | `dev` |
| Stage 3 设计分支 | `stage3-design`，当前检出分支 |
| 当前开发阶段 | Stage 3.1 方案 A 实现与测试已在工作区（V2 协议基础设施），**最终验收待用户；尚未 Commit 固化** |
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

## 3. 现有基础架构（Stage 2 V1 逻辑概览）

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

> 上图只描述当前 Stage 2 V1 基础架构，不代表 Stage 3 V2 资金账务架构已经实现。Account、Asset、Balance、Journal、Posting、Reservation、Control 等资金状态在当前 `domain.StateStore` 中尚不存在。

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

### Stage 2 V1 真实提交顺序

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

不要把 Stage 3 冻结设计中的 `Candidate Apply → AppendExpected → 发布同一 Candidate` 语义错误套用到 Stage 2 V1。V1 WAL 只有 `Append(batch)`，没有 `AppendExpected(expected, batch)`。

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

六份 Stage 3 设计文档（设计协议层冻结）：

1. `docs/STAGE3_ARCHITECTURE.md`
2. `docs/STAGE3_EVENT_SCHEMA.md`
3. `docs/STAGE3_APPLY_DESIGN.md`
4. `docs/STAGE3_MIGRATION_DESIGN.md`
5. `docs/STAGE3_TEST_PLAN.md`
6. `docs/STAGE3_FINAL_ARCHITECTURE_REVIEW.md`

`STAGE3_FINAL_ARCHITECTURE_REVIEW.md` §9 的结论是 **DESIGN FREEZE PASS（仅设计协议层）**；设计冻结不等于 Stage 3 生产代码已实现。2026-12-18 用户授权 maintainer 完成差异闭合后，用户进一步决定 **方案 A：取消旧数据兼容/迁移，保留当前 V1 运行代码**；`docs/STAGE3_1_IMPLEMENTATION_SPEC.md` 与 `docs/STAGE3_EVENT_SCHEMA.md` 已按方案 A 修订，V2 协议基础设施与专项测试已在工作区，`docs/STAGE3_1_IMPLEMENTATION_REPORT.md` 记录本轮真实命令证据。R-15～R-19 中与 Migration 相关的旧门槛按方案 A 不再适用，其余后续门槛仍待各自阶段关闭。

### 5.3 后续路线建议（历史建议，不代表已授权）

1. Stage 3.1 — Domain / Schema / WAL：方案 A 实现与测试已在工作区（V2 协议基础设施），最终验收待用户；实施范围以 `docs/STAGE3_1_IMPLEMENTATION_SPEC.md` §4/§6/§7 与 `docs/STAGE3_EVENT_SCHEMA.md` 方案 A 修订为准。
2. Stage 3.2 — Account / Asset / Balance：待规划。
3. Stage 3.3 — Journal / Ledger：待规划。
4. Stage 3.4 — Reservation：待规划。
5. Stage 3.5 — Funded Order / Settlement：待规划。
6. Stage 3.6 — Recovery / Integration：V1→V2 Migration 已按方案 A 取消；仅保留恢复与集成能力待规划。

## 6. 角色与审查机制（maintainer 自审，非独立）

| 角色 | 责任 |
| --- | --- |
| Codex maintainer（大脑 / 架构与把关） | 维护项目背景与架构原则；只读调查、差异复核、实施计划、验收口径、测试证据审查、真实报告与权限把关；不直接写具体代码，不充当独立审查者 |
| CodeBuddy 执行者（具体干活） | 在用户明确授权和 maintainer 计划/文件清单内实施生产代码/测试代码修改、运行本地命令、提交实施结果；不得自行扩大范围、修改冻结设计文档或自封验收者 |
| 用户 / 最终验收者 | 保留最终验收权；授权或拒绝实施、Commit、Push、合并、部署；接收 maintainer 自审与 CodeBuddy 实施报告 |

**没有外部独立审查者。** 采用 `MAINTAINER REVIEW (NOT INDEPENDENT)` 机制：Codex maintainer 可做结构化自审、差异复核和证据审查，但所有此类结论必须明确标注“非独立”，不得写成 `INDEPENDENT REVIEW PASS`；Codex 不得把自己写的实施报告当作独立审查结论。设计、实施、验收结论必须分开记录；最终验收权归用户。

## 7. 授权规则

| 操作 | 默认权限 |
| --- | --- |
| 查看代码 | 允许 |
| 查看 Git 状态 | 允许 |
| 阅读设计文档 | 允许 |
| 只读架构分析 | 允许 |
| 制定实施计划 | 允许 |
| 修改生产代码 | 需要明确授权 |
| 修改测试代码 | 需要明确授权 |
| 修改正式设计文档 | 需要明确授权 |
| Git Commit | 需要明确授权 |
| Git Push | 需要明确授权 |
| 合并分支 | 需要明确授权 |
| 部署 | 需要明确授权 |

权限层级：

- 计划通过，不代表实施授权。
- 实施通过，不代表 Commit 授权。
- Commit 完成，不代表 Push 授权。
- 工具/沙箱权限放开，不等于项目规则中的实施授权。
- 每阶段独立计划、授权、实施、验收；设计审查不自动授予实施权限。
- 具体代码实施由 CodeBuddy 在明确授权下完成；Codex maintainer 负责大脑工作、差异复核、测试证据审查与报告，不直接写代码。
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

不能把普通进程崩溃测试写成真实断电测试；模拟错误不能冒充真实 syscall / OS 故障；Rename 成功不等于目录项持久化。未执行命令不得标 PASS；关键交易、账务、恢复、迁移不得在最终验收中标 NOT COVERED。

## 9. 数值精度

- 价格和数量使用定点整数。
- JSON 输入保留原始十进制文本；HTTP 主路径使用 `UseNumber()`。
- 不使用 `float64` 作为价格、数量或金额主路径。
- 拒绝精度超限、非法 tick/lot、溢出、静默舍入和截断。
- 缺省、null、0 是不同状态，解码必须保留区别。
- V1 兼容入口中的 `float64` 仅用于历史 Go API / 输出表示，不得扩展为 V2 主路径。

## 10. 文档规范

- 所有正式项目文档使用中文；技术名词保留英文。
- 架构图使用 Mermaid。
- 文档内容必须与代码一致。
- 设计、实施和验收结论必须分开。
- 早期设计记录 < 后续实施报告 < 对应专项审查与测试实施证据；测试计划只定义规格，不证明执行。
- Stage 3 六份冻结文档是 Stage 3 设计契约，不是 Stage 2 实现证明，也不得反向改写 Stage 2 历史事实。

## 11. 首次启动 / 每轮接管检查

Codex 首次打开项目或重新接管时必须重新执行：

```bash
git status --short --branch
git branch -avv
git log --oneline --decorate -15
git rev-parse HEAD
git rev-parse origin/dev
git rev-parse origin/stage3-design
```

不得直接假定本地分支和远端分支一致，不得仅根据历史项目报告判断当前代码状态。

## 12. 分支与 Git 工作流

- 保留完整 Git 历史，不重新创建空仓库再复制代码。
- 保留 `stage3-design` 分支，不因切换开发工具而合并到 `dev`。
- 不立即在 `dev` 上开发 Stage 3。
- 未经授权不 Commit、Push、合并、部署、进入 Stage 3.2 或接入真实资金。
- `stash@{0}` 当前按用户决定**保留、不处理**，详见 `docs/IMPLEMENTATION_STATUS.md`；不得自动 Apply 或 Drop。

## 13. 当前已知上下文

- 六份 Stage 3 设计文档已在设计协议层冻结并于 2026-12-18 追加 Stage 3.1 闭合修订；R-15～R-19 未关闭，Stage 3 整体设计尚未完整冻结；Stage 3 生产代码未开始。
- 2026-12-18 最小文档修订明确三项口径：Stage 3.1 Codec 对 `MIGRATION_IMPORT` 和 7 个 V2 新增管理命令拒绝空 `requestId`，对 `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL` 只校验 key presence/type，在线路径由 Stage 3.2+ 校验；`accountVersionChanges` 的唯一规范 JSON key 为 `accountId`，`accountID` 不接受为别名；`matchesSummary` 元素固定为 `{makerOrderId, price, size}`，规范来源为 `STAGE3_EVENT_SCHEMA.md` §15.3。
- 2026-12-18 候选文档基线状态：5 个已修改设计文档与 5 个未跟踪治理/规格文件尚未 Commit（D-07 未关闭）；在用户明确授权 Commit 前不得称为不可变实施基线。
- 当前 `domain.EventBatch`、`wal.WAL.Append`、`engine/snapshot.go` 仍为 V1 运行基线；V2 协议基础设施已实现但 `commitBatch` 尚未切换。
- `wal.Open` 在确认不完整尾记录时会截断；不能作为 Migration 只读 Scanner。
- `CommandRejected` 不作为 DomainEvent 持久化。
- 治理文件已由 2026-12-17 的明确授权建立，并于 2026-12-18 授权更新：本文件、`docs/IMPLEMENTATION_STATUS.md`、`docs/ARCHITECTURE_DECISIONS.md`；2026-12-18 用户又明确授权直接更新本文件。上述授权均不包含 Commit/Push。
- `README.md` 仍为早期项目描述，与当前架构不一致；修正需要单独授权。
- 2026-12-18 起采用 maintainer 自审（非独立）机制，用户保留最终验收权；Codex maintainer 负责大脑工作，CodeBuddy 负责具体实施。
- 2026-12-18 用户曾撤销“方案已冻结 / 已验收”结论并要求退回修订；后续用户指出 Stage 3.1 仍不能开工，CodeBuddy 已确认停工。用户随后授权 maintainer 形成 `docs/STAGE3_1_SPEC_CLOSURE_REPORT.md` 并完成 D-01～D-10 规格闭合。随后用户明确要求自行完成 Stage 3.1 设计与实施测试，又决定 **方案 A：取消旧数据兼容/迁移，保留当前 V1 运行代码**。当前工作区已有 V2 协议基础设施与专项测试（`wal/schema_v2.go`、`wal/codec_v2.go`、`wal/wal.go`、专项测试），最终验收待用户，尚未 Commit 固化；V1 代码保留为当前运行基线；Commit/Push 未授权。

**最重要的原则：先理解，再设计；先验证，再实施；未经授权，不扩大范围；交易正确性优先。**
