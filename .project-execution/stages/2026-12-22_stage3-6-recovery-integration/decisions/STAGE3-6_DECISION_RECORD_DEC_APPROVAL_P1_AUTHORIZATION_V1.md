# STAGE3-6_DECISION_RECORD_DEC_APPROVAL_P1_AUTHORIZATION_V1.md

DECISION RECORD
- Decision ID：DR-STAGE3-6-DEC-P1-2026-12-23
- Project / Stage：crypt-exchange / Stage 3.6 剩余集成 — P0 决策与 P1 实施授权
- Task ID：PE-S36-INT-P0 / PE-S36-INT-P1 Rev 1
- Decision Type：设计批准（DEC-01～DEC-11）/ 实施授权（P1）/ 范围扩大授权（DEC-08 P1 文件）
- Question：是否批准 V2 设计中的 DEC-01～DEC-11 推荐方案，并授权哪个阶段实施？（Maintainer 上一条回复请求明示，如「批准全部 DEC 推荐方案，授权 P1」）
- Available Options：批准全部 DEC 推荐方案并授权 P1（建议，仅管理与资金 Planner）/ 修改部分 DEC 后再授权 / 暂不实施
- Selected Option：批准全部 DEC 推荐方案，授权 P1
- User Decision：批准全部 DEC 推荐方案，授权 P1
- Authorization Scope：① 批准 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md` 的 DEC-01～DEC-11 推荐方案；② 授权实施 P1（`PE-S36-INT-P1` Rev 1）仅限 V2 §3.4/§3.5 的 P1 文件：新增 `matching/management_planner.go`、`matching/management_planner_test.go`，修改 `ledger/market.go`（仅新增导出 `ValidAssetID` 薄封装）与 `ledger/market_test.go`（补导出测试），以及按 Manifest §8 登记的新增实施/测试报告（标准目录）；③ 允许 P1 测试与实现报告写入。
- Explicitly Excluded Actions：未授权 P2～P6 或任何 Engine/HTTP/Recovery/旧路径退场/FZ 目标测试实施；未授权修改白名单外文件（含 `matching/planner.go`、`ledger/state.go`、`wal/*`、`engine/*`、`main.go`、`server.go`、既有 docs、CHANGELOG.md、AGENTS.md、Makefile、orderbook/ 等，MAJOR-08 文件保持现状）；未授权 Commit/Push/合并/部署；未授权修改规格或 V1/V2 设计。
- Decision Timestamp：2026-12-23（日期；精确时刻 UNKNOWN）
- Related Deliverables：N-D1-V2（PASS，N-D2-V2）、Manifest §8（P1 产物）；P1 implementation/test/review
- Decision Status：AUTHORIZATION_GRANTED
