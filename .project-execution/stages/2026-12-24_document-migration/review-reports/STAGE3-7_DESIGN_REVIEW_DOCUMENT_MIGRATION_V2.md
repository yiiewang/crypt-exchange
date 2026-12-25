# STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V2.md

## 0. 文档头

- Review ID：`DM-10` / `REV-STAGE3-7-DOCMIG-DESIGN-02`
- Task ID：`PE-DOC-MIGRATION-001` Rev 1（Stage 3.7 文档迁移任务；设计复审 `DM-10`）
- 文档类型：`DESIGN_REVIEW`（独立设计复审报告，V2）
- Reviewer 身份与独立性声明：本报告由独立 Reviewer agent 编写；该 Reviewer 未参与本任务的盘点、设计、修订或实施，未受 Designer 或 Maintainer 设计结论影响；审查仅基于只读输入、实际只读命令/只读 Python 输出与实际复核结果。审查期间未修改、移动或删除 `DM-08`、`DM-09`、Manifest、Decision Record、`DM-01`/`DM-02`/`DM-03` 或任何其他既有文件，未执行任何 Git 写操作；仅创建本报告文件。
- 审查日期：2026-12-24（精确时刻 `UNKNOWN`）
- 仓库 / 分支 / HEAD：`/data/workspace/crypt-exchange`；分支 `stage3-design`；HEAD `cd03160`（`Record Stage 3.6 baseline commit and push evidence`）
- 输入版本（实际路径 / 行数 / 字节数 / 审查前只读 sha256；均实际存在且可访问）：
  - `DM-08` `.project-execution/stages/stage3/stage3-7/discovery/STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY_V2.md`：216 行 / 45,750 字节 / `680a9d78f1a220cfcd53886b7a9951c7c9288f27c2ee771d9aff90b777105363`
  - `DM-09` `.project-execution/stages/stage3/stage3-7/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V2.md`：1403 行 / 218,643 字节 / `7882b86bf99e95c82bcc5af3f3689f142780d94e298e4bcf5cbd3df21e1ec1b4`
  - Deliverable Manifest：`.project-execution/stages/stage3/stage3-7/DELIVERABLE_MANIFEST.md`：288 行 / 16,593 字节 / `bbeb6627ff0ee126ee495d0caf26b9ef415656c2ea661ef40c600bd28bd642c1`（审查前已由 Maintainer 更新）
  - `DM-07` `.project-execution/stages/stage3/stage3-7/decisions/STAGE3-7_DECISION_RECORD_DESIGN_REVIEW_RULING_V1.md`：82 行 / 7,829 字节 / `f4fe5d2fa62a57ebc48222f728ac2bbcacc9e90ff466d787fac632221fa93d0f`
  - `DM-04` `.project-execution/stages/stage3/stage3-7/decisions/STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_SCOPE_V1.md`：78 行 / 6,520 字节 / `61902a7bd15d9dca95ecf426af3b137169c7f8f99387278fbe4cc0d640d7372f`
  - `DM-03` `.project-execution/stages/stage3/stage3-7/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V1.md`：282 行 / 44,119 字节 / `cf94612ae19103f93f23b9f13a73ef3b7cbdc97d6fa9a1b43ec2debf4d209fff`
  - `DM-01` `.project-execution/stages/stage3/stage3-7/discovery/STAGE3-7_DISCOVERY_DOCUMENT_MIGRATION_INVENTORY_V1.md`：165 行 / 33,732 字节 / `77dd6dd1992474fb40229389a4a84c3fd9132dcc54e6910aa9730e18ff4dfda8`
  - `DM-02` `.project-execution/stages/stage3/stage3-7/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION_V1.md`：496 行 / 78,291 字节 / `bbf886f62cf5e10625435d26893c3413db426c74c0d568d4650c87c78fb67c38`
  - 规范/模板只读输入：`/root/.codebuddy/skills/project-execution/references/output-directory-structure.md`（137 行）、`artifact-naming.md`（102 行）、`artifact-lifecycle.md`（86 行）、`deliverable-ownership.md`（144 行）、`operation-authorization-matrix.md`（45 行）；`templates/document-migration-inventory.md`（47 行）
- 运行模式：`FLEXIBLE`（依据 `DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23`）
- 授权边界：本次审查仅属设计阶段 `L2-DOC` 只读审查与报告创建；`FLEXIBLE` 不覆盖 L3。当前未授权迁移执行（移动/重命名/引用改写/基线变更）、Commit、Push、合并或部署。

---

## 1. 审查对象与范围

审查对象为 Stage 3.7 文档迁移任务的 V2 盘点与设计：

1. `DM-08`（盘点清单 V2）是否按 `templates/document-migration-inventory.md` 覆盖 `docs/` 全部 72 个已跟踪文件与全部要求字段，映射与 `DM-09 §4` 是否逐项一致；
2. `DM-09`（设计 V2）是否解决 `DM-03` 的 4 MAJOR / 6 MINOR，是否准确落实用户 `DR-DOC-MIG-2026-12-24-002`（`DM-07`）裁定；
3. 逐项独立核验：现状与边界、72 项映射与命名、FINAL 白名单、引用统计与 §12 白名单枚举、混合行/H1/历史 SHA 处理、基线迁移记录方案与 `DM-06` 预登记、§8 验证命令可执行性、回滚/授权边界；
4. 本次审查不执行迁移、不改写任何文档内容、不做 Git 写操作；仅创建本报告文件。所有统计、映射、行号、token 与哈希均由独立只读命令/脚本复核，不以被审查文档声明替代证据。

