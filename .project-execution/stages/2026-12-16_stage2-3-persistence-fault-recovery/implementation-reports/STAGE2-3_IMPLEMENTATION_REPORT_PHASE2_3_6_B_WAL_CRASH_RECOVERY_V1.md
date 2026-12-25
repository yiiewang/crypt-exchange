> **文档控制（Stage 2 文档整理副本）**  
> - 文档类型：Stage 2.3.6-B WAL 故障与崩溃恢复实施报告。  
> - 证据边界：记录 WAL 故障注入与崩溃恢复的历史测试结果；必须区分 PASS、FAIL、UNKNOWN、NOT COVERED。  
> - 结果口径：文中命令、环境、Commit、文件清单和测试结果属于历史记录；除非有本次重新执行证据，不得表述为当前工作区刚刚验证。PASS 仅表示报告明确列出的测试实际通过。  
> - 故障分类：未执行或无法模拟的故障必须保留 UNKNOWN / NOT COVERED；SIGKILL 不等于 OS 崩溃或真实断电；文件 Rename 成功不等于目录项持久化。  
> - 权威关系：后续专项审查报告用于交叉验证实施报告；Stage 3 六份冻结文档定义当前 Stage 3 设计约束，但不追溯改写 Stage 2 的历史事实。  
> - 阶段流转说明：文中“等待审核/不进入下一步骤”等表述仅记录该报告编写时的历史节点，不代表当前仍停留在该阶段；后续推进状态以文末跨文档定位及后续实施/审查报告为准。  


---

# crypt-exchange 阶段二 · 步骤 2.3.6-B 实施报告：WAL 持久化边界与真实崩溃恢复测试

> 日期：2026-12-17  
> 范围：阶段 2.3.6-B 仅关注 Engine + WAL 持久化边界与真实 SIGKILL 崩溃恢复；复用阶段 A 的 `crash_helper_unix_test.go`、`crash_helper_other_test.go`、`state_assert_test.go`。未实施 Snapshot 组合恢复（阶段 C）与 HTTP 客户端不确定结果完整测试（阶段 D）；未修改生产业务逻辑、WAL 帧格式、Snapshot 格式、HTTP API；未引入第三方依赖；未提交、未推送、未部署。

---

## 1. 测试范围

本阶段实现并执行：

- **B1**：WAL Append 前故障（写入前注入 `wal.ErrWriteFailed`，验证 WAL 字节不变、重启无影响、ID/序号/幂等不受污染）。
- **B2**：WAL 部分写入后的真实进程 SIGKILL（真实 WAL 文件、真实记录前缀写入、帧头部分写与 Payload 部分写两种点、重启截断尾部半写、已提交历史保留）。
- **B3**：WAL fsync 失败（Engine WAL 接口层注入 `wal.ErrSyncFailed`，同时验证“WAL 文件已有完整记录字节”与“Engine 未发布/已 fail-stop”的不一致边界；重启结果按实际 WAL 字节决定）。
- **B4**：WAL Append 成功后、ApplyBatch 前真实 SIGKILL（复用 `wal_append_before_apply` 故障点，重启通过 WAL Replay 恢复完整状态）。
- **B5**：ApplyBatch 成功后、StateStore `atomic.Store` 发布前真实 SIGKILL（复用 `apply_after_before_publish` 故障点，确认 ApplyBatch 已成功但 Store 未执行，重启无重复 Trade/OrderID/事件）。
- **B6**：WAL 多批次恢复（同市场限价挂单、多笔部分成交、撤单、最终批次；最后一笔提交后骤停，重启验证完整批次按序恢复、各类序号连续、订单簿 FIFO 不变）。
- **B7**：持久化 WAL 下 `CloseWithError()` 排空队列（真实 WAL Engine 并发提交多条命令、阻塞后并发 Enqueue、客户端取消 Wait 不应误判未执行、关闭后 WAL 完整、重启全部恢复）。

所有恢复测试使用阶段 A 独立断言助手：

