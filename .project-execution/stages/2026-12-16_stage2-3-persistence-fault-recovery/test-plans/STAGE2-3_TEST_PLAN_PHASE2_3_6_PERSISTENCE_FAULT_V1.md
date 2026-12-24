> **文档控制（Stage 2 文档整理副本）**  
> - 文档类型：Stage 2.3.6 总体测试计划。  
> - 证据边界：早期总体测试规划；后续 A/B/C 专项计划及实施证据优先用于判断最终覆盖情况。  
> - 结果口径：测试计划定义预期，不构成测试已通过的证据；测试结果必须以对应实施报告的实际执行记录为准。  
> - 故障分类：PASS / FAIL / UNKNOWN / NOT COVERED 必须分别使用；SIGKILL 不等于 OS 崩溃或真实断电；Rename 成功不证明目录项已持久化。  
> - 权威关系：后续专项计划与实施报告用于补充或修订早期计划；Stage 3 冻结文档定义当前 Stage 3 约束，不追溯改写 Stage 2 历史记录。  
> - 阶段流转说明：文中“等待审核/不进入下一步骤”等表述仅记录该报告编写时的历史节点，不代表当前仍停留在该阶段；后续推进状态以文末跨文档定位及后续实施/审查报告为准。  


---

# crypt-exchange 阶段二 · 步骤 2.3.6 实施计划：持久化故障注入与最终一致性验收

> 日期：2026-12-17  
> 当前阶段状态：仅调查、审计与测试设计；**未修改任何生产代码、现有测试、API 或配置**。本阶段唯一新增文件为本计划文档。  
> 范围边界：不实现 WAL 轮转、不实现自动 Snapshot 调度、不删除历史 WAL、不修改领域事件语义、不修改 HTTP API；不提交、不推送、不部署；不进入后续阶段代码实施。

---

## 1. 阶段目标和范围

### 1.1 目标

对当前 `Engine + WAL + Snapshot` 持久化链路进行系统性故障注入与重启恢复验证，证明在以下边界下交易状态能够确定性恢复：

1. **WAL 持久化边界**：区分“尚未持久化”“WAL 已持久化但内存未发布”“WAL 已持久化且内存已发布”“客户端不确定但系统已提交”。
2. **Snapshot 与 WAL 组合恢复**：覆盖 Snapshot 创建前后、临时文件阶段、rename 前后、Snapshot 与 WAL 边界异常、损坏与尾部半写、恢复后继续交易。
3. **交易一致性**：验证订单、订单簿（档位/索引/Limit 指针/TotalVolume）、Trade Ledger、全部 ID/序号游标及幂等索引，且确认恢复路径只通过 `ApplyBatch` 重放历史事件，**不重新运行撮合算法**。
4. **故障恢复与 fail-stop**：验证持久化故障后的 fail-stop、安全查询、排空关闭以及从持久化事实重启恢复。
5. **幂等与客户端不确定结果**：模拟 WAL 已提交但 HTTP 响应未返回时进程退出，验证相同 Idempotency Key 重试返回原始结果且不重复下单/成交，不同 RequestHash 冲突。
6. **故障注入确定性**：所有故障注入使用可控钩子、屏障、子进程退出或人工构造的磁盘字节场景，不依赖随机 sleep 或偶然磁盘故障。

### 1.2 本阶段验收方式

- 当前只产出本测试计划文档；不实施测试代码。
- 后续实施阶段必须以真实临时目录、真实 WAL 文件、真实 Snapshot 文件和真实重启/子进程崩溃验证**重启后的 StateStore**，不能只断言 API 返回值或订单数量。
- 明确区分：
  - **业务拒绝**（参数非法、未知市场、精度错误、撤单不存在、幂等冲突等）：不写 WAL、不 fail-stop；
  - **持久化/内部故障**（WAL 写/fsync 失败、ApplyBatch 失败、panic、恢复不变量失败等）：fail-stop 或启动失败；
  - **真实进程崩溃**（无 defer/无 Close、由 SIGKILL 触发）：必须由独立子进程模拟，不能等同于函数返回 error 或调用 `Close()`；
  - **普通函数返回错误**：进程仍存活并完成清理/排空/关闭。
- 对当前无法真实模拟的故障（如硬件掉电导致未 fsync 的目录项丢失、真实 ENOSPC/内核 I/O error），在计划中明确标记为 UNKNOWN/需替代验证，不伪造结论。

---

## 2. 当前持久化架构及 Mermaid 架构图

### 2.1 当前架构要点

| 组件 | 当前实现 | 关键代码 |
|---|---|---|
| HTTP 入口 | Echo 路由 `POST /order`、`DELETE /order/:id`、`GET /book/:market`；Handler 解析请求后调用 `Exchange.engine.Submit(ctx, cmd)`，成功返回后写 HTTP 响应 | `main.go`、`server.go` |
| Engine | 单 goroutine 消费 `Command` 队列；所有写命令串行执行；`StateStore` 以 `atomic.Pointer` 发布；`GET /book` 只读不写 WAL | `engine/engine.go` |
| 写事务 | `executePlaceOrder`/`executeCancelOrder` 构造候选 `EventBatch`（分配候选 ID/序号）→ `commitBatch`：候选校验 → WAL `Append`（完整写入 + fsync）→ `ApplyBatch` → `atomic.Pointer.Store(next)` → 返回 Reply | `engine/execution.go:220` |
| WAL | 独立包：32B 大端帧头 + JSON EventBatch payload + CRC32；`Open` 获取独占 flock 并全量扫描校验/尾部半写截断；`Append` 失败后实例进入不可写状态；`ReadFrom(startSeq)` 全量校验后过滤返回 `WALSequence >= startSeq` | `wal/wal.go`、`wal/codec.go`、`wal/lock_unix.go` |
| Snapshot | 固定路径 `<absWalPath>.snapshot`；16B 文件头（Magic `"CXSN"` + Version + SchemaVersion + Flags + PayloadLength + CRC32）+ JSON 完整状态；`SaveSnapshot` 在 `snapshotMu` 内捕获不可变 StateStore 并原子保存；`loadSnapshot` 严格校验并调用 `ValidateInvariants` | `engine/snapshot.go` |
| 启动恢复 | `OpenEngine` 先 `wal.Open` 取得锁并校验 WAL；检查 Snapshot：缺失则空 StateStore；存在则严格加载、校验市场规格与 `LastAppliedWALSequence <= WAL 最新序号`；从 `snapshotSeq+1` 调用 `ReadFrom` 逐条 `ApplyBatch`；全部成功才发布 StateStore 并启动 goroutine | `engine/persistence.go:43,98,118` |
| fail-stop | WAL Append/fsync 失败、WAL 成功后 ApplyBatch 失败、序号/状态不一致、内部 panic 进入永久 fail-stop；拒绝后续写命令，不再分配 ID/序号，允许 GET /book 读取最后已发布状态 | `engine/persistence.go:183`、`engine/engine.go:255` |
| 关闭 | `serveListener` 先 `srv.Shutdown`（停止新请求并等待在途请求）→ `Exchange.CloseWithError` → Engine 排空命令队列 → `WAL.Close`；错误合并返回；`CloseWithError` 幂等 | `server.go:59`、`engine/engine.go:222,372` |

### 2.2 架构图（Mermaid）

```mermaid
flowchart TD
    CLIENT["客户端 / HTTP"] --> HANDLER["HTTP Handlers<br/>POST /order, DELETE /order/:id, GET /book/:market"]
    HANDLER --> EXCH["Exchange<br/>NewExchangeWithWAL"]
    EXCH --> ENG["Engine 单写者 goroutine<br/>Command 队列串行执行"]
    ENG --> QUERY["GET /book<br/>读取 atomic 已发布 StateStore"]
    ENG --> PLAN["写命令规划<br/>候选 EventBatch / ID / 序号"]
    PLAN --> COMMIT["commitBatch<br/>校验 -> WAL.Append(write+fsync) -> ApplyBatch -> atomic Store"]
    COMMIT --> WAL["WAL 包<br/>wal.Open / Append / ReadFrom / Close"]
    WAL --> WALFILE[("wal.log<br/>32B 大端头 + JSON EventBatch + CRC32")]
    COMMIT --> APPLY["domain.StateStore.ApplyBatch<br/>克隆 + 校验 + 返回 next"]
    APPLY --> PUBLISH["atomic.Pointer Store<br/>不可变已发布状态"]
    PUBLISH --> QUERY
    ENG --> SNAP["Engine.SaveSnapshot()<br/>snapshotMu 内捕获不可变 StateStore"]
    SNAP --> TEMP["同目录临时文件 .tmp-*<br/>writeFull -> fsync -> close"]
    TEMP --> RENAME["原子 rename 替换正式 Snapshot"]
    RENAME --> DIRSYNC["父目录 fsync"]
    DIRSYNC --> SNAPFILE[("wal.log.snapshot<br/>16B 头 + JSON 完整状态 + CRC32")]
    START["启动: OpenEngine(path)"] --> OPENWAL["wal.Open(path)<br/>独占锁 + 全量 WAL 帧/CRC/序号扫描"]
    OPENWAL --> LOADSNAP["loadStartupState<br/>加载/校验 Snapshot（或缺失空状态）"]
    LOADSNAP --> REPLAY["replayWALFrom<br/>ReadFrom(snapshotSeq+1) + 逐条 ApplyBatch"]
    REPLAY --> PUBLISH
    REPLAY -->|"读取/Apply/不变量失败"| STARTFAIL["关闭 WAL 释放锁<br/>返回错误, Engine 不 Ready"]
    LOADSNAP -->|"Snapshot 损坏/边界错误"| STARTFAIL
    WALFILE --> OPENWAL
    SNAPFILE --> LOADSNAP
    COMMIT -->|"Append/Apply/内部错误"| FAILSTOP["fail-stop<br/>记录 ErrEngineFailed"]
    FAILSTOP --> REJECT["拒绝后续写命令与 GET 安全查询"]
```