---

## 2. 实际执行的只读核验命令与结果摘要

以下均为审查期间在 `/data/workspace/crypt-exchange` 实际执行的只读命令或只读 Python 统计（不写仓库文件）。

### 2.1 工作区、现状与边界

| 命令 / 检查 | 实际输出 / 结果 |
|---|---|
| `git rev-parse --short HEAD` / `git branch --show-current` | `cd03160` / `stage3-design` |
| `git status --porcelain --untracked-files=all`（审查前） | 仅 `.project-execution/stages/stage3/stage3-7/` 下 **8 个**未跟踪文件：`DELIVERABLE_MANIFEST.md`、`decisions/STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_SCOPE_V1.md`、`decisions/STAGE3-7_DECISION_RECORD_DESIGN_REVIEW_RULING_V1.md`、`discovery/..._INVENTORY_V1.md`、`discovery/..._INVENTORY_V2.md`、`design/..._V1.md`、`design/..._V2.md`、`review-reports/..._V1.md`；`implementation-reports/` 为空 |
| `git diff --stat` / `git diff --cached --stat` | 均为空（无已跟踪文件修改、无 staged 变更） |
| `git ls-files docs \| wc -l` / `find docs -type f \| wc -l` | `72` / `72`；`docs/` 根目录 38（2 固定名 + 15 `STAGE2_*` + 21 `STAGE3_*`）、`docs/project-management/` 2、`docs/stages/stage3/stage3-6/` 32 |
| `git ls-files \| wc -l` / `git ls-files .project-execution \| wc -l` | `147` / `0`（`.project-execution/` 当前无已跟踪文件） |
| `find .project-execution -type f`（审查前） | 8 个文件，全部位于 `.project-execution/stages/stage3/stage3-7/` |
| 时间戳核对 | V1/DM-03/Decision Record 文件 mtime 为 2026-12-24 13:40～13:56；V2 两文件为 14:47～14:48；Manifest 为 14:49（Maintainer 在 V2 之后更新）；V1 文件、DM-03、Decision Record 未被本轮改写 |
| Manifest 实际状态核对 | 表内 `DM-01`/`DM-02=ARCHIVED`、`DM-03`/`DM-04`/`DM-07=VERIFIED`、`DM-08`/`DM-09=UNDER_REVIEW`、`DM-05`/`DM-06`/`DM-10=NOT_CREATED`；`DM-06` 已预登记（路径/类型/版本/`NOT_CREATED` 正确）；末尾 `## 阶段状态` 与表内一致 |

### 2.2 映射、命名与类型核验

独立 Python 解析 `DM-09 §4`、`DM-08 §2`、`DM-02 §4` 并与 `git ls-files docs` 比对：

- `DM-09 §4` 72 行、行号 1～72 连续；`DM-08 §2` 72 行；`DM-02 §4` 72 行；
- `DM-09 §4` 旧路径集合 == `git ls-files docs`（0 缺失 / 0 多余）；72 个旧路径唯一、72 个新路径唯一；当前无任何目标路径已存在（0 碰撞）；
- `DM-08` 表旧→新映射与 `DM-09 §4` 逐项相等；`DM-02`(V1) 与 `DM-09`(V2) 映射差异 **仅 1 项**：第 36 行 `docs/STAGE3_FINAL_ARCHITECTURE_REVIEW.md` 的 V2 目标为 `.project-execution/stages/stage3/review-reports/STAGE3_DESIGN_REVIEW_ARCHITECTURE_CONSISTENCY_V1.md`；其余 71 行一致；
- 72 目标中 3 个项目级固定名（`ARCHITECTURE_DECISIONS.md`、`BASELINE.md`、`IMPLEMENTATION_STATUS.md`）齐全；其余 69 个全部匹配 `artifact-naming.md` 正则（0 失败）；所有目标 basename 唯一；
- 禁用词扫描 `(?i)(final|latest|new|old|draft|backup|copy)` 在 72 目标 basename 中命中恰好 4 个既有冻结文件名：`STAGE3-6_DECISION_RECORD_FINAL_ACCEPTANCE_BASELINE_COMMIT_PUSH_V1.md`、`STAGE3-6_IMPLEMENTATION_REPORT_FINAL_FZ_V1.md`、`STAGE3-6_IMPLEMENTATION_REVIEW_FINAL_FZ_V1.md`、`STAGE3-6_TEST_REPORT_FINAL_FZ_V1.md`（与 `DM-09 §3.1`/`§8.2` 白名单一致）；
- Artifact Type → 子目录核对：69 个阶段目标全部落入对应目录（0 不匹配）；38 个改名文档与 34 个未改名文档与描述一致；
- `DM-08` 模板核验：9 列齐全；`是否需要用户决定` 对全部正式基线/重复版本/高风险行均为“是”（0 违规）；统计基线“是”47 行 /“否”25 行。