- `assertStateGraph` / `checkStateGraph`：独立对象图检查（不调用 `ValidateInvariants`）。
- `assertStateEqual` / `checkStateEqual`：全部字段/顺序/内容比较。
- `assertNoRematch` / `checkNoRematch`：历史 Trade 数量/ID/内容、NextTradeID、事件/命令/WAL 游标、历史订单字段不变。
- 另以 `replayWALReferenceForTest` 仅通过 `wal.Open/ReadAll` + `domain.StateStore.ApplyBatch` 从事件构建参考 StateStore（不经过 Engine 恢复代码、不运行撮合），用于 `checkStateEqual` 与 `checkNoRematch` 的“期望状态”。

---

## 2. Mermaid WAL 持久化与崩溃恢复时序图

```mermaid
sequenceDiagram
    participant P as 父测试进程
    participant CP as 子测试进程 (SIGKILL 崩溃点)
    participant E as Engine goroutine
    participant W as 真实 wal.log
    participant D as domain.StateStore.ApplyBatch / atomic Store
    participant R as 重启 OpenEngine

    P->>W: 准备真实初始 WAL（完整记录 seq 1..S，已 fsync）
    P->>CP: runCrashHelper 启动子进程（配置 Point/WALPath/Trigger）
    CP->>W: OpenEngine(WALPath)（独占锁 + 全量校验）

    alt B2 部分写崩溃点
        CP->>E: Submit 触发命令 -> 提交候选 EventBatch
        E->>CP: faultWAL.appendFn(batch)
        CP->>W: 真实编码记录前缀：帧头部分 (16B) 或 帧头+半 Payload<br/>O_APPEND 写入，不 fsync/不 close
        CP-->>P: readiness pipe 写 'R'，阻塞 hold pipe
        P->>CP: syscall.Kill(SIGKILL)
        CP-->>P: WaitStatus.Signaled()==true, Signal=SIGKILL
        P->>W: 读取文件：完整前缀不变 + 尾部半写存在
        P->>R: OpenEngine(WALPath)
        R->>W: wal.Open 扫描完整记录并截断尾部半写
        R->>P: 返回真实 StateStore（不含半写批次，历史交易完整）
    else B3 fsync 失败（非崩溃）
        E->>CP: faultWAL.appendFn(batch)
        CP->>W: 写入完整合法记录字节（不调用真实 Append/fsync）
        CP-->>E: 返回包装 wal.ErrSyncFailed 错误
        E->>E: fail-stop，不 Apply、不 Store；后续写拒绝；GET /book 安全可读
        P->>W: 验证磁盘存在完整记录字节
        P->>R: OpenEngine(WALPath)
        R->>D: 按实际完整 WAL 记录 Replay -> 恢复状态包含该记录一次
    else B4 WAL 成功后、Apply 前崩溃
        E->>W: Append(batch) 完整写入 + fsync 成功 (seq=S+1)
        E->>CP: applyFn 钩子：校验 wal.LastWALSequence==batch.WALSequence
        CP-->>P: readiness 'R'，阻塞；P 发送 SIGKILL
        P->>R: OpenEngine(WALPath) -> Replay seq=S+1 -> 恢复完整状态
    else B5 Apply 成功后、Store 前崩溃
        E->>W: Append(batch) + fsync 成功
        E->>D: applyFn 内调用真实 state.ApplyBatch(batch) 得到 next（未 Store）
        CP-->>P: readiness 'R'，阻塞；P 发送 SIGKILL（未执行 atomic.Store）
        P->>R: OpenEngine(WALPath) -> Replay -> 恢复 next 等价状态，无重复 Trade/Order/Event
    else B6 多批次提交后骤停
        CP->>E: 顺序 Submit 8 条命令（限价/市价多成交/撤单/最终挂单）
        E->>W: 8 次 Append+fsync 完整提交
        CP-->>P: readiness 'R'，阻塞；P 发送 SIGKILL（WAL 完整，无未完成记录）
        P->>R: OpenEngine(WALPath) -> 按序 Replay 8 批次，校验序号连续与 FIFO
    end

    P->>P: assertStateGraph / assertStateEqual / assertNoRematch<br/>（对照 WAL-only reference StateStore 与期望字段）
```

