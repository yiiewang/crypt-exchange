# STAGES.md — 项目阶段/任务索引

> 文档类型：项目级阶段索引（`Stage ID → 日期主题目录 → 状态/基线 → Manifest`）。
> 最后核对：2026-12-24。

## 首屏摘要（面向人）

- **一句话结论**：项目阶段目录已按 `YYYY-MM-DD_<topic-slug>/` 规范化为 14 个独立目录；Stage 3.6、Stage 3.7 文档迁移、Stage 3.8 遗留项整改与 Stage 3.9 故障注入验证均已验收并基线冻结。
- **当前状态**：14 个阶段目录；Stage 3.7/3.8/3.9/3.10 已验收并基线冻结；stage3-7/3-8/3-9/3-10 有 `MANIFEST.md`（其余历史阶段按用户 2026-12-24 决定不补建）。
- **需要你做什么**：无需操作；Commit/Push/部署未授权。
- **关键要点**：
  1. Stage 2.1～3.5 为历史已完成阶段，无正式基线记录；Stage 3.6 已验收并基线冻结（`BL-STAGE3-6-INTEGRATION-2026-12-24`）。
  2. Stage 3.7 为文档迁移治理任务（非功能阶段），其 `MANIFEST.md` 记录 `DM-01`～`DM-19`。
  3. 历史阶段只有产物、无独立 `MANIFEST.md`；索引与导航以本文件和产物文档自身元数据为准。
- **未决问题 / 风险**：历史阶段产物状态多以文档自身记录为准，部分 `UNKNOWN`；外部路径引用 `UNKNOWN`。

## 阶段索引

