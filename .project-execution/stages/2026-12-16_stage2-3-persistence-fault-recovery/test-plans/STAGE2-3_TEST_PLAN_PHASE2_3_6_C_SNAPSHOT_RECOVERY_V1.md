> **文档控制（Stage 2 文档整理副本）**  
> - 文档类型：Stage 2.3.6-C 最终测试计划。  
> - 证据边界：C 阶段测试规格与验收条件；计划中的场景不自动代表已执行，必须与 C 阶段实施报告逐项核对。  
> - 结果口径：测试计划定义预期，不构成测试已通过的证据；测试结果必须以对应实施报告的实际执行记录为准。  
> - 故障分类：PASS / FAIL / UNKNOWN / NOT COVERED 必须分别使用；SIGKILL 不等于 OS 崩溃或真实断电；Rename 成功不证明目录项已持久化。  
> - 权威关系：后续专项计划与实施报告用于补充或修订早期计划；Stage 3 冻结文档定义当前 Stage 3 约束，不追溯改写 Stage 2 历史记录。  
> - 阶段流转说明：文中“等待审核/不进入下一步骤”等表述仅记录该报告编写时的历史节点，不代表当前仍停留在该阶段；后续推进状态以文末跨文档定位及后续实施/审查报告为准。  


---

# crypt-exchange 阶段二 · 步骤 2.3.6-C 测试计划：Snapshot 与 WAL 组合恢复

> 日期：2026-12-17  
> 当前阶段状态：**阶段 2.3.6-C 测试计划修订版（基于架构审核结果）；本次仅修改本测试计划文档，未实施任何测试代码，未修改任何生产代码、现有测试、配置、依赖或其他文档**。  
> 范围：阶段 2.3.6-C 仅设计 Snapshot 与 WAL 组合恢复的专项测试；不修改生产业务逻辑、WAL 帧格式、Snapshot 格式、HTTP API；不实现 Snapshot 格式/协议变更、WAL 轮转、自动 Snapshot 调度或历史清理；不进入阶段 D；不提交、不推送、不部署。  
> 所有项目路径均以 `/data/workspace/tmp/crypt-exchange` 为根。本文所有图示均为 Mermaid。

---

## 1. 阶段目标和范围

### 1.1 目标

建立可重复、确定性、可审计的 Snapshot 与 WAL 组合恢复专项测试，验证：

1. Snapshot 保存前、临时文件写入中、read/fsync/close/rename/父目录 fsync 前后的崩溃安全性（C1—C4）。
2. Snapshot 与 WAL 同时存在时的启动恢复、Replay 起始序号与一致性边界（C5—C6）。
3. 完整多市场、多订单、多 Trade、撤单、FIFO、幂等重放/冲突状态恢复（C7）。
4. Snapshot 损坏、Payload 截断、版本/Schema 不匹配、不变量失败及临时文件残留边界（C8）。
5. 并发 SaveSnapshot 与并发命令提交下不可变捕获、串行化与 WAL 游标一致性（C9）。
6. 复用阶段 A 的真实子进程 SIGKILL 基础设施，不依赖随机 sleep，明确每个崩溃点的持久化边界，并验证子进程和临时目录清理（C10）。

### 1.2 本阶段（计划阶段）允许与禁止

允许：

- 只读调查现有实现、测试、文档与 Git 状态。
- 按架构审核结果修订 C1—C10 测试矩阵、故障注入点、预期磁盘/WAL/Snapshot 状态、重启恢复行为、独立状态比较方法、执行顺序和已确定设计决策。
- 修订本测试计划文档 `.project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/test-plans/STAGE2-3_TEST_PLAN_PHASE2_3_6_C_SNAPSHOT_RECOVERY_V1.md`。

禁止（本次不执行）：

- 修改生产代码、测试代码、配置、依赖或其他文档。
- 实施 C 阶段测试；进入阶段 D；修改 WAL/Snapshot 格式或 HTTP API；提交、推送、部署。

### 1.3 核心原则（架构审核确认）

- 恢复预期必须来自**独立参考路径**（真实 WAL `ReadAll`/`ReadFrom` + `domain.StateStore.ApplyBatch`，或独立重建的 Snapshot 前缀 + 后续 WAL 批次），**不得从被测 Engine 的恢复后 StateStore 复制预期状态**。
- 所有恢复测试必须使用阶段 A 独立断言：`checkStateEqual`、`checkStateGraph`、`checkNoRematch`（及 `assert*` 包装），不得只验证数量、ID 或 HTTP 返回值。
- 明确区分：**进程 SIGKILL**（仅模拟进程被强制终止）、**函数返回文件写入/fsync/close/rename/目录 fsync 错误**、**OS/内核崩溃**、**真实断电**、**硬件写缓存丢失**、**目录项持久性**。**SIGKILL 不等于 OS/内核崩溃，也不等于真实断电**；OS/内核崩溃、真实断电、硬件写缓存丢失及目录项持久性不能由现有 SIGKILL 测试证明，未实际验证的故障模型必须标记 **UNKNOWN** 或 **NOT COVERED**，不得标记 **PASS**；不得将 OS 崩溃与真实断电混为一个已验证场景。
- 所有等待使用 readiness/hold pipe、channel、barrier、文件存在性/进程退出状态和显式有界超时，**不使用固定 `time.Sleep` 或随机 sleep 作为同步机制**；超时仅作为失败保护；子进程必须验证由 SIGKILL 异常终止。
- 任何非法/不可能的 Snapshot-WAL 序号关系按现有实现预期为**拒绝启动**（具体 sentinel error）；正式 Snapshot 损坏必须启动失败，不允许静默回退全量 WAL Replay。
- 临时 Snapshot 文件 `.snapshot.tmp-*` 在启动时被忽略，不自动清理、不 promote 为正式 Snapshot、不报错；测试仅验证既有策略，不新增清理功能。
- 错误断言使用 `errors.Is` 匹配稳定 sentinel/错误分类（必要时检查包装错误链），**不依赖完整错误字符串匹配**。
- 架构审核原待确认项已全部关闭为 §10 的已确定设计决策；实施阶段按此执行，如遇生产缺陷应停止并单独报告审批。

---

## 2. 当前 Snapshot/WAL 实现调查结果

### 2.1 文件与代码位置

| 项目 | 当前实现 | 位置 |
|---|---|---|
| Snapshot 路径 | 固定 `<absWALPath>.snapshot`，单代正式文件，旧文件不自动保留 | `engine/snapshot.go:49 SnapshotPathForWAL` |
| Snapshot 格式 | 16B 大端头：Magic `"CXSN"`、SnapshotVersion=1、SchemaVersion=1、Flags(uint16)、PayloadLength(uint32)、CRC32(uint32)，后接 UTF-8 JSON payload；`MaxSnapshotPayloadSize=64 MiB`，`MaxSnapshotFileSize=16+64 MiB` | `engine/snapshot.go:15-45,364 buildSnapshotRecord` |
| Snapshot 字段 | Snapshot/Schema 版本、LastAppliedWALSequence/CommandSequence/EventSequence、NextOrderID、NextTradeID、LastPlacementSeq、MarketSpecs、全部 Orders（含 Limit 重建信息）、Trades、Orderbooks 档位顺序/订单 ID、IdempotencyIndex 完整元数据（含 RequestHash、OriginalResponseSummary、MatchesSummary、ExpiresAt、RetentionPolicy 等） | `engine/snapshot.go:53-120,198 encodeSnapshotPayload` |
| 加载校验 | Stat 长度上限/最小头、Magic、Header Version/Schema、Flags、PayloadLength、精确文件长度、CRC32、JSON、payload 版本/Schema、重复/缺失实体、指针/索引重建；`decodeSnapshotPayload` 最终调用 `ValidateInvariants` | `engine/snapshot.go:436 loadSnapshot,490 decodeSnapshotPayload` |
| 保存入口 | `Engine.SaveSnapshot()` 先 `snapshotMu.Lock()`，再检查 closed 与 `e.state.Load()` 捕获不可变 StateStore，再在锁内调用 `saveSnapshotFile`；不阻塞 Engine 命令 goroutine | `engine/snapshot.go:171 SaveSnapshot` |
| 原子保存流程 | `encodeSnapshotPayload` → `buildSnapshotRecord` → 同目录 `createTemp`（`base+".tmp-*"`）→ `writeFile`（`writeFull` 处理短写）→ `syncFile`（fsync 临时文件）→ `closeFile` → `rename` 替换正式文件 → `syncDir`（父目录 fsync） | `engine/snapshot.go:385 saveSnapshotFile` |
| 错误清理策略 | **rename 前**任一步函数返回错误：关闭并删除临时文件，旧正式 Snapshot 保持不变（或不存在）。**rename 失败**：旧正式 Snapshot 不变、清理临时文件。**rename 成功后父目录 fsync 失败**：返回错误但不回滚；正式 Snapshot 已通过 rename 替换为新内容。 | `engine/snapshot.go:385-433` |
| 崩溃后临时文件策略 | 进程在临时文件创建/写入/fsync/close 后、rename 前被 SIGKILL 时无法执行 defer/清理，临时文件 `.snapshot.tmp-*` 会残留。启动 `loadSnapshot` 只打开精确正式路径，不扫描/加载/删除临时文件；无自动 promote/清理逻辑。 | `engine/snapshot.go:436 loadSnapshot`；`engine/persistence.go:98 loadStartupState` |
| 启动恢复 | `openEngineWithMarketSpecs` 先 `wal.Open(absPath)` 获取独占锁并扫描校验全量 WAL；`loadStartupState`：Snapshot 缺失→空 StateStore + snapshotSeq=0；存在→严格加载、校验 MarketSpecs 与 Engine 配置一致、`snapshotSeq <= w.LastWALSequence()`（否则 `ErrSnapshotWALSequenceAhead`）；`replayWALFrom` 若 `snapshotSeq < lastWAL` 调用 `w.ReadFrom(snapshotSeq+1)`，全量校验全部 WAL 后过滤返回 `WALSequence >= snapshotSeq+1`，逐条 `state.ApplyBatch`，校验 `LastAppliedWALSequence == lastWAL`；全部成功后才发布并启动 Engine goroutine | `engine/persistence.go:43,98,118`；`wal/wal.go ReadFrom` |
| Snapshot 损坏策略 | 正式 Snapshot 存在但任何加载/校验/不变量错误均返回明确 sentinel error，Engine 不 Ready；默认 fail-fast，不静默回退全量 WAL Replay、不自动创建空状态；仅人工显式移除损坏 Snapshot 后才允许全量 WAL Replay（文档化的手工恢复路径） | `engine/persistence.go:98-115`；`engine/snapshot_test.go:890` |
| WAL 锁/平台 | WAL 使用 Unix `flock` 独占锁，支持平台 `linux || darwin || freebsd || netbsd || openbsd || dragonfly`；其他平台返回 `wal.ErrLockUnsupported` | `wal/lock_unix.go`、`wal/lock_other.go` |
| 公开展示接口 | `Engine.SaveSnapshot()`、`Engine.SnapshotPath()`、`OpenEngine`/`OpenEngineWithMarketSpecs`；无自动定时/后台 Snapshot 调度、无 WAL 轮转、无历史删除、无多代 Snapshot 选择/清理 | `engine/snapshot.go`、`engine/persistence.go` |

> **术语约定（F3）**：`snapshot_before_rename`、`snapshot_after_rename_before_dir_sync`、`snapshot_temp_partial` 等名称是 `engine/crash_helper_unix_test.go` 中的 `crashPoint` 常量/崩溃点值；子进程测试通过覆盖生产 `snapshotHooks` 的 `rename`、`syncDir`、`writeFile` 字段到达对应边界，它们**不是**生产 `snapshotHooks` 的字段名。生产 `snapshotHooks` 字段为 `createTemp`、`writeFile`、`syncFile`、`closeFile`、`rename`、`syncDir`、`remove`（`engine/snapshot.go:122-129`）。`defaultWrite(f, data)` 在本文仅作为“捕获的原始 `hooks.writeFile` / `defaultSnapshotHooks().writeFile`”的示例称呼，**生产代码不存在名为 `defaultWrite` 的导出函数**（`engine/snapshot.go:148-169`）。

### 2.2 当前已有相关测试与可复用基础设施

| 测试/辅助 | 当前覆盖 | 对 C 阶段的启示/缺口 |
|---|---|---|
| `engine/snapshot_test.go:TestSnapshotEmptyStateSaveAndLoad` | 空状态 Snapshot 保存/加载 | C1/C5 可复用 fixture |
| `TestSnapshotFullStateRestoresOrdersTradesIdempotencyAndMultiMarket` | ETH/BTC 多市场、订单/成交/撤单/Trade/幂等索引/游标完整状态 | C7 需进一步补充多档、多 Trade、FIFO、冲突/重放组合及独立参考对比 |
| `TestSnapshotAppendWALAfterSnapshotAndRestart` | Snapshot@1 后追加 WAL@2/3，重启增量 Replay | C5/C6 需明确证明 Snapshot 之前记录不重复 Apply、独立参考、更多游标边界 |
| `TestSnapshotSaveFailureAtomicityAndCleanup` | createTemp/write/短写/fsync/close/rename/父目录 fsync 函数返回错误路径；旧/新 Snapshot 状态与临时清理 | C2/C3/C4 需区分真实 SIGKILL 与错误返回；父目录 fsync 失败的新 Snapshot 状态 |
| `TestSnapshotSaveConcurrentWithWrites` | Snapshot 保存阻塞期间并发 5 笔限价+撤单成功；snapshot=initialState，重启=finalState | C9 需独立参考前缀/全量对比、更多命令及更强断言；去掉不必要的 sleep 同步 |
| `TestConcurrentSaveSnapshotSerializedAndNewestWins` | 两次并发 SaveSnapshot 串行化，最终 Snapshot=newestState | C9 已确定**全部移除固定 `time.Sleep`**，改用确定性 channel/barrier 同步；并加入 WAL 前缀独立参考/重启断言、Close 与 SaveSnapshot 并发边界 |
| `TestSnapshotMissingFullReplay` | Snapshot 缺失及删除后全量 Replay，不自动创建 Snapshot | C1/C8 可复用 |
| `TestSnapshotFileValidationErrors` | CRC/魔数/头版本/头 Schema/payload 版本/Schema/截断/尾随/短于头/payloadLength 超限/超大文件/非法 JSON/NextOrderID=0 | C8 需增加更多 Snapshot 不变量变异（Limit.TotalVolume、Trade/订单汇总、指针/索引/幂等异常）及显式 fail-fast 断言 |
| `TestSnapshotCorruptionRecoveryPolicyAndFullReplayFallback` | CRC 损坏 fail-fast、文件不变、锁释放；人工移除损坏 Snapshot 后全量 Replay | C8 需保留既有策略，不引入自动 fallback |
| `TestSnapshotWALBoundaryFailures` | Snapshot ahead/gap/replay apply failure | C6 需补充 lag/equal/后续记录游标/幂等跨边界及“拒绝启动而非跳过”明确断言 |
| `TestSnapshotSaveFailureDoesNotAffectCommittedTrades` | Snapshot 保存错误不影响已提交交易 | C9/C1 可复用 engine 健康断言 |
| 阶段 A `engine/crash_helper_unix_test.go` | 已有 SIGKILL 故障点：`snapshot_temp_partial`（`writeFile` 写一半后阻塞）、`snapshot_before_rename`（`rename` 前阻塞，此时 fsync+close 已完成）、`snapshot_after_rename_before_dir_sync`（`syncDir` 前阻塞）；与既有 WAL 崩溃点 `wal_append_before_apply`、`apply_after_before_publish`、`after_committed_commands`；父进程验证 SIGKILL 和清理 | 已确定测试边界映射：C1 新增 `snapshot_before_save`；C2 新增/参数化 `snapshot_temp_partial_header`、`snapshot_temp_partial_payload`（现有 `snapshot_temp_partial` 仅覆盖完整帧头+半 Payload，不冒充 Header 部分写）；C3 直接复用 `snapshot_before_rename`（位于 fsync 成功后、rename 调用前；close 已完成，不冒充 fsync 后 close 前边界）；C4 复用 `snapshot_after_rename_before_dir_sync`；C5-b 复用 `after_committed_commands` + 父进程预置 Snapshot |
| 阶段 A `engine/state_assert_test.go` | `checkStateGraph`/`assertStateGraph`（独立于 `ValidateInvariants` 的完整对象图/字段检查）、`checkStateEqual`/`assertStateEqual`、`checkNoRematch`/`assertNoRematch`；已覆盖 MarketSpecs、Orders 全字段、Limit/Order 指针身份、AskLimits/BidLimits、价格/FIFO/TotalVolume、Trades 全字段、FilledSize-Trade 汇总、全部游标、Idempotency 元数据 | C 阶段全部恢复测试必须使用 |
| 阶段 B `engine/persistence_test.go:replayWALReferenceForTest` | 独立读取真实 WAL `Open/ReadAll` + `domain.StateStore.ApplyBatch` 构建参考状态（不经过 Engine 恢复、不撮合） | C 阶段扩展为多市场规格与 Snapshot 前缀 + WAL 尾部参考 |

### 2.3 调查识别的当前可见缺口

