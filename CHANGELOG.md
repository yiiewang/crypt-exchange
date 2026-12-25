# Changelog

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/) 格式。

## [Unreleased]

### Added
- 新增故障注入验证资产 `scripts/fault/harness/main.go`、`scripts/fault/tier1_syscall_faults.sh`、`scripts/fault/tier2_dm_flakey.sh`：支持 `strace -e inject` syscall 故障注入（WAL fsync EIO、Snapshot 临时文件/目录 fsync EIO、rename EIO）与隔离 loop+dm-flakey 块设备注入（`error_writes`、`drop_writes`）；执行 Tier 1 4 场景与 Tier 2 2 场景全部 PASS，证据与边界见 Stage 3.9 测试报告。
- 扩展故障注入验证：Tier 2 新增 `corrupt_bio_byte` 写字节翻转（T2-3，参数计数含 feature 名=5，恢复严格拒绝 CRC mismatch）并收紧 T2-1/T2-2 断言；新增 Tier 3 QEMU TCG VM 强制断电实验（`scripts/fault/vminit/main.go`、`scripts/fault/tier3_vm_powercut.sh`，依赖 `qemu-kvm 6.2`、宿主内核与最小 initramfs），T3-1/T3-2 验证已确认提交持久与首提交窗口合法前缀；真实物理断电/硬件缓存丢失仍为 `UNKNOWN`。
- `ledger.ApplyBatch` 正式接入 Stage 3.6 游标与幂等状态：强制校验 `requestId`/`idempotencyKey`/`clientId`/`RequestHash` 字段与字符集、`Scope == CommandType`、`ResultKind`/Result Union/ManagementResult 与事件 payload 逐项一致、ResponseSummary 精确映射（成功 `200/OK`，OrderRejected `400/REJECTED/INSUFFICIENT_LIQUIDITY`）；校验 WAL/Command/首事件序列接续游标、各类别 ID 从 `Next*ID` 连续分配并推进 `Cursors`（含溢出拒绝）、静态游标不变量（`Cursors.ValidateState`）、`IdempotencyIndex` 新 Key 唯一与 `MaxIdempotencyEntries` 上限（`ErrResourceLimit`）；Apply 结束时将完整 `IdempotencyRecord` 随 Candidate 原子写入 Index；恢复 `SIMULATED_CREDIT` 的 `SourceID == CreditID` 校验。
- `matching.PlanLimit`/`PlanMarket`/`PlanCancel` 接入真实幂等元数据：`PlaceInput`/`CancelInput` 新增 `ClientID`、`IdempotencyKey`、`RequestHash`，缺省时按规范 `RequestHash` 函数计算；删除伪造 `plan-%d` Key 与零 Hash，按命令生成确定性 `IdempotencyResult`（含非 nil `matchesSummary` 与 Rejected Summary）；`CANCEL` 强制 `AccountID != 0` 且必须匹配订单账户。
- 新增 `ledger/batch_validation_test.go` 覆盖游标连续性/推进、幂等索引持久化与容量上限、重复 Key 拒绝、Result/字段校验与 `SourceID == CreditID`。
- 补齐 `ledger` Genesis 与配置一致性：`StateStore.MaxIdempotencyEntries`（默认上限与 `NewGenesisState(markets[, maxIdempotencyEntries])` 可变参数入口）、`Control.ConfigHash` 必须等于 `MarketsConfigHash(Markets)`、`FundsModePrepared`/`FundsTradingActivated` 强制校验 `configHash` 与 Genesis 一致且不再覆盖控制哈希、MarketBinding 结构校验与运行时资产校验拆分（Genesis 空资产状态可通过不变量）。
- 新增 `ledger/snapshot.go` CXS3 全量 Snapshot：16 字节头（`CXS3`/version=1/recordType=1/flags=0/长度/CRC32）、64 MiB payload 上限、严格 Token 级 JSON 解码（拒绝未知字段、重复 key、缺失字段、浮点/越界整数、尾随 token、非 `[]` 空集合）、全量 ledger 状态（Accounts/Assets/Balances/SystemBalances/Journals/Postings/JournalSources/Credits/Reservations/Entries/Sources/Orders/Trades/Settlement/Orderbooks/IdempotencyIndex/Control/Cursors/Genesis Markets）确定性排序编解码、期望 Genesis 配置与 `maxIdempotencyEntries` 一致性校验、旧 `CXSN` 明确拒绝，以及同目录临时文件 + fsync + rename + 目录 fsync 的原子 `SaveSnapshotFile`/`LoadSnapshotFile`。
- 新增 `ledger/snapshot_test.go`：CXS3 往返与确定性、旧格式/CRC/长度/未知字段/重复 key/尾随 token/浮点/空数组/配置不一致/零 Snapshot 游标拒绝、原子文件保存加载、Genesis 不变量与 FundsMode `configHash` 校验测试。
- 新增 Stage 3.6 基础能力：WAL 严格打开入口 `wal.OpenStrict`（目录只读预检、旧格式/未知目录条目拒绝、同 fd 排他锁与严格扫描、残尾不截断、错误分类 `ErrLegacyWALFormat`/`ErrUnsupportedWALFormat`/`ErrCorruptWAL`/`ErrLegacySnapshotFormat`/`ErrUnsupportedSnapshotFormat`/`ErrUnexpectedDataDirEntry`），并支持在同一 fd/锁上继续追加写入。
- 严格 Codec 补充幂等标识字段约束：`requestId`/`idempotencyKey` 1–128 字节、`clientId` 1–64 字节、`key` 1–128 字节，均仅允许 ASCII 可见字符 `0x21..0x7E`，编码与解码路径同步校验；各事件 payload 的 `requestId` 同受约束。
- 新增 `ledger` Stage 3.6 基础结构：`Cursors`（含 `NextCreditID`、Genesis 初始化、静态游标不变量与推进校验）、`IdempotencyKey`/`IdempotencyRecord` 与规范 `RequestHash` 计算（10 种命令、长度前缀 canonical 编码与 §4.3 固定测试向量）、`MarketsConfigHash` 与 `NewGenesisState`（不可变 Genesis Markets、空 Orderbooks、`Control.ConfigHash` 初始化），并为 `StateStore.Clone` 补齐 Cursors/IdempotencyIndex 嵌套指针深拷贝。
- 新增阶段 2.3.5 StateStore Snapshot：`Engine.SaveSnapshot()` 显式保存不可变已发布 StateStore（含 Snapshot/Schema 版本、全部游标、订单、成交、市场配置与订单簿档位、幂等索引及原始响应/MatchesSummary/RequestHash/过期元数据）。
- 新增 Snapshot 文件格式 v1（Magic `"CXSN"` + 16B 头 + CRC32 + 长度上限 64 MiB payload）与原子保存（同目录临时文件 → 完整写入 → fsync → close → rename → 父目录 fsync，失败清理临时文件并保留旧 Snapshot）；Snapshot 损坏/版本不兼容/长度异常启动明确失败，不静默回退空状态。
- 新增 WAL `ReadFrom(startSeq)`：在保持 WAL 帧格式与历史 WAL 完整校验的前提下返回 `WALSequence >= startSeq` 的记录；Engine 启动加载 Snapshot 后从 `LastAppliedWALSequence+1` 顺序 Replay 剩余 WAL 并验证游标/不变量，Snapshot 缺失时全量 Replay。
- 新增 `engine/snapshot_test.go` 与 `wal/wal_test.go` 的 `ReadFrom` 测试，覆盖空状态/完整状态/多市场/幂等/损坏/长度异常/原子保存各阶段故障注入/并发写入/崩溃恢复等 25 项场景。
- 新增阶段 2.3.4 Engine 持久化接入：Engine 写命令统一按“候选 `EventBatch` 校验 → WAL `Append`（写入 + fsync）→ `StateStore.ApplyBatch` → 原子发布新 StateStore → 返回 Reply”顺序执行，`GET /book` 不写 WAL、不消耗领域序号。
- 新增 `engine.OpenEngine` / `engine.OpenEngineWithMarketSpecs` / `engine.NewEngineWithWAL` 启动恢复入口：打开 WAL 后按序调用 `ApplyBatch` 重放历史批次（不重新撮合），恢复订单簿、订单、成交、ID/序号游标和幂等索引，恢复失败不进入可用状态。
- 新增 Engine fail-stop 机制（`ErrEngineFailed`/`ErrFailStop`）：WAL Append/fsync 失败、WAL 成功后 `ApplyBatch` 失败、序号/状态不一致、内部 panic 均永久拒绝后续写命令且不再分配 ID/序号，保留安全只读查询（如 GET /book），支持关闭后从 WAL 重启恢复。
- 新增 `Engine.CloseWithError` / `Exchange.CloseWithError` 暴露 WAL 关闭错误；`main.go` 新增基于 `WAL_PATH`（默认 `data/wal/wal.log`）的持久化服务启动、启动前恢复、HTTP 优雅关闭（先停止接收请求再关闭 Engine 与 WAL）以及内部持久化故障 HTTP 500 映射。
- 新增 `engine/persistence_test.go`、`engine/execution_test.go`、`server_test.go` 使用真实临时目录与真实 WAL 文件覆盖重启恢复、幂等恢复、故障注入（Append/fsync/ApplyBatch/WAL Close 失败）、WAL 损坏/序号断裂启动失败、并发与 HTTP 关闭顺序。
- 新增 `engine` 单写者引擎：所有下单、撤单、订单簿查询通过同一个 buffered `Command` 队列由唯一 goroutine 串行执行，独占 `Orderbook`。
- 引擎为每条成功处理的命令分配单调递增的内存 `Sequence`（不持久化），并在 `Reply` 中返回。
- 订单簿查询返回独立值快照 `BookSnapshot`，不再向 Handler 暴露内部 `Order` 指针。
- 新增 `engine/engine_test.go` 覆盖并发下单、并发撤单、重复撤单、撤单与新单并发顺序、下单与查询并发、关闭后提交、关闭排空队列、客户端取消等待、引擎层市价单跨档成交。
- 新增 `main_test.go` 校验 HTTP API 响应格式与错误分支。
- 新增 `.project-execution/project-management/STAGES.md` 阶段索引（11 行，`Stage ID → YYYY-MM-DD_<topic-slug> 目录 → 状态/基线 → Manifest`），并按 project-execution 标准落地 Stage 3.7 治理记录：`DM-20` 验收与基线冻结授权、`DM-21` 阶段基线记录 `BL-STAGE3-7-DOC-MIGRATION-2026-12-24`。

