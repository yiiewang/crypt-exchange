# STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md — 文档迁移盘点清单（单文件权威；文档 Version V7）

> Deliverable ID：`DM-16`（V7） · Stage ID：`stage3-7` · 版本：`V7` · 日期：`2026-12-24`
> 类型：`DISCOVERY` · 状态：`UNDER_REVIEW`（V7 已关闭 DM-18 B-01/B-02/N-01～N-03，待增量复审）
> 命名说明：按 2026-12-24 15:51 最新 `artifact-naming.md`，文件名不带版本号，本文件为单文件权威 `STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md`；版本仅记录在文档元数据 `Version` 与 `## 变更记录` 中。旧 V1～V4 副本已于 2026-12-24 经用户授权删除（见 `## 变更记录` 与 `DM-17`/`DELIVERABLE_MANIFEST.md` 维护记录）。
> 说明：本清单仅用于只读盘点和评估迁移方案，**不代表迁移授权**；不修改、移动、重命名或删除任何既有文件。L3 执行需经独立审查与新的用户单独授权（`DM-19`）。

## 首屏摘要（面向人）

- **一句话结论**：中断后的现场已经核对清楚：`.project-execution/` 现有 85 个文件（72 个原 `docs/` 迁移文件 + 13 个 stage3-7 文件，含已创建的 `DM-18` 审查报告）全部还是旧嵌套布局（`stage2/stage2-X`、`stage3/stage3-X`），缺少日期主题目录、每阶段 `MANIFEST.md` 和项目级 `STAGES.md`；需要把它们整理为新版 skill 的独立阶段目录。
- **当前状态**：只读盘点与 V7 修订完成（`DM-16` 本文件，文档 Version V7，状态 `UNDER_REVIEW`）；独立审查 `DM-18` 已给出 FAIL（2 BLOCKING / 3 NON-BLOCKING）；本轮已原地关闭 B-01（旧口径数字/事实）、B-02（已删除 V1～V4 副本死引用处置规则）、N-01（状态对齐 `UNDER_REVIEW`）、N-02（计数口径显式拆分动态自引）与 N-03（日期证据现路径），除原地修订本文件与 `DM-17` 外未移动/改写任何其他文件、未执行 Git 写操作。
- **需要你做什么**：先看 `DM-18` 的 FAIL 报告与本 V7 修订，等待增量复审结论，再决定是否批准本设计并单独授权 L3 目录重整（`DM-19`）；本次盘点本身无需操作。
- **关键要点**：
  1. 85 个现有文件 = 72 个原 `docs/` 迁移文件 + 13 个 stage3-7 文件（含 `DM-15`、无版本号盘点/设计单文件、无版本号独立审查 `DM-18`、review V1～V3、decisions 4 个、baseline V1、implementation stub V1）；其中 82 个需要移动（69 个 Stage 2/3 文档 + 13 个 stage3-7 文档），3 个项目级固定文档保持路径不变；L3 前再创建 `DM-19`（无版本号），届时 83 个阶段文件移动。B-02 处置：13 个活跃迁移文件的迁移注记指向已删除 V3 设计，按 `DM-17` §6.5 改为现行权威设计路径 + §3.2；Manifest 中 DM-01/02/08/09/11/12 的 12 处已删除副本路径改为非路径文字。
  2. 目标布局是 11 个独立阶段目录（如 `2026-12-24_document-migration/`），各含 `MANIFEST.md`；另新增项目级 `project-management/STAGES.md`；新建文件名一律不带版本号。
  3. 写入本 V7 修订前只读统计：当前 85 个文件 + 根配置共 **1351 次 / 78 文件**旧布局路径引用（`.project-execution/stages/stageX/...`，其中两份当前治理文档自身 201 次/2 文件为写入前快照）；**不含两份当前治理文档的稳定基线为 1150 次 / 76 文件**：活跃改写 **684 次 / 65 文件**（672 次前缀映射 + Manifest 12 次已删除副本路径改非路径文字；含 13 个活跃迁移文件的迁移注记目标修正）、历史证据白名单 **447 次 / 10 文件**（7 个现存 stage3-7 历史治理文件 64、`DM-06` 首次矩阵 312、Stage 3.6 基线快照 18、Retrospective Manifest 快照 53）、独立审查 `DM-18` 证据 **19 次 / 1 文件**（move-only 放行）；当前治理文档自身引用随编辑动态变化，不进入稳定断言。
  4. 旧 `docs/` 白名单：非 stage3-7 文件保持 240 次/46 文件；stage3-7 历史文件 712 次/9 文件 + `DM-18` 审查证据 11 次/1 文件 + 当前治理文档自身 47 次/2 文件（写入前快照：本盘点 11、本设计 36；合计 770 次/12 文件）；不含两当前治理文档的稳定基线为 963 次/56 文件；仓库内 `.project-execution/` 之外 0 次。旧 V1～V4 盘点/设计副本已删除；现存带 `_V1`/`_V2`/`_V3` 后缀的既有历史文件保持原名、不批量改名；新建产物不带版本号，修订一律原地更新 + `## 变更记录`。
  5. 85 个文件中 4 个已有「首屏摘要」章节（本盘点、本设计、`DM-15`、`DM-18`），`DELIVERABLE_MANIFEST.md` 有「阶段概览」，其余 80 个无首屏摘要；默认不给 72 个历史迁移文档回填（保护冻结内容与哈希），作为需用户在设计批准时确认的例外项；新/修订治理文档必须含首屏摘要 + `## 变更记录`。
- **未决问题 / 风险**：
  - 具体阶段日期（尤其 stage2-3、stage3-6）是依据文档头/提交历史推断的“证据日期”，精确创建日期 `UNKNOWN`，需确认目录日期取值。
  - `DELIVERABLE_MANIFEST.md` 重命名为 `MANIFEST.md` 后历史记录如何保留（默认原记录完整保留在 `MANIFEST.md`，不删除；DM-01/02/08/09/11/12 的 6 行摘要表 + 6 行详情 = 12 处已删除副本路径改为非路径文字“已删除（原 V1/V2/V3 副本，2026-12-24 用户授权删除并合并至当前权威文件）”；是否另存逐字快照待确认；Manifest 按 Manifest Version/Updated At 同步版本；未来可选快照文件以无版本号命名 `STAGE3-7_RETROSPECTIVE_LEGACY_DELIVERABLE_MANIFEST.md`）。
  - 历史阶段补建 `MANIFEST.md` 中无生命周期证据产物的 `Status` 取值（建议 `UNKNOWN`；`ARCHIVED` 为可选废弃状态，不强制每次修订使用）待确认。
  - Stage 3.6 基线记录与 Retrospective Manifest 按历史快照 move-only 保留（推荐，不改写旧基线记录正文）；如用户希望追加新的 Stage 3.6 基线记录需另行登记。
  - 「首屏摘要 / `## 变更记录` 是否回填历史文档」待确认；B-02 的 13 个迁移注记改写与 Manifest 12 处路径文字化待用户确认并纳入 `DM-19` 授权；Commit/Push/部署仍未授权；旧 V1～V4 删除备份位于 `/tmp`，是否保留由用户决定。

## 盘点元数据

- Project：`crypt-exchange`
- Inventory ID：`INV-STAGE3-7-DOCMIG-007`（Task ID：`PE-DOC-MIGRATION-001` Rev 1；V7 关闭 DM-18 B-01/B-02/N-01～N-03 修订）
- Deliverable ID：`DM-16`；Version：`V7`（文件名不带版本号：`STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md`；按 15:51 规范与 DM-18 审查结论原地修订递增）；Artifact Type：`DISCOVERY`
- Maintainer：Maintainer agent（当前由 Design agent 受命只读盘点，L2-DOC）
- Inventory Date：2026-12-24（精确时刻 `UNKNOWN`）
- Scope：
  - `.project-execution/` 下全部 **85** 个实际文件（72 个已迁移文件 + 13 个 stage3-7 文件，含 `DM-18`）及新治理文件路径；
  - 仓库根 `AGENTS.md`、`CHANGELOG.md` 的引用现状（只读统计）；
  - 后续新增产物（`DM-16`～`DM-19`、`DM-05`/`DM-06` 最终化、10 个历史阶段 `MANIFEST.md`、`STAGES.md`）的路径与登记方式（`DM-16`～`DM-18` 已存在；`DM-19` 待创建）。