---

## 3. WAL / Snapshot 故障边界 Mermaid 时序图

### 3.1 写事务与崩溃边界时序图

```mermaid
sequenceDiagram
    participant C as 客户端
    participant H as HTTP Handler
    participant E as Engine goroutine
    participant W as WAL (wal.log)
    participant S as 已发布 StateStore
    note over C,H: 边界 T0: 请求已到达/已入队，尚未完成 WAL fsync
    C->>H: POST /order (Idempotency-Key)
    H->>E: Submit(cmd)
    E->>E: 规划候选 EventBatch (未修改已发布 StateStore)
    E->>W: Append(batch): 编码帧头+payload
    alt 写入/fsync 失败
        W-->>E: error (ErrWriteFailed/ErrSyncFailed)
        E->>E: fail-stop, 不 Apply, 不 Store
        E-->>H: fail-stop error (HTTP 500)
        H-->>C: 错误响应
        note over W,S: 持久化事实: 未提交 (尾部可能半写, 下次 Open 截断)
    else WAL Append + fsync 成功
        W-->>E: nil (边界 T1: WAL 已持久化, 内存 StateStore 尚未更新)
        E->>E: ApplyBatch(old state, batch) -> next (边界 T2: 内存 next 完成, 尚未 Store)
        alt ApplyBatch 失败 / panic
            E->>E: fail-stop, 不 Store
            E-->>H: fail-stop error (HTTP 500)
            H-->>C: 错误响应
            note over W,S: 持久化事实: WAL 已提交, 内存未发布; 崩溃/重启后 Replay 会提交
        else ApplyBatch 成功
            E->>S: atomic.Pointer.Store(next) (边界 T3: 已发布已提交)
            E-->>H: Reply (边界 T4: 构造回复, 尚未写 HTTP 响应)
            H-->>C: HTTP 200 响应
            note over C,E: 若在 T3 与 HTTP 响应之间崩溃: 客户端不知道结果但系统已提交, 用同 Key 重试应返回原结果
        end
    end
```

### 3.2 Snapshot 与 WAL 联合故障边界时序图

```mermaid
sequenceDiagram
    participant E as Engine (写入 goroutine)
    participant S as SaveSnapshot (调用方/独立 goroutine)
    participant D as 同目录文件系统
    participant W as WAL
    participant R as 重启 OpenEngine

    E->>E: 写命令提交 WAL seq S, 发布 StateStore@S
    S->>S: snapshotMu.Lock(); atomic.Load(state@S); 保存边界 S
    S->>D: CreateTemp(wal.log.snapshot.tmp-*)
    S->>D: writeFull(记录字节)
    note over D: 崩溃点 S1: 临时文件部分/完整但未 rename<br/>旧正式 Snapshot 不变, 残留 .tmp-* 应被启动忽略
    S->>D: fsync(temp)
    note over D: 崩溃点 S2: 临时文件 fsync 后未 close/rename<br/>正式 Snapshot 仍为旧版本或缺失
    S->>D: close(temp)
    S->>D: rename(temp, wal.log.snapshot)
    note over D: 崩溃点 S3: rename 后、父目录 fsync 前<br/>正式 Snapshot 可能是新版本(若目录项持久); WAL 保留全部 S+1..N 仍可补齐
    S->>D: fsync(parent dir)
    note over D: 崩溃点 S4: 全部完成, Snapshot 文件为 StateStore@S
    E->>W: 并发/后续写命令追加 WAL S+1..N (与 Snapshot 保存不冲突)
    S-->>S: 返回 nil 或明确错误
    R->>W: wal.Open: 独占锁 + 全量校验 1..N
    R->>D: 检查/加载 wal.log.snapshot (若存在)
    alt Snapshot 缺失
        R->>W: ReadFrom(1) -> ApplyBatch 全量 Replay
    else Snapshot 合法且 LastAppliedWALSequence = S
        R->>W: ReadFrom(S+1) -> ApplyBatch 尾部 Replay
    else Snapshot 损坏/序号超过 WAL/边界断裂
        R-->>R: 关闭 WAL 释放锁, 返回明确错误, 不 Ready
    end
    R->>R: ValidateInvariants 全部通过后发布 StateStore 并 Ready
```

### 3.3 边界状态分类（必须逐一验证）

| 边界 | WAL 状态 | 内存 StateStore | 存活进程对外行为 | 崩溃后重启恢复依据 | 客户端可见结果 |
|---|---|---|---|---|---|
| T0 写入前/部分写失败 | 无完整记录或尾部半写 | 旧状态 | fail-stop/拒绝，无成功响应 | `wal.Open` 截断尾部半写到上一完整记录，恢复旧状态 | 无提交 / 失败 |
| T1 WAL fsync 成功、Apply 前崩溃 | 记录 seq=S 完整持久化 | 旧状态（未发布） | 若进程存活进入 fail-stop；若崩溃无回复 | 从 WAL Replay seq=S，得到新状态 | 客户端不知道结果；系统重启后已提交 |
| T2 ApplyBatch 成功、Store 前崩溃 | 记录 seq=S 持久化 | `next` 局部不可见（未 Store） | 未发布；若函数返回错误则 fail-stop | Replay seq=S 得到新状态 | 同 T1（系统已提交） |
| T3 Store 成功、Reply/HTTP 响应前崩溃 | 记录 seq=S 持久化 | 新状态已发布 | 本进程已可见；若进程崩溃则丢失内存运行态 | Snapshot + WAL Replay 得到新状态 | 客户端不确定；幂等 Key 重试返回原结果 |
| T4 HTTP 成功响应返回 | 记录 seq=S 持久化 | 新状态已发布 | 正常 | 重启恢复同一状态 | 成功 |
| 业务拒绝 | 不新增 WAL | 旧状态 | 返回业务错误，Engine 继续健康 | 无新事实可恢复 | 业务失败（不触发 fail-stop） |

---

## 4. 故障注入测试矩阵

约定：当前“覆盖”列标记现有测试对场景的实际覆盖程度：`COVERED`（已有测试可证明）、`PARTIAL`（已有相邻/边界测试但缺少阶段目标场景）、`GAP`（无直接测试）。后续实施阶段对 `GAP`/`PARTIAL` 按本计划补齐。

### 4.1 WAL 持久化边界

