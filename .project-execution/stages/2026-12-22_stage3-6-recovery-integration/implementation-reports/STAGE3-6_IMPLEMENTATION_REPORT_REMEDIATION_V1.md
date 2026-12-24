# STAGE3-6_IMPLEMENTATION_REPORT_REMEDIATION_V1.md — Stage 3.6 流程偏离整改实施报告

> **文档性质：整改实施报告（IMPLEMENTATION REPORT / M-D4 产物）**
>
> - **Task ID / Revision**：`PE-S36-REM-IMP-001` / `Rev 1`（仅对本任务输入版本与授权范围有效）。
> - **整改设计输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_REMEDIATION_V1.md`（Task `PE-S36-REM-001` / `Rev 1`）。
> - **整改设计独立审查输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_REMEDIATION_V1.md`（Task `PE-S36-REM-DR-001` / `Rev 1`，结论 `CONDITIONAL PASS`，条件 `MINOR-REM-01`～`09`、`INFO-REM-01/02`）。
> - **上级问题来源**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md` §6 `MAJOR-01`～`MAJOR-07`、`MINOR-03`。
> - **实施日期**：2026-12-22。
> - **输入与输出 Git 版本**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556`（未提交工作区，未执行任何 Git 写操作）。
> - **授权声明**：本报告仅记录 `PE-S36-REM-IMP-001` Rev 1 授权范围内的代码/测试整改与验证证据；**未** Commit、Push、合并、部署，未修改白名单外文件，未回退既有未提交改动。
> - **诚实性声明**：以下所有测试/vet/race/覆盖率/diff 检查均为本轮实际执行结果；未执行的 FZ-01～FZ-11、SIGKILL、真实 OS/硬件故障注入、真实断电等均按 `NOT COVERED`/`UNKNOWN` 明确标注，不冒充完成或通过。

---

## 1. 交付摘要

在既有未提交脏工作区上完成 `MAJOR-01`～`MAJOR-07` 与 `MINOR-03` 的整改实施与测试，落实 `MINOR-REM-01`～`MINOR-09` 与 `INFO-REM-01/02` 记录要求：

- 生产代码修改 9 个白名单文件：`wal/open_strict.go`、`wal/wal.go`、`wal/codec.go`、`ledger/idempotency.go`、`ledger/market.go`、`ledger/order.go`、`ledger/snapshot.go`、`ledger/batch_validation.go`、`matching/planner.go`。
- 测试修改 11 个白名单文件：`wal/open_strict_test.go`、`wal/wal_test.go`、`wal/codec_test.go`、`ledger/apply_test.go`、`ledger/reservation_test.go`、`ledger/batch_validation_test.go`、`ledger/idempotency_test.go`、`ledger/market_test.go`、`ledger/order_test.go`、`ledger/snapshot_test.go`、`matching/planner_test.go`。
- 新增本报告：`docs/STAGE3_6_REMEDIATION_IMPLEMENTATION_REPORT.md`。
- 白名单外文件/既有 WIP 与 `MAJOR-08` 范围外改动保持原状；`git diff --name-only` 中除白名单外的条目均为实施前既有未提交项。
- 全量测试、全量 race、vet、覆盖率观察、`git diff --check` 与整改专项测试均实际通过，详见 §7。
- **未覆盖**：`BLOCKER-01`～`BLOCKER-06`、完整 Recovery、Engine/HTTP 迁移、管理/模拟入账/资金模式 Planner、FZ-01～FZ-11、SIGKILL、真实断电、范围外文件处理（`MAJOR-08`）。

---

## 2. 文件变更清单与白名单核对

### 2.1 白名单内实际修改文件