---

## 3. B1—B7 测试结果

验收命令全部通过，以下 B 测试均执行通过：

| 编号 | 测试函数（文件） | 测试要点 | 结果 |
|---|---|---|---|
| **B1** | `TestStage236B1WALAppendFailureBeforeWrite`（`engine/execution_test.go:560`） | 初始状态含 keyed 限价挂单 + keyed 市价成交（Trade + Idempotency）；`faultWAL.appendFn` 在调用真实 `Append` 前返回包装 `wal.ErrWriteFailed`；验证候选 WALSequence 正确但 WAL 文件字节/序列完全不变；Engine fail-stop、后续写拒绝、GET /book 安全查询旧状态；重启后 `checkStateGraph`/`checkStateEqual`/`checkNoRematch` 与失败前一致，失败 Key 不在幂等索引；重启后新命令复用未消耗的 OrderID/CommandSequence/WALSequence/EventSequence。 | **PASS** |
| **B2** | `TestStage236B2WALPartialWriteRealCrashRecovery`（`engine/crash_helper_unix_test.go:638`） | 真实子进程 SIGKILL，两个子测试：`partial_header`（真实 WAL 帧头部分 16B 写入）与 `partial_payload`（完整 32B 帧头 + 半 Payload 写入）；写入方式为编码真实完整记录后向真实 `wal.log` O_APPEND 写入前缀，不 fsync/不 close，随后 hold 阻塞，父进程 SIGKILL 并验证 `Signaled()==SIGKILL`；崩溃后磁盘字节以原完整 WAL 为前缀且尾部为预期半写；重启 `OpenEngine` 截断半写到上一完整记录末尾（文件字节/长度恢复为原完整前缀），半写 EventBatch 未 Replay（Key 不在幂等索引），此前完整挂单/部分成交/Trade 完整保留；验证 `checkStateGraph`/`checkStateEqual`/`checkNoRematch`；随后继续写命令使用下一正确 WALSequence。 | **PASS** |
| **B3** | `TestStage236B3WALFsyncFailureWithCompleteRecordOnDisk`（`engine/execution_test.go:658`） | 初始 keyed 限价挂单；`faultWAL.appendFn` 向真实 WAL 文件写入完整合法的第二条记录字节（不调用底层真实 Append/fsync），随后返回包装 `wal.ErrSyncFailed` 错误；验证 Engine fail-stop、后续写拒绝、GET /book 仅见旧订单簿、已发布 StateStore 不含该命令且 `checkStateEqual(before,published)` + `checkNoRematch`；验证磁盘实际存在完整第二条记录（原字节前缀+完整记录、序号 `[1,2]`）；关闭重启后按实际 WAL 字节 Replay，恢复状态包含该记录恰好一次（订单/Trade/幂等索引），通过 `checkStateGraph`/`checkStateEqual(expected,restored)`/`checkNoRematch(expected,restored)`，WAL 字节未变化。 | **PASS** |
| **B4** | `TestCrashHelperWALBeforeApplyRecovers`（`engine/crash_helper_unix_test.go:596`，复用 `wal_append_before_apply`） | 子进程在 WAL Append+fsync 成功后、`applyFn` 钩子（Apply 之前）校验 `wal.LastWALSequence()==batch.WALSequence` 后 SIGKILL；父进程使用 `replayWALReferenceForTest` 从 WAL 批次仅经 `domain.ApplyBatch` 构建参考状态，重新 `OpenEngine` 后验证 `checkStateGraph`/`checkStateEqual`/`checkNoRematch` 与参考一致，并显式验证发起方 Maker 部分成交、Taker FILLED、Trade、全部游标及幂等元数据；验证 WAL 中 `TradeExecuted` 事件数=恢复 Trade 数=1。 | **PASS** |
| **B5** | `TestCrashHelperApplyAfterBeforePublishRecovers`（`engine/crash_helper_unix_test.go:617`，复用 `apply_after_before_publish`） | 子进程 `applyFn` 内调用真实 `state.ApplyBatch` 并确认返回 next 非 nil 后 signalReady/hold 阻塞；`commitBatch` 的 `e.state.Store(next)` 位于 `applyState` 返回之后，因此 Store 未执行即被父进程 SIGKILL；父进程重新 `OpenEngine` 后通过与 WAL-only reference 的 `checkStateGraph`/`checkStateEqual`/`checkNoRematch` 及显式订单/Trade/游标检查，确认恢复出完整状态且无重复 Trade、无重复 OrderID、无重复事件应用。 | **PASS** |
| **B6** | `TestStage236B6MultiBatchWALCrashRecovery`（`engine/crash_helper_unix_test.go:760`，新增 `after_committed_commands` 点） | 空 WAL 起步，子进程顺序提交 8 条命令：ask 10@10000、ask 10@11000、bid 5@9000、bid 4@9000、bid 3@8000、market buy 12（跨 2 档生成 2 笔 Trade）、cancel order5、bid 2@8500；全部 Command 完成后 signalReady 并阻塞，父进程 SIGKILL（无优雅 Close，WAL 全部完整）；父进程读取 WAL 验证 8 个完整批次且 WALSequence/CommandSequence 1..8 连续，以 WAL-only reference 对比重启状态 `checkStateGraph`/`checkStateEqual`/`checkNoRematch`；显式验证订单状态（FILLED/PARTIALLY_FILLED/CANCELED/OPEN）、两笔 Trade（maker1/taker6 size10、maker2/taker6 size2）、游标（WAL/Command=8、NextOrderID=8、NextTradeID=3、LastPlacement=6、EventSeq=事件总数）以及订单簿价格顺序与同价档位 FIFO（bid 9000 订单顺序 `[3,4]`，bid 8500 `[7]`，ask 11000 `[2]`）。 | **PASS** |
| **B7** | `TestStage236B7PersistentWALCloseDrainsQueuedCommands`（`engine/execution_test.go:782`） | 真实 WAL Engine；`applyFn` 钩子阻塞首条命令（WAL 已持久化、Apply 未执行），期间 7 个 goroutine 并发 `Enqueue` 其余 keyed 限价命令（共 8 条）；对首条命令使用已取消 context 调用 `Wait`，确定返回 `context.Canceled`（客户端误以为未执行），但不将取消当作未执行；启动 `CloseWithError()` 并在 `eng.stop` 关闭后释放阻塞；`CloseWithError` 返回 nil；全部 8 条命令（含取消等待的那条）均获得成功 Reply（非幂等重放、非零 Command/WAL/OrderID）；关闭后 WAL 通过 `wal.Open/ReadAll` 校验 8 个完整批次且 WALSequence/CommandSequence 1..8 连续；重启后 `checkStateGraph`/`checkStateEqual`/`checkNoRematch` 与 WAL-only reference 一致，8 个订单、幂等键全部映射到正确订单，游标/LastAppliedEventSeq=16 正确。 | **PASS** |