| ID | 场景 / 故障注入点 | 前置条件 | 确定性注入方式 | 预期结果 | 验证方式 | 当前覆盖 |
|---|---|---|---|---|---|---|
| W1 | WAL Append 写入前失败（无字节写入） | 已有持久化初始订单；Engine 健康 | `faultWAL.appendFn` 返回 `wal.ErrWriteFailed`（不调用底层 `Append`），或 `wal.WAL.writeFn` 返回 `0, error` | fail-stop；不 Apply、不 Store；状态=fail-stop 前；WAL 记录数不变；不消耗 ID/序号 | 重启 `OpenEngine` 校验状态/WAL 无新记录；后续命令返回 `ErrEngineFailed` | `COVERED`：`TestFailStopOnWALAppendError`、`TestAppendFailureMakesInstanceUnusable/write_failure` |
| W2 | WAL 部分写入失败（截断帧/部分 payload 落盘） | 已有完整 WAL 记录 seq=S；Engine 健康 | `wal` 包 `writeFn` 写一半后返回错误；或对真实 WAL 追加不完整尾部字节 | WAL 实例 unusable；Engine fail-stop；磁盘存在半写尾部；重启截断半写并保持旧完整记录 | 关闭后 `OpenEngine` 恢复 seq=S 后状态；`TailTruncatedBytes()>0`；随后新命令复用 S+1 | `PARTIAL`：`wal/wal_test.go` `partial_write_failure_recovers_tail` 覆盖 WAL 层；`engine` 层仅通过 `faultWAL` 返回错误（未真实半写后 Engine fail-stop+重启）；**GAP：Snapshot+WAL 尾部半写联合恢复** |
| W3 | WAL `fsync` 失败 | 已有持久化初始记录；Engine 健康 | `faultWAL.appendFn` 返回包装 `wal.ErrSyncFailed`；或 `wal` 层 `syncFn` 返回错误 | append 返回错误→fail-stop；不 Apply/Store；序列不推进；文件可能已有完整帧但实例不可继续写；重启按完整 WAL/尾部规则恢复 | 断言错误链含 `ErrEngineFailed/ErrInternalState/wal.ErrSyncFailed`；状态不变；后续写拒绝；重启 StateStore 与 WAL 一致 | `COVERED`（Engine 边界与 WAL 层）：`TestFailStopOnWALFsyncError`、`TestAppendFailureMakesInstanceUnusable/fsync_failure` |
| W4 | WAL Append 成功后、ApplyBatch 前进程崩溃 | 已有 WAL seq<S；目标写命令 WAL seq=S | 子进程测试：在 `applyFn` 内先写 marker 确认 WAL `LastWALSequence()==S`，随后 `SIGKILL` 自杀（不执行 Close/不发布状态）；父进程等待子进程退出 | WAL 完整含 seq=S；子进程内存未发布；父进程重启 `OpenEngine` 重放 seq=S 得到新订单/成交；ID/序号连续；无重复事件 | 重启真实 StateStore：`ValidateInvariants`+显式订单/Trade/游标断言；WAL 记录数=S；锁已由 OS 释放且可重新打开 | `PARTIAL`：`TestFailStopOnApplyBatchFailureAfterWAL` 用错误返回+Close 重启验证同类持久化事实，但非真实进程崩溃；**GAP：真实 SIGKILL 子进程测试** |
| W5 | ApplyBatch 失败（WAL 成功） | WAL 可写；注入位于 Apply | `eng.applyFn` 返回注入错误（不发布）；或真实溢出批次 | 永久 fail-stop；不 Store；WAL 保留 seq=S；后续写拒绝；启动重放合法记录可恢复；确定性非法记录导致启动失败（按设计） | 断言状态不变/失败标志/后续拒绝；重启验证合法批次恢复或非法批次启动失败；区分业务拒绝错误链 | `COVERED`：`TestFailStopOnApplyBatchFailureAfterWAL`、`TestStage232ApplyBatchFailureIsInternalAndDoesNotPublish`、`TestHTTPPersistenceFailureReturns500AndFailStops` |
| W6 | StateStore 发布前发生故障（模拟 Apply 完成但未 Store / panic） | WAL 已成功追加 seq=S；有/无旧状态 | 子进程 + `applyFn`：在 hook 内调用真实 `state.ApplyBatch` 得到 next（验证成功）后写 marker 并 `SIGKILL`（不返回/不 Store）；或在 Apply 内 panic 验证 fail-stop | 进程崩溃时：WAL 有 S，内存运行态丢失；重启从 WAL 重放 S，得到与 next 等价状态；若仅 panic 未崩溃：fail-stop、已发布状态不变、后续写拒绝 | 父进程重启后比较 StateStore 与预期 next（含订单/订单簿/Trade/游标/幂等）；验证不重新撮合；验证无半发布 | `PARTIAL`：`TestInternalPanicFailStopsAndIsNotBusinessError` 覆盖 panic fail-stop；`TestFailStopOnApplyBatchFailureAfterWAL` 未真正完成 Apply 后崩溃；**GAP：子进程 SIGKILL 精确崩溃于 Apply 后/Store 前** |
| W7 | StateStore 发布后、HTTP 响应返回前进程退出（客户端不确定结果） | 真实 WAL 文件；HTTP Handler 通过 `Exchange` 执行写命令；请求带 Idempotency Key | 方案 A（无需生产代码改动）：`main` 包测试子进程使用自定义 `http.ResponseWriter`（`Write` 内写 marker 后 `SIGKILL`），使 Handler 已完成 `Submit`（WAL+Apply+Store）但响应字节未送达客户端；方案 B：若需完整网络栈，添加最小测试中间件/hook 后子进程 kill | 子进程死后重启：StateStore 已含提交（订单/成交/游标）；同 Key 同 Hash HTTP 重试返回原成功响应且不新增订单/Trade/WAL；同 Key 不同 Hash 返回冲突 400 | 父进程重启后通过真实 HTTP 重放请求并读取响应；验证 `StateStore`、WAL 记录字节/数量、幂等索引、HTTP 状态码/响应体 | `PARTIAL`：`TestEngineClientCancelDoesNotAbortEnqueuedCommand` 验证 ctx 取消后命令仍执行；`TestHTTPPersistenceAndIdempotencyAcrossRestart` 覆盖优雅关闭后幂等重试；**GAP：WAL/Store 成功但 HTTP 响应未返回的进程崩溃模拟** |
| W8 | WAL 中间记录损坏（CRC/帧头/Payload/序号断裂） | 已有 ≥2 条 WAL 记录；位于 Snapshot 前/后均可 | 确定性改写真实 WAL 原始字节（保留/破坏 CRC、Magic、PayloadLength、WALSequence） | Open/ReadFrom 返回明确错误，不跳过损坏记录；Engine 启动失败不 Ready；WAL 锁释放 | `errors.Is` 校验 `wal.ErrCRCMismatch/ErrInvalidMagic/ErrSequenceGap/ErrInvalidPayload` 等；文件未被错误截断；再次 `wal.Open` 不返回 `ErrLocked` | `COVERED`：`TestOpenEngineRejectsCorruptedWALAndReleasesLock`、`TestOpenEngineRejectsSequenceGapAndReplayFailure`、`wal` `TestOpenRejectsCorruptedRecords`、`TestReadFromValidatesWholeWALBeforeStartSequence`、`TestSnapshotWALBoundaryFailures` |
| W9 | WAL 尾部半写恢复 | 完整 WAL seq=1..N + 尾部部分帧头/payload | 在真实 WAL 尾部追加 1B、31B 帧头、缺最后 1B payload 等人工字节；或在子进程写入部分字节后崩溃（WAL 包 `writeFn` 钩子） | `wal.Open` 仅截断已确认尾部半写，保留 1..N；Engine 重放恢复状态并可从 N+1 继续写 | 磁盘文件大小精确等于最后完整记录末尾；恢复批量内容一致；`TailTruncatedBytes`；后续 Append 序号 N+1 | `PARTIAL`：`wal` `TestOpenRecoversPartialTailHeaderAndPayload` 与 `TestAppendFailureMakesInstanceUnusable/partial_write_failure_recovers_tail` 覆盖 WAL 层；**GAP：Engine（含 Snapshot 组合）启动时尾部半写恢复后继续交易** |
| W10 | Engine 关闭排空已入队命令 | 队列中有多条待执行写命令（含真实 WAL 持久路径） | 并发 `Enqueue` 后 `CloseWithError`；命令使用持久 WAL 文件 | Close 等待排空；所有已入队命令完成并 WAL 持久；关闭后新命令 `ErrEngineClosed`；重启后状态包含全部排空命令 | 断言所有 reply 非错误；重启恢复 StateStore 与关闭前一致；WAL 记录连续且无丢失；`CloseWithError` 返回 nil/合并关闭错误 | `PARTIAL`：`TestStage232CloseDrainsEventBatches` 使用 `engine.NewEngine()` 临时 WAL，未验证关闭后重启；**GAP：真实持久 WAL + Snapshot 场景排空重启验证** |

### 4.2 Snapshot 与 WAL 组合故障

