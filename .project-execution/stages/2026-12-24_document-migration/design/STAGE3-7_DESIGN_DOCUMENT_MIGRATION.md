# STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md — 文档迁移设计（单文件权威：新规范布局适配；文档 Version V7）

> Deliverable ID：`DM-17`（V7） · Stage ID：`stage3-7` · 版本：`V7` · 日期：`2026-12-24`
> 类型：`DESIGN` · 状态：`UNDER_REVIEW`（V7 已关闭 DM-18 B-01/B-02/N-01～N-03，待增量复审；尚未获 L3 授权）
> 命名说明：按 2026-12-24 15:51 最新 `artifact-naming.md`，文件名不带版本号，本文件为单文件权威 `STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md`；版本仅记录在文档元数据 `Version` 与 `## 变更记录` 中。旧 V1～V4 共 8 个盘点/设计副本已于 2026-12-24 经用户授权删除（/tmp 有备份；见 `## 变更记录`）；独立审查 `DM-18` 已给出 FAIL，本 V7 原地修复待增量复审。
> 配套盘点：`DM-16`（`.project-execution/stages/stage3/stage3-7/discovery/STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md`，文档 Version V7）
> 依据：`DM-15` `DR-DOC-MIG-2026-12-24-004`（用户 2026-12-24 选择「按新规范重设计再继续」）；用户 2026-12-24 15:35、15:51 更新 project-execution skill 并要求原地对齐；历史输入 `DM-04`、`DM-07`、`DM-08`、`DM-13`、`DM-14`

## 首屏摘要（面向人）

- **一句话结论**：不采用回滚，保留已发生的迁移事实；把 `.project-execution/` 当前 85 个文件的旧嵌套布局整理为新版 skill 的 11 个 `YYYY-MM-DD_<topic-slug>/` 独立阶段目录，每阶段一份 `MANIFEST.md`，并新增项目级 `STAGES.md`，同时只改写活跃引用、处置已删除 V1～V4 副本死引用、保留历史证据；新建文件名不带版本号，同一产物原地修订。
- **当前状态**：现场为 72 个原 `docs/` 文件已移到旧 `.project-execution/stages/stageX/stageX-Y/`、`DELIVERABLE_MANIFEST.md` 仍在旧位置；`DM-05` 是 3 行占位、`DM-06` 是 414 行初稿；独立审查 `DM-18`（196 行）已创建，结论 **FAIL**（2 BLOCKING / 3 NON-BLOCKING）；`DM-19` 尚未创建；`DM-16`/`DM-17` 已收敛为无版本号单文件并原地修订为文档 Version V7（关闭 B-01/B-02/N-01～N-03）；旧盘点/设计 V1～V4 共 8 个副本已删除（/tmp 有备份）；未移动/改写其他既有文件，未执行 Git 写操作；`git status` 当前为 `72 D + 2 M + 85 ??`。
- **需要你做什么**：等待独立 Reviewer 对 V7 修订做增量复审并给出非 FAIL 结论，再由你决定是否批准本设计并单独授权 L3 重整执行（`DM-19`）；在授权前无需操作，也不要执行任何目录重排。
- **关键要点**：
  1. **目标布局**：11 个独立阶段目录（stage2-1/2-2/2-3、stage3、stage3-1～3-7）；现有 85 个文件中 82 个移动（69 个 Stage 2/3 文档 + 13 个 stage3-7 文档；其中 `DELIVERABLE_MANIFEST.md` 重命名为 `MANIFEST.md`），3 个项目级固定文档路径不变；L3 前再创建 `DM-19`（无版本号）后 83 个阶段文件移动；另新建 10 个历史阶段 `MANIFEST.md` 与 `project-management/STAGES.md`。
  2. **引用改写**：写入本 V7 修订前只读统计，当前 85 个文件 + 根配置共 **1351 次 / 78 文件**旧布局路径引用（含两份当前治理文档自身 201 次/2 文件写入前快照）；**不含两份当前治理文档的稳定基线 1150 次 / 76 文件** = 只改写活跃文档/配置里的 **684 次 / 65 文件**（672 次前缀映射 = 62 活跃迁移/项目级 630 + Manifest 26 + 根配置 16；Manifest 另 12 次已删除副本路径改非路径文字；13 个活跃迁移文件另有 13 处迁移注记目标替换）+ **447 次 / 10 文件**历史证据白名单保留（7 个现存 stage3-7 历史治理文件 64、`DM-06` 首次矩阵 312、Stage 3.6 基线快照 18、Retrospective Manifest 快照 53）+ 独立审查 `DM-18` 证据 **19 次 / 1 文件**（move-only 放行）；单次前缀映射不碰 `docs/` 历史白名单与 SHA/mtime。
  3. **基线与原地修订**：保留 `BL-STAGE3-6-INTEGRATION-2026-12-24`、Base Commit `dde668f…`、Baseline Commit `62de503` 与 72 文件首次迁移矩阵；`DM-05`/`DM-06` 文件名保持 `_V1.md`、在同一文件原地修订为文档内 Version V2 并追加 `## 变更记录`（不新建 V2 副本）；`BASELINE.md`（当前索引）原地更新路径 + 首屏摘要 + `## 变更记录`；Stage 3.6 基线记录与 Retrospective Manifest 作为验收/历史快照 move-only 保留（旧基线记录不改写）；二次迁移由 `DM-06` 新章节与 `BASELINE.md` 变更记录承接。
  4. **首屏摘要与变更记录**：新建/修订治理文档必须含首屏摘要 + 固定 `## 变更记录`（Manifest 使用 Manifest Version/Updated At）；72 个历史迁移文件及现存既有历史文件默认不回填，避免改冻结内容/哈希/行号，作为需你在设计批准时确认的例外项；旧盘点/设计 V1～V4 已删除；现存带 `_V1`/`_V2`/`_V3` 后缀历史文件保持原名 move-only；新建产物不带版本号、不新建副本。
  5. **授权边界**：本设计阶段仅 L1/L2-DOC（本轮仅原地修订 `DM-16`/`DM-17` 两个文件）；移动/重命名/目录清理/改写既有文档（含 13 处迁移注记目标替换与 Manifest 12 处路径文字化）/创建 `MANIFEST.md`/`STAGES.md`/基线索引更新均为 L3，需 `DM-19` 单独授权；Commit/Push/部署仍未授权。
- **未决问题 / 风险**：
  - 阶段目录日期为可核验证据日期，精确创建日 `UNKNOWN`（尤其 stage2-3 取 2026-12-16、stage3-6 取 2026-12-22，备选值见 §3.1）。
  - 历史阶段补建 Manifest 中无生命周期证据产物的 `Status` 建议用 `UNKNOWN`（`ARCHIVED` 为可选废弃状态，不强制），需确认。
  - Stage 3.6 基线记录与 Retrospective Manifest 按历史快照 move-only 保留（推荐，不改写旧基线记录）；是否需另立新的 Stage 3.6 基线记录待确认。
  - 默认不另存 `DELIVERABLE_MANIFEST.md` 逐字快照（全部历史记录保留在新 `MANIFEST.md`，DM-01/02/08/09/11/12 的 12 处已删除副本路径改为非路径文字，修订以 Manifest Version/Updated At 同步）；如需逐字冻结快照需登记 `DM-20`（无版本号文件名）。
  - 旧 V1～V4 共 8 个副本已删除、/tmp 有备份；13 个迁移注记目标替换与 Manifest 12 处路径文字化待用户确认并纳入 `DM-19`；备份清理时机待用户确认。
  - 仓库外旧路径引用、是否保留 mtime、后续 Commit/Push 时间均为 `UNKNOWN`。

---

## 1. 背景与目标

### 1.1 为什么重设计（事实，不评价历史执行）

2026-12-24 用户在更新 project-execution skill 后选择「按新规范重设计再继续」（`DM-15`），此前 V3 布局迁移执行已中断，现场事实如下（只读核验，详见 `DM-16` §1）：

- 72 个 `docs/` 已跟踪文件全部移到旧 `.project-execution/stages/stageX/stageX-Y/...`；`docs/` 目录不存在；`git status --porcelain --untracked-files=all` 为 `72 D + 2 M + 85 ??`；`AGENTS.md`/`CHANGELOG.md` 已被 V3 改写过一次。
- `.project-execution/` 共 85 个文件，全部仍为未跟踪文件；其中 72 个原 `docs/` 文件、13 个 stage3-7 文件（`DELIVERABLE_MANIFEST.md`、无版本号盘点/设计、无版本号独立审查 `DM-18`、review V1～V3、decisions 4 个、baseline V1、implementation stub V1）。旧盘点/设计 V1～V4 共 8 个副本已于 2026-12-24 经用户授权删除（/tmp 有备份）；13 个活跃迁移文件的迁移注记仍指向已删除 V3 设计，Manifest 12 处路径指向已删除 V1～V3 副本，本 V7 给出可执行处置规则（§4.4、§6.5）。
- `DM-05` 仍是 3 行 `PROVISIONAL` 占位；`DM-06` 已有 414 行初稿；`DELIVERABLE_MANIFEST.md` 529 行；没有 `STAGES.md`、没有日期主题目录、没有历史阶段 `MANIFEST.md`。
- 2026-12-24 15:35/15:51 用户连续更新 project-execution skill：文件名不带版本号（标准 `STAGE{n}[-{m}]_{TYPE}_{TOPIC}.md`），既往带 `_V1` 等后缀文档保持原名不批量改名，新建产物不再带版本后缀；同一产物只保留一份权威文档，修订原地更新同一文件、递增文档内 Version、追加固定 `## 变更记录`，不新建 `_V2.md` 副本、不保留被推翻旧设计副本；评审/验收/基线后的文档允许原地修订（小修无需重审，实质修改仅变更点增量复审）；基线记录是验收时点版本/路径/哈希快照，不锁定文档正文，旧基线记录不变、重要变更可追加新基线记录；`ARCHIVED`/`Supersedes`/`Superseded By` 仅用于确实废弃的独立产物；用户已授权删除旧盘点/设计 V1～V4 共 8 个副本。
- 新版 skill 仍要求：阶段目录 `.project-execution/stages/YYYY-MM-DD_<topic-slug>/`、每阶段独立 `MANIFEST.md`、项目级 `STAGES.md`、每份产物首屏摘要、Manifest 阶段概览；既有历史文档默认不迁移，迁移须独立设计/审查/授权；同一阶段目录/Manifest 不得混放不同阶段；同一主题产物归入同一权威目录序列并采用原地修订与变更记录。

结论：**不回滚**。已发生的移动与改写是事实，回滚既违反“不擅自回滚”的治理原则，也会丢失 72 文件首次迁移的哈希与差异记录；本设计做的是在其上的**目录规范化与引用再对齐**，不改技术内容。

### 1.2 目标

1. 把 `.project-execution/` 下全部现存阶段产物映射到唯一目标目录 `.project-execution/stages/YYYY-MM-DD_<topic-slug>/`，消除 `stageX/stageX-Y` 嵌套；一个阶段一个目录、一份 `MANIFEST.md`。
2. 新建项目级 `.project-execution/project-management/STAGES.md`，建立 `Stage ID → 日期主题目录 → 状态/基线 → MANIFEST.md` 索引。
3. 对 72 个迁移文件与 stage3-7 既有产物做逐文件落位；`DELIVERABLE_MANIFEST.md` 重命名为 `MANIFEST.md`，历史 DM 记录完整保留；为 10 个历史阶段补建迁移治理用 `MANIFEST.md`。
4. 第二次改写活跃引用（`.project-execution/stages/stageX/...` → 新目录路径），精确区分“需改写的活跃引用（684 次/65 文件：672 前缀 + 12 Manifest 非路径文字；另 13 个迁移注记目标替换）”与“必须保留的历史证据白名单（447 次/10 文件）＋`DM-18` 审查证据（19 次/1 文件）＋当前盘点/设计文档自身映射/证据引用（V7 写入前快照 201 次/2 文件，动态，不入稳定断言）”；不得二次替换、误改 `docs/` 白名单、SHA/mtime 或历史事实。
5. 保留原基线 ID、Commit、冻结事实、72 文件首次迁移哈希与差异分类；按 15:51 规范：`DM-05`/`DM-06` 既有文件名（`_V1.md` 后缀保持原名）在原文件原地修订为文档内 Version V2 并追加首屏摘要 + `## 变更记录`；`BASELINE.md` 当前索引原地更新路径 + 首屏摘要 + `## 变更记录`；Stage 3.6 基线记录与 Retrospective Manifest 作为历史快照 move-only 保留（旧基线记录不改写）；二次迁移记录写入 `DM-06` 新章节与 `BASELINE.md` 变更记录。
6. 按 15:51 规范明确：新建产物文件名不带版本号；现存带 `_V1` 等后缀的既有历史文件保持原名不批量改名、move-only 保留；新产物/修订一律原地更新 + 递增文档内 Version + 固定 `## 变更记录`，不再新建副本；旧盘点/设计 V1～V4 共 8 个副本已删除。
7. 给出获 `DM-19` 单独 L3 授权后可执行、可验证、可回滚的步骤；本设计阶段不执行任何迁移。

### 1.3 非目标

- 不修改生产/测试代码、`go.mod`/`go.sum`、`Makefile`、`README.md`、`rest.http`、`.vscode` 等；不改变任何文档的技术内容、结论、测试结果、审批/验收/Commit 事实。
- 不重写现存历史 stage3-7 治理记录（review V1～V3、decisions 4 个、baseline V1、implementation stub V1）中作为历史证据的旧布局路径；不修改旧 `docs/` 白名单 token；不改写历史 SHA/mtime/时间/行号值。
- 不新建任何带版本号的文档副本或竞争性基线版本；不删除/覆盖任何现存历史文件或历史基线记录；不复制第二份权威文档；旧基线记录保持验收时点快照，不改写其正文伪装成当前；已删除的旧 V1～V4 仅作历史说明，不再作为现存引用对象。
- 不执行 Git Commit/Push/合并/部署，不使用 `git add/commit/mv/reset/checkout/stash` 等任何 Git 写命令，不修改 Git 索引。
- 不修复历史非阻塞问题（如 `R3-MINOR-01`～`R3-MINOR-03`），仅保留记录。

### 1.4 用户决策与授权边界

- 用户 2026-12-24 选择「按新规范重设计再继续」，并补充「现在整理产物文件会快很多」（`DM-15` / `DR-DOC-MIG-2026-12-24-004`）：保留现场、先重设计再继续。
- 旧 V3 L3 授权（`DM-14` / `DR-DOC-MIG-2026-12-24-003`）仅覆盖 V3 旧布局，不自动沿用到新布局；旧执行已暂停，不能按旧授权继续写。
- 本设计阶段仅 L1/L2-DOC：原地修订当前无版本号 `DM-16`、`DM-17` 两个文件（V6 → V7），`DM-18` 审查报告由独立 Reviewer 创建且本轮不修改；**以下操作全部未授权，必须写入 `DM-19` 单独 L3 授权范围**：
  1. 移动/重命名阶段文件与目录、删除空旧目录；
  2. 改写活跃既有文档（含 `AGENTS.md`、`CHANGELOG.md`、62 个活跃迁移/项目级文档、`BASELINE.md` 当前索引；其中 13 个迁移注记目标替换、Manifest 12 处已删除副本路径改非路径文字）的路径引用并补首屏摘要/`## 变更记录`；历史基线/治理快照与现存 `_V` 后缀历史文件保持原名 move-only；
  3. 创建 10 个历史阶段 `MANIFEST.md` 与 `project-management/STAGES.md`；
  4. 重命名/更新 `DELIVERABLE_MANIFEST.md` → `MANIFEST.md`（26 处前缀 + 12 处已删除副本路径非路径文字）；
  5. 原地修订 `DM-05`/`DM-06`（既有文件名保持原名、文档内 Version 递增为 V2、追加 `## 变更记录` 与 `DM-06` 二次迁移章节）。
- Commit/Push/合并/部署始终单独授权，不在本轮范围；本轮（关闭 DM-18 FAIL 的 V7 修订）仅授权原地修订当前无版本号 `DM-16`/`DM-17` 两个文件，不新建文件、不修改其他文件。

### 1.5 规范依据（2026-12-24 15:51 最新版 skill）

- `SKILL.md`：目录/命名/生命周期/交付物责任、首屏摘要、阶段门禁、比例原则与两轮审查上限、L3 单独授权；**一个产物一份权威文件**：文件名不带版本号，原地修订、递增文档内 `Version`、固定 `## 变更记录`；不新建版本副本、不保留被推翻旧副本；小修无需重审、实质修改仅增量复审；基线存版本/哈希快照不锁定文档。
- `references/artifact-naming.md`（15:51 最新）：标准文件名 `STAGE{n}[-{m}]_{TYPE}_{TOPIC}.md` **不带版本号**；**既往已存在且带 `_V1` 等后缀的文档保持原名、不批量改名**；新建产物不再带版本后缀；`_V1` 等不再是新建模板；禁用词（`FINAL`、`latest`、`new`、`old`、`draft`、`backup` 等）保留；**§5 原地修订与变更记录规则**（同一文件、递增文档内 Version、追加 `## 变更记录`、基线不锁定文档、`Supersedes`/`Superseded By`/`ARCHIVED` 仅用于确实废弃独立产物）；**§7 迁移/重命名规则**（同步更新 Manifest/基线索引/引用/迁移清单）。
- `references/artifact-lifecycle.md`：统一状态集合；`ACCEPTED`/`BASELINED` 文档允许原地修订（递增 Version、追加 `## 变更记录`、同步 Manifest 与哈希），不新建副本；实质修改只做变更点/影响面的增量复审，小修无需重审；基线记录保存验收时点的版本/路径/哈希快照，不锁定文档正文；旧基线记录不变，重要变更可追加新基线记录；`ARCHIVED` 为可选废弃状态。
- `references/deliverable-ownership.md`：Manifest 字段、唯一 Deliverable ID、`Relative Path` = 实际路径、每阶段阶段概览、禁止虚构状态；文档修订采用原地更新 + 变更记录，Manifest 同步 `Version`/`Updated At`/哈希。
- `references/output-directory-structure.md`：`YYYY-MM-DD_<topic-slug>/` 独立阶段目录、每阶段 `MANIFEST.md`、项目级 `STAGES.md`、项目级固定文档、历史文档默认不迁移；同一主题产物归入同一权威目录序列，采用原地修订与 `## 变更记录`，不同阶段不得混放。
- `references/workflow.md`：Stage J 迭代直接原地修订；阶段归档后原阶段文档修正也原地修订 + `## 变更记录`。
- `templates/document-migration-inventory.md`、`templates/engineering-document.md`（含固定 `## 变更记录`）、`templates/deliverable-manifest.md`（Manifest Version/Updated At；Version 只记录在元数据与变更记录，文件名不带版本号）。
---