1. **C1 无现有崩溃点**：阶段 A 的 Snapshot 崩溃点均在 `SaveSnapshot` 执行到 `writeFile`/`rename`/`syncDir` 之后，缺少“已打开 Engine/已存在旧 Snapshot，但尚未调用 SaveSnapshot 前 SIGKILL”的显式点。
2. **C2 临时文件部分写未区分帧头/Payload**：当前 `snapshot_temp_partial` 只写完整记录的前半字节（具体是完整 16B 头+约半 payload），未单列“帧头部分写”；临时文件残留后的启动忽略策略虽由 Stage A 测试部分验证，但缺少完整 C2/C8 矩阵的显式断言与清理策略说明。
3. **C3 错误返回与 SIGKILL 边界未系统并列**：现有错误注入测试覆盖 fsync/close/rename 错误，现有 SIGKILL 崩溃点 `snapshot_before_rename` 在 fsync+close 后、rename 前；已确定 C3 使用该点覆盖“fsync 后、rename 前”边界，并将函数错误返回作为独立对照。不将 `snapshot_before_rename` 冒充“fsync 后、close 前”窗口；该相邻窗口当前无独立 `snapshotHooks` 钩子，不在 C 阶段必需测试边界内（仅在风险/边界说明中列出）。
4. **C4 故障模型无法由 SIGKILL 证明**：现有 crash helper 崩溃点 `snapshot_after_rename_before_dir_sync` 只证明同一运行系统 VFS 中 rename 后正式 Snapshot 可见；SIGKILL 仅模拟进程被强制终止，**不等于 OS/内核崩溃，也不等于真实断电**；无法模拟 OS/内核崩溃、真实断电、硬件写缓存丢失或目录项/文件数据丢失，需将上述故障模型分别标为 **UNKNOWN/NOT COVERED**，另以“旧/新/缺失 Snapshot”磁盘状态矩阵仅做构造状态的等价恢复验证。
5. **C5/C6 独立参考与“Snapshot 前记录不重放”证据需加强**：现有测试主要比较最终状态与旧测试 snapshot；未系统证明 Snapshot 之前 WAL 批次未 Apply（例如构造结构合法但若从 seq=1 全量 Apply 会失败的旧批次，确认 Snapshot 启动成功且值来自 Snapshot），也未覆盖 Snapshot 游标 lag/equal/ahead/gap/尾部语义失败的完整矩阵及跨边界的全部游标/幂等原始结果。
6. **C7 完整交易矩阵仍缺部分组合**：现有 Snapshot 测试覆盖 ETH/BTC 多市场、单档/跨市场成交等，但多档扫单多笔 Trade、部分成交后撤单、同价 FIFO 多订单、重复幂等请求 + 同 Key 不同 Hash 冲突 + 跨 Snapshot 幂等重放组合尚未系统化以独立参考全字段对比。
7. **C8 不变量变异覆盖不完整**：目前非法状态用例主要 NextOrderID=0；未覆盖 Limit.TotalVolume 不等、订单/成交账本不一致、订单簿指针/索引异常、幂等索引异常等。
8. **C9 并发测试含固定 `time.Sleep(100ms)`**：现有并发 SaveSnapshot 测试使用固定 sleep 检查串行化；已确定决策：**C 实施/修订后的 C9 设计全部改为确定性 channel/barrier 同步（hook 进入/释放信号、启动 barrier、完成 channel；超时仅作失败保护），不再保留固定 Sleep**。并发保存后的状态验证统一使用阶段 A 断言与独立 WAL 前缀参考；Close 与 SaveSnapshot 并发边界纳入 C9。
9. **C10 证据需汇总**：需要明确每个真实 SIGKILL 点的具体持久化边界、父进程磁盘/重启校验、退出信号断言、子进程/临时目录清理，并明确 SIGKILL 只模拟进程强制终止，不等价于 OS/内核崩溃、真实断电、硬件写缓存丢失或目录项持久性（均 UNKNOWN/NOT COVERED）。
10. **C5 历史 WAL 批次语义不可重放设计**：已确定使用“结构合法但在当前状态下语义不可重放”的历史批次（保持帧头/CRC/JSON/WALSequence 合法性，详见 §3.6 与 §10 决策 5）证明 Snapshot@S 之前的 WAL 不会被 Apply。

---

## 3. C1—C10 测试矩阵

### 3.1 通用记录字段（每项测试均须填写/断言）

为避免混淆，本计划每个用例均按以下 10 项定义（矩阵表中以列对应）：

1. **测试前状态**：WAL/正式 Snapshot 的序号与内容、是否有旧 Snapshot、当前内存/待保存状态、使用的 MarketSpecs、幂等/交易数据前提。
2. **注入故障位置**：具体 hook/文件/崩溃点（例如 `snapshotHooks.writeFile`、`rename`、`syncDir`、子进程 `snapshot_before_save`、对正式 Snapshot 字节的手工变异位置等）。
3. **崩溃或错误的具体方式**：真实 SIGKILL；函数返回 `error`（写入/fsync/close/rename/父目录 fsync）；人工磁盘字节修改等；不得混称。
4. **预期磁盘文件状态**：正式 Snapshot 字节/是否存在/可加载性、临时文件 `.snapshot.tmp-*` 是否存在/内容状态、WAL 文件字节是否变化、是否残留。
5. **预期 WAL 序号**：WAL 最后有效序号 `N`、记录数、`ReadFrom(startSeq)` 返回范围、`LastAppliedWALSequence`。
6. **预期 Snapshot 游标**：正式 Snapshot 的 `LastAppliedWALSequence`（`S`）、其内部 `LastAppliedCommandSequence`/`LastAppliedEventSequence`/`NextOrderID`/`NextTradeID`/`LastPlacementSeq` 与所代表状态。
7. **重启恢复结果**：`OpenEngine` 成功/失败及错误类型；成功时使用的 Snapshot 游标、Replay 起始序号、是否全量 Replay；最终 StateStore 中订单/订单簿/Trade/幂等/游标预期；是否未重撮合。
8. **独立状态比较方法**：通过独立 WAL 参考（`wal.Open`+`ReadAll`/`ReadFrom`+`domain.StateStore.ApplyBatch`）或 Snapshot 前缀 + 后续 WAL 独立构建期望；调用 `checkStateGraph`、`checkStateEqual`、`checkNoRematch`（必要时参考状态前缀单独断言）；失败启动时用 sentinel error + nil Engine + 文件不变 + 锁释放验证。
9. **是否真实 SIGKILL**：明确 `是`（独立子进程，readiness/hold pipe，父进程检查 `WaitStatus.Signaled()==true && Signal()==SIGKILL`）或 `否`（进程内确定性错误返回 / 文件状态构造）。
10. **无法模拟风险**：该用例不能证明的边界（OS/内核崩溃、真实断电、硬件写缓存丢失、目录项持久性、内核 syscall 中断、真实磁盘 EIO/ENOSPC 等；SIGKILL 只模拟进程被强制终止，不能证明上述模型，未实测项标记 UNKNOWN/NOT COVERED）。

### 3.2 C1：Snapshot 保存前崩溃

| 用例 | 1 前置状态 | 2 注入位置 | 3 故障/错误方式 | 4 预期磁盘状态 | 5 WAL 序号 | 6 Snapshot 游标 | 7 重启恢复结果 | 8 独立比较 | 9 真实 SIGKILL | 10 无法模拟风险 |
|---|---|---|---|---|---|---|---|---|---|---|
| **C1-a** 旧 Snapshot 存在，保存开始前崩溃 | 真实 WAL 有 3 条已提交批次（含限价/成交），正式旧 Snapshot `S=2` 合法完整；子进程打开 Engine 后（加载旧 Snapshot@2 + Replay WAL3，内存状态@3）尚未调用 `SaveSnapshot` | 新增崩溃点 `snapshot_before_save`：子进程 `OpenEngine` 成功并准备调用 `SaveSnapshot` 前 `signalReady`+hold | 真实子进程 SIGKILL；父进程收到 readiness 后 `syscall.Kill(SIGKILL)` 并验证异常退出 | 旧正式 Snapshot 字节完全不变（游标 2、可 `loadSnapshot`）；无新临时文件；WAL 字节完全不变（1..3 完整） | WAL 最后有效序号=3；`LastAppliedWALSequence` 重启后=3 | 正式 Snapshot 仍为旧游标 `S=2`；未被新状态覆盖 | `OpenEngine` 成功：加载旧 Snapshot@2 + `ReadFrom(3)` 恰好 1 条 WAL3 并 Apply 一次，最终状态=独立参考@3；订单/订单簿/Trade/幂等/全部游标一致；无重复应用 | 独立参考：`replayWALReferenceForTest`（真实 WAL 1..3 + `domain.ApplyBatch`，不复制被测 Engine）；`checkStateGraph`+`checkStateEqual`+`checkNoRematch` | **是** | SIGKILL 仅模拟进程被强制终止，不等于 OS/内核崩溃，也不等于真实断电；OS/内核崩溃、真实断电、目录项持久性、硬件写缓存丢失均 UNKNOWN/NOT COVERED；不验证旧 Snapshot 文件在真实磁盘损坏/掉电下的持久性；子进程 OpenEngine 读取未改动磁盘 |
| **C1-b** 无 Snapshot，首次保存开始前崩溃 | 真实 WAL 有 3 条已提交批次；无正式 Snapshot 文件；子进程打开 Engine 后准备首次调用 `SaveSnapshot` 前 | 同 `snapshot_before_save`（无旧 Snapshot fixture） | 真实子进程 SIGKILL（同 C1-a） | 正式 Snapshot 仍不存在；无临时文件；WAL 字节保持 1..3 | WAL 最后有效序号=3 | 无 Snapshot（snapshotSeq=0） | `OpenEngine` 成功：无 Snapshot 走全量 Replay 1..3，最终状态=独立参考@3；启动不自动创建 Snapshot 文件；无重复应用 | 独立参考同上；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`；断言 Snapshot 路径仍 `os.ErrNotExist` | **是** | 同 C1-a；未验证掉电/文件系统损坏 |

### 3.3 C2：Snapshot 临时文件写入过程中崩溃

| 用例 | 1 前置状态 | 2 注入位置 | 3 故障/错误方式 | 4 预期磁盘状态 | 5 WAL 序号 | 6 Snapshot 游标 | 7 重启恢复结果 | 8 独立比较 | 9 真实 SIGKILL | 10 无法模拟风险 |
|---|---|---|---|---|---|---|---|---|---|---|
| **C2-a** 临时文件帧头部分写后 SIGKILL | 正式旧 Snapshot `S=2` 有效；WAL 1..3 完整；子进程打开 Engine 状态@3 后调用 `SaveSnapshot`，快照将捕获@3 | `snapshotHooks.writeFile`（新增点/参数 `snapshot_temp_partial_header`）：仅向临时文件写入有效记录前缀的前 `< 16B`（如 8B 帧头部分）；写后 `signalReady`+hold | 真实 SIGKILL；父进程验证 SIGKILL | 旧正式 Snapshot 字节完全不变（可加载@2）；同目录存在 `.snapshot.tmp-*` 部分帧头文件（大小 <16B，不是合法 Snapshot）；WAL 1..3 字节不变；无重命名 | WAL 1..3；最后有效=3 | 正式 Snapshot 游标仍为旧 `S=2`；临时文件不是正式 Snapshot | `OpenEngine` 成功：忽略临时文件，加载旧 Snapshot@2 + Replay 3 一次=独立参考@3；临时文件不阻塞加载、不被 promote 为正式文件；临时文件保持残留（现有实现不自动清理） | 独立参考 WAL 1..3；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`；断言旧 Snapshot 字节相等、临时文件存在且不可被 `loadSnapshot` 用作正式文件 | **是** | SIGKILL 仅模拟进程被强制终止，不等于 OS/内核崩溃，也不等于真实断电；不模拟断电/页缓存丢失；仅验证同机文件系统可见的部分写入形态；OS/内核崩溃、真实断电、目录项持久性、硬件写缓存丢失均 UNKNOWN/NOT COVERED；不覆盖磁盘满/内核 I/O 错误 |
| **C2-b** 临时文件 Payload 部分写后 SIGKILL | 同 C2-a（旧 Snapshot@2、WAL 1..3、待保存状态@3） | `snapshotHooks.writeFile`（现有 `snapshot_temp_partial` 语义需扩展/新增 `snapshot_temp_partial_payload`）：写完整 16B 头 + 部分 payload（>16B 且 <完整记录长度），随后阻塞 | 真实 SIGKILL | 旧正式 Snapshot 不变（@2，可加载）；临时文件含完整 16B 头+半 payload（CRC 不完全/不可作为合法正式 Snapshot）；WAL 1..3 不变 | WAL 1..3；最后有效=3 | 正式 Snapshot 游标仍为旧 `S=2` | 重启加载旧 Snapshot@2 + Replay WAL3=独立参考@3；半写临时文件被忽略；不重复应用；后续 SaveSnapshot 成功生成新正式 Snapshot（新临时文件命名不冲突） | 独立参考 WAL 1..3；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`；临时文件字节/头校验；重启后尝试新 SaveSnapshot 并加载验证 | **是** | 同 C2-a；临时文件持久性未验证真实掉电 |
| **C2-c** 无旧 Snapshot 时临时文件残留在启动时被忽略 | 无正式 Snapshot；WAL 1..3 完整；子进程状态@3 调用 `SaveSnapshot` 并在临时文件部分写入后崩溃 | 同 C2-a/C2-b（无旧 Snapshot fixture） | 真实 SIGKILL | 正式 Snapshot 仍不存在；仅存在 `.snapshot.tmp-*` 半写临时文件；WAL 1..3 不变 | WAL 最后有效=3 | 无正式 Snapshot（snapshotSeq=0） | `OpenEngine` 成功：忽略临时文件，空状态全量 Replay 1..3=独立参考@3；不误把临时文件当 Snapshot；启动不自动创建/清理正式 Snapshot；临时文件残留策略与现有实现一致（不自动删除） | 独立参考 WAL 1..3；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`；断言 Snapshot 路径仍不存在、临时文件仍在且无副作用 | **是** | 同 C2-a；启动清理策略为“忽略不清理”，不含自动垃圾回收需求 |

### 3.4 C3：Snapshot 文件 fsync 后、rename 前崩溃

| 用例 | 1 前置状态 | 2 注入位置 | 3 故障/错误方式 | 4 预期磁盘状态 | 5 WAL 序号 | 6 Snapshot 游标 | 7 重启恢复结果 | 8 独立比较 | 9 真实 SIGKILL | 10 无法模拟风险 |
|---|---|---|---|---|---|---|---|---|---|---|
| **C3-a** 完整临时文件 fsync 后、rename 前 SIGKILL | 旧正式 Snapshot `S=2`；WAL 1..3 完整；子进程状态@3 调用 `SaveSnapshot` | **指定边界**复用现有 crash helper 崩溃点 `snapshot_before_rename`（覆盖生产 `snapshotHooks.rename`）：在 `writeFile` 完成、`syncFile` fsync 成功、`closeFile` 成功后，替代 `hooks.rename` 内 `signalReady`+hold，阻止真正 `os.Rename`（此时已满足 fsync 完成且 rename 尚未调用；close 已完成，不宣称覆盖 fsync 后 close 前窗口） | 真实 SIGKILL；父进程验证 SIGKILL | 旧正式 Snapshot 字节保持不变（仍为@2）；临时文件完整写入并已 fsync/close（内容为合法记录@3 完整字节，但名称 `.snapshot.tmp-*`）；无 rename 发生；WAL 1..3 不变 | WAL 1..3；最后有效=3 | 正式 Snapshot 游标仍 `S=2`；临时文件完整@3 不能替代正式 Snapshot | `OpenEngine` 只读取正式路径，因此加载旧 Snapshot@2 + Replay WAL3 一次=独立参考@3；完整临时文件被忽略、不当作正式 Snapshot；不重复应用 | 独立参考 WAL 1..3；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`；旧正式 Snapshot 字节/游标不变；完整临时文件存在但未被使用 | **是** | SIGKILL 只模拟进程被强制终止，不等于 OS/内核崩溃，也不等于真实断电；不模拟掉电后临时文件/目录项缓存丢失；进程崩溃前文件已 fsync/close，但临时文件内容不验证掉电；fsync 后、close 前是相邻但不同边界，现有 crash helper 点未隔离该窗口，本测试不冒充覆盖 |
| **C3-c** fsync/close/rename 函数返回错误（非崩溃对照） | 旧 Snapshot@2、WAL1..3、状态@3 | 现有 `snapshotHooks.syncFile`/`closeFile`/`rename` 返回注入 error（不改正式文件）；注入 `writeFile`/`syncFile`/`closeFile`/`rename` 错误时保持默认 `closeFile`/`remove` 可用 | 确定性函数错误返回（进程存活，**非 SIGKILL**） | 旧正式 Snapshot 不变@2；临时文件按现有清理逻辑被尝试删除；**仅在默认 `closeFile`/`remove` hooks 或等价成功清理、目录正常可写可删、`remove` 实际返回 nil 且未额外注入 close/remove 失败时**断言无 `.snapshot.tmp-*` 残留；WAL1..3 不变 | WAL 最后有效=3 | 正式 Snapshot 仍@2 | Engine 未 fail-stop，后续 `SaveSnapshot` 可用；重启加载旧 Snapshot@2 + Replay 3=独立参考@3；错误被明确返回；**显式验证 `SaveSnapshot` 错误路径调用清理并检查临时 Snapshot 文件结果**（不能仅凭测试结束删除临时目录宣称资源已回收）；若注入 `remove` 错误、`closeFile` 错误且 fd 未关闭、`hooks.remove == nil` 或真实 EIO/ENOSPC，则预期/允许 temp 残留并标 UNKNOWN/NOT COVERED，不得断言无残留 | 独立参考 WAL1..3；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`；断言错误链、旧 Snapshot 字节不变；在默认清理前提断言无临时文件，其他失败路径断言资源状态并标 UNKNOWN | **否** | 注入 `writeFile`/`syncFile`/`closeFile`/`rename` error 不等于真实 ENOSPC/EIO；不与 SIGKILL 混淆；不模拟 OS/内核崩溃、真实断电或目录断电持久性；`remove` 返回错误/`closeFile` 错误且 fd 未关闭/`hooks.remove == nil`/真实 EIO/ENOSPC/rename 后目录 fsync 失败断电持久性均 UNKNOWN/NOT COVERED |

### 3.5 C4：Snapshot rename 后、父目录 fsync 前崩溃

