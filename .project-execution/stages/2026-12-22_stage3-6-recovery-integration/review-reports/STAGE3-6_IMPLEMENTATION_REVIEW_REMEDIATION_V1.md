# STAGE3-6_IMPLEMENTATION_REVIEW_REMEDIATION_V1.md — Stage 3.6 流程偏离整改实施独立审查报告

> **文档性质：INDEPENDENT IMPLEMENTATION REVIEW（整改实施独立审查 / M-D5 产物）**
>
> - **Task ID / Revision**：`PE-S36-REM-IR-001` / `Rev 1`（仅对当前输入版本与授权范围有效；输入或范围变化须由 Maintainer 更新任务并重新审查）。
> - **独立性声明**：本报告由独立 Reviewer agent（`impl-reviewer`）编写。该 agent **未参与** `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md` 的整改设计，**未参与** `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_REMEDIATION_V1.md` 记录的任何整改实施，**未参与** 既有 Stage 3.6 未提交实现/测试的编写，**未参与** D2 事后设计、D3 事后设计审查或 M-D2 整改设计审查；未接受 Designer/Maintainer/Implementer 的结论作为替代证据，所有关键结论均以本次独立只读检查源码、测试、Git 状态与实际命令结果为依据。
> - **审查对象**：
>   - M-D3 整改实施 Diff：白名单内 9 个生产文件 + 11 个测试文件（见 §4.1）；
>   - M-D4 实施报告：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_REMEDIATION_V1.md`（Task `PE-S36-REM-IMP-001` Rev 1）；
>   - 对照输入：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md`（`PE-S36-REM-001` Rev 1）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_REMEDIATION_V1.md`（`PE-S36-REM-DR-001` Rev 1，`CONDITIONAL PASS` + `MINOR-REM-01`～`09`/`INFO-REM-01`～`06`）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` 等规格文档、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §4/§5/§6。
> - **输入 Git 版本**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556`（`Implement Stage 3.5 funded orders, settlement, and matching planner`）+ 未提交脏工作区。执行审查命令时 `git status --short` 共 41 项（23 `M` + 2 `D` + 16 未跟踪）；本报告创建后为 42 项（仅新增本文件）。
> - **审查日期**：2026-12-22。
> - **审查方式与范围**：只读检查仓库源码/测试/文档/Git 状态/Diff，并实际执行测试、race、vet、覆盖率、定向测试与静态 grep；**仅创建本报告文件**。未修改任何生产代码、测试代码、整改设计、其他文档或被审查对象；未执行任何 Git 写操作（无 Commit/Push/Reset/Checkout/Stash/修改索引）。
> - **重要声明**：本报告的 `PASS` **仅表示整改实施 Diff 与测试证据在本次审查范围内符合已审查整改设计、无 BLOCKER/MAJOR 级正确性/安全/范围问题**；**不等于用户验收**，**不构成** Commit、Push、合并、部署或 Stage 3.6 整体验收授权。`BLOCKER-01`～`BLOCKER-06`、完整 Recovery、Engine/HTTP、管理/模拟入账/资金模式 Planner、`MAJOR-08` 范围外文件处理、FZ-01～FZ-11 等仍为范围外/未完成，本报告不作完成声明。

---

## 1. 审查结论

**主结论：`PASS`（整改实施通过；附 2 项非阻塞 MINOR 观察项与若干 INFO 说明）。**

具体含义：

1. **逐项整改符合设计**：`MAJOR-01`～`MAJOR-07` 与 `MINOR-03` 的生产代码与测试实现均可在当前工作区源码中独立定位并验证，符合 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md` 的方案、错误语义、fail-closed 与测试验收要求；`MINOR-REM-01`～`MINOR-REM-09`、`INFO-REM-01/02` 条件已落实或有明确记录。
2. **范围合规**：实施时间窗内（2026-12-22 19:38 之后）实际发生改动的代码/测试文件**恰好为批准白名单**的 9 个生产文件 + 11 个测试文件；其余工作区变更（`AGENTS.md`、`CHANGELOG.md`、`Makefile`、`orderbook/` 删除、既有 `docs/*`、`engine/*`、`ledger/apply.go`、`ledger/state.go`、`ledger/cursor.go` 等）在实施前已存在，当前 mtime 均早于实施开始时间，未被本轮修改；`MAJOR-08` 禁止/范围外内容保持现状。Git 无新 Commit（HEAD 未变）。
3. **测试真实性**：独立执行 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`go test -cover -count=1 ./ledger/ ./matching/ ./wal/`、定向专项测试（`wal` 60 RUN、`ledger` 97 RUN、`matching` 86 RUN 全部 PASS）、`git diff --check`、`gofmt -l` 与静态 grep，结果与实施报告 §7 记录一致（含覆盖率 `ledger 65.3%`、`matching 82.4%`、`wal 76.5%`、定向 RUN 数 60/97/86）；未发现伪造输出、删除/弱化既有有效测试或把未执行项标 PASS 的情况。
4. **问题等级**：本次审查 **0 项 BLOCKER、0 项 MAJOR**。发现 2 项非阻塞 MINOR（测试隔离度与测试平台可移植性）及若干 INFO/残余边界说明（见 §6），不影响整改目标达成与合规范畴。
5. **不得误读**：`PASS` 不是用户验收，不代表 Stage 3.6 整体完成或可 Commit/Push；`BLOCKER-01`～`BLOCKER-06`、完整 Recovery/Engine/HTTP、管理 Planner、FZ-01～FZ-11、真实断电/OS 故障仍为 `NOT COVERED`/`UNKNOWN`，需后续授权与任务关闭。

---

## 2. 审查方式、输入版本与独立执行命令

### 2.1 输入版本与工作区事实

| 项目 | 独立核实结果 |
|---|---|
| 分支 / HEAD | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556`（`git log -1`：2026-12-19 12:01:58 +0800） |
| 工作区状态（审查前） | `git status --short` 41 项：23 `M` + 2 `D`（`orderbook/orderbook.go`、`orderbook/orderbook_test.go`）+ 16 未跟踪 |
| `git diff --stat` | `25 files changed, 2451 insertions(+), 2293 deletions(-)`（含实施前既有未提交 WIP；非本轮独立增量口径） |
| 实施时间窗内实际变动文件 | 19:38 之后 mtime 变更共 22 个文件：20 个白名单代码/测试文件 + `docs/STAGE3_6_REMEDIATION_IMPLEMENTATION_REPORT.md` + `docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md`（后者为 Maintainer 记录更新，见 `IR-INFO-01`） |
| 禁止/范围外文件状态 | `CHANGELOG.md`、`AGENTS.md`、`Makefile`、`docs/APPLY/SCHEMA/TEST_PLAN/ARCH`、`engine/`、`main.go`、`server.go`、`domain/`、`ledger/apply.go`、`ledger/state.go`、`ledger/cursor.go`、`orderbook/` 删除状态：mtime 均早于 19:38 实施窗口，未在本轮修改/回退 |
| 被审查实施报告 | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_REMEDIATION_V1.md`（298 行，任务 `PE-S36-REM-IMP-001` Rev 1） |

