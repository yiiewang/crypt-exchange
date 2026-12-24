> **文档控制（Stage 2 文档整理副本）**  
> - 文档类型：Stage 2.3.6-A 测试基础设施实施报告。  
> - 证据边界：记录测试基础设施的实现与实际执行范围；测试 helper 存在不代表其所有异常分支已覆盖。  
> - 结果口径：文中命令、环境、Commit、文件清单和测试结果属于历史记录；除非有本次重新执行证据，不得表述为当前工作区刚刚验证。PASS 仅表示报告明确列出的测试实际通过。  
> - 故障分类：未执行或无法模拟的故障必须保留 UNKNOWN / NOT COVERED；SIGKILL 不等于 OS 崩溃或真实断电；文件 Rename 成功不等于目录项持久化。  
> - 权威关系：后续专项审查报告用于交叉验证实施报告；Stage 3 六份冻结文档定义当前 Stage 3 设计约束，但不追溯改写 Stage 2 的历史事实。  
> - 阶段流转说明：文中“等待审核/不进入下一步骤”等表述仅记录该报告编写时的历史节点，不代表当前仍停留在该阶段；后续推进状态以文末跨文档定位及后续实施/审查报告为准。  


---

# crypt-exchange 阶段二 · 步骤 2.3.6-A 实施报告：测试基础设施建设

> 日期：2026-12-17  
> 范围：阶段 2.3.6-A 仅建立真实子进程崩溃测试基础设施与独立于 `ValidateInvariants` 的完整 StateStore 状态断言助手；未修改生产业务逻辑、WAL 帧格式、Snapshot 格式、HTTP API；未实施阶段 B—E；未引入第三方依赖；未提交、未推送、未部署。

---

## 1. 新增及修改文件

### 新增

| 文件 | 说明 |
|---|---|
| `engine/crash_helper_unix_test.go` | 真实子进程崩溃测试基础设施（Unix 平台构建标签 `linux || darwin || freebsd || netbsd || openbsd || dragonfly`）：父进程配置/启动/SIGKILL/异常退出校验/超时清理；子进程 helper `TestCrashHelperProcess`；5 个明确故障点；Helper 自身测试 |
| `engine/crash_helper_other_test.go` | 非支持平台构建标签 `!(linux || darwin || freebsd || netbsd || openbsd || dragonfly)`：显式 `t.Skip` 说明限制，避免伪通过 |
| `engine/state_assert_test.go` | 测试专用完整 StateStore 对象图/字段比较助手、不重新撮合断言助手及自身测试；**不调用 `ValidateInvariants`** |
| `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_6_A_TEST_INFRASTRUCTURE_V1.md` | 本报告 |

### 修改

**无**。现有生产代码与现有测试文件均未修改（只读调查与新增测试辅助文件）。

---

## 2. 子进程崩溃 Helper 设计

### 2.1 总体结构

实现位置：`engine/crash_helper_unix_test.go`。

- **父进程 API**：`runCrashHelper(t *testing.T, cfg crashHelperConfig) crashHelperResult`
  - 接受配置 `Point`（故障点）、`WALPath`、可选 `MarketSpecs`、可选 `Trigger`（触发命令参数）。
  - 将配置序列化为 JSON 写入测试临时文件，通过环境变量传给子进程。
  - 使用 `exec.Command(os.Args[0], "-test.run=^TestCrashHelperProcess$")` 启动同一测试二进制作为子进程。
  - 创建两条管道：
    - readiness pipe：父写端作为 `ExtraFiles[0]`（子进程 fd 3）；子进程到达故障点后写入单字节 `'R'` 并关闭。
    - hold pipe：父读端作为 `ExtraFiles[1]`（子进程 fd 4）；子进程阻塞读取该管道，等待父进程 SIGKILL；父进程保持写端打开，不主动写入/关闭（除非清理）。
  - 统一超时保护：
    - 等待 readiness：`crashHelperReadyLimit = 10s`
    - 发送 SIGKILL 后等待退出：`crashHelperKillLimit = 5s`
    - 子进程阻塞等待：hold pipe 读取 + `24h` 防御性 timer（避免运行时空闲死锁检测；父进程收到 readiness 后立即 SIGKILL）
  - 收到 readiness 后父进程调用 `syscall.Kill(cmd.Process.Pid, syscall.SIGKILL)`，等待 `cmd.Wait()` 并检查 `*exec.ExitError` 的 `syscall.WaitStatus` 必须 `Signaled() && Signal() == SIGKILL`；否则测试失败。
  - 统一 `defer cleanup()`：任何提前失败/超时路径都会关闭 parent pipe、对残留子进程发送 SIGKILL（忽略 ESRCH）并在超时保护内 `Wait` 回收，避免残留子进程；清理超时通过 `t.Errorf` 报告。
  - 不使用随机 sleep 作为注入同步：同步完全由 readiness pipe 字节、hold pipe 阻塞、SIGKILL 与子进程退出状态/marker 驱动。
