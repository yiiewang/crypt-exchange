# STAGE3-6_TEST_REPORT_MANAGEMENT_PLANNER_V1.md — Stage 3.6 P1 管理与资金 Planner 测试报告

> **文档性质：TEST REPORT / EVIDENCE（P1 测试报告 / Manifest P1-D3）**
>
> - **Task ID / Revision**：`PE-S36-INT-P1` / `Rev 1`。
> - **阶段 / 产物**：Stage 3.6 剩余集成 P1（管理与资金 Planner）；Manifest §8 `P1-D3`。
> - **对应实施报告（P1-D2）**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_MANAGEMENT_PLANNER_V1.md`。
> - **设计/授权输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`（§4/§4.4/§9.3/§10.1）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_DEC_APPROVAL_P1_AUTHORIZATION_V1.md`（`AUTHORIZATION_GRANTED`）；`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §8。
> - **测试执行日期 / 环境**：2026-12-23；Linux amd64；`go version go1.24.13 linux/amd64`；分支 `stage3-design`；HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556`。
> - **Commit 字段**：`UNVERIFIED_DUE_TO_NO_COMMIT`（本任务未授权 Commit；按 `DEC-09` 记录 HEAD + 工作区指纹，不伪造 Commit）。
> - **工作区指纹观察值**：`git diff --binary | sha256sum` = `9691803f36b79d9db1ed99027cf86d37462972e28b47d51bd7cb3b609f76da34`（2026-12-23 10:35:11 +08:00 记录；该指纹覆盖 HEAD 相对工作区的已跟踪差异，含任务前既有 WIP 与整改基线；未跟踪文件不包含在 `git diff` 中）。
> - **代码/测试文件 SHA-256（记录时点）**：
>   - `matching/management_planner.go`：`2460d6105c9e0da14722a9f6ac24a52b9db6fa1fd3c2977c3cf38e547d6d3360`
>   - `matching/management_planner_test.go`：`d061590f1b76a93e87e90436092bc199280aa73f3a1dfda2520fa4f54079a1f2`
>   - `ledger/market.go`：`8955fa14fa15025242f36ee60c667046581afca465e897f60a77a5f256cf7f8f`
>   - `ledger/market_test.go`：`6079b2249d224715463efc48f81ab693701e2fd3da124e206198b42fd4f7ebfa`
> - **诚实性声明**：以下均为本轮实际执行命令与结果；未执行的 FZ-01～FZ-11、Engine/HTTP/Recovery、SIGKILL、真实断电等按 `NOT COVERED`/`UNKNOWN` 标注，不冒充完成或通过。

---

## 1. 测试范围与测试文件

本轮 P1 测试落位（白名单内）：

- 新增 `matching/management_planner_test.go`
- 修改 `ledger/market_test.go`（仅新增 `TestValidAssetIDExported` + `strings` import；既有测试保持）

覆盖 V2 §4.4 与 P1 验收要求：

| 验收点 | 覆盖测试 |
|---|---|
| 7 类 Planner 合法成功、Batch/Event/IdempotencyResult/ManagementResult/AccountVersionChanges 逐字段、真实 `ledger.ApplyBatch` 应用与状态变更、状态深比较不变 | `TestStage36PlanManagementCommands` 7 个子测试（`create_account`、`change_account_status`、`create_asset`、`change_asset_status`、`prepare_funds_mode`、`activate_funds_trading`、`simulated_credit`）及 `simulated_credit` 中第二次 Credit 游标推进 |
| `CreatedAt=-1` 拒绝（ErrInvalidCommandMeta、零 Batch、状态不变）与 `CreatedAt=0` 合法并 Apply | `TestStage36ManagementPlanRejectsNegativeCreatedAt`（7 类 Planner 各自子测试） |
| 零 Hash（ErrInvalidCommandMeta）、错配 Hash（ErrRequestHashMismatch）、错误 Scope、非法 ClientID/IdempotencyKey/RequestID、`Meta.AccountID` 规则（必填>=1 且等于目标 vs 必须为 0）、可见 ASCII 长度边界 64/128/128 | `TestStage36ManagementPlannerMetaAndHashValidation`（7 类 Planner ≤ 各自子测试） |
| Cursor 偏移/0/MaxUint64、状态 Cursor 不一致、WAL/Command/Event 游标耗尽、CreditID/JournalID 游标偏移与范围、两事件 `FirstEventSequence==MaxUint64` 溢出保护 | `TestStage36ManagementPlannerCursorValidation`（7 类 Planner + `simulated_credit` 额外子测试） |
| 7 类业务前置失败（重复账户/资产、缺账户/资产、非法枚举、状态不符/相同、Reason 空、Actor 非法、Scale>18、FundsMode 前置、ControlVersion 溢出、ConfigHash 不匹配、Amount<=0、FundsModeDisabled、账户类型/状态不符、资产非 ACTIVE、账户 Sequence 溢出等） | `TestStage36ManagementPlannerBusinessPreconditions` |
| `SIMULATED_CREDIT` 系统清算账户选择：无 SYSTEM/仅 USER、仅 FROZEN SYSTEM、单 ACTIVE、多 ACTIVE 取最小 `AccountID`、最小冻结后取次小、用户 ID 小于系统 ID 时账户版本变更升序、重复 200 次确定性、状态不变 | `TestStage36SimulatedCreditPlannerDeterministicSystemAccount` |
| AssetID 正反例（空、`btc`、`BTC/USD`、`BTC USD`、非 ASCII、33 字节、`BTC+USD`、`BTC@USD`；正向 1/32 字节与允许字符集），`ledger.ValidAssetID` 与 Planner 拒绝一致、`ApplyBatch` 对同一非法 AssetID 拒绝 `ErrInvalidBatch`、`ChangeAssetStatus`/`SimulatedCredit` 同样拒绝 | `TestStage36CreateAssetRejectsInvalidAssetID` |
| `ledger.ValidAssetID` 导出函数正反例、与内部 `validAssetID` 一致、长度/字符集/控制字符/非 ASCII 边界 | `ledger/market_test.go` `TestValidAssetIDExported` |
| nil state 确定性错误（无 panic、零 Batch） | `TestManagementPlannerRejectsNilState` |
| Planner 纯函数/确定性/不共享 Payload、IdempotencyResult、ManagementResult、IdempotencyKey、AccountVersionChanges 切片/底层数组，不修改 state | `TestManagementPlannerPureAndIndependentBatches` |
| 既有整改基线与 `ValidAssetID` 内部测试不回退 | `go test -count=1 ./...`（含 `ledger` 既有 `TestValidAssetID`、`TestMarketBindingConfigHashAndGenesis`、`TestNewGenesisStateRequiresExplicitNonEmptyConfig` 等） |

测试中所有成功 Batch 均调用真实 `ledger.ApplyBatch(state, batch, batch.WALSequence)` 验证可应用性与应用后状态/幂等 Index；拒绝路径均断言返回零值 `wal.EventBatch{}` 且 `state.Clone()` 深比较不变。测试未使用故障注入/sleep/随机；无包级可变钩子，全部可串行/并发安全并在 `-race` 下通过。测试中的 RequestHash 通过直接调用 `ledger.*RequestHash` 生成，不绕过或放宽 Planner 校验。

---

## 2. 基线全量命令结果

### 2.1 `go test -count=1 ./...`

实际输出（exit 0）：

```text
ok  	github.com/cloakscn/crypto-exchange	0.425s
ok  	github.com/cloakscn/crypto-exchange/domain	0.006s
ok  	github.com/cloakscn/crypto-exchange/engine	2.225s
ok  	github.com/cloakscn/crypto-exchange/ledger	0.070s
ok  	github.com/cloakscn/crypto-exchange/matching	0.039s
ok  	github.com/cloakscn/crypto-exchange/wal	0.438s
```

### 2.2 `go test -race -count=1 ./...`

实际输出（exit 0）：

```text
ok  	github.com/cloakscn/crypto-exchange	1.440s
ok  	github.com/cloakscn/crypto-exchange/domain	1.029s
ok  	github.com/cloakscn/crypto-exchange/engine	4.400s
ok  	github.com/cloakscn/crypto-exchange/ledger	1.281s
ok  	github.com/cloakscn/crypto-exchange/matching	1.190s
ok  	github.com/cloakscn/crypto-exchange/wal	2.896s
```

### 2.3 `go vet ./...`

实际结果：无输出，exit 0。

### 2.4 `go test -cover -count=1 ./matching/ ./ledger/`

实际输出（exit 0）：

```text
ok  	github.com/cloakscn/crypto-exchange/matching	0.038s	coverage: 87.2% of statements
ok  	github.com/cloakscn/crypto-exchange/ledger	0.069s	coverage: 65.3% of statements
```

补充观察（`go test -coverprofile` + `go tool cover -func`）：

- `matching/management_planner.go`：按 coverprofile 统计 298/316 statements（**94.3%**）；主要函数覆盖率：`validateManagementCreatedAt` 100%、`validateManagementCommandMeta` 100%、`verifyManagementRequestHash` 100%、`PlanCreateAccount` 91.7%、`PlanChangeAccountStatus` 97.3%、`PlanCreateAsset` 95.8%、`PlanChangeAssetStatus` 97.1%、`PlanPrepareFundsMode` 96.7%、`PlanActivateFundsTrading` 96.7%、`PlanSimulatedCredit` 92.7%、`selectActiveSystemAccount` 100%、`validateFundsControlState` 100%。
- `ledger/market.go`：`ValidAssetID` 100%；`MarketBinding.ConfigHash`/`buildMarketBindings` 100%；`ledger` 包整体 65.3% 为既有代码观察值，未将其作为 P1 指标。
- 覆盖率仅为观察值，不替代断言正确性验证。

### 2.5 `git diff --check`

实际结果：无输出，exit 0。

---

## 3. 定向测试结果

### 3.1 `matching` 定向测试

命令：

```bash
go test -count=1 -v ./matching/ \
  -run 'TestStage36(PlanManagementCommands|ManagementPlanRejectsNegativeCreatedAt|ManagementPlannerMetaAndHashValidation|ManagementPlannerCursorValidation|ManagementPlannerBusinessPreconditions|SimulatedCreditPlannerDeterministicSystemAccount|CreateAssetRejectsInvalidAssetID)|TestManagementPlanner'