验收命令结果：

```
$ go test -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	0.411s
ok  	github.com/cloakscn/crypto-exchange/domain	0.006s
ok  	github.com/cloakscn/crypto-exchange/engine	1.666s
ok  	github.com/cloakscn/crypto-exchange/orderbook	10.031s
ok  	github.com/cloakscn/crypto-exchange/wal	0.265s

$ go test -race -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	1.455s
ok  	github.com/cloakscn/crypto-exchange/domain	1.032s
ok  	github.com/cloakscn/crypto-exchange/engine	3.133s
ok  	github.com/cloakscn/crypto-exchange/orderbook	11.055s
ok  	github.com/cloakscn/crypto-exchange/wal	2.374s

$ go vet ./...
（无输出，退出码 0）
```

---

## 4. 每个崩溃点/故障注入的真实注入位置

| 测试 | 注入方式与真实位置 | 是否真实进程 SIGKILL |
|---|---|---|
| B1 | `engine.wal` 替换为阶段 A `faultWAL` 包装真实 `*wal.WAL`；`appendFn` 在未调用底层 `Append` 前返回包装 `wal.ErrWriteFailed`。真实 WAL 文件零字节变化。 | 否（确定性故障返回，验证“Append 前失败”边界） |
| B2 | 新增 crash helper 故障点 `wal_partial_header_write` / `wal_partial_payload_write`（`crash_helper_unix_test.go:47-48,251`）。子进程打开真实 Engine 后将 `eng.wal` 替换为 `faultWAL`；`appendFn` 内用 `encodeWALRecordForBatchForTest`（临时真实 WAL 编码出完整合法帧）得到完整记录，随后用 `os.OpenFile(cfg.WALPath, O_WRONLY\|O_APPEND)` 只写前缀（帧头 16B 或 完整 32B 帧头+半 Payload，不 fsync/不 close），写 readiness 后阻塞在 hold pipe，由父进程 `syscall.Kill(SIGKILL)` 终止。 | **是**（真实子进程 SIGKILL，真实 WAL 文件尾部半写） |
| B3 | `engine.wal` 替换为 `faultWAL`；`appendFn` 在 Engine `commitBatch` 的 `e.wal.Append(batch)` 调用处（`engine/execution.go:232`）用 `encodeWALRecordForBatchForTest` 编码完整合法记录并追加写入真实 `wal.log`（完整记录、无 fsync），随后返回包装 `wal.ErrSyncFailed` 错误。 | 否（Engine WAL 接口层确定性 fsync 错误注入 + 真实完整字节落盘） |
| B4 | 复用 `wal_append_before_apply`（`crash_helper_unix_test.go`）；子进程 `applyFn` 钩子位于 `commitBatch` 的 `e.wal.Append`（`:232`）成功后、`e.applyState`（`:235`）调用处，钩子校验 `wal.LastWALSequence()==batch.WALSequence` 后 signalReady/hold，父进程 SIGKILL；`e.state.Store`（`:242`）未执行。 | **是** |
| B5 | 复用 `apply_after_before_publish`；子进程 `applyFn` 钩子位于 `e.applyState` 内部，先真实执行 `state.ApplyBatch(batch)` 并校验 next 非 nil，再 signalReady/hold 阻塞；父进程 SIGKILL 时钩子未返回，因此 `commitBatch` 后续 `e.state.Store(next)`（`:242`）未执行。 | **是**（WAL 已持久化 + ApplyBatch 成功 + Store 前） |
| B6 | 新增 crash helper 故障点 `after_committed_commands`（`crash_helper_unix_test.go:49,303`）；子进程对 `cfg.Triggers` 8 条命令逐条 `eng.Submit` 并确认全部成功（每条完成 WAL Append+fsync+Apply+Store），随后 signalReady/hold；父进程 SIGKILL。 | **是**（最后一笔提交后骤停） |
| B7 | 无 SIGKILL；真实 WAL Engine 中 `applyFn` 钩子首条命令阻塞（WAL 已持久化、Apply 未执行），并发 `Enqueue` 其余命令，`CloseWithError()` 通过 `eng.stop` 同步后释放；验证 `context.Canceled` 的 Wait 与排空回复。 | 否（优雅关闭排空场景） |