### 2.2 本次实际执行的只读命令与结果（均在 `/data/workspace/crypt-exchange` 执行）

| 命令 | 实际结果 |
|---|---|
| `git status --short` / 统计 | 41 项（23 `M` + 2 `D` + 16 `??`）；新增本报告后 42 项，仅新增本文件 |
| `git rev-parse HEAD` / `git branch --show-current` | `dde668f5dc97990a0eec374cf320f4d44f5cf556` / `stage3-design` |
| `git diff --stat` | `25 files changed, 2451 insertions(+), 2293 deletions(-)` |
| `git diff --check` | 无输出，exit 0 |
| `go test ./...` | exit 0；root/domain/engine/ledger/matching/wal 全部 `ok`（cached） |
| `go test -count=1 ./...` | exit 0；`root 0.416s`、`domain 0.008s`、`engine 2.126s`、`ledger 0.066s`、`matching 0.015s`、`wal 0.459s` 全部 `ok` |
| `go test -race -count=1 ./...` | exit 0；`root 1.457s`、`domain 1.030s`、`engine 4.142s`、`ledger 1.295s`、`matching 1.062s`、`wal 2.897s` 全部 `ok` |
| `go vet ./...` | exit 0，无输出 |
| `go test -cover -count=1 ./ledger/ ./matching/ ./wal/` | exit 0；`ledger 65.3%`、`matching 82.4%`、`wal 76.5%`（与实施报告 §7.3 数值一致） |
| `go test -count=1 -v ./wal/ -run 'TestOpenStrict|TestLegacyOpenRejectsOpenStrictLock|TestLegacyOpenLockCompatibilityWithOpenStrict|TestStrictScanNoTruncateSignatureAndBehavior|TestStrictClientOrderIDValidation'` | exit 0；`60` 个 `=== RUN`（含子测试）全部 PASS（与实施报告 §7.2 的 60 一致） |
| `go test -count=1 -v ./ledger/ -run 'TestApplyRejectsInvalidClientOrderID|TestValidateOrderRecordRejectsInvalidClientOrderID|TestGenesisEmptyAssetsAllowedAndRuntimeRejectsTrading|TestMarketAssetDisabledRejectsNewTradingButKeepsHistory|TestMarket|TestNewGenesisState|TestSnapshot|TestLegacy|TestValidFunded|TestSaveAndLoadSnapshotFile'` | exit 0；`97` 个 `=== RUN` 全部 PASS（与报告 97 一致） |
| `go test -count=1 -v ./matching/ -run 'TestPlanner|TestLimit|TestMarket|TestPlan'` | exit 0；`86` 个 `=== RUN` 全部 PASS（与报告 86 一致） |
| `gofmt -l <20 个白名单代码/测试文件>` | 无输出，exit 0 |
| `grep -rn "AddMarket" --include='*.go' .` | 无匹配（exit 1） |
| `grep -rn "allowTruncate" wal/*.go` | 仅旧 `scanFile`：`wal/wal.go:441,460,476`；严格路径无 |
| `grep -rn "Truncate" wal/open_strict.go` | 仅 `wal/open_strict.go:330` 的 `ErrTruncatedRecord` 标识符，无截断调用 |
| `grep -rn "\.Truncate(\|\.Sync()" wal/open_strict.go wal/wal.go` | `wal/open_strict.go` 无匹配；`wal/wal.go` 仅旧 `scanFile` 的 `:526`/`:529` 与 `syncDir` 的 `:633` |
| `find . -type f -newermt '2026-12-22 19:38:00'`（排除 `.git`） | 20 个白名单代码/测试文件 + 实施报告 + `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` |

**未执行、未声称执行**：真实 OS/syscall/磁盘故障注入（权限、ENOSPC）、真实断电/硬件缓存丢失、SIGKILL 子进程专项、FZ-01～FZ-11、固定种子模型、真实 Engine/HTTP/Recovery 端到端集成、网络/共享文件系统 `flock` 与 inode 行为验证。以上均按 `NOT COVERED`/`UNKNOWN` 记录（见 §7）。

---

## 3. 逐项整改符合性核对

> 证据均以本次独立读取的源码/测试行号与定向测试输出为准。

### 3.1 MAJOR-01：新旧 WAL 排他锁目标统一

**结论：符合。**

- 旧 `wal.Open`（`wal/wal.go:77-154`）：保留 `<path>.lock` 创建与 `acquireLock(lockFile)`（`:85-103`）；打开数据文件后新增 `acquireLock(file)`（`:119-126`）；`ErrLocked` 时关闭数据 fd 并 `cleanupLock()` 后返回 `fmt.Errorf("%w: %s", ErrLocked, absPath)`；其他错误返回 `wal: lock data file: %w`；成功后才执行新建目录 `syncDir` 与旧 `scanFile`。入口注释明确为过渡旧路径、不新增调用方、旧路径退场属 `BLOCKER-03`（`:67-76`）。
- `Close`（`wal/wal.go:382-407`）：先对 `w.file` 执行 `releaseLock` 再 `Close`；仅当 `w.lockFile != nil && w.lockFile != w.file` 时释放/关闭 `.lock`，避免严格实例（`lockFile == file`）重复释放；保留 `w.closed` 幂等与 `errors.Join` 聚合。
- `OpenStrict`（`wal/open_strict.go:73-237`）：保持同数据 fd 锁/同 fd 扫描/同 fd 追加；从不创建/锁定 `.lock`；目录预检继续允许已存在 `.lock`（`:96-101`）；注释明确与旧 `Open` 数据 fd 锁互斥（`:60-62`）。
- 测试：`wal/open_strict_test.go` 中 `TestOpenStrictRejectsLegacyOpenLock`（`:669`）、`TestLegacyOpenRejectsOpenStrictLock`（`:701`）、`TestOpenStrictConcurrentSingleWinner`（`:739`，8 并发恰好 1 成功 7 `ErrLocked`，文件字节/目录条目不变）；`wal/wal_test.go` 新增 `TestLegacyOpenLockCompatibilityWithOpenStrict`（`:1162`，`.lock` 存在、双向互斥、关闭后可重开）；既有 `.lock`/双开/跨进程锁测试保持 PASS。定向运行全部通过。

### 3.2 MAJOR-02：`clientOrderId` 统一约束（Codec + Apply + Snapshot 静态不变量）

**结论：符合。**