### 2.3 引用统计、非精确 token 与白名单独立核验

| 检查 | 实际输出 / 结果 |
|---|---|
| `git grep -l 'docs/'` / `docs/` 字面量 | **71 文件**（`docs/` 内 69 + `AGENTS.md` + `CHANGELOG.md`）；`git grep -c 'docs/'` 行数 **575**；`docs/` 字面出现 **912** |
| 精确旧路径 token | **807** 次（72 个旧相对路径 805 + 绝对路径 2；2 处位于 `docs/STAGE3_6_DESIGN_REVIEW.md:42`、`docs/STAGE3_6_RETROSPECTIVE_DESIGN.md:675`）；覆盖全部 72 个旧路径 |
| 非精确 token | 独立提取 **105** 次；与 `DM-09 §5.5` 105 行逐项精确相等（file:line:token 多重集合 0 差异）；19 行规范性改写 + 86 行历史保留 |
| §5.2 逐文件统计 | 71 行与 `git grep -l` 集合完全一致；`路径行`/`docs/出现`/`代码块` 逐文件与独立统计 0 差异；四列合计 = **575 / 912 / 51 / 13** |
| bare 旧文件名正文引用 | 独立边界扫描（排除 H1 行）**51 次 / 22 文件**；与 §5.2 逐文件 bare 列一致；§12.1 保留 6 次（3 行），其余 45 次应改写 |
| 代码块（fenced） | **13 文件 / 13 块 / 14 次 `docs/`**；围栏起止与 `DM-09 §5.9` 13 行逐一一致（含结束围栏）：383–387、351–360、195–205、290–300、176–192、217–233、191–209、381–399、214–235、210–231、231–257、494–515、155–162 |
| §12.1 白名单 | 解析 **149 行 / 222 次 token**（`(file,line)` 唯一 149；45 个旧文件；216 次 `docs/` token + 6 次 bare；`(file,line,token)` 去重 221，唯一重复为 `STAGE3_6_REMEDIATION_IMPLEMENTATION_REVIEW.md:220` `docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md` ×2）；逐行核对 token 均在源行真实存在，0 错误；精确旧路径保留 **130** 次（32 文件）、非精确保留 **86** 次、bare 保留 **6** 次；精确旧路径改写 **677** 次、非精确改写 **19** 次、bare 改写 **45** 次 |
| §5.5 保留集合 vs §12.1 非精确 token | 86 条逐项完全一致（0 差异） |
| §12.2 新增注记/章节 | 18 行 / 24 次 token；13 个代码块注记新行号 = 旧结束围栏 +1（388、361、206、301、193、234、210、400、236、232、258、516、163）；legacy banner 第 2 行；`BASELINE.md` 第 33 行（4 token）；Stage 3.6 基线第 49/50 行（3+1 token）；Retro Manifest 第 249 行（2 token）；合计 24 次 |
| §12.3 度量证据 | 独立候选扫描（含 `docs/` 且含 SHA-256/mtime/64-hex）**59 行 / 11 文件**；与 §12.3 59 行完全一致（0 遗漏/0 多余）；混合行 **27** + 历史证据行 **32**；64-hex 总出现 **87 处 / 11 文件**；所有列出的完整/短值/时间值均在源行存在；历史证据行全部位于 §12.1，混合行均不在 §12.1 |
| §8.3 机器比对口径预演（只读解析） | 按 §8.3 解析 §12.1（偏移规则）+ §12.2：期望残留合计 **216 + 24 = 240**、期望行 167；脚本可解析；实际迁移后能否通过另见 §4 新发现问题 |
| 历史 SHA 复核 | `STAGE3-6_TASK_AUTHORIZATION_P5_P6_V1.md` 实际 SHA-256（`sha256sum` 与 `git show HEAD:... | sha256sum`）= `82cd5e2bd8fab2acd43f98137fc8252a058c7d92ddbc9e30afd7c6bf856b9c51`；`d8342824039972c3c918a71e5dbd8b89eaf18107c82b331b8cd4015aa03d0033` 仅出现在 `STAGE3-6_IMPLEMENTATION_REVIEW_FINAL_FZ_V1.md:15` 与 `..._LEGACY_RETIREMENT_V1.md:14`；§12.4 列出的 5 个示例 SHA 全部与实测一致（`BASELINE.md` `a6f559...`、Stage 3.6 基线 `8f0339...`、Retro Manifest `e9ebc6...`、legacy `IMPLEMENTATION_STATUS.md` `9a7024...`、`STAGE3_FINAL_ARCHITECTURE_REVIEW.md` `b59f87...`） |
| 基线清单核验 | `DM-08` 正式基线“是”= **47**（Stage 3.6 32 + 根目录 8 + Stage 3 契约/基线/状态 7）；`DM-09 §6.2` 40 行 + 7 个 move-only = 47，完全覆盖；40 行均确有内容改动；7 个 move-only 0 字节变化（旧 token 均在保留白名单）；改名 13 / H1 改 9 / 引用改写 40 / 章节注记 4 与表格一致 |
| H1 条件规则核验 | 38 个改名文档中旧 basename 出现在首个 H1 的恰好 **16** 个，与 §5.8.6 表 16 行集合相等；16 个旧 H1 原文与表中完全一致，新 H1 均为 basename 条件替换；22 个改名文档 H1 保持（含 Task Authorization）；未改名 34 个不变 |