| 文件 | 本轮实施内容 |
|---|---|
| `wal/open_strict.go` | `MAJOR-07`：新增 `ErrSnapshotValidationRequired`、`SnapshotValidator`/`StrictOpenOption`/`WithSnapshotValidator`；`OpenStrict(path, opts...)`；`classifyStrictScanError` 完整错误矩阵；只读旧 domain payload 探测 `looksLikeLegacyDomainPayload`；新建目录逐级跟踪与失败清理（含 `ErrLocked` 显式例外）；包内注入变量 `strictAcquireLock`/`strictSyncDir`/`strictRemove`/`strictOpenHook`；`MINOR-03`：调用无截断 `scanStrictFile(file, nil)` |
| `wal/wal.go` | `MAJOR-01`：旧 `Open` 在保留 `.lock` 锁基础上对数据 fd 执行排他 `flock`，`Close` 显式覆盖数据 fd 与 `.lock` 释放顺序，旧入口注释标记为过渡性；`MINOR-03`：`scanStrictFile` 移除 `allowTruncate` 参数与 `Truncate+Sync` 分支；部分头统一包装 `ErrTruncatedRecord`；payload 解码失败处按 `looksLikeLegacyDomainPayload` 包装 `ErrLegacyWALFormat`/`ErrCorruptWAL`；`ReadAllRecords` 调用更新 |
| `wal/codec.go` | `MAJOR-02`：新增 `MaxClientOrderIDLength`、`ValidClientOrderID`、`strictClientOrderIDField`，严格编解码 7 类事件全部 `clientOrderId`/`takerClientOrderId`/`makerClientOrderId` 字段接入校验；旧 `encodePayload`/`decodePayload` 未改 |
| `ledger/idempotency.go` | `MAJOR-05`：`NewGenesisState(markets, maxIdempotencyEntries uint64)` 显式参数，拒绝空市场/零上限，复用 `buildMarketBindings`，保持 `Control.ConfigHash`/游标/不变量校验；`DefaultMaxIdempotencyEntries` 仅保留给 `NewStateStore` |
| `ledger/market.go` | `MAJOR-05`/`MAJOR-03`：移除导出 `StateStore.AddMarket` 与 `validateMarketBinding`；新增共用 `buildMarketBindings`（非空/结构/去重，不要求资产存在，静态与运行时边界注释）；`validateMarketActive` 保持不变 |
| `ledger/order.go` | `MAJOR-02`：7 个 Apply 事件函数与 `validateOrderRecord` 引入 `wal.ValidClientOrderID`；`MAJOR-06`：定义 `ErrLegacyReservationCarrier`（包装 `ErrInvalidBatch`），`applyFundedOrderBatch` 改用 `validateOrderCommandEventSet` 作为纵深防御；`MAJOR-05`：`validateTradingInvariants` 与运行时资产边界注释/测试辅助 |
| `ledger/snapshot.go` | `MAJOR-03`：新增 `ErrSnapshotInvalidConfig`、`validateExpectedSnapshotConfig`（复用 `buildMarketBindings`），`DecodeSnapshotPayload`/`DecodeSnapshotRecord`/`LoadSnapshotFile` 入口 fail-closed；删除 nil/0 跳过分支；`MINOR-03`：明确对象键顺序语义注释（编码确定性强制、解码不因键顺序拒绝） |
| `ledger/batch_validation.go` | `MAJOR-06`：新增 `validateOrderCommandEventSet`，识别旧两事件 Reservation 载体并返回 `ErrLegacyReservationCarrier`，复用命令事件白名单/必需计数；在 `validateApplyEnvelope` 中于 `validateResultAgainstEvents` 之前调用 |
| `matching/planner.go` | `MAJOR-04`：新增 `CommandMeta` 并作为 `PlaceInput`/`CancelInput` 唯一元数据来源；新增 `ErrInvalidCommandMeta`/`ErrRequestHashMismatch`/`ErrCursorMismatch`；原 `validateCommandMeta(clientID,key,requestID string)` 重命名为 `validateCommandMetaIdentity` 并同步 `buildBatch`；新 `validateCommandMeta(meta, scope)`；`verifyPlaceRequestHash`/`verifyCancelRequestHash`；`validateBaseCursorInputs`/`validatePlaceCursorInputs`/`validateCancelCursorInputs`（`ValidateState` 失败映射 `ErrCursorMismatch` 并保留原因）；移除零 Hash 回填；`OriginalResponseSummary` 继续确定性派生；`clientOrderId` 改用 `wal.ValidClientOrderID` |
| `wal/open_strict_test.go` | 扩展/新增严格打开测试矩阵、旧 WAL 分类、快照 validator hook、失败清理注入、inode 替换、双向锁互斥、并发唯一胜出、空文件、非普通 FIFO/目录场景、截断不修改、`scanStrictFile` 无截断签名行为 |
| `wal/wal_test.go` | 新增 `TestLegacyOpenLockCompatibilityWithOpenStrict`（`.lock` 存在、旧/新互斥、关闭后重开） |
| `wal/codec_test.go` | 新增 `TestStrictClientOrderIDValidation`（7 类事件/8 字段，正向 1/64 字节与 `!~`，反向空/65/空格/控制/非 ASCII，编码与解码双路径） |
| `ledger/apply_test.go` | `MAJOR-06`：新增完整信封旧载体 helper `legacyReservationCarrierBatch`；更新 `TestLegacyTwoEventReservationBatchRejected`（Created/Consumed/Released）；新增不完整信封回归与 `TestValidFundedOrderBatchPassesEventSetValidation` |
| `ledger/reservation_test.go` | `MAJOR-06`：`TestLegacyReservationApplyPathRemoved` 覆盖 PLACE_LIMIT/PLACE_MARKET/CANCEL 旧载体，断言 `ErrLegacyReservationCarrier`/`ErrInvalidBatch` 且非 `ErrInvalidIdempotency`、状态不变 |
| `ledger/batch_validation_test.go` | `MAJOR-05`：`NewGenesisState` 夹具改为显式合法市场/上限 |
| `ledger/idempotency_test.go` | `MAJOR-05`：`NewGenesisState` 调用补显式上限参数 |
| `ledger/market_test.go` | `MAJOR-05`：迁移 `AddMarket` 测试为 `ConfigHash` 确定性 + `NewGenesisState` 合法/非法配置测试（含多市场） |
| `ledger/order_test.go` | `MAJOR-02`/`MAJOR-05`/`MINOR-REM-03`：迁移市场夹具；新增完整资助订单夹具与 `TestApplyRejectsInvalidClientOrderID`（7 类事件/8 字段 × 5 类非法值）、`TestValidateOrderRecordRejectsInvalidClientOrderID`、`TestGenesisEmptyAssetsAllowedAndRuntimeRejectsTrading`、`TestMarketAssetDisabledRejectsNewTradingButKeepsHistory` |
| `ledger/snapshot_test.go` | `MAJOR-03`/`MAJOR-02`/`MINOR-03`：迁移旧格式配置夹具；新增 `TestSnapshotRejectsMissingStartupConfig`、`TestSnapshotLegacyFormatRequiresConfigStillClassified`、`TestSnapshotDecoderAcceptsPermutedObjectKeyOrder`、`TestSnapshotRejectsInvalidOrderClientOrderID` |
| `matching/planner_test.go` | `MAJOR-04`：迁移全部 `PlaceInput`/`CancelInput` 字面量到 `CommandMeta`；测试辅助改为计算真实 Hash、不再清零/回填；新增 `TestPlannerRejectsZeroAndMismatchedRequestHash`、`TestPlannerAcceptsExplicitCommandMeta`、`TestPlannerRejectsInvalidCommandMeta`、`TestPlannerValidatesCursorsReadOnly`、`TestPlannerDoesNotMutateStateOrInput` |

### 2.2 白名单外文件核对

本轮未写入白名单外文件。当前工作区中白名单外条目均为实施前既有未提交内容：

- 已跟踪变更：`AGENTS.md`、`CHANGELOG.md`、`Makefile`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`ledger/apply.go`、`ledger/journal_test.go`、`ledger/state.go`、`ledger/state_test.go`；
- 已跟踪删除：`orderbook/orderbook.go`、`orderbook/orderbook_test.go`；
- 既有未跟踪文档：`docs/STAGE3_6_DESIGN_REVIEW.md`、`docs/STAGE3_6_IMPLEMENTATION_SPEC.md`、`docs/STAGE3_6_REMEDIATION_DESIGN.md`、`docs/STAGE3_6_REMEDIATION_DESIGN_REVIEW.md`、`docs/STAGE3_6_RETROSPECTIVE_DESIGN.md`、`docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md`；
- 既有未跟踪且本轮在授权内修改的代码：`ledger/batch_validation.go`、`ledger/batch_validation_test.go`、`ledger/cursor.go`、`ledger/idempotency.go`、`ledger/idempotency_test.go`、`ledger/snapshot.go`、`ledger/snapshot_test.go`、`wal/open_strict.go`、`wal/open_strict_test.go`（`ledger/cursor.go` 未修改）。

`git status --short` 实施前为 35 项（含设计审查报告）；本轮将 5 个原干净白名单已跟踪文件变为修改（`ledger/market.go`、`ledger/market_test.go`、`ledger/order_test.go`、`wal/codec_test.go`、`wal/wal_test.go`），创建本报告前为 40 项；本报告创建后为 41 项（23 `M` + 2 `D` + 16 未跟踪）。未执行 Commit/Push/Reset/Checkout/Stash/Clean。

