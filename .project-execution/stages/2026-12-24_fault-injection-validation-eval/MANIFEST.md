# MANIFEST.md — Stage 3.9（fault-injection-validation-eval）故障注入验证评估

## 阶段概览（面向人）

- 本阶段目标：评估把现有函数级故障注入+SIGKILL 验证扩展到 syscall/块设备/VM 级故障注入的可行性与方案。
- 当前进度：Tier 1（4 场景）、Tier 2（3 场景，含 T2-3）与 Tier 3（2 场景）全部 PASS；两次独立复审均 CONDITIONAL PASS（0 BLOCKING）；旧 NEW-01～05 已关闭，增量复审 NEW-06/07/08/09 已修正/记录；待用户验收与提交。
- 用户需要做什么：确认验收并授权提交。
- 未决问题 / 风险：真实断电/硬件缓存丢失仍 `UNKNOWN`；Tier 2 需 root；无独立复审/验收/Commit。

## Manifest 元数据

- Project：crypt-exchange
- Stage / Sub-stage：Stage 3.9 故障注入验证评估（`stage3-9`）
- Stage ID：`stage3-9`
- Manifest Version：V5
- Maintainer：Maintainer agent（当前会话）
- Task ID：`PE-FAULT-INJECTION-EVAL-001`
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- 运行模式：`FLEXIBLE`（用户 2026-12-24 选择「故障注入验证评估」）

## 产物摘要

| Deliverable ID | Stage ID | Task ID | Artifact Type | Artifact Name | Relative Path | Owner Role | Version | Status |
|---|---|---|---|---|---|---|---|---|
| FI-01 | stage3-9 | PE-FAULT-INJECTION-EVAL-001 | ANALYSIS | 真实故障注入可行性与评估 | `.project-execution/stages/2026-12-24_fault-injection-validation-eval/analysis/STAGE3-9_ANALYSIS_FAULT_INJECTION_VALIDATION.md` | Analyst | V2 | SUBMITTED |
| FI-02 | stage3-9 | PE-FAULT-INJECTION-EVAL-001 | IMPLEMENTATION_REPORT | 故障注入验证实施报告 | `.project-execution/stages/2026-12-24_fault-injection-validation-eval/implementation-reports/STAGE3-9_IMPLEMENTATION_REPORT_FAULT_INJECTION.md` | Implementer | V3 | SUBMITTED |
| FI-03 | stage3-9 | PE-FAULT-INJECTION-EVAL-001 | TEST_REPORT | 故障注入验证测试报告 | `.project-execution/stages/2026-12-24_fault-injection-validation-eval/test-reports/STAGE3-9_TEST_REPORT_FAULT_INJECTION.md` | Tester | V4 | SUBMITTED |
| FI-04 | stage3-9 | PE-FAULT-INJECTION-EVAL-001 | IMPLEMENTATION_REVIEW | 故障注入验证独立审查报告 | `.project-execution/stages/2026-12-24_fault-injection-validation-eval/review-reports/STAGE3-9_IMPLEMENTATION_REVIEW_FAULT_INJECTION.md` | Reviewer | V2 | VERIFIED |

## 产物详情

### FI-01

- Deliverable ID：`FI-01`
- Stage ID：`stage3-9`
- Task ID：`PE-FAULT-INJECTION-EVAL-001`
- Agent Task ID：无（主会话直接执行）
- Artifact Type：`ANALYSIS`
- Artifact Name：真实故障注入可行性与评估
- Purpose：盘点现有故障注入能力、实测环境工具/权限、给出 Tier 1/2/3 方案、证据边界与风险
- Relative Path：`.project-execution/stages/2026-12-24_fault-injection-validation-eval/analysis/STAGE3-9_ANALYSIS_FAULT_INJECTION_VALIDATION.md`
- Expected Format：Markdown
- Completion Criteria：现状/环境实测/分层方案/边界与风险/结论完整；不修改代码或执行破坏性实验
- Owner Role：Analyst
- Version：`V2`
- Status：`SUBMITTED`
- Depends On：用户 2026-12-24 选择「故障注入验证评估」
- Review Reference：待独立复审
- Acceptance Reference：待用户确认
- Supersedes：无
- Superseded By：无
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- Blockers / Notes：Tier 2 需用户确认 loop/dm 操作；Tier 3 需安装 qemu 或外部 VM
- Legacy / Origin：无

### FI-02

