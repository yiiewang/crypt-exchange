# STAGE3-7_DECISION_RECORD_DOCUMENT_MIGRATION_REORG_EXECUTION — L3 产物目录重整执行授权（DM-19）

> Deliverable ID：`DM-19` · Stage ID：`stage3-7` · 版本：V1 · 日期：2026-12-24
> 类型：`DECISION_RECORD` · Status：`AUTHORIZATION_GRANTED`
> 关联：`DM-17`（设计 V7）、`DM-16`（盘点 V7）、`DM-18`（设计审查 V1，FAIL 待增量复审）

## 首屏摘要（面向人）

- **一句话结论**：用户批准按 `DM-17` V7 设计直接执行 L3 目录重整，不再单独等待增量复审，并明确两项范围调整：历史文档默认不回填首屏摘要/变更记录、不补建 10 个历史阶段 `MANIFEST.md`。
- **当前状态**：授权已取得，可进入 L3 执行。
- **需要你做什么**：无需进一步操作；执行完成后查看实施报告与验证结果。Commit/Push/部署仍未授权。
- **关键要点**：
  1. 目录重整：11 个阶段目录迁移为 `.project-execution/stages/YYYY-MM-DD_<topic-slug>/`；stage3-7 的 `DELIVERABLE_MANIFEST.md` 改名为 `MANIFEST.md`。
  2. 历史文件处置：72 个原 `docs/` 迁移文件默认不回填首屏摘要/变更记录，仅改写活跃路径引用或 move-only；历史快照（Stage 3.6 基线记录、Retrospective Manifest）、`DM-18` 等保持 move-only。
  3. 不补建 10 个历史阶段 `MANIFEST.md`：仅新建 `.project-execution/project-management/STAGES.md` 作为索引，并在其中说明历史阶段无 Manifest（偏离设计默认方案，由用户明确选择）。
  4. 执行方式：用户选择「直接改」，跳过 V7 增量复审门禁，以本授权记录替代；执行前后做哈希备份与验证，不做 Git 写操作。

## 决策内容

- 决策时间：2026-12-24（精确时刻 `UNKNOWN`）
- 用户回答（AskUserQuestion，2026-12-24）：
  1. 推进方式：**直接改**（批准按 `DM-17` V7 直接执行，不再等待独立 Reviewer 增量复审）。
  2. 72 个历史迁移文件首屏摘要/变更记录：**默认不回填**。
  3. 10 个历史阶段 `MANIFEST.md`：**不补建**（只建 `STAGES.md` 索引）。

## Task Authorization

- 授权级别：L3（目录重整/移动/重命名/既有文档路径改写/新建治理索引），用户明确授权。
- Scope（允许）：
  - 11 个阶段目录迁移与空旧目录清理；
  - `DELIVERABLE_MANIFEST.md` → `MANIFEST.md` 重命名与受控更新；
  - 活跃文件旧布局路径前缀改写（单次长度降序映射）、13 个迁移注记目标改指现行权威设计 §3.2、Manifest 12 处已删除副本路径改非路径文字；
  - 新建 `.project-execution/project-management/STAGES.md`；
  - `BASELINE.md` 当前索引原地更新路径 + 首屏摘要 + `## 变更记录`；
  - `DM-05`/`DM-06` 既有 `_V1.md` 文件原地修订（文档内 Version V2，保留历史矩阵/白名单）；
  - 根配置 `AGENTS.md`/`CHANGELOG.md` 路径 token 改写。
- Explicitly NOT Granted（未授权）：
  - Commit / Push / 合并 / 部署 / 任何 Git 写命令；
  - 补建 10 个历史阶段 `MANIFEST.md`；
  - 改写 Stage 3.6 基线记录与 Retrospective Manifest 正文；
  - 修改 `DM-18` 审查报告；不新建版本副本；不修改生产/测试代码。
- 前置条件调整：设计原前置条件「`DM-18` 增量复审通过」由用户「直接改」决定跳过；执行时如实记录未做增量复审。

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 新建本授权记录，记录用户「直接改」「不回填」「不补建历史 Manifest」决定与 L3 授权范围 | 用户 2026-12-24 要求按 project-execution 标准整理本项目文件 | 本次 L3 目录重整 | 用户明确授权（非独立审查） |