| 用例 | 1 前置状态 | 2 注入位置 | 3 故障/错误方式 | 4 预期磁盘状态 | 5 WAL 序号 | 6 Snapshot 游标 | 7 重启恢复结果 | 8 独立比较 | 9 真实 SIGKILL | 10 无法模拟风险 |
|---|---|---|---|---|---|---|---|---|---|---|
| **C4-a** rename 后、父目录 fsync 前 SIGKILL（同机 VFS 观察） | 旧正式 Snapshot `S=2`；WAL 1..3 完整；子进程状态@3 调用 `SaveSnapshot` | 复用现有 crash helper 崩溃点 `snapshot_after_rename_before_dir_sync`（覆盖生产 `snapshotHooks.syncDir`）：实际 `hooks.rename` 已成功替换正式 Snapshot 后，替代 `hooks.syncDir` 内 `signalReady`+hold，阻止真正父目录 fsync | 真实 SIGKILL（仅模拟进程被强制终止）；父进程验证 SIGKILL | 同机文件系统 VFS 观察：正式 Snapshot 已是完整新文件@3（可 `loadSnapshot`，游标=3），旧文件内容不可见；临时文件已被 rename 消耗移除；WAL1..3 不变；**明确记录这是同一运行系统内的可见状态，不代表断电后目录项一定持久** | WAL 1..3；最后有效=3 | 正式 Snapshot 已为新游标 `S=3`（完整、可加载） | `OpenEngine` 加载新 Snapshot@3（`snapshotSeq=3==lastWAL`，无需 Replay WAL 尾部），恢复状态=独立参考@3；事件/Trade 不重复应用；再次重启一致 | 独立参考 WAL1..3；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`；`loadSnapshot` 校验新 Snapshot 游标/状态；断言 WAL 未被修改且无额外 Apply | **是** | **OS/内核崩溃、真实断电、硬件写缓存丢失与目录项持久性均 UNKNOWN/NOT COVERED**：SIGKILL 仅模拟进程被强制终止，不等于 OS/内核崩溃，也不等于真实断电；同一内核 VFS 通常可见 rename，但无法证明 OS 崩溃或断电后目录项保留新名还是旧名；不得据此宣称断电安全 |
| **C4-b** 父目录 fsync 函数返回错误（非崩溃） | 旧 Snapshot@2、WAL1..3、状态@3 | `hooks.syncDir` 在 rename 后返回注入 error | 确定性函数错误（**非 SIGKILL**） | 正式 Snapshot 已被 rename 替换为新@3 完整文件；无旧 Snapshot 保留（不回滚）；`SaveSnapshot` 返回错误不报告成功；WAL1..3 不变 | WAL 最后有效=3 | 正式 Snapshot=新@3 | Engine 未 fail-stop；重启加载新 Snapshot@3=独立参考@3；报告/测试明确“当前文件为新状态、无法回滚” | 独立参考 WAL1..3；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`；旧 Snapshot 字节不再存在/已改变；错误链断言 | **否** | 函数错误不等价于真实目录 fsync 设备失败；需区分“错误路径已知新文件存在”与断电不确定性 |
| **C4-c** 断电后可能目录状态矩阵（确定性磁盘构造，不模拟真实断电） | 同一 WAL 1..3 完整，准备三组独立目录：① 正式 Snapshot=新@3；② 正式 Snapshot=旧@2；③ 正式 Snapshot 缺失；可附带残留 `.snapshot.tmp-*` 变体 | 不注入崩溃；按实际磁盘字节构造三种可能状态（模拟“rename 已持久/rename 未持久旧文件仍在/无旧文件且 rename 丢失”三种磁盘事实） | 文件状态构造（**非 SIGKILL，非 OS/内核崩溃，非真实断电**） | 各目录只含对应正式 Snapshot/缺失 + 完整 WAL1..3；临时残留若存在不影响加载；正式 Snapshot 均完整合法或缺失 | WAL 1..3；有效最后序号=3 | 状态①新 Snapshot@3；状态②旧 Snapshot@2；状态③无 Snapshot（0） | 三种状态 `OpenEngine` 均成功且最终 StateStore 全部等于独立参考@3：①从 Snapshot@3 启动 0 条尾部 Replay；②旧@2+Replay(3) 一次；③全量 Replay(1..3) 一次；均无重复事件/重撮合 | 独立参考 WAL1..3；三种重启结果均 `checkStateGraph`+`checkStateEqual`+`checkNoRematch`；断言旧/新官方文件实际状态与预期一致 | **否** | **OS/内核崩溃、真实断电、硬件写缓存丢失与目录项持久性均 UNKNOWN/NOT COVERED**；无法保证真实文件系统在断电后只呈现这三种之一（可能丢失/零长度/目录损坏需文件系统/设备级故障注入）；这是构造磁盘状态的等价恢复测试，不是 OS 崩溃/断电证明 |

**C4 三种磁盘观察结果及恢复预期（架构审核确认，必须分别断言）**

| 磁盘观察状态 | 正式 Snapshot 文件实际内容 | Snapshot 游标 | WAL 内容/序号 | `OpenEngine` 恢复路径与预期结果 | 独立比较/断言 |
|---|---|---|---|---|---|
| **① 新 Snapshot 存在** | `rename` 已生效，正式 `.snapshot` 为完整新状态@N（原临时文件已消耗；同机 SIGKILL 在 C4-a 观察到） | `S_new=N` | WAL 1..N 完整、最后有效 N | 加载新 Snapshot@N；`snapshotSeq==lastWAL`，不重复 Apply 任何 WAL 记录；恢复状态=独立参考@N；无重复事件/Trade/重撮合 | `loadSnapshot` 校验游标=N/完整状态；`checkStateGraph`+`checkStateEqual(expected@N,restored)`+`checkNoRematch`；WAL 字节不变 |
| **② 旧 Snapshot 存在** | `rename` 未持久（或断电后仍呈现旧文件），正式 `.snapshot` 为完整旧状态@S | `S_old=S<N` | WAL 1..N 完整、最后有效 N | 加载旧 Snapshot@S + `ReadFrom(S+1)` 仅 Replay S+1..N 各一次；最终状态=独立参考@N；前段 1..S 不重复 Apply；无重撮合 | 旧 Snapshot 状态=独立参考 prefix@S；重启状态用 `checkStateGraph`+`checkStateEqual(expected@N,restored)`+`checkNoRematch`；断言 Replay 批次严格 S+1..N |
| **③ Snapshot 缺失** | 正式 `.snapshot` 不存在（无旧文件且 rename 未持久，或原本无旧 Snapshot）；即使存在 `.snapshot.tmp-*` 也被忽略 | 无（`snapshotSeq=0`） | WAL 1..N 完整、最后有效 N | 无正式 Snapshot：空 StateStore 执行全量 `ReadFrom(1)` Apply 1..N 各一次=独立参考@N；不得误加载临时文件；不允许静默错误；无重撮合 | 独立参考 WAL 1..N；`checkStateGraph`+`checkStateEqual(expected@N,restored)`+`checkNoRematch`；断言启动后 Snapshot 路径仍不存在（不自动创建） |

- **C4 故障模型边界声明（F2）**：
  - SIGKILL **只用于模拟进程被强制终止**。
  - **SIGKILL 不等于 OS/内核崩溃，也不等于真实断电**。
  - **OS/内核崩溃、真实断电、硬件写缓存丢失及目录项持久性，不能由现有 SIGKILL 测试证明**；未实际验证的故障模型必须标记 **UNKNOWN** 或 **NOT COVERED**，不得标记 **PASS**；不得将 OS 崩溃与真实断电混为一个已验证场景。
  - 上述三态是构造磁盘状态的等价恢复逻辑验证，不代表 OS 崩溃或真实断电只可能产生这三种状态；真实断电后目录项与数据可能丢失/零长度/损坏等，均不在 C4-a SIGKILL 证明范围内。

### 3.6 C5：Snapshot 与 WAL 组合恢复

| 用例 | 1 前置状态 | 2 注入位置 | 3 故障/错误方式 | 4 预期磁盘状态 | 5 WAL 序号 | 6 Snapshot 游标 | 7 重启恢复结果 | 8 独立比较 | 9 真实 SIGKILL | 10 无法模拟风险 |
|---|---|---|---|---|---|---|---|---|---|---|
| **C5-a** Snapshot@S + 多条后续 WAL，证明前段不重复应用（优雅重启） | 真实 WAL 1..3 提交市场状态（经 Engine 正常生成合法批次），保存正式 Snapshot@S=3（包含历史批次产生的最终状态）；继续提交 4 条 WAL 批次形成 4..7（跨限价/市价/撤单/幂等）；**在变异前**由原始 WAL 1..3 经独立 `wal.Open/ReadAll` + `domain.ApplyBatch` 构建并保存 `prefixState@3`；关闭 Engine 后 WAL 最后有效序号=7、Snapshot@3 状态与 prefixState@3 一致 | 对 WAL 中一条 `seq<=S` 的旧批次（如 seq=1）做**结构合法、语义不可重放变异**：只修改该批次 payload JSON 的 **top-level `commandSequence`**，使用**等长替换**（如原 `"commandSequence":1` 改为 `"commandSequence":9`），保持事件数据、Magic、帧头、Version、RecordType、Flags、PayloadLength、JSON 合法性、事件类型合法、header 与 payload 的 `WALSequence` 一致及 1..N 帧序号连续，仅因 payload 内容变化重新计算 CRC32；禁止修改事件字段/WALSequence/其它破坏帧结构或 JSON 的字段。**先验证结构**：通过**导出的 WAL API**（`wal.Open(path)` + `ReadAll()` 或 `Scan()`/`ReadFrom()`）成功校验全部 7 条并取回解码后的变异旧批次（验证 top-level `CommandSequence==9`），随后关闭该 WAL 句柄释放锁；再验证错误 Apply：取回解码旧批次分别对 `prefixState@3` 深拷贝及空 StateStore 调用 `domain.StateStore.ApplyBatch` 均返回 `errors.Is(err, domain.ErrInvalidSequence)`；最后从真实磁盘重启 Engine | 确定性文件字节变异 + 正常关闭重启（**非 SIGKILL**，无真实错误注入） | 正式 Snapshot@3 字节不变、可加载；WAL 1..7 全部结构合法（header/CRC/JSON/WALSequence 连续合法；仅 seq<=S 旧批次 top-level commandSequence 语义不可重放）；独立 `wal.Open` 结构校验通过后关闭句柄，再 `OpenEngine` 重启；无临时文件 | WAL 有效最后序号=7；`ReadFrom(4)` 仅返回 4..7（共 4 条）；`ReadAll`/`Scan` 返回 1..7 且旧批次解码为 CommandSequence=9；`ReadFrom(1)`（若错误调用）包含变异旧批次；重启后 `LastAppliedWALSequence=7` | 正式 Snapshot=3；Snapshot 内部全部游标/状态=变异前独立 `prefixState@3` | `OpenEngine` 成功：先加载 Snapshot@3，绝不对 1..3 旧批次调用 `ApplyBatch`，只对 `ReadFrom(4)` 的 4..7 逐条 Apply 一次；**若实现错误地从旧 WAL 序号（1..S）Apply，旧批次会经 `domain.ApplyBatch` 触发 `domain.ErrInvalidSequence`（snapshot@3 期望 CommandSequence=4，空状态期望 1，均不等于 9），测试必须断言此错误未发生**；最终=独立参考（变异前 prefixState@3 + 4..7 展开参考）@7；全部订单/Trade/订单簿/幂等/游标一致 | 独立参考：变异前原始 WAL1..3 的 `prefixState@3` 与 4..7 的 `expected@7` 仅用 `domain.ApplyBatch` 构建（不读被测 Engine 恢复状态）；先用导出 `wal.Open`+`ReadAll/Scan` 独立验证变异 WAL 结构/解码与实际 `CommandSequence=9`，并验证错误 Apply 返回 `errors.Is(err, domain.ErrInvalidSequence)`（先结构校验通过，再错误 Apply 验证）；重启后 `checkStateGraph`+`checkStateEqual`+`checkNoRematch`；断言 `ReadFrom(4)` 序列严格 `[4,5,6,7]`、Snapshot 前缀匹配 prefixState@3 | **否**（优雅关闭 + 确定性字节变异） | 证明“前段不重放”依赖构造的语义不可重放旧批次及 ReadFrom 过滤；未验证内核断电/掉电；Snapshot 前缀与 WAL 语义变异属人工构造；人工变异不是真实磁盘损坏 |
| **C5-b** Snapshot@S + WAL 后续批次 + 最后一次提交后 SIGKILL | 父进程先提交 WAL 1..3，保存 Snapshot@S=3 并关闭 Engine；子进程打开同一路径（加载 Snapshot@3 + 已有 WAL）并执行 4 条后续命令（跨市场/成交/撤单），全部成功提交后 signalReady+hold | 复用 `after_committed_commands`：子进程执行配置的 4 条 trigger（`limit`/`market`/`cancel`）后阻塞等待；父进程收到 readiness 后 SIGKILL | 真实 SIGKILL | 正式 Snapshot 仍为旧@3 字节不变；WAL 1..7 全部完整（每条命令 WAL Append+fsync 成功）；子进程未执行 Close/Snapshot；无未完成 WAL 尾部 | WAL 1..7；最后有效=7；`LastAppliedWALSequence` 重启=7 | 正式 Snapshot=3 | `OpenEngine` 加载 Snapshot@3 + `ReadFrom(4)` 重放 4..7 各一次=独立参考@7；Snapshot@3 之前记录不重复 Apply；订单/Trades/订单簿/FIFO/幂等/游标完整；无重复 Trade/事件 | 独立参考：父进程/重启前保存独立 prefixState@3（原 WAL 1..3）由独立 `wal.Open/ReadAll`+`domain.ApplyBatch` 计算；重启后 full reference=prefix@3+tail 4..7；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`；断言 `ReadFrom(4)` 返回 4 条 | **是** | SIGKILL 仅模拟进程被强制终止，不等于 OS/内核崩溃，也不等于真实断电；进程崩溃不会保留内存态；OS/内核崩溃、真实断电、目录项持久性、硬件写缓存丢失均 UNKNOWN/NOT COVERED；不覆盖父目录 fsync/磁盘缓存掉电 |

### 3.7 C6：Snapshot 游标与 WAL 边界测试

| 用例 | 1 前置状态 | 2 注入位置 | 3 故障/错误方式 | 4 预期磁盘状态 | 5 WAL 序号 | 6 Snapshot 游标 | 7 重启恢复结果 | 8 独立比较 | 9 真实 SIGKILL | 10 无法模拟风险 |
|---|---|---|---|---|---|---|---|---|---|---|
| **C6-a** Snapshot 游标落后 WAL（S<N）及全部游标/幂等跨边界 | 多市场 fixture：WAL 1..5（含 keyed limit/market/cancel、成交、撤单）；正式旧 Snapshot@S=2（旧状态@2）保存于 WAL2 后；WAL 继续追加 3..5；Snapshot@2 内全部游标与独立 prefix@2 一致；幂等记录含原始响应/MatchesSummary/RequestHash/ExpiresAt | 无注入；正常加载 Snapshot@2 + Replay WAL3..5（文件级校验通过） | 正常重启（**非 SIGKILL**） | Snapshot@2 文件字节不变；WAL 1..5 完整；`ReadFrom(3)` 返回 3..5 三次；无临时文件 | WAL 最后有效=5；`ReadFrom(3)` 序列 3,4,5；Snapshot 前缀=2 | 正式 Snapshot=2；其内部 `LastAppliedWALSequence=2`、`LastAppliedCommandSequence=2`、`LastAppliedEventSequence`=WAL2 事件总数、`NextOrderID/NextTradeID/LastPlacementSeq` 与独立 prefix@2 精确相等 | 重启加载 Snapshot@2 + 仅 Replay 3..5 各一次=独立参考 full WAL1..5；校验全部订单/订单簿/Trade/游标（WAL=5/Command=5/Event=sum/NextOrderID/NextTradeID/LastPlacementSeq）；幂等索引原始响应、MatchesSummary、RequestHash、ExpiresAt、RetentionPolicy/SchemaVersion 完整且重试不新增 Trade/WAL；冲突请求不写 WAL | 独立参考：`wal.Open/ReadAll` 读取 WAL1..5，分别对 batches[1..2] 构建 prefix@2、对全量构建 expected@5；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`；对 Snapshot@2 单独 `loadSnapshot` + `checkStateEqual(prefix,loaded)`；断言 `ReadFrom(3)` 精确过滤 | **否** | 正常路径；不验证真实断电；Snapshot 为单代固定文件 |
| **C6-b** Snapshot 游标刚好追平 WAL（S=N） | WAL 1..3 完整；正式 Snapshot@S=3 保存于最后 WAL3 后（无后续 WAL）；复用 C5 已确定的语义不可重放历史批次方法（结构合法、仅 payload commandSequence 不可重放、CRC 合法）以证明不重放（作为 C5-a 之外边界验证） | 采用 C5 同款旧批次语义变异（保留帧/CRC/JSON/WALSequence 合法性）+ 正常重启 | 正常重启 + 文件字节构造（**非 SIGKILL**） | Snapshot@3 字节不变；WAL1..3 结构合法（旧批次语义不可重放）；无临时文件 | WAL 最后有效=3；`snapshotSeq=3 == lastWAL`，`ReadFrom` 不被调用且 `expectedReplay=0` | Snapshot@3 是最终状态；全部游标=独立 prefix@3 | `OpenEngine` 不从 WAL 重复 Apply 任何记录（若错误 Apply 旧语义变异批次会以 `domain.ErrInvalidSequence` 失败）；最终状态=独立参考 prefix@3；重启后下一条命令使用 WALSequence=4、CommandSequence=4、OrderID=NextOrderID、TradeID=NextTradeID、PlacementSeq=LastPlacementSeq+1、EventSequenceStart=LastAppliedEventSeq+1；幂等重试返回原结果且不新增 Trade/WAL | 独立参考 WAL1..3 全部原始批次 `ApplyBatch` 构建 expected@3；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`；校验新命令序号严格 N+1；校验原幂等 Key 重放响应/MatchesSummary/WAL 记录数不变；错误断言用 `errors.Is` | **否** | 不验证断电；ReadFrom 不被调用属内部决策，以重启结果/不重复事件与显式 `snapshotSeq==lastWAL` 断言验证 |
| **C6-c** Snapshot 游标超过 WAL 最后有效序号（S>N） | 正式 Snapshot@3 合法；WAL 被截断为仅 1..2 完整记录（或 WAL 为空且 Snapshot@3）；Snapshot 文件不变 | 文件构造：截断 WAL 尾部完整记录以令 lastWAL<N 快照游标 | 确定性非法关系构造（**非 SIGKILL**） | Snapshot 字节不变；WAL 仅完整 1..2；锁在启动失败后释放 | WAL 最后有效=2；Snapshot 游标=3（超前） | 正式 Snapshot 声明 S=3 > WAL 最新2 | `OpenEngine` 明确失败，返回 `errors.Is(err, ErrSnapshotWALSequenceAhead)`；返回 nil Engine/不 Ready；不静默跳过 Snapshot/不自动新建空状态；不修改 Snapshot 或 WAL；随后 `wal.Open` 可成功（锁释放） | 错误 sentinel + nil Engine + 文件字节相等 + `wal.Open/Close` 锁释放；不需要状态比较（无恢复状态），但不得将失败误判成功 | **否** | 非法关系预期拒绝；不涉及崩溃；未覆盖真实文件系统损坏导致 WAL 尾部截断的底层原因 |
| **C6-d** Snapshot 后 WAL 记录缺失/断号 | Snapshot@2 合法；WAL 记录为 1,2,4（删除/构造跳过 seq3）或后续记录序号断裂；帧结构合法处按现有 WAL 校验 | 删除/重写 WAL 记录序号（保留帧/CRC 合法但序号不连续），或缺失尾部记录导致 gap | 确定性文件字节构造（**非 SIGKILL**） | Snapshot@2 字节不变；WAL 字节按构造保留；无临时文件 | WAL 扫描发现 1→2→4 断号（`wal.ErrSequenceGap`）或序列与 payload 序号不一致 | Snapshot 游标=2 | `OpenEngine` 启动失败并返回明确 WAL 错误（`wal.ErrSequenceGap` 或对应序号错误）；nil Engine/不 Ready；不静默跳过缺失记录、不 Replay 部分记录；Snapshot/WAL 文件不被修改；WAL 锁释放 | 错误 `errors.Is(err, wal.ErrSequenceGap)`（或具体 sentinel）+ nil Engine + 文件字节不变 + `wal.Open` 成功；无成功恢复状态 | **否** | 构造的是文件级断号，不模拟真实磁盘损坏；`ReadFrom` 全量校验覆盖历史记录 |
| **C6-e** Snapshot 后 WAL 结构合法但 Replay Apply 语义失败 | Snapshot@2；后续 WAL seq3 帧/CRC/JSON/WALSequence 连续合法，但事件 CommandSequence/事件序号语义破坏（例如 `commandSequence` 不连续或事件类型约束破坏） | 修改 seq3 payload 字段并重算 CRC，使 `wal.Open`/`ReadFrom` 结构校验通过但 `domain.ApplyBatch` 失败 | 确定性文件字节构造 + 语义 Apply 失败（**非 SIGKILL**） | Snapshot@2 不变；WAL1..3 帧结构合法；无临时文件 | WAL 最后有效=3；`ReadFrom(3)` 返回 seq3 一条 | Snapshot 游标=2 | `OpenEngine` 失败，返回 `errors.Is(err, ErrInternalState)` 且包装领域序号/Apply 错误（如 `domain.ErrInvalidSequence`）；nil Engine/不 Ready；不进入 Ready 接受写入；不静默跳过；Snapshot/WAL 不变；WAL 锁释放 | 错误链 `ErrInternalState`+具体领域错误 + nil Engine + 文件不变 + `wal.Open` 成功；不执行成功状态断言 | **否** | 人工构造语义错误；非真实硬件损坏；覆盖 Snapshot 存在时尾部 Replay 失败 |

### 3.8 C7：完整交易状态恢复

| 用例 | 1 前置状态 | 2 注入位置 | 3 故障/错误方式 | 4 预期磁盘状态 | 5 WAL 序号 | 6 Snapshot 游标 | 7 重启恢复结果 | 8 独立比较 | 9 真实 SIGKILL | 10 无法模拟风险 |
|---|---|---|---|---|---|---|---|---|---|---|
| **C7-a** 多市场完整交易状态：Snapshot@S + WAL 尾部 + 幂等重放/冲突（优雅重启） | **已确定复用 `engine/snapshot_test.go:testSnapshotSpecs()`**（ETH default + BTC `PriceScale=1000,QtyScale=1000,TickSize=1,LotSize=1`）作为标准多市场 fixture；命令序列覆盖：① 多笔限价挂单（双边、多档、同价至少 2 单验证 FIFO）② 市价单跨 2+ 档成交生成多笔 Trade ③ 部分成交（Maker PartiallyFilled）④ 完全成交（Filled）⑤ 撤单（Canceled，含部分成交后撤剩余）⑥ 重复幂等请求（同 Key 同 Hash，限价/市价/撤单）⑦ 同 Key 不同 Hash 冲突（应业务拒绝不写 WAL）⑧ Snapshot 保存点 `S`（含已有订单/Trade/幂等/多市场状态）⑨ Snapshot 后继续提交多条 WAL 命令（跨市场、跨档、幂等重试）到 `N` | 正常 `SaveSnapshot()`（无故障）于 `S`；继续 WAL 到 `N`；关闭 Engine 后重新 `OpenEngineWithMarketSpecs(path,testSnapshotSpecs())` | 正常重启（**非 SIGKILL**） | 正式 Snapshot@S 字节存在且完整、可 `loadSnapshot`；WAL 1..N 完整；无临时文件残留 | WAL 1..N；Snapshot 游标=S；重启后 `LastAppliedWALSequence=N`、`LastAppliedCommandSequence=N`（若每条命令 1 批）、`LastAppliedEventSeq`=WAL 1..N 事件总数、`NextOrderID/NextTradeID/LastPlacementSeq` 符合失败命令/拒绝不消耗、成功命令按序推进 | 重启启动加载 Snapshot@S + 仅 Replay S+1..N；最终 StateStore 与独立参考 N 一致：Multi-market MarketSpecs 完整；所有订单字段/状态、Orders 与 Orderbook Limit 指针身份、Ask/Bid 档位顺序与同价 FIFO、Limit.Orders 顺序及 `TotalVolume`、Trades 全字段、FilledSize 与 Trade Ledger 汇总、全部游标、IdempotencyIndex 完整（Limit/Market/Cancel 原始响应、MatchesSummary、RequestHash、ExpiresAt/RetentionPolicy/SchemaVersion）一致；Snapshotted 前段不被重复 Apply；重复幂等请求不新增 Order/Trade/WAL；冲突请求未改变状态/未写 WAL；`checkNoRematch` 证明历史交易内容不变、NextTradeID/序号未被重撮合改变 | 独立参考：读取真实 WAL 1..N 用 `wal.Open/ReadAll`；对原始批次 1..S 用 `domain.NewStateStore(domainSpecs)`+逐条 `ApplyBatch` 构建 prefixState@S（与 `loadSnapshot` 字节解码结果用 `checkStateEqual`/`checkStateGraph` 比对）；再对 S+1..N 逐条 `ApplyBatch` 得 expected@N（不调用被测 Engine 恢复逻辑、不撮合）；重启后 `checkStateGraph`+`checkStateEqual(expected,restored)`+`checkNoRematch(expected,restored)`；显式检查 FIFO `[orderIDA, orderIDB]`、多笔 Trade、幂等原始响应/冲突 | **否** | 优雅重启路径；多市场规格复用 `testSnapshotSpecs()`；真实掉电/磁盘损坏未模拟 |
| **C7-b** 完整交易状态在 Snapshot 崩溃边界的恢复 | 同 C7-a 的完整多市场状态 fixture，旧 Snapshot@S 存在，当前状态@N（或新 Snapshot 保存到@N 的临时/rename 阶段） | 复用 C2/C3/C4 SIGKILL 点：在旧 Snapshot@S 下执行 `SaveSnapshot`（捕获@N）于临时部分写 / before_rename / after_rename_before_dirsync 崩溃；或对完整状态在 WAL 尾部提交后 SIGKILL | 真实 SIGKILL | 按对应崩溃点：临时部分写/rename 前旧正式 Snapshot@S 保持不变 + 临时残留/完整临时；rename 后同机正式 Snapshot@N 新文件；WAL 1..N 完整 | WAL 1..N；Snapshot 游标按点：临时/rename 前=旧 S；rename 后=新 N | 同左；旧/新 Snapshot 均为完整合法状态或缺失/部分临时非正式 | 重启后所有点最终状态=独立参考@N；旧 Snapshot 路径需 Replay S+1..N（不重复前段），rename 后新 Snapshot 路径不重复 Replay/Apply；订单簿/FIFO/Trades/幂等/游标完整；无重撮合/重复 Trade | 同 C7-a 独立 prefix@S+tail@N 参考；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`；按点断言磁盘正式/临时文件状态与 `loadSnapshot` 游标 | **是**（按对应崩溃点） | SIGKILL 仅模拟进程被强制终止，不等于 OS/内核崩溃，也不等于真实断电；多市场 fixture 磁盘故障注入为进程级；OS/内核崩溃、真实断电、真实目录项持久性、硬件写缓存丢失均 UNKNOWN/NOT COVERED |