- 严格 Codec（`wal/codec.go`）：新增 `MaxClientOrderIDLength = 64`、`ValidClientOrderID`（`:41-48`，复用 `validVisibleASCII` 1..64 / `0x21..0x7E`，见 `:2479-2489`）、`strictClientOrderIDField`（`:803-813`）。全部校验点接入：共享 fill 校验 `:1010`（覆盖 `OrderPartiallyFilled`/`OrderFilled`）；`EventOrderAccepted`/`EventOrderRejected` 共享分支 `:1151`；`EventOrderOpened` `:1214`；`EventTradeExecuted` `takerClientOrderId` `:1273` 与 `makerClientOrderId` `:1276`；`EventOrderCanceled` `:1331`。`encodeStrictPayload` 经 marshal 后调用 `decodeStrictPayload`，编码路径自动覆盖；失败包装 `ErrInvalidPayload`。旧 `encodePayload`/`decodePayload` 位于 `:2875/:2968`，未改旧格式语义；`wal/schema.go` 未改。
- Apply（`ledger/order.go`）：`validateOrderRecord` 追加 `!wal.ValidClientOrderID(order.ClientOrderID)`（`:57-62`）；`applyOrderAccepted`（`:411`）、`applyOrderRejected`（`:450`）、`applyOrderOpened`（`:486-487`，保留与 order 相等校验）、`applyTradeExecuted`（`:511` 双字段，保留与 taker/maker order 相等校验 `:540`）、`applyOrderFill`（`:581` 入口校验，共用于 PartiallyFilled/Filled）、`applyOrderCanceled`（`:684`）均返回 `ErrInvalidOrder`；Snapshot/Replay 经 `validateInvariants → validateTradingInvariants → validateOrderRecord` 覆盖。
- Planner（`matching/planner.go:213,435,890`）：`clientOrderId` 改用 `wal.ValidClientOrderID`，错误语义明确。
- 测试：`wal/codec_test.go:1388 TestStrictClientOrderIDValidation` 覆盖 7 类事件/8 字段（含 TradeExecuted taker/maker 独立）、正向 `"a"`/64 字节/`"!~"`、非法 `""`/65/空格/`\x00`/`\n`/`\x7f`/`中`，编码与解码双路径断言 `ErrInvalidPayload` 并校验字段值保持；`ledger/order_test.go:525 TestApplyRejectsInvalidClientOrderID` 覆盖 9 个子场景 × 5 类非法值，断言 `ErrInvalidOrder` 且 `reflect.DeepEqual` 状态不变；`TestValidateOrderRecordRejectsInvalidClientOrderID`（`:600`）断言 `ErrInvalidOrder`/`ErrInvalidState`；`ledger/snapshot_test.go:359 TestSnapshotRejectsInvalidOrderClientOrderID` 替换订单 `clientOrderId` 重建记录后断言 `ErrSnapshotInvalidState`，并验证合法 round-trip。

### 3.3 MAJOR-03：Snapshot 启动配置 fail-closed

**结论：符合。**

- `ledger/snapshot.go` 新增 `ErrSnapshotInvalidConfig`（`:40`）与 `validateExpectedSnapshotConfig`（`:986-995`）：`expectedMax == 0` 拒绝；市场配置复用 `buildMarketBindings`（`ledger/market.go:51-66`，非空/结构/唯一/含 nil 与空 slice）并包装为 `ErrSnapshotInvalidConfig`。
- 三个公共入口均入口先校验配置：`DecodeSnapshotPayload`（`:999`）、`DecodeSnapshotRecord`（`:2504`，早于 `CXSN`/magic/长度/CRC）、`LoadSnapshotFile`（`:2602`，早于 `os.ReadFile`）。
- `DecodeSnapshotPayload` 删除 `expectedMarkets != nil` 与 `expectedMax != 0` 跳过分支：`ValidateMarketsConfig(state.Markets, expectedMap)` 无条件执行（不匹配保留 `ErrSnapshotInvalidState`，`:1185-1187`）；`state.MaxIdempotencyEntries != expectedMax` 无条件比较（不匹配保留 `ErrSnapshotInvalidPayload`，`:1188-1191`）。Snapshot 格式/DTO/编码校验未变。
- 测试：`ledger/snapshot_test.go:257 TestSnapshotRejectsMissingStartupConfig` 对 payload/record/file × nil/empty/zero/重复/非法 binding 均断言 `ErrSnapshotInvalidConfig`，并验证缺失文件在无效配置下先返回配置错误（不读文件）；`TestSnapshotLegacyFormatRequiresConfigStillClassified`（`:306`）验证合法配置下 `ErrSnapshotLegacyFormat`、无配置 `ErrSnapshotInvalidConfig`；既有 `TestSnapshotCXS3Rejections` 中市场/上限不匹配断言与 `TestSaveAndLoadSnapshotFile` 保持 PASS。

### 3.4 MAJOR-04：Planner 幂等元数据与 Cursors 契约收紧

**结论：符合。**

- `matching/planner.go:14-58`：新增 `ErrInvalidCommandMeta`/`ErrRequestHashMismatch`/`ErrCursorMismatch` 与 `CommandMeta{ClientID, IdempotencyKey, Scope, RequestID, RequestHash, AccountID}`；`PlaceInput`/`CancelInput` 仅保留 `Meta CommandMeta` 为唯一元数据来源，已无分散的 `AccountID/ClientID/IdempotencyKey/RequestID/RequestHash` 字段。
- `MINOR-REM-02` 落实：原字符串 helper 重命名为 `validateCommandMetaIdentity`（`:60-71`），`buildBatch` 调用同步更新（`:349`）；新 `validateCommandMeta(meta, expectedScope)`（`:73-87`）校验 Scope、`AccountID>=1`、ClientID/Key/RequestID 可见 ASCII 长度、非零 RequestHash（零 Hash 返回 `ErrInvalidCommandMeta`，不再回填）。`verifyPlaceRequestHash`/`verifyCancelRequestHash`（`:97-116`）按 `ledger.PlaceLimitRequestHash`/`PlaceMarketRequestHash`/`CancelRequestHash` 复算并拒绝不一致。`validateBaseCursorInputs`（`:118-138`）先调用 `state.Cursors.ValidateState(state)`，失败用 `fmt.Errorf("%w: %v", ErrCursorMismatch, err)` 保留 `ErrCursorMismatch` 与原因文本；校验 WAL/Command/Event 序列（含 `math.MaxUint64` 溢出防护）；`validatePlaceCursorInputs`（`:140-157`）校验 OrderID/ReservationID/FirstTradeID/FirstJournalID 等于 `Next*`；`validateCancelCursorInputs`（`:159-167`）校验 FirstJournalID。
- `planOrder`（`:432-447`）、`planRejectedMarket`（`:887-895`）、`PlanCancel`（`:927-935,950-952`）删除零 Hash 回填并将校验前置于构建 Batch；Cancel 订单存在/AccountID 匹配在业务检查中拒绝；`buildBatch`（`:344-410`）只读、继续拒绝零 Hash、`OriginalResponseSummary` 确定性派生（成功 `{200,"OK",""}`；拒绝 `{400,"REJECTED",reason}`），`CreatedAt` 透传；Planner 不写状态/不分配 Cursors。
- 测试：`matching/planner_test.go` 全部夹具迁移至 `CommandMeta` 与真实 Hash（`normalizePlaceInput`/`normalizeCancelInput` `:165-211` 仅在未提供时计算合法 Hash，不再清空）；新增 `TestPlannerRejectsZeroAndMismatchedRequestHash`（`:610`，limit/market/cancel × 零/篡改/字段变更）、`TestPlannerAcceptsExplicitCommandMeta`（`:734`，含成功/拒绝摘要/透传/CreatedAt 断言）、`TestPlannerRejectsInvalidCommandMeta`（`:856`）、`TestPlannerValidatesCursorsReadOnly`（`:917`，含 `place_state_cursors_inconsistent` 映射 `ErrCursorMismatch` 与 overflow guard、Cancel 账户不匹配）、`TestPlannerDoesNotMutateStateOrInput`（`:1035`）；既有 limit/crossing/market/cancel 流程测试保持 PASS。