### 2.4 交叉引用与 §8 验证脚本可执行性核验

- `DM-09` 内部 `§x.y` 引用全部存在（仅有指向外部 `docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md` 的 §15 等引用）；不存在 V1 的“§7.4”失效引用；
- §8.2/§8.5/§8.1/§8.3 脚本解析口径与表格可匹配（`§8.2` 禁用词断言在正确 4 白名单下通过；`§8.5` 期望 16 集合可解析；`§8.3` 期望总数 240 可解析）；
- 但 §8.6 与 §8.7 脚本存在实质性逻辑错误，在正确迁移结果上必然失败（详见 §4 的 `R2-MAJOR-02`、`R2-MAJOR-03`），§8.6 当前 `git ls-files .project-execution = 0` 证明迁移后 72 个新目标文件将成为未跟踪项；
- §8.6 期望集合解析 = 12 个 stage3-7 未跟踪文件（含 `DM-10` 与假定名称的 L3 执行 Decision Record）；但未包含 72 个迁移目标文件；实际正确迁移后未跟踪文件应为 72 + 12 = 84 个。

---

## 3. 对 `DM-03` 问题逐项关闭状态

| `DM-03` 问题 | 级别 | V2 处理与独立核验证据 | 关闭状态 |
|---|---|---|---|
| `M-01` 冻结/基线产物原地改写与 `artifact-lifecycle.md` 冲突需用户裁定 | MAJOR | `DM-07` 明确选择“基线迁移记录方案”（`STAGE3-7_DECISION_RECORD_DESIGN_REVIEW_RULING_V1.md:23-27`）；`DM-09 §1.4/§6.1` 记录 `DR-DOC-MIG-2026-12-24-002` 授权依据、`artifact-naming.md:78` 依据与对 `artifact-lifecycle.md:54/63/81` 的明确用户授权例外，不削弱一般规则；`§6.2` 完整列举 47 个基线文件（40 内容改写 + 7 move-only，独立核验 40/7 与 47 一致）；`§6.3` 定义 `DM-06`；`§6.4/§6.5` 给出 `BASELINE.md` §4、Stage 3.6 基线 §5、Retro Manifest §16 精确模板与行号（复核行号 33/49/50/249 与模板一致）；原 Baseline ID/Commit/V1/V2/Git 历史保留、不创建竞争性 V2 | **关闭**（设计层面；L3 授权 Decision Record 与 `DM-06` 须继续记录该例外及授权依据） |
| `M-02` 5 个含 `FINAL` 目标名与规范及 §8.2 自相矛盾 | MAJOR | 第 36 行新目标改为 `STAGE3_DESIGN_REVIEW_ARCHITECTURE_CONSISTENCY_V1.md`（不含 `FINAL`、匹配正则、唯一）；其余 4 个既有冻结文件名作为显式白名单；独立禁词扫描命中恰好这 4 个；§3.1 与 §8.2 使用同一白名单规则（独立解析 §8.2 断言通过）；`DM-08` 同步更新 | **关闭** |
| `M-03` 历史证据整行跳过/混合行漏改、白名单未枚举 | MAJOR | §5.3/§5.4 取消关键词整行跳过，改为 token 级白名单；混合行路径改写、度量原值保留；§5.5 完整枚举 105 个非精确 token（独立提取 105 与表逐项相等，19 改写 + 86 保留）；§12.1 149 行 / 222 次路径 token、§12.2 18 行 / 24 次新增 token、§12.3 59 行（27 混合 + 32 历史证据）均与源文件逐项核对一致（0 错行/0 漏 token）；§12.4 正确处理 `d834...` 与 `82cd...` 历史差异且不改写历史值；§8.3 期望残留 240 可解析 | **关闭**（原问题已解决；改写规则补全仍有新问题 `R2-MAJOR-01`，另列） |
| `M-04` `DM-06` 未预登记、顺序不清、Manifest 摘要不一致 | MAJOR | 实际 `DELIVERABLE_MANIFEST.md:157-180` 已预登记 `DM-06`（`BASELINE`、预期路径 `.project-execution/stages/stage3/stage3-7/baseline/STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md`、`V1`、`NOT_CREATED`、依赖包含 `DM-09`/`DM-10`/L3）；`DM-09 §6.3/§7.1` 第 2 步要求创建/移动前再次断言预登记及字段，`§8.7` 复检；实际 Manifest 表内与阶段状态摘要一致（`DM-06` 为 `NOT_CREATED`） | **关闭** |
| `m-01` 不存在的 §7.4 引用、历史 SHA 表述与差异 | MINOR | V2 无 §7.4 引用（修订说明中保留历史说明）；§3.2 第 9 项、§6.3 第 5 项、§12.4 明确区分 `git show cd03160:<path>` 实际 SHA 与历史报告值；`82cd...`/`d834...` 两个值及出现位置实测一致；历史 SHA 未改写 | **关闭** |
| `m-02` 事实/统计/行号口径误差 | MINOR | `.project-execution/` 文件数按实际计数 8（V2 写入后；写入前 6），已说明本轮快照；§5.9 围栏起止含结束围栏，独立扫描 13 块全部一致；105 次统一分解独立核验一致（24+29+9+7+2+1+1+12+9+11=105）；§5.2 逐文件统计 0 差异 | **关闭** |
| `m-03` H1 改写范围过宽 | MINOR | §5.8.6 改为条件式“仅改名文档 H1 含旧 basename 时替换”；16 个需改 H1 清单与独立扫描集合完全相等且旧/新 H1 原文一致；Task Authorization H1 不改；§8.5 增加 16 集合断言 | **关闭** |
| `m-04` 授权口径与 7 项设计明细一致性 | MINOR | §1.3/DM-08 §2 表注明确 `KNOWN=仅范围纳入`、迁移执行 `L3_NOT_GRANTED`；7 项设计明细在 `DM-09 §10.2/§11` 与 `DM-08 §3.4` 逐项列出并标注已由 `DR-DOC-MIG-2026-12-24-002` 确认；`DM-08` 需用户决定 65 行/否 7 行与模板规则一致（0 违规） | **关闭** |
| `m-05` Manifest 阶段状态摘要陈旧 | MINOR | 实际 Manifest（Maintainer 已更新）表内与 `## 阶段状态` 一致：`DM-01`/`DM-02=ARCHIVED`、`DM-03`/`DM-04`/`DM-07=VERIFIED`、`DM-08`/`DM-09=UNDER_REVIEW`、`DM-05`/`DM-06`/`DM-10=NOT_CREATED`；V2 中描述的旧 Manifest 快照见 `R2-INFO-01` | **关闭** |
| `m-06` 验证清单收紧 | MINOR | §8.1～§8.8 已给出可复制命令、预期输出、失败处理、`DM-05` 证据位置，覆盖 72 文件/命名/白名单/H1/哈希/章节 diff/范围；但新增的 §8.6 精确 status 断言与 §8.7 章节 diff 脚本存在逻辑错误（`R2-MAJOR-02`/`R2-MAJOR-03`），在正确迁移结果上会失败 | **部分关闭**（需修复新发现 MAJOR 后复验） |