---

## 3. 逐项整改实施说明（对照整改设计 §4）

### 3.1 MAJOR-01：新旧 WAL 排他锁目标统一

- `wal/wal.go` `Open(path)`：保留 `<path>.lock` 的创建与排他锁；打开数据文件（`O_CREATE|O_RDWR|O_APPEND`）后调用 `acquireLock(file)` 获取数据 fd 排他锁。失败时关闭数据 fd 并 `cleanupLock()` 释放 `.lock`，`ErrLocked` 返回 `fmt.Errorf("%w: %s", ErrLocked, absPath)`，其他错误返回 `wal: lock data file: %w`。成功后才执行新建目录同步与旧 `scanFile`。入口注释明确为过渡性旧路径、Stage 3.6 在线必须使用 `OpenStrict`、未新增调用方。
- `Close()`：显式先对 `w.file` 执行 `releaseLock` 再 `Close`，随后若 `w.lockFile != nil && w.lockFile != w.file` 释放/关闭 `.lock`；保持 `w.closed` 幂等与 `errors.Join` 聚合，不重复释放同一 fd。
- `wal/open_strict.go`：保持同数据 fd 锁/同 fd 扫描/同 fd 追加，不创建或锁定 `.lock`；目录预检继续允许已存在 `.lock` 条目。注释明确与旧 `Open` 的数据 fd 锁互斥、严格路径不写 `.lock`。
- 测试：`TestOpenStrictRejectsLegacyOpenLock`、`TestLegacyOpenRejectsOpenStrictLock`、`TestOpenStrictConcurrentSingleWinner`、`TestLegacyOpenLockCompatibilityWithOpenStrict`；既有 `.lock` 存在/双开/跨进程旧测试保持通过。

### 3.2 MAJOR-02：`clientOrderId` 统一约束

- `wal/codec.go`：按设计新增 `MaxClientOrderIDLength = 64`、`ValidClientOrderID(value)`（等价 `validVisibleASCII(value,64)`）、`strictClientOrderIDField`。严格校验点全部替换：
  - `validateStrictFillPayload`（`OrderPartiallyFilled`/`OrderFilled` 共用）；
  - `EventOrderAccepted`/`EventOrderRejected` 分支；
  - `EventOrderOpened`；
  - `EventTradeExecuted` 的 `takerClientOrderId` 与 `makerClientOrderId`（分别校验）；
  - `EventOrderCanceled`。
  `encodeStrictPayload` 通过 marshal 后调用 `decodeStrictPayload`，编码路径自动覆盖。错误统一包装 `ErrInvalidPayload`。
- `ledger/order.go`：`validateOrderRecord` 校验 `Order.ClientOrderID`（静态/Snapshot/Replay 统一覆盖）；`applyOrderAccepted`、`applyOrderRejected`、`applyOrderOpened`、`applyTradeExecuted`（双字段）、`applyOrderFill`（入口即校验传入 `clientOrderID`）、`applyOrderCanceled` 均追加 `wal.ValidClientOrderID`，非法返回 `ErrInvalidOrder`（静态不变量包装 `ErrInvalidState`）。
- `matching/planner.go`：`clientOrderId` 校验改用 `wal.ValidClientOrderID`，保持明确错误语义。
- 未修改旧 `encodePayload`/`decodePayload` 与 `wal/schema.go`。
- 测试：`wal/codec_test.go` `TestStrictClientOrderIDValidation`（7 类事件、TradeExecuted 双字段分别污染、正向 1/64/`!~`、非法空/65/空格/`\x00`/`\n`/`\x7f`/中文，编码与解码双路径）；`ledger/order_test.go` `TestApplyRejectsInvalidClientOrderID`（OrderAccepted/OrderOpened/Rejected/Canceled/TradeExecuted taker/maker/OrderPartiallyFilled/OrderFilled，5 类非法值，断言 `ErrInvalidOrder` 且 `reflect.DeepEqual` 状态不变）、`TestValidateOrderRecordRejectsInvalidClientOrderID`（`validateOrderRecord` 与 `validateInvariants`）；`ledger/snapshot_test.go` `TestSnapshotRejectsInvalidOrderClientOrderID`（替换订单 `clientOrderId` 后重算记录，`ErrSnapshotInvalidState`）。

### 3.3 MAJOR-03：Snapshot 启动配置 fail-closed

- `ledger/snapshot.go`：
  - 新增 `ErrSnapshotInvalidConfig`；
  - 新增 `validateExpectedSnapshotConfig(expectedMarkets, expectedMax)`：`expectedMax == 0` → `ErrSnapshotInvalidConfig`；市场校验复用 `ledger/market.go` 的 `buildMarketBindings`（非空、结构合法、唯一，含 nil 与空 slice 都拒绝），错误包装为 `ErrSnapshotInvalidConfig`；
  - `DecodeSnapshotPayload` 入口先校验配置并持有 `expectedMap`；删除 `expectedMarkets != nil` 与 `expectedMaxIdempotencyEntries != 0` 跳过分支，无条件执行 `ValidateMarketsConfig`（不匹配保留 `ErrSnapshotInvalidState`）与上限比较（不匹配保留 `ErrSnapshotInvalidPayload`）；
  - `DecodeSnapshotRecord` 入口先校验配置（配置错误优先于 `CXSN`/magic/长度/CRC 检查），其余顺序保持；
  - `LoadSnapshotFile` 入口先校验配置再 `os.ReadFile`，无效配置不读文件；
  - 未改变 Snapshot 文件格式/DTO/schema 与 `EncodeSnapshotPayload` 校验。
- `MINOR-REM-05`：统一复用 `buildMarketBindings`，无重复结构校验/去重实现；明确 nil 与空 slice 均返回 `ErrSnapshotInvalidConfig`。
- 测试：`TestSnapshotRejectsMissingStartupConfig`（payload/record/file × nil/empty/zero/duplicate/invalid binding，均 `ErrSnapshotInvalidConfig`；缺失文件无效配置也先返回配置错误）；`TestSnapshotLegacyFormatRequiresConfigStillClassified`（合法配置 `ErrSnapshotLegacyFormat`、无配置 `ErrSnapshotInvalidConfig`）；既有 `TestSnapshotCXS3Rejections` 中市场不一致/上限不一致断言保持 PASS；既有 `TestSaveAndLoadSnapshotFile` 保持 PASS。