- Related Task ID：`PE-DOC-MIGRATION-001` Rev 1
- 决策/授权依据：`DM-15` `DR-DOC-MIG-2026-12-24-004`（用户 2026-12-24 选择「按新规范重设计再继续」）；历史输入 `DM-04` `DR-DOC-MIG-2026-12-24-001`、`DM-07` `DR-DOC-MIG-2026-12-24-002`、`DM-14` `DR-DOC-MIG-2026-12-24-003`（历史授权，不自动覆盖新布局）
- 规范依据（2026-12-24 15:51 最新版）：`/root/.codebuddy/skills/project-execution/SKILL.md` 及 `references/output-directory-structure.md`、`artifact-naming.md`（标准文件名不带版本号；既往带 `_V1` 等后缀文档保持原名不批量改名；新产物不再带版本后缀；相同逻辑产物原地修订 + `## 变更记录`）、`artifact-lifecycle.md`（允许原地修订、基线记录为验收快照）、`deliverable-ownership.md`、`workflow.md`；模板 `templates/document-migration-inventory.md`、`templates/engineering-document.md`（含固定 `## 变更记录`）、`templates/deliverable-manifest.md`
- 当前授权：仅设计阶段 `L1/L2-DOC`（按 15:51 skill 更新与用户授权，原地修订当前无版本号 `DM-16`、`DM-17` 两个文件，关闭 `DM-18` 审查 FAIL 的 2 BLOCKING + 3 NON-BLOCKING 并等待增量复审；不修改 Manifest/`DM-18`/其他文件）；**移动/重命名/改写既有文档、创建 `MANIFEST.md`/`STAGES.md`、更新基线索引/追加迁移记录等均属 L3，当前 `L3_NOT_GRANTED`**；Commit/Push/合并/部署未授权。
- 运行模式：`FLEXIBLE`（依据 `DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23`；FLEXIBLE 不覆盖 L3）

## 1. 现状核验（只读命令实际输出）

以下均在本轮于 `/data/workspace/crypt-exchange` 只读执行（分支 `stage3-design`，HEAD `cd03160e20f1a6525420ecbdabee1c3018236442`，`cd03160`）：

| 检查 | 实际结果 |
|---|---|
| `git status --porcelain --untracked-files=all` 汇总 | **当前实际为 `72 D + 2 M + 85 ??`**：`72 D` 为 `docs/` 下已跟踪文件删除；`2 M` 为 `AGENTS.md`、`CHANGELOG.md`；`85 ??` = `.project-execution/` 全部 85 个文件未跟踪（72 个原 docs 迁移文件 + 13 个 stage3-7 文件，含已创建的 `DM-18`；本轮仅原地修订两个无版本号治理文档，未改变 `??` 数量）。 |
| `git diff --stat` / `git diff --cached --stat` | 工作区 `74 files changed, 12 insertions(+), 17819 deletions(-)`（72 个 docs 删除 + 2 个文件修改）；暂存区为空 |
| `git diff --numstat -- AGENTS.md CHANGELOG.md` | `AGENTS.md` 11/11（9 行路径改动；project-level 引用未变）；`CHANGELOG.md` 1/1（1 行 2 处路径） |
| `docs/` 目录 | 不存在（`ls docs` → No such file or directory）；仓库内 `.project-execution/` 之外无 `docs/` 字面引用；旧盘点/设计 V1～V4 共 8 个副本已从仓库删除（/tmp 有用户备份） |
| `find .project-execution -type f \| wc -l` | **85**（72 个迁移文件 + 13 个 stage3-7 文件） |
| `find .project-execution -maxdepth 3 -type d` | 仍为旧嵌套结构：`stages/stage2/{stage2-1,stage2-2,stage2-3}` 与 `stages/stage3/{design,test-plans,review-reports,retrospective,stage3-1…stage3-7}` |
| 没有 `STAGES.md` | `.project-execution/project-management/STAGES.md` 不存在；`project-management/` 仅 `BASELINE.md`、`IMPLEMENTATION_STATUS.md` |
| 没有阶段 `MANIFEST.md` | 全部阶段目录下均无 `MANIFEST.md`；唯一清单文件是 `.project-execution/stages/stage3/stage3-7/DELIVERABLE_MANIFEST.md`（529 行） |
| 没有日期主题目录 | `.project-execution/stages/` 下 0 个 `YYYY-MM-DD_<topic-slug>` 目录 |
| 文件分布 | `architecture` 1；`project-management` 2；stage2-1 1；stage2-2 1；stage2-3 13；stage3 6；stage3-1 3；stage3-2 1；stage3-3 1；stage3-4 1；stage3-5 1；stage3-6 41；stage3-7 13 |
| 命名核验 | 81 个阶段文档：3 个新建治理文档（本盘点、本设计、`DM-18` 无版本号审查报告）匹配 15:51 无版本号正则；78 个既有阶段文档带 `_V1`～`_V3` 等后缀按规范保持原名不批量改名；4 个固定名文件（3 个项目级 + `DELIVERABLE_MANIFEST.md`）不套用阶段文件名正则；4 个既有 `FINAL` 冻结名白名单保留 |
| 首屏摘要 / 变更记录现状 | 85 个文件中 4 个有「首屏摘要」章节（本盘点、本设计、`DM-15`、`DM-18`），`DELIVERABLE_MANIFEST.md` 有「阶段概览」，其余 **80** 个文件无首屏摘要；两当前治理文档与 `DM-18` 含 `## 变更记录` |
| 旧布局引用（`.project-execution/stages/...`，当前 85 文件 + 2 根配置，写入本 V7 修订前实际只读统计） | 共 **1351 次 / 78 文件**（含当前盘点/设计 201 次/2 文件写入前快照；不含两者的稳定基线 **1150 次 / 76 文件**）：72 个迁移文件内 64 文件/701 次（活跃改写 62 文件/630 次；历史快照 2 文件/71 次 = Stage 3.6 基线记录 18 + Retrospective Manifest 53；8 个迁移 stage 文档 0 引用）；stage3-7 文件内 12 文件/634 次（Manifest 38、`DM-06` 312、7 个历史治理文件 64 = 3 review V1～V3 + 4 decisions、当前盘点/设计文档 201 = 本文件 84 + 本设计 117、`DM-18` 审查 19、`DM-05` 0）；`AGENTS.md` 9 行/14 次 + `CHANGELOG.md` 1 行/2 次 = 16 次。**活跃改写 684 次/65 文件**（62 活跃迁移/项目级 630 = 其中 13 个迁移注记另需目标更新 + Manifest 38 = 26 前缀 + 12 删除路径非路径文字 + 根配置 16）；**历史白名单 447 次/10 文件**（7 历史治理 64 + `DM-06` 312 + Stage 3.6 基线 18 + Retrospective Manifest 53）；**`DM-18` 审查证据 19 次/1 文件**（move-only）；**当前治理文档自身 201 次/2 文件**（写入前快照，随编辑动态变化，不进入稳定断言） |
| `docs/` 残留 | 非 stage3-7 文件 46 文件/240 次（与 V3 白名单 `216+24=240` 一致）；stage3-7 历史文件 712 次/9 文件 + `DM-18` 审查证据 11 次/1 文件 + 当前治理文档自身 47 次/2 文件（写入前快照：本盘点 11、本设计 36）= 770 次/12 文件；不含两当前治理文档的稳定基线 963 次/56 文件；仓库内 `.project-execution/` 之外 0 次 |
| 绝对路径 / Markdown 链接 | 绝对旧布局路径 `/data/workspace/crypt-exchange/.project-execution/stages/...` **0 次**；Markdown 路径链接 `](file.md)` **0 次**；旧布局引用位于 fenced code block 者 **11 处**（全部为 `DM-17` §6.3 `PREFIX_MAP` 脚本示例中的 11 个旧前缀定义，属映射示例；除该脚本示例外为 0） |
| 其它 | 仓库已跟踪文件 147 个；`docs/` 外仅 `AGENTS.md`、`CHANGELOG.md` 引用 `.project-execution/`；无代码改动 |

### 1.1 与新版 skill 的差距清单