### 3.9 C8：Snapshot 损坏和临时文件边界

> **已确定策略**：正式 Snapshot 存在但损坏/版本不兼容/长度非法/不变量不满足时，**必须启动失败**（返回明确 sentinel error、nil Engine、不 Ready、WAL 锁释放、文件不被修改），**不允许静默忽略、不允许静默回退全量 WAL Replay、不允许自动创建空状态**。仅现有文档化的人工显式移除损坏 Snapshot 后允许全量 WAL Replay（C8-f，测试中显式操作，非自动行为）。
> **错误断言规则**：一律使用 `errors.Is(err, 预期 sentinel)` 或稳定错误类型/分类（必要时检查包装错误链），**禁止依赖完整错误字符串匹配**；具体错误文本仅供诊断输出。
> **C8-d 两类错误分类口径**：Snapshot **结构解码或实体引用结构错误**（例如重复 OrderID、重复价格档位、订单簿引用缺失订单、重复幂等键等解码阶段错误）允许返回 `errors.Is(err, ErrSnapshotInvalidPayload)`；Snapshot 解码成功但**状态不变量不成立**（如 NextOrderID/游标、Limit.TotalVolume、FilledSize/Trade Ledger、FIFO 顺序、幂等索引语义等）返回 `errors.Is(err, ErrSnapshotInvalidState)`。两类错误均必须启动 fail-fast、不得返回可用 Engine、不得触发全量 WAL Replay 或修改正式 Snapshot/WAL；不得为了统一为单一 sentinel 修改生产代码。

| 用例 | 1 前置状态 | 2 注入位置 | 3 故障/错误方式 | 4 预期磁盘状态 | 5 WAL 序号 | 6 Snapshot 游标 | 7 重启恢复结果 | 8 独立比较 | 9 真实 SIGKILL | 10 无法模拟风险 |
|---|---|---|---|---|---|---|---|---|---|---|
| **C8-a** Snapshot CRC 错误 | 正式 Snapshot@S（合法）与 WAL 1..N 完整 | 翻转正式 Snapshot payload 任一字节（保持长度/头结构不变，制造 CRC 不匹配） | 人工字节修改（**非 SIGKILL**） | 正式 Snapshot 损坏字节保持不变（启动不得"修复"/覆盖）；WAL 1..N 不变；无临时文件自动回退 | WAL 有效 N；不进入恢复 | 正式 Snapshot 声称 S（但 CRC 无效） | `OpenEngine` 明确失败 `errors.Is(err, ErrSnapshotCRCMismatch)`；nil Engine/不 Ready；不得静默忽略或回退全量 WAL Replay；`wal.Open` 可成功证明锁释放；Snapshot 文件字节不变 | `errors.Is` sentinel 匹配 + nil Engine + 文件字节不变 + 锁释放；无成功状态 | **否** | 人工字节翻转不是真实磁盘位腐；验证 fail-fast 策略 |
| **C8-b** Payload/文件截断与长度非法 | 同上正式 Snapshot@S + 完整 WAL | 截断文件最后 1 字节；截断到 `<16B`；追加 1 个尾随字节；修改头 PayloadLength 与实际长度不一致（或超大 payloadLength） | 人工文件截断/长度变异（**非 SIGKILL**） | 对应损坏 Snapshot 文件字节保持构造后的字节（启动不修改）；WAL 1..N 不变；无临时回退 | WAL 有效 N | 正式 Snapshot 声称 S（长度非法） | `OpenEngine` 明确失败 `errors.Is(err, ErrSnapshotInvalidLength)`（或 `errors.Is` `ErrSnapshotTooLarge`/`ErrSnapshotInvalidPayload` 按变异）；nil Engine/不 Ready；不静默全量 Replay；锁释放；文件不被改 | `errors.Is` sentinel 匹配（逐子例）+ nil Engine + 文件不变 + `wal.Open` 锁释放 | **否** | 人工截断不是真实磁盘损坏/断电；不覆盖所有磁盘故障形态 |
| **C8-c** 版本/Schema 不支持 | 正式 Snapshot@S + WAL1..N | 修改头 SnapshotVersion=2；头 SchemaVersion=2；重建 payload 使 payload snapshotVersion=2 / schemaVersion=2 并重算 CRC；保留正确 Magic/长度/CRC | 人工字节/CRC 重算（**非 SIGKILL**） | 正式 Snapshot 保持变异的字节不变；WAL 不变；无自动 fallback | WAL 有效 N | 声明 S 但版本/Schema 不兼容 | `OpenEngine` 明确失败 `errors.Is(err, ErrSnapshotUnsupportedVersion)` / `errors.Is(err, ErrSnapshotUnsupportedSchema)`（头与 payload 各自对应）；nil Engine/不 Ready；不静默解析/忽略；锁释放；文件不变 | `errors.Is` sentinel 匹配（逐子例）+ nil Engine + 文件不变 + 锁释放 | **否** | 人工版本/Schema 修改；未来多版本兼容不属当前阶段 |
| **C8-d** Snapshot 结构/实体引用错误与状态不变量破坏（解码阶段结构校验失败或解码成功后不变量校验失败） | 正式 Snapshot@S + WAL1..N；通过 header+CRC 重建合法但内部语义/结构损坏的 payload | 构造 payload 变异并重算 CRC：① **结构解码或实体引用结构错误**（如重复 OrderID/重复实体、订单簿引用缺失订单、重复价格档位、重复幂等键等）→ 解码阶段应返回 `ErrSnapshotInvalidPayload`；② **解码成功但状态不变量不成立**：NextOrderID=0、Limit.TotalVolume 与剩余量不符、Order.FilledSize 与 Trade Ledger 汇总不符、Order.Limit/Limit.Orders 指针/索引/订单簿档位总量不一致、FIFO 顺序错误、幂等索引/游标异常等 → `ValidateInvariants` 应返回 `ErrSnapshotInvalidState` | 人工 payload 变异+重算 CRC（**非 SIGKILL**） | 正式 Snapshot 保持变异后完整文件字节不变；WAL1..N 不变；未被错误恢复逻辑覆盖/删除；无临时回退 | WAL 有效 N | 正式 Snapshot 声称 S（结构或内部状态不合法） | `OpenEngine` 明确失败：结构解码/实体引用结构错误允许并期望 `errors.Is(err, ErrSnapshotInvalidPayload)`；解码成功但状态不变量不成立返回 `errors.Is(err, ErrSnapshotInvalidState)`（必要时可同时 `errors.Is` 检查包装的领域分类错误，不匹配完整字符串）；**两类错误均必须启动 fail-fast**：nil Engine/不 Ready；不得静默跳过校验/全量 WAL fallback；锁释放；正式文件字节不变 | 按变异类别分别断言 `errors.Is(ErrSnapshotInvalidPayload)` 或 `errors.Is(ErrSnapshotInvalidState)`（必要时检查稳定包装分类）+ nil Engine + 文件字节不变 + `wal.Open` 锁释放；表驱动独立构造结构错误与语义不变量变体 | **否** | 覆盖代表性结构错误与语义不变量而非穷举所有坏状态；错误分类以当前解码/不变量校验边界为准，不为统一单一 sentinel 修改生产代码；非真实磁盘损坏 |
| **C8-e** 临时文件残留与损坏正式文件边界 | ① 正式 Snapshot 损坏 + 同目录存在合法/半写 `.snapshot.tmp-*`；② 无正式 Snapshot + 同目录存在合法/半写 `.snapshot.tmp-*`；③ 合法正式 Snapshot + 残留临时文件；WAL1..N 完整 | 人工创建/保留临时文件（名称前缀 `wal.log.snapshot.tmp-*`，内容部分/完整合法 Snapshot 均可）；对正式 Snapshot 分别设置合法/损坏/不存在 | 文件状态构造（**非 SIGKILL**，可复用 C2/C3 崩溃后磁盘状态） | 各情形正式 Snapshot 字节不变（存在时）；临时文件原样保留（**已确定策略：启动忽略、不自动清理、不删除、不覆盖、不 promote**）；WAL 不变 | WAL 有效 N | 合法正式= S；损坏正式= S（拒绝）；缺失正式=无（0） | ① 正式损坏→启动失败 `errors.Is(err, ErrSnapshotCRCMismatch)` 等，**不读取临时文件代替正式 Snapshot、不自动删除临时文件、不静默回退**；② 无正式+临时存在→忽略临时文件，全量 Replay WAL1..N 成功=独立参考 N，不把临时文件 promote 为正式；③ 合法正式+临时→加载正式@S + Replay 尾部一次=独立参考 N；临时文件不影响；启动后临时文件仍在 | 各情形：`errors.Is` sentinel 或独立参考 WAL N；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`（成功情形）；断言正式/临时文件字节和存在性保持预期 | **否** | 临时文件残留是启动忽略策略验证，不代表自动清理功能；真实断电导致临时文件/正式文件部分损坏的组合仅代表构造状态 |
| **C8-f** 人工移除损坏 Snapshot 后的显式全量 WAL Replay（现有策略） | 正式 Snapshot 损坏（CRC 错误）且 WAL1..N 完整；独立参考 expected@N 可从 WAL 全量 Apply 构建 | 先验证损坏正式 fail-fast；随后测试中**显式 `os.Remove` 损坏正式 Snapshot**（模拟人工操作，非自动行为）；再启动；此人工路径不得被实现为自动 fallback | 人工文件移除（**非 SIGKILL**；验证文档化手工恢复路径） | 移除前损坏文件字节不变；移除后正式 Snapshot 不存在；WAL1..N 完整；无自动重建 Snapshot | WAL 有效 N；Replay 从 1 开始 | 无 Snapshot（snapshotSeq=0） | 移除后 `OpenEngine` 全量 Replay WAL1..N 成功=独立参考@N；启动不自动创建 Snapshot；全量恢复仅作为人工策略，不配置自动 fallback；正式损坏时自动启动仍失败（见 C8-a..e） | 独立参考 WAL1..N；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`；验证移除前后错误/恢复路径分离，Snapshot 文件仍不存在 | **否** | 手工移除是运维恢复路径，非产品自动功能；不改变 fail-fast 默认策略 |

### 3.10 C9：并发 Snapshot 保存与命令提交