- **子进程入口**：`TestCrashHelperProcess(t *testing.T)`
  - 未设置 `CRYPTO_EXCHANGE_CRASH_HELPER=1` 时直接返回（正常测试运行 no-op）。
  - 设置时读取配置 JSON、打开 Engine、按 `Point` 安装对应内部测试钩子；到达故障点后调用 `crashHelperSignalReady` 并向父进程发送 `'R'`，随后调用 `crashHelperBlockUntilKilled` 阻塞在 hold pipe，直到父进程 SIGKILL。
  - 子进程内部错误通过 stderr 输出并以非零码 `os.Exit(2)` 快速失败，父进程会在 readiness 失败/异常退出分支打印捕获的 stdout/stderr。
- **已支持故障点（5 个）**：
  1. `wal_append_before_apply`：WAL Append+fsync 成功、ApplyBatch 前（在 `applyFn` 中先校验 `wal.LastWALSequence()==batch.WALSequence`）。
  2. `apply_after_before_publish`：WAL 成功后调用真实 `state.ApplyBatch(state,batch)` 并确认得到 next，然后阻塞，模拟 Apply 已成功但未 `atomic.Pointer.Store` 时崩溃。
  3. `snapshot_temp_partial`：`SaveSnapshot` 临时文件写入部分字节后阻塞（旧正式 Snapshot 保持不变）。
  4. `snapshot_before_rename`：临时文件已完整写入/fsync/close、rename 之前阻塞。
  5. `snapshot_after_rename_before_dir_sync`：rename 已执行、父目录 fsync 之前阻塞。
- **可扩展性**：新增故障点只需在 `crashHelperConfig`/`crashPoint` 常量与 `TestCrashHelperProcess` 的 `switch` 中增加分支，后续阶段 B—E 的测试均复用 `runCrashHelper`，无需重复实现进程启动、管道同步、SIGKILL、退出状态校验与清理逻辑。
- **跨进程环境隔离**：config JSON 路径在 `t.TempDir()` 中；每个测试独立临时目录、真实 WAL/Snapshot 文件；父进程等待子进程真正被 SIGKILL 后才重新打开 Engine/WAL。

---

## 3. Mermaid 子进程崩溃测试时序图

```mermaid
sequenceDiagram
    participant PT as 父测试进程 (runCrashHelper)
    participant FS as 临时目录 / 真实 WAL & Snapshot
    participant CP as 子测试进程 (TestCrashHelperProcess)
    participant H as 内部故障注入钩子
    participant ENG as Engine / WAL / Snapshot

    PT->>FS: 写 config.json（Point, WALPath, Trigger）+ 父进程准备真实 WAL/Snapshot 初始状态
    PT->>PT: create ready pipe(fd3) + hold pipe(fd4)
    PT->>CP: exec os.Args[0] -test.run=^TestCrashHelperProcess$<br/>env helper=1, config=path, ExtraFiles=[fd3,fd4]
    CP->>FS: 读取 config.json；OpenEngine(WALPath) 恢复已有状态
    CP->>H: 安装对应故障点钩子并触发写命令/SaveSnapshot
    H->>FS: 执行到故障点（WAL Append/fsync 完成 或 临时文件写入/rename 等）
    H->>CP: 到达指定故障点
    CP->>PT: 向 fd3 写入 readiness 字节 'R' 并关闭
    CP->>CP: 阻塞读取 hold pipe fd4，等待父进程终止
    PT->>PT: 收到 readiness（10s 超时保护）
    PT->>CP: syscall.Kill(pid, SIGKILL)
    CP-->>PT: cmd.Wait() 返回 ExitError（WaitStatus.Signaled()=true, Signal=SIGKILL）
    PT->>PT: 断言子进程确实异常终止；defer cleanup 确保无残留进程
    PT->>ENG: 重新 OpenEngine(WALPath)（真实重启/重放 Snapshot+WAL）
    PT->>FS: 读取真实状态/WAL/Snapshot；assertStateGraph / assertStateEqual / assertNoRematch
```

---

## 4. 完整状态断言覆盖范围

实现位置：`engine/state_assert_test.go`（`package engine` 内部测试包）。核心接口：

