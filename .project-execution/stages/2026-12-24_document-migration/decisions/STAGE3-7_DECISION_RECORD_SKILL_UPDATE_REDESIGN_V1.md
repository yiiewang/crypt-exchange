# STAGE3-7_DECISION_RECORD_SKILL_UPDATE_REDESIGN_V1.md

> Deliverable ID：`DM-15`（V1） · Stage ID：`stage3-7` · 版本：`V1` · 日期：`2026-12-24`
> 类型：`DECISION_RECORD` · 状态：`AUTHORIZATION_GRANTED`（重设计阶段 L2-DOC）

## 首屏摘要（面向人）
- **一句话结论**：用户更新 project-execution skill 后选择「按新规范重设计再继续」，V3 迁移执行已中断、保留现场，等待 V4 设计、独立审查与新的 L3 授权。
- **当前状态**：72 个原 `docs/` 文件已移至旧布局 `.project-execution/`；`DM-05` 仅 3 行占位、`DM-06` 初稿 414 行；`docs/` 已不存在。
- **需要你做什么**：暂时无需操作；待 V4 设计与独立审查完成后，再决定是否批准设计与单独授权 L3 重整执行。
- **关键要点**：
  1. 旧 V3 布局不符合新版 skill（日期主题目录、`MANIFEST.md`、`STAGES.md`、首屏摘要）。
  2. 当前只授权设计阶段（`DM-16`/`DM-17`）与独立审查，不移动/改写任何现有文件。
  3. 旧 L3 授权（`DM-14`）仅覆盖 V3 旧布局，不自动沿用到新布局。
- **未决问题 / 风险**：已移动的 72 文件与改写引用需要再次整理；历史证据/冻结基线不得伪造或覆盖；Commit/Push/部署仍未授权。

DECISION RECORD
- Decision ID：DR-DOC-MIG-2026-12-24-004
- Project / Stage：crypt-exchange / Stage 3.7 文档迁移任务（独立治理任务）
- Task ID：PE-DOC-MIGRATION-001 Rev 1
- Decision Type：流程调整 / 重设计授权（L2-DOC 设计阶段）
- Question（用户要求）：用户更新 project-execution skill 并要求重新载入 `/project-execution`；我发现新规范将阶段目录改为 `.project-execution/stages/YYYY-MM-DD_<topic-slug>/` + 每阶段 `MANIFEST.md` + `project-management/STAGES.md` + 首屏摘要，与已执行一半的 V3 迁移布局不一致，询问如何处理已执行一半的迁移。
- Available Options：
  1. 按新规范重设计再继续（推荐）：暂停继续写入，如实记录中断状态，按新版 skill 修订迁移设计并重新独立审查、授权后完成剩余校验。
  2. 先按 V3 旧布局收尾：继续完成 V3 验证/DM-05，后续另立任务适配新规范。
  3. 回滚后重新设计：恢复到 `cd03160` 再按新规范重新设计与执行。
- Selected Option：按新规范重设计再继续（推荐）
- User Decision：
  - 用户选择「按新规范重设计再继续」；随后用户补充消息「现在整理产物文件会快很多」，确认按此方向推进。
- User Authorization Quote / Reference：2026-12-24 用户 AskUserQuestion 回答（选项「按新规范重设计再继续（Recommended）」）；用户后续消息「现在整理产物文件会快很多」。
- Running Mode：`FLEXIBLE`（模式依据 `DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23`）；FLEXIBLE 不覆盖 L3，文档迁移/重命名仍须单独明确授权。
- Authorization Scope（本决策）：
  1. 允许 Maintainer 记录本决策、更新 Manifest 治理状态并预登记 `DM-15`～`DM-19`（L2-DOC）。
  2. 允许 Design agent 在只读调查后创建 `DM-16` 盘点清单 V4 与 `DM-17` 迁移设计 V4（仅新增这两个文件；禁止移动/改写既有文件）。
  3. 允许独立 Reviewer agent 审查 V4 设计并创建 `DM-18` 审查报告（仅新增该文件）。
  4. 允许在审查通过后向用户征求设计批准与 L3 重整执行授权（`DM-19`）。