| # | 差距项 | 当前现状 | 新版 skill 要求 | 本设计处置 |
|---|---|---|---|---|
| 1 | 阶段目录命名 | `.project-execution/stages/stage2/stage2-1/...`、`stages/stage3/stage3-6/...` 嵌套目录 | 每阶段/子阶段独立 `.project-execution/stages/YYYY-MM-DD_<topic-slug>/`，不再 `stageX/stageX-Y` 嵌套 | 11 个阶段目录重命名（§4） |
| 2 | 每阶段 Manifest | 仅 stage3-7 有 `DELIVERABLE_MANIFEST.md` | 每个阶段目录有独立 `MANIFEST.md` | stage3-7 重命名并更新；其余 10 个历史阶段补建迁移治理 `MANIFEST.md`（§2.1、§4） |
| 3 | 项目级阶段索引 | `.project-execution/project-management/STAGES.md` 不存在 | 新增 `STAGES.md`（Stage ID、主题、日期主题目录、状态、Baseline ID、Manifest 路径） | 新建 `STAGES.md`（§3.5、§5） |
| 4 | 旧布局引用 | 活跃文档/配置 684 次旧布局路径（65 文件；含 Manifest 38、`DM-18` 审查证据 19/1 放行）；历史证据白名单 447 次（10 文件）；13 个活跃迁移文件迁移注记指向已删除 V3 设计；Manifest 12 处指向已删除 V1～V3 副本；当前治理文档自身 201 次/2 文件（写入前快照，动态） | 活跃引用必须指向实际新路径且不存在死引用；历史证据保留并白名单化；基线记录为验收时点快照，不改写旧基线正文 | 单次前缀映射改写活跃引用（672 次）+ Manifest 12 处已删除路径改非路径文字 + 13 处迁移注记改指现行权威设计（`DM-17` §6.5）；历史证据与 `DM-18` 白名单保留（详见 `DM-17` §4.4、§6） |
| 5 | 首屏摘要 / 变更记录 | 80 个文件无首屏摘要（85 个文件中 4 个有首屏摘要 + 1 个 Manifest 阶段概览）；旧文件无统一变更记录；旧规范创建了多版本副本 | 每份产物有首屏摘要；修订原地更新 + 固定 `## 变更记录`；文件名不带版本号；Manifest 用 Manifest Version/Updated At | 新/修订治理文档必须含首屏摘要与 `## 变更记录`；历史迁移文件默认不回填，作为用户确认例外；旧 V1～V4 副本已删除（详见 `DM-17` §5、§7） |
| 6 | 基线索引路径与快照 | 项目级 `BASELINE.md`（当前索引）、Stage 3.6 基线记录（验收时点快照）、Retrospective Manifest（历史治理快照）含旧布局路径 | `BASELINE.md` 是当前索引可原地更新路径并补首屏摘要/`## 变更记录`；旧基线记录保留为历史快照、不改写正文；重要变更可追加新基线记录 | `BASELINE.md` 原地更新路径 + 首屏摘要 + `## 变更记录`；Stage 3.6 基线与 Retrospective Manifest 按历史快照 move-only（旧布局引用 18/53 入白名单），不改写/不追加 §6/§17（详见 `DM-17` §7.4） |
| 7 | 历史 Manifest 记录 | 仅有 `DELIVERABLE_MANIFEST.md`，529 行，含 `DM-01`～`DM-19` 预登记；DM-01/02/08/09/11/12 的 12 处路径指向已删除副本 | 历史记录不得静默丢失，新规范用 `MANIFEST.md`，且不产生死路径 | 重命名为 `MANIFEST.md` 并保留全部 DM 历史；DM-01/02/08/09/11/12 的 12 处已删除副本路径改为非路径文字（`DM-17` §4.4）；记录旧名与来源（§2.1、§4） |
| 8 | 历史阶段登记 | 无 Deliverable ID 体系（除 stage3-7 `DM-*`），历史文档无 Manifest 登记 | 产物有唯一 Deliverable ID、Relative Path 与实际一致、Legacy/Origin 标注 | 为 10 个历史阶段补建 Manifest，使用 `S21-01` 等唯一 ID（§2.1） |
| 9 | 基线/状态事实 | 47 个迁移文件属于正式基线 `BL-STAGE3-6-INTEGRATION-2026-12-24`；其余无正式基线记录 | 基线记录保存验收时点版本/路径/哈希快照，不锁定文档正文；后续修订原地更新并保留变更记录；原基线记录不变 | 原基线 ID/Commit/冻结事实保留；不追加新的 VERIFIED/ACCEPTED/BASELINED 结论（既有 47 个 `BASELINED` 证据保留）；`DM-05`/`DM-06` 原位完成并记录（详见 `DM-17` §7） |
| 10 | 修订与版本副本 | 旧规范下存在盘点/设计 V1～V4 共 8 个副本（已删除）；其他既有带 `_V1` 等后缀文档 | 15:51 规范：标准文件名不带版本号；既往带后缀文档保持原名不批量改名；新建不带版本；同产物原地修订 + `## 变更记录` | 旧 V1～V4 副本经用户授权删除；本次 `DM-16`/`DM-17` 收敛为无版本号单文件、原地修订至文档 Version V7（关闭 DM-18 FAIL）；现存 review V1～V3/decisions/baseline/implementation 等既有 `_V` 后缀文件保持原名 move-only；新建产物无版本号（详见 `DM-17` §4、§7） |

## 2. 迁移清单（当前 85 个文件）

> 列口径：
> - `当前文件路径`：本轮只读核实存在的实际路径（85/85 存在）。
> - `Stage ID`：按文件原归属阶段填写；`项目级` 为项目固定文档。
> - `目标路径`：新规范布局下的唯一建议路径；仅用于评估，不代表已获准迁移；85 个目标路径与 basename 均唯一、当前无碰撞（仅 3 个项目级固定文档路径保持不变，其余 82 个为目标新路径）。
> - `重复版本`：标注现存同主题历史版本序列（如 Stage 3.6 Engine/Review V1/V2）；不表示竞争权威；旧盘点/设计 V1～V4 已删除，不在映射表内。
> - `正式基线`：`是` = 列入 `BL-STAGE3-6-INTEGRATION-2026-12-24`（47 个：stage3-6 41、stage3 3、项目级 3）；`否` = 无正式基线记录。
> - `授权状态`：`KNOWN（范围纳入；L3_NOT_GRANTED）` = 已纳入本次目录重整范围，但迁移执行仍需 `DM-19` 单独 L3 授权；`UNKNOWN` 不使用。
> - `迁移风险`：`HIGH` = 正式基线/现行权威/阶段治理关键文件；`MEDIUM` = 历史阶段文档或治理记录（引用改写可控）；`LOW` = 仅移动、0 字节变化。
> - `H1/内容处置`：说明是否改 H1、仅移动还是改写旧布局路径/追加章节/原地修订；H1 在 V3 迁移已完成，本次除 Manifest 外不再改 H1；历史基线/治理快照保持 move-only，活跃文档引用改写；修订产物按新规原地更新并记 `## 变更记录`。标注“含迁移注记目标改指现行权威设计 §3.2”的 13 个文件另按 `DM-17` §6.5 将迁移注记从已删除 V3 设计改指现行无版本号设计（§3.2）。
> - `是否需用户决定`：涉及正式基线、高风险、重复版本序列、Manifest 重命名、盘点/设计例外项时标 `是`；`否` 仍需 L3 授权。
> - 已删除 V1～V4 副本不在表内；`DM-18` 审查报告已纳入（move-only，旧布局引用 19 处白名单放行）。

