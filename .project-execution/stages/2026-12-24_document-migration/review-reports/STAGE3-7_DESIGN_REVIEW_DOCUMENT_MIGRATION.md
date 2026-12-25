# STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md — 文档迁移设计独立审查报告（DM-18）

> Deliverable ID：`DM-18`（V2） · Stage ID：`stage3-7` · 版本：`V2` · 日期：`2026-12-24`
> 类型：`DESIGN_REVIEW` · 状态：`SUBMITTED`（V2 增量复审已完成，待 Maintainer 同步 Manifest/用户查阅；V2 增量复审结论为 **PASS**，0 BLOCKING / 3 NON-BLOCKING 残留（含 1 项轻微）；V1 原结论 **FAIL** 保留为历史记录）
> 文件名说明：按 2026-12-24 15:51 最新 `artifact-naming.md`，审查报告使用无版本号规范文件名 `STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md`；版本记录在文档元数据与 `## 变更记录` 中，修订原地进行、不新建副本。
> 复审说明：第 1～5 节与附录为 V1 原始审查记录（审查对象为文档内 Version V6 的 `DM-16`/`DM-17`，路径为当时旧嵌套布局；原始发现、证据与结论原文保留不改）。V7 增量复审输入、逐项核对、新发现问题与结论见下文「## 增量复审（V7）」。

## 首屏摘要（面向人）

### V2 增量复审摘要（当前，2026-12-24）

- **一句话结论**：对 `DM-17`/`DM-16` 文档 Version V7 的增量复审结论为 **PASS**（0 BLOCKING / 3 NON-BLOCKING 残留，含 1 项轻微）：V1 的 B-01（旧口径数字/事实）与 B-02（已删除副本死引用与 §9.4 必然失败）均已关闭，N-01～N-03 已处理；仅余 3 项非阻断的文档/断言措辞问题与若干执行现状观察。
- **当前状态**：`DM-16`/`DM-17`（V7）在本次复审期间 SHA-256 未变；仅原地更新本报告（文档内 Version V1 → V2，保留 V1 原文）。用户 2026-12-24 已按 `DM-19` 选择「直接改」跳过复审前置门禁并执行 L3（授权偏离，已记录）；本报告不回滚、不追认执行，仅补做 V7 设计自洽性与 B-01/B-02/N-01～N-03 关闭情况核验。当前工作区 HEAD `6c036ca`、`git status` clean（见增量复审 §D 观察项）。
- **需要你做什么**：查阅本增量复审；如需在规则允许下同步 `MANIFEST.md` 的 `DM-18` Version/Updated At/哈希、将 `DM-16`/`DM-17` 状态由 `UNDER_REVIEW` 更新为已复审/已批准，由 Maintainer 在另行授权后处理。Commit/Push/部署仍未授权。
- **V7 关键结果**：
  1. **B-01 已关闭**：`DM-17:134` 为 `13（L3 前含 DM-19 为 14）`（13 含已创建 `DM-18`，12 个既有 + `DM-18` + `DM-19` = 14）；`DM-17:309/315` 为 19 个 stage3-7 DM ID（`DM-01`～`DM-19`）；`DM-17:809` 停止条件为 `86→97`；fenced code block 旧布局引用实测 11 处，全部位于 `DM-17` §6.3 `PREFIX_MAP` 脚本示例（L409～L428）。
  2. **B-02 已关闭**：新增 §6.5（L444～L467）给出 13 个活跃迁移文件的注记目标替换规则（改指现行设计 §3.2），§4.4（L328）给出 Manifest 12 处已删除副本路径的非路径文字规则；§9.3/§9.4/§9.5/§9.7 断言同步；只读复跑结果 `hist=64 snap=71 dm06=312 dm18=19`、`docs/ 46/240`、`dead_old=[] bad=[]`。
  3. **N-01～N-03 已处理**：`DM-16`/`DM-17` 文档头 `UNDER_REVIEW` 且 Manifest 对应条目/Artifact Name 已对齐；N-02 显式拆分稳定基线 `1150/76` 与写入前动态快照 `201/2`；N-03 日期证据已补现路径（`DM-17:124-125`、`DM-16:211-212`）。
  4. **非阻断残留**：`DM-17` §9.3/§9.4 存在重复 Markdown 代码围栏（L627-628、673-674、679-680、711-712）；§9.7 额外断言“`DM-05` 不再含 `PROVISIONAL` 占位”与 §7.3 保留历史说明的要求措辞冲突（DM-05 V2 在变更记录中仍含 `PROVISIONAL`）；§9.4 预期输出字符串与脚本打印文本不一致。
- **审查结论（V2）**：**PASS**（增量复审；0 BLOCKING / 3 NON-BLOCKING 残留（含 1 项轻微）+ 3 项执行观察）。本报告不替代用户设计批准、L3 执行授权、Commit/Push/部署授权，也不回溯追认执行过程。

### V1 首屏摘要（历史，原文保留）

- **一句话结论**：本次独立审查结论为 **FAIL**（1 轮）：`DM-16`/`DM-17` 的 84 文件映射、目标 11 目录方案、统计口径与最新无版本号规范整体正确，但设计存在 2 项 **BLOCKING** 缺陷——（1）按现设计执行 L3 后，14 个文件会产生指向已删除 V1～V4 文件的死引用，并必然导致 §9.4 验证失败；（2）DM-17 仍残留 3 处旧 88/90 文件口径的数字与 1 处 fenced code block 计数不实。
- **当前状态**：独立 Reviewer 已完成只读核验并仅创建本报告；`DM-16`/`DM-17`（文档内 Version V6）保持未改；工作区未新增/修改其他文件，未执行 Git 写操作。`git status --porcelain --untracked-files=all` 审查前为 `72 D + 2 M + 84 ??`，创建本报告后为 `72 D + 2 M + 85 ??`。
- **需要你做什么**：**暂不批准设计，也不要授权 L3 重整执行（`DM-19`）**；请先让 Maintainer/Designer 修订 `DM-16`/`DM-17`（原地修订，递增文档内 Version 并追加 `## 变更记录`），关闭 2 项 BLOCKING 后再做增量复审。Commit/Push/部署仍全部未授权。
- **关键要点**：
  1. **映射与目标布局通过**：`DM-16`/`DM-17` 的 84 行当前文件映射逐项一致，与 `find .project-execution -type f` 实际清单 0 缺失/0 多余；旧路径/新路径/目标 basename 全部唯一，84 个目标路径无碰撞（3 个项目级固定文档路径不变）；11 个目标日期主题目录计数（1/1/13/6/3/1/1/1/1/41/12）与 11 个新治理文件方案（10 历史阶段 `MANIFEST.md` + `STAGES.md`）自洽。
  2. **统计主体核验通过**：写入 V6 前快照 1343 次/77 文件可由 `/tmp` 只读 V4/V5 备份复核（盘点 89 + 设计 123 = 212，合计 1343/77）；活跃改写 684 次/65 文件、历史证据白名单 447 次/10 文件（64+312+18+53）、非 stage3-7 `docs/` 白名单 240 次/46 文件均与当前只读脚本一致。V6 修订后当前文档自身引用因文本编辑变为 201/2（盘点 84、设计 117），当前全量旧布局引用为 1332/77；属已标注快照的编辑漂移，非计数错误。
  3. **BLOCKING-02（验证/死引用）**：13 个活跃迁移文件的迁移注记仍指向已删除的 `STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V3.md`，按设计前缀映射后仍是死路径；`DELIVERABLE_MANIFEST.md` 中 DM-01/02/08/09/11/12 的路径也指向已删除副本。设计既要求保留这些历史行/更新前缀，又由 §9.4 断言所有非白名单文件路径必须存在，二者矛盾，正确执行也会触发验证失败。
  4. **BLOCKING-01（旧口径数字）**：DM-17 §3.1 仍写 stage3-7 文件数 `16（L3 前…20）`（实际 12 / L3 前 14）、§4.3 写 `20 个 stage3-7 DM ID`（实际 DM-01～DM-19 共 19）、§10 停止条件写 `90→92`（实际 L3 前 86 → L3 后 97）；DM-16/17 还声称 fenced code block 内旧布局引用为 0，实际 DM-17 §6.3 代码块含 11 处旧前缀。
  5. **规范与授权边界基本合规**：无版本号新建、`DM-05`/`DM-06` 保持既有 `_V1.md` 原名并原地修订 V2、Stage 3.6 基线记录与 Retrospective Manifest move-only、`BASELINE.md` 原地更新、首屏摘要回填例外/目录日期/历史 Manifest Status/逐字快照等均已列为用户确认项；当前未授权 L3、Commit/Push/部署，设计未越权执行。