说明：B2 使用 `faultWAL` 在 Engine WAL 接口层拦截 `Append`，但真实写入的是经真实 WAL 编码器生成的完整记录前缀到真实 `wal.log`，并由真实子进程 SIGKILL 终止，未用普通 `Append` 错误代替崩溃；因此覆盖“帧头部分写/ Payload 部分写后真实进程骤停”的磁盘形态。未精确模拟内核 syscall 执行到一半被硬件/内核中断的微秒级窗口（见 §7 风险）。

---

## 5. 恢复前后 StateStore 比较证据

- **B1**：失败前后 `checkStateEqual(before,current)` + `checkStateGraph` + `checkNoRematch`；重启后 `checkStateEqual(before,restored)` + `checkStateGraph` + `checkNoRematch`；WAL 字节在失败前后及重启前后完全一致（`bytes.Equal`）；失败幂等 Key 通过 `LookupIdempotency` 验证不存在；重启后新命令验证未消耗游标。
- **B2**：重启后 `checkStateGraph`、`checkStateEqual(before,restored)`、`checkNoRematch(before,restored)`；显式验证原 Maker 仍为 PARTIALLY_FILLED/Filled=4/Remaining=6、Trade.Size=4；半写批次幂等 Key 不存在；磁盘文件字节重新等于崩溃前完整 WAL 前缀，原尾部半写已被截断；随后新命令使用下一 WALSequence/CommandSequence/EventSequence。
- **B3**：失败后已发布状态 `checkStateGraph` + `checkStateEqual(before,published)` + `checkNoRematch(before,published)`；重启后由 WAL 完整记录 Replay 得到期望状态（`before.Clone().ApplyBatch(capturedBatch)`），验证 `checkStateGraph` + `checkStateEqual(expected,restored)` + `checkNoRematch(expected,restored)`，并显式验证部分成交 Maker、FILLED Taker、Trade、幂等元数据、WAL 字节未变化。
- **B4/B5**：`replayWALReferenceForTest` 只通过 `wal.Open/ReadAll` + `domain.StateStore.ApplyBatch` 重放 WAL 批次构造参考 StateStore；`assertStateGraph`、`assertStateEqual(reference,restored)`、`assertNoRematch(reference,restored)` 验证完整状态；另行显式校验 maker/taker/Trade/游标/幂等索引与 WAL `TradeExecuted` 事件数。
- **B6**：WAL 读取 8 批次序列与命令序号 1..8 连续；`assertStateGraph`、`assertStateEqual(reference,restored)`、`assertNoRematch(reference,restored)`；显式逐订单字段、两笔 Trade 字段、全部游标、订单簿档位价格顺序及同档位 FIFO `[3,4]`。
- **B7**：关闭后 WAL 8 批次验证完整且序列/命令序号 1..8；重启后 `assertStateGraph`、`assertStateEqual(reference,restored)`、`assertNoRematch(reference,restored)`；全部 8 个订单及 8 个幂等键映射验证；取消等待命令的回复与状态均已验证执行。
- 所有期望对比均包含 **MarketSpecs、订单全部字段、`Order.Limit` 与 `Limit.Orders` 同一指针、AskLimits/BidLimits 与价格顺序、Limit FIFO/TotalVolume、Trade 全字段、FilledSize 与 Trade Ledger 汇总、全部 ID/序号游标、IdempotencyIndex 完整元数据**；断言助手不依赖 `ValidateInvariants`。