### Changed
- 完成 Stage 3.10 HTTP 依赖整改验收并冻结阶段基线 `BL-STAGE3-10-HTTP-STDLIB-2026-12-24`（`HTTP-07`）；同步 `STAGES.md`、`BASELINE.md`、`IMPLEMENTATION_STATUS.md` 与 Stage 3.10 `MANIFEST.md` V3。
- 移除 `github.com/labstack/echo v3.3.10+incompatible`（无补丁漏洞 GHSA-vfp3-v2gw-7wfq）及全部间接依赖（`gommon`、`fasttemplate`、`x/crypto`、`x/net` 等）：HTTP 路由改用 Go 1.22+ 标准库 `net/http.ServeMux` 方法/路径模式（`GET /book/{market}`、`POST /order`、`DELETE /order/{id}`），`main.go` handler 改用 `http.ResponseWriter`/`*http.Request` 与 `r.PathValue`，新增 `writeJSON` 保持 JSON 响应格式，测试 helper 迁移为 `http.Handler` 并新增 `TestHTTPRouterNotFoundAndMethodNotAllowed`；`go.mod` 第三方依赖清零、删除 `go.sum`。
- 完成 Stage 3.9 故障注入验证验收并冻结阶段基线 `BL-STAGE3-9-FAULT-INJECTION-2026-12-24`（`FI-06`）；同步 `STAGES.md`、`BASELINE.md`、`IMPLEMENTATION_STATUS.md` 与 Stage 3.9 `MANIFEST.md` V6。
- 同步 `README.md` 与 `AGENTS.md` 至当前实现（Candidate Apply/AppendExpected 提交协议、严格 Codec/WAL、CXS3 Snapshot、账务/幂等/Planner 能力、运行与测试方式、目录结构与工程治理入口）；更新 `STAGES.md`/`BASELINE.md` 登记 Stage 3.8 验收与阶段基线 `BL-STAGE3-8-MINOR-REMEDIATION-2026-12-24`，补充后续验证/部署评估说明。
- 按 project-execution 标准重整 `.project-execution/` 工程产物：11 个阶段目录迁移为 `.project-execution/stages/YYYY-MM-DD_<topic-slug>/` 布局，`DELIVERABLE_MANIFEST.md` 重命名为 `MANIFEST.md`，活跃文件旧布局路径 646 次前缀替换 + 13 个迁移注记改指现行设计 §3.2 + Manifest 12 处已删除 V1～V3 副本路径改为非路径文字；`BASELINE.md`、`DM-05`、`DM-06` 原地修订（首屏摘要 + `## 变更记录`，`DM-05`/`DM-06` Version V2）；历史快照与白名单文件（Stage 3.6 基线记录、Retrospective Manifest、`DM-18` 等）保持字节不变；按用户决定不补建 10 个历史阶段 `MANIFEST.md`，历史 72 个迁移文档不回填首屏摘要/变更记录；Stage 3.7 补做 `DM-18` V2 增量复审（PASS）并冻结阶段基线。
- 完成代码层去版本化收敛：删除 `SchemaVersionV1`、`schemaVersion`、事件/批次/幂等结果/Snapshot/WAL payload 中的版本字段及全部版本校验；删除 V2 DTO、双 Codec、版本分派、V2 写入入口和 `ScanRecords`/`ReadAllRecords`，WAL 收敛为单一 `EventBatch` 读写路径；幂等请求哈希去掉 `v1|` 前缀，Snapshot header 第五字节改为保留零值。
- Engine 启动恢复改为优先加载 `<walPath>.snapshot` 校验并恢复 StateStore，再仅重放 Snapshot 之后的 WAL 记录；无 Snapshot 时保持全量 WAL Replay；Snapshot 市场规格与 Engine 配置不一致或 Snapshot 序号超过 WAL 最新序号时启动失败。
- Engine 写路径调整为 WAL 持久化先于 `ApplyBatch` 与状态发布；普通业务拒绝（参数非法、未知市场、撤单不存在、幂等冲突等）不触发 fail-stop 且不写 WAL，WAL 成功后的 `ApplyBatch` 失败按 fail-stop 处理。
- `main.go` 的启动流程改为先打开并重放 WAL，再注册路由并启动 HTTP 服务；退出时先优雅关闭 HTTP 服务，再关闭 Engine 与 WAL 并返回/记录关闭错误。
- `main.go` 的 HTTP Handler 改为仅解析/校验参数并向引擎提交命令，不再直接访问 `Orderbook`、`Orders`、`Asks()`、`Bids()`、`PlaceLimitOrder`、`PlaceMarketOrder`、`CancelOrder`。
- 命令 `Reply` 通道使用容量 1 的缓冲 Channel，引擎投递回复为非阻塞发送；客户端断开连接不会取消已入队命令，也不会阻塞引擎。

