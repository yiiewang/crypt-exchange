# MANIFEST.md — Stage 3.10（http-stdlib-migration）移除 echo v3、迁移标准库 net/http

## 阶段概览（面向人）

- 本阶段目标：移除存在无补丁漏洞的 echo v3 依赖，改用 Go 标准库 `net/http.ServeMux`，保持 HTTP 契约不变并清零第三方依赖。
- 当前进度：**已验收并冻结阶段基线** `BL-STAGE3-10-HTTP-STDLIB-2026-12-24`（`HTTP-07`）；独立复审 CONDITIONAL PASS（0 BLOCKING）；已提交并 Push。
- 用户需要做什么：无需操作；部署未授权。
- 未决问题 / 风险：Dependabot 告警清零需推送后确认。

## Manifest 元数据

- Project：crypt-exchange
- Stage / Sub-stage：Stage 3.10 HTTP 依赖整改（`stage3-10`）
- Stage ID：`stage3-10`
- Manifest Version：V3
- Maintainer：Maintainer agent（当前会话）
- Task ID：`PE-HTTP-STDLIB-MIGRATION-001`
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- 运行模式：`FLEXIBLE`（用户 2026-12-24 选择移除 echo 并直接授权设计与实施）

## 产物摘要

| Deliverable ID | Stage ID | Task ID | Artifact Type | Artifact Name | Relative Path | Owner Role | Version | Status |
|---|---|---|---|---|---|---|---|---|
| HTTP-01 | stage3-10 | PE-HTTP-STDLIB-MIGRATION-001 | DECISION_RECORD | HTTP 依赖整改方案选择与授权 | `.project-execution/stages/2026-12-24_http-stdlib-migration/decisions/STAGE3-10_DECISION_RECORD_HTTP_STDLIB_MIGRATION.md` | Maintainer | V1 | ACCEPTED |
| HTTP-02 | stage3-10 | PE-HTTP-STDLIB-MIGRATION-001 | DESIGN | 移除 echo、迁移标准库设计（RETROSPECTIVE DESIGN） | `.project-execution/stages/2026-12-24_http-stdlib-migration/design/STAGE3-10_DESIGN_HTTP_STDLIB_MIGRATION.md` | Designer | V1 | SUBMITTED |
| HTTP-03 | stage3-10 | PE-HTTP-STDLIB-MIGRATION-001 | IMPLEMENTATION_REPORT | HTTP 标准库迁移实施报告 | `.project-execution/stages/2026-12-24_http-stdlib-migration/implementation-reports/STAGE3-10_IMPLEMENTATION_REPORT_HTTP_STDLIB_MIGRATION.md` | Implementer | V1 | SUBMITTED |
| HTTP-04 | stage3-10 | PE-HTTP-STDLIB-MIGRATION-001 | TEST_REPORT | HTTP 标准库迁移测试报告 | `.project-execution/stages/2026-12-24_http-stdlib-migration/test-reports/STAGE3-10_TEST_REPORT_HTTP_STDLIB_MIGRATION.md` | Tester | V2 | ACCEPTED |
| HTTP-05 | stage3-10 | PE-HTTP-STDLIB-MIGRATION-001 | IMPLEMENTATION_REVIEW | HTTP 标准库迁移独立审查报告 | `.project-execution/stages/2026-12-24_http-stdlib-migration/review-reports/STAGE3-10_IMPLEMENTATION_REVIEW_HTTP_STDLIB_MIGRATION.md` | Reviewer | V1 | ACCEPTED |
| HTTP-06 | stage3-10 | PE-HTTP-STDLIB-MIGRATION-001 | DECISION_RECORD | Stage 3.10 验收与基线冻结授权 | `.project-execution/stages/2026-12-24_http-stdlib-migration/decisions/STAGE3-10_DECISION_RECORD_STAGE_ACCEPTANCE_BASELINE.md` | Maintainer | V1 | ACCEPTED |
| HTTP-07 | stage3-10 | PE-HTTP-STDLIB-MIGRATION-001 | BASELINE | Stage 3.10 阶段基线记录 | `.project-execution/stages/2026-12-24_http-stdlib-migration/baseline/STAGE3-10_BASELINE_STAGE_CLOSURE.md` | Maintainer | V1 | BASELINED |

## 产物详情

### HTTP-01