---

## 6. WAL 尾部半写与 fsync 失败的边界说明

### 6.1 尾部半写（B2）

- 实际写入位置：真实 `wal.log` 尾部，分别写入完整合法记录的前 16 字节帧头（< 32B 头部）与完整帧头 + 一半 Payload（payloadLen 校验显示不足一条完整记录）；未调用 fsync、未 close 即被 SIGKILL。
- 重启行为：`wal.Open` 全量校验前序完整记录，识别尾部为不完整记录（有效帧头前缀/不完整 Payload）后截断到上一完整记录末尾，返回最后完整 WALSequence；部分半写 EventBatch 从未进入 Replay 和 StateStore；此前完整提交的历史（挂单、部分成交、Trade）保持不变；文件字节恢复为原完整前缀，后续 Append 从下一序号继续。

### 6.2 fsync 失败（B3）

- 实际行为边界：`wal.Append` 在 `writeAll` 之后调用 `syncFn`；fsync 返回错误时，文件可能已经包含完整或部分记录字节，不能假设“fsync 失败则磁盘一定无数据”，也不能在 Engine 存活进程内把未确认 Append 当作已提交事实。
- B3 注入：Engine WAL 接口层返回包装 `wal.ErrSyncFailed`，但真实 WAL 文件已写入完整合法记录字节。Engine 进入永久 fail-stop，不执行 ApplyBatch、不发布 StateStore、后续写命令拒绝、GET /book 仍读取最后已发布旧状态；失败幂等 Key 不存在于已发布状态。
- 重启判定：启动时完全依据真实 WAL 文件字节状态：本例完整记录合法，`wal.Open` 校验并 Replay，恢复出该记录恰好一次（订单/Trade/幂等索引），且 WAL 字节未被重写；若 fsync 失败时磁盘无记录（WAL 层既有 `TestAppendFailureMakesInstanceUnusable/fsync_failure` 与 Engine 既有 `TestFailStopOnWALFsyncError` 覆盖的边界），重启则无该记录；若尾部只留下半写字节，则按 §6.1 截断。测试未预设 fsync 失败一定无数据。
- 恢复安全原则：fsync 失败后 Engine 不继续接收写命令；是否恢复该记录不由旧进程内存状态决定，而由重启时磁盘实际完整 WAL 记录决定。