> **已确定并发同步设计**：C9 全部用例移除固定 `time.Sleep`（包括既有测试中的 `time.Sleep(100ms)`），改用确定性同步：channel/barrier 启动与被测 hook（`snapshotHooks.writeFile`/`syncDir` 等）的进入/释放信号、完成 channel、可控 gate 顺序释放；超时仅作为失败保护（有界 `select`），不作为同步或成功条件。每个并发用例必须用 `go test -race` 验证无数据竞争。
> **已确定 Close 与 SaveSnapshot 边界行为**：当前生产 `CloseWithError` 不等待已进入保存流程的 `SaveSnapshot`；`SaveSnapshot` 持有 `snapshotMu` 并检查 `closed` 后才捕获状态，若已通过检查则可能继续完成文件写入。C9 按当前行为设计并验证一致性，不修改生产代码。
> **已确定 C9 持久化 Engine 前置条件**：C9-1~C9-5 必须使用 **`OpenEngine(realPath)`**（或 `OpenEngineWithMarketSpecs(realPath, specs)`）创建持久化 Engine，WAL/Snapshot 位于真实临时目录且 `cleanup == nil`；**禁止使用 `NewEngine` / `NewEngineWithMarketSpecs` 等会在 Close 时 cleanup 删除临时目录的 Engine 构造**（否则 Close 清理目录可能使已通过 closed 检查的保存因目录消失而返回非预期文件错误）。验证 WAL 锁释放时若临时调用 `wal.Open(path)`，必须在继续等待 Save 或重启前调用 `Close()` 关闭该验证用 WAL 句柄；SaveSnapshot 的 `writeFile` hook 在释放 gate 后必须调用**捕获的原始 `hooks.writeFile` 或 `defaultSnapshotHooks().writeFile`**（生产代码不存在名为 `defaultWrite` 的导出函数；下文示例 `defaultWrite(f, data)` 仅指该原始完整写入调用），不得用空返回代替实际写入。错误断言使用 `errors.Is` 稳定 sentinel；`{nil, ErrEngineClosed}` 结果集合仅适用于无文件 I/O 错误（目录存在/可写、默认 hooks 成功等）的前提。
>
> **C9 强制同步、超时与清理约束（F1）**：
> 1. C9 所有测试 gate（`writeEntered`/`releaseWrite`、逐次 `writeEntered_i`/`release_i` 等）必须有可靠的释放路径，不得只依赖正常成功分支释放。
> 2. **Go 清理执行顺序（LIFO）**：Go 的 `t.Cleanup` 回调按 **LIFO（后进先出）** 顺序执行；多个独立 `t.Cleanup` 或多个 `defer` 的注册顺序可能使实际执行顺序与代码阅读顺序相反。**禁止依赖未明确说明的多个 cleanup 注册顺序**；推荐使用**单一有序清理函数**，并只注册一次 `t.Cleanup(cleanupAll)`。若使用其他等价机制，必须证明其实际执行顺序不受 LIFO 影响。
> 3. 单一清理函数 `cleanupAll` 内部必须严格按以下顺序执行：
>    (1) 调用 `releaseGate()`，通过 `sync.Once`（或等价机制）保证重复释放安全，避免重复关闭 channel；
>    (2) 有界等待对应的 `SaveSnapshot` goroutine 返回（所有等待必须有明确超时）；
>    (3) 检查并记录该 goroutine 的返回结果/错误（不得仅等待而不检查）；
>    (4) 在适用的错误路径中检查 `.snapshot.tmp-*` 清理结果（断言前置条件见第 10 条）；
>    (5) 仅在确认无 worker goroutine 仍可能访问测试目录/Engine 后，最后清理测试目录和 Engine 资源；若仍有 worker 未返回，不得删除测试目录，按第 11 条报告失败及资源状态。
>    另：**`cleanupAll` 不得调用 `t.Fatal`、`t.Fatalf` 或 `FailNow` 作为中途错误处理方式**（避免提前终止清理）；应收集清理错误，在必要的安全清理步骤完成后通过 `t.Errorf` 或统一结果上报机制报告失败。如果某个步骤失败，必须根据资源是否仍被 worker 使用决定能否继续下一步；不得为了完成形式上的清理而删除仍可能被 worker 使用的目录。**清理流程应尽可能收集所有可报告错误，避免因一个错误跳过其他安全清理步骤。**
> 4. Hook 等待必须使用有界超时；超时不能直接遗留仍在阻塞的 `SaveSnapshot` goroutine。
> 5. 超时或测试失败时，**必须先释放 gate**，再等待对应 `SaveSnapshot` goroutine 返回并检查返回结果（不得只释放而不等待/不检查结果）。
> 6. 不得在 `SaveSnapshot` 仍阻塞时直接结束测试清理，导致 goroutine 泄漏或后续测试相互干扰；必须确认其已返回，或明确报告测试失败及资源状态。
> 7. 如果 Hook 在释放 gate 后继续执行原始 `hooks.writeFile` 写入逻辑，必须等待该写入和 `SaveSnapshot` 完成后再清理测试目录/临时目录。
> 8. 如果测试刻意让 Hook 返回错误（例如 `writeFile` 注入 error），必须验证 `SaveSnapshot` 错误路径尝试并完成临时 Snapshot 文件清理（沿 `snapshotHooks.closeFile`/`snapshotHooks.remove` 清理路径）；**不能仅凭测试结束或删除 TempDir 宣称资源已回收**。若同时覆盖 `remove`/`closeFile` 失败路径，必须按第 10 条标记 UNKNOWN/NOT COVERED，不得断言无残留。
> 9. **异常终止边界**：
>    - 测试主 goroutine 中调用 `t.Fatal`/`t.Fatalf`/`FailNow`：正常测试清理流程应执行（触发 defer 及 `t.Cleanup`），由 `cleanupAll` 释放 gate、等待并检查 SaveSnapshot 返回、检查临时文件并清理资源。
>    - 测试主 goroutine 中发生 panic：同一 goroutine 的 `defer` 会随栈展开执行；Go testing runner 的收尾流程会处理测试 panic 并执行注册的 `t.Cleanup`（包括 `cleanupAll`）。**在正常 Go testing runner 处理下，不得将该 cleanup 笼统标记为 UNKNOWN**；若 panic 发生在 worker goroutine 或进程级异常中则不适用本项（见下条）。
>    - `SaveSnapshot` 或其他 worker goroutine 中发生 panic：**主测试 goroutine 的 cleanup 不能自动捕获 worker goroutine 的 panic**；所有 worker goroutine 必须通过 `defer recover()` 捕获 panic，并通过 channel/受控结果向测试主 goroutine 上报，由主 goroutine 使测试失败并执行 `cleanupAll`；未捕获的 worker panic 属于进程级终止，清理无法保证，必须标记 **UNKNOWN**，不得标记 PASS。
>    - `go test -timeout` 触发进程级硬超时：**不保证测试 cleanup 一定完成**，不得描述为可靠资源回收，相关路径标记 **UNKNOWN**。
>    - 对未实际验证/无法保证清理的路径必须标记 **UNKNOWN** 或 **NOT COVERED**，不得标记 PASS。
> 10. **Snapshot 临时文件断言前置条件与 UNKNOWN**：断言 `.snapshot.tmp-*` 不存在仅在以下条件同时成立时适用：①使用默认 `closeFile`/`remove` hooks 或等价的成功清理实现；②测试目录具备正常写入和删除能力；③`remove` 实际返回 nil；④没有额外注入 close/remove 失败。生产 `saveSnapshotFile` 当前在 `writeFile`/`syncFile`/`closeFile`/`rename` 错误路径会尝试执行 close/remove 清理，但忽略部分 `closeFile`/`remove` 错误（`engine/snapshot.go:409,413,418`），因此**不能保证所有文件系统错误下都没有临时文件**。以下情况明确标记 **UNKNOWN / NOT COVERED**：`remove` 返回错误；`closeFile` 返回错误且文件描述符仍未关闭；`hooks.remove == nil`；真实 EIO/ENOSPC 等文件系统故障；rename 后目录 fsync 失败时的真实断电目录项持久性。不得为符合断言而假设生产会自动清理。
> 11. **cleanup 二次超时处理与活跃 worker 目录保护**：
>    - 释放 gate 后，如果 `SaveSnapshot` goroutine 在规定超时时间内返回，继续检查其返回结果、检查适用的 `.snapshot.tmp-*` 状态，并按顺序清理测试目录和 Engine。
>    - 如果等待再次超时且 `SaveSnapshot` goroutine 仍未返回：**必须报告测试 FAIL**；记录当前 gate、goroutine、Engine、临时文件和测试目录状态；**不得删除仍可能被 worker 使用的测试目录**；**不得把进程退出后的操作系统资源回收描述为测试清理成功**；**不得将该测试标记 PASS**。
>    - 如果有其他 worker goroutine（例如命令提交、辅助保存等）仍可能访问测试目录，也必须遵守相同原则：不得删除仍可能被 worker 使用的目录；报告 FAIL 并记录资源状态；不得标记 PASS。
>    - 清理流程应尽可能收集所有可报告错误，避免因一个错误跳过其他安全清理步骤；错误通过 `t.Errorf` 或统一结果上报机制报告。
> 12. **在测试清理、超时或失败回收路径中**，清理顺序必须与实际生产实现一致：**不得假设 `Engine.Close`/`CloseWithError` 一定等待 `SaveSnapshot` 结束**；当前生产 `CloseWithError` 不等待 SaveSnapshot，不能依赖 `Close` 回收阻塞中的保存操作（参见 `engine/engine.go:372-381` 与 `engine/snapshot.go:171-190`）。回收顺序必须遵循 `cleanupAll`：调用 `releaseGate()` → 有界等待并检查 `SaveSnapshot` 返回 → 检查适用错误路径临时文件 → **仅在确认无 worker 仍可能访问时**再清理测试目录/引擎资源；若仍有 worker 未返回则按第 11 条报告失败且不得删除测试目录。C9-1 的正常测试步骤仍按用例表先在 Save 阻塞时调用 `CloseWithError` 验证其不等待，再释放 gate 并等待 Save 完成；`CloseWithError` 不能被当作 Save 完成或临时文件清理的同步点。
>
> C10 的子进程/pipe 清理规则（§3.11）与上述 C9 进程内 gate/SaveSnapshot goroutine 清理**互不替代**；C9 失败路径不得把清理责任转移给 C10 或 `CloseWithError`。

| 用例 | 1 前置状态 | 2 注入位置 | 3 故障/错误方式 | 4 预期磁盘状态 | 5 WAL 序号 | 6 Snapshot 游标 | 7 重启恢复结果 | 8 独立比较 | 9 真实 SIGKILL | 10 无法模拟风险 |
|---|---|---|---|---|---|---|---|---|---|---|
| **C9-1** SaveSnapshot 已进入保存流程，Close 开始 | **使用 `OpenEngine(realPath)` 创建持久化 Engine（`cleanup==nil`，禁止 `NewEngine*`）**；真实 WAL 1..S 已提交（含订单/Trade/幂等基础），Engine 健康；无旧 Snapshot 或固定旧 Snapshot@S0 作为**释放 gate 前的旧基线**（只允许在此阶段验证旧基线完整）；所有 gate 释放与清理遵循 §3.10 F1（含 LIFO/单一 `cleanupAll`、`sync.Once` 与临时文件断言前置条件） | 确定性门控：`SaveSnapshot` 捕获状态@S 后在 `snapshotHooks.writeFile` 内 `close(writeEntered)` 并阻塞等待 `releaseWrite`（释放使用 `sync.Once` 且放入测试清理路径，超时遵循 §3.10 F1 规则）；hook 释放后必须继续调用**捕获的原始 `hooks.writeFile`/`defaultSnapshotHooks().writeFile`**（下文示例 `defaultWrite(f, data)` 仅指该原始完整写入调用）；父测试收到 `writeEntered` 后启动 `CloseWithError()` goroutine，等待 `eng.stop`/`closeDone` channel（有界超时），确认 Close 已返回而 Save 仍阻塞；可在 Save 未释放前临时 `wal.Open(realWALPath)` 验证 WAL 已关闭/锁释放，但必须立即 `Close()` 该验证用句柄；随后按 F1 顺序释放 `releaseWrite`（`sync.Once`，由单一 `cleanupAll`/受控 helper 统一执行）并先释放再有界等待、检查 Save 结果（超时/失败按 F1 规则清理） | 并发调试 + channel/barrier 可控阻塞（**非 SIGKILL**，无 error 注入；持久化路径默认 hooks 无文件 I/O 错误） | **释放 `releaseWrite` 前**：旧基线（若有）字节保持完整、临时文件存在但正式文件未替换；**释放并成功完成后**：`SaveSnapshot` 返回 nil，正式 Snapshot 必为完整新状态@S（旧基线@S0 已被 rename 替换，不再保留、不验证其回退）、无 `.tmp-*` 残留（默认 hooks、remove 成功且无 injected close/remove failure 前提，见 F1 第 10 条）；`CloseWithError` 返回 nil 且 WAL 已关闭/锁释放；WAL 1..S 完整不变（Save 不修改 WAL）；清理顺序与生产实现一致，不依赖 Close 等待 Save | WAL 1..S；Close 前后及重启后最后有效序号=S；`LastAppliedWALSequence=S` | 释放 gate 前若存在旧基线则为旧@S0（仅此阶段验证）；释放 gate 且 Save 成功后正式 Snapshot 必为新@S | 重启 `OpenEngine` **只能加载成功保存后的正式新 Snapshot@S**（严禁回退/接受旧 Snapshot@S0 作为恢复结果）：加载@S 并 Replay WAL 尾部（若有）一次；最终状态=独立参考@S；无重复应用；Engine 关闭后重启正常；若正式文件仍为旧@S0 或损坏则测试失败 | 独立参考 WAL1..S 构建 prefix/full；`loadSnapshot` 与 `checkStateGraph`+`checkStateEqual`+`checkNoRematch`；断言释放前旧基线保持（如有）、释放后 `loadSnapshot` 游标=S、Close 返回发生在 release 之前（确定性 channel 观察，非 sleep）、WAL 锁已释放、无临时文件（按 F1 第 10 条前置条件）、`errors.Is` 断言无额外错误；F1 清理逻辑验证 Save goroutine 已返回并检查结果 | **否** | 仅验证 `writeFile` 阻塞阶段与 Close 的已知不等待行为，不代表真实慢盘、OS/内核崩溃或真实断电；不同步 Close 与 Save 内部锁竞争的所有交叠由 C9-3 覆盖；无错误注入（文件写失败路径另测）；worker panic/`go test -timeout` 等清理边界按 F1 第 9 条标 UNKNOWN |
| **C9-2** Close 已完成，SaveSnapshot 调用 | **使用 `OpenEngine(realPath)` 持久化 Engine**；真实 WAL 1..S 已提交；先 `CloseWithError()` 返回 nil；无正式 Snapshot（或固定旧 Snapshot 基线，二者仅断言文件不变） | 直接顺序调用 `eng.SaveSnapshot()`（无 hooks/无阻塞）；验证 closed 检查先于任何捕获/创建临时文件/写文件；WAL 锁释放验证如调用 `wal.Open` 必须随后关闭该句柄 | 顺序 API 调用（**非 SIGKILL**） | `CloseWithError` 后 WAL 已关闭/锁释放；`SaveSnapshot()` 返回 `errors.Is(err, ErrEngineClosed)`；无新 Snapshot、无 `.tmp-*`、WAL 字节与旧正式 Snapshot（若有）保持完全不变；Save 未捕获新状态/未创建文件 | WAL 1..S 完整不变 | 无新 Snapshot；旧 Snapshot（若有）游标保持基线 S0；无（0）若不存在 | 重启 `OpenEngine`：无 Snapshot 时全量 Replay 1..S；有旧 Snapshot 时从旧@S0+Replay 尾部一次；最终=独立参考@S；无重复应用/重撮合 | 独立参考 WAL1..S；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`；`errors.Is(err, ErrEngineClosed)`；磁盘文件字节/存在性断言；`wal.Open` 成功验证锁释放并关闭句柄 | **否** | 顺序调用不覆盖 Close 与 Save 并发竞争；不模拟真实磁盘延迟/断电；仅在持久化路径无文件 I/O 错误前提下验证 |
| **C9-3** SaveSnapshot 与 Close 同时竞争 | **使用 `OpenEngine(realPath)` 创建持久化 Engine（`cleanup==nil`，禁止 `NewEngine*`）**；真实 WAL 1..S 已提交；无正式 Snapshot 或固定合法旧 Snapshot@S0；`start` barrier channel 就绪；无文件 I/O 错误前提（持久化目录存在可写、默认 hooks 成功）；所有 gate 释放、goroutine 等待与清理遵循 §3.10 F1（单一 `cleanupAll`，先 `releaseGate()` 再有界等待并检查 goroutine 结果；临时文件断言按 F1 第 10 条前置条件） | 确定性同时启动：两个 goroutine 均阻塞等待 `<-start`；关闭 `start` 同时释放一个 goroutine 调用 `eng.SaveSnapshot()`、另一个调用 `eng.CloseWithError()`；通过两个完成 channel + 有界超时等待两者；无固定 sleep；如验证 WAL 锁释放临时 `wal.Open` 必须关闭其句柄；超时/失败时由单一 `cleanupAll` 先释放 gate、有界等待两个 goroutine 返回并检查结果，再按 F1 清理测试目录 | 并发 barrier 竞争（**非 SIGKILL**，无 error 注入）；结果为 `{nil, ErrEngineClosed}` 的断言以持久化路径、默认 hooks、无文件 I/O 错误等为前置条件 | `CloseWithError()` 必须返回 nil（WAL 关闭、锁释放）；**在无文件 I/O 错误前提下** `SaveSnapshot()` 返回值必须属于允许集合：`nil` 或 `ErrEngineClosed`（`errors.Is`）；若 `nil`：正式 Snapshot 为完整合法@S、无临时文件（按 F1 第 10 条前置条件）；若 `ErrEngineClosed`：正式 Snapshot 保持基线旧文件/不存在，无临时文件；不得出现部分/损坏文件或写一半状态 | WAL 1..S 完整不变；关闭后锁释放 | 若 Save 成功：Snapshot 游标=S；若返回 ErrEngineClosed：保留旧 Snapshot 游标 S0 或不存在（0） | 重启 `OpenEngine` 必然成功：Save 成功时加载新@S（`S==lastWAL`，不重复 Replay）；Save 被拒时旧@S0+Replay 尾部或全量 Replay；两种允许结果最终均=独立参考@S；无重复应用/重撮合 | 独立参考 WAL1..S；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`；`errors.Is` 检查 Save 结果属于 `{nil, ErrEngineClosed}`；断言 Close 错误为 nil、无 temp（按 F1 第 10 条前提）、文件/字节与结果分支一致；`-race` 通过；F1 清理路径验证两个 goroutine 均已返回并检查结果 | **否** | 竞争结果由调度决定，但测试只接受已定义结果集合并验证不变量；不模拟真实慢盘、OS/内核崩溃或真实断电；不能证明无锁下所有时序（依赖现有 `snapshotMu`）；结果集合前提为无文件 I/O 错误，若出现其它错误应作为测试失败检查；worker panic/`go test -timeout` 等清理边界按 F1 第 9 条标 UNKNOWN |
| **C9-4** SaveSnapshot 保存期间继续提交命令 | **使用 `OpenEngine(realPath)` 持久化 Engine**；真实 WAL 1..S0 已提交（含多市场/多订单/Trade/幂等基础），Engine 健康；`SaveSnapshot` 捕获状态@S0；**并发命令集合必须顺序无关（如带独立 Key 的独立限价单/预置流动性下的市价单/独立可撤订单等，不依赖其它命令先执行），或由单 goroutine 按固定 WAL 顺序提交**；禁止依赖 Engine 队列不确定调度来断言全部成功；gate 释放与清理遵循 §3.10 F1（单一 `cleanupAll`、LIFO 安全） | 确定性门控：`snapshotHooks.writeFile` 进入后关闭 `writeEntered` 并等待 `releaseWrite`（释放使用 `sync.Once` 且放入测试清理路径）；释放后继续调用捕获的原始 `hooks.writeFile`/`defaultSnapshotHooks().writeFile`；期间按已确定顺序无关集合并发提交命令（或在单 goroutine 中按确定顺序逐个提交，形成确定 WAL S0+1..N），每个命令通过完成 channel 等待结果；所有命令结果通道在释放 `releaseWrite` 前收到成功（有界超时保护，不依赖固定 sleep），然后按 F1 顺序释放 Save gate（`sync.Once`）并有界等待、检查 Save 返回，确认无 worker 仍可能访问后再清理目录（测试收尾/失败由单一 `cleanupAll` 兜底） | 并发调度 + channel barrier（**非 SIGKILL**；保存期间无 error 注入） | `SaveSnapshot` 正式文件为完整@S0（与捕获不可变状态一致，不包含 S0+1..N），临时文件成功路径无残留（按 F1 第 10 条默认 hooks/`remove` 成功前提）；WAL1..N 完整；并发命令未被保存阻塞、全部成功；保存期间快照状态不被并发写入修改 | WAL 1..N；Snapshot 游标=S0；重启后 `LastAppliedWALSequence=N` | 正式 Snapshot 游标=S0；其 `LastAppliedCommandSequence/EventSequence/NextOrderID/NextTradeID/LastPlacementSeq/IdempotencyIndex` 与独立 prefix@S0 完全相等 | 重启加载 Snapshot@S0 + `ReadFrom(S0+1)` Replay S0+1..N 各一次=独立参考@N；全部并发命令成功结果在恢复状态与幂等索引中体现；无重复 Trade/事件/重撮合；Snapshot 与后续 WAL Replay 的最终状态一致 | 独立参考 prefix@S0（WAL batches 1..S0 `domain.ApplyBatch`）与 full@N；`loadSnapshot` 对 prefix@S0、重启状态对 full@N 均 `checkStateGraph`+`checkStateEqual`+`checkNoRematch`；channel 证明并发命令在释放 Save 前完成，不依赖随机 sleep；命令集合顺序无关或单 goroutine 确定顺序提交，参考按 WAL 实际顺序构建；F1 清理路径验证 Save goroutine 已返回并检查结果 | **否** | hook 阻塞写入临时文件不代表真实慢磁盘/调度延迟；无文件系统错误、OS/内核崩溃或真实断电模拟；若命令集合有顺序依赖或不遵循 F1 清理规则（含 LIFO/单一 cleanupAll/worker panic 边界）则结论不成立；必须按顺序无关/固定顺序设计 |
| **C9-5** 多次 SaveSnapshot 与命令提交并发、旧不覆盖新 | **使用 `OpenEngine(realPath)` 持久化 Engine**；真实 WAL 初始状态@S0（含订单/Trade/幂等基础）；多次 SaveSnapshot goroutine 与命令提交使用统一 `start` barrier 与 `snapshotHooks.writeFile` 逐次 gate（每次进入记录 captured snapshot 游标/状态、`activeSaves`/`maxActive`，释放 gate 后必须继续调用捕获的原始 `hooks.writeFile`/`defaultSnapshotHooks().writeFile`；gate 释放与清理遵循 §3.10 F1（单一 `cleanupAll`、LIFO 安全）；**命令集合顺序无关，或由单 goroutine 按固定顺序提交**，不得依赖不确定队列调度断言全部成功 | 确定性并发编排：`start` barrier 同时释放 N 次 SaveSnapshot 调用与命令提交（命令按上述顺序无关集合/单 goroutine 固定顺序形成确定 WAL S0+1..N）；首次 SaveSnapshot 在 writeFile gate 阻塞，期间命令与其余 SaveSnapshot 全部启动/排队；测试按预期 gate 握手逐个释放（每次等待实际 `writeEntered_i` channel，不固定 sleep），记录每次写入的 Snapshot 游标顺序与并发写入计数；所有命令完成并等待所有 Save 完成；超时/失败/异常返回由单一 `cleanupAll` 先调用 `releaseGate()`（`sync.Once`）、有界等待 Save 与命令 goroutine 返回并检查结果、验证临时文件清理，且仅在确认无 worker 仍可能访问测试目录后清理目录 | 并发 barrier + 多 goroutine（**非 SIGKILL**，无 error 注入） | 所有 SaveSnapshot 均返回 nil（无错误/关闭；无文件 I/O 错误前提）；`maxActive==1`（同一时刻最多一个 writeFile 写入，串行化）；每次写入的正式/临时 Snapshot 内容都是完整合法状态，最终正式 Snapshot 等于**最后一次写入**的捕获状态，且其 `LastAppliedWALSequence` 等于记录的最大捕获序号（旧状态绝不覆盖新 Snapshot）；临时文件全部消耗/无残留（按 F1 第 10 条默认 hooks/`remove` 成功前提）；WAL 1..N 完整；并发命令全部成功 | WAL 1..N；最终 Snapshot 游标 = 记录的最大捕获序号 `S_last`（单调非递减；≤N） | 最终正式 Snapshot 游标=`S_last`，内部全部字段/游标/幂等与独立参考 prefix@S_last 完全相等；每次 Save 捕获的状态与其自身游标一致 | 重启加载最终 Snapshot@S_last + `ReadFrom(S_last+1)` 仅 Replay 尾部到 N=独立参考@N；无旧 Snapshot 覆盖新 Snapshot 导致的回退；无重复事件/重撮合；所有并发命令结果均被恢复；Snapshot 与后续 WAL Replay 的最终状态一致 | 独立参考：WAL1..N `wal.Open/ReadAll`+`domain.ApplyBatch` 构建各记录的 prefix@seq 与 full@N；断言每次 gate 记录的 Snapshot 状态/游标匹配对应 prefix；最终 `loadSnapshot` 对 prefix@S_last、重启对 full@N 使用 `checkStateGraph`+`checkStateEqual`+`checkNoRematch`；断言 `maxActive==1`、写入游标非递减、最终文件为最后写入、WAL/临时文件状态；F1 清理路径验证所有 Save/命令 goroutine 已返回并检查结果 | **否** | 并发调度/命令与保存交错顺序不确定，但断言所有合法顺序的不变量；hook 为确定性 gate，不代表真实慢盘、OS/内核崩溃或真实断电；不修改生产锁实现；命令集合必须顺序无关或单 goroutine 固定顺序，不能依赖不确定调度；不遵循 F1 清理规则（含 LIFO/单一 cleanupAll/worker panic 边界）则测试失败 |

