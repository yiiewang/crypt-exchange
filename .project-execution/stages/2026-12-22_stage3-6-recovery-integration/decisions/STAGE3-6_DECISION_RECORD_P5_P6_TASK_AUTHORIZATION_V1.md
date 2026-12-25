# Task Authorization — Stage 3.6 P5+P6（FLEXIBLE）

## 授权元数据
- Authorization ID：TA-STAGE3-6-P5P6-2026-12-23
- Project：crypt-exchange
- Stage / Milestone：Stage 3.6 Recovery / Integration — P5 旧路径退场、P6 FZ-01～FZ-11 最终验收与证据
- Task ID：`PE-S36-INT-P5` Rev 1、`PE-S36-INT-P6` Rev 1
- Task Revision：1
- Maintainer：Maintainer agent
- Created At：2026-12-23
- Updated At：2026-12-23

## 运行模式
- Mode：`FLEXIBLE`
- Mode Decision Reference：`DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23`（`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_FLEXIBLE_MODE_P5_P6_AUTHORIZATION_V1.md`）
- 上一次模式 / 授权版本（如切换）：`STRICT`；旧 STRICT 任务授权全部失效（无在途任务；历史完成记录保留事实）

## 授权主体与依据
- Granted By：`User`
- User Authorization Quote / Reference：用户 2026-12-23 原生结构化选择：模式「确认 FLEXIBLE」、范围「P5+P6 收尾」、L3「授权指定旧测试迁移」（Decision Record `DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23`）
- Authorization Scope Summary：在下方列明文件与操作层级内，授权 Maintainer 自主推进 P5 与 P6 的正常设计执行/实施/测试/独立审查流程，无需逐阶段重复询问实施授权
- Related Design Approval Reference：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（独立设计审查 PASS；DEC-01～DEC-11 推荐方案已由用户批准 `DR-STAGE3-6-DEC-P1-2026-12-23`）
- Related Task Specification：V2 §3.4 P5/P6、§3.5、§7.5、§8、§9、§10；Manifest §12/§13