| 当前文件路径 | Stage ID | Artifact Type | Version | 建议目标路径 | 重复版本 | 正式基线 | 授权状态 | 迁移风险 | H1/内容处置 | 是否需用户决定 |
|---|---|---|---|---|---|---|---|---|---|---|
| `.project-execution/architecture/ARCHITECTURE_DECISIONS.md` | `项目级` | ARCHITECTURE_DECISIONS（项目级固定） | — | `.project-execution/architecture/ARCHITECTURE_DECISIONS.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（8 处旧布局路径） | 是 |
| `.project-execution/project-management/BASELINE.md` | `项目级` | BASELINE（项目级固定） | — | `.project-execution/project-management/BASELINE.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；当前索引原地更新 11 处旧布局路径 + 首屏摘要 + `## 变更记录`（保留原 Baseline ID/Commit/Freeze） | 是 |
| `.project-execution/project-management/IMPLEMENTATION_STATUS.md` | `项目级` | IMPLEMENTATION_STATUS（项目级固定） | — | `.project-execution/project-management/IMPLEMENTATION_STATUS.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（5 处旧布局路径） | 是 |
| `.project-execution/stages/stage2/stage2-1/design/STAGE2-1_DESIGN_ORDER_EVENT_PERSISTENCE_V1.md` | `stage2-1` | DESIGN | V1 | `.project-execution/stages/2026-12-16_stage2-1-order-event-persistence/design/STAGE2-1_DESIGN_ORDER_EVENT_PERSISTENCE_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | LOW | H1 不改；move-only（0 字节变化） | 否 |
| `.project-execution/stages/stage2/stage2-2/design/STAGE2-2_DESIGN_ORDER_EVENT_MODEL_V1.md` | `stage2-2` | DESIGN | V1 | `.project-execution/stages/2026-12-16_stage2-2-order-event-model/design/STAGE2-2_DESIGN_ORDER_EVENT_MODEL_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（2 处旧布局路径） | 否 |
| `.project-execution/stages/stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_1_DOMAIN_APPLY_V1.md` | `stage2-3` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_1_DOMAIN_APPLY_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（4 处旧布局路径；含迁移注记目标改指现行权威设计 §3.2） | 否 |
| `.project-execution/stages/stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_2_ORDER_EXECUTION_V1.md` | `stage2-3` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_2_ORDER_EXECUTION_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（5 处旧布局路径；含迁移注记目标改指现行权威设计 §3.2） | 否 |
| `.project-execution/stages/stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_3_WAL_V1.md` | `stage2-3` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_3_WAL_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（5 处旧布局路径；含迁移注记目标改指现行权威设计 §3.2） | 否 |
| `.project-execution/stages/stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_4_ENGINE_PERSISTENCE_V1.md` | `stage2-3` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_4_ENGINE_PERSISTENCE_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（2 处旧布局路径；含迁移注记目标改指现行权威设计 §3.2） | 否 |
| `.project-execution/stages/stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_5_SNAPSHOT_RECOVERY_V1.md` | `stage2-3` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_5_SNAPSHOT_RECOVERY_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（3 处旧布局路径；含迁移注记目标改指现行权威设计 §3.2） | 否 |
| `.project-execution/stages/stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_6_A_TEST_INFRASTRUCTURE_V1.md` | `stage2-3` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_6_A_TEST_INFRASTRUCTURE_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（3 处旧布局路径；含迁移注记目标改指现行权威设计 §3.2） | 否 |
| `.project-execution/stages/stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_6_B_WAL_CRASH_RECOVERY_V1.md` | `stage2-3` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_6_B_WAL_CRASH_RECOVERY_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（2 处旧布局路径；含迁移注记目标改指现行权威设计 §3.2） | 否 |
| `.project-execution/stages/stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_6_C_SNAPSHOT_CRASH_RECOVERY_V1.md` | `stage2-3` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_6_C_SNAPSHOT_CRASH_RECOVERY_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（5 处旧布局路径；含迁移注记目标改指现行权威设计 §3.2） | 否 |
| `.project-execution/stages/stage2/stage2-3/review-reports/STAGE2-3_IMPLEMENTATION_REVIEW_PHASE2_3_3_WAL_AUDIT_V1.md` | `stage2-3` | IMPLEMENTATION_REVIEW | V1 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/review-reports/STAGE2-3_IMPLEMENTATION_REVIEW_PHASE2_3_3_WAL_AUDIT_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（1 处旧布局路径；含迁移注记目标改指现行权威设计 §3.2） | 否 |
| `.project-execution/stages/stage2/stage2-3/review-reports/STAGE2-3_IMPLEMENTATION_REVIEW_PHASE2_3_4_ENGINE_PERSISTENCE_AUDIT_V1.md` | `stage2-3` | IMPLEMENTATION_REVIEW | V1 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/review-reports/STAGE2-3_IMPLEMENTATION_REVIEW_PHASE2_3_4_ENGINE_PERSISTENCE_AUDIT_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（4 处旧布局路径；含迁移注记目标改指现行权威设计 §3.2） | 否 |
| `.project-execution/stages/stage2/stage2-3/review-reports/STAGE2-3_IMPLEMENTATION_REVIEW_PHASE2_3_5_SNAPSHOT_RECOVERY_AUDIT_V1.md` | `stage2-3` | IMPLEMENTATION_REVIEW | V1 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/review-reports/STAGE2-3_IMPLEMENTATION_REVIEW_PHASE2_3_5_SNAPSHOT_RECOVERY_AUDIT_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（6 处旧布局路径；含迁移注记目标改指现行权威设计 §3.2） | 否 |
| `.project-execution/stages/stage2/stage2-3/test-plans/STAGE2-3_TEST_PLAN_PHASE2_3_6_C_SNAPSHOT_RECOVERY_V1.md` | `stage2-3` | TEST_PLAN | V1 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/test-plans/STAGE2-3_TEST_PLAN_PHASE2_3_6_C_SNAPSHOT_RECOVERY_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（3 处旧布局路径；含迁移注记目标改指现行权威设计 §3.2） | 否 |
| `.project-execution/stages/stage2/stage2-3/test-plans/STAGE2-3_TEST_PLAN_PHASE2_3_6_PERSISTENCE_FAULT_V1.md` | `stage2-3` | TEST_PLAN | V1 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/test-plans/STAGE2-3_TEST_PLAN_PHASE2_3_6_PERSISTENCE_FAULT_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（2 处旧布局路径） | 否 |
| `.project-execution/stages/stage3/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md` | `stage3` | DESIGN | V1 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（2 处旧布局路径） | 否 |
| `.project-execution/stages/stage3/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` | `stage3` | DESIGN | V1 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（3 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` | `stage3` | DESIGN | V1 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（4 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/retrospective/STAGE3_RETROSPECTIVE_MIGRATION_DESIGN_ARCHIVED_V1.md` | `stage3` | RETROSPECTIVE | V1 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/retrospective/STAGE3_RETROSPECTIVE_MIGRATION_DESIGN_ARCHIVED_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（8 处旧布局路径） | 否 |
| `.project-execution/stages/stage3/review-reports/STAGE3_DESIGN_REVIEW_ARCHITECTURE_CONSISTENCY_V1.md` | `stage3` | DESIGN_REVIEW | V1 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/review-reports/STAGE3_DESIGN_REVIEW_ARCHITECTURE_CONSISTENCY_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（7 处旧布局路径） | 否 |
| `.project-execution/stages/stage3/stage3-1/design/STAGE3-1_DESIGN_IMPLEMENTATION_SPEC_V1.md` | `stage3-1` | DESIGN | V1 | `.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/design/STAGE3-1_DESIGN_IMPLEMENTATION_SPEC_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（13 处旧布局路径） | 否 |
| `.project-execution/stages/stage3/stage3-1/implementation-reports/STAGE3-1_IMPLEMENTATION_REPORT_VERSIONED_PROTOCOL_ARCHIVED_V1.md` | `stage3-1` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/implementation-reports/STAGE3-1_IMPLEMENTATION_REPORT_VERSIONED_PROTOCOL_ARCHIVED_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（6 处旧布局路径） | 否 |
| `.project-execution/stages/stage3/stage3-1/retrospective/STAGE3-1_RETROSPECTIVE_SPEC_CLOSURE_ARCHIVED_V1.md` | `stage3-1` | RETROSPECTIVE | V1 | `.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/retrospective/STAGE3-1_RETROSPECTIVE_SPEC_CLOSURE_ARCHIVED_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（4 处旧布局路径） | 否 |
| `.project-execution/stages/stage3/stage3-2/design/STAGE3-2_DESIGN_IMPLEMENTATION_SPEC_V1.md` | `stage3-2` | DESIGN | V1 | `.project-execution/stages/2026-12-19_stage3-2-account-asset-balance/design/STAGE3-2_DESIGN_IMPLEMENTATION_SPEC_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（12 处旧布局路径） | 否 |
| `.project-execution/stages/stage3/stage3-3/design/STAGE3-3_DESIGN_IMPLEMENTATION_SPEC_V1.md` | `stage3-3` | DESIGN | V1 | `.project-execution/stages/2026-12-19_stage3-3-journal-ledger/design/STAGE3-3_DESIGN_IMPLEMENTATION_SPEC_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（11 处旧布局路径） | 否 |
| `.project-execution/stages/stage3/stage3-4/design/STAGE3-4_DESIGN_IMPLEMENTATION_SPEC_V1.md` | `stage3-4` | DESIGN | V1 | `.project-execution/stages/2026-12-19_stage3-4-reservation/design/STAGE3-4_DESIGN_IMPLEMENTATION_SPEC_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（11 处旧布局路径） | 否 |
| `.project-execution/stages/stage3/stage3-5/design/STAGE3-5_DESIGN_IMPLEMENTATION_SPEC_V1.md` | `stage3-5` | DESIGN | V1 | `.project-execution/stages/2026-12-19_stage3-5-funded-order-settlement/design/STAGE3-5_DESIGN_IMPLEMENTATION_SPEC_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；引用改写（11 处旧布局路径） | 否 |
| `.project-execution/stages/stage3/stage3-6/baseline/STAGE3-6_BASELINE_INTEGRATION_V1.md` | `stage3-6` | BASELINE | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/baseline/STAGE3-6_BASELINE_INTEGRATION_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；move-only（历史基线快照原样保留；旧布局引用 18 处入白名单；不改写/不追加章节） | 是 |
| `.project-execution/stages/stage3/stage3-6/decisions/STAGE3-6_DECISION_RECORD_DEC_APPROVAL_P1_AUTHORIZATION_V1.md` | `stage3-6` | DECISION_RECORD | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_DEC_APPROVAL_P1_AUTHORIZATION_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（1 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/decisions/STAGE3-6_DECISION_RECORD_FINAL_ACCEPTANCE_BASELINE_COMMIT_PUSH_V1.md` | `stage3-6` | DECISION_RECORD | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_FINAL_ACCEPTANCE_BASELINE_COMMIT_PUSH_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（1 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/decisions/STAGE3-6_DECISION_RECORD_FLEXIBLE_MODE_P5_P6_AUTHORIZATION_V1.md` | `stage3-6` | DECISION_RECORD | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_FLEXIBLE_MODE_P5_P6_AUTHORIZATION_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（2 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/decisions/STAGE3-6_DECISION_RECORD_P1_ACCEPTANCE_P2_AUTHORIZATION_V1.md` | `stage3-6` | DECISION_RECORD | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P1_ACCEPTANCE_P2_AUTHORIZATION_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；move-only（0 字节变化） | 是 |
| `.project-execution/stages/stage3/stage3-6/decisions/STAGE3-6_DECISION_RECORD_P2_P4_ACCEPTANCE_V1.md` | `stage3-6` | DECISION_RECORD | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P2_P4_ACCEPTANCE_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；move-only（0 字节变化） | 是 |
| `.project-execution/stages/stage3/stage3-6/decisions/STAGE3-6_DECISION_RECORD_P2_P4_MERGE_AUTHORIZATION_V1.md` | `stage3-6` | DECISION_RECORD | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P2_P4_MERGE_AUTHORIZATION_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；move-only（0 字节变化） | 是 |
| `.project-execution/stages/stage3/stage3-6/decisions/STAGE3-6_DECISION_RECORD_P3_ACCEPTANCE_V1.md` | `stage3-6` | DECISION_RECORD | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P3_ACCEPTANCE_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；move-only（0 字节变化） | 是 |
| `.project-execution/stages/stage3/stage3-6/decisions/STAGE3-6_DECISION_RECORD_P3_AUTHORIZATION_V1.md` | `stage3-6` | DECISION_RECORD | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P3_AUTHORIZATION_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；move-only（0 字节变化） | 是 |
| `.project-execution/stages/stage3/stage3-6/decisions/STAGE3-6_DECISION_RECORD_P5_P6_TASK_AUTHORIZATION_V1.md` | `stage3-6` | DECISION_RECORD | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P5_P6_TASK_AUTHORIZATION_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（3 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/decisions/STAGE3-6_DECISION_RECORD_REMEDIATION_CONTINUE_V1.md` | `stage3-6` | DECISION_RECORD | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_REMEDIATION_CONTINUE_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；move-only（0 字节变化） | 是 |
| `.project-execution/stages/stage3/stage3-6/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V1.md` | `stage3-6` | DESIGN | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V1.md` | 是 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（12 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md` | `stage3-6` | DESIGN | V2 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md` | 是 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（15 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` | `stage3-6` | DESIGN | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（17 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/design/STAGE3-6_DESIGN_REMEDIATION_V1.md` | `stage3-6` | DESIGN | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（32 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md` | `stage3-6` | DESIGN | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（36 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md` | `stage3-6` | DISCOVERY | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改（已为归档名）；引用改写（37 处）；保留 docs/ 白名单与 LEGACY 注记 | 是 |
| `.project-execution/stages/stage3/stage3-6/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_ENGINE_CORE_V1.md` | `stage3-6` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_ENGINE_CORE_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（11 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_FINAL_FZ_V1.md` | `stage3-6` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_FINAL_FZ_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（12 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_HTTP_SERVER_V1.md` | `stage3-6` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_HTTP_SERVER_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（7 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_LEGACY_RETIREMENT_V1.md` | `stage3-6` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_LEGACY_RETIREMENT_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（9 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_MANAGEMENT_PLANNER_V1.md` | `stage3-6` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_MANAGEMENT_PLANNER_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（13 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_REMEDIATION_V1.md` | `stage3-6` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_REMEDIATION_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（6 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_SNAPSHOT_LIFECYCLE_V1.md` | `stage3-6` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_SNAPSHOT_LIFECYCLE_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（8 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` | `stage3-6` | RETROSPECTIVE | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；move-only（历史治理快照原样保留；旧布局引用 53 处入白名单；不改写/不追加章节） | 是 |
| `.project-execution/stages/stage3/stage3-6/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V1.md` | `stage3-6` | DESIGN_REVIEW | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V1.md` | 是 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（30 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V2.md` | `stage3-6` | DESIGN_REVIEW | V2 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V2.md` | 是 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（37 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/review-reports/STAGE3-6_DESIGN_REVIEW_REMEDIATION_V1.md` | `stage3-6` | DESIGN_REVIEW | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_REMEDIATION_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（20 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md` | `stage3-6` | DESIGN_REVIEW | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（39 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_ENGINE_HTTP_V1.md` | `stage3-6` | IMPLEMENTATION_REVIEW | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_ENGINE_HTTP_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（18 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_FINAL_FZ_V1.md` | `stage3-6` | IMPLEMENTATION_REVIEW | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_FINAL_FZ_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（11 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_LEGACY_RETIREMENT_V1.md` | `stage3-6` | IMPLEMENTATION_REVIEW | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_LEGACY_RETIREMENT_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（14 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_MANAGEMENT_PLANNER_V1.md` | `stage3-6` | IMPLEMENTATION_REVIEW | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_MANAGEMENT_PLANNER_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（21 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_REMEDIATION_V1.md` | `stage3-6` | IMPLEMENTATION_REVIEW | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_REMEDIATION_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（17 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_SNAPSHOT_LIFECYCLE_V1.md` | `stage3-6` | IMPLEMENTATION_REVIEW | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_SNAPSHOT_LIFECYCLE_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（12 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/test-reports/STAGE3-6_TEST_REPORT_ENGINE_CORE_V1.md` | `stage3-6` | TEST_REPORT | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_ENGINE_CORE_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（2 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/test-reports/STAGE3-6_TEST_REPORT_FINAL_FZ_V1.md` | `stage3-6` | TEST_REPORT | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_FINAL_FZ_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（7 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/test-reports/STAGE3-6_TEST_REPORT_HTTP_SERVER_V1.md` | `stage3-6` | TEST_REPORT | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_HTTP_SERVER_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；move-only（0 字节变化） | 是 |
| `.project-execution/stages/stage3/stage3-6/test-reports/STAGE3-6_TEST_REPORT_LEGACY_RETIREMENT_V1.md` | `stage3-6` | TEST_REPORT | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_LEGACY_RETIREMENT_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（7 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-6/test-reports/STAGE3-6_TEST_REPORT_MANAGEMENT_PLANNER_V1.md` | `stage3-6` | TEST_REPORT | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_MANAGEMENT_PLANNER_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（5 处旧布局路径；含迁移注记目标改指现行权威设计 §3.2） | 是 |
| `.project-execution/stages/stage3/stage3-6/test-reports/STAGE3-6_TEST_REPORT_SNAPSHOT_LIFECYCLE_V1.md` | `stage3-6` | TEST_REPORT | V1 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_SNAPSHOT_LIFECYCLE_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（4 处旧布局路径） | 是 |
| `.project-execution/stages/stage3/stage3-7/DELIVERABLE_MANIFEST.md` | `stage3-7` | MANIFEST（治理文件） | — | `.project-execution/stages/2026-12-24_document-migration/MANIFEST.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | 重命名为 MANIFEST.md；重写 Relative Path/状态/Manifest Version/Updated At/`## 变更记录`；38 处旧布局路径处理（26 处前缀改新布局；DM-01/02/08/09/11/12 已删除路径 12 处改非路径文字）；保留 DM 历史条目/备注 | 是 |
| `.project-execution/stages/stage3/stage3-7/baseline/STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md` | `stage3-7` | BASELINE | V1 | `.project-execution/stages/2026-12-24_document-migration/baseline/STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | 文件名 `_V1.md` 为既有名保留；原地修订：文档内 Version 递增为 V2，新增首屏摘要 + `## 变更记录`；保留首次迁移矩阵/白名单（旧布局 312 处历史证据）；追加二次迁移章节 | 是 |
| `.project-execution/stages/stage3/stage3-7/decisions/STAGE3-7_DECISION_RECORD_DESIGN_REVIEW_RULING_V1.md` | `stage3-7` | DECISION_RECORD | V1 | `.project-execution/stages/2026-12-24_document-migration/decisions/STAGE3-7_DECISION_RECORD_DESIGN_REVIEW_RULING_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；move-only（既有历史产物按原名保留；旧布局引用 8 处入白名单） | 否 |
| `.project-execution/stages/stage3/stage3-7/decisions/STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_EXECUTION_V1.md` | `stage3-7` | DECISION_RECORD | V1 | `.project-execution/stages/2026-12-24_document-migration/decisions/STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_EXECUTION_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；move-only（既有历史产物按原名保留；旧布局引用 6 处入白名单） | 否 |
| `.project-execution/stages/stage3/stage3-7/decisions/STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_SCOPE_V1.md` | `stage3-7` | DECISION_RECORD | V1 | `.project-execution/stages/2026-12-24_document-migration/decisions/STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_SCOPE_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；move-only（既有历史产物按原名保留；旧布局引用 5 处入白名单） | 否 |
| `.project-execution/stages/stage3/stage3-7/decisions/STAGE3-7_DECISION_RECORD_SKILL_UPDATE_REDESIGN_V1.md` | `stage3-7` | DECISION_RECORD | V1 | `.project-execution/stages/2026-12-24_document-migration/decisions/STAGE3-7_DECISION_RECORD_SKILL_UPDATE_REDESIGN_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；move-only（既有历史产物按原名保留；旧布局引用 5 处入白名单） | 否 |
| `.project-execution/stages/stage3/stage3-7/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` | `stage3-7` | DESIGN | V7 | `.project-execution/stages/2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | 无版本号单文件权威；本轮原地修订文档 Version V6 → V7（关闭 DM-18 B-01/B-02/N-01～N-03）；L3 移动；含首屏摘要 + `## 变更记录` | 是 |
| `.project-execution/stages/stage3/stage3-7/discovery/STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md` | `stage3-7` | DISCOVERY | V7 | `.project-execution/stages/2026-12-24_document-migration/discovery/STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | 无版本号单文件权威；本轮原地修订文档 Version V6 → V7（关闭 DM-18 B-01/B-02/N-01～N-03）；L3 移动；含首屏摘要 + `## 变更记录` | 是 |
| `.project-execution/stages/stage3/stage3-7/implementation-reports/STAGE3-7_IMPLEMENTATION_REPORT_DOCUMENT_MIGRATION_V1.md` | `stage3-7` | IMPLEMENTATION_REPORT | V1 | `.project-execution/stages/2026-12-24_document-migration/implementation-reports/STAGE3-7_IMPLEMENTATION_REPORT_DOCUMENT_MIGRATION_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | 文件名 `_V1.md` 为既有名保留；替换 3 行占位为最终实施报告，文档内 Version 递增为 V2 + `## 变更记录`（含首屏摘要、新布局路径与验证证据） | 是 |
| `.project-execution/stages/stage3/stage3-7/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md` | `stage3-7` | DESIGN_REVIEW | V1 | `.project-execution/stages/2026-12-24_document-migration/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；move-only（独立审查报告 DM-18 原样保留；旧布局引用 19 处入白名单；L3 移动） | 否 |
| `.project-execution/stages/stage3/stage3-7/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V1.md` | `stage3-7` | DESIGN_REVIEW | V1 | `.project-execution/stages/2026-12-24_document-migration/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V1.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；move-only（既有历史产物按原名保留；旧布局引用 9 处入白名单） | 否 |
| `.project-execution/stages/stage3/stage3-7/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V2.md` | `stage3-7` | DESIGN_REVIEW | V2 | `.project-execution/stages/2026-12-24_document-migration/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V2.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；move-only（既有历史产物按原名保留；旧布局引用 16 处入白名单） | 否 |
| `.project-execution/stages/stage3/stage3-7/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V3.md` | `stage3-7` | DESIGN_REVIEW | V3 | `.project-execution/stages/2026-12-24_document-migration/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V3.md` | 否 | 否 | KNOWN（范围纳入；L3_NOT_GRANTED） | MEDIUM | H1 不改；move-only（既有历史产物按原名保留；旧布局引用 15 处入白名单） | 否 |
| `.project-execution/stages/stage3/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` | `stage3` | TEST_PLAN | V1 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md` | 否 | 是 | KNOWN（范围纳入；L3_NOT_GRANTED） | HIGH | H1 不改；引用改写（1 处旧布局路径） | 是 |