- **未决问题 / 风险**：先修复上述 2 项 BLOCKING；另有 3 项 NON-BLOCKING（Manifest 状态/Artifact Name 标签不一致、V6 后计数快照差异说明、日期证据引用旧文件名）建议一并处理；所有用户确认项仍需用户在设计批准时选择。
- **审查结论**：**FAIL**（BLOCKING 2 项 / NON-BLOCKING 3 项）。本报告不替代用户设计批准、L3 执行授权（`DM-19`）、Commit/Push/部署授权。

---

## 1. 审查对象、输入版本与 Reviewer 独立性声明

### 1.1 审查对象与输入版本（实际路径 / 行数 / 字节数 / 审查前只读 sha256）

- 仓库 / 分支 / HEAD：`/data/workspace/crypt-exchange`；分支 `stage3-design`；HEAD `cd03160e20f1a6525420ecbdabee1c3018236442`（`cd03160`）。
- 审查对象：
  - `DM-16` 盘点清单（文档内 Version V6）：`.project-execution/stages/stage3/stage3-7/discovery/STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md`：295 行 / 73,107 字节 / `f0dd7b8f21ffd13c6e67bff5436fd76175aa655ad128dab93e61a18819454ab1`
  - `DM-17` 设计（文档内 Version V6）：`.project-execution/stages/stage3/stage3-7/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md`：865 行 / 141,272 字节 / `4855befc7280086c007d9c291df50a7451a35aac068a243d801677fe9037c994`
- 治理与只读输入：
  - Deliverable Manifest：`.project-execution/stages/stage3/stage3-7/DELIVERABLE_MANIFEST.md`：529 行 / 33,254 字节 / `d767d6a60ae8aea912196240ff6c2a2c836f53ccd9bb587dd271135e0a83383b`
  - `DM-15` 重设计决策：`.project-execution/stages/stage3/stage3-7/decisions/STAGE3-7_DECISION_RECORD_SKILL_UPDATE_REDESIGN_V1.md`：117 行 / 10,932 字节 / `5362ba7e8780ace49c9deeb3425f928a2b5b3618bc0382ef9e10a04a2374b5fa`
  - `DM-05` 实施报告占位：`.project-execution/stages/stage3/stage3-7/implementation-reports/STAGE3-7_IMPLEMENTATION_REPORT_DOCUMENT_MIGRATION_V1.md`：3 行 / 183 字节 / `ac685005738244df8f528f5f65204ab865b31e9a0946f91464a5c584894a108c`
  - `DM-06` 基线变更记录：`.project-execution/stages/stage3/stage3-7/baseline/STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md`：414 行 / 119,862 字节 / `55b3560bbe06a5ae05f440acd7b9b3b3cc270ed6588a6529ea537a9a1561b96a`
  - 最新 skill 与模板：`/root/.codebuddy/skills/project-execution/SKILL.md`、`references/output-directory-structure.md`、`artifact-naming.md`、`artifact-lifecycle.md`、`deliverable-ownership.md`、`workflow.md`、`operation-authorization-matrix.md`、`templates/document-migration-inventory.md`、`templates/engineering-document.md`、`templates/deliverable-manifest.md`（只读核对 2026-12-24 最新规范）。
  - `/tmp/stage3-7-multiversion-backup-1798099225/`：旧 V1～V4 备份，仅作只读血缘/快照复核，不是仓库现存内容。

### 1.2 Reviewer 独立性声明

- 本报告由未参与本任务盘点、设计、修订或实施的独立 Reviewer agent 编写；审查仅基于只读文件、实际运行的只读命令与只读 Python 输出。
- 审查期间未修改、移动、删除 `DM-16`、`DM-17`、`DM-15`、Deliverable Manifest、`DM-05`/`DM-06`、`AGENTS.md`、`CHANGELOG.md`、任何历史文档或代码；仅创建本报告文件 `STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md`。
- 未执行任何 Git 写操作（无 `git add/commit/mv/reset/checkout/stash` 等）；所有 `/tmp` 辅助只读脚本已清理。
- 所有命令结果与数字均来自本轮实际执行；未伪造历史、哈希或运行结果。

---

## 2. 实际执行的只读核验命令与结果摘要

> 均在 `/data/workspace/crypt-exchange` 只读执行；`find`/Python 仅打印结果，不改仓库。