- Explicitly Excluded Actions（未授权）：
  1. 未授权继续按 V3 旧布局执行迁移或写 `DM-05`。
  2. 未授权移动/重命名/删除/改写任何现有文件（`docs/` 已不存在，`.project-execution/` 下 87 个文件保持现状），包括已迁移 72 文件与 stage3-7 既有产物。
  3. 未授权新建 `MANIFEST.md`/`STAGES.md` 或执行目录重排（留待 V4 设计审查与 `DM-19`）。
  4. 未授权修改 `AGENTS.md`、`CHANGELOG.md`、生产/测试代码、`Makefile`、`README.md`。
  5. 未授权 Commit、Push、合并、部署或修改 Git 索引。
  6. 未授权修复 `R3-MINOR-01`～`R3-MINOR-03`（历史非阻塞项，仅保留记录）。
- Decision Timestamp：2026-12-24（精确时刻 `UNKNOWN`）
- Related Deliverables：`DM-15`（本文件）、`DM-16`、`DM-17`、`DM-18`、`DM-19`；历史输入 `DM-11`、`DM-12`、`DM-13`、`DM-14`
- Decision Status：`AUTHORIZATION_GRANTED`（仅设计阶段 L1/L2-DOC）

## 事实记录：skill 更新与中断现场（只读核验）

- 新版 skill：`/root/.codebuddy/skills/project-execution/`（`SKILL.md` 等 2026-12-24 15:12～15:26 更新）已重新载入；关键变化：
  - 阶段目录改为 `.project-execution/stages/YYYY-MM-DD_<topic-slug>/`，每阶段独立 `MANIFEST.md`，项目级索引 `.project-execution/project-management/STAGES.md`，不再使用 `stageX/stageX-Y` 嵌套目录。
  - 每份产物需开头有「首屏摘要」（模板 `templates/engineering-document.md`）；Manifest 需「阶段概览」。
  - 既有 `docs/` 属 legacy 位置，默认不迁移；迁移必须作为独立任务重新设计、审查并获用户明确授权。
  - 每阶段审查/复审最多 2 轮；剩余非阻断项按 `CONDITIONAL PASS` 交用户决定；审查区分 `BLOCKING`/`NON-BLOCKING`。
- 工作区实际状态（2026-12-24 读取，HEAD `cd03160`）：
  - `git status --porcelain --untracked-files=all` 汇总：`72 D`（`docs/` 下已跟踪文件全部删除）、`2 M`（`AGENTS.md`、`CHANGELOG.md`）、`87 ??`（`.project-execution/` 全部文件：72 个迁移目标 + 15 个 stage3-7 文件）。
  - `docs/` 目录已不存在（空目录已清理）；`git diff --stat -- AGENTS.md CHANGELOG.md` 为 `2 files changed, 12 insertions(+), 12 deletions(-)`。
  - `.project-execution/stages/stage3/stage3-7/implementation-reports/STAGE3-7_IMPLEMENTATION_REPORT_DOCUMENT_MIGRATION_V1.md` 仅 3 行，首行 `PROVISIONAL — implementation report content is being finalized after §8 verification; path is pre-registered as DM-05.`。
  - `.project-execution/stages/stage3/stage3-7/baseline/STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md` 414 行初稿已存在。
  - `.project-execution/project-management/STAGES.md` 不存在；`BASELINE.md`、`IMPLEMENTATION_STATUS.md` 已存在。
  - 原 V3 `DM-14` L3 授权执行于 2026-12-24 中途被用户中断；未取得最终实施报告/验证/验收，V3 布局不再继续。

## 旧授权处置

- `DM-14`（`DR-DOC-MIG-2026-12-24-003`）为 V3 旧布局执行授权，属历史有效授权记录，保留不删；其未完成部分不再按旧布局继续执行。
- 新布局的移动/重命名/引用再改写/基线章节更新等 L3 操作需待 V4 设计经独立审查（`DM-18`）后由用户单独明确授权，形成 `DM-19`；`DM-14` 不自动覆盖新范围。
- 已发生的 72 文件移动、引用改写、`DM-06` 初稿保留为事实状态；不擅自回滚、删除或覆盖。

## Task Authorization（V4 重设计阶段，仅 L1/L2-DOC）