- Deliverable ID：`FI-02`
- Stage ID：`stage3-9`
- Task ID：`PE-FAULT-INJECTION-EVAL-001`
- Agent Task ID：无（主会话直接执行）
- Artifact Type：`IMPLEMENTATION_REPORT`
- Artifact Name：故障注入验证实施报告
- Purpose：记录新增验证资产（harness + Tier 1/Tier 2 脚本）与执行结果摘要
- Relative Path：`.project-execution/stages/2026-12-24_fault-injection-validation-eval/implementation-reports/STAGE3-9_IMPLEMENTATION_REPORT_FAULT_INJECTION.md`
- Expected Format：Markdown
- Completion Criteria：资产路径/作用、实际命令与结果、未覆盖项
- Owner Role：Implementer
- Version：`V3`
- Status：`SUBMITTED`
- Depends On：用户 2026-12-24 确认实施 Tier 1/Tier 2
- Review Reference：待独立复审
- Acceptance Reference：待用户验收
- Blockers / Notes：验证资产：`scripts/fault/harness/main.go`、`tier1_syscall_faults.sh`、`tier2_dm_flakey.sh`、`vminit/main.go`、`tier3_vm_powercut.sh`（哈希见下）；已安装 `qemu-kvm 6.2`
- Supersedes：无
- Superseded By：无
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- Legacy / Origin：无

### FI-03

- Deliverable ID：`FI-03`
- Stage ID：`stage3-9`
- Task ID：`PE-FAULT-INJECTION-EVAL-001`
- Agent Task ID：无（主会话直接执行）
- Artifact Type：`TEST_REPORT`
- Artifact Name：故障注入验证测试报告
- Purpose：记录 Tier 1/Tier 2 实际执行结果、证明边界、环境与清理核对
- Relative Path：`.project-execution/stages/2026-12-24_fault-injection-validation-eval/test-reports/STAGE3-9_TEST_REPORT_FAULT_INJECTION.md`
- Expected Format：Markdown
- Completion Criteria：命令、输出、边界、未覆盖项真实记录
- Owner Role：Tester
- Version：`V4`
- Status：`SUBMITTED`
- Depends On：`FI-02`
- Review Reference：待独立复审
- Acceptance Reference：待用户验收
- Blockers / Notes：T2-3 corrupt_bio_byte 已实现（feature 计数含名称=5）；Tier 2 断言已收紧（NEW-05 关闭）；真实物理断电/硬件缓存丢失仍 UNKNOWN
- Supersedes：无
- Superseded By：无
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- Legacy / Origin：无


### FI-04

- Deliverable ID：`FI-04`
- Stage ID：`stage3-9`
- Task ID：`PE-FAULT-INJECTION-EVAL-001`
- Agent Task ID：Platform agent ID `agent-28cc14c1-9ebf-45b3-9b14-5e8720d590e6`（独立 Reviewer agent）
- Artifact Type：`IMPLEMENTATION_REVIEW`
- Artifact Name：故障注入验证独立审查报告
- Purpose：独立复审 Tier 1/Tier 2 资产、实际重跑与报告一致性、安全清理、证明边界与规范
- Relative Path：`.project-execution/stages/2026-12-24_fault-injection-validation-eval/review-reports/STAGE3-9_IMPLEMENTATION_REVIEW_FAULT_INJECTION.md`
- Expected Format：Markdown
- Completion Criteria：独立性声明、输入 SHA、实际执行、问题分级、结论
- Owner Role：Reviewer（独立）
- Version：`V2`
- Status：`VERIFIED`
- Depends On：`FI-02`、`FI-03`
- Review Reference：不适用
- Acceptance Reference：待用户验收
- Supersedes：无
- Superseded By：无
- Created At：2026-12-24（精确时刻 `UNKNOWN`）
- Updated At：2026-12-24（精确时刻 `UNKNOWN`）
- Blockers / Notes：V1 结论 CONDITIONAL PASS（0 BLOCKING / 5 NON-BLOCKING；NEW-05 已随补强关闭）；V2 增量复审结论 CONDITIONAL PASS（0 BLOCKING）；NEW-06/07/08/09 已修正/记录
- Legacy / Origin：无

## 验证资产哈希（2026-12-24，最终）

