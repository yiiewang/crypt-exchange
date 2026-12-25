# STAGE3-6_DECISION_RECORD_FLEXIBLE_MODE_P5_P6_AUTHORIZATION_V1.md

DECISION RECORD
- Decision ID：DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23
- Project / Stage：crypt-exchange / Stage 3.6 剩余集成 — 模式切换 FLEXIBLE + P5/P6 预授权
- Task ID：PE-S36-INT-P5 Rev 1 / PE-S36-INT-P6 Rev 1
- Decision Type：运行模式切换（STRICT→FLEXIBLE）/ FLEXIBLE 一次性预授权（P5+P6）/ 范围与 L3 单独授权（指定旧 WAL 测试迁移）
- Question：是否确认切换为 FLEXIBLE（智能授权）模式？预授权范围选哪个？P5 旧 WAL 测试删除/合并/语义迁移（L3）如何处理？（通过原生 AskUserQuestion 获取）
- Available Options：
  1. 确认 FLEXIBLE / 保持 STRICT / 暂不切换
  2. P5+P6 收尾 / 仅 P5 / 仅 P6 / 其他范围
  3. 授权指定旧测试迁移 / 遇到时逐项申请
- Selected Option：
  1. 确认 FLEXIBLE
  2. P5+P6 收尾
  3. 授权指定旧测试迁移
- User Decision：确认 FLEXIBLE；P5+P6 收尾；授权指定旧测试迁移
- Authorization Scope：
  1. 自 2026-12-23 起运行模式切换为 FLEXIBLE；旧 STRICT 任务授权立即失效（已完成的历史任务/验收记录保留事实，不追溯变更；当前无在途异步任务）。
  2. FLEXIBLE 预授权范围：`PE-S36-INT-P5`（旧路径退场与旧 WAL 测试收口）与 `PE-S36-INT-P6`（FZ-01～FZ-11 最终验收与证据），仅限 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P5_P6_TASK_AUTHORIZATION_V1.md` 列出的模块/文件与操作层级（L2-DOC、L2-PROD[仅 P5 指定 wal 文件]、L2-TEST、L2-TEST-REMEDIATE、L2-TEST-EXEC；L1 只读默认允许）。
  3. L3 单独授权：允许 P5 对 V2 §3.5B/§9.4 明确列出的旧 WAL 测试（`wal/wal_test.go`、`wal/append_expected_test.go`、`wal/open_strict_test.go`、`wal/codec_test.go`）进行迁移、退役、合并或改变旧路径测试语义，须分析并记录覆盖的业务约束与迁移证据。
- Explicitly Excluded Actions：未授权 P5/P6 范围外任何文件/模块修改（含 `engine/*` 生产、`main.go`、`server.go`、`matching/*`、`ledger/*` 生产、`domain/*`、既有 docs、V1/V2/审查/决策/Manifest、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 等）；P6 不改生产代码（若发现需要修复生产代码须暂停报告另行授权）；除上述明确指定的旧 WAL 测试外，其他删除/合并测试/改变测试语义仍需逐项 L3 授权；未授权 Commit/Push/合并/部署；未授权文档迁移/重命名。
- Decision Timestamp：2026-12-23（精确时刻 UNKNOWN）
- Related Deliverables：Task Authorization `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_P5_P6_TASK_AUTHORIZATION_V1.md`；Manifest §12 P5、§13 P6
- Decision Status：AUTHORIZATION_GRANTED
