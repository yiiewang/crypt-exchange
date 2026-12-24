# STAGE3-6_DECISION_RECORD_P2_P4_MERGE_AUTHORIZATION_V1.md

DECISION RECORD
- Decision ID：DR-STAGE3-6-P2P4-2026-12-23
- Project / Stage：crypt-exchange / Stage 3.6 剩余集成 — P2+P4 合并授权（解决 CancelOrderArgs.OrderID uint64 与 main.go 编译冲突）
- Task ID：PE-S36-INT-P2P4 Rev 1（P2 `PE-S36-INT-P2` + P4 `PE-S36-INT-P4` 合并实施）
- Decision Type：范围扩大授权 / 实施授权（P2+P4）
- Question：P2 因 `CancelOrderArgs.OrderID` 改 `uint64` 导致 `main.go`（P4 范围）编译失败及 root 测试依赖旧契约，与 P2 白名单冲突；选择「按方案 B 继续 P2 / 合并授权 P2+P4 / 暂停并重新评估」。
- Available Options：按方案 B 继续 P2（仅 engine 包验证，root 阻塞待 P4）/ 合并授权 P2+P4 / 暂停并重新评估
- Selected Option：合并授权 P2+P4（用户回复「B」）
- User Decision：B
- Authorization Scope：授权 P2+P4 合并实施：按 V2 §3.4 P2/P4、§3.5、§5、§6、§7（P2/P4 部分）、§8、§9、§10，允许修改/新增 P2 文件（`engine/engine.go`、`execution.go`、`management.go`、`persistence.go`、`recovery.go`、`snapshot.go` 及对应 engine 测试重写/迁移/退役）与 P4 文件（`main.go`、`server.go`、`main_test.go`、`server_test.go`、`main_stage2_3_2_test.go` 合并/退役）及 Manifest 登记的 P2/P4 报告；允许为 P2+P4 迁移/退役 V2 §3.5B 所列旧 engine/root 测试文件。目标：全仓库 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`git diff --check` 通过。
- Explicitly Excluded Actions：P3 完整 Snapshot `lifecycleMu`/`closing`/Close 等待语义与 `ledger/snapshot.go` 修改未授权（P2 仅允许 V2 P2 的最小 SaveSnapshot/`saveSnapshotFn` 注入层；若测试需要 P3 语义先报告）；P5 旧路径生产代码移除（`wal/*` 生产代码删除/修改）未授权；P6 FZ 最终验收未授权；未授权修改 `wal/*`、`domain/*`、`matching/*` 既有生产代码、P1 文件、既有 docs、V1/V2/Manifest/决策记录、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 等范围外文件；未授权 Commit/Push/合并/部署。
- Decision Timestamp：2026-12-23（精确时刻 UNKNOWN）
- Related Deliverables：Manifest §9 P2 P2-D1～D4、§10 P4 P4-D1～D4；本次合并实施报告/测试报告
- Decision Status：AUTHORIZATION_GRANTED