```

实际结果（exit 0，`ok github.com/cloakscn/crypto-exchange/matching 0.039s`）：以下顶层测试及其全部子测试 PASS：

- `TestStage36PlanManagementCommands`（7 个子测试）
- `TestStage36ManagementPlanRejectsNegativeCreatedAt`（7 个子测试）
- `TestStage36ManagementPlannerMetaAndHashValidation`（7 个子测试）
- `TestStage36ManagementPlannerCursorValidation`（7 个子测试 + credit 额外游标/溢出子测试）
- `TestStage36ManagementPlannerBusinessPreconditions`（7 个子测试）
- `TestStage36SimulatedCreditPlannerDeterministicSystemAccount`（7 个子测试，含 `deterministic_repeated_200_times`）
- `TestStage36CreateAssetRejectsInvalidAssetID`（18 个正反例子测试）
- `TestManagementPlannerRejectsNilState`（7 个子测试）
- `TestManagementPlannerPureAndIndependentBatches`（7 个子测试）

### 3.2 `ledger` 导出封装与既有市场测试

命令：

```bash
go test -count=1 -v ./ledger/ \
  -run 'TestValidAssetID|TestMarketBindingConfigHashAndGenesis|TestNewGenesisStateRequiresExplicitNonEmptyConfig'
```

实际结果（exit 0，`ok github.com/cloakscn/crypto-exchange/ledger 0.008s`）：

- `TestMarketBindingConfigHashAndGenesis` PASS
- `TestNewGenesisStateRequiresExplicitNonEmptyConfig` 及其 8 个子测试 PASS
- `TestValidAssetIDExported` PASS
- 既有 `TestValidAssetID` PASS

---

## 4. 边界/故障边界说明

- 本轮 P1 测试属于纯函数单元测试 + 内存内真实 `ledger.ApplyBatch` 验证；**未使用**故障注入、真实 syscall/OS 边界、子进程 SIGKILL 或真实断电测试。
- 所有状态变化断言基于 `ledger.StateStore.Clone()` 深比较与实际 `ApplyBatch` 返回 Candidate；不依赖时序/随机数/sleep。
- `ApplyBatch` 拒绝非法 AssetID 的断言通过修改合法 Planner 批次中的 `AssetCreatedPayload.AssetID` 与对应 `ManagementResult.AssetID`（保持结果与事件一致）后调用真实 `ApplyBatch`，验证 `ErrInvalidBatch`；Planner 对相同非法值返回 `ErrInvalidCommandMeta`（符合 `INT2-DR-MINOR-01` 澄清）。
- 系统清算账户确定性测试在同一 StateStore 上重复规划 200 次并断言恒定选择最小 `SYSTEM+ACTIVE` AccountID，验证不依赖 Go map 迭代顺序。

---

## 5. 文件范围核对

任务开始时工作区已有大量未提交 WIP 与整改基线（`git status --short --untracked-files=all` 包含多项既有 `M`/`D`/`??`，含 `matching/planner.go`、`matching/planner_test.go` 等，均保持原状）。本轮结束后与 P1 白名单相关的状态为：

```text
 M ledger/market.go
 M ledger/market_test.go