### 3.5 MAJOR-05：`AddMarket` 生命周期与 Genesis/市场不变量边界

**结论：符合。**

- `ledger/market.go`：删除导出 `(*StateStore).AddMarket` 与 `validateMarketBinding`；新增 `buildMarketBindings`（`:45-66`，非空/结构合法/唯一，返回 map 副本，不要求资产存在，附静态/运行时边界注释）；`validateMarketActive`（`:68-86`）保持不变。全仓 `grep "AddMarket" --include='*.go'` 无匹配。
- `ledger/idempotency.go:211-239`：`NewGenesisState(markets []MarketBinding, maxIdempotencyEntries uint64)` 显式参数；零上限返回 `ErrInvalidIdempotency`；市场经 `buildMarketBindings` 校验；设置 `Control.ConfigHash = MarketsConfigHash(state.Markets)`、`Cursors.ValidateState`、`validateInvariants`；无 `DefaultMaxIdempotencyEntries` 回退；注释声明 Genesis 不可变且为唯一公开构造入口。
- `ledger/order.go:145-201`：`validateTradingInvariants` 改用 `validateMarketBindingStructure`（静态结构 + orderbook 对应，不要求 Assets 存在）；运行时继续走 `validateMarketActive` 与模拟入账资产 ACTIVE 校验；未修改 `ledger/state.go`/未新增持久化字段。
- `MINOR-REM-03` 落实：`TestGenesisEmptyAssetsAllowedAndRuntimeRejectsTrading`（`ledger/order_test.go:622`）先建合法账户并启用资金模式/交易，无资产静态不变量通过，订单与模拟入账均返回 `ErrAssetNotFound` 且状态不变；`TestMarketAssetDisabledRejectsNewTradingButKeepsHistory`（`:671`）仅将资产置 `DISABLED`，静态不变量/Snapshot 编解码通过，新订单/模拟入账返回 `ErrInvalidTransition` 且状态不变，另验证删除历史引用资产使静态不变量返回 `ErrInvalidState`（符合审查 `MINOR-REM-03` 修正）。
- 测试迁移：`market_test.go` 改为 ConfigHash 确定性 + `NewGenesisState` 合法/非法配置（含多市场、nil/空/重复/零上限/结构错误）；`order_test.go`、`batch_validation_test.go`、`idempotency_test.go`、`planner_test.go` 调用全部适配显式 Genesis；`TestNoExportedAddMarket` 按 `INFO-REM-05` 以静态检查项（grep）处理，未伪造自动化测试。全量测试 PASS。

### 3.6 MAJOR-06：旧 Reservation 拒绝测试补正

**结论：符合。**

- `ledger/order.go:13-15`：定义 `ErrLegacyReservationCarrier = fmt.Errorf("%w: legacy two-event reservation carrier is not supported", ErrInvalidBatch)`，同时可判定 `ErrLegacyReservationCarrier` 与 `ErrInvalidBatch`。
- `ledger/batch_validation.go:80-155`：新增 `validateOrderCommandEventSet`（仅处理 `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL`）：先识别旧两事件载体（含 `JournalPosted` 且含任一 `Reservation*`，Place* 无 `OrderAccepted` 或 Cancel 无 `OrderCanceled`）返回 `ErrLegacyReservationCarrier`；`PLACE_MARKET` 单事件 `OrderRejected` 特例允许；其余按允许事件集与必需计数校验（与 `applyFundedOrderBatch` 原逻辑一致）返回 `ErrInvalidBatch`；在 `validateApplyEnvelope` 完成基础字段/游标/幂等字段/容量/重复 Key 检查之后、`validateResultAgainstEvents`（`:83`）之前调用（`:80-82`）。
- `ledger/order.go:224-270`：`applyFundedOrderBatch` 复用 `validateOrderCommandEventSet` 作为纵深防御，保留 OrderRejected 分支与状态相关检查。`ledger/apply.go` 未在本轮修改（旧分支已删除现状保持）。
- 测试：`ledger/apply_test.go:668-733` `legacyReservationCarrierBatch` 构造完整 `IdempotencyKey`/`IdempotencyResult`/合法游标与事件序号/`AccountVersionChanges`；`TestLegacyTwoEventReservationBatchRejected`（`:735`）覆盖 Created/Consumed/Released 三类，断言 `ErrLegacyReservationCarrier`、`ErrInvalidBatch`、**非** `ErrInvalidIdempotency`、`reflect.DeepEqual(state, base)` 状态不变；`TestLegacyReservationCarrierWithIncompleteEnvelopeStillFails`（`:763`）保留基础信封先失败回归；`TestValidFundedOrderBatchPassesEventSetValidation`（`:784`）验证合法 limit/market/cancel/rejected 事件集合通过并实际 Apply 合法 resting limit 批次成功；`ledger/reservation_test.go:11 TestLegacyReservationApplyPathRemoved` 覆盖 `PLACE_LIMIT`+Created、`PLACE_MARKET`+Consumed、`CANCEL`+Released，同样断言错误链与非 `ErrInvalidIdempotency`、状态不变。定向运行全部 PASS；断言有效触达 `validateOrderCommandEventSet` 旧载体分支。

### 3.7 MAJOR-07：`OpenStrict` 错误分类、失败清理、Snapshot 持锁校验与测试矩阵

**结论：符合。**

- 错误分类（`wal/open_strict.go:326-341` 与 `wal/wal.go:538-625`）：
  - 严格 payload 解码失败处（payload 可用），`scanStrictFile` 调用只读、确定性的 `looksLikeLegacyDomainPayload(payload)`（`open_strict.go:347-477`：严格 JSON token 解析、拒绝重复 key/尾随 token、顶层键均为旧 `payloadBatch` 键子集且无 `accountVersionChanges`、`events` 非空且含旧 domain 大写字段或 `idempotencyResult` 含大写旧字段）；命中包装 `ErrLegacyWALFormat`，否则包装 `ErrCorruptWAL`（`wal.go:581-589`）；不调用旧 `decodePayload`，不修改文件。
  - `classifyStrictScanError`：`ErrLegacyWALFormat`/`ErrCorruptWAL` 原样透传；`ErrTruncatedRecord`/`ErrCRCMismatch`/序号错误/`ErrInvalidHeader`/`ErrPayloadTooLarge` → `ErrCorruptWAL`；`ErrInvalidMagic`/`ErrUnsupportedVersion`/`ErrInvalidRecordType` → `ErrUnsupportedWALFormat`；默认 `wal: strict scan: %w`，不再默认归 Legacy。
  - 部分头规则：`remaining < HeaderSize` 时 `validatePartialHeader` 错误统一包装 `ErrTruncatedRecord`（`wal.go:549-559`），最终归 `ErrCorruptWAL`。
  - 既有 WAL 拒绝路径仅关闭 fd/释放锁，不创建 `.lock`/临时文件、不写入/截断/覆盖。