---

## 4. 新发现问题清单

### BLOCKER（0 项）

无。

### MAJOR（3 项）

#### R2-MAJOR-01 `IMPLEMENTATION_STATUS.md` 裸引用消歧只列出 3 处，实际有 6 处，漏掉 3 处将导致历史证据误指当前状态文件

- 证据：
  - `DM-09:355`（§5.3 第 3 步）称：“`IMPLEMENTATION_STATUS.md` 的 3 处正文裸引用（`STAGE3_1_IMPLEMENTATION_SPEC.md:231`、`STAGE3_6_DESIGN_REVIEW.md:66`、`STAGE3_6_RETROSPECTIVE_DESIGN.md:556`）显式指向 legacy 归档新路径”；`DM-09:1097` 风险表也写“3 处 bare 显式映射 legacy 归档”。
  - 独立扫描全部已跟踪文件（排除 H1 行）发现旧裸 basename `IMPLEMENTATION_STATUS.md` 正文引用共 **6 处**，另 3 处为：`docs/STAGE3_6_DESIGN_REVIEW.md:171`、`docs/STAGE3_6_DESIGN_REVIEW.md:200`、`docs/STAGE3_6_RETROSPECTIVE_DESIGN.md:591`；均未在 §5.3/§5.5/§12.1 中显式列出。
  - 实际语义均明确指向根目录 legacy 快照（221 行，2026-12-22）：例如 `STAGE3_6_DESIGN_REVIEW.md:200` 写“`IMPLEMENTATION_STATUS.md:4` 称... `:47/:134/:215/:219` 称...”；实测根目录文件恰有 221 行且这些行号对应所述内容，而 `docs/project-management/IMPLEMENTATION_STATUS.md` 仅 39 行（`wc -l` 实测 221 / 39），行号 `215/219` 超出范围。
  - 根目录 `docs/IMPLEMENTATION_STATUS.md`（→ legacy 归档 `STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`）与 `docs/project-management/IMPLEMENTATION_STATUS.md`（→ 固定名 `.project-execution/project-management/IMPLEMENTATION_STATUS.md`）basename 冲突；若按 §5.3 通用“裸 basename → 对应新路径”建表，未显式消歧的 3 处可能后写覆盖映射到 `project-management/IMPLEMENTATION_STATUS.md`（或产生歧义/报错）。
  - §8.3 的残留学检查只扫描 `docs/` 与旧 bare 残留；映射到 `project-management/IMPLEMENTATION_STATUS.md` 后新路径（`.../IMPLEMENTATION_STATUS.md`）不含 `docs/`，旧 bare 前有 `/` 不触发裸引用边界，现有校验不会发现该错误映射。