### 3.4 MAJOR-04：Planner 幂等元数据与 Cursors 契约

- `matching/planner.go`：
  - 新增 `CommandMeta{ClientID, IdempotencyKey, Scope, RequestID, RequestHash, AccountID}`；`PlaceInput`/`CancelInput` 以 `Meta CommandMeta` 为唯一元数据来源，删除分散的 `AccountID`/`ClientID`/`IdempotencyKey`/`RequestID`/`RequestHash` 字段；
  - `MINOR-REM-02`：既有 `validateCommandMeta(clientID,key,requestID string)` 重命名为 `validateCommandMetaIdentity` 并同步 `buildBatch` 调用；新 `validateCommandMeta(meta CommandMeta, expectedScope wal.CommandType)` 校验 Scope、AccountID>=1、ClientID/Key/RequestID 可见 ASCII 长度、非零 RequestHash（零 Hash 返回 `ErrInvalidCommandMeta`，不再回填）；
  - `verifyPlaceRequestHash`/`verifyCancelRequestHash` 按规格 §4.2 复算并拒绝不一致（`ErrRequestHashMismatch`）；
  - `validateBaseCursorInputs`/`validatePlaceCursorInputs`/`validateCancelCursorInputs`：先调用导出的 `state.Cursors.ValidateState(state)`，失败映射 `fmt.Errorf("%w: %v", ErrCursorMismatch, err)` 保留原因（`MINOR-REM-02`）；校验 WAL/Command/Event 序列（含 `math.MaxUint64` 溢出防护）、Place 的 OrderID/ReservationID/FirstTradeID/FirstJournalID 等于 `Next*`、Cancel 的 FirstJournalID 等于 NextJournalID，Cancel 订单存在与 AccountID 匹配继续在 PlanCancel 业务检查中拒绝；Planner 不修改任何状态字段；
  - `planOrder`/`planRejectedMarket`/`PlanCancel` 删除零 Hash 回填；`buildBatch` 继续只读校验元数据与非零 Hash，`OriginalResponseSummary` 继续由执行状态确定性派生（成功 `{200,"OK",""}`；拒绝 `{400,"REJECTED",Reason}`），`CreatedAt` 透传。
- 测试：`matching/planner_test.go` 迁移全部现有测试夹具到 `CommandMeta` 与真实 Hash（`normalizePlaceInput`/`normalizeCancelInput` 不再清零 Hash，`planLimitForTest`/`planMarketForTest` 传入 Scope）；新增 `TestPlannerRejectsZeroAndMismatchedRequestHash`、`TestPlannerAcceptsExplicitCommandMeta`（limit 挂单、market 成交、market 拒绝、cancel 透传与拒绝摘要）、`TestPlannerRejectsInvalidCommandMeta`、`TestPlannerValidatesCursorsReadOnly`、`TestPlannerDoesNotMutateStateOrInput`。既有 limit/cancel/crossing/market 流程测试全部通过。
- 未实现 Engine Lookup/Replay/并发屏障（`BLOCKER-02/06`，范围外）。

### 3.5 MAJOR-05：`AddMarket` 生命周期与 Genesis/市场不变量

- `ledger/market.go`：删除导出 `(*StateStore).AddMarket` 与仅为其服务的 `validateMarketBinding`；新增 `buildMarketBindings`（要求至少一个市场、结构合法、市场名唯一，返回副本 map，不要求资产存在，供 Genesis 与 Snapshot 启动配置共用）；`validateMarketActive` 保持不变。
- `ledger/idempotency.go`：`NewGenesisState(markets []MarketBinding, maxIdempotencyEntries uint64)` 显式参数；零上限返回 `ErrInvalidIdempotency`；市场经 `buildMarketBindings` 校验；构造 Markets/Orderbooks、`Control.ConfigHash = MarketsConfigHash(state.Markets)`、`Cursors.ValidateState` 与 `validateInvariants`；删除可变参数与 `DefaultMaxIdempotencyEntries` 回退；注释声明 Genesis 配置不可变且为唯一公开构造入口。
- 静态/运行时边界：`validateTradingInvariants` 保持结构 + orderbook 对应，不要求 Assets 存在；订单/Reservation/模拟入账运行时继续使用 `validateMarketActive` 与资产 ACTIVE 校验；未修改 `StateStore` 结构/未新增字段。
- `MINOR-REM-03` 测试修正：
  - `TestGenesisEmptyAssetsAllowedAndRuntimeRejectsTrading`：Genesis 无资产静态不变量通过；先创建合法账户并启用资金模式/交易，再构造订单与模拟入账批次，断言运行时返回 `ErrAssetNotFound` 且状态不变（不期望 `ErrAccountNotFound`）。
  - `TestMarketAssetDisabledRejectsNewTradingButKeepsHistory`：历史订单状态存在时仅将资产置 `DISABLED`，断言静态不变量与 Snapshot 编解码通过；新订单/模拟入账返回 `ErrInvalidTransition` 且状态不变；另验证删除历史引用资产（系统无删除事件）会使静态不变量返回 `ErrInvalidState`。
  - `TestNewGenesisStateRequiresExplicitNonEmptyConfig`：nil/空 slice、空市场、重复市场、Base==Quote、非法资产 ID、非正精度/最小单位 → `ErrMarket`；零上限 → `ErrInvalidIdempotency`；合法单/多市场成功且 ConfigHash/游标正确。
  - `TestNoExportedAddMarket` 按 `INFO-REM-05` 作为静态检查项处理（见 §7 的 `grep` 结果 `NO_MATCH`），不伪造成自动化测试。
- 测试迁移：`market_test.go`、`order_test.go`、`batch_validation_test.go`、`idempotency_test.go`、`planner_test.go` 全部适配显式 Genesis；未删除既有有效断言。

### 3.6 MAJOR-06：旧 Reservation 拒绝测试补正

- `ledger/order.go`：定义 `ErrLegacyReservationCarrier = fmt.Errorf("%w: legacy two-event reservation carrier is not supported", ErrInvalidBatch)`（同时满足 `errors.Is(..., ErrLegacyReservationCarrier)` 与 `errors.Is(..., ErrInvalidBatch)`）。
- `ledger/batch_validation.go`：新增 `validateOrderCommandEventSet(batch)`：
  - 仅处理 `PLACE_LIMIT`/`PLACE_MARKET`/`CANCEL`；
  - 先识别旧两事件载体：含 `EventJournalPosted` 且含任一 `Reservation*`，且 Place* 无 `OrderAccepted` / Cancel 无 `OrderCanceled` → 返回 `ErrLegacyReservationCarrier`；
  - `PLACE_MARKET` 单事件 `OrderRejected` 特例允许；
  - 其余按允许事件集与必需计数校验（与 `applyFundedOrderBatch` 原逻辑一致），不通过返回 `ErrInvalidBatch`；
  - 在 `validateApplyEnvelope` 完成基础字段/游标/幂等字段/容量/重复 Key 检查后、调用 `validateResultAgainstEvents` **之前**调用。