## 2. 现状差距清单

### 2.1 关键事实（全部来自 `DM-16` §1 只读核验）

- HEAD `cd03160e20f1a6525420ecbdabee1c3018236442`；分支 `stage3-design`；`git diff --cached` 为空；无代码改动。
- 当前 `git status --porcelain --untracked-files=all`：`72 D + 2 M + 85 ??`（当前 85 个文件；`DM-18` 已创建；本轮 V7 仅原地修订未改变计数）；L3 前还需创建 `DM-19` 一个无版本号预登记文件，预期 86 `??`。
- `.project-execution/` 85 个文件：按阶段为 `stage2-1=1`、`stage2-2=1`、`stage2-3=13`、`stage3=6`、`stage3-1=3`、`stage3-2…3-5=1×4`、`stage3-6=41`、`stage3-7=13`，加项目级 3（`architecture/ARCHITECTURE_DECISIONS.md`、`project-management/BASELINE.md`、`project-management/IMPLEMENTATION_STATUS.md`）。
- 85 个目标路径唯一、0 碰撞；81 个阶段文档中 3 个新建治理文档（本盘点、本设计、`DM-18` 无版本号审查报告）匹配 15:51 无版本号正则，78 个既有阶段文档保留 `_V1`～`_V3` 等原名不批量改名；4 个固定名文件（`ARCHITECTURE_DECISIONS.md`、`BASELINE.md`、`IMPLEMENTATION_STATUS.md`、`DELIVERABLE_MANIFEST.md`）不套用阶段文件名正则；4 个既有 `FINAL` 冻结名白名单保留。
- 首屏摘要现状：85 个文件中 4 个有「首屏摘要」章节（本盘点、本设计、`DM-15`、`DM-18`），`DELIVERABLE_MANIFEST.md` 有阶段概览，其余 80 个无首屏摘要。

### 2.2 与新规范的差距与处置

| 差距 | 现状 | 本设计处置 | 授权层级 |
|---|---|---|---|
| 阶段目录仍为嵌套旧布局 | `stages/stage2/stage2-*`、`stages/stage3/stage3-*` | 重命名为 11 个日期主题独立目录；删除空旧目录 | L3 |
| 缺少每阶段 `MANIFEST.md` | 只有 stage3-7 的 `DELIVERABLE_MANIFEST.md` | stage3-7 重命名更新；10 个历史阶段补建迁移治理 `MANIFEST.md` | L3 |
| 缺少项目级 `STAGES.md` | 文件不存在 | 新建无版本号 `project-management/STAGES.md`（首屏摘要 + `## 变更记录` + 11 行索引） | L3 |
| 活跃引用指向旧布局 | 684 次/65 文件（62 个活跃迁移/项目级 630 + Manifest 38 + AGENTS/CHANGELOG 16；详见 §6） | 单次前缀映射改写（672 次）+ Manifest 12 处已删除副本路径改非路径文字 + 13 处迁移注记改指现行权威设计 §3.2；`docs/` 白名单不改 | L3 / L2-DOC |
| 已删除 V1～V4 副本产生死引用（DM-18 B-02） | 13 个活跃迁移文件的迁移注记指向已删除 `STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V3.md`（每文件 1 处）；Manifest DM-01/02/08/09/11/12 的 6 行摘要表 + 6 行详情 = 12 处指向已删除 V1～V3 副本 | 13 个迁移注记按 §6.5 改指现行无版本号设计 `.../2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` §3.2；Manifest 12 处改为非路径文字“已删除（原 V1/V2/V3 副本，2026-12-24 用户授权删除并合并至当前权威文件）”；§9.4 断言无死路径 | L3（纳入 `DM-19` 授权） |
| 历史证据/快照含旧布局路径 | 7 个现存 stage3-7 历史治理文件（review V1～V3 + decisions 4 个）64 次 + `DM-06` 首次部分 312 次 + Stage 3.6 基线快照 18 次 + Retrospective Manifest 快照 53 次 = 447 次/10 文件；另 `DM-18` 审查报告证据 19 次/1 文件；当前盘点/设计自身映射 201 次/2 文件（V7 写入前快照，动态） | 历史白名单文件与 `DM-06` 首次部分不自动改写；7 个历史文件、`DM-18`、两快照 move-only；当前盘点/设计文档 L3 仅移动不自动改写 | L3（移动）/ L2-DOC（DM-06 修订） |
| 首屏摘要 / 变更记录不足 | 80 个历史文件缺首屏摘要（85 个文件中 4 个有首屏 + 1 Manifest 阶段概览）；旧文件无统一变更记录；已删除旧盘点/设计 V1～V4 共 8 副本 | 新建/修订治理文档强制首屏摘要 + `## 变更记录`；Manifest 用 Manifest Version/Updated At；历史迁移文件默认不回填（例外项待确认）；新建产物无版本号，现存 `_V1` 等后缀文件保持原名 move-only，不再建副本 | L2-DOC / 用户确认 |
| 基线索引/快照旧路径 | `BASELINE.md` 当前索引 11 处；Stage 3.6 基线快照 18 处；Retrospective Manifest 快照 53 处 | `BASELINE.md` 当前索引原地更新路径 + 首屏摘要 + `## 变更记录`；Stage 3.6 基线与 Retrospective Manifest 按历史快照 move-only，不改写旧基线记录正文 | L3（索引/快照移动） |
| 历史 Manifest 名称不合新规范 | `DELIVERABLE_MANIFEST.md` 529 行 | 重命名无版本号 `MANIFEST.md`；保留 Manifest 中 DM-01～DM-19 历史条目/备注（DM-01/02/08/09/11/12 的 12 处路径改非路径文字）；按 Manifest Version/Updated At/Hash 同步；不删除 | L3 |
| 命名与版本副本规则变化（15:51） | 旧盘点/设计存在 V1～V4 共 8 个副本（已删除）；其余既有历史文件带 `_V1` 等后缀 | 标准文件名不带版本号；既往带 `_V1` 后缀文档保持原名不批量改名；新建不带版本号；同产物原地修订 + `## 变更记录` | `DM-16`/`DM-17` 已收敛为无版本号单文件并原地修订为 Version V7；`DM-05`/`DM-06` 保持原名原地修订为 Version V2；新建 `DM-18`/`DM-19` 与治理文件无版本号；L2-DOC / 设计修订 |

### 2.3 目标布局的取舍

- 保留 Stage ID 作为稳定标识（`stage2-1`、`stage3-6` 等），但目录名不再用 Stage ID；`STAGES.md` 建立双向映射。
- 不把不同阶段塞进同一目录；不为不存在的产物类型创建空子目录（例如 stage3-2 只有 `design/`，不创建其他子目录）。
- 项目级文档保持固定名与固定路径（`architecture/ARCHITECTURE_DECISIONS.md`、`project-management/BASELINE.md`、`project-management/IMPLEMENTATION_STATUS.md`）；仅新增 `project-management/STAGES.md`。

---

## 3. 目标布局与完整映射

### 3.1 目标阶段目录（11 个）

| Stage ID | 目标目录（`.project-execution/stages/` 下） | 目录日期 | 日期证据来源 | 现有文件数 | 说明 |
|---|---|---|---|---|---|
| stage2-1 | `2026-12-16_stage2-1-order-event-persistence` | 2026-12-16 | 原 `docs/STAGE2_DESIGN_REPORT.md`（现 `.project-execution/stages/stage2/stage2-1/design/STAGE2-1_DESIGN_ORDER_EVENT_PERSISTENCE_V1.md`）文档头 `日期：2026-12-16`（line 14）；Git `508ab4e` 2026-12-17 | 1 | 精确创建日 `UNKNOWN` |
| stage2-2 | `2026-12-16_stage2-2-order-event-model` | 2026-12-16 | 原 `docs/STAGE2_2_ORDER_EVENT_MODEL.md`（现 `.project-execution/stages/stage2/stage2-2/design/STAGE2-2_DESIGN_ORDER_EVENT_MODEL_V1.md`）文档头 `日期：2026-12-16（评审修订版）`；Git `508ab4e` 2026-12-17 | 1 | 精确创建日 `UNKNOWN` |
| stage2-3 | `2026-12-16_stage2-3-persistence-fault-recovery` | 2026-12-16 | 3 个文档头 2026-12-16、10 个文档头 2026-12-17；Git `508ab4e` 2026-12-17 | 13 | 精确创建日 `UNKNOWN`；备选 2026-12-17 |
| stage3 | `2026-12-17_stage3-account-ledger-architecture` | 2026-12-17 | Git 首次加入 `714ccc5`/`21a5c1c`/`437ab36`/`cfd6481`（2026-12-17） | 6 | Stage 级设计/测试计划/审查/归档 |
| stage3-1 | `2026-12-18_stage3-1-protocol-schema-wal` | 2026-12-18 | Git `8f79e36` 2026-12-18；归档文档 `归档日期：2026-12-18` | 3 | — |
| stage3-2 | `2026-12-19_stage3-2-account-asset-balance` | 2026-12-19 | Git `d4187e4` 2026-12-19；文档引用 2026-12-19 验收 | 1 | — |
| stage3-3 | `2026-12-19_stage3-3-journal-ledger` | 2026-12-19 | Git `8ab1476` 2026-12-19；文档状态 2026-12-19 已验收 | 1 | — |
| stage3-4 | `2026-12-19_stage3-4-reservation` | 2026-12-19 | Git `4919beb` 2026-12-19；文档状态 2026-12-19 已验收 | 1 | — |
| stage3-5 | `2026-12-19_stage3-5-funded-order-settlement` | 2026-12-19 | Git `dde668f` 2026-12-19；文档状态 2026-12-19 已验收 | 1 | — |
| stage3-6 | `2026-12-22_stage3-6-recovery-integration` | 2026-12-22 | Retrospective Manifest `建立日期：2026-12-22`、Decision Record 2026-12-22、规格状态“截至 2026-12-22”；Git `62de503` 2026-12-24 | 41 | 精确创建日 `UNKNOWN`；备选 2026-12-24 |
| stage3-7 | `2026-12-24_document-migration` | 2026-12-24 | 全部 stage3-7 文件日期 2026-12-24；本次迁移任务日期 | 13（L3 前含 DM-19 为 14） | 与用户提示的 `2026-12-24_document-migration/` 一致 |

> 说明：日期用于把既有阶段归档到新规范目录，不是伪造历史创建时间；表中精确阶段创建日标 `UNKNOWN`，采用可核验证据日期，并在 `DM-16` §3.4 列为用户确认项。所有目录名均符合 `^2026-\d{2}-\d{2}_[a-z0-9]+(?:-[a-z0-9]+)*$`，无中文/空格/非法字符，11 个目录名唯一。

### 3.2 逐文件映射（当前 85 个文件）

> 本表与 `DM-16` §2 逐项一致（85 行）；列含义：当前路径 → 目标路径、Stage ID、Artifact Type、Version、重复版本、正式基线、授权状态、迁移风险、H1/内容处置、是否需用户决定。85 个目标路径唯一无碰撞（3 个项目级路径与当前相同，其余 82 个为目标新路径）；已删除旧 V1～V4 行不在表内，3 个当前无版本号治理文档（`DM-16`/`DM-17`/`DM-18`）已纳入；标注“含迁移注记目标改指现行权威设计 §3.2”的 13 个文件按 §6.5 处理。

| 当前文件路径 | Stage ID | Artifact Type | Version | 目标路径 | 重复版本 | 正式基线 | 授权状态 | 迁移风险 | H1/内容处置 | 是否需用户决定 |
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

### 3.3 当前新增/待创建产物映射（无版本号文件名）

| Deliverable | 当前/预登记路径（L3 前） | 目标路径（L3 后） | 说明 |
|---|---|---|---|
| `DM-16` 盘点（文档 Version V7） | `.project-execution/stages/stage3/stage3-7/discovery/STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md`（本轮原地修订为 V7） | `.project-execution/stages/2026-12-24_document-migration/discovery/STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md` | 无版本号单文件权威；原地修订含首屏摘要 + `## 变更记录`；状态 `UNDER_REVIEW`；L3 移动后 Manifest 更新 `Relative Path`/Version/Updated At |
| `DM-17` 设计（文档 Version V7） | `.project-execution/stages/stage3/stage3-7/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md`（本轮原地修订为 V7） | `.project-execution/stages/2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` | 无版本号单文件权威；原地修订含首屏摘要 + `## 变更记录`；状态 `UNDER_REVIEW`；L3 移动 |
| `DM-18` 独立审查（已创建，文档 Version V1） | `.project-execution/stages/stage3/stage3-7/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md`（已由 Reviewer 创建，196 行，FAIL） | `.project-execution/stages/2026-12-24_document-migration/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md` | 无版本号文件名；含首屏摘要 + `## 变更记录`；旧布局引用 19 处入白名单，move-only；待 V7 增量复审；L3 移动；本轮不修改 |
| `DM-19` L3 重整授权 | `.project-execution/stages/stage3/stage3-7/decisions/STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_REORG_EXECUTION.md`（待创建） | `.project-execution/stages/2026-12-24_document-migration/decisions/STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_REORG_EXECUTION.md` | 无版本号文件名；用户单独授权后创建在已预登记旧路径，按最新模板含首屏摘要 + `## 变更记录`；L3 移动 |
| 新治理文件 | 不适用（L3 新建） | 10 个历史阶段 `MANIFEST.md` + `.project-execution/project-management/STAGES.md` | 全部无版本号文件名；见 §4、§5、§7；L3 前在 stage3-7 `MANIFEST.md` 预登记 `GOV-01`～`GOV-11`；MANIFEST 用 Manifest Version/Updated At，STAGES 与修订文档含首屏摘要 + `## 变更记录` |

### 3.4 前缀映射规则（可执行）

旧布局目录前缀 → 新目录前缀（**长度降序，单次替换**）：

| 旧前缀 | 新前缀 | Stage ID |
|---|---|---|
| `.project-execution/stages/stage3/stage3-7/` | `.project-execution/stages/2026-12-24_document-migration/` | stage3-7 |
| `.project-execution/stages/stage3/stage3-6/` | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/` | stage3-6 |
| `.project-execution/stages/stage3/stage3-5/` | `.project-execution/stages/2026-12-19_stage3-5-funded-order-settlement/` | stage3-5 |
| `.project-execution/stages/stage3/stage3-4/` | `.project-execution/stages/2026-12-19_stage3-4-reservation/` | stage3-4 |
| `.project-execution/stages/stage3/stage3-3/` | `.project-execution/stages/2026-12-19_stage3-3-journal-ledger/` | stage3-3 |
| `.project-execution/stages/stage3/stage3-2/` | `.project-execution/stages/2026-12-19_stage3-2-account-asset-balance/` | stage3-2 |
| `.project-execution/stages/stage3/stage3-1/` | `.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/` | stage3-1 |
| `.project-execution/stages/stage3/` | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/` | stage3（仅余 stage 级） |
| `.project-execution/stages/stage2/stage2-3/` | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/` | stage2-3 |
| `.project-execution/stages/stage2/stage2-2/` | `.project-execution/stages/2026-12-16_stage2-2-order-event-model/` | stage2-2 |
| `.project-execution/stages/stage2/stage2-1/` | `.project-execution/stages/2026-12-16_stage2-1-order-event-persistence/` | stage2-1 |

- 特殊改名：`.project-execution/stages/stage3/stage3-7/DELIVERABLE_MANIFEST.md` → `.project-execution/stages/2026-12-24_document-migration/MANIFEST.md`（仅在更新 `MANIFEST.md` 自身内容时做精确改名；历史治理记录中的旧引用保持白名单）。
- 仅对 §6.2 的 A1/B 类活跃文件执行；阶段3-7 历史治理文件（E1）、Stage 3.6 基线快照与 Retrospective Manifest（E2）、`DM-06` 首次迁移段落不参与自动改写。
- 其他形式：目录引用 `.../stage3/stage3-6/`、通配 `.../stage3/stage3-6/**`、`.../stage3/stage3-6/*/STAGE3-6_*REMEDIATION_V1.md` 均按前缀替换保留尾部；绝对旧布局路径 0 次、Markdown 链接 0 次（无需规则）。

### 3.5 `project-management` 与 `STAGES.md`

- **`STAGES.md`（新建）**：位于 `.project-execution/project-management/STAGES.md`。必须含「首屏摘要（面向人）」+ 固定 `## 变更记录` + 索引表，列：`Stage ID | 主题 | 日期主题目录 | 状态 | Baseline ID | Manifest 路径 | 备注`。11 行索引：