- 影响：HIGH～MEDIUM。会造成两份冻结基线文档中 3 处历史审查证据/行号引用指向错误的状态文件（含行号越界），违反“规范性引用改写正确、不得静默改变历史证据指向”；且 §8 机器验证不会拦截。
- 整改要求：
  1. 将全部 6 处裸 `IMPLEMENTATION_STATUS.md` 规范引用显式列入 legacy 归档新路径映射（或在 §5.3 中给出适用于全部 6 处的明确规则）；修正 §5.3/§10.1 “3 处”表述为实际 6 处（区分明确 legacy 引用）；
  2. 在 §8.4 或 §8.3 补充断言：核对 `STAGE3_6_DESIGN_REVIEW.md` 的 171/200 行与 `STAGE3_6_RETROSPECTIVE_DESIGN.md` 的 591 行在迁移后指向 legacy 归档路径而非 `project-management/IMPLEMENTATION_STATUS.md`，并验证行号引用目标文件行范围一致；修订后按版本规则提交新版本并复审。

#### R2-MAJOR-02 §8.6 `git status` 精确集合断言遗漏 72 个迁移目标文件，正确迁移后必然 FAIL

- 证据：
  - `DM-09:753`（§7.2 第 1 步）规定使用文件系统 `mv`，“禁止 `git mv`、不改 Git 索引”；`DM-09:960`/§8.6 期望 `git diff --cached --quiet` 为 0（索引不变）。
  - `DM-09:972-989` 的 §8.6 脚本把 `??` 集合 `unt` 与仅含 12 个 `.project-execution/stages/stage3/stage3-7/...` 文件的 `expected_unt` 做严格相等断言（`assert unt==expected_unt` 与 `assert set(out)==...`）。
  - 实际 `git ls-files .project-execution | wc -l` = `0`；在不使用 `git add`/`git mv` 的前提下，72 个迁移目标（`.project-execution/architecture/...`、`project-management/...`、`stages/stage2/...`、`stages/stage3/...`）在 Git 看来全部是未跟踪文件，会以 72 条 `??` 出现在 `git status --porcelain --untracked-files=all` 中。
  - 正确迁移完成时 `unt` 应为 72 个目标 + 12 个 stage3-7 记录 = **84** 个（12 个含 Manifest/2 既有 Decision/执行 Decision/2 Inventory/2 Design/2 Review/DM-05/DM-06；若名称或存在项不同亦会失败），而非 12 个；脚本必然抛出 `AssertionError`，按 §8 通用规则触发停止并回滚，L3 验证无法通过。
- 影响：HIGH（执行阻断）。实施者若忠实执行设计，会在 §8.6 失败并被迫回滚；若为通过脚本而执行 `git add` 或临时修改断言，则违反“不改 Git 索引/不弱化验证”的约束。
- 整改要求：
  1. 修订 §8.6 预期与断言：将 72 个目标路径纳入允许的 `??` 集合（`expected_unt = set(mapping targets) | stage3-7 12 files`，或先断言 `unt - set(targets) == expected_stage3_7_unt`），并把预期输出改为 `72 D + 2 M + 84 untracked`（其中 72 目标 + 12 stage3-7）；
  2. 明确 72 个未跟踪目标为预期状态而非错误；不得通过 `git add` 消除；
  3. 在 §8.8/`DM-05` 记录新的预期集合与计数，并用只读/临时副本模拟验证脚本通过。

#### R2-MAJOR-03 §8.7 章节 diff 脚本对 `STAGE3_6_RETROSPECTIVE_MANIFEST.md` 第 1 行 H1 变更会误报 FAIL

- 证据：
  - `DM-09:1042-1057`（§8.7 第 3 项）对 `docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md` → `.project-execution/stages/stage3/stage3-6/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` 比较前后原文：对所有旧行 `i`，只要旧行不含 `docs/` 就执行 `assert old[i]==new[i]`（第 1051～1053 行）。
  - 但 `STAGE3_6_RETROSPECTIVE_MANIFEST.md` 是改名文档，按 §5.8.6（第 554 行）H1 需由 `# STAGE3_6_RETROSPECTIVE_MANIFEST.md — Stage 3.6 流程偏离补救 Deliverable Manifest` 替换为 `# STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md — Stage 3.6 流程偏离补救 Deliverable Manifest`；旧第 1 行不含 `docs/`（实测 `'docs/' in old_line1 == False`）。
  - 因此脚本第 1 行必然触发 `AssertionError`，与 §8.7 预期输出三行 `OK 8.7 chapter diff` 矛盾；按 §8 通用规则会阻断正确迁移。
- 影响：MEDIUM～HIGH（执行阻断/验证不可执行）。三份追加章节文件的验证脚本之一无法通过，且若实施者临时跳过该断言会削弱基线章节校验。
- 整改要求：
  1. 在 §8.7 脚本中仅对既非旧路径行、亦非允许 H1/改名差异行做内容不变断言（例如显式允许 `old[0]` 按 H1 规则替换为新 H1，或先按 §5.3/§5.8.6 生成期望内容再对未改写区段做 diff）；
  2. 同时断言 `old[1:]` 中除白名单/路径改写/追加章节外无其他差异，确保不放过原基线语义改动；
  3. 修订后用只读模拟（例如 `/tmp` 只读副本或内存复算）验证 §8.7 三文件均输出 `OK` 并记录到审查/复验证据。

### MINOR（3 项）