- `ledger/order.go` `applyFundedOrderBatch`：复用 `validateOrderCommandEventSet` 替换重复白名单/计数逻辑，保留状态相关/OrderRejected 处理作为纵深防御。
- 测试：
  - `ledger/apply_test.go` 新增 `legacyReservationCarrierBatch`（完整 `IdempotencyKey`/`IdempotencyResult`/合法事件序号/游标匹配/`AccountVersionChanges`），`TestLegacyTwoEventReservationBatchRejected` 表驱动覆盖 Created/Consumed/Released（`PLACE_LIMIT`），断言 `ErrLegacyReservationCarrier`、`ErrInvalidBatch`、非 `ErrInvalidIdempotency`、`reflect.DeepEqual(state, base)`；
  - `ledger/reservation_test.go` `TestLegacyReservationApplyPathRemoved` 覆盖 `PLACE_LIMIT`+Created、`PLACE_MARKET`+Consumed、`CANCEL`+Released，同样断言；
  - `TestLegacyReservationCarrierWithIncompleteEnvelopeStillFails` 保留基础信封校验回归；
  - `TestValidFundedOrderBatchPassesEventSetValidation` 验证合法 limit/market/cancel/被拒 market 事件集合通过 helper，并实际 Apply 合法 funded limit 批次成功（既有 planner 测试继续覆盖 market/fill/cancel Apply）。
- 未修改 `ledger/apply.go`（旧分支已删除现状保持不变）。

### 3.7 MAJOR-07：`OpenStrict` 错误分类、失败清理、Snapshot 持锁校验与测试矩阵

- 错误分类矩阵（`wal/open_strict.go` `classifyStrictScanError` + `wal/wal.go` `scanStrictFile`）：
  - 严格 payload 解码失败时，`scanStrictFile` 在 payload 仍可用处调用只读 `looksLikeLegacyDomainPayload(payload)`：满足旧 `payloadBatch` 形状子集且无 `accountVersionChanges`、`events` 非空数组、事件 `data` 含旧 domain 大写字段或 `idempotencyResult` 含大写旧字段 → 包装 `ErrLegacyWALFormat`；否则包装 `ErrCorruptWAL`；不调用旧 `decodePayload`，不修改文件；
  - `classifyStrictScanError`：已含 `ErrLegacyWALFormat`/`ErrCorruptWAL` 直接透传；`ErrTruncatedRecord`/`ErrCRCMismatch`/序号错误/`ErrInvalidHeader`/`ErrPayloadTooLarge` → `ErrCorruptWAL`；`ErrInvalidMagic`/`ErrUnsupportedVersion`/`ErrInvalidRecordType` → `ErrUnsupportedWALFormat`；未知错误 → `wal: strict scan: %w`，不再默认归 Legacy；
  - 不完整头规则：`remaining < HeaderSize` 时即使 `validatePartialHeader` 返回 magic/version/recordType 错误也统一包装 `ErrTruncatedRecord`，归类 `ErrCorruptWAL`（不误归 `ErrUnsupportedWALFormat`）；
  - 既有 WAL 拒绝路径只关闭 fd/释放锁，不创建文件、不写入/截断/覆盖。
- Snapshot 持锁校验 hook（`MINOR-REM-08` 边界）：
  - 新增导出 `SnapshotValidator func(snapshotPath string, walLastSequence uint64) error`、`StrictOpenOption`、`WithSnapshotValidator`、`ErrSnapshotValidationRequired`；
  - `OpenStrict(path, opts...)` 保持无参调用兼容；目录预检识别 `CXS3` 快照存在；在取得数据 fd 锁、严格扫描完成后、`Seek(0, End)` 前：`CXS3` 快照无 validator → 释放/关闭并返回 `ErrSnapshotValidationRequired`；validator 返回错误 → 释放/关闭并返回 `wal: validate snapshot: %w` 保留错误链；validator 成功后才继续；回调期间锁保持持有（测试通过回调内再次 `OpenStrict` 得到 `ErrLocked` 证明）。
  - **明确边界（`MINOR-REM-08`）**：该 hook 只覆盖 Snapshot 自身严格校验 + WAL 尾序号，无法检查 WAL 记录 `S` 的 `CommandSequence`/末尾 `EventSequence` 边界、前缀缺口或增量首条 `S+1`；完整 WAL/Snapshot 边界校验与接口扩展属于 `BLOCKER-03` Recovery 范围外/未来任务，本整改不声称完成 Recovery。
- 失败副作用清理（`MINOR-REM-07`）：
  - 新建目录改为逐级 `createMissingDirs` 并记录本次实际创建的目录链（创建顺序），清理按逆序删除；
  - `syncDir` 失败固定清理顺序（仍持数据 fd 锁）：`unlink 本次创建的 WAL` → `releaseLock(file)` → `file.Close()` → 逆序删除本次创建的空目录；主错误置于 `errors.Join` 首位，不掩盖 `errors.Is`；
  - `acquireLock` 非 `ErrLocked` 错误：关闭 fd → 删除本次创建 WAL → 逆序删除本次创建空目录，错误 `errors.Join` 保留原错误；
  - `ErrLocked` 显式并发例外：本次创建的文件可能已由并发胜出者持有，不 `unlink` 正在使用的 inode，关闭 fd 后返回 `ErrLocked`；不保证目录/条目清理（已记录为接受的例外）；
  - 包内注入变量 `strictAcquireLock`/`strictSyncDir`/`strictRemove`/`strictOpenHook` 默认真实实现、非导出 API；测试均 `defer` 或显式恢复，不使用 `t.Parallel`，`go test -race` 通过。