| # | 核验命令 / 脚本（摘要） | 实际结果 |
|---|---|---|
| 1 | `git status --porcelain --untracked-files=all \| awk '{print $1}' \| sort \| uniq -c` | `72 D`、`2 M`、`84 ??`（合计 158 项）；`git diff --cached --stat` 为空；`docs/` 不存在；`find .project-execution -type f \| wc -l` = **84**；`stage3-7` 现存 **12** 个文件 |
| 2 | `git diff --name-only -- ':!docs'` / `git diff --numstat -- AGENTS.md CHANGELOG.md` | 仅 `AGENTS.md`、`CHANGELOG.md`；numstat 分别 `11/11`、`1/1`；`git diff --stat` 为 `74 files changed, 12 insertions(+), 17819 deletions(-)`；已跟踪文件 147 个 |
| 3 | `find .project-execution -type f \| sort` 与 DM-16/DM-17 映射表解析脚本 | 两表均 **84 行**；与当前实际 84 文件比对 **0 缺失 / 0 多余**；`DM-16` 与 `DM-17` 84 行单元格逐项完全一致；旧路径唯一 84/84；新路径唯一 84/84；目标 basename 唯一 84/84；目标已存在仅 3 个项目级固定文档（路径不变） |
| 4 | 映射目标分组统计脚本 | 11 个目标阶段目录计数：stage2-1=1、stage2-2=1、stage2-3=13、stage3=6、stage3-1=3、stage3-2=1、stage3-3=1、stage3-4=1、stage3-5=1、stage3-6=41、stage3-7=12；项目级固定文档 3 个；目标路径 84 个唯一、无碰撞 |
| 5 | 旧盘点/设计副本检查 | 仓库内不存在 `*_INVENTORY_V[1-4].md`、`*_DESIGN_DOCUMENT_MIGRATION_V[1-4].md`；`/tmp/stage3-7-multiversion-backup-1798099225/` 仅位于仓库外 |
| 6 | 旧布局引用统计脚本（正则 `\.project-execution/stages/(?:stage2\|stage3)(?:/\|[^A-Za-z0-9_-])`，范围 `.project-execution/` 84 文件 + `AGENTS.md`/`CHANGELOG.md`） | **写入 V6 前快照已复核**：V4/V5 备份盘点 89 + 设计 123 = 212/2；合计 1343/77 = 活跃 684/65 + 历史白名单 447/10 + 当前文档 212/2。**V6 修订后当前实际**：全量 **1332 次/77 文件**；活跃改写 **684 次/65 文件**（62 活跃迁移/项目级 630 + Manifest 38 + 根配置 16）；历史白名单 **447 次/10 文件**（7 现存历史治理 64 + DM-06 312 + Stage 3.6 基线 18 + Retrospective Manifest 53）；当前治理文档自身 **201 次/2 文件**（盘点 84、设计 117） |
| 7 | 逐文件声明计数与映射“N 处旧布局路径”比对脚本 | 84 行中除 2 个当前无版本号治理文档（按快照单独统计、未在列中声明数）外，所有单文件声明计数与实际旧布局引用数 0 差异；Manifest 38、DM-06 312、各历史治理文件 8/6/5/5/9/16/15、快照 18/53、项目级 8/11/5 均吻合 |
| 8 | `docs/` 残留统计脚本（`docs/` 字面计数） | 非 stage3-7 文件 **240 次/46 文件**；stage3-7 总计 **759 次/11 文件**（历史 9 文件 712 + 当前治理文档 47 = 盘点 11 + 设计 36）；V6 前快照为 758（当前文档 46 = 11+35）；仓库内 `.project-execution/` 之外 `docs/` 字面引用 **0**；`AGENTS.md`/`CHANGELOG.md` 中 `docs/` 字面 0 |
| 9 | 文档结构/状态扫描 | `## 首屏摘要（面向人）` 恰有 3 个文件：`DM-15`、`DM-16`、`DM-17`；`DELIVERABLE_MANIFEST.md` 有「阶段概览」；其余 80 个文件无首屏摘要；`## 变更记录` 存在于 `DM-16`（L289）、`DM-17`（L859）；`DM-16`/`DM-17` 标题与文件名均为无版本号规范名，文内 Version V6 |
| 10 | 旧版称呼/删除副本引用扫描 | `DM-16` 仅 L294（V5 历史变更记录）出现旧文件名 `` `_V4.md` `` 的历史说明；两份当前文档无将当前文件称为 `_V4.md` 的残留。检查发现旧 V1～V4 路径仍在 13 个活跃迁移文件及 Manifest 历史行中被引用（见 B-02） |
| 11 | `AGENTS.md` / `CHANGELOG.md` 引用核对 | `AGENTS.md` 9 行/14 次（L7 4 处、L111～L116 各 1 处、L127 1 处、L202 3 处）；`CHANGELOG.md` L44 共 2 处；与设计 §6.4 清单一致 |
| 12 | Git 提交日期 / 文档日期证据抽查 | `508ab4e`=2026-12-17、`714ccc5`/`21a5c1c`/`437ab36`/`cfd6481`=2026-12-17、`8f79e36`=2026-12-18、`d4187e4`/`8ab1476`/`4919beb`/`dde668f`=2026-12-19、`62de503`=2026-12-24；stage2-1/2-2 文档头日期 2026-12-16；stage2-3 文档头 3 个 2026-12-16、10 个 2026-12-17；stage3-6 Retrospective Manifest/Decision Record 日期 2026-12-22 |
| 13 | Fenced code block 旧布局引用扫描 | 全仓库 11 处，全部位于 `DM-17` §6.3 Python 代码块 L407～L417（前缀映射示例）；与 `DM-16:63` / `DM-17:381` 声称“旧布局引用位于 fenced code block 者 0”不符（见 B-01） |
| 14 | 删除副本死引用/§9.4 可执行性静态核验脚本 | 13 个活跃迁移文件含指向已删除 `STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V3.md` 的迁移注记路径（如 `STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_1_DOMAIN_APPLY_V1.md:388`、`STAGE3-6_TEST_REPORT_MANAGEMENT_PLANNER_V1.md:163`）；`DELIVERABLE_MANIFEST.md` L26/27/33/34/36/37 与 L57/82/232/257/307/332 含 6 个已删除 V1～V3 路径；按设计前缀映射后，这些路径在目标布局仍不存在（见 B-02） |
| 15 | 名称/编号规则核对 | `DM-18` 预登记路径 `.project-execution/.../review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md` 与 Manifest L482 一致；`DM-19` 预登记路径与 Manifest L507 一致；均无版本后缀；`DELIVERABLE_MANIFEST.md`→`MANIFEST.md`、10 历史 `MANIFEST.md`、`STAGES.md` 方案均为无版本名；`STAGES.md` 当前不存在；4 个既有 `FINAL` 冻结名白名单命中实际 4 个文件 |

---

## 3. 逐项核验结论与问题清单

### 3.1 核验项通过/不通过总览