| ID | 场景 / 故障注入点 | 前置条件 | 确定性注入方式 | 预期结果 | 验证方式 | 当前覆盖 |
|---|---|---|---|---|---|---|
| S1 | Snapshot 保存前后崩溃（旧 Snapshot 保留 / 新 Snapshot 尚未创建） | 已有一份有效旧 Snapshot（或从未 Snapshot）；WAL 持续保留 | 在 `SaveSnapshot` 调用前 `SIGKILL` 子进程；或未执行 SaveSnapshot 重启 | 旧 Snapshot（或缺失）+ 全量/尾部 WAL Replay 恢复出当前真实 StateStore；无数据丢失 | 重启后 StateStore 与崩溃前 WAL 推导状态 DeepEqual+`ValidateInvariants`；无 Snapshot 时不当作损坏 | `COVERED`（无崩溃语义）：`TestSnapshotMissingFullReplay`、`TestSnapshotAppendWALAfterSnapshotAndRestart`；**GAP：子进程崩溃于保存前** |
| S2 | Snapshot 临时文件写入期间崩溃 | 已保存旧 Snapshot；开启新写事务或并发写；Snapshot 捕获旧/新不同 seq | 子进程内使用 `snapshotHooks.writeFile` 写入部分数据并写 marker 后 `SIGKILL`；父进程不清理临时文件直接重启 | 旧正式 Snapshot 完整不变；残留 `.tmp-*` 被启动安全忽略；加载旧 Snapshot + WAL 尾部 Replay 得到最新 StateStore | 重启成功；StateStore 与崩溃前 WAL 事实一致；旧 Snapshot 字节不变；临时文件不导致错误 | `PARTIAL`：`TestSnapshotSaveFailureAtomicityAndCleanup/temp_write_failure,temp_short_write_failure` 覆盖函数错误返回与清理；**GAP：崩溃残留 `.tmp-*` + 旧 Snapshot 启动忽略/恢复测试** |
| S3 | Snapshot 临时文件 fsync/close 后、rename 前崩溃 | 旧 Snapshot 存在；临时文件完整写入并 fsync/close | 子进程使用 `snapshotHooks.rename` 在 rename 前写 marker 后 `SIGKILL`（或 `closeFile` 后 kill） | 旧正式 Snapshot 不变；临时文件可能残留但启动忽略；重启通过旧 Snapshot+WAL 恢复最新状态 | 重启 StateStore 与 WAL 推导一致；旧 Snapshot 字节/seq 不变；无错误 | `PARTIAL`：现有 `fsync_failure/close_failure/rename_failure` 验证错误路径旧 Snapshot 不变；**GAP：真实子进程崩溃在 rename 前** |
| S4 | Snapshot rename 成功后、父目录 fsync 前崩溃 | 旧 Snapshot 存在或缺失；WAL 完整保留 | 子进程使用 `snapshotHooks.syncDir` 在真正 fsync 前写 marker 后 `SIGKILL`；或在测试中分别构造 rename 已发生/未发生的磁盘文件状态 | 正式 Snapshot 可能为新版本（rename 在内存/目录项已生效）或旧版本（崩溃丢失 rename）；**两种状态下重启都必须通过 Snapshot+WAL 得到同一最新 StateStore**；若旧版本存在则 WAL 补齐；若缺失则全量 WAL Replay | 重启分别验证：新 Snapshot 路径与旧/缺失 Snapshot 路径都恢复相同 StateStore；报告明确实际文件状态（不声称旧 Snapshot 必然存在） | `PARTIAL`：`TestSnapshotSaveFailureAtomicityAndCleanup/parent_dir_sync_failure` 验证函数返回错误且新 Snapshot 可加载；**GAP：真实子进程崩溃/两种目录状态恢复等价性测试** |
| S5 | Snapshot 保存成功后再追加 WAL 并重启 | Snapshot 边界 seq=S，WAL 追加 S+1..N | 正常 SaveSnapshot 后继续真实写命令（下单/成交/撤单），关闭/重启 | 从 Snapshot@S 加载并仅 Replay S+1..N；最终 StateStore 等于关闭前；Snapshot 文件不被隐式改写 | StateStore DeepEqual+`ValidateInvariants`；重启后继续新命令验证 OrderID/TradeID/PlacementSeq/EventSeq/WALSequence 连续；WAL 记录 seq 1..N+ | `COVERED`：`TestSnapshotAppendWALAfterSnapshotAndRestart`、`TestSnapshotFullStateRestoresOrdersTradesIdempotencyAndMultiMarket` |
| S6 | Snapshot 与 WAL 边界不一致（Snapshot 序号超前 / WAL 后段断裂 / 后段 Apply 失败） | 有效 Snapshot seq=S；篡改/截断 WAL：最后序号 <S、跳号、或后段 payload 语义破坏但帧结构合法 | 原始字节修改（保留/重算 CRC）或删减记录；确定性构造 | 启动失败明确错误（`ErrSnapshotWALSequenceAhead`/`wal.ErrSequenceGap`/Replay Apply error）；Engine 不 Ready；Snapshot 文件不变；WAL 锁释放 | `OpenEngine` 返回错误且 nil Engine；`wal.Open` 再次打开不返回 `ErrLocked`；Snapshot 文件字节未修改 | `COVERED`：`TestSnapshotWALBoundaryFailures`（ahead/gap/replay failure） |
| S7 | Snapshot 损坏、WAL 中间损坏、WAL 尾部半写 | 有效 WAL；Snapshot 存在 | 篡改 Snapshot CRC/Magic/Version/Schema/Length/JSON；篡改 WAL 中间记录；追加 WAL 尾部半写 | Snapshot 损坏→fail-fast 明确错误，不静默空状态/不 Ready；WAL 中间损坏→拒绝启动；WAL 尾部半写→截断尾部后加载 Snapshot+完整记录恢复 | 对应错误 `errors.Is`；文件不被静默覆盖/修改；锁释放；尾部半写重启后 StateStore 与预期一致且可继续写 | `COVERED`（Snapshot 损坏、WAL 中间损坏）；`PARTIAL`（Snapshot+WAL 尾部半写组合需补 Engine 测试） |
| S8 | Snapshot 恢复后继续执行新交易 | 存在有效 Snapshot（含订单、成交、幂等索引）并可加载 | 重启后提交限价/市价/撤单/幂等重试新命令 | 新命令基于恢复游标继续分配，不覆盖已恢复订单/成交；新事件序号/ID 连续；新交易落到正确市场与幂等索引 | 重启后检查既有 StateStore 完整字段；新命令后检查新订单/Trade/游标/订单簿及幂等索引；再次重启一致性保持 | `COVERED`（部分交易）：`TestSnapshotFullState...` 重启后继续限价/市价成交；`TestSnapshotAppendWALAfterSnapshotAndRestart` 继续挂单；**GAP：恢复后撤单+多档位成交+幂等重试组合** |
| S9 | 子进程崩溃 vs Snapshot `Close`/error 返回 | Snapshot 保存中/完成时进程突然终止（不执行 `Close`、不清理 temp） | 子进程 SIGKILL 于各 hook 阶段（S2-S4）；对比进程内 hook 返回 error 测试 | 明确区分：函数返回 error 时进程继续、清理 temp、Engine 未 fail-stop；真实崩溃时 OS 释放 WAL 文件锁、可能遗留 `.tmp-*`、正式 Snapshot 保持旧或新、重启必须忽略 temp 并恢复 | 子进程退出状态/信号断言；重启后检查 WAL 锁可获取、StateStore 一致、旧/新 Snapshot 文件状态与 WAL 记录；不得将崩溃等同于错误返回 | `GAP`（真实崩溃子进程测试）；现有 error 返回路径已覆盖（见 2.3.5 审计报告） |

### 4.3 故障注入的不可真实模拟项与替代验证

| 故障 | 为何不能真实/确定性模拟 | 替代验证方式 | 标记 |
|---|---|---|---|
| 硬件掉电导致 rename 后父目录项未持久化 | 单元测试无法控制磁盘缓存/掉电；Go 文件系统接口无掉电模拟 | 分别构造“旧 Snapshot 仍在 / 新 Snapshot 已生效 / Snapshot 缺失 + 残留 .tmp-*”三种磁盘状态，验证均经由 WAL 恢复同一 StateStore；使用 OS/VM 层故障注入（如 dm-log-writes/dm-flakey）作为可选人工验证 | `UNKNOWN`（真实掉电）；语义由等价磁盘状态测试覆盖 |
| 真实内核 ENOSPC / EIO / 设备 I/O 错误 | 依赖实际磁盘/配额，不可稳定复现 | `snapshotHooks.createTemp/writeFile/syncFile/closeFile/rename/syncDir` 注入对应 `error`；WAL `writeFn/syncFn` 注入错误；断言错误处理/清理/锁释放 | `UNKNOWN`（真实设备错误）；通过可控钩子覆盖错误分支 |
| 进程在 WAL 写入 syscall 中间（内核正在写文件）被 SIGKILL | 无法精确控制内核 syscall 指令中断点且不影响其他测试进程 | WAL 包内 `writeFn` 先真实写部分字节再返回错误，随后关闭/重新 `Open` 验证半写截断；Engine 层使用真实 WAL 文件人工追加相同半写尾部后启动 Engine 验证联合恢复；可选 OS 块设备故障注入 | `UNKNOWN`（精确 syscall 中断）；以半写文件形态等价验证 |
| 进程在 `ApplyBatch` 与 `atomic.Store` 之间的纳秒级窗口崩溃 | 该窗口当前无测试注入钩子；只能通过子进程在 hook 内模拟 | 子进程在 `applyFn` 内先计算 `next`（验证 Apply 成功）后写 marker 并 SIGKILL，模拟“Apply 已完成但未 Store”；如需精确在返回后/Store 前暂停，建议后续仅增加最小测试钩子（需批准），不修改业务逻辑 | `UNKNOWN`（精确原子窗口）；通过子进程 hook 等价验证 |