- 测试（`wal/open_strict_test.go`、`wal/wal_test.go`）：
  - `TestOpenStrictFreshAndReopen`（保持）、`TestOpenStrictEmptyFileValid`；
  - 扩展 `TestOpenStrictRejectsWithoutModifyingDirectory`：未知 Snapshot magic、空 Snapshot、无 WAL 的 Snapshot、FIFO 非普通 WAL（`ErrUnsupportedWALFormat`）、WAL 路径为目录（OS `EISDIR` 包装，非格式 sentinel，`MINOR-REM-06`）；
  - `TestOpenStrictLegacyWALClassification`（旧 `Open` 生成旧 WAL → `ErrLegacyWALFormat`，字节与目录条目不变）；
  - `TestOpenStrictHeaderAndCorruptionMatrix`：magic/version/recordType 错（`ErrUnsupportedWALFormat`）；flags、payloadLength 超限、截断头、部分头坏 version 仍截断、截断 payload、CRC 错、header/payload seq 不一致、seq gap、duplicate、无效 JSON、新 schema 缺字段/未知字段/非法 clientOrderId（`ErrCorruptWAL`）；旧 domain payload/完整旧 batch/合法帧后旧尾帧（`ErrLegacyWALFormat`）；合法基线成功；所有非基线用例文件字节与目录条目不变且不产生 `.lock`/临时文件；
  - `TestOpenStrictSnapshotValidatorHook`：无 validator fail-closed、validator 错误链保留且无副作用、validator 参数/持锁（回调内 `OpenStrict` 得到 `ErrLocked`）；
  - `TestOpenStrictFailureCleanup`：`syncDir` 失败（新建嵌套目录/既有空目录）、非锁 `acquireLock` 失败、`ErrLocked` 并发例外保留文件，均为函数变量级确定性注入；
  - `TestOpenStrictInodeReplacement`：`strictOpenHook` 在加锁后、inode 检查前替换路径文件，返回 `ErrCorruptWAL`，替换文件未被修改，锁释放后可重开；
  - `TestOpenStrictRejectsLegacyOpenLock`、`TestLegacyOpenRejectsOpenStrictLock`、`TestOpenStrictConcurrentSingleWinner`、`TestLegacyOpenLockCompatibilityWithOpenStrict`；
  - `TestStrictScanNoTruncateSignatureAndBehavior`：直接调用无 `allowTruncate` 参数的 `scanStrictFile`，合法/截断头/截断 payload，断言 `ErrTruncatedRecord` 或成功且文件字节不变。
- 说明：`ErrLocked` 并发例外与规格 §6.3“失败路径目录条目不变”的字面差异按设计审查 `MINOR-REM-07` 作为显式接受的例外记录；测试注入为函数级注入，不表示真实 syscall/磁盘/OS 故障。

### 3.8 MINOR-03：严格扫描移除截断分支；Snapshot 键顺序语义

- `wal/wal.go` `scanStrictFile(f *os.File, visit func(Record) error)`：删除 `allowTruncate` 参数、所有截断分支以及末尾 `Truncate+Sync` 逻辑；不完整头/payload 统一返回 `ErrTruncatedRecord`；`open_strict.go` 与 `ReadAllRecords` 调用更新。旧 `scanFile` 旧路径的截断行为保持不变（`BLOCKER-03` 旧路径退场范围外）。
- `ledger/snapshot.go`：注释明确解码对象键顺序不承载语义：重复 key/未知/缺字段/类型/非整数/未排序数组/尾随 token 仍拒绝；接受任意合法对象键顺序；编码保持固定字段顺序与排序集合的确定性字节（`INFO-REM-02` 裁定已记录）。
- 测试：`TestStrictScanNoTruncateSignatureAndBehavior`、矩阵内截断用例与 `TestStrictScanNoTruncateSignatureAndBehavior` 文件字节不变断言；`TestSnapshotDecoderAcceptsPermutedObjectKeyOrder`（重排对象键解码成功、状态 DeepEqual、重新编码字节与原始规范确定性字节逐字节一致）；既有确定性/拒绝用例保持 PASS。

---

## 4. 审查条件（MINOR-REM / INFO-REM）落实对照

| 审查项 | 落实说明 |
|---|---|
| `MINOR-REM-01` | 旧 domain 探测集成在 `scanStrictFile` 严格 payload 解码失败处（payload 可用），按结果包装 `ErrLegacyWALFormat`/`ErrCorruptWAL`；`classifyStrictScanError` 按 sentinel 归类；表驱动错误分类测试覆盖旧 WAL 完整/尾帧、不支持格式、严格 schema 损坏、CRC、截断、序号（`TestOpenStrictHeaderAndCorruptionMatrix`、`TestOpenStrictLegacyWALClassification`） |
| `MINOR-REM-02` | 旧 `validateCommandMeta(clientID,key,requestID string)` 已重命名 `validateCommandMetaIdentity` 并同步 `buildBatch`；新 `validateCommandMeta(meta, expectedScope)` 不重名；`state.Cursors.ValidateState` 失败映射 `ErrCursorMismatch` 并保留原因，`TestPlannerValidatesCursorsReadOnly/place_state_cursors_inconsistent` 覆盖 |
| `MINOR-REM-03` | 历史保留场景限定资产 `DISABLED`；删除资产断言静态不变量拒绝（`ErrInvalidState`）；Genesis 运行时测试先创建合法账户/启用资金模式再断言 `ErrAssetNotFound`；未构造不存在的删除资产事件 |
| `MINOR-REM-04` | 实际执行的定向测试命令按真实测试名与包逐一核对（见 §7.2，wal 的 codec/scan 测试在 `./wal/`，ledger 的 order/snapshot/legacy/genesis 测试在 `./ledger/`，不存在的名称已移除） |
| `MINOR-REM-05` | 单一 `buildMarketBindings` 被 `NewGenesisState` 与 `validateExpectedSnapshotConfig` 复用，无重复结构校验/去重逻辑；明确 `nil` 与空 slice 均返回 `ErrSnapshotInvalidConfig` |
| `MINOR-REM-06` | 非普通 WAL 测试使用可达 FIFO（`syscall.Mkfifo`）断言 `ErrUnsupportedWALFormat`；另将 WAL 路径为目录的 OS `EISDIR` 分类单独测试，未写不可达断言 |
| `MINOR-REM-07` | 新目录初始化失败清理策略、固定清理顺序、`ErrLocked` 并发例外均已在代码注释与本报告记录并有测试；注入变量包内可见、测试后恢复、未并行 |
| `MINOR-REM-08` | `SnapshotValidator(snapshotPath, walLastSequence)` 明确为最小 fail-closed 边界；WAL 记录 `S` 的 `CommandSequence`/末尾 `EventSequence`/前缀缺口/增量首条 `S+1` 校验属 `BLOCKER-03` 范围外/未来接口扩展，未声称完成 |
| `MINOR-REM-09` | 报告以当前实际源码行号/现状描述为准（如 `scanStrictFile` 在 `wal/wal.go:538`，`OpenStrict` 入口在 `wal/open_strict.go:73`，`validateOrderRecord` 在 `ledger/order.go:57`，`NewGenesisState` 在 `ledger/idempotency.go:216`，`validateExpectedSnapshotConfig` 在 `ledger/snapshot.go:986`，`CommandMeta` 在 `matching/planner.go:23`）；未修改设计文档 |
| `INFO-REM-01` | 新增导出 API 已按设计与任务输入记录接受：`wal.SnapshotValidator`、`wal.StrictOpenOption`、`wal.WithSnapshotValidator`、`wal.ErrSnapshotValidationRequired`、`wal.MaxClientOrderIDLength`、`wal.ValidClientOrderID`、`ledger.ErrSnapshotInvalidConfig`、`ledger.ErrLegacyReservationCarrier`、`matching.CommandMeta`、`matching.ErrInvalidCommandMeta`、`matching.ErrRequestHashMismatch`、`matching.ErrCursorMismatch`；未删除既有导出 API，最终用户验收保留 |
| `INFO-REM-02` | `MINOR-03` Snapshot 键顺序裁定按设计执行：编码确定性强制、解码不因键顺序拒绝；已由 Maintainer/任务输入记录接受，最终用户验收保留；测试 `TestSnapshotDecoderAcceptsPermutedObjectKeyOrder` 验证 |