| Stage ID | 主题 | 日期主题目录 | 状态（依据现有文档，不新造结论） | Baseline ID | Manifest 路径 |
|---|---|---|---|---|---|
| stage2-1 | Stage 2.1 订单持久化架构设计 | `2026-12-16_stage2-1-order-event-persistence` | 历史已完成（AGENTS §5.1） | 无正式基线记录 | `.project-execution/stages/2026-12-16_stage2-1-order-event-persistence/MANIFEST.md` |
| stage2-2 | Stage 2.2 订单事件模型设计 | `2026-12-16_stage2-2-order-event-model` | 历史已完成（AGENTS §5.1） | 无正式基线记录 | `.project-execution/stages/2026-12-16_stage2-2-order-event-model/MANIFEST.md` |
| stage2-3 | Stage 2.3 持久化与恢复实施/审查 | `2026-12-16_stage2-3-persistence-fault-recovery` | 历史已完成/已通过（AGENTS §5.1） | 无正式基线记录 | `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/MANIFEST.md` |
| stage3 | Stage 3 账户账本总体设计（Stage 级） | `2026-12-17_stage3-account-ledger-architecture` | 现行设计契约与历史归档混合（逐项见其 Manifest） | 部分产物纳入 `BL-STAGE3-6-INTEGRATION-2026-12-24`；无独立基线 | `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/MANIFEST.md` |
| stage3-1 | Stage 3.1 协议/Schema/WAL | `2026-12-18_stage3-1-protocol-schema-wal` | 已验收闭合（2026-12-19，AGENTS §5.3） | 无正式基线记录 | `.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/MANIFEST.md` |
| stage3-2 | Stage 3.2 Account/Asset/Balance | `2026-12-19_stage3-2-account-asset-balance` | 已验收闭合（2026-12-19，AGENTS §5.3） | 无正式基线记录 | `.project-execution/stages/2026-12-19_stage3-2-account-asset-balance/MANIFEST.md` |
| stage3-3 | Stage 3.3 Journal/Ledger | `2026-12-19_stage3-3-journal-ledger` | 已验收闭合（2026-12-19，AGENTS §5.3） | 无正式基线记录 | `.project-execution/stages/2026-12-19_stage3-3-journal-ledger/MANIFEST.md` |
| stage3-4 | Stage 3.4 Reservation | `2026-12-19_stage3-4-reservation` | 已验收闭合（2026-12-19，AGENTS §5.3） | 无正式基线记录 | `.project-execution/stages/2026-12-19_stage3-4-reservation/MANIFEST.md` |
| stage3-5 | Stage 3.5 Funded Order/Settlement | `2026-12-19_stage3-5-funded-order-settlement` | 已验收闭合（2026-12-19，AGENTS §5.3） | 无正式基线记录 | `.project-execution/stages/2026-12-19_stage3-5-funded-order-settlement/MANIFEST.md` |
| stage3-6 | Stage 3.6 Recovery/Integration | `2026-12-22_stage3-6-recovery-integration` | 已验收并基线冻结（2026-12-24） | `BL-STAGE3-6-INTEGRATION-2026-12-24` | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/MANIFEST.md` |
| stage3-7 | Stage 3.7 文档迁移（独立治理任务） | `2026-12-24_document-migration` | 进行中：设计与审查（`DM-16`/`DM-17` 无版本号单文件，文档 Version V7，`UNDER_REVIEW` 待增量复审），等待 L3 重整 | 无正式基线；迁移变更记录 `BL-MIG-DOC-2026-12-24`（首次）、拟 `BL-MIG-DOC-2026-12-24-002`（二次） | `.project-execution/stages/2026-12-24_document-migration/MANIFEST.md` |

- 行内 `状态` 仅引用已有文档/AGENTS 记录，不新造 `VERIFIED`/`ACCEPTED`/`BASELINED`；`stage3-7` 当前为设计与审查进行中（`DM-16`/`DM-17` 状态 `UNDER_REVIEW`，待 `DM-18` 增量复审）。
- **`BASELINE.md`**（项目级当前基线索引，不是 Stage 3.6 冻结快照）：**原地更新**（按 15:35 规范）：保留 `§1` 当前基线 ID `BL-STAGE3-6-INTEGRATION-2026-12-24`、Freeze Time、Base Commit `dde668f5dc97990a0eec374cf320f4d44f5cf556`、Baseline Commit `62de503` 与状态 `BASELINED` 全部事实；更新 §1/§2/§4 中 11 处旧布局路径到新目录；在文件开头增加「首屏摘要」（当前基线指针/状态/用户无需立即操作/关键风险）；在文件末尾追加固定 `## 变更记录`（表列：版本/日期/改了什么/为什么改/影响范围/审查批准状态；条目记录 15:35 规范对齐与 2026-12-24 目录规范化，Migration ID `MIG-DOC-2026-12-24-002`、Baseline Change ID `BL-MIG-DOC-2026-12-24-002`，指向 `DM-06` §9 与 `DM-16`；说明原 Baseline ID/Commit/Freeze/历史基线条目事实不变）；不修改旧基线标识/Commit/冻结事实，不改写其他基线快照正文；不新建竞争性基线版本。
- **`IMPLEMENTATION_STATUS.md`**：路径符合固定名；内容中 5 处旧布局路径改写为新路径；不改状态事实，不新增首屏摘要/`## 变更记录`（属于 72 个历史迁移文件之一，按默认不回填策略，需用户确认）。

---

## 4. 每阶段 `MANIFEST.md` 方案

### 4.1 新建 vs 复用规则

- **stage3-7**：复用现有 `DELIVERABLE_MANIFEST.md`，重命名为无版本号 `.project-execution/stages/2026-12-24_document-migration/MANIFEST.md` 并原地更新（L3 移动 + L2-DOC 内容维护）。保留 Manifest 中 DM-01～DM-19 历史条目与备注（已删除副本的历史说明由 Maintainer 维护；DM-01/02/08/09/11/12 的 12 处已删除 V1～V3 路径改为非路径文字），不新建第二份竞争 Manifest。
- **其他 10 个阶段（stage2-1、stage2-2、stage2-3、stage3、stage3-1～3-6）**：历史阶段当时没有 Manifest；本次不是“补造历史流程完成记录”，而是**迁移治理补建**（新建 `MANIFEST.md`，登记迁移后的实际产物、真实路径、版本与历史来源；标注 `Legacy / Origin`；不虚构审批/审查/验收事实）。每个目录独立一份，不合并到全局 Manifest；每份含阶段概览 + Manifest Version/Created At/Updated At + `## 变更记录`。
- 不创建空类型目录；每阶段目录只保留实际存在的子目录 + `MANIFEST.md`。
- **修订规则（15:51 规范）**：现存既有带 `_V1` 等后缀的历史文件保持原名、不批量改名、move-only 保留（含 `DM-18` 无版本号审查报告 move-only）；新建产物文件名不带版本号；从现在起同一产物只保留一份权威文档，修订直接原地更新同一文件、递增文档内 `Version`、追加固定 `## 变更记录`；不得新建版本副本；`ARCHIVED`/`Supersedes`/`Superseded By` 仅用于确实废弃的独立产物，不是每次修订必需。旧盘点/设计 V1～V4 共 8 个副本已由用户授权删除（仅作历史变更记录说明；其残留 13 处迁移注记与 Manifest 12 处路径按 §6.5 / §4.4 处置）。
- 若用户不批准补建历史 Manifest（详见 `DM-16` §3.4 决策项），替代方案是仅在 stage3-7 建 `MANIFEST.md` + `STAGES.md` 中说明历史阶段无 Manifest；但会偏离新版 skill “每阶段一份 Manifest”的目录规范，因此**推荐补建**。

### 4.2 历史阶段补建 Manifest 的最小字段

遵循 `templates/deliverable-manifest.md`，但历史证据不足的字段标 `UNKNOWN`（不编造）：

1. **阶段概览（面向人）**（首屏摘要等价）：本阶段目标、当前进度（如实写“历史阶段，2026-12-24 迁移规范化补建 Manifest”）、用户需要做什么、未决问题/风险。
2. **Manifest 元数据**：Project `crypt-exchange`、Stage / Sub-stage、Stage ID、Manifest Version `V1`、Maintainer、Created At `2026-12-24`（补建日期；原阶段创建时刻 `UNKNOWN`）、Updated At `2026-12-24`（精确时刻 `UNKNOWN`）。
3. **产物摘要表**：`Deliverable ID | Stage ID | Task ID | Artifact Type | Artifact Name | Relative Path | Owner Role | Version | Status`。
4. **产物详情/迁移补充字段**（可合并为表列或按产物小表）：`Purpose`（可由文档标题提炼）、`Legacy / Origin`（`LEGACY: docs/<原路径>`，原路径来自 `DM-06` 首次矩阵）、`Review Reference`/`Acceptance Reference`（有据可查才填；否则 `UNKNOWN` 或 `不适用`）、`Blockers / Notes`（说明迁移来源、状态证据缺失等）。
5. **迁移治理声明**：本 Manifest 为补建，不追溯性授予任何授权；历史产物状态见 §4.3 规则。
6. **版本与变更记录**：按 `templates/deliverable-manifest.md` 维护 `Manifest Version`（新建为 `V1`）、`Created At`、`Updated At`；文件名无版本号；后续修订原地更新同一 `MANIFEST.md`、递增 `Manifest Version`、更新 `Updated At` 与哈希，并在末尾 `## 变更记录` 追加条目（版本/日期/改了什么/为什么改/影响范围/审查批准状态）；不新建第二份 Manifest。

### 4.3 Deliverable ID 唯一性与状态口径

- **Deliverable ID**：stage3-7 保持 `DM-01`～`DM-19`（共 19 个，全局唯一，不重命名；可选 `DM-20` 未启用/未登记）；历史阶段采用不冲突的新标识：
  - stage2-1：`S21-01`；stage2-2：`S22-01`；stage2-3：`S23-01`～`S23-13`；
  - stage3：`S3-01`～`S3-06`；
  - stage3-1：`S31-01`～`S31-03`；
  - stage3-2：`S32-01`；stage3-3：`S33-01`；stage3-4：`S34-01`；stage3-5：`S35-01`；
  - stage3-6：`S36-01`～`S36-41`。
  合计 69 个历史阶段产物 ID + 19 个 stage3-7 DM ID（DM-01～DM-19；可选 DM-20 未启用，如启用再同步）不重复；`MANIFEST.md` 自身与 `STAGES.md` 不占 DM 编号（如需登记使用 `GOV-01`～`GOV-11` 治理基础设施条目）。
- **Status 口径（不擅自升级）**：
  - 列入 `BL-STAGE3-6-INTEGRATION-2026-12-24` 的 47 个迁移文件（stage3-6 41 + stage3 3 + 项目级 3）在所属阶段 Manifest 中登记 `BASELINED`，并引用基线 ID/基线记录作为证据；
  - 文档自身明确标记历史归档或被替代的现存历史文件（如 Stage 3.6 Engine/Review V1/V2、`*_ARCHIVED_*`、归档设计）按实际证据登记；`ARCHIVED` 为可选状态，不因每次修订强制使用；
  - 其余历史产物没有可核验生命周期证据，登记 `Status = UNKNOWN`，在 `Blockers / Notes` 写明“历史产物迁移登记；无 lifecycle 证据，待 Maintainer/用户确认（ARCHIVED 为可选废弃状态）”。**不标** `VERIFIED`/`ACCEPTED`/`BASELINED`（除已有正式基线依据的 47 个）。
- **Task ID**：能从文档头/内容核实的按原文填写；否则 `UNKNOWN（历史任务无记录）`。
- **Legacy / Origin**：全部 69 个迁移阶段文档填 `LEGACY: docs/<原路径>`（原路径取 `DM-06` 矩阵）；stage3-7 文件填 `无`（它们不是 docs legacy）；如关心旧 Manifest 名，在 Manifest 元数据/Notes 记录 `原文件名 DELIVERABLE_MANIFEST.md`。

### 4.4 stage3-7 `MANIFEST.md` 与原 `DELIVERABLE_MANIFEST.md` 的关系

- 重命名规则：文件系统移动 `.project-execution/stages/stage3/stage3-7/DELIVERABLE_MANIFEST.md` → `.project-execution/stages/2026-12-24_document-migration/MANIFEST.md`；同步更新 H1 与元数据（H1 从 `# DELIVERABLE_MANIFEST.md — ...` 改为 `# MANIFEST.md — Stage 3.7 文档迁移任务 Deliverable Manifest`）。
- 内容规则：
  - 完整保留 `DM-01`～`DM-19` 全部表行与详情；不删除任何历史行；历史 `Supersedes`/`Superseded By` 作为历史字段保留（按 15:51 规范非每次修订必需，不作为新建副本依据）；
  - **B-02 已删除副本路径规则（Manifest 12 处）**：`DM-01`/`DM-02`/`DM-08`/`DM-09`/`DM-11`/`DM-12` 对应摘要表 6 行（L26/L27/L33/L34/L36/L37）与详情 `Relative Path` 6 行（L57/L82/L232/L257/L307/L332），共 12 处路径 token 指向已按用户授权删除的 V1/V2/V3 盘点/设计副本；L3 更新时必须把 12 处全部替换为非路径文字（不得保留 `.project-execution/...` token 或已删除文件名路径），统一为 `已删除（原 V1/V2/V3 副本，2026-12-24 用户授权删除并合并至当前权威文件；见 ## 变更记录）`（按行分别标注 V1/V2/V3），`Status` 保留历史 `ARCHIVED` 不变；这 12 处计入 Manifest 38 处旧布局路径处理（其余 26 处按 §3.4 前缀映射改到新布局），删除副本不产生任何新的相对路径；
  - 更新其余每条 `Relative Path` 为新布局实际路径（含 `DM-16`～`DM-19` 与当前 13 个 stage3-7 文件）；维护 `Status`（仅按实际证据，设计不代为宣称；`DM-16`/`DM-17` 当前 `UNDER_REVIEW`）；`DM-16`/`DM-17` 的 `Version` 同步为 `V7`；
  - **N-01 标签对齐（Maintainer L2-DOC）**：详情 L430/L455 的 `Artifact Name` 仍写“V4”，应与摘要表统一为当前单文件权威名称（文档迁移盘点清单 / 文档迁移设计（新规范布局适配）），不改变路径/版本事实；
  - 补齐 `Manifest Version`/`Created At`/`Updated At`（无法确认精确时刻 `UNKNOWN`）；保留“阶段概览”；后续修订原地更新 `Manifest Version`/`Updated At`/哈希并在 `## 变更记录` 追加条目；`## 变更记录` 须记录 2026-12-24 用户授权删除 V1～V4 副本及本 12 处路径文字化；
  - 新增 **治理基础设施登记表**：`GOV-01` `.project-execution/project-management/STAGES.md`；`GOV-02`～`GOV-11` 十个历史阶段 `MANIFEST.md`（状态从 `NOT_CREATED` 到 `IN_PROGRESS`/`VERIFIED`），确保新文件创建前有登记；`MANIFEST.md` 末尾增加 `## 变更记录`；
  - 在 Notes/历史说明中记录：原文件 `DELIVERABLE_MANIFEST.md` 于 2026-12-24 目录规范化重命名为 `MANIFEST.md`，全部 DM 记录保留，旧路径记录见 `DM-06`/`DM-16`；已删除 V1～V4 副本 12 处路径已文字化。
- **不静默丢失**：默认方案通过“重命名 + 全量 DM 记录保留 + `DM-06`/`STAGES.md`/Git 备份记录旧路径”保留历史；**不删除**旧记录（已删除 V1～V4 的 12 处路径按 B-02 改为非路径文字，保留删除事实说明）。若用户要求逐字冻结原始 529 行快照（避免任何字节改动），可选方案：在 `retrospective/` 创建无版本号 `STAGE3-7_RETROSPECTIVE_LEGACY_DELIVERABLE_MANIFEST.md`（`Status=ARCHIVED` 可选，`Legacy/Origin=LEGACY .project-execution/stages/stage3/stage3-7/DELIVERABLE_MANIFEST.md`），需先登记 `DM-20`；该方案新增 1 文件，需用户确认，默认不启用。
- 现存历史治理文档（review V1～V3、`DM-18` 审查报告、decisions、baseline、implementation stub）中作为旧路径提及的部分属于历史证据白名单（不在自动改写集），不被静默删除；旧盘点/设计 V1～V4 已删除，不在 Manifest 保留活动路径 token。

### 4.5 登记与创建顺序

1. Maintainer 在 L2-DOC 范围内更新 stage3-7 Manifest 治理基础设施登记表（`GOV-01`～`GOV-11`，`NOT_CREATED`）；
2. L3 移动/重命名完成后创建 10 个 `MANIFEST.md` 与 `STAGES.md`；
3. 创建后更新状态（`IN_PROGRESS` → 完整性验证后 `VERIFIED`），填写 `Manifest Version`/`Created At`/`Updated At` 与 `## 变更记录`；不把未验证状态写成 `VERIFIED`/`ACCEPTED`。
4. `DM-05`/`DM-06` 仍按现有 Manifest 状态 `IN_PROGRESS` 维护；在 L3 完成时原地修订为文档内 Version V2、追加首屏摘要 + `## 变更记录`，同步 Manifest 的 `Version`/`Updated At`/哈希；最终状态由 Maintainer 验证后更新。

---

## 5. 首屏摘要策略