---

## 5. 交易恢复测试矩阵

所有交易恢复测试必须验证：**真实重启后的 StateStore 完整字段**，包括：`MarketSpecs`、全部 `Orders`、`Orderbooks` 的 `Asks/Bids` 与 `AskLimits/BidLimits`、`Order.Limit` 与 `Limit.Orders` 同一对象引用、`Limit.TotalVolume == Σ RemainingSize`、全部 `Trades`、所有游标（`NextOrderID/NextTradeID/LastPlacementSeq/LastAppliedEventSeq/LastAppliedWALSequence/LastAppliedCommandSequence`）、`IdempotencyIndex` 完整元数据（含 `OriginalResponseSummary/MatchesSummary/RequestHash/ExpiresAt/RetentionPolicy/SchemaVersion`），并调用 `ValidateInvariants()`。不得只检查订单数量或 HTTP 返回值。

| ID | 场景 | 前置条件 | 故障/崩溃点 | 预期恢复状态与验证方式 | 当前覆盖 |
|---|---|---|---|---|---|
| T1 | 单笔限价单挂单与恢复 | 空状态、真实 WAL 文件 | 正常提交后优雅关闭/崩溃退出（T1/T2/T3 边界分别测） | 恢复订单字段（ID/Market/Side/Price/OriginalSize/RemainingSize/Filled/Canceled/Status/Version/PlacementSeq/LastEventSeq）、订单簿 ask/bid 档位与 `Limit.TotalVolume`、`NextOrderID=2`、`NextTradeID=1`、`LastPlacementSeq=1`、WAL/Event/Command 游标=1/2/1；`ValidateInvariants` 通过；Continue 新单接收 ID=2/Placement=2/EventSeq=3..4 | `COVERED`（`TestRestartRestoresBookOrdersTradesAndCursors`、Snapshot 测试） |
| T2 | 单笔市价单成交与恢复 | 已有卖方限价单（真实 WAL） | 提交市价单后正常关闭及 T1/T2/T3 崩溃边界 | 恢复 Trade Ledger（TradeID/Market/TakerOrderID/MakerOrderID/Price/Size/EventSequence/Timestamp/Sides/VersionsBefore/CommandSequence）、Maker 状态/Fill/Remaining/Limit.TotalVolume、Taker FILLED/Limit=nil/Price=0、`NextTradeID=2`、`NextOrderID=3`、订单簿仅剩正确剩余量；幂等索引若带 Key 则完整保留；不重新撮合（事件数与 TradeID 不增加） | `COVERED`（`TestRestartRestoresBookOrdersTradesAndCursors`）；`PARTIAL` 缺子进程崩溃边界 |
| T3 | 多档位、多笔 Trade 的部分成交与恢复 | 同市场多个不同价格档位、每档多个 Maker 订单；市价/限价大单跨多档 | 提交跨多档订单产生多笔 Trade，正常关闭/崩溃重启 | 每个 Maker 的 Filled/Remaining/Version/Status、各档位 `TotalVolume`（等于该档剩余量之和）、Trade Ledger 多条记录 ID 连续、Taker 最终状态（部分成交/全成交）、订单簿档位与映射一致、`NextTradeID`/`LastPlacementSeq`/EventSequence 连续；`ValidateInvariants`；重启后再次查询/追加订单与预期一致 | `PARTIAL`：`TestStage232MarketOrderCrossMultipleMakers` 等验证运行时；`TestRestart...` 仅单档；**GAP：多档多笔成交后重启完整状态验证** |
| T4 | 撤单与恢复 | 多个挂单（不同档位/市场） | 撤单成功后关闭/崩溃重启；含重复撤单/撤不存在 | 被撤订单 `CANCELED`、`CanceledSize=OriginalSize`、`RemainingSize=0`、`Limit=nil`、Version 增加、`LastEventSeq` 更新；订单簿对应档位移除/`TotalVolume` 更新、空档位删除、映射无悬空；其它订单不受影响；游标/ID 连续；`ValidateInvariants` | `COVERED`（`TestRestartRestoresBookOrdersTradesAndCursors` 撤单、业务拒绝测试） |
| T5 | 部分成交后撤单与恢复 | Maker 部分成交后剩余挂单，再撤剩余 | 市价单部分成交 -> 撤单 -> 关闭/崩溃重启 | Maker 状态 `CANCELED`、`FilledSize>0`、`CanceledSize>0`、`Filled+Canceled=OriginalSize`、`RemainingSize=0`、`Limit=nil`、Version/EventSeq 正确；Trade 保留且 Trade 汇总等于 FilledSize；订单簿移除；`ValidationInvariants` 通过；重启后继续交易 ID/序号连续 | `PARTIAL`：`TestStage232CancelPartialAndDuplicate` 等验证运行时；**GAP：部分成交后撤单重启/崩溃恢复完整验证** |
| T6 | 市价单流动性不足拒绝与恢复 | 无足够对手盘（或盘口流动性不足） | 带 Idempotency Key 的市价单被拒绝；关闭/崩溃重启 | 持久化 `OrderRejected` 事件与 REJECTED 订单（OriginalSize 保留、Filled/Remaining/Canceled=0、Version=1、PlacementSeq=0、Limit=nil）；无 Trade；ID/序号推进；同 Key 同 Hash 重放返回原拒绝结果且不新增 Order/Trade；同 Key 不同 Hash 冲突；`ValidateInvariants` | `PARTIAL`：`TestStage232MarketOrderInsufficientLiquidity...`（运行时）；**GAP：拒绝订单跨重启/快照幂等重放验证** |
| T7 | 重复幂等请求与恢复 | 限价/市价/撤单已带 Idempotency Key 提交 | 提交后重复发送同 Key 同 Hash，先在原进程、重启后、Snapshot 重启后分别测试；包含 T3/T4 成交场景 | 重试返回原 `OrderID/Matches/CommandSequence/WALSequence/EventSequenceStart/End/IdempotentReplay=true`；无新订单/Trade/WAL 记录；`StateStore` 深度不变；`IdempotencyIndex` 完整恢复；不重复成交 | `COVERED`（`TestRestartRestoresIdempotencyReplayAndConflict`、`TestSnapshotFullState...`、`TestHTTPPersistenceAndIdempotencyAcrossRestart`） |
| T8 | 同 Key 不同 RequestHash 冲突 | 已存在幂等记录；重启/快照后 | 修改数量/价格/方向/类型/撤单目标等重新提交 | 返回 `ErrIdempotencyConflict`（HTTP 400）；不写 WAL、不修改状态/不产生 Trade；原幂等结果保持 | `COVERED`（同上 + `TestBusinessRejectionsDoNotFailStopOrWriteWAL`） |
| T9 | 所有 ID/序号连续性与游标 | 已有多笔下单/成交/撤单/拒绝 | 每步后关闭/重启/快照恢复后继续写 | `OrderID`、`TradeID`、`PlacementSeq`、`EventSeq`、`WALSequence`、`CommandSequence` 严格连续无跳号/复用；失败业务命令不消耗；重启后各游标与 WAL 记录/事件一致；`StateStore.ValidateInvariants` | `COVERED`（`TestRestart...`、`TestConcurrentCommandsPersistAndRecover`、`TestSnapshotFull...`）；`PARTIAL` 缺与崩溃点组合 |
| T10 | Orderbook 与 Orders 索引一致 | 多市场、多档位、含部分成交/撤单 | 重启/快照加载后检查 | `Orderbook.Market`/`Asks`/`Bids`/`AskLimits`/`BidLimits` 与 Orders、Limit 指针一致；asks 升序/bids 降序；无重复/悬空档位；空档位不存在；Order.Limit 与 Limit.Orders 指针身份一致；`Limit.TotalVolume` 与剩余量一致 | `COVERED`（`ValidateInvariants` + Snapshot 测试显式部分字段）；**GAP：增加独立于 `ValidateInvariants` 的显式对象图断言（防止实现遗漏）** |
| T11 | Trade Ledger 与订单 FilledSize 一致 | 多笔部分/完全成交、多市场 | 重启/崩溃恢复后 | 每个订单 `FilledSize == Σ Trades.Size`；TradeID 连续、Trade 字段完整、Taker/Maker 版本与订单状态一致；Trade 记录不因恢复新增/丢失；总成交量守恒 | `COVERED`（`ValidateInvariants` 内置；但建议显式独立断言） |
| T12 | 恢复后继续交易（无重撮合） | 已有历史订单/成交/撤单/幂等数据 | 重启/Snapshot 恢复后继续下单、撤单、市价成交、幂等重试 | 新命令只基于恢复状态继续追加新 `WALSequence`/`EventSequence`/ID；历史 Trade/Order 不重建；新成交 TradeID 从恢复的 `NextTradeID` 起；订单簿/索引/幂等索引完整更新；再次重启一致 | `PARTIAL`：`TestSnapshotAppend...`、`TestSnapshotFull...` 已有继续限价/市价；**GAP：恢复后继续撤单、多档成交、幂等重试的组合验证** |