> **C9 并发同步要点（唯一权威版）**：C9-1~C9-5 均使用 `OpenEngine(realPath)` 持久化 Engine（`cleanup==nil`），并共同遵守上述 **C9 强制同步、超时与清理约束（F1）**（含 LIFO 与单一有序清理函数 `cleanupAll`）：C9-1/C9-4 用 `writeEntered`/`releaseWrite` channel 握手；C9-3 用双 goroutine `start` barrier；C9-5 用 `start` barrier + 逐次 `writeEntered_i`/`release_i` gate + 完成 channel；hook 释放 gate 后必须调用捕获的原始 `hooks.writeFile`/`defaultSnapshotHooks().writeFile`（不存在生产导出函数 `defaultWrite`）；C9-1/C9-3 中任何验证用 `wal.Open` 句柄必须关闭；C9-4/C9-5 命令集合必须顺序无关或单 goroutine 固定顺序提交；`{nil, ErrEngineClosed}` 结果集合以无文件 I/O 错误为前置条件；**所有固定 `time.Sleep` 均不再作为同步机制或断言依据**，`select` 仅用于有界超时失败保护；所有 gate 释放只注册一次 `t.Cleanup(cleanupAll)`（或等价且经证明不受 LIFO 影响的机制），`cleanupAll` 严格按 F1 第 3 条执行：`releaseGate()`（`sync.Once`）→ 有界等待 `SaveSnapshot` goroutine 返回 → 检查并记录结果 → 适用错误路径检查 `.snapshot.tmp-*`（按 F1 第 10 条前置条件）→ 清理测试目录/Engine 资源；若清理等待超时则按 F1 第 11 条报告失败及资源状态，不得删除仍可能被 worker 使用的测试目录，不得把进程退出后的 OS 资源回收描述为测试清理成功，不得标记 PASS；`cleanupAll` 不得用 `t.Fatal`/`t.Fatalf`/`FailNow` 中途终止，应尽可能收集所有清理错误并在安全步骤后通过 `t.Errorf`/统一结果上报。C9-1~C9-5 必须同时通过 `go test -race`。

### 3.11 C10：真实进程崩溃恢复与基础设施复用

| 用例 | 1 前置状态 | 2 注入位置 | 3 故障/错误方式 | 4 预期磁盘状态 | 5 WAL 序号 | 6 Snapshot 游标 | 7 重启恢复结果 | 8 独立比较 | 9 真实 SIGKILL | 10 无法模拟风险 |
|---|---|---|---|---|---|---|---|---|---|---|
| **C10-a** Snapshot 故障点 SIGKILL 汇总（C1-a/C2-a/C2-b/C3-a/C4-a/C5-b/C7-b） | 每个故障点独立真实临时目录，按 C1—C7 前置状态构造真实 WAL/Snapshot 文件 | 复用阶段 A `crash_helper_unix_test.go`：readiness/hold pipe（fd3/fd4），子进程到达指定故障点后 `'R'` 信号并阻塞 hold pipe；父进程收到后 `syscall.Kill(SIGKILL)`；已确定新增测试点：`snapshot_before_save`（C1）、`snapshot_temp_partial_header`/`snapshot_temp_partial_payload`（C2）；C3 复用现有 `snapshot_before_rename`（fsync 成功后、rename 前；不冒充 fsync 后 close 前窗口）；C4 复用 `snapshot_after_rename_before_dir_sync`；C5-b 复用 `after_committed_commands` + 父进程预置 Snapshot | 真实子进程 SIGKILL（所有已列点）；父进程验证 `*exec.ExitError` 的 `WaitStatus.Signaled()==true && Signal()==SIGKILL`，非普通 exit；所有等待 10s/5s 等有界超时；清理残留子进程 | 按对应故障点：正式 Snapshot 保持旧字节或已被 rename 替换为完整新文件；临时文件按点残留/完整/不存在；WAL 完整记录不丢失；所有磁盘状态由父进程用字节读取/`loadSnapshot`/`wal.Open` 验证；不假定 rename 在掉电后持久 | 按点 WAL 有效序号（C1/C2/C3 不变 N；C4 完整 N；C5-b 新增到 N）；重启 `LastAppliedWALSequence` 符合参考 | 按点正式 Snapshot 游标（旧 S / 新 N / 缺失）；临时文件不计入正式游标 | 重启全部从真实磁盘恢复；旧 Snapshot 点 Replay 尾部一次、新 Snapshot 点不重放、缺失点全量 Replay；最终全部=独立参考，无重复应用/重撮合 | 独立 WAL reference（`replayWALReferenceForTest` 扩展多市场 specs）或 Snapshot 前缀+tail 参考；`checkStateGraph`+`checkStateEqual`+`checkNoRematch`；父进程首先检查真实磁盘文件/子进程退出状态，然后 reopen 验证 | **是**（每个列出的 SIGKILL 点，仅模拟进程被强制终止） | 所有 SIGKILL 点均**不等于 OS/内核崩溃、不等于真实断电、不代表硬件写缓存丢失或目录项持久性**；OS/内核崩溃、真实断电、目录项持久性、硬件写缓存丢失均 UNKNOWN/NOT COVERED；内核 syscall 中断微秒窗口未精确模拟；临时文件残留由进程未执行清理自然产生，不模拟磁盘损坏 |
| **C10-b** Helper 自身可靠性/清理验证 | 真实临时目录 + 任一已注册 Snapshot 故障点（如 C2-a）；父测试无遗留子进程 | readiness/hold pipe 超时/失败路径（如未就绪超时、子进程提前退出、SIGKILL 后退出检查）；`defer cleanup` 关闭 pipe、SIGKILL+Wait 回收；`t.TempDir` 清理；验证 `runCrashHelper` 返回 Signal=SIGKILL | 真实 SIGKILL（正常路径）+ 确定性失败注入测试 helper 自身失败分支（由阶段 A helper 自测覆盖，不依赖随机 sleep） | 测试结束后无残留子进程、无泄漏 fd、无仓库内临时文件；故障点磁盘状态按 C2-a 预期；父进程不删除正式旧 Snapshot（重启验证后才随 TempDir 清理） | 按 C2-a 不变 N | 按 C2-a 旧 S | 按 C2-a 重启参考一致；Helper 自身 timeout/cleanup 失败路径不会挂死或遗留进程 | 退出信号/超时/进程列表/磁盘文件检查 + C2-a 状态断言；无随机 sleep，仅显式有界超时 | **是**（正常路径）/部分负向自测可用确定性错误 | 进程清理验证依赖 OS 调度/超时，无法证明真实系统资源全部释放；SIGKILL 仅模拟进程强制终止，不模拟 OS/内核崩溃、真实断电或硬件缓存丢失 |

> **C9/C10 清理边界说明（F1/F2）**：§3.10 的 C9 强制同步、超时与清理约束针对**进程内 hook/gate 与 SaveSnapshot goroutine**；§3.11 的 C10 清理针对**崩溃 helper 子进程、pipe 与子进程 TempDir 文件**，二者互补、互不替代。C10 的子进程清理不得作为 C9 阻塞保存操作已回收的依据；任何 SIGKILL 测试（C10）仍只证明进程强制终止边界，不证明 OS/内核崩溃、真实断电、硬件写缓存丢失或目录项持久性。

---

## 4. 故障注入点与预期结果

### 4.1 故障注入点分类与严格区分

| 故障类型 | 具体注入点（测试/实现） | 是否真实进程 SIGKILL | 预期关键结果 |
|---|---|---|---|
| **进程 SIGKILL** | 已确定五个测试边界及点：`snapshot_before_save`（保存开始前，新增）、`snapshot_temp_partial_header`（临时 Header 部分写，新增）、`snapshot_temp_partial_payload`（临时 Payload 部分写，新增/参数化）、`snapshot_before_rename`（现有 crash helper 崩溃点，覆盖生产 `snapshotHooks.rename`；临时文件 fsync 成功后、rename 前，rename 调用前且 close 已完成）、`snapshot_after_rename_before_dir_sync`（现有 crash helper 崩溃点，覆盖生产 `snapshotHooks.syncDir`；rename 后、父目录 fsync 前）；C5-b 另复用 `after_committed_commands`（搭配父进程预置 Snapshot） | **是**（仅模拟进程被强制终止） | 子进程无 defer/无 Close 立即终止；OS 关闭 fd 并释放 WAL 文件锁；未执行清理导致 `.tmp-*` 可能残留；正式 Snapshot 按点保持旧文件/已被 rename 新文件/缺失；重启按真实磁盘恢复。**SIGKILL 只用于模拟进程被强制终止：SIGKILL 不等于 OS/内核崩溃，也不等于真实断电；OS/内核崩溃、真实断电、硬件写缓存丢失及目录项持久性不能由 SIGKILL 测试证明，均标记 UNKNOWN/NOT COVERED** |
| **文件写入失败** | `snapshotHooks.writeFile` 返回注入 error 或短写失败（Stage A 已有 `writeFull`/短写测试） | 否 | `SaveSnapshot` 返回错误；临时文件被关闭/删除；旧正式 Snapshot 不变；Engine 未 fail-stop；WAL 不受影响 |
| **文件 fsync 失败** | `snapshotHooks.syncFile` 返回注入 error | 否 | 返回错误；清理临时文件；旧正式 Snapshot 不变；进程仍存活；不等同于 SIGKILL 或断电 |
| **close 失败** | `snapshotHooks.closeFile` 实际关闭后返回注入 error | 否 | 返回错误；清理临时文件；不执行 rename；旧正式 Snapshot 不变 |
| **rename 失败** | `snapshotHooks.rename` 返回注入 error（不执行实际 rename） | 否 | 返回错误；清理临时文件；旧正式 Snapshot 不变、无 rename 生效 |
| **父目录 fsync 失败** | `snapshotHooks.syncDir` 返回注入 error（此时 rename 已成功） | 否 | 返回错误不报告成功；正式 Snapshot 已是新文件且无法回滚；旧文件不保留；重启按新文件加载；文档/断言明确当前状态 |
| **OS/内核崩溃** | **Go/单元测试无法模拟**；需内核/OS 级故障注入环境（不在现有 SIGKILL 测试能力内） | 不适用（**非 SIGKILL**，且不等同于真实断电） | **UNKNOWN / NOT COVERED**：SIGKILL 只模拟进程被强制终止，不等价于 OS/内核崩溃；现有测试不验证 OS/内核崩溃恢复，不得将 SIGKILL 结果宣称为 OS 崩溃证明，也不得与真实断电混为一个已验证场景 |
| **真实断电** | **Go/单元测试无法安全模拟**；需 OS/VM/块设备故障注入（如 dm-log-writes/dm-flakey）或专用崩溃一致性测试环境 | 不适用（**非 SIGKILL**，且不等同于 OS/内核崩溃） | **UNKNOWN / NOT COVERED**：无法宣称已测试；C4-c 仅构造可能磁盘状态并验证恢复逻辑，不等价于验证真实断电；真实断电与 OS/内核崩溃为不同故障模型，不得混同 |
| **硬件写缓存丢失** | **无法在普通 Go 测试中模拟**；依赖真实设备缓存/掉电行为 | 不适用 | **UNKNOWN / NOT COVERED**：`fsync`/`rename`/目录 fsync 的实际持久性保证需单独硬件/文件系统验证；不将进程 SIGKILL 当作证明 |
| **目录项持久性** | **无法由进程 SIGKILL 证明**；依赖真实断电/文件系统/块设备行为 | 不适用（需真实断电或设备级验证，不在现有 SIGKILL 测试内） | **UNKNOWN / NOT COVERED**：C4-a 的 SIGKILL 只观察同机 VFS 状态，不证明目录项持久性；C4-c 仅构造新/旧/缺失三态验证恢复逻辑 |