### 5.1 必须含首屏摘要与 `## 变更记录` 的新建/修订治理文档

以下文档必须在开头提供「首屏摘要（面向人）」（一句话结论/当前状态/需要你做什么/3–5 要点/未决问题与风险），并按模板要求包含固定 `## 变更记录`（版本/日期/改了什么/为什么改/影响范围/审查批准状态）；Manifest 使用模板要求的「阶段概览（面向人）」（等价首屏信息）+ `Manifest Version`/`Created At`/`Updated At` + `## 变更记录`：

- `DM-16`、`DM-17`（无版本号单文件，已含首屏摘要与 `## 变更记录`；本轮原地修订为 Version V7，状态 `UNDER_REVIEW`）；
- `DM-18` 独立审查报告（已由 Reviewer 创建，无版本号文件名，196 行，结论 FAIL；含首屏摘要 + `## 变更记录`；V7 修订后由 Reviewer 做增量复审）、`DM-19` L3 授权 Decision Record（待创建；无版本号文件名，创建时含首屏摘要 + `## 变更记录`）；
- 最终化的 `DM-05` 实施报告、修订后的 `DM-06` 迁移基线变更记录（既有 `_V1.md` 文件名保持原名、Version V2、首屏摘要 + `## 变更记录`）；
- `project-management/STAGES.md`（首屏摘要 + `## 变更记录` + 索引表）；
- 10 个历史阶段补建的 `MANIFEST.md` 与 stage3-7 `MANIFEST.md`（无版本号；阶段概览 + Manifest Version/Updated At + `## 变更记录`）；
- `project-management/BASELINE.md` 当前索引原地更新时增加首屏摘要 + `## 变更记录`（保留原基线 ID/Commit/Freeze 与历史条目事实）。

### 5.2 历史文档默认不回填（需用户确认的例外）

- **默认建议**：不对 72 个原 `docs/` 迁移文件（含 47 个正式基线文件）以及现存历史治理文件（review V1～V3、decisions、baseline、implementation stub）回填首屏摘要或 `## 变更记录`（`DM-18` 审查报告创建时已自带首屏摘要/变更记录）。理由：
  1. 这些文档已被 V3 迁移过一次，内容和哈希是历史证据/基线追溯的一部分；再次插入首屏摘要会改变字节/行号，扩大差异面、增加损坏历史证据风险；
  2. 新版 skill 约束的是新增产物和当前治理文档；历史文档默认保持 legacy/archive 状态，不强制改版；
  3. 现存带 `_V1` 等后缀的历史文件是历史决策链证据，回填会造成“后来改写”的假象；旧盘点/设计 V1～V4 已删除，不再存在回填对象。
- **影响**：80 个历史文件（85 个文件中除 4 个首屏摘要文件—本盘点/本设计/`DM-15`/`DM-18`—与 1 个 Manifest 阶段概览外的其余文件）阅读时需要依赖 Manifest 的阶段概览/索引导航；新读者直接打开旧文档时没有首屏摘要/变更记录。缓解：在 `STAGES.md`/各阶段 `MANIFEST.md` 阶段概览中提供当前状态与读路径指引。
- **备选方案**：
  - A. 仅对当前活跃设计文档（`STAGE3_DESIGN_ACCOUNT_LEDGER_ARCHITECTURE_V1.md`、`STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、`STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`，4 个 Stage 级现行契约）回填首屏摘要 + `## 变更记录`；会改变这 4 个基线/权威文档的哈希与行号（需同步 `DM-06` 矩阵、Manifest Version/Updated At 与例外授权）。
  - B. 作为独立后续任务为全部历史文档加统一顶部首屏摘要/变更记录（需单独设计与 L3 授权，不在本次目录规范化内混做）。
- **结论**：采用默认“不回填”；该项在批准设计时由用户确认或选择备选 A/B。

---

## 6. 引用改写方案（第二次改写）

### 6.1 当前引用盘点（15:51 清理后实际只读统计）

- **统计范围**：写入本 V7 修订前只读核验当前 `.project-execution/` 85 个文件（72 个原 `docs/` 迁移文件 + 13 个 stage3-7 文件）+ 根 `AGENTS.md`/`CHANGELOG.md`；`git status --porcelain --untracked-files=all` 为 `72 D + 2 M + 85 ??`。旧盘点/设计 V1～V4 共 8 个副本已删除，不计入统计；`DM-18` 审查报告已存在（196 行，FAIL），计入历史审查证据。
- **旧布局路径引用**：正则 `\.project-execution/stages/(?:stage2|stage3)(?:/|[^A-Za-z0-9_-])`，当前共 **1351 次 / 78 文件**（含两份当前治理文档自身 **201 次 / 2 文件**写入前快照：`DM-16` 84、`DM-17` 117）：
  - **活跃改写 684 次 / 65 文件**：62 个活跃迁移/项目级文件 **630 次**（59 个活跃 stage 文档 + 3 个项目级；另 8 个迁移 stage 文档与 `DM-05` 占位共 9 文件为 0 引用；其中 13 个带迁移注记的活跃文件在通用前缀映射外另需 13 处迁移注记目标替换——见 §6.5）、`DELIVERABLE_MANIFEST.md` **38 次**（26 次前缀映射 + 12 次已删除 V1～V3 副本路径改非路径文字，见 §4.4）、`AGENTS.md` 9 行 14 次 / `CHANGELOG.md` 1 行 2 次 = 16 次。合计 672 次前缀映射 + 12 次非路径文字化 = 684 次旧布局引用处置。
  - **历史证据白名单 447 次 / 10 文件**：7 个现存 stage3-7 历史治理文件 **64 次**（review V1/V2/V3 9+16+15=40 + decisions SCOPE/RULING/EXECUTION/SKILL_UPDATE 5+8+6+5=24）+ `DM-06` 首次迁移矩阵 **312 次** + `STAGE3-6_BASELINE_INTEGRATION_V1.md` **18 次** + `STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` **53 次**。
  - **独立审查 `DM-18` 证据 19 次 / 1 文件**：`STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md`（move-only；审查报告内引用旧路径/旧副本作为证据，验收放行，不自动改写）。
  - **当前治理文档自身映射/证据引用 201 次 / 2 文件**（写入前快照；随文档编辑动态变化）：属于映射/白名单/历史说明，L3 只移动、不自动改写；验收按文件名白名单放行（修订后数量会变化，不进入 684 改写计数，也不进入稳定断言）。
  - 72 个迁移文件内合计 64 文件 / 701 次（活跃 62/630 + 历史快照 2/71；8 个 0 引用）；stage3-7 13 文件内 12 文件 / 634 次（Manifest 38、`DM-06` 312、7 历史治理 64、当前盘点/设计 201、`DM-18` 19、`DM-05` 0）；根配置 16 次。
  - **不含两份当前治理文档的稳定基线**：**1150 次 / 76 文件** = 活跃 684/65 + 历史白名单 447/10 + `DM-18` 审查证据 19/1。
- **旧 `docs/` 历史白名单**：非 stage3-7 文件 **46 文件 / 240 次**（与 V3 白名单 `216+24=240` 一致）；stage3-7 历史文件 **712 次 / 9 文件** + `DM-18` 审查证据 **11 次 / 1 文件** + 当前治理文档自身 **47 次 / 2 文件**（写入前快照：盘点 11、设计 36）= 770 次 / 12 文件；不含两当前治理文档的稳定基线 963 次 / 56 文件（240/46 + 712/9 + 11/1）；仓库内 `.project-execution/` 之外 `docs/` 字面引用 = 0。
- **其他事实**：绝对旧布局路径 0 次；Markdown 链接指向 `.project-execution` 0 次；旧布局引用位于 fenced code block 者 **11 处**（全部为本文件 §6.3 `PREFIX_MAP` 脚本示例中的 11 个旧前缀定义，属映射示例，不参与改写；除该脚本示例外 0 处）；`DELIVERABLE_MANIFEST.md` 字面提及仍仅在 stage3-7 历史/治理文档内；无生产/测试代码引用。
- **基线/快照判定**：`BASELINE.md` 为项目级当前索引（原地更新）；`STAGE3-6_BASELINE_INTEGRATION_V1.md` 为验收时点基线快照（move-only）；`STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` 为 Stage 3.6 历史治理快照（move-only）；均按“基线记录是快照、不锁定/不改写旧基线记录”规则处理。

### 6.2 文件分类与处理结论

| 类别 | 文件/数量 | 旧布局引用 | 处理规则 | 是否改写 |
|---|---|---|---|---|
| A1. 72 个迁移文件中的活跃文档 | 62 文件（59 个活跃 stage 文档 + 3 个项目级） | 630 | 按 §6.3 前缀映射改为新布局；其中 13 个带迁移注记的活跃 stage 文档（12 个 stage2-3 + 1 个 stage3-6，见 §6.5）须先做迁移注记目标替换（已删除 V3 设计 → 现行权威无版本号设计 §3.2，每文件 1 处），再做前缀映射；`docs/` token 与 SHA/mtime/行号保持不动；`BASELINE.md` 另加首屏摘要 + `## 变更记录` | **全部改写（13 个含迁移注记特殊替换）** |
| A3. 迁移文件中 0 旧布局引用 | 8 个迁移 stage 文档 | 0 | 仅移动，字节不变 | **不改写（move-only）** |
| B. 根配置 | `AGENTS.md` 9 行、`CHANGELOG.md` 1 行 | 16 | 仅改旧布局路径 token；不改语义/措辞/其他内容 | **全部改写** |
| C. stage3-7 活跃治理 | `DELIVERABLE_MANIFEST.md` | 38 | 重命名为无版本号 `MANIFEST.md` 并按新布局处理：26 处前缀改新布局 + DM-01/02/08/09/11/12 的 12 处已删除 V1～V3 副本路径改为非路径文字（§4.4）；保留 Manifest 中 DM 历史条目/备注；同步 Manifest Version/Updated At/哈希并加 `## 变更记录` | **改写（手工/受控）** |
| D. stage3-7 待完成文档 | `DM-05`（3 行占位）、`DM-06`（414 行初稿） | 0 / 312 | 既有 `_V1.md` 文件名保持原名，原地修订为文档内 Version V2 + 首屏摘要 + `## 变更记录`：`DM-05` 重写为最终报告；`DM-06` 保留首次迁移矩阵/白名单（312 次旧布局路径留在历史段落），新增 §9 二次迁移章节（新布局，记录 13 处迁移注记特殊替换与 Manifest 12 处路径文字化） | **重写/受控修订** |
| E1. stage3-7 现存历史治理记录 | 7 个文件：review V1/V2/V3、decisions SCOPE/RULING/EXECUTION/SKILL_UPDATE（DM-04/07/14/15） | 64 | 保持原名（既有 `_V1` 等后缀不批量改名）；仅移动；内容/哈希不变；旧布局路径作为历史证据白名单 | **不改写（move-only）** |
| E2. Stage 3.6 历史快照 | 2 文件：Stage 3.6 基线记录、Retrospective Manifest | 18 / 53 | 仅移动；内容/哈希不变；旧基线/历史记录保持快照、不改写正文；旧布局路径入白名单 | **不改写（move-only）** |
| F. 当前治理文档与历史审查 | 当前无版本号盘点/设计（2 文件，文档 Version V7，动态）；`DM-18` 审查报告（已创建，文档 Version V1）；未来 `DM-19`（无版本号）、10 个 `MANIFEST.md`、`STAGES.md` | 当前文档 201（写入前快照）+ `DM-18` 19 | 当前盘点/设计按原文件移动、不自动改写（动态计数不入断言）；`DM-18` move-only、旧布局引用 19 入白名单；`DM-19`/新文档按无版本号规范命名并含首屏摘要 + `## 变更记录`；Manifest 用 Manifest Version/Updated At；旧布局仅作映射表“旧路径”列 | L3 仅移动 / 新建 |
| G. 历史 `docs/` 白名单 | 46 个非 stage3-7 文件 240 次；stage3-7 历史文件 712 次/9 文件；`DM-18` 11 次/1 文件；当前文档自身 47 次/2 文件（写入前快照） | 0 旧布局（仅 `docs/`） | 原样保留，不重写、不删除；仅保持 V3 白名单口径 | **不改写** |

> 机械改写集合（A1+B+C）：**62 + 2 + 1 = 65 个已有文件 / 630 + 16 + 38 = 684 次旧布局路径**（672 次前缀映射 = A1 630 + B 16 + Manifest 26；12 次 Manifest 已删除副本路径改非路径文字；A1 中 13 个文件的 13 处迁移注记目标替换单列，不改旧布局引用计数）；其中 3 个项目级文件路径本身不变，仅改正文引用；`BASELINE.md` 额外加首屏摘要/`## 变更记录`；`DELIVERABLE_MANIFEST.md` 额外改名重写。历史证据白名单 10 文件 / 447 次（E1 64 + `DM-06` 312 + E2 71）另加 `DM-18` 19/1；A3 8 文件无旧布局引用、仅移动；E 类/快照与 `DM-06` 首次部分不参与自动改写。注意：72 个迁移文件 = A1 62 + A3 8 + E2 2（共 72）；E2 的 2 个文件即其中历史快照，不与 A1/A3 重复计数。旧盘点/设计 V1～V4 共 8 个副本已删除，不再出现在映射/白名单计数；对应 13 个迁移注记与 Manifest 12 处死引用按 §6.5 / §4.4 处置。

### 6.3 改写算法（单次、长度降序、边界安全）

L3 实施时在 `/tmp` 运行一次性脚本（不在仓库内落脚本），仅对 A1+B 类及 Manifest 受控执行；本代码块中 `PREFIX_MAP` 的 11 个旧前缀字面量是当前治理文档仅有的 11 处 fenced code block 旧布局引用（映射示例，不参与改写）：

```python
import re
PREFIX_MAP = {
    ".project-execution/stages/stage3/stage3-7/": ".project-execution/stages/2026-12-24_document-migration/",
    ".project-execution/stages/stage3/stage3-6/": ".project-execution/stages/2026-12-22_stage3-6-recovery-integration/",
    ".project-execution/stages/stage3/stage3-5/": ".project-execution/stages/2026-12-19_stage3-5-funded-order-settlement/",
    ".project-execution/stages/stage3/stage3-4/": ".project-execution/stages/2026-12-19_stage3-4-reservation/",
    ".project-execution/stages/stage3/stage3-3/": ".project-execution/stages/2026-12-19_stage3-3-journal-ledger/",
    ".project-execution/stages/stage3/stage3-2/": ".project-execution/stages/2026-12-19_stage3-2-account-asset-balance/",
    ".project-execution/stages/stage3/stage3-1/": ".project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/",
    ".project-execution/stages/stage3/": ".project-execution/stages/2026-12-17_stage3-account-ledger-architecture/",
    ".project-execution/stages/stage2/stage2-3/": ".project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/",
    ".project-execution/stages/stage2/stage2-2/": ".project-execution/stages/2026-12-16_stage2-2-order-event-model/",
    ".project-execution/stages/stage2/stage2-1/": ".project-execution/stages/2026-12-16_stage2-1-order-event-persistence/",
}
keys = sorted(PREFIX_MAP, key=len, reverse=True)
RX = re.compile("|".join(re.escape(k) for k in keys))
def rewrite(text: str) -> str:
    return RX.sub(lambda m: PREFIX_MAP[m.group(0)], text)  # 单次替换
```

规则与断言：
1. 只匹配带尾斜杠的旧目录前缀；匹配结果只替换目录段，保留后续子目录/文件名/通配符/目录尾斜杠；本代码块中 `PREFIX_MAP` 的 11 个旧前缀字面量属映射示例，是当前治理文档中仅有的 11 处 fenced code block 旧布局引用，不参与改写。
2. 长度降序保证 `stage3/stage3-6/` 先于 `stage3/`，`stage2/stage2-3/` 等互不干扰；单次 `re.sub` 禁止循环 `.replace`，避免二次替换；
3. 正则只匹配 `.project-execution/stages/...`，天然不会触碰 `docs/...` 白名单、SHA-256/64-hex、mtime/时间值、行号；保持原换行符与行尾空白；
4. 文件选择严格白名单：只对 A1 类 62 个活跃迁移/项目级文件 + B 类 2 个根文件（共 64 文件）执行；A1 中 13 个带迁移注记的活跃文件须在执行本脚本前先按 §6.5 做 13 处注记目标替换（每文件 1 处；替换后仍由同一前缀映射改目录前缀）；Manifest 另按 §4.4 受控流程人工更新（26 处前缀映射 + 12 处已删除副本路径改非路径文字）；A3、E1、E2 历史快照/move-only 文件、当前盘点/设计文档、`DM-06` 首次矩阵区段、`DM-18`/`DM-19` 不运行此脚本；
5. 输出替换日志（文件、替换次数）写入 `DM-05`；替换前断言每个待改文件有记录的替换次数等于实际替换数（A1 类合计 630 + B 类 16 = 646 次前缀替换；Manifest 人工更新另计 26 次前缀替换 + 12 次非路径文字化 = 38 处旧布局路径处置；三者合计 684；§6.5 的 13 文件 × 2 token 特殊替换单独记录）；
6. 替换后断言活跃文件无 `.project-execution/.project-execution`、`docs/docs`、`2026-.../stage3` 或旧布局残留；断言活跃文件（非 `allow_base`）不含已删除副本文件名路径（V1～V4）且 13 个迁移注记均指向 `2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` §3.2；若出现未预期差异立即停止，不得手工放宽期望。

### 6.4 `AGENTS.md` 与 `CHANGELOG.md` 具体清单