---

## 6. 幂等与客户端不确定结果测试矩阵

| ID | 场景 | 前置条件 | 故障注入/模拟方式 | 预期结果 | 验证方式 | 当前覆盖 |
|---|---|---|---|---|---|---|
| I1 | HTTP 命令已提交，响应尚未返回时进程退出 | 真实 WAL 文件；HTTP Handler 执行写命令（带 `Idempotency-Key`+`X-Client-ID`，如市价单/限价单） | `main` 测试子进程：自定义 `http.ResponseWriter` 在 `Write` 写 marker 后 `SIGKILL`（此时 `Submit` 已返回且 WAL+Apply+Store 完成，响应未送达客户端）；父进程等待子进程退出后重启 `NewExchangeWithWAL` | 重启后 StateStore 含已提交订单/Trade/游标；客户端用同 Key 同 Body 重试（重启后 HTTP）返回原成功结果（HTTP 200、原 Matches）；订单/Trade 各只有一份；WAL 无新记录；幂等索引含原始响应元数据 | 读取重启后的真实 StateStore + WAL 文件字节/记录数 + 幂等索引 + HTTP 响应体/状态；`ValidateInvariants` | `GAP`：现有 `TestHTTPPersistenceAndIdempotencyAcrossRestart` 是优雅关闭；`TestEngineClientCancelDoesNotAbortEnqueuedCommand` 非真实崩溃/非 HTTP 重试 |
| I2 | 已提交但 HTTP 响应超时/客户端断开（进程仍存活） | 带 Key 写命令；客户端取消 request context | HTTP 请求使用可取消 context，在 enqueue 后取消；服务端命令继续执行（Engine `Submit` 已有语义） | 服务端可能返回 context 错误给已断开客户端，但命令已执行且幂等索引保存；同 Key 重试返回原结果不重复执行；进程健康（非 fail-stop） | 重试响应/StateStore/Trade 不增加；WAL 记录不增加；`Failure()==nil`；扩展现有内存 tests 到真实 WAL+重启 | `PARTIAL`：`TestEngineClientCancelDoesNotAbortEnqueuedCommand` 仅验证命令仍应用与 GET book；**GAP：真实持久 WAL+HTTP+重启幂等重试验证** |
| I3 | 崩溃点位于 WAL 已持久化但 ApplyBatch 前/Store 前，客户端未收到响应 | 子进程在 applyFn hook 内 WAL 记录已存在，marker 后 SIGKILL；请求带 Key | 重启后重新打开 WAL（从持久事实 ApplyBatch 恢复），再用同 Key 同 Hash 请求重试 | WAL 中唯一 seq=S 被重放，恢复订单/Trade 一份；重试返回原结果（与首次本应返回一致的 OrderID/Matches/序号）；不产生第二条记录/第二笔 Trade；冲突 Hash 拒绝 | 父进程验证重启 StateStore/WAL 记录数/幂等索引/原响应字段；对比 `OriginalResponseSummary/MatchesSummary`；重复请求后再次 DeepEqual | `GAP`：子进程崩溃 + 幂等重试组合（现有 `TestFailStopOnApplyBatchFailureAfterWAL` 未带 Key/未走 HTTP 重试） |
| I4 | 相同 Key 不同 RequestHash（重启前/后） | 已有幂等记录（限价/市价/撤单/拒绝） | 修改 body 任意影响 RequestHash 的字段（price/size/bid/type/market/clientOrderID/orderID 等） | 原进程与重启/快照恢复后均返回 `ErrIdempotencyConflict`/HTTP 400；不写 WAL、不新增订单/Trade、不改幂等索引）；冲突不触发 fail-stop | 状态深度相等、WAL 字节/记录数不变、错误链/HTTP 状态；`Failure()==nil` | `COVERED`（`TestRestartRestoresIdempotencyReplayAndConflict`、`TestSnapshot...`、`TestHTTP...`）；`PARTIAL` 缺拒绝订单冲突/崩溃后冲突组合（与 I3 合并） |
| I5 | 拒绝订单（市价流动性不足）幂等重放与恢复 | 市价单无足够流动性，带 Key | 首次返回业务拒绝并持久化 `OrderRejected`；重启/Snapshot 恢复后同 Key 同 Hash 重试 | 恢复后存在唯一 REJECTED 订单/无 Trade；重试返回原 `ErrInsufficientLiquidity`/HTTP 400 且 `IdempotentReplay=true`，不新增订单/WAL/Trade；不同 Hash 冲突 | StateStore Orders/Trades/WAL 记录数；`LookupIdempotency` 的 `ExecutionStatus=REJECTED`、`OriginalResponseSummary`/序号；`ValidateInvariants` | `PARTIAL`：`TestStage232IdempotencyReplaySuccessAndRejected/rejected_replay` 仅内存进程；**GAP：拒绝幂等跨重启/Snapshot 恢复** |
| I6 | Snapshot 恢复后幂等索引完整 | Snapshot 包含 limit/market/cancel 幂等记录；重启加载 Snapshot | 正常/Snapshot 崩溃恢复后发起重试与冲突；检查 `IdempotencyIndex` | 索引完整恢复（Key/ClientID/Scope/RequestHash/ExecutionStatus/OrderID/OriginalResponseSummary/MatchesSummary/序号/ExpiresAt/RetentionPolicy/SchemaVersion）；重试原结果、不重复 Trade、不同 Hash 冲突 | `StateStore` 深度比较+`LookupIdempotency` 字段断言；WAL 记录不变；再次重启仍一致 | `COVERED`（`TestSnapshotFullState...`、`TestRestartRestoresIdempotencyReplayAndConflict`） |
| I7 | 并发同 Key 请求（进程内并发/重启后） | 多个 goroutine 同时提交同 Key 同 Hash（或其中一个稍后重试） | 并发调用 `Engine.Submit`，以及落盘后重启再重试 | 串行执行为首次执行+幂等重放；只生成一个订单/Trade、一条 WAL 记录；所有返回结果 OrderID/Matches/序号一致（`IdempotentReplay` 区分首次/重放）；无状态/序号污染 | 并发后 `ValidateInvariants`、StateStore、WAL 记录数/字节、Trade 数；冲突请求单独并发也拒绝 | `PARTIAL`：`TestStage232ConcurrentPlaceAndCancelAndIdempotency` 部分覆盖；**GAP：并发同 Key 真实 WAL+重启重复验证** |

---

## 7. 每项测试的前置条件、故障注入点、预期结果和验证方式（执行规范）

### 7.1 统一测试夹具与前置条件

1. **真实文件系统**：每个测试使用 `t.TempDir()` 创建独立目录，真实 `wal.log` 与 `wal.log.snapshot`；不使用内存编码替代落盘；测试结束/重启前确认文件路径、字节内容、锁文件状态。
2. **真实重启/崩溃**：
   - 优雅重启：`CloseWithError` 后 `OpenEngine`/`NewExchangeWithWAL` 同一路径。
   - 真实进程崩溃：测试二进制的子进程 helper（通过环境变量选择场景、WAL 路径、marker 文件路径）；子进程在精确定义的 hook/阶段写 marker，然后 `syscall.Kill(os.Getpid(), syscall.SIGKILL)` 直接终止（不执行 defer/Close/清理）；父进程等待退出后检查退出信号，再使用同一目录重启 Engine；避免依赖 `time.Sleep` 等待状态，使用 marker/管道/文件与 channel 同步。
   - 子进程 helper 在 Linux/Unix 运行；非 Unix 平台使用 `t.Skip` 并记录替代验证；不因平台差异静默通过。
3. **可控故障注入点**（当前代码已有内部测试钩子，后续实施按需使用，不修改业务语义）：
   - WAL 层（`wal` 包内部测试）：`w.writeFn` 注入写入前失败/部分写失败；`w.syncFn` 注入 fsync 失败；子进程可在写入部分字节后 SIGKILL。
   - WAL 与 Engine 边界（`engine` 包内部测试）：`faultWAL` 包装 `walHandle.Append` 返回 `wal.ErrWriteFailed`/`wal.ErrSyncFailed`；在测试需要时使用真实 WAL 文件人工构造/验证半写尾部字节。
   - Engine Apply/Store（`engine` 包内部测试）：`eng.applyFn` 可用于失败、panic、或完成真实 `ApplyBatch` 计算 next 后写 marker+SIGKILL；`snapshotHooks` 的 `createTemp/writeFile/syncFile/closeFile/rename/syncDir` 可用于失败/阻塞/写 marker+SIGKILL。
   - HTTP（`main` 包测试）：`Exchange` + `serveListener`/自建 Echo handler；使用自定义 `http.ResponseWriter` 阻塞/写 marker+SIGKILL 模拟“Handler 已提交但响应未返回”；若需要完整 TCP 服务器阶段的精确中断，先评估不修改生产代码的包装方式，确有必要再提出最小测试钩子申请。
