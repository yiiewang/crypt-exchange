# BASELINE.md — 项目基线总索引

> 文档类型：项目级正式基线登记与当前基线指针。
> 新建日期：2026-12-24。

## 首屏摘要（面向人）

- **一句话结论**：功能基线仍为 `BL-STAGE3-6-INTEGRATION-2026-12-24`（Stage 3.6 最终验收通过）；另新增 Stage 3.7 文档迁移阶段基线 `BL-STAGE3-7-DOC-MIGRATION-2026-12-24`（2026-12-24 用户验收后冻结）。
- **当前状态**：Stage 3.6 功能基线 `BASELINED`；Stage 3.7 文档迁移阶段基线 `BASELINED`；目录已规范化为 `.project-execution/stages/` 下 `YYYY-MM-DD_<topic-slug>` 布局。
- **需要你做什么**：无需操作；Stage 3.7 验收后的 Commit/Push/部署未授权。
- **关键要点**：Stage 3.6 功能基线记录路径已更新为新布局实际路径，历史 Commit/Freeze 原样保留；Stage 3.7 阶段基线记录见 `.project-execution/stages/2026-12-24_document-migration/baseline/STAGE3-7_BASELINE_STAGE_CLOSURE.md`（`DM-21`）；迁移变更记录见 `DM-06` 与 `DM-05`。
- **未决问题 / 风险**：外部旧路径引用 `UNKNOWN`；旧 `_V1` 后缀历史文件保持原名。

## 1. 当前正式基线指针