- Snapshot 持锁校验 hook（`wal/open_strict.go:20,23-44,211-222`）：新增导出 `SnapshotValidator`/`StrictOpenOption`/`WithSnapshotValidator`/`ErrSnapshotValidationRequired`；`OpenStrict(path, opts...)` 保持无参兼容；`CXS3` Snapshot 无 validator 返回 `ErrSnapshotValidationRequired`（释放/关闭）；validator 在持数据 fd 锁、严格扫描完成后、`SeekEnd` 前调用，错误以 `wal: validate snapshot: %w` 保留错误链；注释明确最小边界与完整 Recovery 属 `BLOCKER-03`（`MINOR-REM-08`）。
- 失败清理（`wal/open_strict.go:117-174,250-298`）：`createMissingDirs` 逐级创建并记录本次创建目录；`syncDir` 失败固定顺序“持锁 unlink 本次创建 WAL → releaseLock → close → 逆序删除本次创建空目录”，错误 `errors.Join` 主错误在前；`acquireLock` 非 `ErrLocked` 失败关闭 fd、删除本次创建 WAL 与目录；`ErrLocked` 显式并发例外保留本次创建 WAL（不 unlink 他人可能持有的 inode）并记录；注入变量 `strictAcquireLock`/`strictSyncDir`/`strictRemove`/`strictOpenHook` 包内可见、测试均 `defer` 恢复、未并行。
- 测试矩阵（`wal/open_strict_test.go`）：空文件合法（`:241`）；目录/旧 `CXSN`/未知 Snapshot magic/空 Snapshot/无 WAL 的 Snapshot/FIFO 非普通 WAL（`ErrUnsupportedWALFormat`）/WAL 路径为目录（`EISDIR` 包装 OS 错误，`MINOR-REM-06`）（`:74`）；旧 `Open` 生成旧 WAL → `ErrLegacyWALFormat` 且字节/目录条目不变（`:280`）；20 个表驱动矩阵用例覆盖 magic/version/recordType、flags、payloadLength 超限、截断头、部分头坏 version 仍截断、截断 payload、CRC、header/payload seq 不一致、seq gap/duplicate、无效 JSON、新 schema 缺字段/未知字段/非法 clientOrderId、旧 domain payload/完整旧 batch/合法帧后旧尾帧、合法基线；每例断言文件字节不改、目录仅 1 条目（`:321`）；Snapshot validator hook 三方场景（无 validator/错误链保留/持锁性通过回调内 `OpenStrict` 得到 `ErrLocked` 证明）（`:445`）；失败清理 4 场景（`:527`）；inode 替换（`:611`）；双向锁互斥与并发唯一胜出；`scanStrictFile` 无截断签名与文件不变（`:812`）。定向 60 RUN 全部 PASS。

### 3.8 MINOR-03：严格扫描移除截断分支；Snapshot 对象键顺序语义

**结论：符合。**

- `wal/wal.go:538 scanStrictFile(f *os.File, visit func(Record) error)` 已移除 `allowTruncate` 参数、所有截断分支与末尾 `Truncate+Sync`；不完整头/payload 一律 `ErrTruncatedRecord`；调用方 `wal/open_strict.go:205` 与 `wal/wal.go:330` 更新；旧 `scanFile`（`wal/wal.go:441-536`）旧截断行为保持不变（`allowTruncate` 仅旧路径 `:441,460,476`，`Truncate/Sync` 仅 `:526/:529` 与 `syncDir :633`）。静态 grep 与 `TestStrictScanNoTruncateSignatureAndBehavior`（直接调用两参 `scanStrictFile`，合法/截断头/截断 payload，文件字节不变）证实。
- `ledger/snapshot.go:706-713` 注释明确对象键顺序无语义、编码确定性强制（固定 DTO 字段序 + 排序集合），`parseStrictNode` 继续拒绝重复 key/未知字段/缺字段/类型/尾随 token；`TestSnapshotDecoderAcceptsPermutedObjectKeyOrder`（`ledger/snapshot_test.go:324`）通过 `json.Marshal(map)` 重排键顺序后解码成功、状态 `DeepEqual`、重新编码字节与原始规范确定性字节逐字节一致；既有 duplicate/unknown/missing/null_array/float 等拒绝用例保持 PASS。裁定按 `INFO-REM-02` 记录。

### 3.9 MINOR-REM-01～09 与 INFO-REM-01/02 落实对照

| 审查条件 | 独立核实结果 |
|---|---|
| `MINOR-REM-01` | 已落实：探测集成在 `scanStrictFile` 严格 payload 解码失败处（payload 可用），按结果包装 `ErrLegacyWALFormat`/`ErrCorruptWAL`；`classifyStrictScanError` 按 sentinel 归类；矩阵测试覆盖旧 WAL/旧 payload/新 schema 损坏/无效 JSON。 |
| `MINOR-REM-02` | 已落实：旧 helper 改名 `validateCommandMetaIdentity` 并同步 `buildBatch`；新 `validateCommandMeta(meta, expectedScope)` 无重名；`ValidateState` 失败映射为 `ErrCursorMismatch` 并保留原因文本，`place_state_cursors_inconsistent` 测试覆盖。 |
| `MINOR-REM-03` | 已落实：历史保留场景限定 `DISABLED`；删除历史引用资产断言 `validateInvariants` 返回 `ErrInvalidState`；Genesis 运行时交易测试先建合法账户并启用资金模式/交易，再断言 `ErrAssetNotFound`。 |
| `MINOR-REM-04` | 已落实：实施报告 §7.2 定向命令按真实测试名/包；本次独立执行同一组命令得到 60/97/86 RUN 全部 PASS，与报告一致；`TestStrictClientOrderIDValidation` 在 `./wal/`，order/snapshot/legacy/genesis 测试在 `./ledger/`。 |
| `MINOR-REM-05` | 已落实：`validateExpectedSnapshotConfig` 复用 `buildMarketBindings`，无重复结构校验/去重；nil 与空 slice 均返回 `ErrSnapshotInvalidConfig`（测试覆盖）。 |
| `MINOR-REM-06` | 已落实：非普通 WAL 使用 `syscall.Mkfifo` 构造可达 FIFO 并断言 `ErrUnsupportedWALFormat`；WAL 路径为目录单独测试 `syscall.EISDIR` OS 错误分类（见 `IR-MINOR-02` 可移植性观察）。 |
| `MINOR-REM-07` | 已落实：清理顺序固定并注释；`ErrLocked` 并发例外在代码、报告 §6.1 与 `TestOpenStrictFailureCleanup` 中明确；注入变量包内、测试恢复且不并行，`-race` 通过。 |
| `MINOR-REM-08` | 已记录：`SnapshotValidator` 注释（`wal/open_strict.go:23-28`）、实施报告 §3.7/§4/§6.1/§6.2 明确仅覆盖 Snapshot 自身校验 + WAL 尾序号，完整 WAL 记录 `S` 边界校验与接口扩展归 `BLOCKER-03`；未声称完成 Recovery。 |
| `MINOR-REM-09` | 基本落实：实施报告 §5 及 §4 所列行号（如 `wal/open_strict.go:73`、`wal/open_strict.go:326/347`、`wal/wal.go:538`、`ledger/snapshot.go:986`、`ledger/idempotency.go:216`、`ledger/market.go:51`、`matching/planner.go:23/60/73/140/159`、`ledger/order.go:57`）经本次源码核对准确；未修改设计文档。 |
| `INFO-REM-01` | 新增导出 API（`wal.SnapshotValidator`/`StrictOpenOption`/`WithSnapshotValidator`/`ErrSnapshotValidationRequired`/`MaxClientOrderIDLength`/`ValidClientOrderID`；`ledger.ErrSnapshotInvalidConfig`/`ErrLegacyReservationCarrier`；`matching.CommandMeta`/`ErrInvalidCommandMeta`/`ErrRequestHashMismatch`/`ErrCursorMismatch`）均存在，未删除既有导出 API，实施报告 §4 记录接受，最终用户验收保留。 |
| `INFO-REM-02` | 已按设计实现并记录：编码确定性强制、解码接受任意合法对象键顺序；`TestSnapshotDecoderAcceptsPermutedObjectKeyOrder` 验证；最终用户验收保留。 |