---

## 5. 关键实现证据索引（实际源码）

- WAL 严格入口/校验/探测/清理：`wal/open_strict.go:20`（`ErrSnapshotValidationRequired`）、`:40`（`WithSnapshotValidator`）、`:50`（注入变量）、`:73`（`OpenStrict(path, opts...)`）、`:135/:189`（锁注入点）、`:215`（`ErrSnapshotValidationRequired` 拒绝）、`:326`（`classifyStrictScanError`）、`:347`（`looksLikeLegacyDomainPayload`）。
- WAL 旧入口锁与严格扫描：`wal/wal.go:67-`（旧 `Open` 注释/数据 fd 锁/清理）、`Close` 释放顺序、`wal/wal.go:538`（`scanStrictFile` 无 `allowTruncate`、payload 解码分类、无截断）。
- `clientOrderId`：`wal/codec.go:46`（`ValidClientOrderID`）、`:803`（`strictClientOrderIDField`）及 6 处校验点；`ledger/order.go` 各 apply 与 `validateOrderRecord`。
- Snapshot 配置：`ledger/snapshot.go:40`（`ErrSnapshotInvalidConfig`）、`:986`（`validateExpectedSnapshotConfig`）、`DecodeSnapshotPayload`/`DecodeSnapshotRecord`/`LoadSnapshotFile` 入口调用。
- Genesis/Market：`ledger/market.go:51`（`buildMarketBindings`）、`ledger/idempotency.go:216`（`NewGenesisState`）；`AddMarket` 已移除。
- 旧 Reservation 载体：`ledger/order.go:15`（`ErrLegacyReservationCarrier`）、`ledger/batch_validation.go:92`（`validateOrderCommandEventSet`）、`validateApplyEnvelope` 调用位置。
- Planner 元数据/游标：`matching/planner.go:23`（`CommandMeta`）、`:60`（`validateCommandMetaIdentity`）、`:73`（`validateCommandMeta`）、`:140`（`validatePlaceCursorInputs`）、`:159`（`validateCancelCursorInputs`）。

---

## 6. 兼容性、例外、裁定与残余风险

### 6.1 接受的例外与裁定

1. **`ErrLocked` 并发例外（`MINOR-REM-07`）**：新建 WAL 后若 `acquireLock` 返回 `ErrLocked`，不删除本次创建的 WAL/目录，避免 `unlink` 并发胜出者持有的 inode；与规格 §6.3“失败路径目录条目不变”字面不同，按设计审查接受并测试。
2. **Snapshot 解码键顺序（`INFO-REM-02`）**：编码确定性强制；解码接受任意合法对象键顺序；若未来要求解码拒绝键顺序，须另行规格澄清/任务。
3. **`SnapshotValidator` 边界（`MINOR-REM-08`）**：仅传递 `snapshotPath` 与 `walLastSequence`；完整 WAL/Snapshot 边界校验与接口扩展归 `BLOCKER-03`。
4. **新增导出 API（`INFO-REM-01`）**：见 §4 清单；最终用户验收保留。
5. **旧 `wal.Open` 过渡性**：仅增加数据 fd 锁关闭跨入口绕过，未合法化为 Stage 3.6 在线入口；Engine 仍调用旧 `Open`，旧路径退场/迁移属 `BLOCKER-01`/`BLOCKER-03`。
6. **故障注入级别**：`strictAcquireLock`/`strictSyncDir`/`strictOpenHook` 为函数变量级确定性注入，不表示真实 syscall/OS/磁盘故障。

### 6.2 残余风险与 UNKNOWN

- 仓库外调用方（`wal.Open`、`wal.OpenStrict`、`ledger.NewGenesisState`、`matching.Plan*`、`ledger.LoadSnapshotFile`）无法从仓库内容确认：`UNKNOWN`。
- `StateStore.Markets` 仍为导出 map；移除 `AddMarket` 无法阻止包外直接 map 修改；完全封装属架构/schema 变更，本整改未扩大范围。
- Engine/HTTP/Recovery 未迁移，`BLOCKER-01`～`BLOCKER-06` 仍开放；`wal.Open`/`scanFile` 旧截断路径仍存在并被旧 Engine 使用；完整 Snapshot+WAL 记录边界校验与恢复编排未实现。
- 网络/共享文件系统上 `flock` 语义、inode 替换行为及真实断电/硬件缓存丢失语义：`UNKNOWN`；测试基于本地临时目录与进程内/既有跨进程旧锁测试。
- 旧 `wal.Open` 仍可能留下 `.lock` 文件（既有行为与 `ErrLocked` 失败路径接受）；严格路径不创建 `.lock`。

---

## 7. 实际验证命令与结果

