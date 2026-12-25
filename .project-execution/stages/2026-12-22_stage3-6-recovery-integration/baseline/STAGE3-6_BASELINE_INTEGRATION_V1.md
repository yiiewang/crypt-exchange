# STAGE3-6_BASELINE_INTEGRATION_V1.md

> **文档性质**：Stage 3.6 阶段基线记录（Manifest `FINAL-D1`，`L2-DOC`）。
> **Baseline ID**：`BL-STAGE3-6-INTEGRATION-2026-12-24`
> **Stage / Sub-stage**：Stage 3.6 Recovery / Integration（`.project-execution/stages/stage3/stage3-6/`）
> **Freeze Time**：2026-12-24（用户最终验收确认后；精确时刻 UNKNOWN）
> **Base Commit**：`dde668f5dc97990a0eec374cf320f4d44f5cf556`（Stage 3.5 提交）
> **Baseline Commit**：`62de503`（`Implement Stage 3.6 recovery and integration`；已推送 `origin/stage3-design`，2026-12-24）
> **Acceptance / Authorization**：`.project-execution/stages/stage3/stage3-6/decisions/STAGE3-6_DECISION_RECORD_FINAL_ACCEPTANCE_BASELINE_COMMIT_PUSH_V1.md`（`DR-STAGE3-6-FINAL-2026-12-24`，用户接受 P5+P6 最终验收，并单独授权基线记录、Git Commit、Git Push）

## 1. 基线范围与纳入产物