| 核验维度 | 结论 | 说明 |
|---|---|---|
| 现状与边界（工作区/84 文件/stage3-7 12 文件/8 旧副本删除/无其他改写） | **通过** | 实际命令与设计声明一致；`docs/` 不存在；仅既有 AGENTS/CHANGELOG diff |
| 84 文件映射完整性与唯一性、DM-16/DM-17 一致性 | **通过** | 两表 84 行单元格完全一致；0 缺失/0 多余/无碰撞；11 目录计数一致 |
| 3 项目级固定文档 / `MANIFEST.md` 改名 / 11 新治理文件方案 | **通过** | 3 固定路径不变；10 历史 `MANIFEST.md` + `STAGES.md` 均为无版本名；DM-18/19 路径与 Manifest 一致 |
| 既有 `_V1` 历史文件保留原名与 DM-05/DM-06 原地修订方案 | **通过** | 符合 15:51 规范及 M-01 裁定；未新建副本 |
| 统计主体（684/65、447/10、240/46、旧快照 1343/77）与规范 | **通过（快照有编辑漂移）** | V6 前快照可由 `/tmp` 备份复核；当前 1332/77 为文档自引编辑漂移，见 N-02 |
| 引用改写算法可执行性、AGENTS/CHANGELOG 清单 | **通过** | 前缀长度降序单次替换、边界安全、不二次替换；清单位置与次数核对一致 |
| 旧 V1～V4 删除后的残留引用处理与 §9.4 可执行性 | **不通过（BLOCKING B-02）** | 13 个活跃文件 + Manifest 6 处已删除路径导致死引用与 §9.4 必然失败 |
| §9 验证断言与预期 `git status` 自洽性 | **不通过（BLOCKING B-01/B-02）** | 文件数/90→92 旧口径 + §9.4 死引用矛盾；其余 86/97、`72 D + 2 M + 97 ??` 等算术正确 |
| 最新规范合规性（无版本名/原地修订/首屏/变更记录/基线快照/授权边界） | **基本通过** | 用户确认项已如实列 8 项；未越权；Manifest 标签/状态小不一致见 N-01 |
| 产物质量（DM-16 模板字段、DM-17 结构/可读性/交叉引用） | **基本通过** | 结构清晰、首屏与变更记录完整；存在 B-01 旧口径残留，需修正 |

### 3.2 BLOCKING 问题（必须修复后方可通过）

#### B-01 多处 V6 残留旧口径数字/事实，与当前 84 文件状态矛盾（数据一致性）

- **级别**：BLOCKING
- **位置与证据**：
  1. `.project-execution/stages/stage3/stage3-7/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md:133`：stage3-7 目标行写 `现有文件数 = 16（L3 前含 DM-16～19 为 20）`；实际当前 stage3-7 为 **12** 个文件，L3 前再创建 DM-18/DM-19 后为 **14** 个（与 `DM-16:14`、`DM-16:229`、`DM-17:91`、`DM-17:139` 的 84 行映射及 `DM-16:278` 的 `12（L3 前…14）` 矛盾）。
  2. `.project-execution/stages/stage3/stage3-7/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md:313`：写 `20 个 stage3-7 DM ID（L3 时）`；Deliverable Manifest 实际登记为 `DM-01`～`DM-19` 共 **19** 个（Manifest L26～L44），可选 `DM-20` 尚未登记且按设计默认不启用。
  3. `.project-execution/stages/stage3/stage3-7/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md:768`：立即停止条件写 `90→92 预期文件数不符`；当前 `.project-execution/` 为 84，L3 前（创建 DM-18/19）为 **86**，L3 后为 **97**（与 §9.1 L537、§9.6 L707/L715、§10 L774 的 86/97 口径不一致），该停止条件按当前设计永远不会与正确执行结果匹配。
  4. `.project-execution/stages/stage3/stage3-7/discovery/STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md:63` 与 `.project-execution/stages/stage3/stage3-7/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md:381`：声称“旧布局引用位于 fenced code block 者 **0**”；实际 `DM-17` §6.3 的 Python 代码块 L407～L417 含 **11** 处旧布局前缀（`.project-execution/stages/stage3/stage3-7/` 等）。该声明与文档自身内容不符。
- **影响**：V6 从 88 文件旧口径改为 84 文件时遗漏更新；文件数/ID 数事实错误会误导 L3 实施前预检与停止判断，破坏设计内部一致性；验证断言与运行预期不可靠。
- **整改要求**：
  - 将 `DM-17` L133 改为 `12（L3 前含 DM-18/DM-19 为 14）`；
  - 将 L313 改为 `19 个 stage3-7 DM ID（DM-01～DM-19；可选 DM-20 未启用）`（若用户另行启用 DM-20 再同步）；
  - 将 L768 停止条件改为与 §9.1/§9.6 一致的口径（例如 `86→97 预期文件数不符` 或明确“L3 前 86 / L3 后 97”）；
  - 将 fenced code block 计数表述改为 11 处（标注为 §6.3 脚本示例）或限定统计范围（如“除本设计脚本示例外 0”），并在盘点/设计重新核对全部旧 88/90 口径残留。
  - 修订采用原地更新（`DM-16`/`DM-17` 文件名不变、文档内 Version 递增、追加 `## 变更记录`）。

#### B-02 已删除 V1～V4 的引用未处置：产生死引用且 §9.4 验证必然失败（正确性/验证不可执行）

- **级别**：BLOCKING
- **位置与证据**：
  1. **活跃迁移文件 13 个**：12 个 stage2-3 文档 + `.project-execution/stages/stage3/stage3-6/test-reports/STAGE3-6_TEST_REPORT_MANAGEMENT_PLANNER_V1.md` 的迁移注记均指向已删除的 V3 设计文件，例如：
     - `.project-execution/stages/stage2/stage2-3/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_1_DOMAIN_APPLY_V1.md:388`：`... 旧→新路径映射见 .project-execution/stages/stage3/stage3-7/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V3.md §4 与 DM-06`
     - `.project-execution/stages/stage3/stage3-6/test-reports/STAGE3-6_TEST_REPORT_MANAGEMENT_PLANNER_V1.md:163`：同类路径。
     这些文件属于设计 §6.2 的 A1 活跃改写文件；§6.3 规则 4（L429）会把前缀 `.project-execution/stages/stage3/stage3-7/` 替换为 `.project-execution/stages/2026-12-24_document-migration/`，但 `STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V3.md` 已被用户授权删除，结果仍是不存在的死路径；§6.5 L441 也只说明“不再作为当前有效引用”，未给出替换/去除方案。
  2. **Manifest 历史行**：`.project-execution/stages/stage3/stage3-7/DELIVERABLE_MANIFEST.md` 表格行 L26（DM-01）、L27（DM-02）、L33（DM-08）、L34（DM-09）、L36（DM-11）、L37（DM-12）及详情 Relative Path L57/L82/L232/L257/L307/L332 指向已删除的 V1～V3 盘点/设计副本。设计 §4.4（L325～L326）要求“完整保留 DM-01～DM-19 全部表行与详情；不删除任何历史行”并“更新每条 Relative Path 为新布局实际路径”，但对已删除文件不存在“新布局实际路径”。
  3. **验证断言与设计矛盾**：§9.3（L607～L631）只允许白名单内旧布局路径；§9.4（L653～L677）扫描所有非 `allow_base` 文件（`MANIFEST.md` 与上述 13 个活跃文件均不在 `allow_base`）的 `.project-execution/...` 路径 token 并要求全部存在。按当前设计正确执行后，上述 13 个文件与 Manifest 中 6 个已删除路径都会成为 `bad`，§9.4 必然 `AssertionError`；若保留旧前缀不替换，则 §9.3 又会失败。两处断言无法同时通过。