### 4.2 新增/扩展测试基础设施计划（仅计划，实施阶段执行）

| 需求 | 已确定改动（C 实施阶段执行，不改生产代码） | 复用/影响 |
|---|---|---|
| C1 保存开始前崩溃点 | 在 `engine/crash_helper_unix_test.go` 新增 `crashPointSnapshotBeforeSave`：子进程 `openCrashHelperEngine` 成功后、调用 `SaveSnapshot` 前 `signalReady`+hold；支持旧 Snapshot 存在/不存在 fixture；**不使用相邻 hook 冒充** | 复用现有 helper 父进程操作、管道、SIGKILL 验证、清理；Unix 平台隔离沿用 |
| C2 临时 Header 部分写点 | 新增 `crashPointSnapshotTempPartialHeader`：`writeFile` hook 仅写 `<16B`（如 8B 帧头前缀）到临时文件后 `signalReady`+hold；保留已有 `snapshot_temp_partial` 以免破坏 Stage A 测试 | 复用 `writeFile` hook 和父进程读取磁盘断言模式；现有 `snapshot_temp_partial` 只写完整帧头+半 Payload，不冒充 Header 部分写 |
| C2 临时 Payload 部分写点 | 新增 `crashPointSnapshotTempPartialPayload`：写完整 16B 帧头+部分 payload（>16B 且 <完整记录长度）后 `signalReady`+hold | 同上；两种部分写边界分别独立用例 |
| C3 fsync 后、rename 前边界 | 直接复用现有 crash helper 崩溃点 `snapshot_before_rename`（覆盖生产 `snapshotHooks.rename`；`hooks.rename` 调用前阻塞，位于 `writeFile`→`syncFile`→`closeFile` 均成功后、实际 rename 前）；不新增 fsync 后 close 前点，且不将该点冒充覆盖“fsync 后、close 前”窗口 | 精确覆盖要求的 fsync 后/rename 前边界；close 已完成是现有 crash helper 点位置事实，在用例风险中注明；无生产改动 |
| C4 rename 后、父目录 fsync 前边界 | 直接复用现有 crash helper 崩溃点 `snapshot_after_rename_before_dir_sync`（覆盖生产 `snapshotHooks.syncDir`）；另加 C4-c 三态磁盘构造（新/旧/缺失 Snapshot）不依赖 SIGKILL | 不修改生产流程；C4-a 同机 VFS SIGKILL 仅模拟进程强制终止，不代表 OS/内核崩溃或真实断电；OS/内核崩溃、真实断电/目录项持久性/硬件写缓存丢失 UNKNOWN/NOT COVERED |
| 重放独立参考扩展 | 扩展/新增测试辅助支持传入 `MarketSpecs`（C7 固定复用 `testSnapshotSpecs()` 的 ETH/BTC specs）与 Snapshot 前缀状态构建/字节验证辅助 | 仍仅使用真实 WAL/domain ApplyBatch，不复制被测 Engine 恢复状态 |
| 测试文件命名与构建标签 | C 实施新增测试应归入对应生产文件同名测试（`engine/snapshot_test.go`、`engine/persistence_test.go`、必要时 `engine/crash_helper_unix_test.go`），或纯测试辅助文件；Unix SIGKILL 相关保持 Unix build tags 与 other 平台显式 Skip 对齐 | 不修改生产代码 |

---

## 5. 独立状态验证方案

### 5.1 独立参考状态构造

1. **WAL-only 独立参考**：使用真实 `wal.Open(walPath)` + `ReadAll()`（或 `ReadFrom` 验证范围）+ `domain.NewStateStore(domainSpecs)`，按 WALSequence 顺序逐条调用 `domain.StateStore.ApplyBatch(batch)`；不调用 Engine 恢复函数、不读取被测 Engine 的已恢复 StateStore、不运行撮合算法。
2. **Snapshot 前缀 + WAL 尾部独立参考**：
   - 对 Snapshot 之前批次 1..S：单独由原始 WAL 批次 1..S 经 `domain.ApplyBatch` 构建 `prefixState@S`；再将正式 Snapshot 文件通过 `loadSnapshot` 解析并与 `prefixState@S` 用 `checkStateEqual`/`checkStateGraph` 对比（验证 Snapshot 内容完整、游标正确）。
   - 对后续 WAL 尾部 S+1..N：在 `prefixState@S` 的深拷贝上逐条 `domain.ApplyBatch` 得到 `expected@N`（同时保留 WAL 批次原始顺序/序号断言）。
   - 若旧 WAL 前段被人工构造为语义不可重放（C5-a/C6-b），独立前缀必须在变异前用原始 WAL 1..S 构建并保存；重启后 Engine 应仅靠 Snapshot@S 跳过旧 Apply，再应用尾部；最终与 `expected@N` 比较。
3. **多市场规格**：C7 使用 `testSnapshotSpecs`（ETH 默认 + BTC `PriceScale=1000,QtyScale=1000,TickSize=1,LotSize=1`）或明确等价的 `OpenEngineWithMarketSpecs` 配置；参考状态初始 `domain.NewStateStore(domainSpecs)` 必须使用同一 specs，并验证 `StateStore.MarketSpecs` 与配置精确相等。

### 5.2 必须使用的断言助手

- `checkStateGraph` / `assertStateGraph`：独立于 `ValidateInvariants` 的对象图/字段结构验证（MarketSpecs、Orders 全部字段、`Order.Limit`/`Limit.Orders` 同一指针身份、AskLimits/BidLimits 索引与价格顺序、Limit FIFO/TotalVolume、Trades 全字段、FilledSize↔Trade Ledger 汇总、NextOrderID/NextTradeID、Placement/Event/WAL/Command 全部游标、IdempotencyIndex 完整元数据）。
- `checkStateEqual` / `assertStateEqual`：逐字段/顺序对比期望与恢复 StateStore（含嵌套 Limit/Orderbook/Trade/Idempotency 细节）。
- `checkNoRematch` / `assertNoRematch`：验证历史 Trade 数量/ID/内容、NextTradeID、事件/命令/WAL 游标及历史订单字段未被重撮合/篡改。
- **失败启动路径**（Snapshot 损坏、序号 ahead/gap、Replay Apply 失败）：断言 `OpenEngine` 返回错误、使用 `errors.Is` 匹配稳定 sentinel/错误分类（如 `ErrSnapshotCRCMismatch`、`ErrSnapshotUnsupportedVersion`、`ErrSnapshotUnsupportedSchema`、`ErrSnapshotInvalidLength`、`ErrSnapshotTooLarge`、`ErrSnapshotInvalidPayload`、`ErrSnapshotInvalidState`、`ErrSnapshotWALSequenceAhead`、`wal.ErrSequenceGap`、`ErrInternalState`，必要时 `errors.Is` 包装的领域错误如 `domain.ErrInvalidSequence`），**不得依赖完整错误字符串匹配**；返回 Engine 为 nil；正式 Snapshot/WAL 文件字节不变；随后 `wal.Open` 能成功获取/释放锁（无残留锁）；不得只检查 error 非 nil。正式 Snapshot 损坏必须启动失败，不允许静默回退全量 WAL Replay。
- **不重撮合验证**：C5/C6/C7/C9 重启后额外断言 WAL 中 `TradeExecuted` 事件总数与恢复 Trade 数量一致且历史 Trade 内容/ID 不变（`checkNoRematch`），并检查 `NextTradeID`/全部游标不被旧事件重复推进。

### 5.3 每项 C 用例的断言模板

1. 崩溃前磁盘快照：记录正式 Snapshot bytes/游标、WAL bytes、记录序列、临时文件列表。
2. 崩溃/错误后检查：文件存在性、字节相等/差异、`loadSnapshot` 可加载性/预期错误、`wal.Open` 扫描记录数与序号、锁状态。
3. 重启：`OpenEngineWithMarketSpecs`（或 `OpenEngine`）成功/失败及错误链；成功后 `StateSnapshot()` 检查。
4. 独立参考：按 §5.1 构建 expected；`assertStateGraph`、`assertStateEqual`、`assertNoRematch`；显式断言 Snapshot 实际使用的游标与 WAL Replay 起始范围。
5. 再次操作（如 C5/C6/C7 的续写）：从恢复状态继续提交新命令，验证下一 WAL/Command/Event/OrderID/TradeID/PlacementSeq 游标连续；幂等重试不新增 Order/Trade/WAL；冲突请求返回冲突且不改状态。

---

## 6. Mermaid 故障恢复时序图

### 6.1 Snapshot 保存崩溃点与重启恢复时序图

```mermaid
sequenceDiagram
    participant P as 父测试进程
    participant C as 子测试进程 (SIGKILL)
    participant FS as 同目录文件系统 (wal.log / .snapshot / .tmp-*)
    participant E as Engine SaveSnapshot
    participant R as 重启 OpenEngine

    P->>FS: 准备 fixture：WAL 1..N 完整 + 旧 Snapshot@S（或缺失）
    P->>C: 启动 helper（Point + WALPath + trigger/config）
    C->>FS: wal.Open + loadStartupState（按旧 Snapshot@S + WAL 尾部恢复）
    alt C1 保存开始前崩溃
        C-->>P: snapshot_before_save readiness 'R'
        P->>C: SIGKILL
        Note over C,FS: 旧 Snapshot@S 不变；WAL 1..N 不变；无 .tmp-*
    else C2 临时文件写入中崩溃
        C->>FS: createTemp(.snapshot.tmp-*)
        C->>FS: writeFile 部分帧头 (<16B) 或 部分 Payload
        C-->>P: readiness 'R'
        P->>C: SIGKILL
        Note over C,FS: 正式旧 Snapshot@S 不变；.tmp-* 残留；WAL 不变
    else C3 fsync 后 rename 前崩溃
        C->>FS: createTemp + writeFull + fsync(temp) + close(temp)
        C-->>P: readiness 'R'（rename 前阻塞）
        P->>C: SIGKILL
        Note over C,FS: 正式旧 Snapshot@S 不变；完整 .tmp-* 残留；未 rename
    else C4 rename 后父目录 fsync 前崩溃
        C->>FS: rename(temp -> 正式 .snapshot) 成功
        C-->>P: readiness 'R'（syncDir 前阻塞）
        P->>C: SIGKILL
        Note over C,FS: 同机 VFS：正式 Snapshot=新@N；临时已消耗；<br/>SIGKILL 仅模拟进程强制终止，不等价于 OS/内核崩溃或真实断电；<br/>OS/内核崩溃、断电目录项持久性、硬件写缓存丢失 UNKNOWN/NOT COVERED
    end
    P->>P: 验证子进程 WaitStatus.Signaled()==SIGKILL；检查磁盘字节/临时文件
    P->>R: 重新 OpenEngine（同一真实 WAL/Snapshot 路径）
    R->>FS: wal.Open 全量校验 1..N（独占锁）
    R->>FS: 检查正式 Snapshot 存在性/格式/CRC/不变量
    alt 正式 Snapshot 合法@S（旧或新）
        R->>R: loadSnapshot@S（校验游标/不变量）
        R->>FS: ReadFrom(S+1)（若 S<N）并 ApplyBatch 尾部一次
    else 正式 Snapshot 缺失
        R->>FS: 空状态 ReadFrom(1) 全量 ApplyBatch（忽略 .tmp-*）
    else 正式 Snapshot 损坏/游标超前/WAL 断号/Apply 失败
        R-->>P: 明确错误、nil Engine、释放 WAL 锁、不 Ready
    end
    R-->>P: 返回 StateStore；与独立 WAL 参考对比 checkStateGraph/Equal/NoRematch
```

### 6.2 独立参考与组合恢复验证流程（Mermaid）

```mermaid
flowchart TD
    WAL["真实 wal.log<br/>完整批次 1..N"] --> OPENWAL["wal.Open + ReadAll/ReadFrom<br/>全量帧/CRC/JSON/序号校验"]
    SNAP["正式 wal.log.snapshot<br/>合法/旧/新/缺失/损坏"] --> LOAD["loadSnapshot<br/>头/长度/CRC/JSON/不变量校验"]
    OPENWAL --> REFPREFIX["独立参考 prefix@S<br/>domain.NewStateStore + ApplyBatch(1..S)"]
    LOAD -->|"合法@S"| CMPREFIX["checkStateEqual/Graph<br/>Snapshot@S == prefix@S"]
    REFPREFIX --> CMPREFIX
    OPENWAL --> TAIL["独立参考 tail S+1..N<br/>ApplyBatch 逐条一次"]
    CMPREFIX --> FULLREF["独立参考 expected@N<br/>prefix@S + tail"]
    TAIL --> FULLREF
    START["重启 OpenEngineWithMarketSpecs"] --> OPENWAL
    START --> LOAD
    LOAD -->|"缺失"| FULLREPLAY["空状态全量 Replay 1..N"]
    LOAD -->|"损坏/不兼容"| FAIL["返回明确 sentinel error<br/>nil Engine；不静默 fallback；锁释放；文件不变"]
    LOAD -->|"合法@S"| INCR["snapshotSeq=S<br/>ReadFrom(S+1) ApplyBatch 恰好一次"]
    INCR --> GOT["被测恢复 StateStore@N"]
    FULLREPLAY --> GOT
    GOT --> ASSERT["checkStateGraph + checkStateEqual(expected@N, got)<br/>+ checkNoRematch(expected@N, got)"]
    FULLREF --> ASSERT
    ASSERT -->|"PASS"| CONT["继续提交新命令验证游标 N+1 连续性<br/>幂等重试不新增 Order/Trade/WAL"]
```

---

## 7. 平台限制

1. **Unix 平台限制**：真实 SIGKILL 子进程测试依赖 `syscall.Kill` 与 WAL `flock`；与 `wal/lock_unix.go` 一致，仅支持 `linux || darwin || freebsd || netbsd || openbsd || dragonfly`。C 实施时需使用与阶段 A 相同的 build tags，`crash_helper_other_test.go` 在其余平台显式 `t.Skipf`，不得伪通过；非支持平台不执行真实 SIGKILL 测试，仅可编译检查或显式跳过。
2. **WAL 文件锁**：非支持平台 `wal.Open` 返回 `wal.ErrLockUnsupported`，Engine 真实恢复/WAL 测试本身受平台限制；C 阶段预计继续在 Linux/Unix 环境运行，不宣称 Windows 等平台已验证 SIGKILL 行为。
3. **故障模型边界（断电/OS 崩溃/硬件行为）**：Go 测试中的 SIGKILL **只用于模拟进程被强制终止**；**SIGKILL 不等于 OS/内核崩溃，也不等于真实断电**。普通用户态文件系统操作与进程信号**无法模拟** OS/内核崩溃、真实断电、掉电后目录项丢失、硬件写缓存丢失、内核页缓存丢页、设备 I/O error（EIO/ENOSPC）或真实文件系统崩溃一致性；这些故障模型必须标记 **UNKNOWN 或 NOT COVERED**，不得标记 PASS；OS/内核崩溃与真实断电是不同故障模型，不得混为一个已验证场景。
4. **目录 fsync 语义**：`snapshotHooks.syncDir` 仅能验证代码调用/错误返回及同机 VFS 可见状态；C4 的 rename 后 SIGKILL 不能证明 OS/内核崩溃或断电后新/旧目录项哪个可见；**OS/内核崩溃、真实断电后目录项持久性与硬件写缓存丢失均为 UNKNOWN/NOT COVERED**；C4-c 仅通过旧/新/缺失三种磁盘状态做等价恢复逻辑验证，不假定 rename 后一定持久。
5. **Snapshot 临时文件策略（已确定）**：现有实现没有启动时清理 `.snapshot.tmp-*` 逻辑；**启动时忽略临时文件，不自动清理、不删除、不 overwrite、不 promote、不报错**；C 阶段测试只验证该既有行为（临时残留不影响正式加载；成功/错误返回路径由实现清理临时文件；SIGKILL 路径可残留临时文件并被忽略），不将自动清理或磁盘垃圾回收作为当前功能承诺。
6. **系统资源/测试环境**：SIGKILL 测试要求父进程正确回收子进程、关闭 pipe、清理 t.TempDir；所有等待设置显式超时；在共享 CI 环境中可能受进程调度、系统负载和文件系统缓存行为影响，但故障注入同步不得依赖随机 sleep。

---

## 8. 未覆盖风险