- **`AGENTS.md`（9 行 / 14 次）**：L7（4 处 Stage 3 设计/测试路径）、L111～L116（6 处）、L127（1 处）、L202（3 处）。全部按 §3.4 前缀映射改到新目录；同行 `project-management/IMPLEMENTATION_STATUS.md`、`architecture/ARCHITECTURE_DECISIONS.md` 路径不变；不改任何其他文字/状态描述。
- **`CHANGELOG.md`（L44，1 行 2 次）**：`STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md` 与 `STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` 两处路径前缀改为 `2026-12-22_stage3-6-recovery-integration/...`；不改该条历史语义或其他条目。
- 改写后 `grep -n 'docs/' AGENTS.md CHANGELOG.md` 必须为空；`grep -n '\.project-execution/stages/stage[23]/'` 必须为空。

### 6.5 迁移注记中的路径与已删除 V3 设计引用（B-02 可执行规则）

- 背景：13 个活跃迁移文件（12 个 stage2-3 文档 + 1 个 stage3-6 `STAGE3-6_TEST_REPORT_MANAGEMENT_PLANNER_V1.md`）的迁移注记仍指向已删除的 V3 设计副本（例如 `STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_1_DOMAIN_APPLY_V1.md:388`、`STAGE3-6_TEST_REPORT_MANAGEMENT_PLANNER_V1.md:163`）。只做 §3.4 前缀映射会得到指向已删除文件的死路径，必须做注记目标替换。
- 受影响的 13 个文件及 L3 前行号（每文件 1 处，原文均为 `旧→新路径映射见 `.project-execution/stages/stage3/stage3-7/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V3.md` §4 与 `DM-06`。`）：
  1. `stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_1_DOMAIN_APPLY_V1.md:388`
  2. `stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_2_ORDER_EXECUTION_V1.md:361`
  3. `stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_3_WAL_V1.md:301`
  4. `stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_4_ENGINE_PERSISTENCE_V1.md:234`
  5. `stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_5_SNAPSHOT_RECOVERY_V1.md:400`
  6. `stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_6_A_TEST_INFRASTRUCTURE_V1.md:236`
  7. `stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_6_B_WAL_CRASH_RECOVERY_V1.md:232`
  8. `stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_6_C_SNAPSHOT_CRASH_RECOVERY_V1.md:258`
  9. `stage2/stage2-3/test-plans/STAGE2-3_TEST_PLAN_PHASE2_3_6_C_SNAPSHOT_RECOVERY_V1.md:516`
  10. `stage2/stage2-3/review-reports/STAGE2-3_IMPLEMENTATION_REVIEW_PHASE2_3_3_WAL_AUDIT_V1.md:206`
  11. `stage2/stage2-3/review-reports/STAGE2-3_IMPLEMENTATION_REVIEW_PHASE2_3_4_ENGINE_PERSISTENCE_AUDIT_V1.md:193`
  12. `stage2/stage2-3/review-reports/STAGE2-3_IMPLEMENTATION_REVIEW_PHASE2_3_5_SNAPSHOT_RECOVERY_AUDIT_V1.md:210`
  13. `stage3/stage3-6/test-reports/STAGE3-6_TEST_REPORT_MANAGEMENT_PLANNER_V1.md:163`
- **可执行替换规则（仅这 13 个文件，且仅在对应迁移注记句内）**：
  1. 将注记中的文件名 `STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V3.md` 精确替换为 `STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md`（现行权威无版本号设计，每文件 1 处）；
  2. 将同一句中的 `§4` 精确替换为 `§3.2`（现行设计的逐文件映射章节，每文件 1 处；仅匹配含 `旧→新路径映射见` 的该行）；
  3. 再按 §6.3 通用前缀映射把目录前缀 `.project-execution/stages/stage3/stage3-7/` 改为 `.project-execution/stages/2026-12-24_document-migration/`，得到 `旧→新路径映射见 `.project-execution/stages/2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` §3.2 与 `DM-06`。`；该路径在 L3 后真实存在、§3.2 即现行映射表；
  4. 不改注记中“保留旧 `docs/` 路径”的历史说明，不改其他正文/行号/哈希值；原 V3 已删除事实记录在 `DM-06`/`DM-16`/`DM-17` `## 变更记录` 与 Manifest 说明中。
- **计数与校验影响**：13 个文件的旧布局引用仍各计 1 次（共 13 次，已含在 A1 630 与活跃 684 内）；额外内容变更为 13 文件 × 2 个 token 替换（文件名、§ 编号），不改变 684/65 计数；该替换不是纯前缀改写，故 §9.5 反向映射把这 13 个文件单列（先反向前缀再反向文件名/§ 编号，或按预期新句断言），不从“纯路径改写 50 文件”组中做逐字节可逆断言；`DM-06` §9 的差异分类记为 `REFERENCE_REWRITE` 并在备注注明 `migration_note_target_update`，须纳入 `DM-19` 授权范围并在 `DM-05` 记录替换日志。
- 历史快照（Stage 3.6 基线记录 §5、Retrospective Manifest §16）、`DM-18` 审查报告与 `DM-06` 首次矩阵中的旧路径/旧副本引用保持原文（白名单历史证据），不套用本节规则、不追加章节；注记引用的 `DM-06` 标识不变；当前映射在 `DM-06` §9 与 `DM-16`/`DM-17` 中表达，不篡改旧注记历史语义。

### 6.6 `DELIVERABLE_MANIFEST.md` 引用

- 活跃/新文档一律使用无版本号 `MANIFEST.md`；`DM-05`/`DM-06` 新内容、`STAGES.md`、各 `MANIFEST.md` 不引用旧文件名（除历史说明/映射表）；Manifest 自身按 §4.4 将 12 处已删除 V1～V3 副本路径改为非路径文字。
- 历史治理记录（`DM-18` 审查报告、review V1～V3、decisions 等，白名单文件 E1/E2 及 `DM-06` 首次部分）中的旧文件名提及作为历史证据保留，不改写；其中属于路径 token 的旧布局引用也在 E1/E2/`DM-18` 白名单。旧盘点/设计 V1～V4 已删除，不在活跃文档/Manifest 保留活动路径 token。

## 7. 原地修订、基线与历史证据处理

> 15:51 规范要点：文件名不带版本号（新建产物）；既往带 `_V1` 等后缀的文档保持原名、不批量改名；同一产物只保留一份权威文档，修订原地更新同一文件 + 递增文档内 `Version` + 追加固定 `## 变更记录`；评审/验收/基线后的文档均允许原地修订（小修无需重审，实质修改仅变更点增量复审）；基线记录保存验收时点的版本/路径/哈希快照，**不锁定文档正文**；旧基线记录保持不变（历史快照），重要变更可追加新基线记录；旧盘点/设计 V1～V4 共 8 个副本已由用户授权删除，仅作历史变更记录说明。

### 7.1 当前两份无版本号单文件（`DM-16`/`DM-17`）——本轮原地修订为 Version V7

- 文件名保持无版本号单文件：`STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md` 与 `STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md`；按 15:51 规范文件名不包含版本号，版本仅记录在文档元数据 `Version` 与 `## 变更记录` 中；不新建任何版本副本。
- 按 15:51 规范在文档内递增 `Version`：由 `V6` → `V7`；保留既有 V4/V5/V6 `## 变更记录` 行并追加 V7 关闭 `DM-18` FAIL 记录（版本/日期/改了什么/为什么改/影响范围/审查批准状态）。
- 文档头状态由 `IN_PROGRESS` 对齐为 `UNDER_REVIEW`（与 Manifest 当前状态一致；N-01）；Manifest 详情 `Artifact Name` 的 V4 标签与 `Version`/`Updated At`/哈希由 Maintainer 在 L2-DOC 维护时同步统一（本轮不修改 Manifest/`DM-18`）。
- 本设计阶段仅原地修改这两个文件；不修改 Manifest、`DM-15`、`DM-18`、其他文件；Manifest 中 `DM-16`/`DM-17` 的 `Version`/`Updated At`/哈希由 Maintainer 在 L2-DOC 维护时同步为 V7/2026-12-24（设计阶段不改 Manifest）。
- 旧盘点/设计 V1～V4 共 8 个副本（盘点 V1～V4 与设计 V1～V4）已于 2026-12-24 经用户授权从仓库删除（/tmp 有备份）；不再作为现存文件、映射对象或白名单计数；其残留的 13 处迁移注记与 Manifest 12 处路径按 §6.5 / §4.4 处置。

### 7.2 `DM-06`（414 行初稿）——既有 `_V1.md` 文件名保持原名，原地修订为文档内 Version V2

- 规则依据：最新 `references/artifact-naming.md`：既往已存在的带 `_V1` 后缀文件保持原名、不批量改名；新产物不带版本号；§5 要求同一逻辑产物原地修订、递增文档内 `Version` 并追加 `## 变更记录`，不新建副本。`DM-06` 文件名 `STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md` 保持原名，文档内 `Version` 由 `V1` 递增为 `V2`，同步更新 Manifest 的 `Version`/`Updated At`/哈希（设计阶段不改 Manifest）。
- 必须保留（不改写/不丢失）：
  - `Baseline ID` `BL-STAGE3-6-INTEGRATION-2026-12-24`、Freeze Time 2026-12-24、Base Commit `dde668f5dc97990a0eec374cf320f4d44f5cf556`、Baseline Commit `62de503`、原批准方案/授权例外（`DR-DOC-MIG-2026-12-24-001/002/003` 与 `DM-14` 历史依据）；
  - 现有 §3 72 行首次迁移矩阵（旧 `docs/` → 旧布局路径 + 迁移前/后 SHA-256 + 差异分类 + BASELINED 标记）完整保留为历史证据（312 处旧布局路径留在历史段落，入白名单）；
  - 现有 §4 历史证据白名单（149 行 / 222 次 + §12.2 18 行/24 次）与 §5 的 59 行度量证据对账表完整保留；不重算/不替换历史 SHA/mtime；不把旧布局路径静默改写为“当时就是新布局”。
- 必须新增/更新：
  1. 顶部新增「首屏摘要（面向人）」与修正元数据（关联 `DM-15`、`DM-16`、`DM-17`、`DM-19`/L3 授权；`Version：V2`，说明本记录覆盖两次迁移阶段）；
  2. 新增 `§9. 第二次迁移（目录规范化）记录`（Migration ID `MIG-DOC-2026-12-24-002`；Baseline Change ID `BL-MIG-DOC-2026-12-24-002`；日期 2026-12-24；授权依据 `DM-19`；范围为本次 83 个阶段文件（69 个迁移阶段文件 + 14 个 L3 前 stage3-7 文件 = 12 个既有 + DM-18 已创建 + DM-19）移动到新布局 + 1 个 Manifest 重命名 + 10 个 Manifest/STAGES 新建 + 活跃引用再改写 684 次（672 次前缀映射 + 12 次 Manifest 非路径文字化；另 13 个文件迁移注记目标替换）+ `BASELINE.md` 当前索引更新；旧布局→新布局逐项映射指向 `DM-16` §2 / `DM-17` §3.2；给出本轮改动/移动文件的迁移前/后 SHA-256 矩阵与差异分类 `DIRECTORY_MOVE_ONLY` / `REFERENCE_REWRITE`（含 `migration_note_target_update` 备注）/ `HISTORICAL_SNAPSHOT_MOVE_ONLY` / `MANIFEST_RENAME` / `NEW_GOVERNANCE`；注明 3 个项目级固定文档路径不变但内容引用改写；注明 Stage 3.6 基线快照与 Retrospective Manifest 按历史快照 move-only；说明旧 V1～V4 已删除且 13 处迁移注记/Manifest 12 处路径已按 B-02 处置，不把新路径写成原基线冻结时事实）；
  3. 新增 `## 变更记录` 章节（按固定表列追加 V1 初稿 → V2 本次完成/修订记录：版本、日期、改了什么、为什么改、影响范围、审查/批准状态；审查/批准状态写“待 `DM-18` 审查/用户批准”）；
  4. 新增“最终验证结果摘要”章节（由 L3 实际命令输出填充，不预填）；
  5. 原有 §1/§2/§6/§7/§8 的表述更新对齐（如“原 Manifest 文件名为 DELIVERABLE_MANIFEST.md”历史说明），但不删除首次迁移事实。
- 保持 `Baseline ID` 与“原基线继续有效”声明；本 `DM-06` 是迁移基线变更记录，不是把旧基线记录改成当前布局。

### 7.3 `DM-05`（3 行占位）——既有 `_V1.md` 文件名保持原名，原地完成，文档内 Version V1 → V2

- 现状：3 行、183 字节，首行 `PROVISIONAL — implementation report content is being finalized after §8 verification; path is pre-registered as DM-05.`。
- 规则：按最新 `artifact-naming.md`，文件名 `STAGE3-7_IMPLEMENTATION_REPORT_DOCUMENT_MIGRATION_V1.md` 为既有 `_V1` 文件、保持原名；在同一文件原地替换占位为最终实施报告，文档内 `Version` 由 V1 递增为 V2，追加首屏摘要 + `## 变更记录`（V1 占位 → V2 最终报告），并同步 Manifest `Version`/`Updated At`/哈希；不新建副本、不改文件名。
- 内容需包含：首屏摘要、两次迁移概述、执行命令/退出码、移动与改写清单（含活跃 684/历史白名单 447/当前文档动态（V7 前快照 201）/`DM-18` 19 统计及最终实际数、13 处迁移注记目标替换与 Manifest 12 处路径文字化）、验证输出、失败/未覆盖项（如外部引用 `UNKNOWN`）、备份清理；保留历史说明“2026-12-24 中断前为 3 行 PROVISIONAL 占位；后续续作”。
- 不修改 Manifest 为本设计阶段；`DM-05`/`DM-06` 状态更新由 Maintainer 在 L3 后按实际验证结果执行（本设计不把它们标为 `VERIFIED`/`ACCEPTED`）。

### 7.4 基线文件、项目索引与 Retrospective Manifest（按最新“基线是快照”规则）

| 文件 | 性质判定 | L3 处理规则（原地修订或 move-only） | 历史保持与依据 |
|---|---|---|---|
| `.project-execution/project-management/BASELINE.md` | **项目级当前基线索引**（非冻结快照；`output-directory-structure.md` 定义其为当前指针/索引） | **原地更新 + `## 变更记录`**：更新 §1/§2/§4 中 11 处旧布局路径为新目录实际路径；开头增加「首屏摘要（面向人）」；末尾追加固定 `## 变更记录`，记录 15:35/15:51 规范对齐与二次目录规范化（Migration ID `MIG-DOC-2026-12-24-002`、Baseline Change ID `BL-MIG-DOC-2026-12-24-002`，指向 `DM-06` §9/`DM-16`）；**不修改** Baseline ID `BL-STAGE3-6-INTEGRATION-2026-12-24`、Freeze Time、Base Commit `dde668f5…`、Baseline Commit `62de503`、原 §2 条目事实与历史 `docs/` 白名单 token | 索引原地更新符合“当前索引”职责；原基线事实与历史章节不被删除/改写；旧布局路径改到新实际位置仅用于索引导航，旧路径留在 `DM-06`/历史快照/白名单 |
| `.project-execution/stages/stage3-6/baseline/STAGE3-6_BASELINE_INTEGRATION_V1.md` | **Stage 3.6 验收时点基线记录（历史快照）** | **move-only 保留，不改写正文**：当前 50 行含原快照 §1～§4（42 行初稿事实）及中断前 V3 执行已写入的 §5 迁移记录；原样保留为历史快照（包括 §5 现状），**不重写原快照事实、不改路径引用、不追加 §6、不添加首屏摘要/变更记录**；其 18 处旧布局引用作为历史快照白名单保留。物理路径移动到 `2026-12-22_stage3-6-recovery-integration/baseline/`；新实际路径由 `BASELINE.md` 当前索引、`STAGES.md`、stage3-6 `MANIFEST.md` 与 `DM-06` §9 记录 | 符合“原基线记录不变（作为历史验收快照），重要变更可追加新基线记录”；本次目录规范化不改验收事实，不新建竞争性基线版本；如需新增 Stage 3.6 基线记录文件需另行登记与授权（默认不需要） |
| `.project-execution/stages/stage3-6/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` | **Stage 3.6 历史治理快照（流程偏离补救 Manifest）**，非当前阶段 `MANIFEST.md`、非项目级基线索引 | **move-only 保留，不改写正文**：当前 250 行含 §1～§15 历史事实及中断前 V3 执行已写入的 §16 迁移记录；原样保留（包括 §16 现状），**不改写路径引用、不追加 §17、不添加首屏摘要/变更记录**；53 处旧布局引用入历史证据白名单。物理路径移动到 `2026-12-22_stage3-6-recovery-integration/retrospective/`；在其所属 stage 的补建 `MANIFEST.md` 中登记为历史 RETROSPECTIVE 产物（`Legacy / Origin` 记录原 `docs/` 路径；`Notes` 说明其历史快照性质） | 避免改写 Stage 3.6 已验收历史证据/哈希；其当前导航由 stage3-6 `MANIFEST.md`/`STAGES.md`/`BASELINE.md` 提供；`DM-06` 记录旧路径到新路径的映射与哈希对账 |
| 其余 44 个正式基线内文档（47 个基线文件中除 `BASELINE.md`、Stage 3.6 基线与 Retrospective Manifest 外） | 均为 Stage 3 现行契约/报告/评审等 | 仅活跃引用按 §6 前缀映射改写（不改技术内容/结论/验收事实）；不修改旧基线记录正文；不创建新基线版本；按 §5.2 默认不回填首屏摘要/变更记录（需用户确认）。新增 `DM-06` §9 记录本轮路径哈希矩阵 | `BL-STAGE3-6-INTEGRATION-2026-12-24` 继续有效；`BL-MIG-DOC-2026-12-24`（首次）与拟 `BL-MIG-DOC-2026-12-24-002`（二次）为迁移变更记录不替代原基线；原 Baseline ID/Commit/Freeze/首次迁移矩阵与历史 SHA 不改写 |