4. **候选/已发布状态隔离**：每次重启通过 `StateSnapshot()`（返回深拷贝）检查真实状态，并调用 `ValidateInvariants()`；对关键字段做显式断言，不能只依赖 `DeepEqual`/`ValidateInvariants` 单一检查；历史恢复只能通过 `ApplyBatch`，测试可额外验证历史 Trade/订单 ID/EventSequence 不出现新建/重撮合痕迹（例如无新 TradeID、无新 Event、时间戳/版本不变）。
5. **不依赖随机 sleep**：所有同步使用 channel/marker/文件存在/子进程退出状态/条件轮询（仅在协议本身需要时使用有上限超时保护，而不是依赖固定 sleep 触发时机）。

### 7.2 每项测试的固定记录字段（执行时应写入测试/报告）

| 字段 | 要求 |
|---|---|
| 测试 ID | 对应本计划矩阵 ID（W/S/T/I） |
| 前置条件 | 初始 WAL/Snapshot seq、订单/盘口/幂等数据、Engine 是否健康/fail-stop、是否已有旧 Snapshot |
| 注入点/动作 | 具体 hook 名称或磁盘字节操作；精确执行阶段（T0/T1/T2/T3/S1-S4/I1..） |
| 预期持久化事实 | WAL 记录数/序列/字节状态、Snapshot 文件状态（旧/新/缺失/临时残留）、锁状态 |
| 预期内存/重启状态 | `ValidateInvariants`、订单字段、订单簿/索引/Limit 指针/TotalVolume、Trades/FilledSize、游标连续性、幂等索引及原始响应 |
| 客户端可见行为 | HTTP 状态码/响应体/Reply 元数据/错误类型与错误链、是否 `IdempotentReplay`、是否业务拒绝 vs fail-stop |
| 验证方式 | `StateSnapshot` 深拷贝断言 + 显式字段/对象图断言 + `ValidateInvariants` + WAL/Snapshot 磁盘检查 + 重启后再提交 + 锁释放检查 |

### 7.3 测试矩阵执行分组建议

- 每个矩阵项至少运行普通模式与 `-race`；崩溃子进程 helper 允许在非 race 测试二进制中执行（若 race 下子进程启动成本高，可保留父测试在 race 下运行并单独执行 helper 子进程；不得跳过父进程逻辑）。
- 对非确定性/环境敏感项（真实掉电、内核 I/O error）标记 UNKNOWN 并保留可控替代测试；测试报告需区分“已验证”与“等价模拟验证”。

---

## 8. 当前实现的风险与待确认项

### 8.1 当前已有覆盖总结

- **WAL 包**（`wal/codec_test.go`、`wal/wal_test.go`）：帧头/CRC/字段宽度/定点与 `IdempotencyResult` 往返、写入前/部分写/fsync 失败后不可写、尾部半写（1B/31B/缺末字节）恢复、中间损坏拒绝、序号重复/跳号、单实例及跨进程锁、Close 幂等/重开续写、ReadFrom 过滤与全量校验、并发 Append 串行化。
- **Engine 持久化/事务**（`engine/persistence_test.go`、`engine/execution_test.go`）：真实 WAL 的下单/市价/部分成交/撤单重启恢复、游标与幂等索引恢复、幂等重放/冲突、WAL Append/fsync/Apply 失败与 panic fail-stop、并发命令及并发期间 fail-stop、业务拒绝不触发 fail-stop、GET /book 不写 WAL、WAL 损坏/序号断裂启动失败、WAL 锁互斥、Close 错误传播。
- **Snapshot**（`engine/snapshot_test.go`）：空状态/完整多市场状态（订单、部分/全成交、撤单、Trade、幂等元数据）、订单簿/引用重建、Snapshot 损坏/版本/Schema/长度/JSON 拒绝、原子保存各阶段错误（创建/写/短写/fsync/close/rename/父目录 fsync）、并发保存与并发写入、Snapshot 后追加 WAL、Snapshot-WAL 边界、缺失全量 Replay、损坏 fail-fast + 人工移除后全量恢复、重启后继续交易。
- **HTTP/生命周期**（`server_test.go`、`main_stage2_3_2_test.go`）：HTTP 幂等重放/冲突、跨优雅关闭重启幂等、HTTP fail-stop 500、启动失败不监听/释放锁、优雅关闭等待在途请求/WAL 关闭、上下文取消不中止已入队命令。

### 8.2 识别的缺口与风险

| 编号 | 缺口/风险 | 影响/说明 | 建议处理阶段 |
|---|---|---|---|
| G1 | 缺少真实子进程崩溃（SIGKILL）测试 | 现有 Engine/Snapshot/HTTP 测试均为同进程错误返回、panic、或 `CloseWithError` 优雅关闭；未验证 SIGKILL 无 defer/无 Close 时的真实恢复、锁由 OS 释放、`.tmp-*` 残留 | 阶段 B/C/D（引入 helper 子进程模式） |
| G2 | 缺少 WAL 持久化各阶段与 Engine 的进程崩溃组合：尤其 T1（WAL fsync 后、Apply 前崩溃）、T2（Apply 后、Store 前崩溃）、T3（Store 后、HTTP 响应前崩溃） | 目前仅以错误返回/`Close` 重启近似；无法证明无 close 清理时恢复一致、客户端不确定结果重试行为 | 阶段 B/C/D |
| G3 | WAL 部分写入失败 × Engine × Snapshot 联合恢复缺口 | WAL 包覆盖了部分写与尾部截断，Engine 层 `faultWAL` 只返回错误未真实产生半写尾部；Snapshot+尾部半写组合重启未测 | 阶段 B/C |
| G4 | 无 hook 可精确定位在 `ApplyBatch` 成功返回与 `e.state.Store(next)` 之间、以及 `Store` 与 HTTP 响应写出之间的极窄窗口 | `commitBatch` 顺序执行，当前内部测试只能以 `applyFn` 完成后直接 SIGKILL 近似 T2；T3 需 HTTP ResponseWriter 包装或额外测试钩子；真实 Store 后/Reply 前窗口无法精确暂停 | 阶段 B/D；如需精确窗口，申请最小测试钩子（仅测试用，不改业务） |
| G5 | 缺少“客户端不确定结果”的真实 HTTP 崩溃重试测试 | 仅验证进程内上下文取消/优雅关闭后的幂等重试；未验证“已提交但响应未返回→SIGKILL→重启用同 Key 重试返回原结果且无重复 Trade” | 阶段 D |
| G6 | 多档位/多笔 Trade 的部分成交恢复、部分成交后撤单恢复、拒绝订单跨重启/快照幂等重放缺失 | 现有恢复测试多单档/单笔 Trade/撤单独立；`ValidateInvariants` 间接覆盖但缺显式场景与独立字段断言 | 阶段 D |
| G7 | 恢复后缺少完整对象图显式断言与“不重新撮合”验证 | 当前主要靠 `DeepEqual` + 状态快照 + `ValidateInvariants`；应补充独立断言（Limit 指针身份、AskLimits/BidLimits 映射身份、每条 Trade 与 FilledSize 汇总、旧事件/TradeID 不变） | 阶段 D |
| G8 | Snapshot 临时文件残留/崩溃后启动忽略策略无测试；rename 后目录 fsync 前的真实崩溃（旧/新 Snapshot 两态）无测试 | 当前错误返回测试验证清理/新旧文件状态，但真实崩溃会遗留 `.tmp-*`；目录 fsync 前崩溃后文件可能为旧或新，需验证两态恢复等价 | 阶段 C |
| G9 | Snapshot 恢复后继续撤单、多档成交、幂等重试组合缺失；持久化路径 `Close` 排空队列后重启验证缺失 | `TestStage232CloseDrainsEventBatches` 使用临时 WAL 且不重启；Snapshot 重启后仅继续限价/市价 | 阶段 C/D |
| G10 | 真实进程崩溃于 WAL 写 syscall 中间、硬件掉电/目录项未持久化、内核 ENOSPC/EIO 无法在纯 Go 单元测试中稳定模拟 | 需明确标注 UNKNOWN；以 WAL 半写字节构造、hook 错误注入、旧/新 Snapshot 磁盘状态等价验证替代，不以伪测试宣称已覆盖 | 阶段 C/E（报告标注 UNKNOWN） |
| G11 | `CloseWithError` 不等待正在进行的 `SaveSnapshot` | 2.3.5 已知风险；若 Close 与保存并发，Snapshot 可能完成后落盘；需设计并发 Close + SaveSnapshot + 重启验证，确认无损坏/可恢复；本阶段不修改行为 | 阶段 C/D（记录接受行为） |
| G12 | 全量 WAL 扫描成本（Open/ReadFrom 始终扫描从 seq=1 起的 WAL）；非本阶段功能问题 | Snapshot 不减少 WAL 字节扫描；测试需保留“历史 WAL 中间损坏仍拒绝启动”的预期，不误认为 Snapshot 可跳过历史校验 | 记录风险；不修改 |
| G13 | WAL/Snapshot 当前钩子为包内私有（`applyFn`/`snapshotHooks`/`faultWAL`/`wal.writeFn`），跨包 HTTP/Engine 集成崩溃测试无法直接注入 | 需要设计 helper 子进程测试组织（同包 helper 或最小测试辅助），避免为测试破坏生产 API；若增加测试钩子须单独评审 | 阶段 A/B/D（架构设计） |

