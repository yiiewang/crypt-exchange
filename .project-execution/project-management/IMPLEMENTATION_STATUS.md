# IMPLEMENTATION_STATUS.md — 项目当前实施状态（规范目录）

> 文档类型：状态记录（`.project-execution/project-management/` 标准位置）。
> 最后核对：2026-12-24。
> 说明：legacy `docs/IMPLEMENTATION_STATUS.md` 保留历史记录不迁移；本文件为当前 Stage 3.6 收口状态记录。

## 1. 当前状态总览

| 项目 | 状态 |
|---|---|
| 当前阶段 | Stage 3.6 Recovery / Integration — **已完成并用户验收**（P5+P6 最终验收 `DR-STAGE3-6-FINAL-2026-12-24`） |
| 运行模式 | FLEXIBLE（2026-12-24 起；任务授权 `TA-STAGE3-6-P5P6-2026-12-23` 已 EXPIRED） |
| 当前基线 | `BL-STAGE3-6-INTEGRATION-2026-12-24`（`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/baseline/STAGE3-6_BASELINE_INTEGRATION_V1.md`） |
| 基线提交/推送 | 主提交 `62de503`（`Implement Stage 3.6 recovery and integration`）已提交并推送 `origin/stage3-design`（2026-12-24）；基线/状态文档随本次基线补提交；部署未授权 |
| 外部独立审查 | 各设计/实施审查均由独立 Reviewer agent 完成并记录独立性声明（见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/`） |

## 2. 阶段与任务成果

| 任务 | 内容 | 独立审查结论 | 用户验收 |
|---|---|---|---|
| 流程偏离整改 `PE-S36-REM-001` | MAJOR-01～07、MINOR-03 整改与验证 | 设计 CONDITIONAL PASS → 实施审查 PASS（0 BLOCKER/0 MAJOR） | D4 方案 2 记录；后续整改验收见 Manifest |
| P1 管理与资金 Planner | 7 类非订单 GLOBAL Planner + `ledger.ValidAssetID` | 实施 PASS（0 BLOCKER/0 MAJOR/1 MINOR/3 INFO） | 已接受（2026-12-23） |
| P2+P4 Engine 核心迁移与 HTTP/Server 适配 | `*ledger.StateStore`、幂等运行时、提交协议、严格恢复、HTTP 契约 | 实施 PASS（0 BLOCKER/0 MAJOR/6 MINOR/6 INFO） | 已接受（2026-12-23） |
| P3 Snapshot 生命周期与 Close | `lifecycleMu`/`closing`、Close 等待、DEC-03 sentinel/注入 | 实施 PASS（0 BLOCKER/0 MAJOR/2 MINOR/4 INFO） | 已接受（2026-12-23） |
| P5 旧路径退场与旧 WAL 测试收口 | 移除旧 WAL/ Codec/scanFile；迁移指定旧 WAL 测试；FZ-01/10 | 实施 PASS（0 BLOCKER/0 MAJOR/3 MINOR/4 INFO） | 已接受（2026-12-24，与 P6 合并最终验收） |
| P6 FZ-01～FZ-11 最终验收 | 25 个唯一目标名/27 个函数实例全部实际 PASS；独立固定种子 Reference | 实施 PASS（0 BLOCKER/0 MAJOR/5 MINOR/3 INFO） | 已接受（2026-12-24） |

## 3. 验证证据

- `go test ./...`、`go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`git diff --check` 全部 PASS（详见 P6 测试报告与独立审查）。
- 覆盖率观察值：root 87.4%、domain 68.5%、engine 78.7%、ledger 77.9%、matching 87.2%、wal 76.8%（观察值，非门槛）。
- FZ-01～FZ-11 逐项测试名/断言/证据见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/test-reports/STAGE3-6_TEST_REPORT_FINAL_FZ_V1.md` 与 `review-reports/STAGE3-6_IMPLEMENTATION_REVIEW_FINAL_FZ_V1.md`。
- 真实断电/硬件缓存丢失/OS/网络文件系统语义保持 `UNKNOWN`；真实 syscall 故障注入、仓库外调用方保持 `UNKNOWN`/`NOT COVERED`。

## 4. 已知非阻塞问题与后续入口
- HTTP 依赖整改（Stage 3.10，2026-12-24，已验收并基线冻结 `BL-STAGE3-10-HTTP-STDLIB-2026-12-24`）：移除 echo v3，改用标准库 `net/http.ServeMux`；`go.mod` 第三方依赖清零、删除 `go.sum`；独立复审 CONDITIONAL PASS；全量测试/vet/race PASS。
- 故障注入验证（Stage 3.9，2026-12-24）：已实施 Tier 1（`strace` syscall 注入，4 场景）、Tier 2（loop+dm-flakey，3 场景，含 `corrupt_bio_byte`）与 Tier 3（QEMU TCG VM 强制断电，2 场景）并全部 PASS；两次独立复审 CONDITIONAL PASS（0 BLOCKING）；已验收并冻结阶段基线 `BL-STAGE3-9-FAULT-INJECTION-2026-12-24`（`FI-06`）；真实物理断电/硬件缓存丢失仍为 `UNKNOWN`。

- 后续验证评估（2026-12-24，只读评估，未执行）：真实断电/硬件缓存丢失/OS/网络文件系统语义需虚拟机/基础设施工况，当前为 `UNKNOWN`；可优先补充 VM 级掉电与 syscall 故障注入实验环境评估；部署需另行授权，当前仅有 `WAL_PATH` 与默认 `:3000` 监听配置，尚未设计进程管理器/备份/监控/鉴权。


- 文档治理（Stage 3.7）：`.project-execution/` 已按 `YYYY-MM-DD_<topic-slug>` 规范布局并验收冻结阶段基线 `BL-STAGE3-7-DOC-MIGRATION-2026-12-24`（`DM-21`，用户 2026-12-24 验收 `DM-20`）；Commit/Push/部署仍未授权。

- 未修复的 MINOR/INFO 主要涉及测试精度、报告计数/措辞与非阻塞代码整洁性（见各审查报告 §6/§8）；如需修复须另行授权并重新审查。
- 后续可能的任务：根据需求授权修复 MINOR、进行真实环境/故障注入强化验证、文档/README/CHANGELOG 同步（`CHANGELOG.md` 目前包含此前已修改内容，P1-P6 细项同步未单独授权）、部署（未授权）。
- 历史记录：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`（legacy）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` 保留完整流程、决策与证据索引。