1. **OS/内核崩溃、真实断电与硬件写缓存丢失**：C4-a 的 SIGKILL 仅模拟进程被强制终止，**不等于 OS/内核崩溃，也不等于真实断电**；C4-c 构造旧/新/缺失三种磁盘状态仅验证构造状态的恢复逻辑，不代表 OS 崩溃或真实断电已验证；OS/内核崩溃、真实断电、硬件写缓存丢失及目录项持久性均标记 **UNKNOWN / NOT COVERED**，不得将 OS 崩溃与真实断电混为一个已验证场景。
2. **内核写入/fsync/rename 期间中断的精确指令窗口**：子进程 SIGKILL 发生在测试 hook 的已知屏障点；无法精确模拟内核 `write(2)`/`fsync(2)`/`rename(2)` 执行中途断电/信号中断；不宣称覆盖。
3. **真实设备错误（EIO/ENOSPC）**：Snapshot/WAL 错误注入均为可控函数错误（新增 hook/error），不代表真实磁盘满、坏块或硬件失败。
4. **多代 Snapshot/自动清理/自动调度/WAL 轮转**：当前实现为单代固定 `<wal>.snapshot`；旧 Snapshot 不保留，崩溃导致的 `.tmp-*` 不会自动清理；C 测试不验证多代备份/回收策略（未实现，属于阶段边界）。
5. **Snapshot 损坏的自动恢复**：按现有策略 fail-fast；只有人工移除损坏官方 Snapshot 后的全量 WAL Replay；不实现/不验证自动 fallback 或多代回滚。
6. **全部可能的不变量破坏组合**：C8-d 采用表驱动代表性变异；无法穷举所有可能的损坏 JSON/字段语义组合，但必须覆盖用户列出的 CRC/截断/版本/Schema/不变量及代表性指针/订单簿/Trade/幂等异常。
7. **Close 与 SaveSnapshot 并发**：阶段 2.3.5 报告已标注 `CloseWithError` 不等待进行中的 `SaveSnapshot`；**已确定纳入 C9-1~C9-3**，验证当前已定义行为（已进入保存流程的 SaveSnapshot 可在 Close 返回后完成；已关闭后调用返回 `ErrEngineClosed`；同时竞争只允许 `{nil, ErrEngineClosed}` 结果且无损坏/临时残留），不修改生产实现。
8. **性能/超时**：C9 的阻塞/超时使用测试 hook，不能证明真实高负载磁盘/CI 调度下的性能；WAL `ReadFrom` 仍全量扫描历史 WAL，Snapshot 仅减少 Apply 批次，不减少字节扫描（既有风险，不属于本阶段缺陷修复）。
9. **跨平台/多文件系统**：ext4/xfs/tmpfs/NFS 等对 fsync/rename 目录语义/缓存行为可能不同；当前计划以 Linux 本地文件系统测试为主，其他文件系统不在默认覆盖范围。
10. **阶段 D 范围**：本计划不包含 HTTP 响应前崩溃、真实 HTTP 端到端幂等重试、服务关闭顺序等完整测试（留待阶段 D）；C7 只验证 Engine/WAL/Snapshot 状态的幂等重放/冲突。

---

## 9. 测试执行顺序及依赖

### 9.1 推荐实施/执行顺序（C 实施阶段，非本次执行）

| 顺序 | 步骤 | 依赖 | 产出/门禁 |
|---|---|---|---|
| 1 | **基础设施扩展**：新增 `snapshot_before_save`、`snapshot_temp_partial_header`、`snapshot_temp_partial_payload`；C3/C4 复用现有 `snapshot_before_rename`/`snapshot_after_rename_before_dir_sync`（不新增/不冒充 fsync 后 close 前）；扩展独立参考 helper 支持 `testSnapshotSpecs()` 多市场 / Snapshot 前缀；保持 Unix build tags 与 other 平台显式 Skip | 阶段 A `crash_helper_unix_test.go`、`crash_helper_other_test.go`、`state_assert_test.go`、`persistence_test.go replayWALReferenceForTest` | helper 自测通过，无生产代码改动 |
| 2 | **C8 文件格式/损坏边界**（纯文件状态构造、快速失败） | 现有 `snapshot_test.go` 错误用例与 payload 重建 helper | fail-fast 错误/文件不变/锁释放全部通过 |
| 3 | **C6 Snapshot/WAL 游标边界**（lag/equal/ahead/gap/Replay 语义失败） | 真实 WAL/Snapshot 文件、独立参考 | 启动成功/拒绝错误精确、独立参考前缀+尾部断言通过 |
| 4 | **C5 Snapshot+WAL 组合恢复**（含 C5-a 语义不可重放旧批次证明、C5-b SIGKILL 尾部提交后恢复） | 独立参考、helper `after_committed_commands` + 父进程预置 Snapshot | Snapshot 前不重复 Apply、尾部全且仅应用一次 |
| 5 | **C7 完整交易状态矩阵**（ETH/BTC、多档多 Trade、FIFO、部分/全部成交、撤单、幂等重放/冲突、优雅重启 + 崩溃变体） | 多市场 fixture、独立参考、C2/C3/C4 崩溃点 | `checkStateGraph/Equal/NoRematch` 全通过、幂等原始结果/游标完整 |
| 6 | **C1/C2/C3/C4 Snapshot 崩溃矩阵**（含 C4-c 三种磁盘状态；C4-b 错误返回对照） | 步骤 1 的 helper 新点 + 现有 Snapshot hooks | 各点 SIGKILL/错误类型、磁盘字节、旧/新/缺失/临时文件、重启恢复全部断言通过；UNKNOWN 边界明确记录 |
| 7 | **C9 并发 Snapshot/Close/命令提交**（C9-1~C9-5；确定 channel/barrier/gate 同步替代全部固定 sleep；含 Save/Close 先后与竞争、多次保存与命令并发、旧不覆盖新） | C1/C2/C4 基础设施、独立参考、`testSnapshotSpecs()` | Close 不等待已进入保存在当前行为被验证、Close 后保存返回 `ErrEngineClosed`、竞争允许集与不变量、无命令不必要阻塞、maxActive=1、最终 Snapshot=最新记录参考状态、重启一致 |
| 8 | **C10 汇总复核与全量门禁**：所有故障点映射、子进程/临时目录残留检查、重复稳定性运行、验收命令 | C1—C9 全部测试 | `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...` 全通过；无残留 |

### 9.2 依赖关系与执行原则

- 先做纯确定性文件/格式与错误边界（C8/C6），再做真实 SIGKILL 崩溃矩阵（C1—C4/C5-b/C10），最后做并发（C9）与全量回归；避免基础设施不稳定污染结果。
- 每个崩溃用例独立 `t.TempDir()`，不共享 WAL/Snapshot；先父进程构造 fixture 并关闭 Engine，再启动子进程/注入故障，再在父进程检查磁盘/重启。
- 不进入阶段 D；不修改生产代码；如实施中发现生产缺陷，应停止并单独报告等待批准后再修复。

---

## 10. 已确定设计决策（原待确认项已关闭）

以下为架构审核确认的设计决策，C 阶段实施按此执行，不再作为待确认项：

1. **C1/C2 测试基础设施扩展（仅测试文件）**：批准在 C 实施阶段修改测试 helper/测试文件（不修改生产代码）：
   - C1 新增 `snapshot_before_save`：子进程打开 Engine 后、调用 `SaveSnapshot` 前通过 readiness/hold pipe 阻塞；分别覆盖旧 Snapshot 存在与无 Snapshot。
   - C2 新增/参数化帧头部分写 `snapshot_temp_partial_header`（写入 `<16B` 帧头前缀）与 Payload 部分写 `snapshot_temp_partial_payload`（完整 16B 头+部分 payload）；现有 `snapshot_temp_partial` 仅用于既有回归，不替代 Header 部分写边界。
   - 保留阶段 A `crash_helper_other_test.go` 非支持平台显式 Skip 机制；所有新增点沿用确定性注入与超时清理，不使用随机 sleep。
2. **C3 边界实现方式**：C3 的必需边界“临时文件 fsync 后、rename 前”**直接复用现有 crash helper 崩溃点 `snapshot_before_rename`（覆盖生产 `snapshotHooks.rename`）**：其位于 `writeFile`→`syncFile`(fsync 成功)→`closeFile` 成功后、实际 `rename` 调用前，精确落在要求窗口内。现有基础设施**没有**独立“fsync 成功后、close 前”的 `snapshotHooks` 钩子；该相邻窗口不在必需边界内，C 阶段不以 `snapshot_before_rename` 冒充覆盖它，仅在风险/边界说明中注明；不新增可选点。
3. **C4 磁盘观察结果与故障模型边界**：C4 必须分别验证旧 Snapshot 存在、新 Snapshot 存在、Snapshot 缺失三种磁盘观察结果及对应恢复预期（§3.5 表格），并在 `C4-a` 用真实 SIGKILL（仅模拟进程被强制终止）验证同机 VFS rename 后正式 Snapshot 实际状态与重启恢复。**SIGKILL 不等于 OS/内核崩溃，也不等于真实断电；OS/内核崩溃、真实断电、目录项持久性、硬件写缓存丢失均无法由现有 SIGKILL 测试证明，分别保持 UNKNOWN/NOT COVERED，不得混为已验证场景**；不得无依据假定 rename 后一定持久，也不得将 SIGKILL 描述为 OS 崩溃或真实断电测试。
4. **临时 Snapshot 文件策略**：启动时忽略 `.snapshot.tmp-*`，**不自动清理、不删除、不覆盖、不 promote 为正式 Snapshot、不因临时残留报错**；不实现自动清理/垃圾回收。C2/C8 测试仅验证该既有行为和残留不影响正式 Snapshot 加载/损坏判断。
5. **C5 历史 WAL 批次证明方法**：C5-a 已确定采用“结构合法、语义不可重放”的历史 WAL 批次：变异前由原始 WAL 1..S 经 `domain.ApplyBatch` 独立构建 `prefixState@S`；对旧批次仅修改 top-level payload JSON 的 `commandSequence`，采用等长替换（如原 `1` 改为 `9`）并重新计算 CRC，保持 Magic/帧头/Version/Type/Flags/PayloadLength/JSON/事件类型/WALSequence 头部与 payload 一致及 1..N 序号连续完全合法。**先通过导出的 WAL API（`wal.Open` + `ReadAll`/`Scan`/`ReadFrom`）验证变异 WAL 结构校验成功并取回解码旧批次，关闭该 WAL 句柄后再验证错误 Apply**：解码旧批次对 `prefixState@S` 深拷贝及空 StateStore 调用 `domain.ApplyBatch` 均返回 `errors.Is(err, domain.ErrInvalidSequence)`。恢复必须从 `Snapshot.LastAppliedWALSequence+1` 开始；若实现错误地从旧 WAL 序号 Apply，必须触发 `domain.ErrInvalidSequence`，测试明确失败。不得破坏 WAL 帧头、CRC、JSON 或序号合法性。
6. **C8 Snapshot 损坏与错误断言**：正式 Snapshot 损坏（CRC/截断/长度/版本/Schema/结构解码或不变量失败等）**必须启动失败**：返回明确 sentinel、nil Engine、不 Ready、WAL 锁释放、文件不被修改；**禁止静默忽略或自动回退全量 WAL Replay**，不自动创建空状态。错误断言统一使用 `errors.Is` 匹配稳定 sentinel 或稳定错误分类（必要时检查包装错误链），**禁止依赖完整错误字符串匹配**。结构解码/实体引用结构错误允许并期望 `ErrSnapshotInvalidPayload`，解码成功但状态不变量不成立返回 `ErrSnapshotInvalidState`；两类均必须 fail-fast，不修改生产代码以统一 sentinel。仅保持现有文档化人工显式移除损坏 Snapshot 后的全量 WAL Replay 路径（C8-f，非自动）。
7. **C9 确定性同步与失败清理**：C9 全部用例（包括既有并发测试中固定 `time.Sleep(100ms)`）**全部改为确定性同步设计**：使用 channel/barrier、`snapshotHooks.writeFile` 等 hook 的进入/释放 gate、完成 channel 与有界超时失败保护；**不使用固定或随机 `time.Sleep` 作为同步/成功条件**；所有 gate 释放只注册一次 `t.Cleanup(cleanupAll)`（或等价且经证明不受 Go `t.Cleanup`/`defer` LIFO 影响的机制），`cleanupAll` 严格按 §3.10 F1 第 3 条顺序执行 `releaseGate()`（`sync.Once`）→ 有界等待并检查 SaveSnapshot goroutine 返回结果 → 按 F1 第 10 条前置条件检查临时文件 → 仅在确认无 worker 仍可能访问测试目录后清理测试目录/Engine 资源；`cleanupAll` 不得调用 `t.Fatal`/`t.Fatalf`/`FailNow` 中途终止，应通过 `t.Errorf` 或统一结果上报收集错误；二次超时且 worker 未返回时按 F1 第 11 条报告 FAIL 与资源状态、不得删除仍可能被 worker 使用的目录、不得标记 PASS；worker goroutine panic 必须 `defer recover()` 上报主 goroutine，`go test -timeout` 硬超时等无法保证清理的路径按 F1 第 9 条标 UNKNOWN；不得依赖 `CloseWithError` 等待 SaveSnapshot。全部并发用例需通过 `-race`。
8. **C7 多市场规格**：C7 **固定复用 `engine/snapshot_test.go:testSnapshotSpecs()`**（ETH 默认规格 + BTC `PriceScale=1000,QtyScale=1000,TickSize=1,LotSize=1`）；参考 `domain.NewStateStore` 与 `OpenEngineWithMarketSpecs` 使用同一 specs。
9. **C9 Close 与 SaveSnapshot 并发边界**：纳入 C9，至少覆盖 5 类场景（C9-1~C9-5）：
   - SaveSnapshot 已进入保存流程（已捕获并阻塞在 hook），Close 开始；
   - Close 已完成，SaveSnapshot 调用；
   - SaveSnapshot 与 Close 同时竞争（barrier）；
   - 多次 SaveSnapshot 与命令提交并发；
   - 并发保存不会让旧状态覆盖新 Snapshot。
   已确定当前行为验收口径：`CloseWithError` 不等待已进入保存流程的 `SaveSnapshot`；已关闭后调用 `SaveSnapshot` 返回 `ErrEngineClosed`；同时竞争允许的结果集合为 `{nil, ErrEngineClosed}`（取决于 closed 检查先后），但必须保证无损坏/半写正式 Snapshot、无临时残留、Close 错误为 nil、重启后与独立参考一致；不修改生产代码改变该行为。C9 全部用例必须使用 **`OpenEngine(realPath)`（`cleanup==nil`）持久化 Engine，禁止使用 Close 会 cleanup 临时目录的 `NewEngine*`**；C9-1/C9-3 验证 WAL 锁释放时临时 `wal.Open` 句柄必须关闭；SaveSnapshot 的 `writeFile` gate 释放后必须继续执行**捕获的原始 `hooks.writeFile` 或 `defaultSnapshotHooks().writeFile`**（生产不存在导出函数 `defaultWrite`）；`{nil, ErrEngineClosed}` 结果集合以无文件 I/O 错误为前置条件；C9-4/C9-5 的命令集合必须顺序无关，或由单 goroutine 按固定顺序提交，禁止依赖不确定队列调度断言全部成功。C9-1 成功保存后正式 Snapshot 必为新@S，旧基线@S0 只允许在释放 gate 前验证，不允许作为成功保存后的恢复结果。所有 gate 释放、超时/失败清理、SaveSnapshot goroutine 等待与结果检查、临时文件清理遵循 §3.10 F1 强制约束（含 Go cleanup LIFO 与单一 `cleanupAll`、异常终止边界及 `.snapshot.tmp-*` 断言前提），不得依赖 `CloseWithError` 等待 SaveSnapshot。
10. **平台与故障模型范围**：真实 SIGKILL 测试仅在 `linux || darwin || freebsd || netbsd || openbsd || dragonfly` 运行（与 WAL flock 一致），其他平台显式 `t.Skipf`，不得伪通过；不要求提供 OS/VM 级故障注入脚本。**SIGKILL 只用于模拟进程被强制终止：SIGKILL 不等于 OS/内核崩溃，也不等于真实断电**；OS/内核崩溃、真实断电、目录项持久性、硬件写缓存丢失、内核 syscall 中断窗口、真实 EIO/ENOSPC 均明确标记 **UNKNOWN/NOT COVERED**，不作为 PASS 宣称；OS 崩溃与真实断电为不同故障模型，不得混为已验证场景。C 阶段不进入阶段 D、不修改生产代码、WAL/Snapshot 格式或 HTTP API；若实施发现生产缺陷，停止并单独报告等待批准。

---

## 11. 本次计划阶段文件与仓库状态说明（供审查）

- **本次修订文件**：仅 `docs/STAGE2_3_6_C_TEST_PLAN.md`（基于架构审核结果的计划修订；文档此前已存在，本次就地修订，未新增其他文件）。
- **生产代码是否修改**：否（零修改）。
- **测试代码是否修改**：否（零修改；既有 `engine/snapshot_test.go`、`engine/crash_helper_unix_test.go`、`engine/state_assert_test.go`、`engine/persistence_test.go` 等仅阅读调查，未改）。
- **配置和依赖是否修改**：否（`go.mod`、`go.sum` 未改，无第三方依赖变更）。
- **是否提交、推送、部署**：均否。
- **Git 状态基线**（本次仅修订计划文档；既有阶段 2.3.2—B 的修改/未跟踪文件保持原状）：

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

- **设计假设状态**：**无未确认设计假设**；原 §10 待确认项已全部替换为 §10 已确定设计决策（OS/内核崩溃、真实断电、目录项持久性、硬件写缓存丢失均 UNKNOWN/NOT COVERED，SIGKILL 仅模拟进程强制终止且不等同于 OS/内核崩溃或真实断电、临时文件忽略不清理不 promote、C1/C2 新增测试 helper 点、C3 复用 crash helper 点 `snapshot_before_rename` 且不冒充 fsync-close 窗口、C5 结构合法语义不可重放旧批次方法、C8 正式损坏必须启动失败且 `errors.Is` 稳定错误分类、C9 全部确定性同步并纳入 Close/SaveSnapshot 并发边界与 F1 失败清理约束、C7 固定复用 `testSnapshotSpecs()`、Unix SIGKILL 平台/显式 Skip）。

**本阶段仅完成 C 测试计划修订，不实施测试；等待架构审核批准后再进入阶段 C 实施。**


---

## 文档整理后的阶段定位

本计划定义 C1–C10 规格，不单独证明测试执行。执行结果以 .project-execution/stages/2026-12-16_stage2-3-persistence-fault-recovery/implementation-reports/STAGE2-3_IMPLEMENTATION_REPORT_PHASE2_3_6_C_SNAPSHOT_CRASH_RECOVERY_V1.md 为准；早期总计划只作背景。真实断电、OS/内核崩溃及硬件缓存丢失保持 UNKNOWN/NOT COVERED。

**证据边界：**本节仅为跨文档导航，不增加新的测试结果，不改变原报告记录的 Commit、测试命令、执行环境或历史 Git 状态。计划定义预期，只有实施报告记录实际执行结果。