- **不伪造历史 / 不重写旧基线**：Stage 3.6 基线与 Retrospective Manifest 的旧布局路径、§5/§16 原文（作为中断前已发生事实）不改写为“当前新布局”；新布局实际路径在 `BASELINE.md` 当前索引、`DM-06` §9、`STAGES.md`、所属 `MANIFEST.md` 中体现；如后续需要新的 Stage 3.6 基线快照，按新规另行登记新基线记录并注明替代/承接关系，不覆盖旧记录。
- **新产物 `## 变更记录` 要求**：`DM-05`/`DM-06` 原地修订（Version V2）、`DM-18`/`DM-19`（无版本号）、`STAGES.md`、新建历史阶段 `MANIFEST.md`、stage3-7 `MANIFEST.md`、`BASELINE.md` 更新均遵循最新模板：工程文档含首屏摘要 + 固定 `## 变更记录`；Manifest 使用阶段概览 + `Manifest Version`/`Created At`/`Updated At` + `## 变更记录`；修订时同步更新 Manifest `Version`/`Updated At`/哈希；不新建副本。
- **既有历史文件与已删除副本**：旧盘点/设计 V1～V4 共 8 个副本已删除（仅历史变更记录说明；13 处迁移注记与 Manifest 12 处路径按 B-02 处置）；现存的 `STAGE3-7_DECISION_RECORD_*_V1.md`（4 个）、`STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V1/V2/V3.md`（3 个）、`STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md`（`DM-18` 无版本号审查报告）、`STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md`、`STAGE3-7_IMPLEMENTATION_REPORT_DOCUMENT_MIGRATION_V1.md` 以及 Stage 3.6 V1/V2 等既有带后缀或历史文件均保持原名 move-only 保留，不删除、不改名、不重写。

---

## 8. 执行步骤（获 `DM-19` 单独 L3 授权后执行）

> 本设计阶段不执行以下任何步骤。执行时保持工作区现场；禁止 Git 写命令（`git add/commit/mv/reset/checkout/stash` 等）；所有命令/输出记录到 `DM-05`/`DM-06`。

### 8.1 前置门禁（全部满足才可开始；任一失败立即停止）

1. `DM-18` 独立审查（含对 V7 修订的增量复审）结论非 `FAIL`/`INSUFFICIENT EVIDENCE`，且无未关闭 `BLOCKING` 项；若为 `PASS`/`CONDITIONAL PASS`（仅非阻塞项）记录并继续按授权执行；
2. `DM-19` 已由用户单独明确授权 L3 重整执行，文件存在且 `Status=AUTHORIZATION_GRANTED`（无版本号文件名）；范围明确包含：83 个阶段文件移动/1 个 Manifest 重命名、活跃引用改写（684 次/65 文件 = 672 次前缀映射 + 12 次 Manifest 非路径文字化；另 13 个活跃迁移文件的 13 处迁移注记目标替换为现行权威设计 §3.2）、13 个迁移注记与 Manifest 12 处已删除副本引用处置、10 个历史 `MANIFEST.md` + `STAGES.md` 新建（无版本号）、`BASELINE.md` 当前索引原地更新/首屏摘要/`## 变更记录`、空旧目录清理、`DM-05`/`DM-06` 既有 `_V1.md` 文件原位修订；**明确不包含**改写 Stage 3.6 基线快照/Retrospective Manifest 正文、不修改 `DM-18` 审查报告、不新建副本、不包含 Commit/Push/部署；
3. Maintainer 已在 stage3-7 `MANIFEST.md` 登记 `GOV-01`～`GOV-11`（`NOT_CREATED`），并同步更新 `DM-16`/`DM-17` 的 `Version`（V7）/`Updated At`/哈希及 `DM-18`/`DM-19` 状态与无版本号路径（L2-DOC；`Supersedes`/`Superseded By` 为可选历史字段，非修订必需）；
4. 只读预检通过：`git status --porcelain --untracked-files=all` 精确等于 `72 D + 2 M + 86 ??`（V7 修订后当前实际 `85 ??`；L3 前再创建无版本号 `DM-19` 后 86；`DM-18` 已存在）；`git diff --cached --quiet` 退出 0；无代码改动；`docs/` 不存在；`.project-execution/` 文件实际 86 个；目标路径均不存在碰撞；`DM-18` 存在且 `DM-19` 存在；
5. 备份：将 `DM-19` 授权时 `.project-execution/` 全部 86 个文件 + `AGENTS.md` + `CHANGELOG.md`（共 88 文件）复制到 `/tmp/stage3-7-reorg-backup/`（保留相对路径与 mtime），生成并核验 `SHA256SUMS`；记录 `git status --porcelain --untracked-files=all` 与关键文件 sha256 基线清单。
6. 白名单/计数自检：确认现存 E1 类 7 文件旧布局引用合计 64、`DM-06` 首次矩阵 312、Stage 3.6 基线快照 18、Retrospective Manifest 快照 53（合计 447 次/10 文件）、`DM-18` 审查证据 19 次/1 文件；确认活跃改写对象 62 文件/630 次 + AGENTS/CHANGELOG 16 + Manifest 38 = 684 次/65 文件；确认 13 个迁移注记中 `STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V3.md` 路径目标待替换且 Manifest 12 处已删除副本路径待文字化；确认当前盘点/设计文档自身映射引用按文件名白名单放行（执行前重新扫描记录，不纳入 684 与稳定断言）；确认非 stage3-7 `docs/` 残留 240 次/46 文件、stage3-7 历史 `docs/` 712/9、`DM-18` 11/1；若有偏差停止并报告，不自行放宽白名单。

### 8.2 执行顺序

1. **移动（仅文件系统操作，非 `git mv`）**：
   - 创建 11 个日期主题阶段目录；
   - 将 `.project-execution/stages/stage2/stage2-1/` → `2026-12-16_stage2-1-order-event-persistence/`；`stage2-2`、`stage2-3` 同理；`stage3/stage3-{1..5}/` → 各自日期目录；`stage3/{design,test-plans,review-reports,retrospective}/` → `2026-12-17_stage3-account-ledger-architecture/` 保留子目录；`stage3/stage3-6/` → `2026-12-22_stage3-6-recovery-integration/`；`stage3/stage3-7/` 内全部文件 → `2026-12-24_document-migration/` 保留 `baseline/design/discovery/implementation-reports/review-reports/decisions/` 子目录，同时 `DELIVERABLE_MANIFEST.md` → `MANIFEST.md`；
   - 移动前逐文件核对存在；移动仅改变路径/字节不动；记录每个文件移动前/后路径与 sha256；
   - 确认所有旧目录为空后，删除空的 `stages/stage2/**`、`stages/stage3/{design,test-plans,review-reports,retrospective}`, `stages/stage3/stage3-*` 等旧空目录（仅删除确认为空且属于本次迁出的目录；保留 `.project-execution/stages`、`.project-execution` 及项目级文件；不删除任何非空/未授权目录）。
2. **注册与新建治理文件**：在 stage3-7 `MANIFEST.md` 中确认/完善 `GOV-01`～`GOV-11` 登记后，创建 10 个历史阶段 `MANIFEST.md` 与 `project-management/STAGES.md`（全部无版本号文件名；使用 `templates/deliverable-manifest.md` 字段：阶段概览、Manifest Version/Created At/Updated At、`## 变更记录`；STAGES.md 含首屏摘要 + `## 变更记录`；历史阶段 Status 按 §4.3 规则；Relative Path 必须为新布局实际路径；Legacy/Origin 填 `LEGACY: docs/...`）。
3. **更新 stage3-7 `MANIFEST.md`**：重命名为无版本号 `MANIFEST.md` 后按 §4.4 更新：H1/元数据、26 处旧布局前缀改新布局 + DM-01/02/08/09/11/12 的 12 处已删除副本路径改非路径文字、其余 Relative Path 为新布局、Manifest 中 DM-01～DM-19 历史条目/备注保留、`GOV` 表、阶段概览、`Manifest Version`/`Updated At`/`## 变更记录`；`DM-16`/`DM-17` 的 Version 同步为 V7，`DM-18`/`DM-19` 使用无版本号路径；`Status` 仅按实际证据更新（不代填 `VERIFIED`/`ACCEPTED`）。
4. **改写活跃引用**：先对 §6.5 的 13 个迁移注记文件执行 13 处目标替换（文件名 V3 → 现行无版本号设计；该句 §4 → §3.2）；再对 A1 类 62 个活跃文件 + `AGENTS.md`/`CHANGELOG.md` 执行 §6.3 前缀单次替换（预期 646 次）；Manifest 按 §4.4/§6 受控更新 26 次前缀 + 12 次非路径文字化 = 38 处旧布局路径处置（合计 684 次）；按 §6.4 核对根文件；E1/E2 历史快照/move-only 文件、`DM-18`、A3 无引用文件、当前盘点/设计文档与 `DM-06` 首次部分跳过，不改。
5. **更新基线索引与历史快照**：按 §7.4 仅原地更新 `BASELINE.md` 当前索引（11 处路径 + 首屏摘要 + `## 变更记录`；保留原 Baseline ID/Commit/Freeze/历史条目事实）；Stage 3.6 基线记录与 Retrospective Manifest 仅移动、不改写正文/不追加章节（历史快照保持；18/53 次旧布局引用入白名单）。
6. **最终化 `DM-05` / `DM-06`（既有 `_V1.md` 文件名保持原名，文档内 Version V1 → V2）**：`DM-05` 替换占位为最终实施报告（首屏摘要 + `## 变更记录` + 实际命令/输出/验证/未覆盖项）；`DM-06` 原地修订（Version V2、首屏摘要 + `## 变更记录` + §9 二次迁移记录 + 验证摘要，保留首次矩阵/白名单 312 次历史证据，记录 13 处迁移注记目标替换与 Manifest 12 处路径文字化，将 Stage 3.6 基线/Retrospective Manifest 归类为 `HISTORICAL_SNAPSHOT_MOVE_ONLY`；记录旧 V1～V4 已删除）；记录备份清理（成功后清理 `/tmp` 备份）。
7. **更新状态下沉**：Maintainer 在 L2-DOC 范围内更新 `MANIFEST.md` 中 `DM-16`～`DM-19`、`DM-05`/`DM-06`、`GOV-01`～`GOV-11` 的状态/`Version`/`Updated At`/哈希与 `STAGES.md` 阶段状态（仅按实际验证证据；不将未验证项标 `VERIFIED`/`ACCEPTED`；不将修订当作新建副本）。
8. **运行 §9 全量验证**；失败按 §10 停止/回滚；通过后向用户报告；**不执行 Commit/Push/部署**（另行授权）。

---

## 9. 验证清单（可复制命令/断言、预期输出）

> 以下命令为 L3 执行时使用；当前设计阶段未执行。预期计数默认按“补建 10 个历史 Manifest + STAGES.md、不启用可选 DM-20 归档”方案；若用户选择其他授权范围，须先更新预期并记录，不得执行中静默放宽。

### 9.1 文件数与目录结构

```bash
cd /data/workspace/crypt-exchange
test ! -e docs && echo "OK docs absent"
find .project-execution -type f | wc -l          # 预期 97（L3 前 86 + 10 MANIFEST + 1 STAGES）
find .project-execution/stages -mindepth 1 -maxdepth 1 -type d -printf '%f\n' | sort
```
预期目录（11 行，排序无关）：`2026-12-16_stage2-1-order-event-persistence`、`2026-12-16_stage2-2-order-event-model`、`2026-12-16_stage2-3-persistence-fault-recovery`、`2026-12-17_stage3-account-ledger-architecture`、`2026-12-18_stage3-1-protocol-schema-wal`、`2026-12-19_stage3-2-account-asset-balance`、`2026-12-19_stage3-3-journal-ledger`、`2026-12-19_stage3-4-reservation`、`2026-12-19_stage3-5-funded-order-settlement`、`2026-12-22_stage3-6-recovery-integration`、`2026-12-24_document-migration`。

```bash
python3 - <<'PY'
import os,re,sys
root='.project-execution/stages'
expected={
 '2026-12-16_stage2-1-order-event-persistence','2026-12-16_stage2-2-order-event-model',
 '2026-12-16_stage2-3-persistence-fault-recovery','2026-12-17_stage3-account-ledger-architecture',
 '2026-12-18_stage3-1-protocol-schema-wal','2026-12-19_stage3-2-account-asset-balance',
 '2026-12-19_stage3-3-journal-ledger','2026-12-19_stage3-4-reservation',
 '2026-12-19_stage3-5-funded-order-settlement','2026-12-22_stage3-6-recovery-integration',
 '2026-12-24_document-migration',
}
actual={d for d in os.listdir(root) if os.path.isdir(os.path.join(root,d))}
assert actual==expected, (actual-expected, expected-actual)
rx=re.compile(r'^2026-\d{2}-\d{2}_[a-z0-9]+(?:-[a-z0-9]+)*$')
assert all(rx.match(d) for d in actual)
for d in actual:
    assert os.path.isfile(os.path.join(root,d,'MANIFEST.md')), d
assert not any(os.path.exists(os.path.join(root,d)) for d in ['stage2','stage3'])
assert not any(f=='DELIVERABLE_MANIFEST.md' for dp,dn,fn in os.walk('.project-execution') for f in fn)
print('OK 9.1 directories/manifests')
PY
```

### 9.2 命名与禁用词

```bash
python3 - <<'PY'
import os,re
# 15:51：标准文件名不带版本号；既往带 `_V1` 等后缀文件保持原名，不在本任务批量改名
rx_new=re.compile(r'^STAGE[0-9]+(-[0-9]+)?_(DISCOVERY|ANALYSIS|DESIGN|TEST_PLAN|IMPLEMENTATION_REPORT|TEST_REPORT|DESIGN_REVIEW|IMPLEMENTATION_REVIEW|ACCEPTANCE|BASELINE|RETROSPECTIVE|DECISION_RECORD)_[A-Z0-9]+(?:_[A-Z0-9]+)*\.md$')
rx_legacy=re.compile(r'^STAGE[0-9]+(-[0-9]+)?_(DISCOVERY|ANALYSIS|DESIGN|TEST_PLAN|IMPLEMENTATION_REPORT|TEST_REPORT|DESIGN_REVIEW|IMPLEMENTATION_REVIEW|ACCEPTANCE|BASELINE|RETROSPECTIVE|DECISION_RECORD)_[A-Z0-9]+(?:_[A-Z0-9]+)*(?:_V[1-9][0-9]*)?\.md$')
new_gov={'STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md','STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md','STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md','STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_REORG_EXECUTION.md'}
fixed={'ARCHITECTURE_DECISIONS.md','BASELINE.md','IMPLEMENTATION_STATUS.md','STAGES.md'}
old_deleted={'STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY_V1.md','STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY_V2.md','STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY_V3.md','STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY_V4.md','STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V1.md','STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V2.md','STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V3.md','STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V4.md'}
bad=[]; found_deleted=[]
for dp,dn,fn in os.walk('.project-execution'):
    for f in fn:
        p=os.path.join(dp,f)
        if f in old_deleted: found_deleted.append(p)
        if f=='MANIFEST.md':
            assert dp.startswith('.project-execution/stages/') and os.path.basename(dp) in os.listdir('.project-execution/stages')
            continue
        if f in fixed: continue
        if not rx_legacy.match(f): bad.append(p)
        if f in new_gov: assert rx_new.match(f), p
assert not found_deleted, f'deleted old copies still exist: {found_deleted}'
assert not bad, bad
fin={'STAGE3-6_DECISION_RECORD_FINAL_ACCEPTANCE_BASELINE_COMMIT_PUSH_V1.md','STAGE3-6_IMPLEMENTATION_REPORT_FINAL_FZ_V1.md','STAGE3-6_IMPLEMENTATION_REVIEW_FINAL_FZ_V1.md','STAGE3-6_TEST_REPORT_FINAL_FZ_V1.md'}
for dp,dn,fn in os.walk('.project-execution'):
    for f in fn:
        if re.search(r'(?i)final', f) and f not in fin:
            raise AssertionError(f'forbidden name: {os.path.join(dp,f)}')
print('OK 9.2 naming (new files no version suffix; legacy files keep original names)')
PY
```
预期输出 `OK 9.2 naming`。

### 9.3 旧布局残留白名单与历史 `docs/` 计数