| Stage ID | 主题 | 日期主题目录（相对 `.project-execution/stages/`） | 状态 | Baseline ID | Manifest 路径 |
|---|---|---|---|---|---|
| stage2-1 | Stage 2.1 订单持久化架构设计 | `2026-12-16_stage2-1-order-event-persistence` | 历史已完成 | 无正式基线记录 | 无（用户决定不补建） |
| stage2-2 | Stage 2.2 订单事件模型设计 | `2026-12-16_stage2-2-order-event-model` | 历史已完成 | 无正式基线记录 | 无（用户决定不补建） |
| stage2-3 | Stage 2.3 持久化与恢复实施/审查 | `2026-12-16_stage2-3-persistence-fault-recovery` | 历史已完成/已通过 | 无正式基线记录 | 无（用户决定不补建） |
| stage3 | Stage 3 账户账本总体设计（Stage 级） | `2026-12-17_stage3-account-ledger-architecture` | 现行设计契约与历史归档混合 | 部分产物纳入 `BL-STAGE3-6-INTEGRATION-2026-12-24`；无独立基线 | 无（用户决定不补建） |
| stage3-1 | Stage 3.1 协议/Schema/WAL | `2026-12-18_stage3-1-protocol-schema-wal` | 已验收闭合（2026-12-19） | 无正式基线记录 | 无（用户决定不补建） |
| stage3-2 | Stage 3.2 Account/Asset/Balance | `2026-12-19_stage3-2-account-asset-balance` | 已验收闭合（2026-12-19） | 无正式基线记录 | 无（用户决定不补建） |
| stage3-3 | Stage 3.3 Journal/Ledger | `2026-12-19_stage3-3-journal-ledger` | 已验收闭合（2026-12-19） | 无正式基线记录 | 无（用户决定不补建） |
| stage3-4 | Stage 3.4 Reservation | `2026-12-19_stage3-4-reservation` | 已验收闭合（2026-12-19） | 无正式基线记录 | 无（用户决定不补建） |
| stage3-5 | Stage 3.5 Funded Order/Settlement | `2026-12-19_stage3-5-funded-order-settlement` | 已验收闭合（2026-12-19） | 无正式基线记录 | 无（用户决定不补建） |
| stage3-6 | Stage 3.6 Recovery/Integration | `2026-12-22_stage3-6-recovery-integration` | 已验收并基线冻结（2026-12-24） | `BL-STAGE3-6-INTEGRATION-2026-12-24` | 无（用户决定不补建） |
| stage3-7 | Stage 3.7 文档迁移（独立治理任务） | `2026-12-24_document-migration` | 已验收并基线冻结（2026-12-24，`DM-20`） | `BL-STAGE3-7-DOC-MIGRATION-2026-12-24`（`DM-21`）；迁移变更记录 `BL-MIG-DOC-2026-12-24`、`BL-MIG-DOC-2026-12-24-002` | `.project-execution/stages/2026-12-24_document-migration/MANIFEST.md` |
| stage3-8 | Stage 3.8 Stage 3.6 最终审查遗留项整改 | `2026-12-24_stage3-6-minor-remediation` | 已验收并基线冻结（2026-12-24，`REM-03`） | `BL-STAGE3-8-MINOR-REMEDIATION-2026-12-24`（`REM-04`） | `.project-execution/stages/2026-12-24_stage3-6-minor-remediation/MANIFEST.md` |
| stage3-9 | Stage 3.9 故障注入验证评估与实施 | `2026-12-24_fault-injection-validation-eval` | 已验收并基线冻结（2026-12-24，`FI-05`） | `BL-STAGE3-9-FAULT-INJECTION-2026-12-24`（`FI-06`） | `.project-execution/stages/2026-12-24_fault-injection-validation-eval/MANIFEST.md` |
| stage3-10 | Stage 3.10 HTTP 依赖整改（移除 echo，迁移标准库 net/http） | `2026-12-24_http-stdlib-migration` | 已验收并基线冻结（2026-12-24，`HTTP-06`） | `BL-STAGE3-10-HTTP-STDLIB-2026-12-24`（`HTTP-07`） | `.project-execution/stages/2026-12-24_http-stdlib-migration/MANIFEST.md` |

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 新建项目级阶段索引（11 行）；记录历史阶段不补建 MANIFEST 的用户决定 | 用户 2026-12-24 授权按 project-execution 标准整理文件（`DM-19`） | 项目阶段导航 | 用户授权（直接改；未做增量复审与独立验收） |
| V2 | 2026-12-24 | stage3-7 状态更新为已验收并基线冻结，登记 `BL-STAGE3-7-DOC-MIGRATION-2026-12-24`；首屏摘要更新 | 用户 2026-12-24 验收通过并授权冻结基线（`DM-20`、`DM-21`） | stage3-7 索引行与摘要 | 用户验收授权 |
| V3 | 2026-12-24 | 新增 stage3-8 行（Stage 3.6 遗留项整改） | 用户 2026-12-24 授权修复 Stage 3.6 全部遗留项 | 阶段索引 | 用户授权 |
| V4 | 2026-12-24 | stage3-8 状态更新为已验收并基线冻结，登记 `BL-STAGE3-8-MINOR-REMEDIATION-2026-12-24`；摘要更新为 12 个目录 | 用户 2026-12-24 验收并授权冻结基线（`REM-03`/`REM-04`） | stage3-8 索引与摘要 | 用户验收授权 |
| V5 | 2026-12-24 | 新增 stage3-9 行（故障注入验证评估）；摘要更新为 13 个目录 | 用户 2026-12-24 选择「故障注入验证评估」 | 阶段索引 | 待用户确认实施范围 |
| V6 | 2026-12-24 | stage3-9 状态更新为已验收并基线冻结，登记 `BL-STAGE3-9-FAULT-INJECTION-2026-12-24`；摘要更新 | 用户 2026-12-24 验收并授权冻结基线（`FI-05`/`FI-06`） | stage3-9 索引与摘要 | 用户验收授权 |
| V7 | 2026-12-24 | 新增 stage3-10 行（HTTP 依赖整改）；摘要更新为 14 个目录 | 用户 2026-12-24 选择移除 echo 并授权设计与实施 | 阶段索引 | 待用户验收 |
| V8 | 2026-12-24 | stage3-10 状态更新为已验收并基线冻结，登记 `BL-STAGE3-10-HTTP-STDLIB-2026-12-24` | 用户 2026-12-24 验收并授权冻结基线（`HTTP-06`/`HTTP-07`） | stage3-10 索引与摘要 | 用户验收授权 |