### 2.1 新建治理文件与未来产物的路径

| 文件/产物 | Stage ID | 类型 | 目标路径 | 登记/创建方式 |
|---|---|---|---|---|
| 项目级阶段索引 | 项目级 | 固定文档 | `.project-execution/project-management/STAGES.md` | L3 新建；在 stage3-7 `MANIFEST.md` 的治理基础设施登记中预登记（`GOV-01`），创建后更新状态 |
| stage2-1 历史补建 Manifest | stage2-1 | 治理清单 | `.project-execution/stages/2026-12-16_stage2-1-order-event-persistence/MANIFEST.md` | L3 新建（`GOV-02`）；按 Manifest 模板含阶段概览 / Manifest Version / Created At / Updated At；登记 1 个产物 |
| stage2-2 历史补建 Manifest | stage2-2 | 治理清单 | `.project-execution/stages/2026-12-16_stage2-2-order-event-model/MANIFEST.md` | L3 新建（`GOV-03`）；登记 1 个产物 |
| stage2-3 历史补建 Manifest | stage2-3 | 治理清单 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/MANIFEST.md` | L3 新建（`GOV-04`）；登记 13 个产物 |
| stage3 历史补建 Manifest | stage3 | 治理清单 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/MANIFEST.md` | L3 新建（`GOV-05`）；登记 6 个产物 |
| stage3-1 历史补建 Manifest | stage3-1 | 治理清单 | `.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/MANIFEST.md` | L3 新建（`GOV-06`）；登记 3 个产物 |
| stage3-2 历史补建 Manifest | stage3-2 | 治理清单 | `.project-execution/stages/2026-12-19_stage3-2-account-asset-balance/MANIFEST.md` | L3 新建（`GOV-07`）；登记 1 个产物 |
| stage3-3 历史补建 Manifest | stage3-3 | 治理清单 | `.project-execution/stages/2026-12-19_stage3-3-journal-ledger/MANIFEST.md` | L3 新建（`GOV-08`）；登记 1 个产物 |
| stage3-4 历史补建 Manifest | stage3-4 | 治理清单 | `.project-execution/stages/2026-12-19_stage3-4-reservation/MANIFEST.md` | L3 新建（`GOV-09`）；登记 1 个产物 |
| stage3-5 历史补建 Manifest | stage3-5 | 治理清单 | `.project-execution/stages/2026-12-19_stage3-5-funded-order-settlement/MANIFEST.md` | L3 新建（`GOV-10`）；登记 1 个产物 |
| stage3-6 历史补建 Manifest | stage3-6 | 治理清单 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/MANIFEST.md` | L3 新建（`GOV-11`）；登记 41 个产物 |
| stage3-7 阶段 Manifest | stage3-7 | 治理清单 | `.project-execution/stages/2026-12-24_document-migration/MANIFEST.md` | 原 `DELIVERABLE_MANIFEST.md` 重命名并更新（无版本号）；保留 Manifest 中 DM-01～DM-19 历史条目与备注；DM-01/02/08/09/11/12 的 12 处已删除副本路径改为非路径文字（B-02）；新增治理基础设施登记表；维护 Manifest Version/Updated At（修订同步 Version/Updated At/哈希） |
| `DM-16` 盘点（本文件，文档 Version V7） | stage3-7 | DISCOVERY | `.project-execution/stages/2026-12-24_document-migration/discovery/STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md` | 无版本号单文件权威；本轮原地修订 V6 → V7 关闭 DM-18 B-01/B-02/N-01～N-03，含首屏摘要 + `## 变更记录`；L3 移动到新目录（Manifest 的 `Relative Path`/Version/Updated At 由 Maintainer 同步） |
| `DM-17` 设计（文档 Version V7） | stage3-7 | DESIGN | `.project-execution/stages/2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` | 无版本号单文件权威；本轮原地修订 V6 → V7 关闭 DM-18 B-01/B-02/N-01～N-03，含首屏摘要 + `## 变更记录`；L3 移动 |
| `DM-18` 独立审查（已创建，文档 Version V1） | stage3-7 | DESIGN_REVIEW | `.project-execution/stages/2026-12-24_document-migration/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md` | 无版本号文件名；独立 Reviewer 已创建于旧路径 `.project-execution/stages/stage3/stage3-7/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md`（196 行，结论 FAIL，2 BLOCKING / 3 NON-BLOCKING；含首屏摘要 + `## 变更记录`）；旧布局引用 19 处入白名单，move-only，L3 移动；本轮不修改该报告 |
| `DM-19` L3 重整授权 | stage3-7 | DECISION_RECORD | `.project-execution/stages/2026-12-24_document-migration/decisions/STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_REORG_EXECUTION.md` | 无版本号文件名；用户单独授权后创建在已预登记旧路径 `.../stage3-7/decisions/STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_REORG_EXECUTION.md`，按最新模板含首屏摘要 + `## 变更记录`；L3 移动 |
| `DM-05` 实施报告 V1（最终化） | stage3-7 | IMPLEMENTATION_REPORT | `.project-execution/stages/2026-12-24_document-migration/implementation-reports/STAGE3-7_IMPLEMENTATION_REPORT_DOCUMENT_MIGRATION_V1.md` | 既有 `_V1.md` 文件名保持原名；原地替换 3 行占位为最终报告，文档内 Version 递增为 V2 + 首屏摘要 + `## 变更记录`；L3 移动并记录验证证据（Manifest 同步 Version/Updated At/哈希） |
| `DM-06` 基线变更记录 V1（修订） | stage3-7 | BASELINE | `.project-execution/stages/2026-12-24_document-migration/baseline/STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md` | 既有 `_V1.md` 文件名保持原名；原地修订：文档内 Version 递增为 V2，补首屏摘要 + `## 变更记录`；保留首次迁移矩阵（312 处历史证据），追加二次迁移章节 |
| （可选）历史 Manifest 快照 | stage3-7 | RETROSPECTIVE | `.project-execution/stages/2026-12-24_document-migration/retrospective/STAGE3-7_RETROSPECTIVE_LEGACY_DELIVERABLE_MANIFEST.md` | 默认不创建；如用户要求逐字冻结原 `DELIVERABLE_MANIFEST.md`，需先登记为 `DM-20` 后再创建（无版本号文件名；见 `DM-17` §4.4） |

