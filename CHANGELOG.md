# Changelog

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/) 格式。

## [Unreleased]

### Added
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

### Changed
- 完成代码层去版本化收敛：删除 `SchemaVersionV1`、`schemaVersion`、事件/批次/幂等结果/Snapshot/WAL payload 中的版本字段及全部版本校验；删除 V2 DTO、双 Codec、版本分派、V2 写入入口和 `ScanRecords`/`ReadAllRecords`，WAL 收敛为单一 `EventBatch` 读写路径；幂等请求哈希去掉 `v1|` 前缀，Snapshot header 第五字节改为保留零值。
- Engine 启动恢复改为优先加载 `<walPath>.snapshot` 校验并恢复 StateStore，再仅重放 Snapshot 之后的 WAL 记录；无 Snapshot 时保持全量 WAL Replay；Snapshot 市场规格与 Engine 配置不一致或 Snapshot 序号超过 WAL 最新序号时启动失败。
- Engine 写路径调整为 WAL 持久化先于 `ApplyBatch` 与状态发布；普通业务拒绝（参数非法、未知市场、撤单不存在、幂等冲突等）不触发 fail-stop 且不写 WAL，WAL 成功后的 `ApplyBatch` 失败按 fail-stop 处理。
- `main.go` 的启动流程改为先打开并重放 WAL，再注册路由并启动 HTTP 服务；退出时先优雅关闭 HTTP 服务，再关闭 Engine 与 WAL 并返回/记录关闭错误。
- `main.go` 的 HTTP Handler 改为仅解析/校验参数并向引擎提交命令，不再直接访问 `Orderbook`、`Orders`、`Asks()`、`Bids()`、`PlaceLimitOrder`、`PlaceMarketOrder`、`CancelOrder`。
- 命令 `Reply` 通道使用容量 1 的缓冲 Channel，引擎投递回复为非阻塞发送；客户端断开连接不会取消已入队命令，也不会阻塞引擎。

### Fixed
- 修复未知 market 下单/查询导致 nil 指针 panic 的问题，统一返回 `400 {"msg":"market not found"}`。
- 修复并发 `Engine.SaveSnapshot()` 在获取 `snapshotMu` 前捕获状态可能由较旧状态覆盖较新 Snapshot 的并发缺陷：现将状态捕获与原子保存整体串行化，并抽取 `writeFull` 确保完整处理短写。
- 修复市价单流动性不足时 panic 导致请求连接中断的问题，改为引擎 recover 后返回 `400 {"msg":"insufficient liquidity: ..."}`。
- 修复撤单路径对非法订单 ID 忽略解析错误以及已成交残留订单 `Limit == nil` 可能 panic 的问题，统一返回 `400 {"msg":"order not found"}`。