- **影响**：设计承诺“活跃引用全部解析”与“不将已删除 V1～V4 作为现存对象”无法同时成立；L3 按设计执行后在验证阶段必然失败或被迫手工放宽断言；14 个文件会留下指向已删除文档的死导航链接（其中 Manifest 为阶段治理入口）。
- **整改要求**：
  - 明确这 13 个活跃迁移文件中 V3 设计路径的处理规则（例如：迁移注记改指向现行无版本号 `STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md`，或以非路径文本标注“旧 V3 设计已删除，见变更记录/当前设计”），并把该内容变更纳入 §6.2/§6.3 改写范围、计数与 §9.5 反向映射校验（不能再按“纯前缀改写”断言逐字节可逆）；若超出前缀改写需在设计中明确授权边界。
  - 明确 Manifest 中已删除 DM-01/02/08/09/11/12 的 `Relative Path` 表达（例如保留历史事实但改为非路径文本“已删除（原 V1/V2/V3 副本，见变更记录）”，不产生 `.project-execution/...` 可解析 token），并同步 §4.4、§9.3、§9.4 的规则/断言与 §9.7。
  - 在修改后重新以只读脚本验证：活跃文件与新增治理文件无不存在路径；`§9.3` 历史计数（64/71/312/240）仍成立；在 `/tmp` 副本模拟 §9.1～§9.7 可全部通过；补充对应迁移注记/Manifest 历史说明的用户确认或 `DM-19` 授权范围。

### 3.3 NON-BLOCKING 问题（记录为后续改进，不单独阻断）

#### N-01 Manifest 状态与 Artifact Name 标签不一致

- **级别**：NON-BLOCKING
- **证据**：
  - `DM-16:4` 与 `DM-17:4` 文档头状态写 `IN_PROGRESS`；Manifest 摘要表 L41/L42 与详情 L437/L462 将 `DM-16`/`DM-17` 登记为 `UNDER_REVIEW`。状态权威来源是 Manifest，文档头自述应与进度一致（当前独立审查已开始）。
  - Manifest 详情 L430 `Artifact Name：文档迁移盘点清单 V4`、L455 `Artifact Name：文档迁移设计 V4（新规范布局适配）`，而摘要表 L41/L42 已更新为“单文件权威/无版本号”表述；V4 标签会让读者误以为当前仍是 V4 副本（路径/Version V6 本身正确）。
- **影响**：轻微治理可读性/状态口径不一致，不影响路径、版本号与映射正确性。
- **建议**：Maintainer 在 L2-DOC 维护时将 Manifest 详情的 Artifact Name 统一为当前单文件名称，并将文档头状态与 Manifest `UNDER_REVIEW`（或后续 `ACCEPTED` 等实际状态）对齐；不改变设计实质。

#### N-02 V6 修订后自引用计数漂移应注明实际值

- **级别**：NON-BLOCKING
- **证据**：设计中的 `1343 次/77 文件`、`当前治理文档自身 212 次/2 文件`、旧 `docs/` stage3-7 合计 `758 次/11 文件（46 次/2）` 与 `/tmp` V4/V5 备份一致（89+123=212，11+35=46），并已标注“写入 V6 前快照”，复核通过；但 V6 文本编辑后当前实际为：全量 **1332 次/77 文件**，当前文档自身 **201 次/2 文件**（盘点 84、设计 117），stage3-7 `docs/` 字面 **759 次/11 文件**（当前文档 47 = 11+36）。活跃 684/65、历史白名单 447/10、非 stage3-7 `docs/` 240/46 不变。
- **影响**：读者按当前仓库重新运行统计会看到与数字 1343/212/758 的差异（差 11/11/1 次），已由“写入前快照”部分解释，且 §9.3 只断言 64/71/312/240，不影响验证执行；但理解成本增加。
- **建议**：在 `DM-16`/`DM-17` 统计处补一句“V6 编辑后当前值 1332/77、当前文档自身 201/2、stage3-7 docs 759/11”或统一标注快照时点与当前值，减少复核歧义。

#### N-03 日期证据表引用旧文件名，建议标注现路径

- **级别**：NON-BLOCKING
- **证据**：`DM-16:209` 以 `STAGE2_DESIGN_REPORT.md` 文档头日期作为 stage2-1 目录日期证据；该文件是迁移前旧名，当前实际文件为 `.project-execution/stages/stage2/stage2-1/design/STAGE2-1_DESIGN_ORDER_EVENT_PERSISTENCE_V1.md`（文档头日期同为 `2026-12-16`，已抽查核实）。
- **影响**：追溯时无法按该文件名直接定位（但在 `DM-06` 历史矩阵可查）；不影响日期取值正确性。
- **建议**：在证据表标注“原 `docs/STAGE2_DESIGN_REPORT.md`（现 `.../STAGE2-1_DESIGN_ORDER_EVENT_PERSISTENCE_V1.md`）”，便于核验。

---

## 4. 规范符合性与用户待确认事项核对

- **最新 skill 15:51 规则落实**：新建无版本号、既有带 `_V1` 后缀文档保持原名不批量改名、同一产物原地修订 + 文档内 Version + `## 变更记录`、基线快照不锁定文档、`ARCHIVED`/`Supersedes`/`Superseded By` 非每次必需——设计整体落实；本轮仅原地修订 `DM-16`/`DM-17` 两个无版本号文件；旧 V1～V4 共 8 个副本已删除（仓库内确认不存在，`/tmp` 有备份）。无新建带版本号副本的计划。
- **基线与历史处理**：`BASELINE.md` 当前索引原地更新路径 + 首屏摘要 + `## 变更记录` 保留原 Baseline ID/Commit/Freeze；Stage 3.6 基线记录与 Retrospective Manifest 按历史快照 move-only（不改写正文/不追加 §6/§17）；`DM-06` 既有 `_V1.md` 保持原名、原地修订 V2 并保留首次迁移矩阵/白名单（312 次）；`DM-05` 保持 `_V1.md` 文件名、占位原地替换为最终报告 V2；符合最新 skill 与 M-01 历史裁定（M-01 原有追加 §5/§16 已在前序 V3 事实中保留，本设计不追加新章节并在用户确认项 #7 明确）。
- **需用户确认项（均已如实列出，未发现越权替用户决定实质事项）**：
  1. 72 个历史迁移文件及既有历史文件是否不回填首屏摘要/`## 变更记录`（默认不回填，备选 A 仅 4 个现行契约 / 备选 B 独立任务）——DM-16 §3.4 #1、DM-17 §5.2/§11 #1；
  2. 目录日期取值（stage2-3 建议 2026-12-16 备选 12-17；stage3-6 建议 2026-12-22 备选 12-24；精确创建日 `UNKNOWN`）——DM-16 §3.4 #2、DM-17 §3.1/§11 #2；
  3. 是否为 10 个历史阶段补建 `MANIFEST.md`，及无生命周期证据产物 `Status=UNKNOWN`（`ARCHIVED` 可选）——DM-16 §3.4 #3、DM-17 §4.1/§4.3/§11 #3；
  4. `DELIVERABLE_MANIFEST.md` 重命名保留 vs 另存 `DM-20` 逐字快照（默认不另存）——DM-16 §3.4 #4、DM-17 §4.4/§11 #4；
  5. 二次迁移 ID `MIG-DOC-2026-12-24-002` / `BL-MIG-DOC-2026-12-24-002`——DM-16 §3.4 #5、DM-17 §11 #5；
  6. 历史白名单 447 次/10 文件不改、活跃 684 次/65 文件改写、当前文档 212 次/2 文件放行——DM-16 §3.4 #6、DM-17 §11 #6；
  7. Stage 3.6 基线记录/Retrospective Manifest 作为历史快照 move-only、是否另立新基线记录——DM-16 §3.4 #7、DM-17 §7.4/§11 #7；
  8. 旧 V1～V4 `/tmp` 备份清理时机——DM-16 §3.4 #8、DM-17 §11 #8。