---

## 7. 未覆盖场景及风险

1. **Snapshot 组合恢复（阶段 C）**：本阶段未测试 Snapshot 与 WAL 组合（Snapshot 各阶段崩溃、Snapshot+WAL 边界、Snapshot 损坏恢复、尾部半写与旧 Snapshot 组合等），留待阶段 C。
2. **HTTP 客户端不确定结果完整测试（阶段 D）**：未实施 WAL 已提交后 HTTP 响应未返回时真实 HTTP 服务崩溃 + 同 Idempotency Key 重试完整流程；B7 仅覆盖 Engine 层 `context.Canceled` Wait 不推断未执行与优雅关闭排空；B3 不包含 HTTP 重试。留待阶段 D。
3. **精确内核写入中断窗口**：B2 通过真实 WAL 编码器生成完整记录并写前缀到真实文件，然后真实 SIGKILL，覆盖磁盘半写形态；未模拟内核 `write(2)` 执行中途被信号/掉电打断的指令级微秒窗口（测试中前缀写入完整返回后再阻塞/SIGKILL）。该微秒级窗口以等价磁盘字节状态验证，真实内核中断标记为 UNKNOWN。
4. **真实 fsync 硬件/设备错误**：B3 通过 Engine WAL 接口层确定性注入 `wal.ErrSyncFailed` 并写完整字节，未触发真实磁盘/内核 I/O error；底层 WAL 包已有 `syncFn` 注入测试，硬件错误本身无法稳定复现。
5. **B2/B6 仅 Unix 平台运行**：复用阶段 A build tags（`linux || darwin || freebsd || netbsd || openbsd || dragonfly`）；非 Unix 平台 `crash_helper_other_test.go` 显式 Skip，B2/B6 在该平台不编译不运行，不会伪通过；跨平台需留意。
6. **B1/B3 初始状态仅 ETH 默认市场**：B2/B4/B5/B6/B7 亦基于默认 ETH；多市场 WAL-only 崩溃恢复未在本阶段新增（Snapshot 阶段已有 ETH/BTC 完整状态恢复）。
7. **B2 使用外部 O_APPEND 直写模拟 WAL Append 半写**：为复用 Engine 崩溃 helper 且不修改生产代码，B2 未调用 `wal.WAL.writeFn` 内部钩子（跨包不可访问），而是通过真实 WAL 编码器得到完整记录后向真实 `wal.log` 写入前缀；真实 `wal.WAL` 的 partial write + 尾部截断已有 `wal/wal_test.go` 覆盖，两者结合验证 Engine 重启恢复同一磁盘形态。若需 WAL 内部 `writeFn` 真实半写并 SIGKILL 穿透 Engine，需额外跨包测试辅助设计，当前未实施。
8. **B7 并发顺序非固定**：B7 并发 Enqueue 的 8 条命令本身逻辑无顺序依赖（各自唯一 keyed 订单），因此不硬编码各命令的 OrderID 对应关系，而以 WAL-only reference 精确对比最终恢复状态并逐个 key 校验幂等映射；FIFO 顺序专门由 B6 顺序提交验证。