| 文件 | SHA-256 |
|---|---|
| `scripts/fault/harness/main.go` | `b0953a108cdb6b142804c45fa169eadfff220eda90f08f186982a8d895081850` |
| `scripts/fault/tier1_syscall_faults.sh` | `c089d93ccceb87350c29de583031f7901c51c0bae5bfb123c8176319582061d3` |
| `scripts/fault/tier2_dm_flakey.sh` | `ea3588b6ae69b1a5bc64b0833819d073dcd778f4aca26ad418d42121d5e39e2f` |
| `scripts/fault/vminit/main.go` | `499a472eb3898e5d9848d317f7532cc88a7600a77a3b9f10a2c1d38d126a1073` |
| `scripts/fault/tier3_vm_powercut.sh` | `79a27bcee2ccd3e7d4ef00d7c72d0382ab719179fa82c8b01b506a9841e2b63e` |
| `CHANGELOG.md` | `2f3b3b97be5073859291f77b040a330d587703e71e2b047dcaa56f432df45d17` |
| `.project-execution/project-management/STAGES.md` | `e8bf527ed278a3864bebf760bcf3ec229d0161c06b987afdd151501efd5f568b` |
| `.project-execution/project-management/IMPLEMENTATION_STATUS.md` | `fc025ce58cee27da3bec82874ed3ff116ebefeb8159f11035a53ea35c28c2bc9` |
| `.project-execution/stages/2026-12-24_fault-injection-validation-eval/analysis/STAGE3-9_ANALYSIS_FAULT_INJECTION_VALIDATION.md` | `070617fa4d5588275aa51322715b415da68116701103ad2a82e7631bc9e6a635` |
| `.project-execution/stages/2026-12-24_fault-injection-validation-eval/implementation-reports/STAGE3-9_IMPLEMENTATION_REPORT_FAULT_INJECTION.md` | `1953a85678a4ead216c7e709eff71d15967c151127e0bc9984874ee291a2a9b7` |
| `.project-execution/stages/2026-12-24_fault-injection-validation-eval/test-reports/STAGE3-9_TEST_REPORT_FAULT_INJECTION.md` | `df870925b0666eeb95f8d59ce9c12a60fb759b1c81313fc7f9556c35c8553969` |
| `.project-execution/stages/2026-12-24_fault-injection-validation-eval/review-reports/STAGE3-9_IMPLEMENTATION_REVIEW_FAULT_INJECTION.md` | `e3d9e2b442e9db5997972a911724c2b1934eecd4e784bc0a8ed54583e059c43d` |

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 新建 Stage 3.9 Manifest 与 FI-01 登记 | 用户 2026-12-24 选择「故障注入验证评估」 | Stage 3.9 治理记录 | 待用户确认 |
| V2 | 2026-12-24 | 登记 FI-02/FI-03；记录 Tier 1/Tier 2 实施与测试结果、资产哈希、未覆盖项 | 用户 2026-12-24 确认实施 Tier 1/Tier 2 | Stage 3.9 治理记录 | 待独立复审与用户验收 |
| V3 | 2026-12-24 | 登记 FI-04 独立审查报告（CONDITIONAL PASS）；按复审修正 tier2 cleanup 挂载路径与测试报告措辞；补全产物字段与哈希表；FI-03 升 V2 | 独立复审完成（0 BLOCKING/5 NON-BLOCKING）并修正 NEW-01～04 | Stage 3.9 治理记录 | 独立复审 CONDITIONAL PASS；待用户验收 |
| V4 | 2026-12-24 | 补强：FI-01 升 V2、FI-02 升 V2、FI-03 升 V3；新增 Tier 2 T2-3 `corrupt_bio_byte` 与断言收紧（NEW-05）、Tier 3（`vminit` + `tier3_vm_powercut.sh`）；更新资产/文档哈希与阶段概览；已安装 qemu-kvm 6.2 | 用户 2026-12-24 授权可选补强 | 验证资产与 Stage 3.9 记录 | 待增量复审与用户验收 |
| V5 | 2026-12-24 | 登记增量复审 FI-04 V2（CONDITIONAL PASS）；FI-02 升 V3、FI-03 升 V4；关闭 NEW-05、修正 NEW-06/07/08/09（同步首屏/场景数/命令/措辞、T3 脚本去重与 fail-closed 分支、清理 `/tmp/fi-vminit`）；更新最终哈希表 | 增量复审（0 BLOCKING）与用户 2026-12-24 可选补强授权 | Stage 3.9 记录与验证资产 | 独立复审 CONDITIONAL PASS；待用户验收与提交 |