- Deliverable ID：`HTTP-01`
- Stage ID：`stage3-10`
- Task ID：`PE-HTTP-STDLIB-MIGRATION-001`
- Agent Task ID：无
- Artifact Type：`DECISION_RECORD`
- Artifact Name：HTTP 依赖整改方案选择与授权
- Purpose：记录用户选择移除 echo/迁移 v4 中选定标准库方案并授权设计与实施
- Relative Path：`.project-execution/stages/2026-12-24_http-stdlib-migration/decisions/STAGE3-10_DECISION_RECORD_HTTP_STDLIB_MIGRATION.md`
- Expected Format：Markdown
- Completion Criteria：用户选择、范围、授权与未授权事项完整
- Owner Role：Maintainer
- Version：`V1`
- Status：`ACCEPTED`
- Depends On：依赖与漏洞检查结论、用户 AskUserQuestion 选择
- Review Reference：不适用
- Acceptance Reference：不适用（本文件即用户决定记录）
- Supersedes：无
- Superseded By：无
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- Blockers / Notes：Commit/Push 未授权
- Legacy / Origin：无

### HTTP-02

- Deliverable ID：`HTTP-02`
- Stage ID：`stage3-10`
- Task ID：`PE-HTTP-STDLIB-MIGRATION-001`
- Agent Task ID：无（主会话直接执行）
- Artifact Type：`DESIGN`
- Artifact Name：移除 echo、迁移标准库设计（RETROSPECTIVE DESIGN）
- Purpose：给出路由/参数/JSON/错误响应/依赖与测试设计及兼容性边界
- Relative Path：`.project-execution/stages/2026-12-24_http-stdlib-migration/design/STAGE3-10_DESIGN_HTTP_STDLIB_MIGRATION.md`
- Expected Format：Markdown
- Completion Criteria：现状/目标/设计/测试/风险/回滚完整；如实标记 RETROSPECTIVE DESIGN
- Owner Role：Designer
- Version：`V2`
- Status：`ACCEPTED`
- Depends On：`HTTP-01`
- Review Reference：待独立审查
- Acceptance Reference：`HTTP-06`
- Supersedes：无
- Superseded By：无
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- Blockers / Notes：与实施同轮编写，标记 RETROSPECTIVE DESIGN
- Legacy / Origin：无

### HTTP-03

- Deliverable ID：`HTTP-03`
- Stage ID：`stage3-10`
- Task ID：`PE-HTTP-STDLIB-MIGRATION-001`
- Agent Task ID：无（主会话直接执行）
- Artifact Type：`IMPLEMENTATION_REPORT`
- Artifact Name：HTTP 标准库迁移实施报告
- Purpose：记录 server.go/main.go/测试 helper/go.mod 变更与验证命令
- Relative Path：`.project-execution/stages/2026-12-24_http-stdlib-migration/implementation-reports/STAGE3-10_IMPLEMENTATION_REPORT_HTTP_STDLIB_MIGRATION.md`
- Expected Format：Markdown
- Completion Criteria：实际变更文件、命令结果与未覆盖项
- Owner Role：Implementer
- Version：`V2`
- Status：`ACCEPTED`
- Depends On：`HTTP-02`
- Review Reference：待独立审查
- Acceptance Reference：`HTTP-06`
- Supersedes：无
- Superseded By：无
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- Blockers / Notes：生产代码仅 HTTP 传输层变更，Engine/Ledger/WAL 零改动
- Legacy / Origin：无

### HTTP-04

- Deliverable ID：`HTTP-04`
- Stage ID：`stage3-10`
- Task ID：`PE-HTTP-STDLIB-MIGRATION-001`
- Agent Task ID：无（主会话直接执行）
- Artifact Type：`TEST_REPORT`
- Artifact Name：HTTP 标准库迁移测试报告
- Purpose：记录全量/race/vet/路由测试与依赖清理验证结果
- Relative Path：`.project-execution/stages/2026-12-24_http-stdlib-migration/test-reports/STAGE3-10_TEST_REPORT_HTTP_STDLIB_MIGRATION.md`
- Expected Format：Markdown
- Completion Criteria：实际命令、输出摘要、新增测试与未覆盖项
- Owner Role：Tester
- Version：`V2`
- Status：`ACCEPTED`
- Depends On：`HTTP-03`
- Review Reference：待独立审查
- Acceptance Reference：`HTTP-06`
- Supersedes：无
- Superseded By：无
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- Blockers / Notes：Dependabot 告警清零需推送后确认（UNKNOWN）
- Legacy / Origin：无