| 类别 | 产物/路径 | 版本/状态 |
|---|---|---|
| 设计要求 | `.project-execution/stages/stage3/stage3-6/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`、`.project-execution/stages/stage3/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/stage3/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、`.project-execution/stages/stage3/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`（含 ADR-022） | 现行契约 / 已核验 |
| 流程补救 | `.project-execution/stages/stage3/stage3-6/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`、`.project-execution/stages/stage3/stage3-6/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md`、`.project-execution/stages/stage3/stage3-6/design/STAGE3-6_DESIGN_REMEDIATION_V1.md`、`..._DESIGN_REVIEW.md`、`..._IMPLEMENTATION_REPORT.md`、`..._IMPLEMENTATION_REVIEW.md`、`.project-execution/stages/stage3/stage3-6/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` | 已验收（D1～D4、M-D1～M-D5） |
| 集成设计 | `.project-execution/stages/stage3/stage3-6/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V1.md`（历史）、`..._V2.md`（现行） | V2 独立审查 PASS（N-D2-V2） |
| P1～P6 报告 | `.project-execution/stages/stage3/stage3-6/implementation-reports/*`、`test-reports/*`、`review-reports/*` | P1～P6 独立实施审查均 PASS；P5/P6 用户最终验收 ACCEPTED |
| 决定与授权 | `.project-execution/stages/stage3/stage3-6/decisions/*`（含 DEC-01～11 批准、P1→P2→P3 授权/验收、FLEXIBLE P5+P6 Task Authorization、最终验收/Commit/Push 授权） | AUTHORIZATION_GRANTED / DECISION_RECORDED / EXPIRED（详见各 Decision Record） |
| 生产代码 | `wal/*`（严格 WAL 唯一路径）、`ledger/*`（State/Apply/Snapshot/Cursor/Idempotency）、`matching/*`（订单与管理 Planner）、`engine/*`（ledger Engine/恢复/管理/Snapshot 生命周期）、`main.go`、`server.go` | 已完成并通过全量测试/race/vet；未执行真实断电验证 |
| 测试资产 | 各包 `*_test.go`（含 `TestStage36FZ01`～`TestStage36FZ11` 25 个唯一目标名/27 个函数实例、SIGKILL 子进程、固定种子 Reference） | 实际执行 PASS；详见 P6 测试报告 |
| 治理与历史 | `AGENTS.md`、`CHANGELOG.md`、`Makefile`、`.project-execution/stages/stage3/stage3-6/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`（legacy 保留）、`orderbook/` 删除状态（既有清理） | 随本次工作区基线提交记录现状；未迁移 legacy 文档 |

## 2. 验证证据摘要

- 独立审查最终结果：P5 实施审查 PASS（0 BLOCKER/0 MAJOR/3 MINOR/4 INFO）；P6 实施审查 PASS（0 BLOCKER/0 MAJOR/5 MINOR/3 INFO）；此前 P1/P2+P4/P3 实施审查均 PASS。
- 实际命令：`go test ./...`、`go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`git diff --check` 全部 PASS；覆盖率观察值（P6）：root 87.4%、domain 68.5%、engine 78.7%、ledger 77.9%、matching 87.2%、wal 76.8%。
- FZ-01～FZ-11：目标测试全部存在并实际执行 PASS（详见 `.project-execution/stages/stage3/stage3-6/test-reports/STAGE3-6_TEST_REPORT_FINAL_FZ_V1.md` 与独立审查 `..._IMPLEMENTATION_REVIEW_FINAL_FZ_V1.md`）。
- 未覆盖/未知：真实断电/硬件缓存丢失/OS/网络文件系统语义 `UNKNOWN`；真实 syscall/OS 故障注入、仓库外调用方 `UNKNOWN`/`NOT COVERED`；见各测试报告与审查报告。

## 3. 已知非阻塞问题与后续入口

- P5 MINOR-01～03、P6 MINOR-01～05 及 P1～P4 已记录 MINOR/INFO（测试精度/报告计数/措辞等，均非阻塞，详见对应审查报告）；后续如修复需另行授权。
- `MAJOR-08` 范围外文件（`AGENTS.md`、`CHANGELOG.md`、`Makefile`、`orderbook/` 删除、legacy 文档修改等）未逐项追认授权，但随本次工作区提交保持现状；归档为基线组成部分，不表示对历史流程偏离的追授。
- 后续如进行 Commit/Push/部署扩展、真实断电验证、MINOR 修复或文档迁移，须按项目执行规范单独授权。

## 4. 基线与引用

- 阶段基线位置：本文件。
- 项目级基线索引：`.project-execution/project-management/BASELINE.md`。
- 当前状态记录：`.project-execution/project-management/IMPLEMENTATION_STATUS.md`。
- Deliverable Manifest：`.project-execution/stages/stage3/stage3-6/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §15。

## 5. 文档迁移变更记录（2026-12-24）

- Migration ID：`MIG-DOC-2026-12-24-001`；Baseline Change ID：`BL-MIG-DOC-2026-12-24`；原基线 `BL-STAGE3-6-INTEGRATION-2026-12-24` 继续有效。
- 授权依据：`DR-DOC-MIG-2026-12-24-001`、`DR-DOC-MIG-2026-12-24-002`（基线迁移记录方案裁定）及 L3 迁移执行授权 Decision Record。
- 迁移记录：`DM-06` `.project-execution/stages/stage3/stage3-7/baseline/STAGE3-7_BASELINE_DOCUMENT_MIGRATION_V1.md`；实施记录：`DM-05`。
- 迁移范围：原 `docs/stages/stage3/stage3-6/baseline/STAGE3-6_BASELINE_INTEGRATION_V1.md` → 当前路径；原 `docs/project-management/BASELINE.md` → `.project-execution/project-management/BASELINE.md`；原 `docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md` → `.project-execution/stages/stage3/stage3-6/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md`。
- 说明：仅路径/文件名/引用规范化与迁移注记，不改技术内容、结论、验收与 Commit 事实；V1、Baseline ID、Freeze Time、Base Commit `dde668f5dc97990a0eec374cf320f4d44f5cf556`、Baseline Commit `62de503` 保留；原 `docs/` 不再保留工程产物（旧路径白名单见 `DM-06` 附录 B）。