### 2.2 目标目录与阶段日期（证据来源）

| Stage ID | 目标目录（`.project-execution/stages/` 下） | 目录日期 | 日期证据 | 精确创建日期 |
|---|---|---|---|---|
| stage2-1 | `2026-12-16_stage2-1-order-event-persistence` | 2026-12-16 | 原 `docs/STAGE2_DESIGN_REPORT.md`（现 `.project-execution/stages/stage2/stage2-1/design/STAGE2-1_DESIGN_ORDER_EVENT_PERSISTENCE_V1.md`）文档头 `日期：2026-12-16`；Git 首次加入 `508ab4e` 2026-12-17 | `UNKNOWN`（证据日期 12-16） |
| stage2-2 | `2026-12-16_stage2-2-order-event-model` | 2026-12-16 | 原 `docs/STAGE2_2_ORDER_EVENT_MODEL.md`（现 `.project-execution/stages/stage2/stage2-2/design/STAGE2-2_DESIGN_ORDER_EVENT_MODEL_V1.md`）文档头 `日期：2026-12-16（评审修订版）`；Git `508ab4e` 12-17 | `UNKNOWN`（证据日期 12-16） |
| stage2-3 | `2026-12-16_stage2-3-persistence-fault-recovery` | 2026-12-16 | 3 个文档头 `日期：2026-12-16`（`PHASE2_3_1/2/3`），10 个文档头 `2026-12-17`；Git `508ab4e` 12-17 | `UNKNOWN`（建议最早文档日期 12-16） |
| stage3 | `2026-12-17_stage3-account-ledger-architecture` | 2026-12-17 | Git 首次加入 `714ccc5`/`21a5c1c`/`437ab36`/`cfd6481` 均 2026-12-17；归档文档标注归档日期 2026-12-18 | `UNKNOWN`（建议 12-17） |
| stage3-1 | `2026-12-18_stage3-1-protocol-schema-wal` | 2026-12-18 | Git 首次加入 `8f79e36` 2026-12-18；归档文档 `归档日期：2026-12-18` | `UNKNOWN`（证据日期 12-18） |
| stage3-2 | `2026-12-19_stage3-2-account-asset-balance` | 2026-12-19 | Git `d4187e4` 2026-12-19；文档状态引用 2026-12-19 验收 | `UNKNOWN`（证据日期 12-19） |
| stage3-3 | `2026-12-19_stage3-3-journal-ledger` | 2026-12-19 | Git `8ab1476` 2026-12-19；文档状态 2026-12-19 已验收 | `UNKNOWN`（证据日期 12-19） |
| stage3-4 | `2026-12-19_stage3-4-reservation` | 2026-12-19 | Git `4919beb` 2026-12-19；文档状态 2026-12-19 已验收 | `UNKNOWN`（证据日期 12-19） |
| stage3-5 | `2026-12-19_stage3-5-funded-order-settlement` | 2026-12-19 | Git `dde668f` 2026-12-19；文档状态 2026-12-19 已验收 | `UNKNOWN`（证据日期 12-19） |
| stage3-6 | `2026-12-22_stage3-6-recovery-integration` | 2026-12-22 | `STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` 建立日期 2026-12-22；`STAGE3-6_DECISION_RECORD_REMEDIATION_CONTINUE_V1.md` 2026-12-22；规格状态“截至 2026-12-22”；Git 汇总提交 `62de503` 2026-12-24 | `UNKNOWN`（建议 12-22；备选基线/提交日 12-24） |
| stage3-7 | `2026-12-24_document-migration` | 2026-12-24 | `DM-15`、`DM-04`、`DM-06` 等全部 stage3-7 文件日期 2026-12-24；本次迁移任务日期 | 2026-12-24（任务文件日期） |