#### R2-MINOR-01 §5.6 统计说明残留未清理的自问式文字，影响文档严谨性

- 证据：`DM-09:491` 写“历史快照裸文件名 6 次（2 行 3 个+2 行 3 个？精确见 §12.1：`STAGE2_3_1...:391` 两 bare、`...LEGACY_RETIREMENT_V1.md:100` 两 bare、`...:248` 两 bare，共 6）”。其中“2 行 3 个+2 行 3 个？”未清理且与后文 3 行×2 矛盾。
- 影响：LOW。实际裸引用保留已独立核实为 6 次/3 行（2+2+2），不影响 §12.1 与 §8.3 机器枚举，但正式设计文档残留不确定措辞，易误导实施者。
- 整改要求：改为明确表述“6 次 / 3 行（每行 2 个裸旧文件名）：`STAGE2_3_1...:391`、`...LEGACY_RETIREMENT_V1.md:100`、`...:248`”，并与 §5.5/§12.1 一致。

#### R2-MINOR-02 §12.3“原文 token/值”列对 9 行使用占位文字，无法支撑 §8.4 的“按 §12.3 原值断言”

- 证据：`DM-09 §12.3` 第 1328～1386 行中第 3、4、5、17、18、25、27、56、57 行（`STAGE3_6_REMEDIATION_IMPLEMENTATION_REVIEW.md:25/41/42`、`STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V2.md:277/278`、`STAGE3-6_IMPLEMENTATION_REVIEW_ENGINE_HTTP_V1.md:61/149`、`STAGE3-6_IMPLEMENTATION_REVIEW_SNAPSHOT_LIFECYCLE_V1.md:8/9`）的“原文 token/值”列填 `（仅文字/口径，无数值改动）`，但源行实际含时间值（如 `19:38`、`19:41`、`19:48`、`10:32`、`10:34`）或短哈希前缀（如 `af02a237...`、`b58871c2...`、`07d1f9ab...`、`038cb51c...`）。
- 影响：LOW。数值本身未被篡改，但 §8.4 要求“59 行中的 SHA-256/64-hex/mtime/时间值逐字符未变（脚本按 §12.3 原值断言）”，上述 9 行若按该表无法构造机器断言，存在漏检风险。
- 整改要求：对含时间值/短哈希的行补录精确原文（或将“原文 token/值”列改为机器可解析的实际值清单），明确短哈希/时间值同样纳入“不改写”断言；修订 §8.4 说明对应脚本口径。

#### R2-MINOR-03 L3 迁移执行授权 Decision Record 被 §8.6 硬编码为预期文件，但未在 Manifest/设计中明确预登记

- 证据：`DM-09:672`（§6.3 第 2 项）将用户 L3 迁移执行授权 Decision Record 建议为 `.project-execution/stages/stage3/stage3-7/decisions/STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_EXECUTION_V1.md`；`DM-09:977`（§8.6 `expected_unt`）硬编码该路径必须存在；但当前 `DELIVERABLE_MANIFEST.md` 仅登记 `DM-01`～`DM-10`，无该 Decision Record 的独立 Deliverable ID / `NOT_CREATED` 登记，§7.1/§7.2 执行步骤也未明确“创建前先由 Maintainer 登记 Manifest”。
- 影响：MEDIUM（治理边界/验证）。若 L3 授权以新 Decision Record 文件落地，可能违反 `artifact-lifecycle.md:58`“产物创建前必须先登记”及 `deliverable-ownership.md` 决策记录纳入 Manifest 的要求；若用户授权以其他文件名/形式记录，§8.6 的精确未跟踪集合断言会失败（与 `R2-MAJOR-02` 叠加）。
- 整改要求：在进入 L3 前明确 L3 授权 Decision Record 的 Deliverable ID、固定路径与 Manifest `NOT_CREATED` 预登记（或明确复用/更新既有 Decision Record 并说明不做新文件）；若保留新文件，§8.6 预期集合应以其已登记路径为准，且 §7.1 前置门禁增加登记断言。

### INFO（1 项）

- **R2-INFO-01**：`DM-08:208` 与 `DM-09:49-62`（§1.5）描述的 Manifest 状态（`DM-01`/`DM-02=UNDER_REVIEW`、`DM-08`/`DM-09=NOT_CREATED`、末尾摘要仍写 `DM-07` `IN_PROGRESS`）是 V2 编写时的快照；审查时实际 Manifest（Maintainer 已更新，288 行）已变为 `DM-01`/`DM-02=ARCHIVED`、`DM-08`/`DM-09=UNDER_REVIEW`，且阶段状态摘要与表内一致。该差异属 Maintainer 后续 L2-DOC 维护，不构成 V2 设计错误；建议复验/新版本更新 Manifest 快照描述，并在 L3 执行前以实际 Manifest 为准重新核对。另 `DM-08:44`/`DM-09:159` 的 `.project-execution/` 8 文件为 V2 写入后快照，本报告创建后实际为 9 个文件，同样属正常快照差异。

---

## 5. 审查结论

**结论：CONDITIONAL PASS（有条件通过）**

### 理由