### HTTP-05

- Deliverable ID：`HTTP-05`
- Stage ID：`stage3-10`
- Task ID：`PE-HTTP-STDLIB-MIGRATION-001`
- Agent Task ID：Platform agent ID `agent-aec7153e-8e74-450e-88a5-8521e2841815`（独立 Reviewer agent）
- Artifact Type：`IMPLEMENTATION_REVIEW`
- Artifact Name：HTTP 标准库迁移独立审查报告
- Purpose：独立核验行为兼容性、路由边界、依赖清理、范围与文档一致性
- Relative Path：`.project-execution/stages/2026-12-24_http-stdlib-migration/review-reports/STAGE3-10_IMPLEMENTATION_REVIEW_HTTP_STDLIB_MIGRATION.md`
- Expected Format：Markdown
- Completion Criteria：独立性声明、输入 SHA、实际命令、问题分级、结论
- Owner Role：Reviewer（独立）
- Version：`V1`
- Status：`VERIFIED`
- Depends On：`HTTP-02`、`HTTP-03`、`HTTP-04`
- Review Reference：不适用
- Acceptance Reference：待用户验收
- Supersedes：无
- Superseded By：无
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- Blockers / Notes：结论 CONDITIONAL PASS（0 BLOCKING / 4 NON-BLOCKING）；NB-01～04 已修正/记录
- Legacy / Origin：无


### HTTP-06

- Deliverable ID：`HTTP-06`
- Stage ID：`stage3-10`
- Task ID：`PE-HTTP-STDLIB-MIGRATION-001`
- Agent Task ID：无
- Artifact Type：`DECISION_RECORD`
- Artifact Name：Stage 3.10 验收与基线冻结授权
- Purpose：记录用户 2026-12-24 指令验收并冻结 Stage 3.10 基线、提交与 Push
- Relative Path：`.project-execution/stages/2026-12-24_http-stdlib-migration/decisions/STAGE3-10_DECISION_RECORD_STAGE_ACCEPTANCE_BASELINE.md`
- Expected Format：Markdown
- Completion Criteria：用户验收结论、基线冻结与 Commit/Push 授权完整
- Owner Role：Maintainer
- Version：`V1`
- Status：`ACCEPTED`
- Depends On：`HTTP-05`（CONDITIONAL PASS）
- Review Reference：不适用
- Acceptance Reference：不适用（本文件即验收记录）
- Supersedes：无
- Superseded By：无
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- Blockers / Notes：无
- Legacy / Origin：无

### HTTP-07

- Deliverable ID：`HTTP-07`
- Stage ID：`stage3-10`
- Task ID：`PE-HTTP-STDLIB-MIGRATION-001`
- Agent Task ID：无
- Artifact Type：`BASELINE`
- Artifact Name：Stage 3.10 阶段基线记录
- Purpose：登记阶段基线 `BL-STAGE3-10-HTTP-STDLIB-2026-12-24` 的验收依据、产物与代码哈希快照
- Relative Path：`.project-execution/stages/2026-12-24_http-stdlib-migration/baseline/STAGE3-10_BASELINE_STAGE_CLOSURE.md`
- Expected Format：Markdown
- Completion Criteria：Baseline ID、验收/授权依据、产物与代码哈希、历史关系完整
- Owner Role：Maintainer
- Version：`V1`
- Status：`BASELINED`
- Depends On：`HTTP-06`
- Review Reference：不适用
- Acceptance Reference：`HTTP-06`
- Supersedes：无
- Superseded By：无
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- Blockers / Notes：Dependabot 清零待推送后确认
- Legacy / Origin：无

## 变更文件与文档哈希（冻结时）