> 所有目录名均满足 `^2026-[0-9]{2}-[0-9]{2}_[a-z0-9]+(?:-[a-z0-9]+)*$`（kebab-case、无中文/空格）；11 个目录名互不重复。

## 3. 盘点说明与风险

### 3.1 范围与证据

- 范围：`.project-execution/` 全部 85 个实际文件（72 个迁移文件 + 13 个 stage3-7 文件）；只读命令与 Python 统计均在本轮实际执行，未移动/改写任何文件。
- 72 个迁移文件的原始 `docs/` 路径来自 `DM-06` 首次迁移矩阵（72 行）；其当前路径与 `docs/` 原路径一一对应。
- 13 个 stage3-7 文件清单：`DELIVERABLE_MANIFEST.md`、本盘点（无版本号，文档 V7）、本设计（无版本号，文档 V7）、无版本号独立审查 `DM-18`（`STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md`，196 行，FAIL）、review V1/V2/V3（既有名保留）、decisions 4 个（SCOPE/RULING/EXECUTION/SKILL_UPDATE，其中 SKILL_UPDATE 为 `DM-15`）、baseline `STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md`（`DM-06`）、implementation `STAGE3-7_IMPLEMENTATION_REPORT_DOCUMENT_MIGRATION_V1.md`（`DM-05` 占位 3 行）。
- 当前旧布局引用统计口径：正则 `\.project-execution/stages/(?:stage2|stage3)(?:/|[^A-Za-z0-9_-])`，对当前 85 个文件 + 2 个根配置实际只读统计为 **1351 次/78 文件**（含两当前治理文档自身 201/2 写入前快照；不含两者的稳定基线 **1150 次/76 文件** = 活跃改写 684/65 + 历史白名单 447/10 + `DM-18` 审查证据 19/1）；广义 token 差异见 §1 说明；分类计数见 §1。
- 本轮为关闭 `DM-18` FAIL 的原地修订：当前无版本号单文件 `STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md` 内 `Version` 由 V6 递增为 V7，并在文末追加 `## 变更记录`；旧 V1～V4 共 8 个副本已由用户授权删除，不再作为现存迁移对象或白名单计数；现存带 `_V1` 等后缀历史文件保持原名。

### 3.2 重复版本与竞争权威说明

- `IMPLEMENTATION_STATUS.md` 不再是同名冲突：现行 `.project-execution/project-management/IMPLEMENTATION_STATUS.md`（39 行）与 legacy 归档 `.project-execution/stages/stage3/stage3-6/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`（222 行）名称与角色已区分；新目录下仍分别位于 `project-management/` 与 `2026-12-22_stage3-6-recovery-integration/discovery/`。
- Stage 3.6 的 `DESIGN_ENGINE_RECOVERY_INTEGRATION_V1/V2` 与对应 DESIGN_REVIEW V1/V2 为既有历史版本序列，保持原名 move-only 保留；stage3-7 现存 review V1/V2/V3 与 decisions 等带 `_V1` 后缀历史文件同样保持原名、不批量改名、move-only 保留。旧盘点/设计 V1～V4 共 8 个副本已由用户授权删除（/tmp 有备份），不再作为当前资产。按 15:51 规范，新建产物文件名不带版本号；同一产物修订一律原地更新 + 递增文档内 `Version` + `## 变更记录`，不新建副本；`ARCHIVED`/`Supersedes`/`Superseded By` 仅用于确实废弃的独立产物，非每次修订必需。
- `DELIVERABLE_MANIFEST.md` 与未来 `MANIFEST.md` 是同一阶段清单的承接关系：默认重命名并保留 Manifest 中 DM-01～DM-19 历史条目与备注（已删除副本的历史说明由 Maintainer 维护），不创建第二个竞争清单；Manifest 修订以 `Manifest Version`/`Updated At`/哈希同步记录。如另存历史快照须登记（无版本号文件名；`ARCHIVED` 为可选状态；见 `DM-17` §4.4）。 13 个活跃迁移文件迁移注记中的旧设计路径（V3 已删除）在 L3 时按 `DM-17` §6.5 改指现行权威无版本号设计（见 §3.2）；Manifest 中 DM-01/02/08/09/11/12 的 12 处已删除副本路径改为非路径文字（见 `DM-17` §4.4），不再产生死引用。

### 3.3 正式基线文件

- 正式基线：`BL-STAGE3-6-INTEGRATION-2026-12-24`（`BASELINE.md`、Stage 3.6 基线记录；Base Commit `dde668f5dc97990a0eec374cf320f4d44f5cf556`，Baseline Commit `62de503`）。
- 47 个迁移文件中标“是”（stage3-6 41、stage3 3、项目级 3）；其余 25 个无正式基线记录；stage3-7 13 个文件均不在正式基线内（`DM-06` 是迁移基线变更记录本身；`DM-18` 为独立审查报告）。
- 按 15:51 规范：基线记录保存验收时点的版本/路径/哈希快照，不锁定文档正文；旧基线记录保持不变、不重写为当前布局。本次仅做目录/路径规范化与迁移记录补充；`BASELINE.md`（项目级当前索引）原地更新路径 + 首屏摘要 + `## 变更记录`；Stage 3.6 基线记录与 Retrospective Manifest 作为历史快照 move-only 保留（旧布局引用 18/53 入白名单）；`DM-06` 既有文件名 `STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md`（原 `_V1` 后缀保持原名）原地修订为文档内 Version V2 并记变更记录；原 Baseline ID、Freeze Time、Commit、72 文件首次迁移哈希/差异分类与历史证据不变；不创建竞争性副本，不伪造 `VERIFIED`/`ACCEPTED`/`BASELINED` 新状态。 `DM-18` 审查报告作为独立审查证据 move-only 保留（旧布局引用 19 处、`docs/` 字面 11 处，不自动改写）。

### 3.4 预计需要用户决定的事项