### Removed
- 移除 Stage 3.4 两事件 Reservation 兼容 Apply 分支（`applyReservationBatch`/`isLegacyReservationBatch` 等），旧形态 Batch 一律拒绝；旧 Reservation 测试更新为拒绝用例与来源键单测。
- 删除未被任何包引用的遗留 `orderbook` 包及其测试（旧撮合演示实现残留，含无意义 `TODO` 占位）。
- 移除 `ledger/requestHashBuilder.sumTo` 未使用辅助方法与 `Makefile` 中 `api.example.com` 占位 `curl` 目标。
- 清理 `AGENTS.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` 中「Stage 3.6 尚无实现/无代码」等与当前工作区矛盾的陈旧表述，统一为进行中状态。

### Fixed
- 修复 Stage 3.6 最终实施审查遗留的 MINOR-01～05 / INFO-01：`TestStage36FZ04ResultUnionValidation` 改为对每类 `ManagementResult` 全部适用字段做缺失/额外/值变异表驱动断言并真正触达 `unexpected managementResult fields`；`TestStage36FZ10PublishSameCandidate` 增加输入 state 指针前后序列化字节一致性断言；`TestStage36FZ03RequestHashVectors` 删除未断言的冗余 `ref`/`refMut` 计算并补充 ClientID/IdempotencyKey/RequestID 元数据敏感性用例；`TestStage36FZ05EnvelopeScopeIsolation` 增补 `PREPARE_FUNDS_MODE`/`ACTIVATE_FUNDS_TRADING` Scope 子用例；P6 实施/测试报告与 Manifest §14 计数口径修正（25 唯一目标名/27 实例、17 顶层测试、8 类 ResultKind、26 项篡改、7 个 t.Run 子测试）并补充变更记录。
- 修复未知 market 下单/查询导致 nil 指针 panic 的问题，统一返回 `400 {"msg":"market not found"}`。
- 修复并发 `Engine.SaveSnapshot()` 在获取 `snapshotMu` 前捕获状态可能由较旧状态覆盖较新 Snapshot 的并发缺陷：现将状态捕获与原子保存整体串行化，并抽取 `writeFull` 确保完整处理短写。
- 修复市价单流动性不足时 panic 导致请求连接中断的问题，改为引擎 recover 后返回 `400 {"msg":"insufficient liquidity: ..."}`。
- 修复撤单路径对非法订单 ID 忽略解析错误以及已成交残留订单 `Limit == nil` 可能 panic 的问题，统一返回 `400 {"msg":"order not found"}`。