## 授权范围
- Allowed Modules / Files / Directories：
  - P5 生产：`wal/wal.go`、`wal/codec.go`、`wal/open_strict.go`（仅注释/导出边界清理，不改严格状态机/错误分类/SnapshotValidator 签名）
  - P5 测试（含 L3 指定旧测试迁移）：`wal/wal_test.go`、`wal/append_expected_test.go`、`wal/open_strict_test.go`、`wal/codec_test.go`；旧 WAL 测试 fixture 仅可在 `_test.go` 构造；允许按 V2 §3.5B/§9.4 移除/迁移旧路径测试与 `openWAL` helper
  - P6 测试（不改生产代码）：V2 §3.5B 所列 FZ 目标测试落位测试文件（`wal/append_expected_test.go`、`wal/codec_test.go`、`wal/open_strict_test.go`、`wal/wal_test.go`、`ledger/apply_test.go`、`ledger/order_test.go`、`ledger/reservation_test.go`、`ledger/journal_test.go`、`ledger/state_test.go`、`ledger/settlement_test.go`、`ledger/orderbook_test.go`、`ledger/snapshot_test.go`、`ledger/idempotency_test.go`、`ledger/batch_validation_test.go`、`matching/planner_test.go`、`matching/management_planner_test.go`、`engine/engine_test.go`、`engine/execution_test.go`、`engine/management_test.go`、`engine/persistence_test.go`、`engine/recovery_test.go`、`engine/snapshot_test.go`、`engine/crash_helper_unix_test.go`、`engine/crash_helper_other_test.go`、`main_test.go`、`server_test.go`）
  - 文档/报告（L2-DOC，标准目录）：P5/P6 实施/测试/审查报告（Manifest §12/§13 登记路径）、Decision Record、Task Authorization、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` 中 P5/P6 状态记录、如有需要 `.project-execution/project-management/` 基线/状态新文件（仅经 Manifest 登记；不修改 legacy docs 除非另行授权）
  - 只读允许：项目全部代码/文档/Git 状态
- Forbidden Modules / Files / Directories：`engine/*` 生产代码、`main.go`、`server.go`、`ledger/*` 生产代码、`matching/*` 生产代码、`domain/*`、`wal/schema.go`（除非 V2 明确且报告，但当前不批准）、既有 `docs/*`（legacy 文件，除 Manifest 更新外）、V1/V2 设计文档、既有审查/决策记录、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/`、`go.mod`/`go.sum` 等；以及任何未列出的文件。
- Excluded Operations：P6 修改生产代码；其他既有测试删除/合并/语义修改（除 P5 指定 4 个 wal 测试文件外）；文档迁移/重命名；部署；真实数据操作。

## 授权层级与操作类别
- Authorization Level(s)：`L1`、`L2-DOC`、`L2-PROD`（仅 P5 指定 wal 生产文件）、`L2-TEST`、`L2-TEST-REMEDIATE`、`L2-TEST-EXEC`；L3 仅逐项列明如下
- Allowed Operations：
  - [x] L1 READ / INVESTIGATE / ANALYZE
  - [x] L2-DOC（仅 Manifest 登记的标准 P5/P6 报告/决策/状态记录）
  - [x] L2-PROD（仅 `wal/wal.go`、`wal/codec.go`、`wal/open_strict.go` P5 指定改动）
  - [x] L2-TEST（P5/P6 白名单测试新增/非语义维护）
  - [x] L2-TEST-REMEDIATE（P5/P6 白名单既有测试缺陷修复，保留原测试意图/断言标准）
  - [x] L2-TEST-EXEC（`go test`、`go test -race`、`go vet`、`go test -cover`、`git diff --check`、`gofmt -l` 等只读/验证命令）
  - [x] L3（仅下列指定项）
- L3 Separate Authorizations：
  - 操作 / 对象 / 范围：P5 对 `wal/wal_test.go`、`wal/append_expected_test.go`、`wal/open_strict_test.go`、`wal/codec_test.go` 中旧路径测试/旧锁互斥测试/旧 domain codec 测试进行迁移、退役、合并或改变测试语义
  - 用户授权原文或 Decision Record：`DR-STAGE3-6-FLEXIBLE-P5P6-2026-12-23`（用户原生选择「授权指定旧测试迁移」）
  - 是否允许删除/合并测试（须满足 `references/testing.md`）：仅限上述 V2 §3.5B/§9.4 明确列出的旧 WAL 测试；须在 P5 报告记录原覆盖业务约束、迁移/替换测试与理由
  - 是否允许改变既有测试意图/语义（L3 单独授权，须说明原意图、变更理由与分析）：仅限上述文件旧路径相关测试（旧 `wal.Open`/旧 domain codec/旧 `.lock` 互斥等已退场语义）；其他测试无效
  - Git Commit / Push / 部署：均 `NOT_GRANTED`
- Explicitly NOT Granted：Commit、Push、部署；P5/P6 白名单外任何文件修改；P6 生产代码修改；其他测试删除/合并/语义修改；既有文档迁移/重命名；任意范围扩大。

## 有效条件与失效
- Conditions / Preconditions：设计 V2 已独立审查 PASS 且 DEC-01～11 已批准；P5/P6 实施前按 Manifest 登记产物；每个实施/测试/审查仍须独立审查，最终验收由用户决定；发现范围外/重大风险立即暂停
- Valid Until / Validity：至 P5+P6 任务完成、用户验收/撤销、任务版本/范围变更或模式切换；不自动延续至其他阶段
- Revocation / Mode Switch Handling：用户撤销或切换模式立即失效；在途异步任务停止进一步变更并记录真实状态
- Authorization Validity：`EXPIRED`（P5/P6 完成并获用户最终验收；2026-12-24；Commit/Push/基线由 `DR-STAGE3-6-FINAL-2026-12-24` 单独授权）
- Revoked / Superseded At：2026-12-24（任务完成/验收后失效；实际时刻 UNKNOWN）
- Revocation / Change Evidence：P5-D5/P6-D4 用户验收 `DR-STAGE3-6-FINAL-2026-12-24`

## 独立审查与验收边界
- Independent Review Required：`YES`
- Design Approval：V2 设计审查 PASS 与 DEC-01～11 已批准（不因本授权自动替代未来设计变更）
- User Acceptance：`YES`（P5/P6 最终验收由用户决定，不因 FLEXIBLE 跳过）
- Commit / Push / Deploy：`NOT_GRANTED`（各自单独授权；验收也不自动授权）

## 子任务与并行授权传递
- Subagent / Async Task Authorizations：
  - 每个 P5/P6 子任务（Implementer/Reviewer）单独在 Prompt 中携带本 Authorization ID、Task ID/Rev、允许文件/层级/禁止事项；不得互相转授/扩大
  - Implementer 不得修改白名单外文件；Reviewer 仅只读审查并写入指定审查报告；均不得 Commit/Push
- 并行隔离：P5 与 P6 顺序执行；P6 在 P5 完成并经独立审查后进行；同一文件不并行修改
- 撤销通知方式：Maintainer 通过 Task Stop/消息通知在途 agent；平台无法确认取消时记录 UNKNOWN 并报告