- **验证/回滚/授权边界**：设计明确当前仅 L1/L2-DOC，L3 需 `DM-19` 单独授权，Commit/Push/合并/部署仍 `NOT_GRANTED`；执行步骤禁止 Git 写命令，备份/回滚仅文件系统并校验 SHA-256，不使用 `git reset/checkout/clean/stash`；回滚口径与 86/L3 后 97 基本一致（除 B-01 的 `90→92` 旧口径需修）。修正 B-01/B-02 后在正确执行结果下，§9.1/9.2/9.3/9.4/9.5/9.6/9.7 的预期文件数 97、`git status` `72 D + 2 M + 97 ??`（L3 前 86 ??，当前 84 ??，创建 DM-18 后 85 ??）算术自洽；其中 §9.4 必须先按 B-02 修订否则不能通过。

---

## 5. 审查结论与进入 L3 前置条件

- **审查结论**：**FAIL**（本轮独立设计审查，1 轮；BLOCKING 2 项 / NON-BLOCKING 3 项）。
- **进入用户设计批准与 L3（`DM-19`）前必须先完成**：
  1. 修复 **B-01**：更新 DM-17 L133/L313/L768 与 fenced code block 计数声明，消除旧 88/90 口径残留；重新核对全部数字与 DM-16/DM-17 一致性；以原地修订方式更新两个无版本号文件、文档内 Version 递增并追加 `## 变更记录`。
  2. 修复 **B-02**：为 13 个活跃迁移文件的已删除 V3 设计引用与 Manifest 中 DM-01/02/08/09/11/12 的已删除路径给出明确处置（不留无效路径 token/D 死链），同步 §6.2/§6.3 计数、§9.3/§9.4/§9.5 断言与 Manifest 规则，必要时在用户确认或 `DM-19` 授权范围中列明迁移注记修订。
  3. 提交修订后的 `DM-16`/`DM-17`（同一文件、Version V7，或按实际递增版本）由独立 Reviewer 做一轮增量复审（仅复核变更区域与相关断言）；复审通过后，仍需用户单独作出**设计批准**与 **L3 重整执行授权（`DM-19`）**，方可进入执行。
- **本审查不替代**：
  - 用户的设计批准（当前未取得）；
  - L3 产物目录重整执行授权（`DM-19` 尚未创建/未授权）；
  - Git Commit / Push / 合并 / 部署授权（均 `NOT_GRANTED`）。

---

## 附录：关键核对明细与追溯

- 审查对象版本：`DM-16` 文档 Version `V6`（无版本号文件名）；`DM-17` 文档 Version `V6`（无版本号文件名）；Manifest 中两者状态 `UNDER_REVIEW`、Version `V6`。
- 关键 SHA-256（审查前只读）：
  - `DM-16` `STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md`：`f0dd7b8f21ffd13c6e67bff5436fd76175aa655ad128dab93e61a18819454ab1`
  - `DM-17` `STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md`：`4855befc7280086c007d9c291df50a7451a35aac068a243d801677fe9037c994`
  - `DELIVERABLE_MANIFEST.md`：`d767d6a60ae8aea912196240ff6c2a2c836f53ccd9bb587dd271135e0a83383b`
- 目标 11 目录校验：`^2026-\d{2}-\d{2}_[a-z0-9]+(?:-[a-z0-9]+)*$` 全部满足；目录名唯一；其中 `stage2-1`=1、`stage2-2`=1、`stage2-3`=13、`stage3`=6、`stage3-1`=3、`stage3-2`=1、`stage3-3`=1、`stage3-4`=1、`stage3-5`=1、`stage3-6`=41、`stage3-7`=12，项目级 3。
- 新增治理文件 11 个方案（DM-16 §2.1、DM-17 §4）：`GOV-01` `project-management/STAGES.md` + `GOV-02`～`GOV-11` 十个历史阶段 `MANIFEST.md`（stage2-1/2-2/2-3、stage3、stage3-1～3-6）；stage3-7 `MANIFEST.md` 由现有 `DELIVERABLE_MANIFEST.md` 重命名承接。
- 既有历史文件名保持：`STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V1/V2/V3.md`、`STAGE3-7_DECISION_RECORD_*_V1.md`（4 个）、`STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md`、`STAGE3-7_IMPLEMENTATION_REPORT_DOCUMENT_MIGRATION_V1.md` 及 Stage 3.6 V1/V2 等保持原名 move-only；4 个 `FINAL` 冻结名白名单保留。

## 增量复审（V7）

### A. 复审输入、只读命令与独立性声明

- **复审时间**：2026-12-24（关键只读命令执行于 `2026-12-24T16:47:52+08:00`）。
- **仓库 / 分支 / HEAD**：`/data/workspace/crypt-exchange`；分支 `stage3-design`；`git log -1 --oneline` = `6c036ca (HEAD -> stage3-design) Normalize project-execution artifacts to date-topic stage layout`；`git status --porcelain --untracked-files=all` 审查前为空（clean）。
- **复审输入（实际路径 / 行数 / 字节数 / 审查前只读 SHA-256）**：
  - `DM-16` 盘点清单（文档内 Version V7）：`.project-execution/stages/2026-12-24_document-migration/discovery/STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY.md`：**299 行 / 80,244 字节 / `9f4a8c5e957b237832881666faacb4c5610da1913b539e1e4f915ad029352e78`**
  - `DM-17` 设计（文档内 Version V7）：`.project-execution/stages/2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md`：**909 行 / 161,040 字节 / `ab30985910a99aa8ac92a32bd4d5ee8faae61dcf09931552219a1b2adee3cee0`**
  - 本报告修改前（V1）：**196 行 / 31,307 字节 / `63c73443c08c3d047995c1b149ebecac2b7f4a336f5d984eafbbeac7427d44e2`**