?? matching/management_planner.go
?? matching/management_planner_test.go
?? docs/stages/stage3/stage3-6/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_MANAGEMENT_PLANNER_V1.md
?? docs/stages/stage3/stage3-6/test-reports/STAGE3-6_TEST_REPORT_MANAGEMENT_PLANNER_V1.md
```
> [迁移注记 2026-12-24] 以上为迁移前真实命令输出原文，保留旧 `docs/` 路径；旧→新路径映射见 `.project-execution/stages/2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` §3.2 与 `DM-06`。

- `ledger/market.go` / `ledger/market_test.go` 在本任务前已为修改状态（既有整改 WIP）；本轮仅新增 `ValidAssetID` 薄封装/注释与 `TestValidAssetIDExported`/`strings` import。
- 未修改白名单外文件；未执行 Commit/Push/Reset/Checkout/Stash/Clean；未删除/弱化既有测试。

---

## 6. 未覆盖项与 UNKNOWN

- **NOT COVERED（本任务范围外）**：P2～P6 的 Engine 管理内部 API、单写者/幂等运行时、HTTP/Server 适配、Recovery/Snapshot 生命周期、旧路径退场、FZ-01～FZ-11 目标测试名称、SIGKILL 子进程与固定种子 Reference 测试。
- **UNKNOWN**：真实断电/硬件缓存丢失语义；仓库外调用方情况；P2 中 Engine 对 `matching.ErrNoActiveSystemAccount`/`ErrInvalidCommandMeta` 等错误的映射行为（尚未实现）。
- `matching/management_planner.go` 未覆盖防御分支主要位于不可达/内部一致性路径（`buildManagementBatch` 空事件/缺失 `ManagementResult`、`globalEventBuilder` 0 序列、`simulatedCreditVersionChanges` 缺失账户等）；已在实现报告中说明。
- 本测试报告不构成 P1 独立实施审查（P1-D4）或用户验收（P1-D5）。
