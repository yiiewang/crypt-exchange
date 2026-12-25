# STAGE3-7_DECISION_RECORD_DESIGN_REVIEW_RULING_V1.md

DECISION RECORD
- Decision ID：DR-DOC-MIG-2026-12-24-002
- Project / Stage：crypt-exchange / Stage 3.7 文档迁移任务（独立治理任务）
- Task ID：PE-DOC-MIGRATION-001 Rev 1
- Decision Type：用户对独立设计审查 `DM-03` 问题的裁定 / 设计修订与复审阶段任务授权（L2-DOC）
- Question：`DM-03` 独立设计审查结论 CONDITIONAL PASS（0 BLOCKER / 4 MAJOR / 6 MINOR / 4 INFO）；通过原生 AskUserQuestion 请用户就以下事项作出裁定：
  1. M-01 已冻结/基线文档路径引用迁移改写的处理方式：基线迁移记录方案 / 严格新版本方案 / 冻结文档不改正文
  2. M-02 5 个含 `FINAL` 目标文件名处理：新名去 FINAL、旧冻结名保留 / 全部改名去 FINAL
  3. M-03 历史证据行/代码块中的旧路径处理：规范引用改写 + 历史证据保留注记 / 全部字面旧路径同步替换
  4. 其余设计明细：全部按设计执行 / 逐项讨论 / 仅迁移 docs 暂不改 AGENTS/CHANGELOG
- Available Options：
  1. 基线迁移记录方案（推荐） / 严格新版本方案 / 冻结文档不改正文
  2. 新名去 FINAL、旧冻结名保留（推荐） / 全部改名去 FINAL
  3. 规范引用改写 + 历史证据保留注记（推荐） / 全部字面旧路径同步替换
  4. 全部按设计明细执行（推荐） / 逐项讨论后再定 / 仅迁移 docs，暂不改 AGENTS/CHANGELOG
- Selected Option：
  1. 基线迁移记录方案
  2. 新名去 FINAL，旧冻结名保留
  3. 规范引用改写 + 历史证据保留注记
  4. 全部按设计明细执行
- User Decision：用户 2026-12-24 全部选择推荐项：
  1. **M-01 基线处理**：认可“基线迁移记录方案”——允许已 `BASELINED` 文档仅做路径/引用/H1 迁移改写（不改技术内容）；新增 `DM-06` 迁移基线记录，并在 `BASELINE.md` 与 Stage 3.6 基线记录追加迁移章节；原 Baseline ID、Commit、V1/V2 与 Git 历史保留。
  2. **M-02 FINAL 命名**：新目标 `STAGE3_ARCHITECTURE` 对应文件改用不含 `FINAL` 的主题；其余 4 个已冻结文件名中的 `FINAL` 作为历史冻结名白名单保留例外，验证规则显式列例外。
  3. **M-03 历史证据**：所有规范性/导航路径引用（含混合行的路径 token）改写为新路径；历史命令输出代码块、历史 SHA/mtime 原文保留并加迁移注记；生成精确 `file:line` 白名单供用户确认。
  4. **其余设计明细**：旧根目录 `IMPLEMENTATION_STATUS.md` 归档为 `stage3-6/discovery/` LEGACY 快照；`STAGE3-6_TASK_AUTHORIZATION_P5_P6_V1.md` 更名为 `DECISION_RECORD` 标准名；采用设计中的 Artifact Type 选择与 `stage2-3` / `PHASE2_3_*` 命名；将 `AGENTS.md`/`CHANGELOG.md` 引用改写纳入后续 L3 授权范围。
- Authorization Scope（当前阶段）：
  1. 允许按上述裁定修订盘点清单与设计为 V2（`DM-08`、`DM-09`），并接受独立复审（`DM-10`）；允许更新本 Manifest/Decision Record（L2-DOC）。
  2. 允许只读调查全仓库与 `docs/` 以生成精确白名单、更新映射与验证断言。
  3. 运行模式沿用 `FLEXIBLE`（依据 `DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23`）；FLEXIBLE 不覆盖 L3。
- Explicitly Excluded Actions（当前未授权）：
  1. 未授权执行迁移：移动/重命名/删除/改写 `docs/` 任何既有文件、`AGENTS.md`、`CHANGELOG.md`、基线记录等，均须在 `DM-10` 独立复审通过后由用户另行 L3 单独明确授权。
  2. 未授权 Commit / Push / 合并 / 部署。
  3. 未授权修改既有冻结/基线文档内容或创建 `DM-05`/`DM-06` 实际文件。
  4. 未授权扩大迁移范围至 `docs/` 之外的非引用改写目标或代码文件。