| 文件 | SHA-256 |
|---|---|
| `server.go` | `8ecd7870e05e2414ebe2e828f1506c2ca255f8407e0f338d6d6ab23c2ad6cd83` |
| `main.go` | `bc2d5fc55afe69e786a36e35f4727583bd29bf5b09383f9ff5241c2d8c198b4f` |
| `main_test.go` | `b988601d2483841d221a1f0f1b82f2cd6165bdb1f4dc6951ba8a32a1732f7d10` |
| `server_test.go` | `44a618fdb22b749bebf789d0b712f7d066b9745cda22360f131ef6a31c83efbf` |
| `go.mod` | `cd8d694338d2198cfc97c3ec645b224743b8a3bfdadcdeacf9eb5bd290f908d2` |
| `README.md` | `ca64906ea5e50afd9e023b87282cd8a9bec555cfdf9d1df15389add21f132d5e` |
| `CHANGELOG.md` | `80b076decee329f229096caeba087a79dfb5f20017160f873ca4ee1acdf9ecf6` |
| `.project-execution/project-management/STAGES.md` | `f139d8b583dbf0d1c604c436d40bc1ea6b5c3375003b6757bc5f42faf1e3fa9c` |
| `.project-execution/project-management/IMPLEMENTATION_STATUS.md` | `93a44ab5e384e29ae3ec945fbad4b8e40390af69ba795c079d07643a36d180e8` |
| `.project-execution/project-management/BASELINE.md` | `8032f4c7ccbc537e87dab8f108b5638ec703db313e847a225b27ce2b63ca51ff` |
| `.project-execution/stages/2026-12-24_http-stdlib-migration/decisions/STAGE3-10_DECISION_RECORD_HTTP_STDLIB_MIGRATION.md` | `4556bff315dcce8ceb25130d5f0d05f59cf2d87ae9c7973e69e84f14cedcbe56` |
| `.project-execution/stages/2026-12-24_http-stdlib-migration/design/STAGE3-10_DESIGN_HTTP_STDLIB_MIGRATION.md` | `fdb91c8e787577a7c0c7a9c43ff735bd495a3cd5d608758eb547fcc131f334ba` |
| `.project-execution/stages/2026-12-24_http-stdlib-migration/implementation-reports/STAGE3-10_IMPLEMENTATION_REPORT_HTTP_STDLIB_MIGRATION.md` | `1c2e937e2b894fab20e68d65f56fffb043a9b2ba28054ce722acea72994ca6c7` |
| `.project-execution/stages/2026-12-24_http-stdlib-migration/test-reports/STAGE3-10_TEST_REPORT_HTTP_STDLIB_MIGRATION.md` | `662e72360a8c85da16e4f54ccf92e7889ae5ede89a59acf40454cc92df8229b8` |
| `.project-execution/stages/2026-12-24_http-stdlib-migration/review-reports/STAGE3-10_IMPLEMENTATION_REVIEW_HTTP_STDLIB_MIGRATION.md` | `50413e0a482a65717a79cbf71ac292e01a4c26563668f47d3f36eda2f3448384` |
| `.project-execution/stages/2026-12-24_http-stdlib-migration/decisions/STAGE3-10_DECISION_RECORD_STAGE_ACCEPTANCE_BASELINE.md` | `211c2fe4017475640eec37667745bf6c67573fdb3688daa0409b0ae873873803` |
| `.project-execution/stages/2026-12-24_http-stdlib-migration/baseline/STAGE3-10_BASELINE_STAGE_CLOSURE.md` | `1147a0dafcfc478c461eee496b67a634f3e321a459f3ca2d812b11733c4bcd90` |

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 新建 Stage 3.10 Manifest 与 HTTP-01～04 登记 | 用户 2026-12-24 选择移除 echo 并授权设计与实施 | Stage 3.10 治理记录 | 待独立审查与用户验收 |
| V2 | 2026-12-24 | 登记 HTTP-05 独立复审报告（CONDITIONAL PASS）；HTTP-02/03/04 升 V2；按 NB-01～04 修正文档披露、Allow 头断言、STAGES/README 同步；更新哈希表 | 独立复审完成 | Stage 3.10 记录 | 独立复审 CONDITIONAL PASS；待用户验收 |
| V3 | 2026-12-24 | 登记 HTTP-06 验收/基线冻结授权、HTTP-07 阶段基线（`BL-STAGE3-10-HTTP-STDLIB-2026-12-24`）；HTTP-02～05 标记 ACCEPTED；更新冻结时哈希表 | 用户 2026-12-24 指令验收并冻结 Stage 3.10 基线后提交 Push | Stage 3.10 状态与基线 | 用户验收授权 |