- `checkStateGraph(state)` / `assertStateGraph(t,state)`：验证单个 StateStore 的完整结构一致性与对象图。
- `checkStateEqual(want,got)` / `assertStateEqual(t,want,got)`：验证两个 StateStore 的全部字段、顺序、内容与对象图一致。
- `checkNoRematch(want,got)` / `assertNoRematch(t,want,got)`：验证恢复前后历史成交与撮合结果不被重放/篡改。

**独立于 `ValidateInvariants`**：本文件所有检查函数均未调用 `domain.StateStore.ValidateInvariants()`，所有断言由自身显式遍历实现；现有测试仍可各自保留 `ValidateInvariants` 校验，但状态助手本身不依赖它。

显式覆盖项：

| 范围 | 具体断言 |
|---|---|
| MarketSpecs | 非 nil、market key 非空、`MarketSpec.Validate()`、每个 spec 存在对应 Orderbook、无多余 Orderbook；`checkStateEqual` 逐 key/值精确比较 |
| Orders 全部字段与状态 | 逐订单检查/比较：`OrderID`、`ClientOrderID`、`Market`、`Side`、`OrderType`、`Price`、`OriginalSize`、`RemainingSize`、`FilledSize`、`CanceledSize`、`Status`、`Version`、`CreatedAt`、`UpdatedAt`、`PlacementSeq`、`Limit`、`LastTradeID`、`LastEventSeq`；状态合法性及数量守恒（`Filled+Remaining+Canceled==OriginalSize`，REJECTED 例外）；检查订单 map key 与 `OrderID` 一致、订单指针唯一 |
| `Order.Limit` 与 `Limit.Orders` 指针身份 | 验证每个簿内订单的 `Limit` 指针指向其所属档位；每个 `Limit.Orders` 中的 `*Order` 与 `StateStore.Orders[id]` 为同一指针；每个 `Limit` 指针唯一且不跨档位/跨市场复用；订单 `Limit` 非空状态与 Open/PartiallyFilled 状态匹配，非簿内状态必须 `Limit==nil`；订单 `Price/Side/Market` 与所属 Limit 一致 |
| AskLimits / BidLimits 索引与价格顺序 | 验证 `len(index)==len(slice)`、map key 与 `Limit.Price` 一致、map 指针与 slice 指针为同一对象；Asks 价格严格升序、Bids 严格降序；无重复/空档位；`Limit.Side` 与所属侧匹配 |
| Limit 订单顺序与 TotalVolume | 验证 `Limit.Orders` 非空、订单 `PlacementSeq` 严格递增（FIFO）；订单类型必须 Limit、状态必须 Open/PartiallyFilled；`Limit.TotalVolume == Σ Limit.Orders[i].RemainingSize`（含溢出检查）；`checkStateEqual` 逐档位比较 Price/Side/TotalVolume/OrderIDs 顺序及索引内容 |
| Trades 全部字段 | 逐 Trade 检查/比较：`TradeID`、`Market`、`TakerOrderID`、`MakerOrderID`、`Price`、`Size`、`EventSequence`、`Timestamp`、`TakerSide`、`MakerSide`、`TakerVersionBefore`、`MakerVersionBefore`、`CommandSequence`；map key 与 `TradeID` 一致、taker/maker 存在且不同、交易指针唯一、事件/命令序号范围有效 |
| FilledSize 与 Trade Ledger 汇总一致 | 对所有订单单独累计其作为 Taker/Maker 出现在 Trade Ledger 的 `Size` 总和（溢出检查），断言等于 `Order.FilledSize`（含零成交订单） |
| NextOrderID / NextTradeID | 非零；`maxOrderID < NextOrderID`、`maxTradeID < NextTradeID`；`checkStateEqual` 精确比较两个游标 |
| PlacementSeq / EventSeq / WALSequence / CommandSequence | 检查订单 `PlacementSeq` 唯一且不超过 `LastPlacementSeq`、`maxPlacement == LastPlacementSeq`、订单 `LastEventSeq <= LastAppliedEventSeq`；比较 `LastAppliedEventSeq`、`LastAppliedWALSequence`、`LastAppliedCommandSequence`、`LastPlacementSeq`、`NextOrderID`、`NextTradeID` 全部精确值 |
| IdempotencyIndex 完整元数据 | map 非 nil、key 与 result 的 `ClientID/Scope/Key` 一致、`SchemaVersion`、Scope/Status 合法、序号范围有效、`OrderID` 存在、`MatchesSummary` 元素合法；`checkStateEqual` 比较 `Key`、`RequestHash [32]byte`、`ExecutionStatus`、`OrderID`、`OriginalResponseSummary{HTTPStatus,Outcome,Message}`、`MatchesSummary` 全元素、`WALSequence/CommandSequence/EventSequenceStart/End`、`CreatedAt`、`ExpiresAt`（nil 与非 nil 值）、`RetentionPolicy`、`SchemaVersion` |

