# Crypto Exchange

一个用 Go 编写的学习型加密货币交易基础设施：优先保证交易正确性、事件溯源、WAL、Snapshot、崩溃恢复与账户/资金账务一致。

## 当前能力

- **Single Writer Engine**：所有下单、撤单、管理命令与查询经单一写者串行执行，独占订单簿与状态。
- **Event Sourcing + WAL**：统一严格 Codec（无版本分派、拒绝未知/重复/非法字段）与 `AppendExpected` 原子提交协议。
- **Candidate Apply**：候选 `EventBatch` 校验 → WAL AppendExpected + fsync → `ledger.ApplyBatch` → 原子发布同一 Candidate → 返回结果；持久化/状态不确定时 fail-stop。
- **Snapshot + 增量 Replay**：CXS3 全量 Snapshot 原子保存（临时文件 + fsync + rename + 目录 fsync），启动恢复时加载 Snapshot 后仅重放后续 WAL。
- **Idempotency**：幂等记录、请求哈希与永久保留 Index 随状态持久化并参与恢复。
- **Account & Ledger**：Account/Asset/SystemControl、Journal/Posting/Credit、Balance 投影、Reservation、订单与 Settlement 状态、管理/模拟入账/资金模式 Planner。
- **Matching Planner**：限价/市价/撤单/管理命令的确定性规划与幂等元数据。
- **HTTP API**：`GET /book/{market}`、`POST /order`、`DELETE /order/{id}`。

## 目录结构

```text
main.go / server.go       HTTP 入口与控制层
engine/                   单写者引擎、提交执行、恢复、Snapshot、管理命令
ledger/                   账户/资产/账本/预约/订单/结算/幂等/快照状态
matching/                 订单与管理类 Planner
wal/                      严格 Codec、WAL 持久化与严格打开
domain/                   定点数、基础模型与事件
.project-execution/       工程治理产物（阶段设计/审查/实施/测试/基线/索引）
```

## 运行与测试

需要 Go 1.23+。

```bash
make build                 # 编译到 bin/exchange
make run                   # 编译并运行，监听 :3000
go test ./...              # 全量测试
go vet ./...               # 静态检查
```

环境变量：`WAL_PATH`（默认 `data/wal/wal.log`）；数据目录不可在多个进程间共享（WAL 排他锁）。

示例请求见 `rest.http`（默认市场 `ETH`，精度配置见 `engine.DefaultEngineConfig`）。

## 工程治理

- 阶段索引：`.project-execution/project-management/STAGES.md`
- 实施状态：`.project-execution/project-management/IMPLEMENTATION_STATUS.md`
- 基线与决策：`.project-execution/project-management/BASELINE.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`
- 阶段产物按 `.project-execution/stages/YYYY-MM-DD_<topic-slug>/` 组织
- 测试证明边界：SIGKILL 仅证明进程崩溃，不代表真实断电/OS 崩溃/硬件写缓存丢失

## 许可证

GPL，详见 `LICENSE`。

## 联系方式

- 主页：<https://cloaks.cn>
- 邮箱：wy03290019@163.com
- GitHub：<https://github.com/cloakscn>