- Decision Timestamp：2026-12-24（精确时刻 `UNKNOWN`）
- Related Deliverables：`DM-03`（审查报告）、`DM-07`（本记录）、`DM-08`（盘点 V2）、`DM-09`（设计 V2）、`DM-10`（独立复审）；Manifest `.project-execution/stages/stage3/stage3-7/DELIVERABLE_MANIFEST.md`
- Decision Status：`AUTHORIZATION_GRANTED`（仅设计修订/复审 L2-DOC）；迁移执行 `L3_NOT_GRANTED`

## Task Authorization（设计修订与复审阶段）

- Authorization ID：`TA-STAGE3-7-DOCMIG-REVISE-001`
- Project：crypt-exchange
- Stage / Milestone：Stage 3.7 文档迁移任务（设计修订与复审）
- Task ID：`PE-DOC-MIGRATION-001` Rev 1
- Maintainer：Maintainer agent（当前会话）
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- Mode：`FLEXIBLE`（Mode Decision Reference：`DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23`）
- Granted By：User
- User Authorization Quote / Reference：用户 2026-12-24 对 AskUserQuestion 四项审查裁定的回答（均选择推荐项）；前序范围决策 `DR-DOC-MIG-2026-12-24-001`
- Authorization Scope Summary：允许在 `.project-execution/stages/stage3/stage3-7/` 内创建/修订设计阶段产物并完成复审；不移动/改写任何既有文件
- Related Design Approval Reference：设计 V2 待 `DM-10` 复审后由用户决定
- Related Task Specification：`DELIVERABLE_MANIFEST.md`（`DM-08`、`DM-09`、`DM-10`）
- Allowed Modules / Files / Directories：`.project-execution/stages/stage3/stage3-7/discovery/STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY_V2.md`、`.project-execution/stages/stage3/stage3-7/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V2.md`、`.project-execution/stages/stage3/stage3-7/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V2.md`、`.project-execution/stages/stage3/stage3-7/DELIVERABLE_MANIFEST.md`、`.project-execution/stages/stage3/stage3-7/decisions/STAGE3-7_DECISION_RECORD_DESIGN_REVIEW_RULING_V1.md`；只读访问全仓库
- Forbidden Modules / Files / Directories：`docs/**`、`.project-execution/` 下除 `stage3-7` 外的路径、全部生产/测试代码、`AGENTS.md`、`CHANGELOG.md`、`Makefile`、`README.md`、Git 索引与历史
- Excluded Operations：文档迁移/移动/重命名/删除、引用改写、基线冻结、Commit、Push、合并、部署、修改其他文件
- Authorization Level(s)：`L2-DOC`（仅限上述目录新建/修订设计阶段产物）；`L1` 只读调查
- Allowed Operations：
  - `[x] L1 READ / INVESTIGATE / ANALYZE`
  - `[x] L2-DOC`（仅 `.project-execution/stages/stage3/stage3-7/**` 设计阶段产物）
  - `[ ] L2-PROD`
  - `[ ] L2-TEST`
  - `[ ] L2-TEST-REMEDIATE`
  - `[ ] L2-TEST-EXEC`
  - `[ ] L3`（迁移执行待 `DM-10` 复审后另行单独授权）
- L3 Separate Authorizations：无（迁移执行未授权）
- Explicitly NOT Granted：文档迁移执行、既有文件修改/删除、引用改写、基线变更、Commit、Push、部署
- Conditions / Preconditions：`DM-10` 独立复审完成并报告给用户后，另行申请 L3 迁移执行授权；期间不得移动/修改既有文件
- Valid Until / Validity：至设计 V2/复审产物提交或用户撤销/范围变更
- Revocation / Mode Switch Handling：用户撤销或切换模式时立即停止新文件修改
- Authorization Validity：`ACTIVE`
- Revoked / Superseded At：`UNKNOWN`（未撤销）
- Revocation / Change Evidence：无
- Independent Review Required：`YES`
- Design Approval：待用户决定
- User Acceptance：待用户决定
- Commit / Push / Deploy：均 `NOT_GRANTED`
- Subagent / Async Task Authorizations：Designer agent 仅限 `DM-08`/`DM-09`；Reviewer agent 仅限 `DM-10`；串行执行，Reviewer 不得参与设计或修改被审查文件
- 并行隔离：设计修订（`DM-08`/`DM-09`）完成后才可进行独立复审（`DM-10`）
- 撤销通知方式：Maintainer 在当前会话记录并通知在途 Subagent 停止修改（平台不支持状态查询时标 `UNKNOWN`）
