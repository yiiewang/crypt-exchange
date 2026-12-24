# STAGE3-6_DECISION_RECORD_P3_AUTHORIZATION_V1.md

DECISION RECORD
- Decision ID：DR-STAGE3-6-P3-2026-12-23
- Project / Stage：crypt-exchange / Stage 3.6 剩余集成 — P3 Snapshot 生命周期与 Close 语义
- Task ID：PE-S36-INT-P3 Rev 1
- Decision Type：实施授权（P3）
- Question：P2+P4 验收通过后，下一步是否授权 P3（Snapshot 生命周期与 Close 语义）？
- Available Options：授权 P3（推荐）/ 授权 P5 / 先修 P2 MINOR / 暂停
- Selected Option：授权 P3
- User Decision：授权 P3
- Authorization Scope：授权按 V2 §3.4 P3、§3.5A/B、§7、§8、§9、§10 实施 P3：允许修改 `engine/snapshot.go`、`engine/engine.go`（`lifecycleMu`/`closing`/Close 顺序与 Snapshot 协调）、`engine/snapshot_test.go`、`engine/recovery_test.go`（快照/恢复交互）、`ledger/snapshot.go`（仅 DEC-03 已批准的 `ErrSnapshotDirSyncUncertain` 包装、包内文件阶段故障注入点、可选 `os.Stat` 前置大小检查；不改 CXS3 DTO/校验语义）、`ledger/snapshot_test.go`（对应测试）及 Manifest §11 登记的 P3 报告；允许必要的 engine/snapshot 相关测试迁移（仅 V2 §3.5B 授权文件）。
- Explicitly Excluded Actions：未授权 P5（旧路径退场/旧 WAL 生产代码删除与测试迁移）、P6（FZ-01～FZ-11 最终验收/固定种子 Reference/最终证据）、P2/P4 的 6 项非阻塞 MINOR 修复（除非 P3 直接必需并报告？默认另行授权）；未授权修改 `main.go`、`server.go`、`wal/*`、`domain/*`、`matching/*`、`ledger` 其他文件、既有 docs/ V1/V2/Manifest/决策/审查报告、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 等范围外文件；未授权 Commit/Push/合并/部署。
- Decision Timestamp：2026-12-23（精确时刻 UNKNOWN）
- Related Deliverables：Manifest §11 P3-D1～D5
- Decision Status：AUTHORIZATION_GRANTED
