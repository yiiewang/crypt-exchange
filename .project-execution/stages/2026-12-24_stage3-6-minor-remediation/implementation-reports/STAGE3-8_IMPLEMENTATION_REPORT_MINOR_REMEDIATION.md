# STAGE3-8_IMPLEMENTATION_REPORT_MINOR_REMEDIATION.md — Stage 3.6 遗留 MINOR/INFO 整改报告（REM-01）

> Deliverable ID：`REM-01` · Stage ID：`stage3-8` · 版本：V1 · 日期：2026-12-24
> 类型：`IMPLEMENTATION_REPORT` · Status：`SUBMITTED`

## 首屏摘要（面向人）

- **一句话结论**：Stage 3.6 最终审查遗留的 5 项 MINOR + 3 项 INFO 中，可整改项已全部完成：测试断言精度加强（MINOR-01/03/04/05）、报告与 Manifest 计数/措辞修正（MINOR-02/05/INFO-01）；INFO-02/03 为说明性条目无需改代码。
- **当前状态**：测试全量 `go test ./... -count=1`、`go vet ./...`、race 子集、`git diff --check` 全部 PASS；未提交。
- **需要你做什么**：确认整改结果；已更新 `CHANGELOG.md`；如需提交请另行授权。
- **关键要点**：
  1. MINOR-01：`TestStage36FZ04ResultUnionValidation` 改为对每类 `ManagementResult` 全部适用字段做缺失/额外/值变异表驱动断言，额外字段用例现真正触达 `unexpected managementResult fields`。
  2. MINOR-03：`TestStage36FZ10PublishSameCandidate` 增加输入 state 指针前后编码字节一致断言。
  3. MINOR-04：`TestStage36FZ03RequestHashVectors` 删除冗余未断言 `ref`/`refMut` 计算，新增 ClientID/IdempotencyKey/RequestID 元数据敏感性用例并收窄注释。
  4. MINOR-05：`TestStage36FZ05EnvelopeScopeIsolation` 增补 `PREPARE_FUNDS_MODE`/`ACTIVATE_FUNDS_TRADING` Scope 子用例；测试报告 §6 表述改为如实记录非阻塞精度问题。
  5. MINOR-02 / INFO-01：修正 P6 实施/测试报告与 Manifest §14 计数与角色口径（25 唯一目标名/27 实例、17 顶层测试、8 类 ResultKind、26 项篡改、7 个 t.Run 子测试），两份报告追加 `## 变更记录`（V2）。
- **未决问题 / 风险**：尚未经独立复审与用户验收；报告 §7 历史指纹保留为 V1 快照并在变更记录给出新文件哈希。

## 逐项整改

| 条目 | 位置 | 整改内容 | 状态 |
|---|---|---|---|
| MINOR-01 | `ledger/batch_validation_test.go` | ManagementResult 缺失/额外/值变异表驱动断言 | 已修复 |
| MINOR-02 | P6 实施报告、测试报告、Manifest §14 | 计数口径修正（25/27、17、8/9、26、7） | 已修复 |
| MINOR-03 | `engine/execution_test.go` | 输入 state 不可变编码断言 | 已修复 |
| MINOR-04 | `ledger/idempotency_test.go` | 删除冗余 ref/refMut；补元数据敏感性用例；收窄注释 | 已修复 |
| MINOR-05 | `ledger/batch_validation_test.go`、测试报告 | 资金模式 Scope 子用例；§6 措辞修正 | 已修复 |
| INFO-01 | P6 实施报告 | Manifest/注释角色口径说明 | 已修复 |
| INFO-02/INFO-03 | 审查报告 | 说明性条目，无代码改动 | 无需修改 |

## 验证结果（实际执行）

```text
go vet ./...                                   -> 退出码 0
go test ./... -count=1                         -> 全部 PASS (root/domain/engine/ledger/matching/wal)
go test -race -count=1 ./ledger ./engine -run 'TestStage36FZ0[345]|TestStage36FZ10PublishSameCandidate' -> PASS
git diff --check                               -> OK
gofmt -l ledger engine wal matching domain *.go -> 无输出
```

## 未覆盖项

- 独立复审、用户验收、Commit/Push 未执行（需另行授权）。
- 真实断电/硬件缓存丢失/OS 语义仍为 `UNKNOWN`（与既有 Stage 3.6 报告一致）。

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 新建整改报告 | 用户 2026-12-24 授权修复 Stage 3.6 全部遗留项 | 测试断言与 P6 报告计数措辞 | 用户授权；待独立复审 |
| V2 | 2026-12-24 | 按独立复审 NEW-01 修正 `funds_mode_global_batch_scope_mutations` 嵌套位置为同级子测试（不再重复 5 次）；新增 REM-02 独立审查报告（PASS，0 BLOCKING，残留 NEW-01~03 已在 V2 修正/登记） | 独立复审结论 PASS 及非阻断建议 | 测试结构与阶段记录 | 独立复审 PASS |