- **Current Baseline ID**：`BL-STAGE3-6-INTEGRATION-2026-12-24`
- **Stage**：Stage 3.6 Recovery / Integration（`crypt-exchange`）
- **Freeze Time**：2026-12-24（用户最终验收后）
- **Base Commit**：`dde668f5dc97990a0eec374cf320f4d44f5cf556`（Stage 3.5 提交）
- **Baseline Commit**：`62de503`（Stage 3.6 主提交，已推送 `origin/stage3-design`，2026-12-24）
- **Baseline Record**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/baseline/STAGE3-6_BASELINE_INTEGRATION_V1.md`
- **Status**：`BASELINED`（Stage 3.6 最终验收通过并记录基线；真实断电等未证明事项保持 `UNKNOWN`）

## 2. 基线条目

| Baseline ID | Stage | Freeze Time | 纳入产物 / 路径 / 版本 | 验收 / 授权依据 | 基线文件位置 | 状态 |
|---|---|---|---|---|---|---|
| `BL-STAGE3-6-INTEGRATION-2026-12-24` | Stage 3.6 Recovery / Integration（含流程偏离整改 M-D1～M-D5、剩余集成 N-D1/V2～N-D2/V2、P1～P6） | 2026-12-24 | 设计要求（`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` 等）；整改/设计/实施/测试/审查报告（`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/**`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/**`）；生产代码与测试（`wal/*`、`ledger/*`、`matching/*`、`engine/*`、`main.go`、`server.go` 及 `*_test.go`）；Manifest（`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md`） | 用户 2026-12-24 最终验收 P5+P6，并单独授权基线记录/Commit/Push：`DR-STAGE3-6-FINAL-2026-12-24`（`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_FINAL_ACCEPTANCE_BASELINE_COMMIT_PUSH_V1.md`） | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/baseline/STAGE3-6_BASELINE_INTEGRATION_V1.md` | `BASELINED` |
| `BL-STAGE3-7-DOC-MIGRATION-2026-12-24` | Stage 3.7 文档迁移（独立治理任务，`stage3-7`） | 2026-12-24（用户验收后） | `DM-16` V7 / `DM-17` V7 / `DM-18` V2 / `DM-19` V1 / `DM-05` V2 / `DM-06` V2 及 `MANIFEST.md`（路径与哈希快照见 `DM-21`） | 用户 2026-12-24 选择「验收通过并冻结基线」：`DM-20`（`.project-execution/stages/2026-12-24_document-migration/decisions/STAGE3-7_DECISION_RECORD_STAGE_ACCEPTANCE_BASELINE.md`）；授权依据 `DM-19` | `.project-execution/stages/2026-12-24_document-migration/baseline/STAGE3-7_BASELINE_STAGE_CLOSURE.md` | `BASELINED` |
| `BL-STAGE3-8-MINOR-REMEDIATION-2026-12-24` | Stage 3.8 Stage 3.6 最终审查遗留项整改（`stage3-8`） | 2026-12-24（用户验收后） | `REM-01` V2（整改报告）、`REM-02` V1（独立审查 PASS）、`REM-03` V1（验收与基线授权）、`REM-04` V1（阶段基线记录）及 `MANIFEST.md` V3 | 用户 2026-12-24 选择「验收 Stage 3.8 并冻结基线」：`REM-03`（`.project-execution/stages/2026-12-24_stage3-6-minor-remediation/decisions/STAGE3-8_DECISION_RECORD_STAGE_ACCEPTANCE_BASELINE.md`） | `.project-execution/stages/2026-12-24_stage3-6-minor-remediation/baseline/STAGE3-8_BASELINE_STAGE_CLOSURE.md` | `BASELINED` |
| `BL-STAGE3-9-FAULT-INJECTION-2026-12-24` | Stage 3.9 故障注入验证评估与实施（`stage3-9`） | 2026-12-24（用户验收后） | `FI-01` V2（评估）、`FI-02` V3（实施）、`FI-03` V4（测试）、`FI-04` V2（独立复审）、`FI-05` V1（验收与基线授权）、`FI-06` V1（阶段基线）及 `MANIFEST.md` V6 | 用户 2026-12-24 指令「accept & freeze Stage 3.9 baseline, then push」：`FI-05`（`.project-execution/stages/2026-12-24_fault-injection-validation-eval/decisions/STAGE3-9_DECISION_RECORD_STAGE_ACCEPTANCE_BASELINE.md`） | `.project-execution/stages/2026-12-24_fault-injection-validation-eval/baseline/STAGE3-9_BASELINE_STAGE_CLOSURE.md` | `BASELINED` |
| `BL-STAGE3-10-HTTP-STDLIB-2026-12-24` | Stage 3.10 HTTP 依赖整改（`stage3-10`） | 2026-12-24（用户验收后） | `HTTP-01` V1～`HTTP-05`（授权/设计/实施/测试/独立复审）、`HTTP-06` V1（验收与基线授权）、`HTTP-07` V1（阶段基线）及 `MANIFEST.md` V3；代码 `server.go`/`main.go`/`main_test.go`/`server_test.go`/`go.mod`（`go.sum` 删除） | 用户 2026-12-24 指令「验收并冻结 Stage 3.10 基线 → 提交 → Push」：`HTTP-06`（`.project-execution/stages/2026-12-24_http-stdlib-migration/decisions/STAGE3-10_DECISION_RECORD_STAGE_ACCEPTANCE_BASELINE.md`） | `.project-execution/stages/2026-12-24_http-stdlib-migration/baseline/STAGE3-10_BASELINE_STAGE_CLOSURE.md` | `BASELINED` |

## 3. 历史基线与说明

- Stage 0～Stage 3.5 的历史验收记录与提交保留在原提交历史及 legacy 文档中（`docs/IMPLEMENTATION_STATUS.md`、`docs/STAGE2_*`、`docs/STAGE3_*` 历史报告），本次不迁移/不改写历史文档。
- 已冻结产物后续变更必须保留历史版本追溯关系（新版本递增、Supersedes/Superseded By）并重新走审查/验收流程。
- Commit/Push 已按用户单独授权执行；部署仍 `NOT_GRANTED`。

## 4. 文档迁移变更记录（2026-12-24）

- Migration ID：`MIG-DOC-2026-12-24-001`；Baseline Change ID：`BL-MIG-DOC-2026-12-24`；原基线 `BL-STAGE3-6-INTEGRATION-2026-12-24` 继续有效，本记录仅登记路径迁移变更。
- 授权依据：`DR-DOC-MIG-2026-12-24-001`、`DR-DOC-MIG-2026-12-24-002`（基线迁移记录方案裁定）及 L3 迁移执行授权 Decision Record。
- 迁移记录：`DM-06` `.project-execution/stages/2026-12-24_document-migration/baseline/STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md`；实施记录：`DM-05` `.project-execution/stages/2026-12-24_document-migration/implementation-reports/STAGE3-7_IMPLEMENTATION_REPORT_DOCUMENT_MIGRATION_V1.md`。
- 迁移范围：`docs/` 全部 72 个已跟踪工程文档迁至 `.project-execution/`；原 `docs/project-management/BASELINE.md` → 当前路径；原 `docs/stages/stage3/stage3-6/baseline/STAGE3-6_BASELINE_INTEGRATION_V1.md` → `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/baseline/STAGE3-6_BASELINE_INTEGRATION_V1.md`；原 `docs/IMPLEMENTATION_STATUS.md`（legacy）→ `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`。
- 说明：本次仅做路径/文件名/引用规范化与迁移注记，不改技术内容、结论、验收与 Commit 事实；原 Baseline ID、Freeze Time、Base Commit `dde668f5dc97990a0eec374cf320f4d44f5cf556`、Baseline Commit `62de503`、V1/V2 版本关系与 Git 历史保留；文档内历史 SHA-256/mtime 值均为迁移前证据，迁移前后哈希矩阵见 `DM-06`；旧路径 token 白名单见 `DM-06` 附录 B。
- 第二次迁移（目录规范化，2026-12-24）：Migration ID `MIG-DOC-2026-12-24-002`；Baseline Change ID `BL-MIG-DOC-2026-12-24-002`；授权依据 `DM-19`（用户 2026-12-24 直接执行授权）；将旧嵌套布局迁移为 11 个日期主题阶段目录、`DELIVERABLE_MANIFEST.md` 改名为 `MANIFEST.md`、新建 `STAGES.md`、活跃引用改写 646 次前缀替换 + 13 个迁移注记目标替换；按用户决定不补建 10 个历史阶段 `MANIFEST.md`。原 Baseline ID/Commit/Freeze 不变；迁移前后哈希矩阵与记录见 `DM-06` §9。

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 新建项目级基线索引；登记 `BL-STAGE3-6-INTEGRATION-2026-12-24` 与首次文档迁移 `MIG-DOC-2026-12-24-001` | 项目级基线治理 | 项目基线索引 | 历史记录 |
| V2 | 2026-12-24 | 首次迁移后 11 处旧布局路径改为新目录实际路径；新增「首屏摘要」与「## 变更记录」；补充第二次迁移 `MIG-DOC-2026-12-24-002` 说明 | 用户 2026-12-24 授权 L3 目录规范化重整（`DM-19`） | 本文件路径引用与导航；原 Baseline ID/Commit/Freeze/历史基线条目事实不变 | 用户授权（直接改；未做增量复审与独立验收） |
| V3 | 2026-12-24 | 新增 Stage 3.7 阶段基线 `BL-STAGE3-7-DOC-MIGRATION-2026-12-24` 条目与说明；首屏摘要更新 | 用户 2026-12-24 验收通过并授权冻结基线（`DM-20`、`DM-21`） | 项目基线索引新增条目；Stage 3.6 功能基线不变 | 用户验收授权 |
| V4 | 2026-12-24 | 记录 Stage 3.6 基线后文档/测试原地整改（Stage 3.8）：P6 实施/测试报告计数措辞与 Manifest §14 修正、测试断言加强；原基线 ID/Commit/Freeze 与历史基线条目不变 | 用户 2026-12-24 授权修复 Stage 3.6 最终审查遗留 MINOR/INFO | Stage 3.6 历史文档原地修订与测试精度 | 用户授权；待独立复审 |
| V5 | 2026-12-24 | 新增 Stage 3.8 阶段基线 `BL-STAGE3-8-MINOR-REMEDIATION-2026-12-24` 条目 | 用户 2026-12-24 验收 Stage 3.8 并授权冻结基线 | 项目基线索引新增条目 | 用户验收授权 |
| V6 | 2026-12-24 | 新增 Stage 3.9 阶段基线 `BL-STAGE3-9-FAULT-INJECTION-2026-12-24` 条目 | 用户 2026-12-24 验收并授权冻结 Stage 3.9 基线 | 项目基线索引新增条目 | 用户验收授权 |
| V7 | 2026-12-24 | 新增 Stage 3.10 阶段基线 `BL-STAGE3-10-HTTP-STDLIB-2026-12-24` 条目 | 用户 2026-12-24 验收并授权冻结 Stage 3.10 基线 | 项目基线索引新增条目 | 用户验收授权 |