```bash
```bash
python3 - <<'PY'
import os,re
root='.project-execution'
old=re.compile(r'\.project-execution/stages/(?:stage2|stage3)(?:/|[^A-Za-z0-9_-])')
allow_base={
 'STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V1.md','STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V2.md','STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V3.md',
 'STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_SCOPE_V1.md','STAGE3-7_DECISION_RECORD_DESIGN_REVIEW_RULING_V1.md',
 'STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_EXECUTION_V1.md','STAGE3-7_DECISION_RECORD_SKILL_UPDATE_REDESIGN_V1.md',
 'STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md',
 'STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md','STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md',
 'STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md','STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_REORG_EXECUTION.md',
 'STAGE3-6_BASELINE_INTEGRATION_V1.md','STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md',
}
bad=[]; hist=0; snap=0; dm06=0; dm18=0
B1={'STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V1.md','STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V2.md','STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V3.md','STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_SCOPE_V1.md','STAGE3-7_DECISION_RECORD_DESIGN_REVIEW_RULING_V1.md','STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_EXECUTION_V1.md','STAGE3-7_DECISION_RECORD_SKILL_UPDATE_REDESIGN_V1.md'}
SNAP={'STAGE3-6_BASELINE_INTEGRATION_V1.md','STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md'}
for dp,dn,fn in os.walk(root):
    for f in fn:
        p=os.path.join(dp,f); t=open(p,encoding='utf-8').read()
        if f in allow_base:
            if f in B1: hist+=len(old.findall(t))
            if f in SNAP: snap+=len(old.findall(t))
            if f=='STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md': dm06+=len(old.findall(t))
            if f=='STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md': dm18+=len(old.findall(t))
        elif old.search(t):
            bad.append(p)
assert not bad, f'old layout outside whitelist: {bad}'
assert hist==64, f'historical B1 old-layout refs changed: {hist} != 64'
assert snap==71, f'historical snapshot old-layout refs changed: {snap} != 71'
assert dm06==312, f'DM-06 first-pass old-layout refs changed: {dm06} != 312'
assert dm18==19, f'DM-18 review old-layout refs changed: {dm18} != 19'
assert not any(old.search(open(p,encoding='utf-8').read()) for p in ['AGENTS.md','CHANGELOG.md'])
# 非 stage3-7 72 个迁移文件（项目级 + 69 阶段）docs/ 历史白名单应为 240 次 / 46 文件
docs_files=0; docs_occ=0
for dp,dn,fn in os.walk(root):
    if '/stage3-7/' in dp or os.path.basename(dp)=='2026-12-24_document-migration': continue
    for f in fn:
        p=os.path.join(dp,f)
        if f in {'STAGES.md','MANIFEST.md'} or '/stage3-7/' in p or '/2026-12-24_document-migration/' in p: continue
        t=open(p,encoding='utf-8').read(); c=t.count('docs/')
        if c: docs_files+=1; docs_occ+=c
assert (docs_files,docs_occ)==(46,240), (docs_files,docs_occ)
print('OK 9.3 old-layout residual only whitelist (B1=64, snapshots=71, DM-06=312, DM-18=19); docs/ whitelist 46 files/240')
PY
```
```
预期输出 `OK 9.3 ...`；若任何非白名单文件出现旧布局路径或历史计数变化，立即停止。

### 9.4 引用存在性

```bash
```bash
python3 - <<'PY'
import os,re
allow_base={
 'STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V1.md','STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V2.md','STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V3.md',
 'STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_SCOPE_V1.md','STAGE3-7_DECISION_RECORD_DESIGN_REVIEW_RULING_V1.md',
 'STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_EXECUTION_V1.md','STAGE3-7_DECISION_RECORD_SKILL_UPDATE_REDESIGN_V1.md',
 'STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md',
 'STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md','STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md',
 'STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md','STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_REORG_EXECUTION.md',
 'STAGE3-6_BASELINE_INTEGRATION_V1.md','STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md',
}
rx=re.compile(r'\.project-execution/[A-Za-z0-9_./-]+')
deleted=re.compile(r'STAGE3-7_(?:DISCOVERY_DOCUMENT_MIGRATION_INVENTORY|DESIGN_DOCUMENT_MIGRATION)_V[1-4]\.md')
bad=[]; dead_old=[]
for p in ['AGENTS.md','CHANGELOG.md']+[os.path.join(dp,f) for dp,dn,fn in os.walk('.project-execution') for f in fn]:
    if os.path.basename(p) in allow_base: continue
    t=open(p,encoding='utf-8').read()
    m=deleted.search(t)
    if m: dead_old.append((p,m.group(0)))
    for tok in rx.findall(t):
        tok=tok.rstrip('.,;:')
        if '*' in tok or '...' in tok or '<' in tok or tok=='.project-execution/': continue
        if tok.endswith('/'):
            if not os.path.isdir(tok): bad.append((p,tok))
        elif not os.path.exists(tok):
            if not os.path.isdir(tok): bad.append((p,tok))
assert not dead_old, f'deleted V1-V4 copy referenced by active file: {dead_old}'
assert not bad, bad[:20]
print('OK 9.4 active references resolve and no deleted V1-V4 copy path in active files')
PY
```
```
预期输出 `OK 9.4 active references resolve`。

### 9.5 内容差异边界与哈希

- **Hash 矩阵**：`DM-06` §9 记录本轮 86 个 L3 前文件 + 2 个根文件的迁移前/后 SHA-256；其中 move-only 21 个（8 个迁移 stage 无引用文件 + 2 个历史快照（Stage 3.6 基线 18/Retrospective Manifest 53）+ 7 个现存 stage3-7 历史治理文件 + `DM-16`/`DM-17`（文档 Version V7）+ `DM-18` 审查报告 + `DM-19`（L3 前已定稿、L3 仅移动））前后 SHA-256 必须相同；现存历史 E1/E2 文件字节完全一致。
- **反向映射校验（63 个活跃路径改写文件）**：
  - 纯路径改写 50 个文件（59 个活跃迁移 stage 文档 − 13 个带迁移注记文件 = 46 + `ARCHITECTURE_DECISIONS.md` + `IMPLEMENTATION_STATUS.md` + `AGENTS.md` + `CHANGELOG.md` = 50）：将新文件中的新目录前缀反向替换回旧前缀，结果应逐字节等于备份中的旧文件；任何差异都是失败。
  - 13 个带迁移注记文件（§6.5 列表）：先反向前缀映射，再反向注记替换（`STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` → `STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V3.md`、该行 `§3.2` → `§4`），结果应逐字节等于备份旧文件；并正向断言 13 个迁移注记均不含已删除 V3 文件名、均含 `2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` §3.2。
  - `BASELINE.md`（11 处路径 + 首屏摘要 + `## 变更记录`）、Manifest（改名 + 26 处前缀 + 12 处非路径文字化 + 元数据/变更记录）、`DM-05`/`DM-06`（原地修订 V2）为受控修订，单独核对；Stage 3.6 基线记录与 Retrospective Manifest 为 move-only（哈希不变），不得出现追加章节；`DM-18` move-only 哈希不变。
- **H1 变更集合**：已有 88 个文件（L3 前 86 个 `.project-execution` 文件 + `AGENTS.md`/`CHANGELOG.md`）中仅 `.project-execution/stages/2026-12-24_document-migration/MANIFEST.md`（原 `DELIVERABLE_MANIFEST.md`）允许 H1 变更（`# MANIFEST.md — ...`）；其他已有文件 H1 不变；新文件除外。
- **SHA/历史值保护**：A1 类转换不得修改任何 64-hex / `times:` / mtime / 行号 token；用 `DM-06` §5 的 59 行度量对账表 + 历史白名单再做机器比对（复用 V3 §8.4 逻辑）；非 stage3-7 `docs/` 白名单 240 次不变（§9.3 已含）；`DM-18` 审查报告字节不变（19 次旧布局引用仍在白名单）。
- **无代码改动**：`git diff --name-only -- '*.go' 'go.mod' 'go.sum' 'Makefile' 'README.md'` 必须为空；`.project-execution/` 外仅 `AGENTS.md`、`CHANGELOG.md` 修改。

```bash
# 反向映射与哈希断言示例（执行时由 DM-05 记录实际输出）
python3 - <<'PY'
# 读取备份哈希清单与 DM-06 §9 迁移后矩阵，断言：
# 1) 21 个 move-only 文件 sha256 前==后（8 个无引用迁移 stage 文件 + 2 个历史快照 + 7 个现存 stage3-7 历史治理文件 + DM-16/DM-17 V7 + DM-18 + DM-19）；
# 2) 50 个纯路径改写文件（46 个活跃迁移 stage 文档 + ARCHITECTURE_DECISIONS.md + IMPLEMENTATION_STATUS.md + AGENTS.md + CHANGELOG.md）反向映射后与原文件字节一致；
# 3) 13 个迁移注记文件（§6.5）先反向前缀再反向注记替换后与原文件字节一致，且新文件无 V3 已删除文件名、注记指向当前设计 §3.2；
# 4) BASELINE.md 仅允许 11 处路径改写 + 顶部首屏摘要 + 末尾 ## 变更记录 差异；Manifest 允许 26 处路径改写 + 12 处已删除副本路径非路径文字化 + 改名/元数据/变更记录；Stage 3.6 基线/Retrospective Manifest/DM-18 字节不变；DM-05/DM-06 为受控修订且含首屏摘要+## 变更记录（DM-05/06 Version V2；旧 V1～V4 已删除）；
# 5) 任何断言失败即 raise，不写仓库。
print('OK 9.5 content diff/hash assertions (run by L3 implementer)')
PY
```
> 注：实际断言在 L3 阶段基于备份文件执行，输出写入 `DM-05`；本设计不伪造运行结果。

### 9.6 Git 状态、范围与空白检查（不写 Git）

```bash
cd /data/workspace/crypt-exchange
git status --porcelain --untracked-files=all | awk '{print $1}' | sort | uniq -c
# 预期（L3 后）：72 D、2 M、97 ??（默认方案；若批准可选 DM-20 归档则 98 ??）；V7 修订后当前为 72 D + 2 M + 85 ??（DM-18 已创建；DM-19 创建后 L3 前 86 ??）
git diff --cached --quiet && echo "OK cached empty"
git diff --name-only | grep -v '^docs/' | sort
# 预期仅：AGENTS.md、CHANGELOG.md
git diff --name-only -- '*.go' 'go.mod' 'go.sum' 'Makefile' 'README.md' | wc -l   # 预期 0
git diff --check && echo "OK diff --check"
git rev-parse HEAD   # 预期仍为 cd03160e20f1a6525420ecbdabee1c3018236442
```
- 当前（V7 原地修订后、L3 前）实际状态为 `72 D + 2 M + 85 ??`（`DM-18` 已创建、`DM-19` 待创建）；`DM-19` 创建后 L3 前为 `86 ??`；L3 后预期 `72 D + 2 M + 97 ??`（`72 D` docs 删除、`2 M` AGENTS/CHANGELOG、`97 ??` = 86 个 L3 前文件 + 10 MANIFEST + STAGES；若启用可选 DM-20 为 98）；没有新增/修改 `.project-execution/` 之外的文件；`git diff --stat -- AGENTS.md CHANGELOG.md` 仍为 `2 files changed, 12 insertions(+), 12 deletions(-)`（若路径替换不增减行数）。
- 注意：`git status --porcelain`（不带 `--untracked-files=all`）会把 `.project-execution/` 折叠为 1 个 `??`，验收统一用 `--untracked-files=all`；禁止用 `git add` 消除未跟踪项。

### 9.7 Manifest / STAGES / 基线一致性与首屏摘要

```bash
import os,re
# 1) 所有阶段目录只有一份 MANIFEST.md；STAGES.md 11 行与目录/Manifest 对应
stages_root='.project-execution/stages'
dirs=sorted(d for d in os.listdir(stages_root) if os.path.isdir(os.path.join(stages_root,d)))
assert len(dirs)==11
stages_md=open('.project-execution/project-management/STAGES.md',encoding='utf-8').read()
assert '首屏摘要' in stages_md
for d in dirs:
    mp=os.path.join(stages_root,d,'MANIFEST.md')
    assert os.path.isfile(mp) and '阶段概览' in open(mp,encoding='utf-8').read()
    assert f'.project-execution/stages/{d}/MANIFEST.md' in stages_md
# 2) 每个阶段目录的产物（除 MANIFEST.md）都在本阶段 MANIFEST.md 的 Relative Path 中出现
ids=set(); paths=set()
for d in dirs:
    mp=os.path.join(stages_root,d,'MANIFEST.md'); t=open(mp,encoding='utf-8').read()
    files=[f for dp,dn,fn in os.walk(os.path.join(stages_root,d)) for f in fn if f!='MANIFEST.md']
    for rel in files:
        p=os.path.join(stages_root,d,rel).replace('\\','/')
        assert p in t, f'unregistered {p}'
    for m in re.finditer(r'\|\s*([A-Z0-9-]+)\s*\|', t):
        pass
# 3) 关键治理文档首屏摘要 / ## 变更记录 / Manifest Version·Updated At
for p in ['.project-execution/stages/2026-12-24_document-migration/MANIFEST.md']:
    t=open(p,encoding='utf-8').read()
    assert '阶段概览' in t and 'Manifest Version' in t and 'Updated At' in t and '## 变更记录' in t
    assert t.count('已删除（原 V') == 12, t.count('已删除（原 V')
    assert 'STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V3.md' not in t
for p in ['.project-execution/project-management/BASELINE.md','.project-execution/project-management/STAGES.md']:
    t=open(p,encoding='utf-8').read()
    assert '首屏摘要' in t and '## 变更记录' in t
assert 'BL-STAGE3-6-INTEGRATION-2026-12-24' in open('.project-execution/project-management/BASELINE.md',encoding='utf-8').read()
for p in ['.project-execution/stages/2026-12-24_document-migration/implementation-reports/STAGE3-7_IMPLEMENTATION_REPORT_DOCUMENT_MIGRATION_V1.md','.project-execution/stages/2026-12-24_document-migration/baseline/STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md']:
    t=open(p,encoding='utf-8').read()
    assert '首屏摘要' in t and '## 变更记录' in t and ('V2' in t), p
for p in ['.project-execution/stages/2026-12-24_document-migration/discovery/STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md','.project-execution/stages/2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md']:
    t=open(p,encoding='utf-8').read()
    assert 'Version V7' in t and '状态：`UNDER_REVIEW`' in t, p
print('OK 9.7 manifests/stages/baseline consistency')
```
- 额外断言：`DM-05` 不再含 `PROVISIONAL` 占位；`DM-06` 含二次迁移记录、保留首次矩阵/白名单，且 `DM-05`/`DM-06` 文档内 Version V2 + 首屏摘要 + `## 变更记录`（既有 `_V1.md` 文件名不变）；`DM-16`/`DM-17` 文档头为 `Version V7` 且状态 `UNDER_REVIEW`；Manifest 中 12 处已删除 V1～V3 副本路径均已改为非路径文字（`已删除（原 V` 出现 12 次，且不含 `STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V3.md` 或其他已删除 V1～V4 文件名）；13 个迁移注记均不含已删除 V3 文件名、指向现行设计 §3.2；`STAGES.md`、新 `MANIFEST.md`、`BASELINE.md`、`DM-05`、`DM-06` 符合最新模板（首屏摘要/阶段概览、变更记录、Manifest Version/Updated At；`DM-18`/`DM-19` 无版本号并在其创建时检查）；`BASELINE.md` 保留原 Baseline ID/Commit/Freeze；Stage 3.6 基线与 Retrospective Manifest 保持历史快照（字节不变，不含新增 §6/§17）；`DM-18` 审查报告保持不变；旧盘点/设计 V1～V4 共 8 个文件确认不存在；所有 `Deliverable ID` 全局唯一。

### 9.8 失败处理与证据位置

- 任何验证失败：立即停止后续写入；不修改设计期望/白名单；在 `DM-05` 记录失败命令、退出码、stdout/stderr、影响文件、已完成步骤；按 §10 回滚；通知 Maintainer/用户。
- 所有验证命令输出写入 `DM-05` 对应小节与 `DM-06` §9/验证摘要；未执行/无法证明项标 `UNKNOWN`/`NOT COVERED`，不得预填 PASS。

---

## 10. 失败处理与回滚

- **立即停止条件**：目标路径已存在/碰撞；移动失败；出现未预期未跟踪文件；86→97 预期文件数不符；`DM-19` 未授权或范围不符；白名单/计数预检失败；任何 §9 验证失败；用户撤销授权/切换模式。
- **回滚（仅文件系统，禁止 Git 写命令）**：
  1. 停止所有写入，保留 `/tmp/stage3-7-reorg-backup/` 与失败日志；不删除失败证据（不静默清空）。
  2. 删除本次新建且未获保留的文件/目录（仅本次 L3 新建的 10 个无版本号 MANIFEST、STAGES 及空目录；不删除 `DM-16`/`DM-17` 已原地修订的 V7 无版本号文件、`DM-18`/`DM-19`、既有 stage3-7 文件或备份）。
  3. 从 `/tmp/stage3-7-reorg-backup/` 按相对路径恢复全部 86 个 `.project-execution/` 文件 + `AGENTS.md` + `CHANGELOG.md`（共 88 文件）；校验恢复后每个文件 SHA-256 与备份 `SHA256SUMS` 一致。
  4. 删除空的新日期目录，恢复旧 `stageX/stageX-Y` 目录结构（由备份恢复路径自然重建；仅确认目标已有文件全部恢复后移除本次空目录）；Stage 3.6 基线快照与 Retrospective Manifest 按备份恢复为原字节（若其在执行中被意外改写则一并恢复并报告偏差）。
  5. 验证恢复：`find .project-execution -type f | wc -l` = 86；`find .project-execution/stages -mindepth 1 -maxdepth 1 -type d` 回到 `stage2`、`stage3`；`git status --porcelain --untracked-files=all` = `72 D + 2 M + 86 ??`（若回滚到 L3 前）；`git diff --cached --quiet` 通过；`git diff --check` 通过。
  6. 不采用就地补丁式回滚；备份保留至用户确认。不得使用 `git reset/checkout/clean/stash` 等任何 Git 写命令。
