# STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_EXECUTION_V1.md

DECISION RECORD
- Decision ID：DR-DOC-MIG-2026-12-24-003
- Project / Stage：crypt-exchange / Stage 3.7 文档迁移任务（独立治理任务）
- Task ID：PE-DOC-MIGRATION-001 Rev 1
- Decision Type：用户设计批准 / L3 文档迁移执行单独授权
- Question：在 `DM-13` 独立复审 V3 设计结论 PASS（0 BLOCKER / 0 MAJOR / 3 MINOR / 1 INFO）后，通过原生 AskUserQuestion 请用户决定：
  1. 是否批准 V3 文档迁移设计（`DM-11`/`DM-12`，3 个非阻塞 MINOR）作为实施依据？
  2. 是否授权 L3 文档迁移执行（不含 Commit/Push/部署）？
- Available Options：
  1. 批准 V3 设计（推荐） / 先修订 V4 再批准 / 不批准
  2. 授权 L3 迁移执行（推荐） / 暂不授权
- Selected Option：
  1. 批准 V3 设计
  2. 授权 L3 迁移执行
- User Decision：
  1. 批准 V3 设计：以 `DM-11`（盘点清单 V3）与 `DM-12`（迁移设计 V3）为实施依据；`R3-MINOR-01`～`R3-MINOR-03` 记录为已知非阻塞项，随实施报告/`DM-06` 归档，不阻塞执行。
  2. 授权 L3 文档迁移执行：范围覆盖 72 文件从 `docs/` 移动/重命名到 `.project-execution/`；按 V3 设计改写全部文档引用（含历史证据白名单/迁移注记）；`AGENTS.md`/`CHANGELOG.md` 引用改写；创建 `DM-05`/`DM-06`；追加 `.project-execution/project-management/BASELINE.md` §4、Stage 3.6 基线记录 §5（及 Retrospective Manifest §16）；清理空 `docs/` 目录；不包含 Commit/Push/部署。
- User Authorization Quote / Reference：用户 2026-12-24 对 AskUserQuestion 的回答（选择「批准 V3 设计」与「授权 L3 迁移执行」）；前置用户决策 `DR-DOC-MIG-2026-12-24-001`、`DR-DOC-MIG-2026-12-24-002`
- Authorization Scope（L3 执行）：
  1. 允许按 `DM-12` §4 映射对 `docs/` 全部 72 个已跟踪文件执行文件系统移动/重命名至 `.project-execution/`（不使用 `git mv`、不改 Git 索引），并清理确认无文件后的空 `docs/` 目录。
  2. 允许按 `DM-12` §5（含 §12.1/§12.2 白名单、§5.3/§5.4 规则、13 个代码块迁移注记、条件 H1 规则、6 处 legacy 状态裸引用消歧）改写 69 个迁移文档 + `AGENTS.md` + `CHANGELOG.md` 的路径引用；历史证据原文/历史 SHA/mtime 不改写。
  3. 允许按 `DM-12` §6 创建 `DM-06` 基线迁移记录，按 §6.4/§6.5 在 `.project-execution/project-management/BASELINE.md`、Stage 3.6 基线记录、Retrospective Manifest 追加迁移章节；保留原 Baseline ID/Commit/V1/V2 与 Git 历史。
  4. 允许创建 `DM-05` 实施报告（记录实际命令/输出、哈希矩阵、验证证据、已知 MINOR 与非阻塞项）并更新 `.project-execution/stages/stage3/stage3-7/DELIVERABLE_MANIFEST.md` 相关状态；允许 L3 执行前按 `DM-12` §7.1 备份至 `/tmp` 并在成功后清理。
  5. 允许使用 /tmp 临时脚本/备份进行改写与验证，不写入仓库。
  6. M-01 基线处理继续按用户 2026-12-24 裁定“基线迁移记录方案”执行（路径/引用/H1 迁移改写不改技术语义；`DM-06` 记录授权例外）。
- Explicitly Excluded Actions（未授权）：
  1. 未授权 Git Commit / Push / 合并 / 部署 / 修改 Git 索引（禁止 `git add/commit/mv/reset/checkout/stash` 等写操作）。
  2. 未授权修改生产代码、测试代码、`Makefile`、`README.md` 或其他未列入范围的已跟踪文件。
  3. 未授权改变原基线标识/Commit/冻结事实，未授权删除/覆盖历史文件（除按映射迁移/改名并追加迁移记录外）。
  4. 未授权修复 `R3-MINOR-01`～`R3-MINOR-03`（仅记录为非阻塞项；若需修订须另立任务/版本）。
  5. 未授权移除非迁移目标或 `docs/` 之外的文件。
- Decision Timestamp：2026-12-24（精确时刻 `UNKNOWN`）
- Related Deliverables：`DM-11`、`DM-12`、`DM-13`、`DM-05`、`DM-06`、本文件 `DM-14`；Manifest `.project-execution/stages/stage3/stage3-7/DELIVERABLE_MANIFEST.md`
- Decision Status：`AUTHORIZATION_GRANTED`

## Task Authorization（L3 文档迁移执行）