### 8.3 待确认项（需要审核决定）

1. 是否允许为测试在 `engine`/`main` 包增加**仅测试可见的钩子**（例如 `beforePublish`/HTTP 响应前的测试回调，或通过构建标签/测试导出的函数）以精确模拟 T2/T3 窗口？若不允许，采用子进程内 `applyFn` 计算 next 后 SIGKILL + 自定义 ResponseWriter 阻塞/杀进程的等价验证，并在报告中标注窗口级细微差异。
2. 崩溃子进程测试的运行平台范围：当前目标 Linux/Unix（`wal/lock_unix.go`）；Windows 下如何处理 `SIGKILL`/flock（已由 `lock_other.go` 返回不支持）及 CI 是否要求跨平台？建议 Linux 必跑、其他平台显式 `t.Skip` 并记录。
3. 是否需要引入 OS/文件系统级故障注入（如 dm-log-writes/dm-flakey、独立崩溃测试二进制）作为可选手工/CI 扩展；当前不引入第三方 Go 依赖。
4. `CloseWithError` 与并发 `SaveSnapshot` 的既有行为是否维持（不等待正在保存的 Snapshot），仅补充验证与文档；还是后续另立任务修改。
5. 多市场恢复是否要扩充到自定义 `MarketSpec`（BTC 等）下的 WAL-only 恢复（当前 Snapshot 测试覆盖 ETH+BTC，WAL-only 持久化测试主要 ETH）。

---

## 9. 后续实施顺序及阶段验收标准

### 9.1 推荐分阶段实施顺序

| 阶段 | 内容 | 主要新增/修改文件（后续实施，不在本阶段执行） | 完成标志 |
|---|---|---|---|
| **阶段 A：测试基础设施与基线门禁** | 设计并加入测试 helper 子进程模式（环境变量、marker 文件、SIGKILL helper）、统一的真实 StateStore 断言助手（显式检查订单/订单簿/Limit/TotalVolume/Trades/游标/幂等索引 + `ValidateInvariants`）；不改变生产行为 | `engine/*_test.go`（对应源文件测试）、`wal/wal_test.go`、`server_test.go`；必要时经批准的新增测试辅助函数（仅 `_test.go`） | helper 能在子进程中精确停在 hook 并 SIGKILL；父进程可重启读取真实 StateStore；现有全部测试通过 |
| **阶段 B：WAL 持久化边界与崩溃恢复** | 补齐 W1-W10：真实部分写尾部、WAL fsync 后/Apply 前 SIGKILL、Apply 后/Store 前 SIGKILL、Snapshot+WAL 尾部半写恢复、持久化 WAL 下 Close 排空重启、锁释放验证 | `wal/wal_test.go`、`engine/execution_test.go`、`engine/persistence_test.go` | W 矩阵所有项 PASS；错误链/fail-stop/重启 StateStore/锁/WAL 字节断言全部通过；无随机 sleep |
| **阶段 C：Snapshot 崩溃与组合恢复** | 补齐 S1-S9：Snapshot 各阶段 SIGKILL（含 `.tmp-*` 残留）、旧/新 Snapshot 两态等价恢复、Snapshot 损坏/边界/缺失、Snapshot 后追加 WAL、恢复后继续交易、并发 Close+SaveSnapshot 行为验证 | `engine/snapshot_test.go`、`engine/persistence_test.go` | S 矩阵 PASS；两态磁盘状态均恢复同一 StateStore；残留临时文件被安全忽略；UNKNOWN 项（真实掉电/硬件）明确记录 |
| **阶段 D：交易一致性、幂等与 HTTP 不确定结果** | 补齐 T1-T12、I1-I7：多档多 Trade、部分成交后撤单、拒绝订单幂等跨重启/快照、HTTP 响应未返回时崩溃+同 Key 重试、同 Key 不同 Hash 冲突、并发同 Key、不重新撮合与显式对象图断言 | `engine/execution_test.go`、`engine/snapshot_test.go`、`engine/persistence_test.go`、`server_test.go`、`main*_test.go`（按现有测试命名归并） | T/I 矩阵 PASS；重启后完整 StateStore 字段与幂等原始响应验证通过；HTTP 客户端不确定结果场景返回原结果且无重复订单/Trade |
| **阶段 E：全量回归与报告** | 执行普通/race/vet 全量验收、重复稳定性运行、记录平台/UNKNOWN 项；编写阶段 2.3.6 实施/验收文档 | 新增 `docs/STAGE2_3_6_IMPLEMENTATION_REPORT.md`（后续阶段）；不改生产语义 | 验收命令全部通过；测试计划矩阵可追溯到具体测试；风险/UNKNOWN 经审核确认 |

### 9.2 阶段验收标准

1. **功能与边界**：
   - 本计划定义的 W/S/T/I 矩阵逐项有自动化测试或明确 UNKNOWN 替代验证记录；不存在“仅检查 HTTP 返回值/订单数量”的弱断言。
   - T0/T1/T2/T3 四类边界语义均通过真实重启后的 StateStore 验证；业务拒绝与持久化故障分离；fail-stop 后写拒绝、ID/序号不推进、安全查询可用；恢复失败不 Ready 且 WAL 锁释放。
   - Snapshot 保存各阶段失败/崩溃后旧/新/缺失状态均可由 WAL 恢复至同一最终 StateStore；Snapshot 损坏不静默成空状态。
   - 幂等：客户端不确定结果用相同 Key 同 Hash 重试返回原始响应（含 HTTP 响应、Reply 元数据、Matches），不新增订单/Trade/WAL；不同 Hash 冲突；Snapshot 恢复后索引完整。
2. **工程约束**：
   - 不修改领域事件语义、HTTP API、WAL 帧格式；不实现 WAL 轮转/自动 Snapshot/历史清理；无第三方依赖。
   - 尽可能不修改生产代码；如确需测试注入钩子，仅最小化并经审核确认，不影响正常执行路径/性能/持久化格式。
   - 所有测试可重复、确定性（无随机 sleep）；使用真实临时目录/真实文件/真实进程重启或崩溃；跨平台无法运行的真实崩溃测试显式跳过并说明。
3. **验收命令**：
   - 后续实施完成后必须执行并通过：
     - `go test -count=1 ./...`
     - `go test -race -count=1 ./...`
     - `go vet ./...`
   - 关键崩溃/fail-stop 测试在 `-count` 重复运行下稳定通过（无偶发）。
4. **文档与 Git**：
   - 实施报告记录测试矩阵结果、UNKNOWN 风险、平台说明、Git 状态；不提交、不推送、不部署，按阶段审核继续。

---

## 10. 本阶段（2.3.6 调查/计划阶段）实际改动范围

- 新增：本文件 `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/test-plans/STAGE2-3_TEST_PLAN_PHASE2_3_6_PERSISTENCE_FAULT_V1.md`。
- **未修改**任何生产代码、现有测试、API、`go.mod`、WAL 帧格式、Snapshot 格式或配置；未实现 WAL 轮转/自动 Snapshot/历史清理；未提交、未推送、未部署。
- 当前工作区基线：`dev` 分支相对 `origin/dev` ahead 2，存在阶段 2.3.2—2.3.5 既有未提交改动及未跟踪文件（见 `git status`）；本阶段调查未改变这些文件。

**本阶段仅完成调查、审计与测试计划；等待审核后再进入代码实施。**


---

## 文档整理后的阶段定位

本文件是 2.3.6 早期总体计划，部分范围已由 A/B/C 专项计划细化。实际执行状态以 A/B/C 实施报告为准，不能把计划预期当作 PASS；C 阶段最终规格以 .project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/test-plans/STAGE2-3_TEST_PLAN_PHASE2_3_6_C_SNAPSHOT_RECOVERY_V1.md 为准。

**证据边界：**本节仅为跨文档导航，不增加新的测试结果，不改变原报告记录的 Commit、测试命令、执行环境或历史 Git 状态。计划定义预期，只有实施报告记录实际执行结果。