- 部分成功状态不得标为完成：在 `DM-05` 如实记录 `BLOCKED`/失败范围与恢复动作，等待用户决定。

---

## 11. 风险与 UNKNOWN / 待用户决定

| 风险 | 级别 | 影响 | 缓解 |
|---|---|---|---|
| 活跃引用漏改/误改 | HIGH | 导航失效或修改历史证据 | 单次长度降序前缀映射；白名单文件排除；§9.3/9.4 断言；反向映射逐字节校验（50 纯路径 + 13 特殊注记分别校验） |
| 已删除 V1～V4 副本残留死引用（B-02） | HIGH | 活跃文件/Manifest 指向不存在文件，§9.4 必失败 | 13 个迁移注记按 §6.5 改指现行权威设计 §3.2（每文件 1 处）；Manifest 12 处已删除副本路径改非路径文字（§4.4）；§9.4 额外断言非白名单文件不含已删除副本文件名且所有 `.project-execution` token 存在；§9.7 断言 Manifest 含 12 处已删除文字 |
| 历史证据/基线快照被重写 | HIGH | 伪造历史、基线追溯断裂 | E1 7 文件、Stage 3.6 基线快照、Retrospective Manifest、`DM-18` 与 `DM-06` 首次部分 move-only；64+18+53+312+19 计数校验；旧 `docs/` 240 计数校验；仅 `BASELINE.md` 当前索引原地更新并记变更记录 |
| 基线记录被误认为静默改写 | HIGH | 违反生命周期规则 | 旧基线记录（Stage 3.6 基线快照/Retrospective Manifest）保持 move-only 不改写；`BASELINE.md` 当前索引原地更新路径 + 首屏摘要 + `## 变更记录` 且保留原 Baseline ID/Commit/Freeze；二次迁移记录在 `DM-06` 新章节与 `BASELINE.md` 变更记录；`DM-06` 记录新旧哈希；不新建竞争性副本 |
| 历史 Manifest 记录丢失 | HIGH | 审计链断裂 | 重命名无版本号 `MANIFEST.md` 并保留 Manifest 中 DM-01～DM-19 历史条目/备注；DM-01/02/08/09/11/12 的 12 处已删除副本路径改非路径文字保留删除事实；Manifest 用 Manifest Version/Updated At/哈希同步；可选 DM-20 无版本号归档；`DM-06`/STAGES 记录旧名旧路径与旧 V1～V4 删除 |
| 修订误建副本/旧副本被删除 | HIGH | 违反“一份权威文档”与历史证据保留 | `DM-16`/`DM-17` 无版本号单文件原地修订 V6 → V7；`DM-05`/`DM-06` 原文件 V2；现存带 `_V1` 等后缀文件保持原名 move-only；旧 V1～V4 已按用户授权删除并记变更记录；验证断言检查文件数/白名单/哈希 |
| 日期/路径选择与证据不符 | MEDIUM | 目录语义/追溯争议 | §3.1 写证据来源（含现路径与旧文件名对照）+ 标 `UNKNOWN` 创建日；列为用户确认项；无证据不编造 |
| 历史阶段补建 Manifest 状态被误读为验收 | MEDIUM | 伪造状态 | 仅 47 个基线产物 `BASELINED`；无证据改 `UNKNOWN`（备选 ARCHIVED）；不标 VERIFIED/ACCEPTED |
| Git 索引/工作区表示误解 | MEDIUM | 误判失败或误操作 | 固定 `--untracked-files=all` 预期（V7 后当前 85 ??；L3 前 86 ??；L3 后 97 ??）；禁止 git 写操作；§9.6 精确断言 |
| `/tmp` 临时文件残留 | LOW | 仓库外残留 | 成功后清理 `/tmp` 备份与脚本；不在仓库内创建临时文件 |

**待用户决定 / UNKNOWN 汇总**：

1. 首屏摘要 / `## 变更记录` 是否回填历史文档（默认不回填；备选 A 仅 4 个现行契约；备选 B 独立任务）——需确认。
2. 目录日期取值：stage2-3 建议 2026-12-16（备选 12-17）；stage3-6 建议 2026-12-22（备选 12-24）；其余按 §3.1 证据值——需确认。
3. 历史阶段是否补建 `MANIFEST.md`（推荐是）及无证据产物的 `Status` 取 `UNKNOWN`（`ARCHIVED` 为可选废弃状态）——需确认。
4. `DELIVERABLE_MANIFEST.md` 保留方式：默认重命名为 `MANIFEST.md` 并保留全部历史记录；是否另登记 `DM-20` 逐字历史快照——需确认。
5. 二次迁移 ID 方案 `MIG-DOC-2026-12-24-002` / `BL-MIG-DOC-2026-12-24-002`——需确认。
6. 历史快照与旧布局路径保留不改（7 个现存 stage3-7 历史治理文件 64 次 + `DM-06` 首次部分 312 次 + Stage 3.6 基线快照 18 次 + Retrospective Manifest 快照 53 次，共 447 次/10 文件；`DM-18` 审查证据 19 次/1 文件 move-only；活跃改写 684 次/65 文件 = 672 次前缀 + 12 次 Manifest 非路径文字；当前文档自身动态（V7 前快照 201/2）单独放行）——需确认。
7. Stage 3.6 基线记录与 Retrospective Manifest 按历史快照 move-only 保留（推荐）；是否需要另立新的 Stage 3.6 基线记录文件（需单独登记授权）——需确认。
8. 旧盘点/设计 V1～V4 删除备份 `/tmp` 的保留/清理时机——需确认。
9. 仓库外旧路径引用、文件 mtime 保持要求、Commit/Push 时间与范围：`UNKNOWN`。
10. 执行阶段实际命令输出/未覆盖项：`UNKNOWN`（不预填）。
11. 已删除 V3 设计引用处置（B-02）：13 个活跃迁移文件迁移注记改指现行权威无版本号设计 §3.2；Manifest 中 DM-01/02/08/09/11/12 的 6 行摘要表 + 6 行详情 = 12 处已删除副本路径改为非路径文字——需确认并纳入 `DM-19` 授权。

---

## 12. 交付物清单与授权需求

### 12.1 本设计阶段（已授权 L2-DOC，仅原地修订两个无版本号文件）

| 路径 | 操作 | 说明 |
|---|---|---|
| `.project-execution/stages/stage3/stage3-7/discovery/STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md` | 原地修订（本文件 `DM-16`；无版本号单文件，文档 Version V6 → V7） | 85 行盘点 + 现状/目标/风险；关闭 `DM-18` B-01/B-02/N-01～N-03，补 V7 `## 变更记录` |
| `.project-execution/stages/stage3/stage3-7/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` | 原地修订（本文件 `DM-17`；无版本号单文件，文档 Version V6 → V7） | 设计 + 可执行步骤/验证/回滚/授权边界；关闭 `DM-18` B-01/B-02/N-01～N-03，补 V7 `## 变更记录` |

未修改其余任何文件（包括 Manifest、`DM-15`、现存历史文件、`AGENTS.md`、`CHANGELOG.md`、基线记录、代码）；未新建任何版本副本；未执行 Git 写操作。

### 12.2 评审/审查阶段（L2-DOC）

| 文件 | 操作 | 授权 |
|---|---|---|
| `.project-execution/stages/stage3/stage3-7/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md` | 已创建无版本号 `DM-18` 独立审查报告（196 行，结论 FAIL；含首屏摘要 + `## 变更记录`）；V7 修订后由独立 Reviewer 做增量复审（更新本报告或追加增量复审记录） | L2-DOC（Reviewer 创建；本轮不修改） |
| `.project-execution/stages/stage3/stage3-7/decisions/STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_REORG_EXECUTION.md` | 待创建无版本号 `DM-19` L3 重整授权记录（含首屏摘要 + `## 变更记录`；范围含 13 处迁移注记与 Manifest 12 处路径处置） | 用户单独授权后 Maintainer L2-DOC 记录 |

### 12.3 L3 重整执行阶段（必须 `DM-19` 单独授权）

**移动/重命名（83 个阶段文件 = 69 个迁移阶段文件 + 14 个 L3 前 stage3-7 文件（12 个既有 + DM-18 已创建 + DM-19））**：全部从旧目录迁至 11 个新阶段目录；`DELIVERABLE_MANIFEST.md` 重命名为无版本号 `MANIFEST.md`；3 个项目级固定文档路径不变；删除空旧目录。旧盘点/设计 V1～V4 共 8 个副本已删除，不参与移动。

**新建 11 个治理文件**：10 个历史阶段 `MANIFEST.md` + `.project-execution/project-management/STAGES.md`（全部无版本号；需先在 stage3-7 `MANIFEST.md` 登记 `GOV-01`～`GOV-11`；若用户不批准补建则数量改为 1 个 `STAGES.md`，L3 后文件数 87）。

**内容修改（活跃路径引用、原地修订治理文档）——共 67 个既有文件 + 11 个新治理文件**：

- 62 个活跃迁移/项目级文件（59 个活跃 stage 文档 + 3 个项目级；630 次旧布局路径 = 通用前缀映射；其中 13 个带迁移注记的活跃 stage 文档另需 13 处注记目标替换为现行权威设计 §3.2，见 §6.5；3 个项目级路径不变仅内容改写）；
- `AGENTS.md`（9 行/14 次）、`CHANGELOG.md`（1 行/2 次）= 16 次；
- stage3-7：`DELIVERABLE_MANIFEST.md` → 无版本号 `MANIFEST.md` 更新（38 处旧布局路径 = 26 处前缀映射 + DM-01/02/08/09/11/12 的 12 处已删除副本路径改非路径文字 + Relative Path/状态/Manifest Version/Updated At/`## 变更记录`/治理登记）；`DM-05` 既有 `_V1.md` 文件原地替换占位为最终报告（Version V1 → V2 + 首屏摘要 + `## 变更记录`）；`DM-06` 既有 `_V1.md` 文件原地修订（Version V1 → V2 + 首屏摘要 + `## 变更记录` + 二次迁移章节；保留首次矩阵/白名单 312 处历史证据，记录 13 处迁移注记特殊替换与 Manifest 12 处路径文字化）；
- 基线索引：`.project-execution/project-management/BASELINE.md` 原地更新 11 处路径 + 首屏摘要 + `## 变更记录`（保留原 Baseline ID/Commit/Freeze/历史条目）；
- 新建 10 个无版本号 `MANIFEST.md` 与 `STAGES.md` 内容（首屏摘要/阶段概览 + 变更记录 + Manifest Version/Updated At）。
- 活跃旧布局路径改写合计 **684 次 / 65 文件**（672 次前缀映射 + 12 次 Manifest 非路径文字化；62 活跃迁移/项目级 + Manifest + AGENTS/CHANGELOG）；另 13 个文件 13 处迁移注记目标替换。

**保持 move-only（L3 前共 21 个文件，字节不变）**：8 个无旧布局引用的迁移 stage 文件 + 2 个历史快照（Stage 3.6 基线记录 18 次、Retrospective Manifest 53 次）+ 7 个现存 stage3-7 历史治理文件（64 次旧布局路径作为白名单）+ `DM-16`/`DM-17`（文档 Version V7）+ `DM-18` 审查报告（旧布局 19 次放行）+ `DM-19`（L3 前已定稿，L3 仅移动）；另 `DM-06` 首次迁移矩阵/白名单段落保持原文（文件本身为受控修订）。历史白名单合计 447 次/10 文件（64+312+18+53）+ `DM-18` 19/1；当前盘点/设计文档自身引用动态（V7 前快照 201/2）按文件名白名单放行、不自动改写、不进入稳定断言。

**授权边界汇总**：

- L3（必须 `DM-19` 单独明确授权）：所有移动/重命名/删除空目录、改写活跃既有文档路径引用（672 次前缀映射 + Manifest 12 处非路径文字化 + 13 个迁移注记目标替换）、创建无版本号 `MANIFEST.md`/`STAGES.md`、重命名 Manifest、更新 `BASELINE.md` 当前索引（路径/首屏摘要/`## 变更记录`）、`DM-05`/`DM-06` 原文件受控修订与二次迁移记录；**不授权**改写 Stage 3.6 基线快照/Retrospective Manifest 正文、不修改 `DM-18` 审查报告、不授权新建带版本号副本；
- L2-DOC：`DM-18` 增量复审、`DM-19` 记录、`DM-05`/`DM-06` 内容修订与 Manifest 状态/Version/路径/标签维护（按授权范围）；**不得以 L2-DOC 绕过 L3**；
- **NOT_GRANTED**：Commit、Push、合并、部署、修改 Git 索引、修改生产/测试代码、修改未列入范围的文件；
- 可选方案 `DM-20` 无版本号历史 Manifest 逐字快照（+1 文件）需用户明确决定并先登记，不在默认授权内；现存带 `_V1` 等后缀历史文件按原名 move-only 保留、不删除、不再新增副本；旧盘点/设计 V1～V4 已删除。

---

## 附录 A：与 `DM-16` 的一致性

- 本设计 §3.2 的 85 行逐文件映射与 `DM-16` §2 完全一致（同一生成口径：当前路径、Stage ID、Artifact Type、Version、目标路径、重复版本、正式基线、授权状态、风险、H1/内容处置、用户决定；已删除旧 V1～V4 行不在映射内，3 个当前无版本号治理文档—`DM-16`/`DM-17`/`DM-18`—已纳入）。
- 本设计 §1/§2/§6 的统计数字均来自 `DM-16` §1 实际只读命令输出；如执行时现状变化，先停止并由 Maintainer 更新盘点/设计并重新审查，不得静默套用旧数字。
- 本轮按 `DM-18` FAIL 审查结论原地修订当前无版本号 `DM-16`/`DM-17`（文档 Version V6 → V7），未修改 Manifest、`DM-15`、`DM-18`、现存历史文件、`AGENTS.md`、`CHANGELOG.md`、代码或其他文件；未新建任何版本副本；未执行 Git 写操作。

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V4 | 2026-12-24 | 初版（15:26 版 skill 下创建）：11 个日期主题目录、88 文件映射、11 个新治理文件、引用改写/基线与验证/回滚方案 | 用户更新 skill 后选择按新规范重设计再继续（`DM-15`） | 设计基线；审查输入 | 待 `DM-18` 审查 |
| V5 | 2026-12-24 | 按 15:35 版 skill 原地对齐修订：规范依据改为原地修订 + `## 变更记录` / 基线快照规则；更新 `DM-05`/`DM-06` 为同文件 Version V2；重判基线文件（`BASELINE.md` 当前索引原地更新；Stage 3.6 基线记录与 Retrospective Manifest move-only 历史快照）；引用改写重算为活跃 684 次/65 文件、历史白名单 1228 次/16 文件；更新 §6/§7/§8/§9 脚本与断言、Manifest Version/Updated At、回滚/授权边界；补充本期变更记录 | 用户 2026-12-24 15:35 再次更新 project-execution skill 并要求重新载入后对齐 | 设计规则、统计/白名单、基线处置、验证脚本与执行预期；既有 11 目录/88 文件映射/11 新治理文件/首屏摘要例外/回滚边界不变 | 待 `DM-18` 独立审查与用户批准；本轮仅原地修订两个 V4 文件、不新建 V5 副本 |
| V6 | 2026-12-24 | 按 15:51 命名规范收敛为无版本号单文件 `STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md`；旧 V1～V4 共 8 个副本经用户授权删除（2026-12-24）；重新只读统计当前 84 文件映射/目标目录/文件分布（stage3-7 12 文件），重算旧布局引用 1343/77（活跃改写 684/65；历史白名单 447/10；当前文档自身 212/2）；更新 §3 映射、§4 Manifest 方案、§5 首屏、§6 引用改写、§7 基线与原地修订、§8 执行步骤、§9 验证断言/预期输出（当前 84 ??；L3 前 86 ??；L3 后 97 ??）与 §12 交付物清单 | 用户更新 skill（文件名不带版本号、单文件权威）+ 纠正多版本副本 | 本文件全部映射/统计/验收断言；既有目标 11 目录、11 个新治理文件、基线快照与首屏摘要例外保持不变 | 待 `DM-18` 独立审查；本轮仅原地修订两个无版本号文件 |
| V7 | 2026-12-24 | 关闭独立审查 DM-18 FAIL 的 B-01/B-02/N-01～N-03：B-01 修正 stage3-7 13（L3 前 14）、19 个 stage3-7 DM ID（DM-01～DM-19；可选 DM-20 未启用）、停止条件 86→97、fenced code block 旧前缀 11 处（§6.3 脚本示例）；B-02 新增 §6.5 可执行规则（13 个活跃迁移文件迁移注记改指现行权威设计 §3.2）、§4.4 Manifest 12 处已删除 V1～V3 副本路径改非路径文字，同步 §6.2/§6.3 计数、§9.3/§9.4/§9.5/§9.7 断言、§8 授权范围与 §12 交付物；N-01 文档头状态 UNDER_REVIEW 并对齐 Manifest 标签；N-02 稳定统计排除两当前治理文档（1150/76 = 活跃 684/65 + 白名单 447/10 + DM-18 19/1；当前 201/2 写入前快照动态；docs 963/56 稳定）；N-03 日期证据补现路径；当前 85 文件（72+13）、`72 D + 2 M + 85 ??`；L3 前 86 ??；L3 后 97 ?? | 独立审查 DM-18 结论 FAIL（2 BLOCKING / 3 NON-BLOCKING），按要求原地修复后待增量复审 | 本文件全部映射/统计/白名单/验证断言；V4/V5/V6 历史行不变；仅原地修订 DM-16/DM-17 两个文件 | 待 DM-18 增量复审；未获批 L3/Commit/Push |