- Authorization ID：`TA-STAGE3-7-DOCMIG-REDESIGN-001`
- Project：crypt-exchange
- Stage / Milestone：Stage 3.7 文档迁移任务（重设计）
- Task ID：`PE-DOC-MIGRATION-001` Rev 1
- Maintainer：Maintainer agent（当前会话）
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- Mode：`FLEXIBLE`（L3 仍需单独授权）
- Granted By：User（2026-12-24 选项「按新规范重设计再继续」）
- Authorization Scope Summary：按新版 skill 重新盘点（`DM-16`）与设计（`DM-17`），并独立审查（`DM-18`）后向用户申请设计批准与 L3 重整授权（`DM-19`）
- Allowed Modules / Files / Directories：
  - 仅新增 `.project-execution/stages/stage3/stage3-7/discovery/STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY_V4.md`
  - 仅新增 `.project-execution/stages/stage3/stage3-7/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V4.md`
  - 仅新增 `.project-execution/stages/stage3/stage3-7/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V4.md`
  - Maintainer 维护 Manifest 与本决策记录
- Forbidden Modules / Files / Directories：除上述新增文件与 Manifest 更新外的一切文件；生产/测试代码、`AGENTS.md`、`CHANGELOG.md`、`.project-execution/` 既有文件、Git 索引
- Excluded Operations：移动/重命名/删除/改写既有文件、Commit、Push、部署
- Authorization Level(s)：`L1` 只读调查/分析；`L2-DOC` 仅限新增设计阶段治理文档（`DM-15`～`DM-18` 记录/清单/设计/审查）
- Allowed Operations：
  - `[x] L1 READ / INVESTIGATE / ANALYZE`
  - `[x] L2-DOC`（仅 `DM-15`～`DM-18` 对应文档；Manifest 状态维护）
  - `[ ] L2-PROD`
  - `[ ] L2-TEST`
  - `[ ] L2-TEST-REMEDIATE`
  - `[ ] L2-TEST-EXEC`
  - `[ ] L3`（新布局迁移/重命名/引用改写/空目录清理/基线章节改写均未授权）
- L3 Separate Authorizations：无（待 `DM-19`）
- Explicitly NOT Granted：任何文件移动/重命名/删除/改写；`MANIFEST.md`/`STAGES.md` 创建或目录重排；Commit/Push/部署/Git 索引修改；生产/测试代码与未授权文档修改
- Conditions / Preconditions：`DM-16`/`DM-17` 必须先完成并经 `DM-18` 独立审查；V4 设计须写明新规范目录映射、`MANIFEST.md`/`STAGES.md`、首屏摘要适用范围、基线追溯、引用改写与验证/回滚；之后需用户批准与单独 L3 授权
- Valid Until / Validity：至重设计审查完成并向用户报告；或用户撤销/范围变更
- Revocation / Mode Switch Handling：用户撤销或切换模式时立即停止新增文档；不得继续写入
- Authorization Validity：`ACTIVE`（仅设计阶段）
- Revoked / Superseded At：`UNKNOWN`
- Revocation / Change Evidence：无
- Independent Review Required：`YES`（`DM-18`）
- Design Approval：待定（V4 设计尚未生成）
- User Acceptance：待定
- Commit / Push / Deploy：均 `NOT_GRANTED`
- Subagent / Async Task Authorizations：Design agent 仅可新增 `DM-16`/`DM-17`；Reviewer agent 仅可新增 `DM-18`；串行执行（先设计后审查）
- 并行隔离：设计完成并写入文件后，Reviewer 才能开始；Reviewer 不得修改被审查文件
- 撤销通知方式：Maintainer 在当前会话记录并通知在途 Subagent 停止修改（平台不支持状态查询时标 `UNKNOWN`）

## 验收标准（本轮重设计）

- `DM-16` 覆盖迁移对象当前实际路径与目标新路径，统计来自只读命令。
- `DM-17` 明确新规范目录结构（含 `STAGES.md`）、每阶段 `MANIFEST.md`、首屏摘要适用范围、对既有 72 文件与 stage3-7 既有产物的处理、引用改写规则、基线迁移记录、验证与回滚。
- `DM-18` 独立审查结论明确；未修改任何现有文件、未执行 Git 写操作。
- 所有新文档含首屏摘要，路径/版本/字段符合新版 skill 模板要求。
