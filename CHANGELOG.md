# Changelog

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/) 格式。

## [Unreleased]

### Added
- 新增 `engine` 单写者引擎：所有下单、撤单、订单簿查询通过同一个 buffered `Command` 队列由唯一 goroutine 串行执行，独占 `Orderbook`。
- 引擎为每条成功处理的命令分配单调递增的内存 `Sequence`（不持久化），并在 `Reply` 中返回。
- 订单簿查询返回独立值快照 `BookSnapshot`，不再向 Handler 暴露内部 `Order` 指针。
- 新增 `engine/engine_test.go` 覆盖并发下单、并发撤单、重复撤单、撤单与新单并发顺序、下单与查询并发、关闭后提交、关闭排空队列、客户端取消等待、引擎层市价单跨档成交。
- 新增 `main_test.go` 校验 HTTP API 响应格式与错误分支。

### Changed
- `main.go` 的 HTTP Handler 改为仅解析/校验参数并向引擎提交命令，不再直接访问 `Orderbook`、`Orders`、`Asks()`、`Bids()`、`PlaceLimitOrder`、`PlaceMarketOrder`、`CancelOrder`。
- 命令 `Reply` 通道使用容量 1 的缓冲 Channel，引擎投递回复为非阻塞发送；客户端断开连接不会取消已入队命令，也不会阻塞引擎。

### Fixed
- 修复未知 market 下单/查询导致 nil 指针 panic 的问题，统一返回 `400 {"msg":"market not found"}`。
- 修复市价单流动性不足时 panic 导致请求连接中断的问题，改为引擎 recover 后返回 `400 {"msg":"insufficient liquidity: ..."}`。
- 修复撤单路径对非法订单 ID 忽略解析错误以及已成交残留订单 `Limit == nil` 可能 panic 的问题，统一返回 `400 {"msg":"order not found"}`。
