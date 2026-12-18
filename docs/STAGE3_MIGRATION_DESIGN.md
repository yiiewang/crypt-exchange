# Stage 3：Migration 设计历史归档

> 文档状态：**历史归档，不是现行设计契约**。
> 归档日期：2026-12-18。
> 现行设计：Stage 3 已按用户决定收敛为**无版本概念、无旧数据兼容、无数据迁移**的单一 schema 目标态。现行协议与字段契约以 `docs/STAGE3_EVENT_SCHEMA.md` 为准；阶段实际状态以 `docs/IMPLEMENTATION_STATUS.md` 为准。

## 1. 归档原因

用户明确裁定：项目没有历史数据、没有旧用户，也不需要版本兼容。因此 Stage 3 不再保留任何迁移目标：

- 不保留 `MIGRATION_IMPORT`、`LEGACY`、旧 WAL/Snapshot 转换；
- 不保留 Migration Marker、Manifest、Generation/CURRENT；
- 不保留只读历史 WAL Scanner；
- 不保留 Source→Target 的 Event / WAL / Command 序列映射；
- 不在事件、幂等结果或快照中保留用于兼容历史数据的版本字段。

这些内容只作为历史设计记录存在，**不得作为实施、测试或验收依据**。

## 2. 与现行设计的关系

现行 Stage 3 设计从空库或当前运行基线出发，目标是单一 schema 的账户与账本事件模型：

- WAL 记录只有一种事件结构，不存在按版本分派；
- 写入路径只有一种；
- 订单均为 Funded 订单，账户与 Reservation 必须存在且可追溯；
- 幂等结果、事件 Envelope 与快照均不包含版本字段；
- Replay 只应用事件事实，不重建历史兼容语义。

若未来出现真实旧数据与迁移需求，应作为**新项目决策**重新设计，而不是恢复本文历史条款。

## 3. 保留边界

本文件仅说明历史条款已被取消。现行设计的规范性来源、实施边界与验收口径分别见：

- `docs/STAGE3_EVENT_SCHEMA.md`：单一 schema 的字段、类型、枚举与严格解码契约；
- `docs/STAGE3_ARCHITECTURE.md`：账户、资产、账本、Reservation、Settlement 架构；
- `docs/STAGE3_APPLY_DESIGN.md`：Candidate Apply 与一致性验证；
- `docs/STAGE3_TEST_PLAN.md`：阶段验收矩阵；
- `docs/STAGE3_1_IMPLEMENTATION_SPEC.md`：Stage 3.1 实施规格；
- `docs/IMPLEMENTATION_STATUS.md`：代码与测试的真实完成状态。