- **只读参考输入**：`DM-19` `.project-execution/stages/2026-12-24_document-migration/decisions/STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_REORG_EXECUTION.md`（用户「直接改」「不回填」「不补建历史 Manifest」授权偏离记录）；`.project-execution/stages/2026-12-24_document-migration/MANIFEST.md`；`DM-05` `.../implementation-reports/STAGE3-7_IMPLEMENTATION_REPORT_DOCUMENT_MIGRATION_V1.md`；`DM-06` `.../baseline/STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md`；当前工作区 `find .project-execution -type f | wc -l` = **87**，11 个日期主题目录。
- **Reviewer 独立性声明**：本复审由未参与本任务盘点、设计、实施、修订的独立 Reviewer 执行；仅使用只读文件读取、只读 `git` 查询、`find`/`grep` 与只读 Python 统计；未执行任何 Git 写操作（无 `add/commit/mv/reset/checkout/stash` 等）；未修改、移动、删除任何其他文件；仅原地更新本文件 `STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION.md`（V1 → V2）。所有数字与命令输出均来自本轮实际执行，未伪造、未改写历史结果。

### B. 对 V1 BLOCKING 问题的关闭核对

#### B-01（已关闭）旧口径数字/事实

| 子项 | DM-17/DM-16 实际文本与证据 | 核对结果 |
|---|---|---|
| stage3-7 文件数 | `DM-17:134`：`13（L3 前含 DM-19 为 14）`；`DM-17:91`：`stage3-7=13`；`DM-16:58`、`DM-16:229`、`DM-16:281` 同为 13 / L3 前 14；`DM-17:15` 的 85 文件 = 72 迁移 + 13 stage3-7、82 移动（69+13）、L3 前再建 `DM-19` 后 83 阶段文件移动 | **关闭**。V7 基准为 `DM-18` 已创建的 85 文件现场：13 含 `DM-18`；12 个既有（`DM-18` 前）+ `DM-18` + `DM-19` = 14，与 V1 时点“12 / L3 前 14”算术一致，无旧 16/20 残留（`grep` 旧数字无匹配） |
| stage3-7 DM ID 数 | `DM-17:309`：`DM-01`～`DM-19`（共 19 个，全局唯一，不重命名；可选 `DM-20` 未启用/未登记）；`DM-17:315`：`19 个 stage3-7 DM ID（DM-01～DM-19；可选 DM-20 未启用，如启用再同步）`；`DM-16:198/239/252` 同为 DM-01～DM-19 | **关闭**。无“20 个 stage3-7 DM ID”残留；`DM-20` 仅作为默认不启用的可选方案出现 |
| 停止条件文件数 | `DM-17:809`：`86→97 预期文件数不符`；`DM-17:562`：`预期 97（L3 前 86 + 10 MANIFEST + 1 STAGES）`；`DM-17:745/753` 预期 `72 D + 2 M + 97 ??`（L3 前 86、当前 85）；`DM-17:815` 回滚预期 86 | **关闭**。`86→97` 与 §9.1/§9.6/§10 口径一致，无 `90→92` 残留 |
| fenced code block 旧前缀 | `DM-16:63` 与 `DM-17:386/407/431` 均写 **11 处**，限定为 `DM-17` §6.3 `PREFIX_MAP` 脚本示例；只读 Python 统计：全文 11 个 fenced 匹配，全部位于 `DM-17:409～428` 的 Python 块（11 个旧前缀定义），其余 fenced 块 0 处 | **关闭**。声明与实际一致 |

#### B-02（已关闭）已删除 V1～V4 副本死引用与验证可执行性

- **§6.5 迁移注记规则（`DM-17:444～467`）**：给出背景、13 个受影响文件及行号（`DM-17:448～460`）、可执行替换规则（L462 将 `STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V3.md` 精确替换为现行无版本号 `STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md`；L463 同句 `§4` → `§3.2`；L464 再做前缀映射；L465 不改其他正文/行号/哈希）、计数与 §9.5 反向映射单列（L466～467）。只读脚本逐项核对 13 个文件存在且对应行含 `旧→新路径映射见`（13/13 `line_ok True`）；当前仓库 13 个迁移注记均已指向 `.project-execution/stages/2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` §3.2。
- **§4.4 Manifest 已删除副本路径规则（`DM-17:323～335`）**：L328 列出 `DM-01/02/08/09/11/12` 的 6 行摘要 + 6 行详情共 12 处路径，统一改为非路径文字 `已删除（原 V1/V2/V3 副本，2026-12-24 用户授权删除并合并至当前权威文件；见 ## 变更记录）`（按行标 V1/V2/V3），保留历史 `ARCHIVED`，明确不保留可解析路径 token；L329 要求其余 `Relative Path` 更新为新实际路径；L330 给出 N-01 标签对齐规则。当前 `MANIFEST.md` 实测 `grep -c '已删除（原 V'` = **12**，且不含 `STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V3.md`。
- **§9 断言同步与只读复跑**：
  - `DM-17 §9.3`（L625～675）：`allow_base` 纳入 `DM-18`/`DM-19`、当前两份治理文档、7 历史治理文件与 2 快照；只读复跑该逻辑结果：`bad=[]`、`hist=64`、`snap=71`、`dm06=312`、`dm18=19`、`docs/ 46 文件/240 次`（全部与断言一致）。
  - `DM-17 §9.4`（L677～713）：扫描所有非 `allow_base` 文件，额外断言不含已删除 V1～V4 副本文件名且所有 `.project-execution/...` token 存在；只读复跑结果：`dead_old=[]`（0）、`bad=[]`（0）。
  - `DM-17 §9.5`（L715～738）：明确 50 个纯路径改写文件 + 13 个迁移注记文件（先反向前缀再反向文件名/§ 编号）、`BASELINE.md`/Manifest/`DM-05`/`DM-06` 受控修订、21 个 move-only 文件；计数 50+13+1+1+2=67 与 86+2=88 文件矩阵算术自洽。
  - `DM-17 §9.7`（L756～798）：断言 Manifest 含 `已删除（原 V` 12 次且不含 V3 文件名、`DM-16`/`DM-17` 含 `Version V7` 与 `状态：`UNDER_REVIEW``；对当前执行结果只读核验通过（Manifest 12 次、V3 文件名 `False`、DM-16/17 头字段均满足）。
- **结论**：B-02 的“13 个迁移注记 + Manifest 12 处”均已从设计规则、计数到验证断言闭环，且可在 L3 后只读复跑通过；**关闭**。

### C. N-01～N-03 处理核对

| 编号 | 核对证据 | 结果 |
|---|---|---|
| N-01 状态 / Artifact Name 一致性 | `DM-16:4`、`DM-17:4` 文档头状态均为 `UNDER_REVIEW`；`MANIFEST.md` 摘要表 `DM-16`/`DM-17` 为 Version V7、Status `UNDER_REVIEW`；详情 L430 `Artifact Name：文档迁移盘点清单（单文件权威）`、L455 `Artifact Name：文档迁移设计（新规范布局适配，单文件权威）`（已无“V4”标签；`grep V4` 仅余历史 DM-10/DM-13 取代说明与 DM-15 备注） | **已处理** |
| N-02 计数快照说明 | `DM-17:378～385`、`DM-16:61～62` 显式拆分“写入本 V7 修订前只读统计”总 `1351/78`、当前治理文档自身快照 `201/2`（`DM-16` 84 + `DM-17` 117）与“不含两份当前治理文档的稳定基线 `1150/76`”（684/65 + 447/10 + 19/1）；`docs/` 稳定基线 `963/56` = 240/46 + 712/9 + 11/1；算术逐项复核一致。V7 编辑后当前实际自引为 `DM-16` 88 + `DM-17` 121 = 209/2，属已标注“写入前快照”的编辑漂移 | **已处理** |
| N-03 日期证据现路径 | `DM-17:124-125`、`DM-16:211-212` 均在原 `docs/...` 文件名后补注现路径（例如 `STAGE2-1_DESIGN_ORDER_EVENT_PERSISTENCE_V1.md`、`STAGE2-2_DESIGN_ORDER_EVENT_MODEL_V1.md`），日期值仍为 2026-12-16 | **已处理** |