> 以下命令均由本轮在 `/data/workspace/crypt-exchange` 实际执行（执行时间 2026-12-22 19:4x CST；分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556`）。覆盖率仅作观察记录，不是唯一验收门槛。

### 7.1 基线命令

| 命令 | 实际结果 |
|---|---|
| `go test ./...` | exit 0；`root 0.423s`、`domain (cached)`、`engine 2.110s`、`ledger 0.059s`、`matching 0.013s`、`wal 0.437s` 全部 `ok` |
| `go test -count=1 ./...` | exit 0；`root 0.414s`、`domain 0.006s`、`engine 2.055s`、`ledger 0.061s`、`matching 0.013s`、`wal 0.434s` 全部 `ok` |
| `go test -race ./...` | exit 0；全部包 `ok`（`root 1.446s`、`domain 1.031s`、`engine 4.232s`、`ledger 1.296s`、`matching 1.072s`、`wal 2.904s`） |
| `go test -race -count=1 ./...` | exit 0；全部包 `ok`（`root 1.460s`、`domain 1.032s`、`engine 4.287s`、`ledger 1.283s`、`matching 1.064s`、`wal 2.899s`） |
| `go vet ./...` | exit 0，无输出 |
| `git diff --check` | exit 0，无输出 |

### 7.2 针对性验证（按实际测试名与包）

```bash
go test -count=1 -v ./wal/ -run 'TestOpenStrict|TestLegacyOpenRejectsOpenStrictLock|TestLegacyOpenLockCompatibilityWithOpenStrict|TestStrictScanNoTruncateSignatureAndBehavior|TestStrictClientOrderIDValidation'
# exit 0；60 个 RUN（含子测试）；PASS

go test -count=1 -v ./ledger/ -run 'TestApplyRejectsInvalidClientOrderID|TestValidateOrderRecordRejectsInvalidClientOrderID|TestGenesisEmptyAssetsAllowedAndRuntimeRejectsTrading|TestMarketAssetDisabledRejectsNewTradingButKeepsHistory|TestMarket|TestNewGenesisState|TestSnapshot|TestLegacy|TestValidFunded|TestSaveAndLoadSnapshotFile'
# exit 0；97 个 RUN（含子测试）；PASS

go test -count=1 -v ./matching/ -run 'TestPlanner|TestLimit|TestMarket|TestPlan'
# exit 0；86 个 RUN（含子测试）；PASS

go test -race -count=1 ./wal/ ./ledger/ ./matching/
# exit 0；三个包全部 ok
```

### 7.3 覆盖率观察

| 命令 | 实际结果 |
|---|---|
| `go test -cover -count=1 ./ledger/ ./matching/ ./wal/` | exit 0；`ledger 65.3%`、`matching 82.4%`、`wal 76.5%`（整改前设计审查记录为 50.3%/79.0%/73.8%，仅作观察对比） |

### 7.4 代码范围与静态检查

| 命令 | 实际结果 |
|---|---|
| `git status --short` | 创建本报告前 40 项；创建后 41 项（23 `M` + 2 `D` + 16 未跟踪）；白名单外条目均为既有 WIP，详见 §2.2 |
| `git diff --name-only` | 仅含既有 WIP 文件与白名单已跟踪文件（`ledger/market.go`、`ledger/market_test.go`、`ledger/order.go`、`ledger/order_test.go`、`ledger/reservation_test.go`、`ledger/apply_test.go`、`matching/planner.go`、`matching/planner_test.go`、`wal/codec.go`、`wal/codec_test.go`、`wal/wal.go`、`wal/wal_test.go` 等）；未出现白名单外新增修改 |
| `grep -rn "AddMarket" --include='*.go' .` | 无匹配（`NO_MATCH`） |
| `grep -rn "allowTruncate" wal/*.go` | 仅旧 `scanFile` 命中：`wal/wal.go:441,460,476`；`scanStrictFile` 无 `allowTruncate` |
| `grep -rn "Truncate" wal/open_strict.go` | 仅命中标识符 `ErrTruncatedRecord`（`wal/open_strict.go:330`），无截断调用 |
| `grep -rn "\.Truncate(\|\.Sync()" wal/open_strict.go wal/wal.go` | `wal/open_strict.go` 无匹配；`wal/wal.go` 仅旧 `scanFile` 的 `Truncate`（`:526`）/`Sync`（`:529`）及 `syncDir` 的目录 `Sync`（`:633`）；严格路径无截断/同步调用 |
| `gofmt -l`（白名单文件） | 无输出（已格式化） |

---

## 8. 未覆盖与范围外事项（NOT COVERED / UNKNOWN）

- `BLOCKER-01`（Engine/HTTP/Server 迁移）、`BLOCKER-02`（幂等 Lookup/Replay/并发同 Key 屏障）、`BLOCKER-04`（Snapshot 生命周期锁/Close 语义）、`BLOCKER-06`（管理/模拟入账/资金模式 Planner 与 Engine 内部 API）：未实现，保持原状，`NOT COVERED`。
- `BLOCKER-03` 完整 Recovery（Snapshot+Incremental/Full Replay 编排、WAL 记录 S 的 `CommandSequence`/末尾 `EventSequence` 边界、前缀缺口/增量首条 S+1、旧路径退场、`SnapshotValidator` 接口扩展）：未实现，`NOT COVERED`；本整改仅提供 `OpenStrict` fail-closed 边界与最小 Snapshot 校验 hook。
- `BLOCKER-05` / FZ-01～FZ-11 目标测试、SIGKILL 子进程、固定种子随机模型、真实故障注入、真实断电/硬件缓存丢失：未执行，继续 `NOT COVERED`/`UNKNOWN`。
- `MAJOR-08` 范围外文件/改动处理（`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 删除、既有 `docs/*`）：保持工作区现状，未修改/未回退，等待用户/Maintainer 决定。
- Commit、Push、合并、部署：未执行。
- 可选增强跨进程新/旧入口互斥测试：未新增；旧入口跨进程锁测试保持 PASS，新增双向同进程互斥与并发唯一胜出测试。

---

## 9. 最终声明

1. 本报告记录 `PE-S36-REM-IMP-001` Rev 1 授权范围内 `MAJOR-01`～`MAJOR-07`、`MINOR-03` 的实际实施与验证结果，仅修改 §2 白名单内文件并新增本报告；未执行任何 Git 写操作。
2. 本报告不构成 `BLOCKER-01`～`BLOCKER-06`、完整 Recovery、Engine/HTTP、管理 Planner、FZ-01～FZ-11 或 Stage 3.6 整体验收的完成声明；相关项仍为 `NOT COVERED`/`UNKNOWN`，需后续独立审查、授权与用户最终验收。
3. 若后续独立实施审查（M-D5）发现实现与设计/规格不一致，应由对应任务按授权范围修正，不得由本实施擅自扩大范围或修改范围外文件。