- Authorization ID：`TA-STAGE3-7-DOCMIG-EXEC-001`
- Project：crypt-exchange
- Stage / Milestone：Stage 3.7 文档迁移任务（L3 执行）
- Task ID：`PE-DOC-MIGRATION-001` Rev 1
- Maintainer：Maintainer agent（当前会话）
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- Mode：`FLEXIBLE`（Mode Decision Reference：`DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23`；本 L3 由用户 2026-12-24 单独明确授权）
- Granted By：User
- Authorization Scope Summary：按已批准 V3 设计执行 72 文件迁移/重命名、引用改写（含 AGENTS.md/CHANGELOG.md）、基线迁移记录/章节与实施报告创建；不包含 Commit/Push/部署
- Related Design Approval Reference：`DR-DOC-MIG-2026-12-24-003`（用户批准 V3 设计）；独立复审 `DM-13` PASS
- Related Task Specification：`DM-12` `.project-execution/stages/stage3/stage3-7/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V3.md`
- Allowed Modules / Files / Directories：
  - `docs/` 下全部 72 个已跟踪文件（按 V3 §4 映射移动/重命名至 `.project-execution/`）
  - `.project-execution/architecture/ARCHITECTURE_DECISIONS.md`、`.project-execution/project-management/**`、`.project-execution/stages/stage2/**`、`.project-execution/stages/stage3/**`（迁移目标与引用改写、基线章节追加）
  - `AGENTS.md`、`CHANGELOG.md`（仅路径引用改写）
  - `.project-execution/stages/stage3/stage3-7/` 下既有治理/设计/审查文件与新建 `DM-05`、`DM-06`、本文件 `DM-14`、`DELIVERABLE_MANIFEST.md`
  - 空 `docs/` 目录清理
- Forbidden Modules / Files / Directories：生产/测试 Go 代码、`Makefile`、`README.md`、`.project-execution/` 下除授权迁移目标与 `stage3-7` 外的其他文件、Git 索引/历史、仓库外除 `/tmp` 备份/脚本外的路径
- Excluded Operations：Commit、Push、合并、部署、修改 Git 索引、修改生产/测试代码、修改未授权文件
- Authorization Level(s)：`L2-DOC`（文档/基线/Manifest 更新）、`L3`（文档迁移/重命名/引用改写/空 `docs/` 清理，按本授权范围）；`L1` 只读调查
- Allowed Operations：
  - `[x] L1 READ / INVESTIGATE / ANALYZE`
  - `[x] L2-DOC`（授权文档/基线/Manifest 记录）
  - `[ ] L2-PROD`
  - `[ ] L2-TEST`
  - `[ ] L2-TEST-REMEDIATE`
  - `[ ] L2-TEST-EXEC`（文档迁移验证脚本允许；不涉及源码修改）
  - `[x] L3`（仅限本决策列出的迁移/重命名/引用改写/空 `docs/` 清理）
- L3 Separate Authorizations：
  - 操作 / 对象 / 范围：72 文件 `docs/` → `.project-execution/` 迁移/重命名；引用改写（含 `AGENTS.md`/`CHANGELOG.md`）；`DM-06`/基线迁移章节；空 `docs/` 清理
  - 用户授权原文或 Decision Record：本文件 `DR-DOC-MIG-2026-12-24-003`（用户 2026-12-24 选择「授权 L3 迁移执行」）
  - 是否允许删除/合并测试：不适用（不涉及测试）
  - 是否允许改变既有测试意图/语义：不适用
  - Git Commit / Push / 部署：均 `NOT_GRANTED`
- Explicitly NOT Granted：Commit、Push、部署、Git 索引修改、修改生产/测试代码、修复 R3-MINOR、未列入范围的文件/目录
- Conditions / Preconditions：`DM-13` PASS（已满足）；`DM-14` 本文件已实际创建；执行前按 `DM-12` §7.1 完成预登记断言、碰撞预检、72 文件哈希记录与 `/tmp` 备份；任何验证失败立即停止并报告/回滚
- Valid Until / Validity：至本次迁移执行完成并报告或用户撤销/范围变更
- Revocation / Mode Switch Handling：用户撤销或切换模式时立即停止新文件修改，按授权范围处理在途变更
- Authorization Validity：`ACTIVE`
- Revoked / Superseded At：`UNKNOWN`（未撤销）
- Revocation / Change Evidence：无
- Independent Review Required：`YES`（实施完成后须独立实施审查，再进入用户验收；Commit/Push 另行授权）
- Design Approval：已批准（`DR-DOC-MIG-2026-12-24-003`）
- User Acceptance：待实施后用户验收
- Commit / Push / Deploy：均 `NOT_GRANTED`
- Subagent / Async Task Authorizations：Implementer agent 仅限按 `DM-12` 执行授权迁移范围（见 Allowed Modules/Files/Directories）；Reviewer agent 仅限后续独立实施审查报告文件；串行执行
- 并行隔离：实施完成并验证后才可进行独立实施审查；Reviewer 不得参与实施或修改被审查文件
- 撤销通知方式：Maintainer 在当前会话记录并通知在途 Subagent 停止修改（平台不支持状态查询时标 `UNKNOWN`）