### D. 新发现问题与观察项

#### NON-BLOCKING（不阻断 V7 增量复审通过）

- **N-04（格式/可读性）**：`DM-17 §9.3` 与 `§9.4` 存在重复 Markdown 代码围栏——L627 与 L628 连续两个 ` ```bash `、L673 与 L674 连续两个 ` ``` `；L679 与 L680 连续两个 ` ```bash `、L711 与 L712 连续两个 ` ``` `。这会使常见 Markdown 渲染器把 §9.3 后半段及 §9.4 误解析为代码块/破坏后续排版；脚本正文本身仍在，非数据/规则错误。建议后续原地修订时删除重复围栏。
- **N-05（断言措辞）**：`DM-17 §9.7` L798 额外断言“`DM-05` 不再含 `PROVISIONAL` 占位”，但 `DM-17 §7.3` L505 要求 `DM-05` 保留历史说明“2026-12-24 中断前为 3 行 PROVISIONAL 占位”；当前 `DM-05` V2 在 L68（验证说明）与 L82（变更记录）仍含 `PROVISIONAL` 字样。字面 `grep PROVISIONAL` 会误报失败，建议改为“不再以 3 行 `PROVISIONAL` 占位开头/不再为占位文档”。非阻断，因该句为说明性额外断言而非 B-01/B-02 的核心可执行脚本。
- **N-06（预期输出文本不一致，轻微）**：`DM-17 §9.4` 脚本 L709 打印 `OK 9.4 active references resolve and no deleted V1-V4 copy path in active files`，而 L713 预期输出写作 `OK 9.4 active references resolve`（省略后段）；建议统一为完整字符串或使用前缀匹配说明。

#### 执行现状观察（非 `DM-16`/`DM-17` V7 文档缺陷；不改动、不要求回滚）

1. **用户授权范围偏离**：当前 `find .project-execution -type f | wc -l` = **87**（非设计默认方案的 97）；11 个日期主题目录中仅 `2026-12-24_document-migration` 有 `MANIFEST.md`，未补建 10 个历史阶段 `MANIFEST.md`；历史文档未回填首屏摘要/`## 变更记录`。该两项偏离已由 `DM-19` 记录为用户决定；`DM-17` §9 开头（L555）已声明预期计数按默认方案、其他授权范围须先更新预期并记录，故属于用户授权偏离而非 V7 自相矛盾。
2. **Git 状态与授权表述**：当前 HEAD 为 `6c036ca`、工作区 clean，说明目录重整结果已存在于 Git 提交中；这与 `DM-19` “不做 Git 写操作”及 `DM-05` “Commit/Push/部署未执行”的表述不一致（执行层事实偏差，超出 DM-17/DM-16 V7 设计核对范围）。建议 Maintainer 核实提交授权来源并在 `DM-05`/Manifest 如实记录；本复审不执行任何 Git 写操作、不建议回滚。
3. **本次复审导致的后续同步事项**：本次按要求原地更新 `DM-18`（V1 → V2）后，本文件 SHA-256 与行数/字节数已变化；`MANIFEST.md` 仍登记 `DM-18` Version `V1`（超出本次仅修改 DM-18 的授权范围，未改）。V7 §9.3/§9.5/§9.7 中关于 `DM-18` 19 处旧布局引用及“字节不变”的断言仅对应 L3 执行时点；本次复审正文避免新增旧布局前缀，实测旧布局引用仍为 19 处，但文件字节已变，需 Maintainer 按 L2-DOC 授权同步 Manifest 的 Version/Updated At/哈希。

### E. 增量复审结论

- **结论：PASS**（增量复审；**0 BLOCKING** / 2 项 NON-BLOCKING 残留 N-04～N-05 + 1 项轻微 N-06，另有 3 项执行现状观察）。
- **关闭情况**：V1 **B-01 已关闭**；V1 **B-02 已关闭**；N-01、N-02、N-03 均已处理。
- **说明**：本结论仅针对 `DM-16`/`DM-17`（文档 Version V7）作为设计/盘点文档的正确性、内部自洽性及对 V1 问题的关闭情况；不因用户已跳过复审或已执行 L3 而追认执行过程，也不替代用户设计批准、L3 执行授权（`DM-19`）、Commit/Push/部署授权。N-04/N-05/N-06 非阻断，建议后续修订一并清理。

---

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 初版：独立审查 `DM-16`/`DM-17`（文档内 Version V6），完成只读命令/脚本核验，记录 2 项 BLOCKING（B-01 旧口径数字/事实、B-02 删除副本死引用与 §9.4 必失败）与 3 项 NON-BLOCKING，结论 **FAIL** | 用户 2026-12-24 更新 skill 并按新规范重设计（`DM-15`），需独立审查 `DM-16`/`DM-17` 后方可申请设计批准与 L3 重整授权（`DM-19`） | 仅新增本审查报告；不修改被审查文件、Manifest、决策记录或其他文件 | Reviewer 独立审查完成，待 Maintainer 验证与用户查阅；本报告不替代用户设计批准、L3 执行授权、Commit/Push/部署授权 |
| V2 | 2026-12-24 | 原地增量复审 `DM-16`/`DM-17` 文档 Version V7：记录输入行数/字节/SHA-256 与独立性声明，逐项核对并确认 B-01、B-02 关闭与 N-01～N-03 已处理，记录 2 项 NON-BLOCKING 残留（N-04 重复代码围栏、N-05 `PROVISIONAL` 断言措辞）与 1 项轻微不一致（N-06 预期输出文本）及 3 项执行现状观察，结论 **PASS**；保留 V1 全部原文并追加本节，文档头/首屏更新为 V2 当前状态 | 用户在 `DM-19` 选择「直接改」先执行 L3 后要求补做 V7 增量复审；按任务要求仅原地更新 DM-18 报告（V1 → V2） | 仅本审查报告；`DM-16`/`DM-17` V7 及其他文件未改，未执行 Git 写操作 | Reviewer 独立增量复审完成，结论 PASS（0 BLOCKING）；待 Maintainer 同步 Manifest 的 DM-18 Version/哈希与用户查阅；不替代用户设计批准、L3/Commit/Push/部署授权 |