1. 独立只读核验确认 `DM-08`/`DM-09` 的 V2 主体质量高且核心事实准确：72/72 映射与 `git ls-files docs` 完全一致、无遗漏/多余/碰撞；V1 与 V2 映射差异仅第 36 行去 `FINAL`；72 目标命名 3 固定名 + 69 正则全通过，禁用词命中恰好 4 个既有冻结文件名白名单；72 目标与 4 白名单与 `DM-07` 用户裁定一致；引用统计 575 行 / 912 次 / 51 bare / 13 代码块 / 807 精确 / 105 非精确 / 149 行 222 token 白名单 / 59 行度量证据 / 240 期望残留均经独立脚本逐项复核一致；47 个基线文件 40+7 分类、16 个 H1 条件改写集合、历史 SHA `82cd...`/`d834...` 差异处理与 `DM-06` 预登记均已核实。
2. `DM-03` 的 4 MAJOR 与 6 MINOR 中，M-01～M-04、m-01～m-05 已关闭；m-06 已补充命令/断言但存在新发现的脚本执行缺陷；另发现 `R2-MAJOR-01`（漏列 3 处 `IMPLEMENTATION_STATUS.md` 裸引用消歧）、`R2-MAJOR-02`（§8.6 未跟踪集合遗漏 72 个迁移目标，正确迁移必然断言失败）、`R2-MAJOR-03`（§8.7 章节 diff 对 Retro Manifest 第 1 行 H1 变更必然误报失败），以及 3 项 MINOR、1 项 INFO。
3. 上述 3 项 MAJOR 均属可在现有方案内精确修正的缺陷，但会直接导致引用指向错误或 L3 验证无法通过，因此当前不能判定 PASS，也不符合进入 L3 迁移执行的条件；按“有条件通过”处理，须在 L3 前修复并复验。

### 进入 L3 前的前置条件

1. **修复 `R2-MAJOR-01`**：将全部 6 处裸 `IMPLEMENTATION_STATUS.md` 引用显式映射到 legacy 归档新路径（至少补齐 `docs/STAGE3_6_DESIGN_REVIEW.md:171/:200`、`docs/STAGE3_6_RETROSPECTIVE_DESIGN.md:591`），修正 §5.3/§10.1 的“3 处”表述并在 §8.4/§8.3 增加目标文件/行号一致性断言。
2. **修复 `R2-MAJOR-02`**：修订 §8.6 精确 status 断言与预期输出，将 72 个迁移目标加入允许的 `??` 集合（正确结果应为 `72 D + 2 M + 84 untracked`：72 目标 + 12 stage3-7 记录）；不得依赖 `git add` 或放宽其他断言。
3. **修复 `R2-MAJOR-03`**：修订 §8.7 脚本，允许 Retro Manifest 第 1 行按 H1 条件规则替换（同时保持其余原有非路径行不变断言）。
4. 修复三项 MINOR：清理 §5.6 自问式措辞（`R2-MINOR-01`）；补全 §12.3 含时间/短哈希行原文值以支撑 §8.4 断言（`R2-MINOR-02`）；明确并（如创建）在 Manifest 预登记 L3 执行授权 Decision Record 的 Deliverable ID/路径（`R2-MINOR-03`），同时注意 `R2-INFO-01` 的 Manifest 快照差异。
5. 由于 `DM-08`/`DM-09` 已处于 `UNDER_REVIEW`，上述修订须按 `artifact-lifecycle.md` / `artifact-naming.md` 版本规则保留 V2 不删改、创建新版本（建议 V3）并重新接受独立设计复审（或由用户明确接受修正后的复审意见）；本报告不替代用户设计批准。
6. 在修复与复验通过后，用户另行给出**单独 L3 迁移执行授权 Decision Record**（明确覆盖 72 文件移动/重命名、引用改写含白名单/注记、`AGENTS.md`/`CHANGELOG.md`、`DM-05`/`DM-06`、基线记录追加章节、空 `docs/` 目录清理；明确不包含 Commit/Push/部署），并在 L3 授权记录与 `DM-06` 中复述 M-01 授权例外与 7 项设计明细；随后方可执行迁移。Commit/Push/合并/部署仍须各自单独授权。

---

## 6. 声明

- 本报告仅为对 `DM-08`（盘点清单 V2）与 `DM-09`（设计 V2）的独立设计复审结论，不替代用户设计批准、不替代用户 L3 迁移执行授权、不构成 Commit/Push/合并/部署授权，也不替代最终验收。
- 审查期间未修改、移动或删除 `DM-08`、`DM-09`、Deliverable Manifest、Decision Record、`DM-01`/`DM-02`/`DM-03` 或任何其他既有文件；未执行任何 Git 写操作（未执行 `git add`/`commit`/`mv`/`reset`/`checkout`/`stash` 等），未修改 Git 索引；唯一创建的文件为本审查报告 `.project-execution/stages/stage3/stage3-7/review-reports/STAGE3-7_DESIGN_REVIEW_DOCUMENT_MIGRATION_V2.md`。
- 报告中所有统计、路径存在性、映射、行号、token、哈希与脚本可执行性结论均来自审查期间实际只读命令/只读脚本输出；无法确认的事项已明确标 `UNKNOWN`，未编造事实。