1. **历史文档首屏摘要 / 变更记录**：默认不给 72 个迁移文件及现存既有历史文件回填首屏摘要/`## 变更记录`（保护冻结内容/哈希/行号）；是否接受？（详见 `DM-17` §5）
2. **目录日期取值**：stage2-3 建议 2026-12-16（最早文档日期；备选 2026-12-17 文档定稿）、stage3-6 建议 2026-12-22（文档/首次活动日期；备选 12-24 提交/基线日）；是否确认？
3. **历史阶段补建 Manifest 的状态口径**：无生命周期证据的历史产物建议 `Status = UNKNOWN`（附说明；`ARCHIVED` 为可选废弃状态，不强制）；是否为 10 个历史阶段补建 `MANIFEST.md`？
4. **`DELIVERABLE_MANIFEST.md` 历史保留方式**：默认重命名为无版本号 `MANIFEST.md` 并保留 DM 历史条目；是否需要另存无版本号 `DM-20` 逐字历史快照（增加 1 文件与登记）？
5. **二次迁移标识**：建议新增 `MIG-DOC-2026-12-24-002` / `BL-MIG-DOC-2026-12-24-002` 记录本次目录规范化；是否同意？
6. **历史快照与旧布局路径**：建议保持 7 个现存 stage3-7 历史治理文件（64 次）、`DM-06` 首次矩阵（312 次）、Stage 3.6 基线记录（18 次）与 Retrospective Manifest（53 次）中的旧布局路径不改（白名单历史证据，共 447 次/10 文件），仅改活跃文档/配置（684 次/65 文件）；是否同意？
7. **Stage 3.6 基线快照处置**：建议 Stage 3.6 基线记录与 Retrospective Manifest 保持历史快照不改写（旧基线记录不变）；二次迁移记录写入 `DM-06` 新章节与 `BASELINE.md` 变更记录；如需新增 Stage 3.6 基线记录文件需另行登记授权。
8. **旧 V1～V4 删除备份处置**：8 个旧副本已从仓库删除并在 `/tmp` 有备份；是否在验收后清理备份由用户决定。
9. **已删除 V3 设计引用处置（B-02）**：13 个活跃迁移文件（12 个 stage2-3 + 1 个 stage3-6）的迁移注记改指现行权威无版本号设计 `STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` §3.2；Manifest 中 DM-01/02/08/09/11/12 的 6 行摘要表 + 6 行详情 = 12 处已删除副本路径改为非路径文字“已删除（原 V1/V2/V3 副本，2026-12-24 用户授权删除并合并至当前权威文件）”；是否同意并纳入 `DM-19` 授权？

### 3.5 UNKNOWN

- 仓库外（外部文档、CI、书签、聊天记录）指向旧布局/旧路径的引用：`UNKNOWN`（仓库内已全量只读核对）。
- 各历史阶段目录的精确“创建日”除文件日期/提交日期外无独立记录：上表标 `UNKNOWN` 并给出证据取值。
- 历史迁移后的文件系统 mtime 是否必须保留：`UNKNOWN`（`mv` 可保留 move-only 文件 mtime；改写文件 mtime 会更新）。
- 用户对 L3 授权范围与是否采用可选归档方案：`UNKNOWN`（待 `DM-19`）。
- 执行阶段实际命令输出/失败项：`UNKNOWN`（执行时如实记录在 `DM-05`/`DM-06`，本盘点不预填）。

## 4. 目标目录汇总

| Stage ID | 目标目录 | 现有文件数 | 新建 Manifest | 目标 Manifest 路径 |
|---|---|---|---|---|
| stage2-1 | `.project-execution/stages/2026-12-16_stage2-1-order-event-persistence/` | 1 | 新建 | `.project-execution/stages/2026-12-16_stage2-1-order-event-persistence/MANIFEST.md` |
| stage2-2 | `.project-execution/stages/2026-12-16_stage2-2-order-event-model/` | 1 | 新建 | `.project-execution/stages/2026-12-16_stage2-2-order-event-model/MANIFEST.md` |
| stage2-3 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/` | 13 | 新建 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/MANIFEST.md` |
| stage3 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/` | 6 | 新建 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/MANIFEST.md` |
| stage3-1 | `.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/` | 3 | 新建 | `.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/MANIFEST.md` |
| stage3-2 | `.project-execution/stages/2026-12-19_stage3-2-account-asset-balance/` | 1 | 新建 | `.project-execution/stages/2026-12-19_stage3-2-account-asset-balance/MANIFEST.md` |
| stage3-3 | `.project-execution/stages/2026-12-19_stage3-3-journal-ledger/` | 1 | 新建 | `.project-execution/stages/2026-12-19_stage3-3-journal-ledger/MANIFEST.md` |
| stage3-4 | `.project-execution/stages/2026-12-19_stage3-4-reservation/` | 1 | 新建 | `.project-execution/stages/2026-12-19_stage3-4-reservation/MANIFEST.md` |
| stage3-5 | `.project-execution/stages/2026-12-19_stage3-5-funded-order-settlement/` | 1 | 新建 | `.project-execution/stages/2026-12-19_stage3-5-funded-order-settlement/MANIFEST.md` |
| stage3-6 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/` | 41 | 新建 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/MANIFEST.md` |
| stage3-7 | `.project-execution/stages/2026-12-24_document-migration/` | 13（L3 前含 DM-19 为 14） | 重命名 | `.project-execution/stages/2026-12-24_document-migration/MANIFEST.md` |
| 项目级 | `.project-execution/architecture/`、`.project-execution/project-management/` | 3 | 不适用 | `project-management/BASELINE.md`、`IMPLEMENTATION_STATUS.md`、`STAGES.md`（新） |

## 5. 迁移执行规则

1. 本清单仅作为评估材料，不得据此直接移动、重命名、删除或修改任何现有文件。
2. 实际迁移必须作为独立任务重新设计（`DM-17`）、独立审查（`DM-18`，V7 修订后需增量复审非 FAIL）并获得用户单独 L3 授权（`DM-19`）；当前仅设计阶段 L2-DOC。
3. 迁移前核对文件存在、大小/哈希、归属 Stage、基线状态与目标碰撞；建立 `/tmp` 备份与 SHA-256 清单；任何不符立即停止。
4. 迁移后同步更新本阶段 `MANIFEST.md` 的 `Relative Path`/Version/Updated At/哈希（DM-01/02/08/09/11/12 的 12 处已删除副本路径改为非路径文字）、`STAGES.md` 索引、`BASELINE.md` 当前索引路径 + 首屏摘要 + `## 变更记录`、活跃文档引用（含 13 个迁移注记按 `DM-17` §6.5 改指现行设计 §3.2）与 `DM-05`/`DM-06` 原位修订记录；Stage 3.6 基线记录与 Retrospective Manifest 保持历史快照 move-only，不改写其正文/不追加章节。
5. 历史基线记录/历史证据保留可追溯关系，不删除/不覆盖；现存既有带 `_V1` 等后缀历史文件保持原名 move-only；新建产物文件名不带版本号；从现在起的新产物修订一律原地修订 + `## 变更记录`，不再新建副本；已删除 V1～V4 副本不保留任何活跃路径 token（仅历史白名单文件可作证据提及）；不得执行 Git Commit/Push/部署或修改 Git 索引。

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V4 | 2026-12-24 | 初版（15:26 版 skill 下创建）：88 文件盘点、旧→新映射、现状/风险与规则 | 用户更新 skill 后选择按新规范重设计再继续（`DM-15`） | 盘点基线；设计输入 | 待 `DM-18` 审查 |
| V5 | 2026-12-24 | 按 15:35 版 skill 原地对齐修订：更新规范依据与版本说明（文件名固定 `_V4.md`，文档内 Version V5）；重分类历史快照（Stage 3.6 基线 18 次、Retrospective Manifest 53 次 move-only）与 `BASELINE.md` 当前索引原地更新；引用改写字数改为活跃 684 / 历史 1228；明确新产物原地修订 + `## 变更记录`、Manifest 同步 Version/Updated At；补充本期变更记录 | 用户 2026-12-24 15:35 再次更新 project-execution skill 并要求重新载入后对齐 | 统计口径、白名单、基线处置、执行/验证规则与模板要求；既有目标目录/88 文件映射/11 个新治理文件/首屏摘要例外/回滚边界不变 | 待 `DM-18` 独立审查与用户批准；本轮仅原地修订两个 V4 文件 |
| V6 | 2026-12-24 | 按 15:51 命名规范收敛为无版本号单文件 `STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md`；旧 V1～V4 共 8 个副本经用户授权删除（2026-12-24）；重新只读统计当前 84 文件映射与旧布局引用（总 1343/77；活跃改写 684/65；历史白名单 447/10；当前文档自身 212/2），同步更新 §1～§5 映射、统计、白名单、验证断言与预期 `git status`（当前 84 ??；L3 前 86 ??；L3 后 97 ??） | 用户更新 skill（文件名不带版本号、单文件权威）+ 纠正多版本副本 | 本文件全部映射/统计/验收断言；既有目标目录、88→84 文件逐表映射、11 个新治理文件、基线快照与首屏摘要例外保持不变 | 待 `DM-18` 独立审查；本轮仅原地修订两个无版本号文件 |
| V7 | 2026-12-24 | 关闭独立审查 DM-18 FAIL 的 B-01/B-02/N-01～N-03：修正旧口径（stage3-7 13、L3 前 14、DM-01～DM-19 共 19、停止条件 86→97、fenced 旧前缀 11 处为 DM-17 §6.3 脚本示例）；明确 13 个活跃迁移文件迁移注记改指现行权威设计 §3.2、Manifest 12 处已删除 V1～V3 路径改非路径文字，并同步白名单/改写计数/验证断言；文档头状态改 UNDER_REVIEW；稳定统计排除两当前治理文档（1150/76 = 活跃 684/65 + 白名单 447/10 + DM-18 19/1；当前文档 201/2 写入前快照动态）；日期证据补现实际路径；当前 85 文件（72+13），`72 D + 2 M + 85 ??`；L3 前 86 ??；L3 后 97 ?? | 独立审查 DM-18 结论 FAIL（2 BLOCKING / 3 NON-BLOCKING），按要求原地修复后待增量复审 | 本文件全部映射/统计/白名单/验证断言；V4/V5/V6 历史行不变；仅原地修订 DM-16/DM-17 两个文件 | 待 DM-18 增量复审；未获批 L3/Commit/Push |
