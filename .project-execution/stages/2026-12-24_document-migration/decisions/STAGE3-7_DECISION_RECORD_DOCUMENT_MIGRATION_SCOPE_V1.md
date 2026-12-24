# STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_SCOPE_V1.md

DECISION RECORD
- Decision ID：DR-DOC-MIG-2026-12-24-001
- Project / Stage：crypt-exchange / Stage 3.7 文档迁移任务（独立治理任务）
- Task ID：PE-DOC-MIGRATION-001 Rev 1
- Decision Type：用户需求决策（迁移目标、范围、命名、引用改写）/ 设计阶段任务授权（L2-DOC）/ L3 迁移执行尚未授权
- Question：用户要求「迁移这些产物」并指向 `/data/workspace/crypt-exchange/docs/` 全部文档；通过原生 AskUserQuestion 确认四项迁移设计输入：
  1. 迁移目标根目录：`.project-execution/` / `docs/` 内重组
  2. 迁移范围：`docs/` 全部 72 个文件 / 仅 38 个根目录历史文档
  3. 历史文档文件名：保留原文件名 / 改为标准命名
  4. 已冻结/基线文档内部引用：仅更新活跃索引+映射表 / 同步改写全部文档引用
- Available Options：
  1. `.project-execution/`（推荐） / `docs/` 内重组
  2. `docs/` 全部 72 个（推荐） / 仅 38 个根目录历史文档
  3. 保留原文件名（推荐） / 改为标准命名
  4. 仅更新活跃索引+映射表（推荐） / 同步改写全部文档引用
- Selected Option：
  1. `.project-execution/`
  2. `docs/` 全部 72 个
  3. 改为标准命名
  4. 同步改写全部文档引用
- User Decision：迁移目标根目录为 `.project-execution/`；迁移范围为 `docs/` 全部 72 个已跟踪文件（38 个根目录历史文档 + 34 个已有 `project-management/`、`stages/` 子目录产物）；历史文档文件名改为符合 `references/artifact-naming.md` 的标准命名；已冻结/基线文档内部引用同步改写为全部新路径引用，并建立基线变更记录/版本追溯处理。
- Authorization Scope（设计阶段）：
  1. 允许在 `.project-execution/stages/stage3/stage3-7/` 授权目录内创建迁移盘点清单（`DM-01`）、迁移设计（`DM-02`）、独立设计审查报告（`DM-03`）与实施报告占位（`DM-05`），并维护本 Manifest/Decision Record（L2-DOC）。
  2. 允许只读调查 `docs/`、仓库内全部对 `docs/` 的引用与既有基线记录，以支持盘点与设计。
  3. 运行模式沿用 `FLEXIBLE`（依据 `DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23`）；该模式不覆盖 L3。
- Explicitly Excluded Actions（当前未授权）：
  1. 未授权执行文档迁移：移动、重命名、删除、改写 `docs/` 任何既有文件或其他既有文档/代码/配置，均需在 `DM-03` 独立设计审查后由用户另行 L3 单独明确授权。
  2. 未授权 Git Commit / Push / 合并 / 部署。
  3. 未授权修改既有基线记录或历史验收证据（除非后续迁移 L3 授权及迁移设计明确纳入并建立追溯记录）。
  4. 未授权扩大迁移范围到 `docs/` 之外的工程产物或非文档文件。
- Decision Timestamp：2026-12-24（精确时刻 `UNKNOWN`）
- Related Deliverables：`DM-01`、`DM-02`、`DM-03`、`DM-04`、`DM-05`；Deliverable Manifest `.project-execution/stages/stage3/stage3-7/DELIVERABLE_MANIFEST.md`
- Decision Status：`AUTHORIZATION_GRANTED`（仅设计阶段 L2-DOC）；迁移执行 `L3_NOT_GRANTED`

## Task Authorization（设计阶段）

- Authorization ID：`TA-STAGE3-7-DOCMIG-DESIGN-001`
- Project：crypt-exchange
- Stage / Milestone：Stage 3.7 文档迁移任务（设计阶段）
- Task ID：`PE-DOC-MIGRATION-001` Rev 1
- Maintainer：Maintainer agent（当前会话）
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- Mode：`FLEXIBLE`（Mode Decision Reference：`DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23`；模式不覆盖 L3）
- Granted By：User
- User Authorization Quote / Reference：用户 2026-12-24 消息「迁移这些产物」「@/data/workspace/crypt-exchange/docs/ 这些」及随后的四项 AskUserQuestion 选择
- Authorization Scope Summary：仅允许设计阶段盘点、设计与独立审查产物写入 `.project-execution/stages/stage3/stage3-7/`；不移动/修改既有文件
- Related Design Approval Reference：未批准（待设计审查后由用户决定）
- Related Task Specification：`DELIVERABLE_MANIFEST.md`（`DM-01`～`DM-05`）
- Allowed Modules / Files / Directories：`.project-execution/stages/stage3/stage3-7/**`（新建文件与 Manifest/决策记录维护）；只读访问全仓库
- Forbidden Modules / Files / Directories：`docs/**`、`.project-execution/` 下除 `stage3-7` 外的路径、全部生产/测试代码、`AGENTS.md`、`CHANGELOG.md`、`Makefile`、`README.md`、Git 索引与历史
- Excluded Operations：文档迁移/移动/重命名/删除、引用改写、基线冻结、Commit、Push、合并、部署、修改其他文件
- Authorization Level(s)：`L2-DOC`（仅限上述目录新建/维护设计阶段产物）；`L1` 只读调查
- Allowed Operations：
  - `[x] L1 READ / INVESTIGATE / ANALYZE`
  - `[x] L2-DOC`（仅 `.project-execution/stages/stage3/stage3-7/**` 设计阶段产物）
  - `[ ] L2-PROD`
  - `[ ] L2-TEST`
  - `[ ] L2-TEST-REMEDIATE`
  - `[ ] L2-TEST-EXEC`（本轮不执行测试/构建；文档迁移验证脚本另在 L3 授权后）
  - `[ ] L3`（迁移执行待独立设计审查完成后另行单独授权）
- L3 Separate Authorizations：无（迁移执行未授权）
- Explicitly NOT Granted：文档迁移执行、既有文件修改/删除、引用改写、基线变更、Commit、Push、部署
- Conditions / Preconditions：`DM-03` 独立设计审查完成并报告给用户后，另行申请 L3 迁移执行授权；期间不得移动/修改既有文件
- Valid Until / Validity：至设计阶段产物提交或用户撤销/范围变更
- Revocation / Mode Switch Handling：用户撤销或切换模式时立即停止新文件修改
- Authorization Validity：`ACTIVE`
- Revoked / Superseded At：`UNKNOWN`（未撤销）
- Revocation / Change Evidence：无
- Independent Review Required：`YES`
- Design Approval：待用户决定
- User Acceptance：待用户决定
- Commit / Push / Deploy：均 `NOT_GRANTED`
- Subagent / Async Task Authorizations：Designer agent 与 Reviewer agent 仅限各自任务 Prompt 中列出的 `DM-01`/`DM-02` 与 `DM-03` 文件范围
- 并行隔离：设计（`DM-01`/`DM-02`）与独立审查（`DM-03`）串行；Reviewer 不得参与设计或修改被审查文件
- 撤销通知方式：Maintainer 在当前会话记录并通知在途 Subagent 停止修改（平台不支持状态查询时标 `UNKNOWN`）