`assertStateGraph`/`assertStateEqual` 已通过由真实 Engine 产生的复合状态测试（多档位、同档位多订单、部分/完全成交/撤单、2 条 Trade、3 条幂等记录），并通过 18 种定向突变子测试验证能检测：MarketSpecs、订单状态、Order.Limit 指针、Limit.Orders 指针、AskLimits 索引、价格顺序、TotalVolume、档位内 FIFO 顺序、FilledSize/Trade 不一致、Trade 字段、NextOrderID、NextTradeID、Event cursor、PlacementSeq cursor、RequestHash、原始响应、MatchesSummary、ExpiresAt 异常变化。

---

## 5. 不重新撮合验证方式

实现位置：`engine/state_assert_test.go:755` `checkNoRematch(want,got)` / `assertNoRematch`。

恢复前后对比断言：

1. **历史 Trade 数量不增加**：`len(got.Trades) == len(want.Trades)`，缺失或新增都失败。
2. **历史 TradeID 不变**：遍历 `want.Trades` 的每个 TradeID 必须在 `got.Trades` 中存在；结合数量相等保证集合完全一致、无新 TradeID。
3. **历史 Trade 内容不变**：对每个历史 Trade 逐字段比较（TradeID/Market/TakerOrderID/MakerOrderID/Price/Size/EventSequence/Timestamp/Sides/VersionsBefore/CommandSequence）。
4. **不重新撮合其他证据**：`NextTradeID` 不变；`LastAppliedEventSeq`、`LastAppliedWALSequence`、`LastAppliedCommandSequence` 不变（恢复没有多应用/重放事件）；历史 Orders 数量及每个历史订单全部字段（含 Filled/Remaining/Canceled/Status/Version/PlacementSeq/Limit/LastTradeID/LastEventSeq）不变。
5. 状态助手另配合 `assertStateGraph` 校验累计成交/Trade Ledger/订单簿关系；崩溃 Helper 自测中额外通过重新打开 WAL 统计 `*domain.TradeExecuted` 事件数量与恢复后 `len(Trades)` 一致，确认只有持久化事件产生对应 Trade，没有额外撮合结果。

`TestNoRematchAssertionValidAndDetectsChanges` 验证基线通过，并能检测：额外 Trade、Trade 内容改变、历史 TradeID 缺失、NextTradeID 改变、Event cursor 改变、历史订单字段改变。

---

## 6. 跨平台限制

- 调查结果：
  - `wal/lock_unix.go` 使用 `syscall.Flock`，支持平台：`linux || darwin || freebsd || netbsd || openbsd || dragonfly`。
  - `wal/lock_other.go` 在其余平台明确返回 `wal.ErrLockUnsupported`。
  - 当前环境：`linux/amd64`、Go `1.23.3`。
- 处理方式：
  - `crash_helper_unix_test.go` 使用与 `wal/lock_unix.go` 完全一致的构建标签，仅在这些 Unix 平台编译并运行真实 SIGKILL 子进程测试。
  - `crash_helper_other_test.go` 使用互补构建标签，在其余平台显式 `t.Skipf` 输出当前 GOOS 与支持列表；不会将 SIGKILL 测试伪装为通过，也不会因缺少 `syscall.Flock`/`SIGKILL` 编译失败。
  - 已执行 `GOOS=windows GOARCH=amd64 go test -c -o /tmp/... ./engine` 验证其他平台测试编译通过（仅 `crash_helper_unix_test.go` 被排除，`crash_helper_other_test.go` 生效），并删除临时交叉编译产物。
- 平台风险：Windows 等非 Unix 平台当前 WAL 文件锁本身不支持（`ErrLockUnsupported`），真实 SIGKILL 崩溃测试无法在这些平台执行；后续阶段在非 Unix 平台应继续显式跳过并记录，不宣称通过。

---

## 7. Helper 自身测试结果

新增自测（均不使用随机 sleep 同步）：