---

## 4. 范围合规性与越权检查

### 4.1 白名单文件核对

实施时间窗（19:38 后）内实际发生修改的 20 个代码/测试文件全部在整改设计 §3.1 白名单内：

| 类别 | 文件（全部存在且 mtime 19:41～19:48） |
|---|---|
| 生产（9） | `wal/open_strict.go`、`wal/wal.go`、`wal/codec.go`、`ledger/idempotency.go`、`ledger/market.go`、`ledger/order.go`、`ledger/snapshot.go`、`ledger/batch_validation.go`、`matching/planner.go` |
| 测试（11） | `wal/open_strict_test.go`、`wal/wal_test.go`、`wal/codec_test.go`、`ledger/apply_test.go`、`ledger/reservation_test.go`、`ledger/batch_validation_test.go`、`ledger/idempotency_test.go`、`ledger/market_test.go`、`ledger/order_test.go`、`ledger/snapshot_test.go`、`matching/planner_test.go` |
| 报告（1） | `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_REMEDIATION_V1.md`（19:51:21） |

与实施报告 §2.1 清单逐项一致；无白名单外新增代码/测试文件。

### 4.2 禁止/范围外文件与既有 WIP

- `git status --short` 中除上述白名单文件与报告外的条目均为实施前既有 WIP：`AGENTS.md`、`CHANGELOG.md`、`Makefile`、`docs/ARCHITECTURE_DECISIONS.md`、`docs/IMPLEMENTATION_STATUS.md`、`docs/STAGE3_EVENT_SCHEMA.md`、`docs/STAGE3_TEST_PLAN.md`、`ledger/apply.go`、`ledger/journal_test.go`、`ledger/state.go`、`ledger/state_test.go`、`orderbook/orderbook.go`（D）、`orderbook/orderbook_test.go`（D）、以及既有未跟踪文档/代码（`docs/STAGE3_6_IMPLEMENTATION_SPEC.md`、`docs/STAGE3_6_RETROSPECTIVE_DESIGN.md`、`docs/STAGE3_6_DESIGN_REVIEW.md`、`docs/STAGE3_6_REMEDIATION_DESIGN.md`、`docs/STAGE3_6_REMEDIATION_DESIGN_REVIEW.md`、`ledger/cursor.go` 等）。
- mtime 核实：`ledger/apply.go`/`ledger/state.go` 18:54:41、`ledger/journal_test.go` 18:56:06、`ledger/cursor.go` 18:57:13、`docs/IMPLEMENTATION_STATUS.md` 19:23:53、`CHANGELOG.md`/`AGENTS.md`/`docs/STAGE3_6_IMPLEMENTATION_SPEC.md` 18:57:54、`docs/STAGE3_6_RETROSPECTIVE_DESIGN.md` 19:24:07、`docs/STAGE3_6_REMEDIATION_DESIGN.md` 19:32:12、`docs/STAGE3_6_REMEDIATION_DESIGN_REVIEW.md` 19:37:52，均早于实施开始（19:41:54 首个生产文件），未被本轮修改；`orderbook/` 两项保持 `D` 状态未恢复/进一步修改。
- `MAJOR-08` 禁止项（`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 删除、既有 `docs/*`）保持工作区现状；未出现回退或新增修改。
- `ledger/state.go` 未在本轮修改：无 `StateStore` 新字段、无 Snapshot/WAL schema 改动；`wal/schema.go`、`wal/lock_unix.go` 未修改。
- Git 无写操作迹象：HEAD 仍为 `dde668f...`，`git log -1` 未变；未发现新 Commit/Branch/Tag/Stash 痕迹（本次仅只读命令）。
- `IR-INFO-01`：`docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md` mtime 为 19:51:41（晚于实施报告 19:51:21），内容为 Maintainer 将该 Manifest M-D3/M-D4 标为 `VERIFIED`、M-D5 标为 `IN_PROGRESS`（Manifest §6 记录职责），不属于 Implementer 代码/测试范围，也未触碰禁止列表代码/文档；不据此认定实施越权，仅记录归属观察。

---

## 5. 测试真实性与充分性评估

### 5.1 独立验证结论

- **全量基线**：`go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`git diff --check` 全部 exit 0；与实施报告 §7.1 记录一致。
- **覆盖率**：独立执行 `go test -cover -count=1 ./ledger/ ./matching/ ./wal/` 得 `ledger 65.3%`、`matching 82.4%`、`wal 76.5%`，与实施报告 §7.3 完全一致；覆盖率仅作观察，不单独作为验收门槛。
- **专项测试**：独立运行实施报告 §7.2 三组定向命令，RUN 数分别为 60/97/86（含子测试），全部 PASS，与报告记录一致；测试函数名与包位置真实存在（如 `wal/codec_test.go:1388`、`wal/open_strict_test.go:74` 起、`ledger/apply_test.go:735`、`ledger/reservation_test.go:11`、`ledger/order_test.go:525/600/622/671`、`ledger/snapshot_test.go:257/306/324/359`、`matching/planner_test.go:610/734/856/917/1035`）。
- **断言有效性抽查**：旧 Reservation 测试使用完整合法信封/游标/事件序号/AccountVersionChanges，并断言 `ErrLegacyReservationCarrier`/`ErrInvalidBatch` 且非 `ErrInvalidIdempotency` 与状态 `DeepEqual`，确实越过信封校验触达事件集合/旧载体拒绝；`ErrLocked` 持锁测试通过回调内嵌套 `OpenStrict` 得到 `ErrLocked` 证明锁持有；旧 WAL 分类用真实旧 `Open`+`Append` 生成旧格式并断言字节不变；Snapshot 键顺序测试用 `json.Marshal(map)` 真实重排并验证规范重编码；Planner 零/篡改 Hash、非法元数据、Cursors 偏移/溢出/状态不一致、状态/输入不变均有独立断言。
- **未删弱既有测试**：`wal/wal_test.go` 21 个测试函数保留且新增 1 个；`wal/open_strict_test.go` 既有 `TestOpenStrictFreshAndReopen` 与 `corrupt_tail_not_truncated` 语义保留（后者为子测试且断言字节不变），新增 10 个测试函数与大量表驱动子用例；`ledger/reservation_test.go` 保留旧预期测试名称并加强为三类载体；`ledger/snapshot_test.go` 保留 round-trip/拒绝/文件加载测试并扩展配置拒绝/键顺序/无效 clientOrderId；`ledger/order_test.go`、`matching/planner_test.go`、`ledger/apply_test.go` 现有流程测试全部保留并适配新 API，全量 PASS。

### 5.2 诚实性核对

- 实施报告 §7.1～§7.4 列举的命令/结果摘要（全量/race/vet/diff check/定向 RUN 数/覆盖率/静态 grep/gofmt）经独立执行与核对基本一致。
- 未执行项（FZ-01～FZ-11、SIGKILL、真实 OS/磁盘故障、真实断电/硬件缓存丢失、真实 Engine/HTTP/Recovery 集成、网络/共享 FS flock）在报告 §6.2/§8 均明确标 `NOT COVERED`/`UNKNOWN`，未冒充完成；`BLOCKER-01`～`BLOCKER-06`、完整 Recovery、管理 Planner 均明确声明未实现/范围外。
- 报告 §6.1 明确记录 `ErrLocked` 并发例外、Snapshot 键顺序裁定、`SnapshotValidator` 最小边界、新增导出 API 接受状态与函数级注入级别，未把函数级注入冒充真实 syscall/硬件故障。

---

## 6. 问题清单

> 严重程度：`BLOCKER` / `MAJOR` / `MINOR` / `INFO`。本次审查 **0 BLOCKER、0 MAJOR**；以下 MINOR/INFO 均为非阻塞观察/改进建议，不影响整体结论 `PASS`。

| 编号 | 严重程度 | 问题 | 证据 | 影响 | 建议 |
|---|---|---|---|---|---|
| **IR-MINOR-01** | MINOR | **`OrderFilled` 的 maker/taker 非法 `clientOrderId` 测试未独立隔离**：`TestApplyRejectsInvalidClientOrderID` 的 `order_filled_maker`/`order_filled_taker` 两个用例都调用 `setEventClientOrderID`，该 helper 对批内**所有**匹配事件类型的 payload 统一改写，导致两个用例实际都同时污染 maker 与 taker 的 `OrderFilled`，不能分别证明单侧污染被拒；另 `beforeBatch := batch; _ = beforeBatch` 为无用代码 | `ledger/order_test.go:489-523,569-578,586-588` | 生产实现 `applyOrderFill` 对每条 fill 的入参均校验 `ValidClientOrderID`（`ledger/order.go:581`），且整体 `OrderFilled` 拒绝已被覆盖，无生产正确性缺陷；仅测试隔离度/可读性不足 | 如需严格覆盖 maker-only/taker-only，按事件索引定向修改单个 `OrderFilled` payload，并删除无用变量；可并入后续小修或验收记录 |
| **IR-MINOR-02** | MINOR | **`wal/open_strict_test.go` 新增 Unix 专属 `syscall.Mkfifo`/`syscall.EISDIR` 但测试文件无平台构建约束**：仓库存在 `wal/lock_other.go` 非 Unix 回退，且既有 engine 崩溃测试使用 `_unix_test.go` 后缀/构建约束；本文件无 build tag | `wal/open_strict_test.go:11,174,202`；`wal/lock_other.go:1` | 当前 Linux 环境测试与 `-race` 全部通过；但在 Windows 等非 Unix 目标上该测试包可能无法编译（测试资产可移植性回归） | 将 FIFO/EISDIR 子用例放入带 `//go:build unix`（或按目标平台约束）的测试文件，或在非 Unix 跳过；不改变当前 Linux 验收结果 |
| **IR-INFO-01** | INFO | **Manifest 记录更新时间晚于实施报告**：实施时间窗后 `docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md` mtime 19:51:41（晚于实施报告 19:51:21），其内容为 Maintainer 更新 M-D3/M-D4 为 `VERIFIED`、M-D5 `IN_PROGRESS` | `stat` mtime；`docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md` §6 | 该文件不在实施代码白名单，但属 Manifest §6 的 Maintainer 记录职责；未触碰任何禁止代码/既有文档，不影响范围合规结论 | 由 Maintainer 在状态/Manifest 记录中保持该变更归属清晰即可 |
| **IR-INFO-02** | INFO | **`applyFundedOrderBatch` 移除了函数内两处 `working.validateInvariants()`，依赖 `finishApply` 统一校验**：当前唯一调用方 `ApplyBatch` 在 funded order 分支返回后始终调用 `finishApply`，后者在 `batch_validation.go:462` 执行 `working.validateInvariants()` | `ledger/order.go:224-270,394-397`（已无 validateInvariants 调用）；`ledger/apply.go:45-54`；`ledger/batch_validation.go:462` | 不变量强制仍保留；仅对“同时违反静态不变量又存在游标/ID 问题”的畸形批次，错误优先级可能从 `ErrInvalidState` 变为更早的 `ErrInvalidBatch`（仍拒绝且不修改 current）；现有测试与全量测试 PASS | 无需修改；建议在后续文档/注释中说明 `applyFundedOrderBatch` 不变量由 `finishApply` 统一兜底，避免未来新增直接调用方遗漏 |
| **IR-INFO-03** | INFO | **全新路径并发 `OpenStrict` 的失败错误类型边界**：`OpenStrict` 新建 WAL 使用 `O_CREATE\|O_EXCL`（`wal/open_strict.go:130`），若两个调用同时针对不存在的路径，失败方可能得到 OS `EEXIST`（包装为 create data file 错误，并在清理时尝试移除本次创建目录）而非 `ErrLocked`；设计/测试的并发唯一胜出场景针对已存在 WAL（`TestOpenStrictConcurrentSingleWinner`），未覆盖全新路径并发 | `wal/open_strict.go:117-149`；`wal/open_strict_test.go:739-810` | 单写者仍保持（仅 `O_EXCL` 创建成功者继续持锁/追加），不会破坏数据或产生双写；与设计 `ErrLocked` 并发例外文字略有差异，属未覆盖边界 | 如未来要求全新路径并发也统一返回 `ErrLocked`，可在 `O_EXCL` 返回 `EEXIST` 时重新 `stat/open` 并尝试取锁归类；本整改范围不强制 |
| **IR-INFO-04** | INFO | **`DecodeSnapshotRecord` 对 expected 配置重复校验**：入口 `validateExpectedSnapshotConfig`（`:2504`）后又调用 `DecodeSnapshotPayload`（`:2543`）内部再次校验（`:999`） | `ledger/snapshot.go:998-1002,2503-2543` | 仅轻微重复计算，无功能/安全影响；配置仍 fail-closed | 可由后续清理优化为内部已校验 helper，本整改无需改动 |

---

## 7. 测试与故障边界分类结果

| 类别 | 结果 | 说明 |
|---|---|---|
| 单元/包内集成测试（全量 `-count=1`） | `PASS` | 6 个包全部通过（root/domain/engine/ledger/matching/wal） |
| 数据竞争检测（`-race -count=1` 全量） | `PASS` | 6 个包全部通过；包级注入变量测试串行且恢复 |
| 静态检查（`go vet`、`git diff --check`、`gofmt -l`、静态 grep） | `PASS` | 无输出/exit 0；`AddMarket` 无匹配；严格路径无 `allowTruncate`/`Truncate` 调用 |
| 专项整改测试（定向 `-v`） | `PASS` | wal 60 RUN / ledger 97 RUN / matching 86 RUN 全部 PASS；断言与目标分支经独立抽查有效 |
| 函数变量级故障注入（`strictSyncDir`/`strictAcquireLock`/`strictRemove`/`strictOpenHook`） | `PASS`（仅函数级注入） | 验证代码路径清理/异常分支；**不表示**真实 syscall 或 OS/磁盘故障 |
| Snapshot 校验 hook（假 validator） | `PASS`（仅边界行为） | 验证调用时机、持锁性、错误链保留、无副作用；真实 `ledger.LoadSnapshotFile` 由 ledger 测试覆盖，端到端 Recovery 未接线 |
| 真实 OS/syscall 故障（权限/ENOSPC/EIO 等） | `UNKNOWN` / `NOT COVERED` | 仅函数级注入，未做真实故障注入 |
| SIGKILL/进程崩溃/真实断电/硬件缓存丢失 | `NOT COVERED` / `UNKNOWN` | 不在本整改范围（`BLOCKER-05` 等） |
| FZ-01～FZ-11 目标测试、固定种子随机模型 | `NOT COVERED` | 不在本整改范围，未声称完成 |
| 真实 Engine/HTTP/Server 集成、完整 Recovery（Snapshot+WAL 记录 `S` 边界/前缀缺口/增量首条 `S+1`） | `NOT COVERED` | `BLOCKER-01`/`BLOCKER-03` 范围外；`SnapshotValidator` 仅最小 fail-closed hook |
| 网络/共享文件系统 `flock` 语义与 inode 替换真实行为 | `UNKNOWN` | 测试基于本地临时目录与进程内/既有跨进程旧锁测试 |

---

## 8. 独立性、限制与最终声明

### 8.1 独立性声明

- 本报告由独立 Reviewer agent（`impl-reviewer`）编写，独立于整改设计者、实施者、Maintainer 及既有 Stage 3.6 实现/测试编写者；未参与设计、实施或既有测试编写，未接受任何被审查方结论作为替代证据。
- 本次审查仅只读访问仓库并执行只读命令（见 §2），仅创建本报告文件 `docs/STAGE3_6_REMEDIATION_IMPLEMENTATION_REVIEW.md`；未修改任何生产代码、测试代码、整改设计、实施报告或其他文档；未执行 Git Commit/Push/Reset/Checkout/Stash 等任何写操作。

### 8.2 限制与无法确认事项

1. **仓库外调用方**：`wal.Open`、`wal.OpenStrict`、`ledger.NewGenesisState`、`matching.Plan*`、`ledger.LoadSnapshotFile` 等是否存在仓库外调用方无法从仓库内容确认（`UNKNOWN`）；仓库内已 grep/编译/测试核实。
2. **工作区基线口径**：工作区包含大量实施前未提交 WIP，`git diff` 为相对 HEAD 的累计 diff；本轮范围合规结论基于实施时间窗 mtime 对比、`git status`、实施报告 §2 清单及逐文件源码核对，无法仅凭 Git 元数据独立证明每一行既有 WIP 的原始作者。
3. **Manifest 归属**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` 的更新发生在实施报告之后，内容与 Maintainer 的 M-D3/M-D4/M-D5 状态维护职责一致，但本次审查无法独立证明具体写入者（`IR-INFO-01`）。
4. **未执行的验证边界**：真实 OS/磁盘故障、SIGKILL、真实断电、硬件缓存刷新语义、FZ-01～FZ-11、真实 Engine/HTTP/Recovery 集成、网络/共享文件系统 `flock` 与 inode 行为未执行，结论保持 `UNKNOWN`/`NOT COVERED`（见 §7）。
5. **审查深度边界**：对整改相关源码、白名单测试、设计/审查/Manifest/实施报告与命令进行了独立核对；未对 Stage 3.1～3.5 全部历史代码或范围外模块做全量逐行重审。

### 8.3 最终声明

1. 本报告是 `PE-S36-REM-IR-001` Rev 1 的**独立整改实施审查报告**，结论为 **`PASS`**（附非阻塞 MINOR/INFO 观察项）；仅表示本次整改实施 Diff 与测试证据在审查范围内符合已审查整改设计，未发现 BLOCKER/MAJOR 级正确性、安全或范围越权问题。
2. 本报告**不构成**用户验收通过，**不构成** Commit、Push、合并、部署或 Stage 3.6 整体验收授权；M-D6 用户验收与基线记录需由用户/Maintainer 另行决定与记录。
3. `BLOCKER-01`、`BLOCKER-02`、`BLOCKER-03`（完整 Recovery）、`BLOCKER-04`、`BLOCKER-05`、`BLOCKER-06`、Engine/HTTP、管理/模拟入账/资金模式 Planner、FZ-01～FZ-11、`MAJOR-08` 范围外文件处理、真实断电/OS 故障等均不在本整改范围，仍为 `NOT COVERED`/`UNKNOWN`/开放状态，本报告未对其作出任何完成或验收声明。
4. 本报告未修改任何代码、测试、设计文档或其他被审查对象；仅新增本文件 `docs/STAGE3_6_REMEDIATION_IMPLEMENTATION_REVIEW.md`；未执行任何 Git 写操作。

---

## 附录：关键证据索引

- 被审查实施报告：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/implementation-reports/STAGE3-6_IMPLEMENTATION_REPORT_REMEDIATION_V1.md`（298 行，`PE-S36-REM-IMP-001` Rev 1）
- 整改设计：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md`（970 行，`PE-S36-REM-001` Rev 1）
- 整改设计独立审查：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_REMEDIATION_V1.md`（247 行，`PE-S36-REM-DR-001` Rev 1）
- 范围/授权：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §4/§5/§6
- 独立核实源码：`wal/open_strict.go`、`wal/wal.go`、`wal/codec.go`、`wal/lock_unix.go`、`ledger/market.go`、`ledger/idempotency.go`、`ledger/order.go`、`ledger/batch_validation.go`、`ledger/snapshot.go`、`ledger/apply.go`、`ledger/state.go`、`ledger/cursor.go`、`matching/planner.go`
- 独立核实测试：`wal/open_strict_test.go`、`wal/wal_test.go`、`wal/codec_test.go`、`ledger/apply_test.go`、`ledger/reservation_test.go`、`ledger/batch_validation_test.go`、`ledger/idempotency_test.go`、`ledger/market_test.go`、`ledger/order_test.go`、`ledger/snapshot_test.go`、`matching/planner_test.go`
- 本次实际命令结果见 §2.2；故障边界与未覆盖项见 §7。