---

## 8. 修改文件清单和 Git 状态

### 新增

| 文件 | 说明 |
|---|---|
| `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_6_B_WAL_CRASH_RECOVERY_V1.md` | 本报告 |

### 修改

| 文件 | 说明 |
|---|---|
| `engine/execution_test.go` | 新增 `encodeWALRecordForBatchForTest` 测试辅助；新增 `TestStage236B1WALAppendFailureBeforeWrite`、`TestStage236B3WALFsyncFailureWithCompleteRecordOnDisk`、`TestStage236B7PersistentWALCloseDrainsQueuedCommands` |
| `engine/persistence_test.go` | 新增 `replayWALReferenceForTest`（仅 WAL+`ApplyBatch` 事件参考状态，不经过 Engine 恢复/不撮合） |
| `engine/crash_helper_unix_test.go` | 新增 crash points `wal_partial_header_write`、`wal_partial_payload_write`、`after_committed_commands`；`crashTrigger` 支持 `cancel` 与命令列表 `Triggers`；新增 `TestStage236B2WALPartialWriteRealCrashRecovery`、`TestStage236B6MultiBatchWALCrashRecovery`；增强 B4/B5 既有测试使用 WAL-only reference + `checkStateGraph`/`checkStateEqual`/`checkNoRematch` |

**未修改**：`domain/`、`orderbook/`、`wal/` 生产代码、`engine/` 生产代码、`main.go`、`server.go`、WAL 帧格式、Snapshot 格式、HTTP API、`go.mod`、`go.sum`、阶段 A 的 `state_assert_test.go` / `crash_helper_other_test.go`（未改其内容）；未引入第三方依赖；未发现需要修改的生产缺陷。

### Git 状态

```
## dev...origin/dev [ahead 2]
 M CHANGELOG.md
 M engine/engine.go
 M main.go
?? docs/
?? domain/
?? engine/crash_helper_other_test.go
?? engine/crash_helper_unix_test.go
?? engine/execution.go
?? engine/execution_test.go
?? engine/persistence.go
?? engine/persistence_test.go
?? engine/snapshot.go
?? engine/snapshot_test.go
?? engine/stage2_3_2_test.go
?? engine/state_assert_test.go
?? main_stage2_3_2_test.go
?? server.go
?? server_test.go
?? wal/
```
> [迁移注记 2026-12-24] 以上为迁移前真实命令输出原文，保留旧 `docs/` 路径；旧→新路径映射见 `.project-execution/stages/2026-12-24_document-migration/design/STAGE3-7_DESIGN_DOCUMENT_MIGRATION.md` §3.2 与 `DM-06`。

- 已跟踪文件 `CHANGELOG.md`、`engine/engine.go`、`main.go` 的 `M` 状态及既有未跟踪目录/文件为阶段 2.3.2—2.3.5/A 基线；本阶段仅修改上表 3 个测试文件并新增本报告（`docs/STAGE2_3_6_B_IMPLEMENTATION_REPORT.md`）。
- 生产代码及配置零修改；未提交、未推送、未部署；未进入阶段 C，等待审核。


---

## 文档整理后的阶段定位

B 阶段证明范围限于报告列出的 WAL 故障注入和子进程崩溃恢复场景。SIGKILL 不等于 OS/内核崩溃或真实断电；Snapshot 持久化边界由 C 阶段另行验证。

**证据边界：**本节仅为跨文档导航，不增加新的测试结果，不改变原报告记录的 Commit、测试命令、执行环境或历史 Git 状态。真实断电、OS/内核崩溃和硬件缓存丢失不得从 SIGKILL 测试外推。