| 测试 | 验证内容 | 结果 |
|---|---|---|
| `TestCrashHelperWALBeforeApplyRecovers` | 子进程在 WAL Append+fsync 成功后、ApplyBatch 前被 SIGKILL；父进程校验被 SIGKILL 终止并重启 Engine，恢复订单/部分成交/Trade/游标/幂等元数据；WAL 中 `TradeExecuted` 事件数=恢复 Trade 数=1 | PASS |
| `TestCrashHelperApplyAfterBeforePublishRecovers` | 子进程在 `ApplyBatch` 成功得到 next 后、`StateStore.Store` 前被 SIGKILL；重启从 WAL 恢复一致 StateStore（无半发布） | PASS |
| `TestCrashHelperSnapshotFaultPoints/snapshot_temp_partial` | 子进程在临时 Snapshot 文件部分写入时 SIGKILL；旧正式 Snapshot 字节不变、残留 `.snapshot.tmp-*`；重启忽略临时文件并由旧 Snapshot+WAL 恢复一致 StateStore | PASS |
| `TestCrashHelperSnapshotFaultPoints/snapshot_before_rename` | 子进程在 rename 前 SIGKILL；旧正式 Snapshot 不变、临时文件残留；重启恢复一致 StateStore | PASS |
| `TestCrashHelperSnapshotFaultPoints/snapshot_after_rename_before_dir_sync` | 子进程在 rename 后父目录 fsync 前 SIGKILL；正式 Snapshot 为新状态（seq=2, orders=2）；重启恢复一致 StateStore | PASS |
| `TestCrashHelperProcess`（正常模式） | 未设置 helper 环境变量时不执行故障逻辑 | PASS |
| `TestStateAssertionHelpersValidAndDetectMutations` | 健康复合状态通过对象图与全字段比较；18 种定向突变全部被检测（含指针身份/索引/顺序/TotalVolume/Trade/FilledSize/游标/幂等元数据） | PASS |
| `TestNoRematchAssertionValidAndDetectsChanges` | 历史成交不变量基线通过；6 种重撮合/篡改场景全部被检测 | PASS |

验收命令实际结果：

```
$ go test -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	0.406s
ok  	github.com/cloakscn/crypto-exchange/domain	0.006s
ok  	github.com/cloakscn/crypto-exchange/engine	1.507s
ok  	github.com/cloakscn/crypto-exchange/orderbook	10.033s
ok  	github.com/cloakscn/crypto-exchange/wal	0.231s

$ go test -race -count=1 ./...
ok  	github.com/cloakscn/crypto-exchange	1.450s
ok  	github.com/cloakscn/crypto-exchange/domain	1.031s
ok  	github.com/cloakscn/crypto-exchange/engine	2.822s
ok  	github.com/cloakscn/crypto-exchange/orderbook	11.052s
ok  	github.com/cloakscn/crypto-exchange/wal	2.357s

$ go vet ./...
（无输出，退出码 0）
```

额外验证：`GOOS=windows GOARCH=amd64 go test -c -o /tmp/crypt-exchange-engine-windows.test.exe ./engine` 编译通过（随后删除临时文件）。

---

## 8. 生产代码是否发生修改

**没有修改任何生产代码**。新增文件仅为：

- `engine/crash_helper_unix_test.go`（测试文件）
- `engine/crash_helper_other_test.go`（测试文件）
- `engine/state_assert_test.go`（测试文件）
- `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_6_A_TEST_INFRASTRUCTURE_V1.md`（文档）

未修改 `domain/`、`orderbook/`、`wal/` 生产代码、`engine/` 生产代码、`main.go`、`server.go`、WAL 帧格式、Snapshot 格式、HTTP API、`go.mod`；未引入第三方依赖；未实施阶段 B—E。

---

## 9. Git 状态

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

- 已跟踪文件 `CHANGELOG.md`、`engine/engine.go`、`main.go` 的 `M` 状态及既有未跟踪目录/文件均为阶段 2.3.2—2.3.5 基线，本阶段未修改它们。
- 本阶段新增未跟踪文件：`engine/crash_helper_unix_test.go`、`engine/crash_helper_other_test.go`、`engine/state_assert_test.go`、`docs/STAGE2_3_6_A_IMPLEMENTATION_REPORT.md`。
- 未提交、未推送、未部署；未进入阶段 B，等待审核。


---

## 文档整理后的阶段定位

A 阶段交付测试基础设施，不等于 WAL/Snapshot 故障场景已全部执行。实际场景结果见 B、C 实施报告；平台不支持的子进程崩溃测试必须按报告标记 Skip/UNKNOWN。

**证据边界：**本节仅为跨文档导航，不增加新的测试结果，不改变原报告记录的 Commit、测试命令、执行环境或历史 Git 状态。真实断电、OS/内核崩溃和硬件缓存丢失不得从 SIGKILL 测试外推。
