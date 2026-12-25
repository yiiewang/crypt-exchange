# STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md — Stage 3.6 剩余集成设计修订版 V2（Engine / HTTP / Recovery / 管理 Planner / FZ）

> **文档性质**：**PRE-IMPLEMENTATION DESIGN (REVISION V2) / DESIGN ONLY（事前设计修订版，仅设计）**
>
> - **Task ID / Revision**：`PE-S36-INT-002` / `Rev 1`（仅对本版本输入与授权范围有效；输入或范围变化须由 Maintainer 更新任务后重新审查）。
> - **产物 ID**：`N-D1-V2`（见 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §7）。
> - **Supersedes**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V1.md`（`PE-S36-INT-001` Rev 1，产物 `N-D1`，808 行）。
> - **修订依据**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_ENGINE_RECOVERY_INTEGRATION_V1.md`（`PE-S36-INT-DR-001` Rev 1，`CONDITIONAL PASS`；2 MAJOR + 8 MINOR + 2 INFO）与 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §7 N-D3 启动前置条件。
> - **V1 处置声明**：**V1 原件保持不变、未被改写、未被删除**；本 V2 是当前修订稿，自包含完整设计结论，仅引用 V1 作历史追溯。
> - **修订日期**：2026-12-23。
> - **状态声明**：**V2 尚未经 N-D2-V2 独立审查**；本文档不构成实施授权、不构成用户验收、不构成 Commit/Push/合并/部署授权。本阶段仅授权只读检查仓库并创建/写入本文件。
> - **输入 Git 版本**：分支 `stage3-design`，HEAD `dde668f5dc97990a0eec374cf320f4d44f5cf556` + 未提交脏工作区（保留原状；含既有 WIP、整改成果、N-D1、N-D2 与决策记录）。
> - **授权依据**：用户 2026-12-23 回复「授权」，授权按 N-D2 审查条件产出 V2 修订设计并做独立审查（Manifest §7 N-D1-V2）；代码实施仍未授权。
> - **本文档唯一写入**：仅创建/写入本文件；未修改 V1、其他文档、生产代码、测试代码；未执行任何 Git 写操作。
> - **权威输入**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md`（下称“规格”）、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_CANDIDATE_APPLY_V1.md`、`.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/test-plans/STAGE3_TEST_PLAN_ACCOUNT_LEDGER_V1.md`、`.project-execution/architecture/ARCHITECTURE_DECISIONS.md`（ADR-022）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/review-reports/STAGE3-6_DESIGN_REVIEW_RETROSPECTIVE_V1.md`（D3）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/*/STAGE3-6_*REMEDIATION_V1.md`（M-D1～M-D5 整改成果）、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_RETROSPECTIVE_V1.md`、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/retrospective/STAGE3-6_RETROSPECTIVE_REMEDIATION_MANIFEST_V1.md` §4～§7、`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/decisions/STAGE3-6_DECISION_RECORD_REMEDIATION_CONTINUE_V1.md`。
> - **诚实性声明**：本文提到的未来测试名、验收证据、命令均为实施后的目标要求，不是已通过结果；当前 FZ-01～FZ-11 仍为 `NOT COVERED`，真实断电/硬件缓存丢失语义仍为 `UNKNOWN`，`BLOCKER-01`～`BLOCKER-06` 仍开放。

---

## 0. V2 修订记录与独立审查条件关闭索引

### 0.1 修订记录（V1 → V2）

| 项 | V1（历史） | V2 修订 |
|---|---|---|
| 版本 / 任务 | `PE-S36-INT-001` Rev 1 / `N-D1` | `PE-S36-INT-002` Rev 1 / `N-D1-V2`，Supersedes V1；V1 原件保留 |
| `ledger.ValidAssetID` | 引用不存在的导出 API，且 `ledger/market.go` 列为“原则上不改” | 批准在 `ledger/market.go` 新增导出薄封装 `ValidAssetID` 复用 `ledger/state.go:396` 的既有 `validAssetID`；纳入白名单与 §8.1 |
| `wal/append_expected_test.go` | 被指定为 FZ-10 落位但未入白名单/迁移清单，使用旧 `openWAL`（旧 `wal.Open`） | 明确加入测试白名单与 §9.4 迁移；迁移到 `OpenStrict` 测试 helper；保留既有正向测试并承载 FZ-10 目标测试 |
| DEC 提案 | `DEC-01`～`DEC-09` + 未编号 `DEC-UNKNOWN`；部分写成设计内已定 | `DEC-01`～`DEC-09` 全部整理为待用户批准提案；新增 `DEC-10`（多 SYSTEM 账户选择规则）、`DEC-11`（`CancelOrderArgs.OrderID` 类型）；删除 `DEC-UNKNOWN` |
| 管理 Planner | 缺 `CreatedAt>=0`；`CREATE_ASSET` 调不存在 API | 明确 `CreatedAt>=0`（7 类 Planner 公共前置）与负时间测试；`AssetID` 调用 `ledger.ValidAssetID` |
| 多 SYSTEM 账户 | 文字含糊且引用 `DEC-UNKNOWN` | 固定规则（筛选 `SYSTEM+ACTIVE`，无则拒绝，多个取最小 `AccountID`），编号 `DEC-10`，补无/多/冻结系统账户确定性测试 |
| `CancelOrderArgs.OrderID` | `uint64/int64?` 未决 | 推荐统一 `uint64`（`DEC-11`），HTTP 严格十进制解析，拒绝 0/负数/溢出/非数字；记录迁移 |
| 不变量验收 | `PlacementSeq`/SettlementGroup/Trade/TradeSettlement/OrderBook、Snapshot/Replay 重算一致性映射不足 | §9.3/§10.1 增加显式测试条目与验收追踪 |
| Snapshot 故障注入 | 未明确 engine 侧跨包注入层 | Engine 包内 `saveSnapshotFn` 字段默认 `ledger.SaveSnapshotFile`；ledger 内部文件阶段注入点单独定义 |
| 启动无副作用测试 | 统一断言过宽；§9.4 留有问句 | 按阶段区分（配置/旧格式失败无副作用 vs OpenStrict 成功后监听失败不回滚已创建 WAL）；删除问句，固定严格读取 helper |
| `GetBook` | 误引 `DEC-06` | 独立表述只读查询语义；`DEC-06` 仅限 fail-stop 后 `SaveSnapshot`；明确 closed/closing 与 fail-stop 行为 |
| 工作区计数 | 44 项未说明折叠口径 | 明确 `git status --short` 折叠行 vs `--untracked-files=all` 展开项的实际命令输出 |
| `OpenStrict` 锁生命周期 | 未集中说明双扫描与失败路径 | §7.1 明确持锁 `ReadAllRecords()`、双扫描成本、失败关闭路径、不重开 WAL、不改 `SnapshotValidator` 签名 |

### 0.2 N-D2 审查问题关闭索引

| 审查编号 | 严重度 | V2 关闭位置 | 关闭方式摘要 |
|---|---|---|---|
| `INT-DR-MAJOR-01` | MAJOR | §3.5A、§4.1、§4.2、§4.4、§8.1 | `ledger/market.go` 新增导出 `ValidAssetID(value string) bool`，委托既有 `validAssetID`（单一来源）；`matching/management_planner.go` 调用该 API；不复制规则；`ledger/market.go` 入白名单，`ledger/market_test.go` 补导出测试 |
| `INT-DR-MAJOR-02` | MAJOR | §3.5B、§7.5、§9.2、§9.4 | `wal/append_expected_test.go` 入测试白名单与迁移清单；`openWAL` 改为 strict helper（`OpenStrict`）；保留既有 AppendExpected 正向测试；FZ-10 明确定位 |
| `INT-DR-MINOR-01` | MINOR | §3.3 `DEC-01`、§4.2、§9.3、§9.4 | 开通流程显式包含 `CREATE_ACCOUNT(SYSTEM)`；测试 bootstrap helper 约定先创建 SYSTEM 账户；运维文档披露；不强行禁止冻结，冻结全部 SYSTEM 后 `SIMULATED_CREDIT` 确定性拒绝 |
| `INT-DR-MINOR-02` | MINOR | §3.3 `DEC-11`、§5.2、§6.2、§8.1、§9.3、§9.4 | 统一 `CancelOrderArgs.OrderID uint64`；Engine 校验 `>=1`；HTTP `strconv.ParseUint` 严格解析拒绝 0/负数/溢出/非数字；迁移测试与 API 变更清单 |
| `INT-DR-MINOR-03` | MINOR | §4.1、§4.2、§4.4、§9.3 | 7 类 Planner 公共前置 `CreatedAt >= 0`；负数/边界测试断言不返回 Batch、状态不变 |
| `INT-DR-MINOR-04` | MINOR | §3.3 `DEC-10`、§4.2、§9.3 | 正式编号 `DEC-10`；规则固定为筛选 `SYSTEM+ACTIVE`、无则拒绝、多个取最小 `AccountID`；补无/多/冻结系统账户确定性测试；固定清算账户 ID 需求说明需 Genesis 扩展与另行授权 |
| `INT-DR-MINOR-05` | MINOR | §9.3、§10.1、§10.2 | 增加 `LastPlacementSeq`/`PlacementSeq` 不变量、SettlementGroup/Trade/TradeSettlement/OrderBook 交叉一致性、Snapshot/Replay 重算一致性的显式测试落位与验收条目 |
| `INT-DR-MINOR-06` | MINOR | §7.4、§9.3 | 明确 Engine 侧 `saveSnapshotFn` 字段注入层（默认 `ledger.SaveSnapshotFile`；测试阻塞/失败后 defer 复位；不并行）；ledger 自身文件阶段注入点归 `ledger/snapshot_test.go` |
| `INT-DR-MINOR-07` | MINOR | §6.4、§9.3、§9.4 | 分阶段定义 `TestStage36ServerStartupNoSideEffects`：配置/非法数据/旧格式拒绝无文件副作用；全新目录 OpenStrict 成功后监听失败不回滚已创建 WAL（除非另行规格澄清/授权）；删除 §9.4 问句并固定 strict 读取 helper |
| `INT-DR-MINOR-08` | MINOR | §5.2、§5.3、§6.2、§9.3 | `GetBook` 独立只读语义：不写 WAL/不改状态；fail-stop（未关闭）仍返回最后发布快照；closing/closed 时 Enqueue 拒绝 `ErrEngineClosed`（HTTP 503）；删除对 `DEC-06` 的误引 |
| `INT-DR-INFO-01` | INFO | §2.1 | 明确 `git status --short` 折叠口径（43 行）与 `--untracked-files=all`（45 项：23 M + 2 D + 20 未跟踪）及 V2 创建后的增量说明 |
| `INT-DR-INFO-02` | INFO | §7.1 | 明确 `OpenStrict` 返回后同一 `*wal.WAL` 仍持排他锁，`ReadAllRecords()` 只读双扫描成本可接受；失败关闭 WAL、不截断、不重开、不 fallback、不改 `SnapshotValidator` 签名 |

### 0.3 状态边界

- 本 V2 关闭的是**设计层面的条件**（方案明确、可实施、可审查），不表示代码已实现、测试已执行或 FZ 已通过。
- 所有 `DEC-01`～`DEC-11` 仍为 **pending user approval**，V2 正文按推荐方案展开设计要求；用户未批准前不得视为已批准决策。
- N-D2-V2 审查由独立 Reviewer 于本文件交付后执行；本文件不自我宣告审查通过。

---

## 1. 目标、非目标与覆盖范围

### 1.1 目标

在既定规格与已通过的整改基线（`MAJOR-01`～`MAJOR-07`、`MINOR-03`，M-D5 `PASS`）之上，为 `BLOCKER-01`～`BLOCKER-06` 产出可实施、可独立审查、可分阶段授权的完整事前设计：

| BLOCKER | 本文对应设计章节 |
|---|---|
| `BLOCKER-01` Engine/HTTP/Recovery 迁移 | §5、§6、§7、§10 |
| `BLOCKER-02` 幂等运行时语义 | §5.3、§5.4、§9 |
| `BLOCKER-03` 严格启动恢复与旧路径退场 | §7.1～§7.3、§7.5、§8 |
| `BLOCKER-04` Snapshot 生命周期锁与 Close 语义 | §7.4、§7.6、§9 |
| `BLOCKER-05` FZ-01～FZ-11 与最终验证 | §9、§10 |
| `BLOCKER-06` 管理/模拟入账/资金模式 Planner 与 10 类 CommandType Engine API | §3、§4、§5.2、§5.5 |

同时明确 `MAJOR-08`（范围外文件）保持现状、不修改不追认。

### 1.2 非目标（不得在实施中顺带解决）

1. 不实现 Stage 3.5 → Stage 3.6 旧 WAL/旧 Snapshot/旧 domain 数据迁移或兼容读取（ADR-022）；旧数据仅识别并拒绝，不删除/截断/覆盖。
2. 不证明真实断电/硬件缓存丢失语义（保持 `UNKNOWN`）；SIGKILL 仅证明进程崩溃。
3. 不新增外部交易业务功能、真实资金接入或新的 HTTP 管理路由（管理命令仅通过 Engine 内部 API）。
4. 不修改 `README.md`、`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/` 删除状态、既有 `docs/*`（除非用户另行逐项书面授权）。
5. 不修改本设计之外的规格文本；若发现规格与代码/整改冲突，登记 `UNKNOWN`/待决项，不擅自改规格。
6. 不修改 `wal.SnapshotValidator` 既有签名（M-D5 已验证 API），不修改 CXS3 DTO/严格校验/不变量语义。
7. 不执行 Commit、Push、合并、部署，不授予实施授权。

---

## 2. 输入基线、实际只读检查结果与现状差距

### 2.1 本轮实际执行的只读命令与结果

以下命令由本 Design agent 在 `/data/workspace/crypt-exchange` 实际执行（只读；执行日期 2026-12-23，V2 文件创建前基线）：

| 命令 | 实际结果 |
|---|---|
| `git branch --show-current` / `git rev-parse HEAD` | `stage3-design` / `dde668f5dc97990a0eec374cf320f4d44f5cf556` |
| `git status --short` | **43 行**（`docs/stages/stage3/stage3-6/` 下的 3 个未跟踪文档被折叠为一行 `?? docs/stages/`；23 个 `M` + 2 个 `D` + 18 个未跟踪行） |
| `git status --short --untracked-files=all \| wc -l` | **45**（展开后：23 `M` + 2 `D` + 20 `??`；未跟踪包括 8 个 `docs/STAGE3_6_*`、3 个 `docs/stages/...`（决策记录、N-D1、N-D2）、7 个 `ledger/` 新文件、2 个 `wal/` 新文件） |
| `git status --short --untracked-files=all \| awk '{print $1}' \| sort \| uniq -c` | `20 ??`、`2 D`、`23 M` |
| `git diff --stat` | `25 files changed, 2451 insertions(+), 2293 deletions(-)`（相对 HEAD 的累计工作区口径，含既有 WIP 与整改成果） |
| `git diff --check` | 无输出，exit 0 |
| `go test -count=1 ./...` | exit 0；`root 0.421s`、`domain 0.006s`、`engine 2.102s`、`ledger 0.068s`、`matching 0.013s`、`wal 0.443s`（旧在线路径 + 低层新代码并存状态） |
| `go vet ./...` | 无输出，exit 0 |
| `grep -rn "TestStage36" --include='*.go' .` | 无匹配（FZ/Stage 3.6 目标测试不存在；`wc -l` 为 0） |
| `grep -rn "AddMarket" --include='*.go' .` | 无匹配（`AddMarket` 已移除） |
| `grep -rn "validAssetID\|ValidAssetID" ledger/ wal/ matching/` | 仅有未导出 `validAssetID`：`ledger/state.go:396`、`wal/codec.go:2465`，以及测试 `ledger/state_test.go:182 TestValidAssetID`、`wal/codec_test.go:918 TestValidAssetID`；**无导出 `ledger.ValidAssetID`** |
| `grep -rn "openWAL(" wal/*_test.go` | `wal/append_expected_test.go` 9 处、`wal/wal_test.go` 35 处；`openWAL` 定义于 `wal/wal_test.go:23-29` 并调用旧 `wal.Open(path)`（`wal/wal.go:77`） |
| `grep -n "^func Test" wal/append_expected_test.go` | 6 个既有测试：`TestAppendExpectedWritesAndReopens`、`TestAppendExpectedSequenceAndValidation`、`TestAppendExpectedRejectsInvalidBatchBeforeWrite`、`TestAppendExpectedConcurrentSameExpectedOnlyOneSucceeds`、`TestAppendExpectedFailureModes`、`TestNextSequenceClosedAndExhausted` |
| `git status` / mtime（补充） | 当日（2026-12-23）仅 `docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md`、决策记录、N-D1、N-D2 有修改；无生产/测试代码当日改动 |

**口径说明（关闭 `INT-DR-INFO-01`）**：直接 `git status --short` 因目录折叠显示 43 行；展开未跟踪文件为 `--untracked-files=all` 的 45 项。V2 文件创建后会新增 `docs/stages/.../STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md` 这一未跟踪文件：`--untracked-files=all` 将变为 46 项，`git status --short` 仍为 43 行（同一折叠目录行），不修改任何其他文件。以上数字为本次命令实际输出，不沿用 V1/N-D2 的历史数字。

**本轮未执行、未声称执行**：`go test -race -count=1 ./...`、覆盖率、`gofmt`、FZ-01～FZ-11 目标测试、SIGKILL 子进程测试、故障注入测试、固定种子模型测试、真实断电/OS/磁盘故障测试、任何 Git 写操作、任何代码修改。D3/M-D5/N-D2 报告中的历史测试结果仅作为历史证据引用。

### 2.2 当前实际代码现状与差距（基于源码，不依赖文档转述）

| 维度 | 当前事实 | 关键证据 | 与规格目标差距 |
|---|---|---|---|
| 在线 Engine 状态 | 仍为 `domain.StateStore`（`Engine.state atomic.Pointer[domain.StateStore]`）；查询/下单/撤单仍走旧 domain 事件模型 | `engine/engine.go:135-145,206-220,264-296`、`engine/execution.go` | 规格 §5.1 要求在线状态 `*ledger.StateStore`、全部 10 类 CommandType 经单 schema Planner/Apply；未实现 |
| Engine 持久化/提交 | `walHandle` 仍要求 `Append(domain.EventBatch)`；启动调用旧 `wal.Open`；提交先 `wal.Append` 再 `Apply` 再发布 | `engine/persistence.go:15-21,49`、`engine/execution.go` | 规格 §5.2 要求 `OpenStrict`、Planner→`ledger.ApplyBatch` Candidate→`AppendExpected`→核对序号→原子发布同一 Candidate；当前顺序违反“先 Apply 后 WAL”与 fail-stop |
| 旧 Snapshot | `SnapshotMagic = "CXSN"`；`snapshotHooks` + `snapshotMu`；无 `lifecycleMu`/`closing` | `engine/snapshot.go:22,120-189,382-634`、`engine/engine.go:142-145` | 规格 §6.1/§6.2 要求 `CXS3` 全量 ledger Snapshot、生命周期锁、Close 等待/线性化；未实现 |
| 启动恢复 | 旧 `loadStartupState` + `replayWALFrom` 使用 domain 状态与旧 CXSN；无 `OpenStrict`/CXS3/WAL 记录 S 边界/前缀缺口/增量 S+1/Full Replay 对比 | `engine/persistence.go:98-152` | 规格 §6.3 严格恢复编排未实现 |
| 幂等运行时 | 旧 Engine 在 `domain.StateStore.LocalIdempotency` 读写旧 hash；旧 `hashPlaceRequest` 与规格 §4.2 RequestHash 编码不同 | `engine/execution.go` | 规格 §4.2/§5.2 永久 Index、同 Key/Hash 重放、冲突拒绝、并发同 Key 单 WAL/单 Apply 未实现 |
| 管理/模拟入账/资金模式 Planner | `matching` 仅 `PlanLimit`/`PlanMarket`/`PlanCancel`（`matching/planner.go:912-997`），无 7 类非订单 Planner；`ledger.ValidAssetID` 不存在（仅 `ledger/state.go:396` 内部 `validAssetID`） | `matching/planner.go`、`ledger/state.go:396`、`ledger/market.go` | `BLOCKER-06` 未实现；V2 通过 `ledger/market.go` 导出 `ValidAssetID` 关闭 API 缺口 |
| HTTP/Server | `main.go` 使用 `domain.*`/`engine.Command`；`CancelOrderArgs.OrderID` 为 `int64`（`engine/engine.go:73-76`），`main.go:269` 用 `strconv.ParseInt`；`runServer` 先 `os.MkdirAll`；无必填元数据校验 | `main.go:12-300`、`server.go:25-88`、`engine/engine.go:73-76` | 规格 §5.3 新契约未实现；`OrderID` 类型待 `DEC-11` 确认 |
| 旧路径退场 | 旧 `wal.Open`（含 `.lock` + 数据 fd 锁）、旧 `Append(domain.EventBatch)`、旧 `encodePayload`/`decodePayload`、旧 `scanFile` 截断路径、旧 engine CXSN 仍在，测试通过 `openWAL` 依赖旧 `Open` | `wal/wal.go:77,159,441`、`wal/codec.go`、`wal/append_expected_test.go`、`wal/wal_test.go:23-29`、`engine/persistence.go:49` | 规格 §5.2/§6.3/§6.4 要求旧在线路径不可达并移除或隔离；未实现；V2 已把 `wal/append_expected_test.go` 纳入迁移 |
| 已整改低层能力（可用基线） | `Cursors`、`IdempotencyIndex`、10 类 RequestHash、`NewGenesisState`、`CXS3` fail-closed 配置校验、`ApplyBatch`、`OpenStrict` 同 fd 锁/严格扫描/错误分类/失败清理/`SnapshotValidator`、`CommandMeta`/Cursors 只读校验、`clientOrderId`、旧 Reservation 载体拒绝 | `ledger/cursor.go`、`ledger/idempotency.go:216-260`、`ledger/apply.go`、`ledger/batch_validation.go`、`ledger/snapshot.go:302,998,2548,2601`、`wal/open_strict.go:23-44,73-237`、`matching/planner.go:23-167`、`ledger/order.go:15,57-62` | 主体完成并获 M-D5 `PASS`；仍为“孤岛”，无在线生产调用方 |

### 2.3 已审查整改成果（必须遵循、不得回退）

1. **`MAJOR-01` 锁目标**：`OpenStrict` 同数据 fd 排他锁/同 fd 扫描/同 fd 追加且不创建 `.lock`；旧 `wal.Open` 保留 `.lock` 并额外锁数据 fd；两者互斥；Stage 3.6 完成后旧入口须退场（§7.5），不得新增旧入口调用方。
2. **`MAJOR-02` `clientOrderId`**：统一 1..64 字节 ASCII 可见字符 `0x21..0x7E`，严格 Codec、Apply、Order 静态记录与 Snapshot/Replay 同步校验；`wal.ValidClientOrderID` 为唯一字符集来源。
3. **`MAJOR-03` Snapshot 配置 fail-closed**：`DecodeSnapshotPayload`/`DecodeSnapshotRecord`/`LoadSnapshotFile` 显式传入非空 `expectedMarkets` 与非零 `expectedMaxIdempotencyEntries`，缺失/非法返回 `ErrSnapshotInvalidConfig`；禁止 nil/0 跳过分支。
4. **`MAJOR-04` Planner 元数据契约**：`matching.CommandMeta` 是订单命令唯一元数据来源；Planner 拒绝零/不匹配 `RequestHash`，只读校验 Cursor 与输入序列/ID，不修改状态、不自动回填 Hash。
5. **`MAJOR-05` Genesis/市场**：`NewGenesisState(markets []MarketBinding, maxIdempotencyEntries uint64)` 为唯一公开市场构造入口；`AddMarket` 已移除；结构校验与运行时资产 ACTIVE 校验拆分；发布后禁止市场配置变更；WAL 不得有市场变更事件。
6. **`MAJOR-06` 旧 Reservation 载体**：旧两事件载体的拒绝由 `ErrLegacyReservationCarrier` 在事件集合前置校验触发；不得重新引入兼容分支。
7. **`MAJOR-07`/`MINOR-03` 严格 WAL 打开**：`OpenStrict` 错误分类、失败路径目录/字节不变（除已记录的 `ErrLocked` 并发例外）、严格扫描无截断分支、`SnapshotValidator` 在持 WAL 锁期间调用。
8. **Snapshot 键顺序裁定（`INFO-REM-02`）**：编码确定性强制；解码接受任意合法对象键顺序但拒绝重复 key/未知字段/缺字段/类型/排序/尾随 token；重新编码必须输出规范确定性字节。

### 2.4 `BLOCKER` 与 `MAJOR-08` 状态判定

| 编号 | 当前状态 | 证据 | V2 设计关闭方式 |
|---|---|---|---|
| `BLOCKER-01` | 开放（未实现） | §2.2 前四行 | §5、§6、§7、§10 |
| `BLOCKER-02` | 开放（未实现） | §2.2 幂等运行时 | §5.3、§5.4 |
| `BLOCKER-03` | 开放（部分低层已整改；编排未实现） | §2.2 启动恢复/旧路径 | §7.1～§7.3、§7.5、§8 |
| `BLOCKER-04` | 开放（未实现） | §2.2 旧 Snapshot 生命周期 | §7.4、§7.6、§9 |
| `BLOCKER-05` | 开放（全部 `NOT COVERED`） | grep 无 `TestStage36` | §9、§10 |
| `BLOCKER-06` | 开放（未实现） | `matching/planner.go` 仅 3 个公开 Plan 函数；无 `ledger.ValidAssetID` | §4、§5.2、§5.5 |
| `MAJOR-08` | 未决（保留现状，待用户逐项确认授权） | 脏工作区含范围外文件；D4 决定保留现状 | 本设计不修改、不追认；§3.5C 禁止列表 |

### 2.5 需要显式登记的设计冲突、风险与解释点（不擅自改规格）

1. **旧 Engine 测试与规格目标冲突**：现有 `engine/*_test.go`、`main_test.go`、`main_stage2_3_2_test.go`、`server_test.go` 大量依赖 `domain.StateStore`、`domain.EventBatch`、`CXSN`、`Close must not wait for SaveSnapshot`（`engine/snapshot_stage236c_c9_test.go:294-305`）、空状态 `SaveSnapshot` 成功（`engine/snapshot_test.go`）以及无需账户/资产/资金模式即可下单；本设计按规格制定测试重写/退役策略（§3.5B、§9.4），不保留旧断言。
2. **`SnapshotValidator` 签名边界与锁生命周期（关闭 `INT-DR-INFO-02`）**：现有 `wal.SnapshotValidator` 仅接收 `(snapshotPath string, walLastSequence uint64)`（`wal/open_strict.go:29-44`）。V2 维持其签名不变；`OpenStrict` 返回时同一 `*wal.WAL` 仍在数据 fd 上持有排他锁（`wal/open_strict.go:211-237` 返回前未释放锁），恢复编排在 `OpenStrict` 返回后、启动 goroutine 前调用同一实例的 `w.ReadAllRecords()`（`wal/wal.go:323-341`，使用严格扫描的只读 `ReadAt`）完成记录 S 边界校验；不关闭、不重开 WAL，失败时 `w.Close()` 释放锁并返回错误；双扫描成本（OpenStrict 内一次 + ReadAllRecords 一次）可接受，详见 §7.1。不得在 `OpenStrict` 返回后重开 WAL（同一路径会 `ErrLocked`，亦可能引入 TOCTOU）。
3. **默认市场与业务开通语义（关闭 `INT-DR-MINOR-01` 的设计输入）**：规格要求 Genesis Accounts/Assets 为空；`SIMULATED_CREDIT` 必须有 `Type=SYSTEM && Status=ACTIVE` 的清算账户（`ledger/journal.go:264-316`、`ledger/apply.go:180-200`）；管理命令仅通过 Engine 内部 API。`DEC-01` 推荐开通序列显式加入 `CREATE_ACCOUNT(SYSTEM)`，并约定测试/运维约定（见 §3.3、§9.3）；否则新目录下 `SIMULATED_CREDIT` 必然拒绝。
4. **规格 §8 文件清单与 `ledger.ValidAssetID`**：规格 §8 明确允许修改 `ledger/market.go`（Genesis 初始化、MarketBinding 结构/资产校验拆分、ConfigHash 校验）。V2 在 `ledger/market.go` 新增导出薄封装 `ValidAssetID(value string) bool { return validAssetID(value) }`，复用 `ledger/state.go:396` 既有实现，避免触碰 `ledger/state.go`/`apply.go`/`journal.go`/`order.go` 等“原则上不改”文件，也避免在 `matching` 复制字符集规则（§3.5A、§4.1、§8.1）。`wal/codec.go:2465` 的包内 `validAssetID` 为既有整改基线（`ledger` 导入 `wal`，依赖方向禁止 `wal` 导入 `ledger`），V2 不修改它、不新增第三份规则；未来若需代码级完全统一（例如由 `wal` 导出共享 helper 再由 `ledger` 委托），属独立重构，需另行授权，非本阶段范围。
5. **新增源文件**：`matching/management_planner.go`、`engine/management.go`、`engine/recovery.go` 及对应 `_test.go` 为规格 §8 清单扩展，标为需 `DEC-08` 批准；不批准则必须并入规格列出的既有文件。
6. **旧路径“移除”与整改测试的过渡**：M-D5 的旧/新锁互斥测试依赖旧 `wal.Open` 仍存在。若 `DEC-02` 选“移除”，这些测试迁移为旧格式 fixture 拒绝测试；`wal/append_expected_test.go` 的 `openWAL` 迁移为 strict helper（`INT-DR-MAJOR-02`）。
7. **`CancelOrderArgs.OrderID` 类型（关闭 `INT-DR-MINOR-02`）**：`wal`/`ledger`/`matching` 内部 OrderID 均为 `uint64`（`matching/planner.go:51`，`ledger/order.go`），旧 engine 为 `int64` 且 HTTP 用 `ParseInt`。V2 推荐统一 `uint64` 并严格十进制解析（`DEC-11`，§5.2、§6.2、§8.1）；若用户选择保留 `int64`，必须显式拒绝 `<=0` 并证明 `<= MaxInt64`，且与规格 §4.2 CANCEL `orderId` 8 字节大端编码映射一致。
8. **启动失败副作用口径（关闭 `INT-DR-MINOR-07`）**：`runServer` 移除提前 `os.MkdirAll` 后，配置校验/旧格式拒绝阶段无文件副作用；但 `<全新目录> + 合法配置` 下 `OpenStrict` 已创建 WAL/目录后若 `net.Listen` 失败，按 `OpenStrict` 语义与规格，`CloseWithError` 不删除该 WAL（见 §6.4、§9.3 分阶段断言）。若产品要求监听失败清理新建目录/WAL，须另行规格澄清与授权，不在 V2 擅自假设。
9. **`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` §8 列有 `wal/schema.go`**，但当前 schema DTO 与规格一致，V2 预计不改 `wal/schema.go`；若实施发现必须改 schema 字段须停止并报告。
10. **工作区历史 WIP 与整改成果并存**：按 D4/M-D5 不执行 Git 回退，不修改既有 WIP；实施必须先完成新 Engine/测试迁移再移除旧路径。

---

## 3. 范围、待用户批准提案、实施阶段与文件白名单

### 3.1 目标范围（未来实施，须另行授权）

- `matching`：新增 7 类非订单命令确定性 Planner（Account/Asset/FundsMode/SimulatedCredit），共享 `CommandMeta`/Cursor/RequestHash 校验；AssetID 使用 `ledger.ValidAssetID`；不修改 Ledger 规则为 Planner 服务。
- `engine`：在线状态切换为 `*ledger.StateStore`；单写者 10 类 CommandType + `GetBook` 查询；幂等 Lookup/Replay/Conflict/永久保留/容量准入；Planner→Candidate Apply→AppendExpected→序号核对→原子发布；fail-stop；管理命令内部 API；只读查询快照；`lifecycleMu`/`closing` Snapshot 生命周期；严格启动恢复；旧路径退场。
- `main.go`/`server.go`：适配新 Engine、MarketBinding 精度、新必填元数据、严格数值解析与 400 前置拒绝；保持路由、成功/错误响应结构兼容；启动/关闭流程。
- `wal`：`OpenStrict`/`AppendExpected`/`NextSequence`/`ReadAllRecords` 成为唯一在线/启动 WAL 路径；旧 `Open`/`Append(domain.EventBatch)`/旧 Codec/旧 `scanFile` 截断路径退场（移除或隔离，推荐移除导出在线入口）。
- `ledger`：在已整改基线上做最小 API 增强（导出 `ValidAssetID` 薄封装；条件性导出只读 Lookup/恢复辅助；Snapshot 故障注入点与目录 fsync sentinel），不改变 schema、持久化字段、Apply 纯函数语义。
- 测试：FZ-01～FZ-11 目标测试、Engine/HTTP/Recovery/Snapshot 生命周期/并发/子进程/故障注入/固定种子模型/Reference、关键不变量、旧测试迁移（含 `wal/append_expected_test.go`）；不新增 `*_extra_test.go`。

### 3.2 明确非目标

遵照 §1.2；另不实现：多市场 HTTP 路由扩展、管理 HTTP 路由、账户/资产 HTTP 查询、真实运营部署编排、外部数据库或分布式共识、Genesis 固定清算账户 ID 字段扩展（见 `DEC-10`，需另行授权）。

### 3.3 待用户批准提案（`DEC-01`～`DEC-11`，全部 **pending user approval**）

> **重要**：以下全部为待用户批准的提案，不是已批准决定。V2 后续章节为便于审查，按“推荐方案”展开设计细节；若用户选择可选方案或拒绝某项，相关章节须修订并重新审查，不得直接进入实施。

| 编号 | 待决问题 | 推荐方案（待批准） | 可选方案 | 影响 / 风险 | 额外授权 |
|---|---|---|---|---|---|
| `DEC-01` | `main.go`/HTTP 默认 Genesis 市场与账户/资产开通流程 | 默认 `Market="ETH", BaseAssetID="ETH", QuoteAssetID="USDT", PriceScale=100, QtyScale=100, TickSize=1, LotSize=1`；`EngineConfig{Markets, MaxIdempotencyEntries}` 显式配置；测试/运维通过 Engine 内部 API 顺序：① `CREATE_ACCOUNT(SystemAccountID, SYSTEM)`（测试/运维约定使用 `AccountID=1`，协议本身不强制）→ ② `CREATE_ACCOUNT(userID, USER)` → ③ `CREATE_ASSET(Base)`/`CREATE_ASSET(Quote)` → ④ `PREPARE_FUNDS_MODE` → ⑤ `ACTIVATE_FUNDS_TRADING` → ⑥ `SIMULATED_CREDIT` → ⑦ 下单；不新增 HTTP 管理路由、启动不自动写业务事件 | 自动 bootstrap（不符合规格“不自动写业务事件”趋势，不推荐）；或自定义默认市场/账户 ID 约定 | 决定 HTTP 测试夹具、`main` 默认行为、运维启动前置步骤；无此决定则空 Genesis 下 HTTP 下单/模拟入账必然业务拒绝；冻结全部 SYSTEM 账户会导致 `SIMULATED_CREDIT` 无清算账户可用（不新增协议禁令，按确定性拒绝处理） | 否（仅业务配置/文档与测试约定）；若要求启动自动创建账户/资产则需规格变更与另行授权 |
| `DEC-02` | 旧路径退场形态 | 从生产代码移除 `wal.Open`、`wal.Append(domain.EventBatch)`、`wal.ReadAll`/`ReadFrom`/`Scan`、旧 `encodePayload`/`decodePayload`、旧 `scanFile` 截断路径、旧 engine CXSN 编解码；保留 `domain` 包（含 decimal 工具）但禁止在线路径引用 `StateStore`/`EventBatch`；旧 WAL/Snapshot fixture 仅在 `_test.go` 构造；`wal/append_expected_test.go` 迁移到 `OpenStrict` | 隔离旧代码到不被 `engine`/`main`/`server` 引用的内部位置，并满足 FZ-01 不可达静态检查；但不得新增调用方 | 决定 `wal/wal_test.go`、`wal/append_expected_test.go`、`wal/open_strict_test.go`、`wal/codec_test.go` 与旧锁互斥测试的迁移/删除范围；移除为推荐且与规格 §6.3“移除或隔离”一致 | 否（属于既定 BLOCKER-03 收口）；实施仍需按 `DEC-07` 单独授权 |
| `DEC-03` | Snapshot 目录 fsync 失败报告语义 | `ledger` 新增导出 sentinel `ErrSnapshotDirSyncUncertain`；rename 后目录 open/sync/close 失败包装返回该 sentinel 且 `SaveSnapshot` 返回错误、不报成功；不删除已 rename 文件；启动可加载新或旧文件（UNKNOWN）；`ledger/snapshot.go` 增加包内文件阶段故障注入点 | 不新增 sentinel，仅返回包装 OS 错误；或保存成功后仅记录日志（不报错，不推荐，违反规格不误报成功） | 决定错误断言与测试表达；不改变真实断电/硬件缓存丢失 `UNKNOWN`；增强 `ledger/snapshot.go` 需批准 | 是（批准修改 `ledger/snapshot.go` 增加 sentinel 与包内注入点） |
| `DEC-04` | HTTP 元数据优先级与旧错误状态兼容 | POST body/header 同名字段同时提供且不同 → 400；仅头或仅 body 合法则采用；`accountId`/`clientOrderId`/`X-Account-ID`/幂等元数据缺失或非法统一 400；保留既有 `invalid order type` 417 与 `order not found` 400 结构；DELETE 的 `market` 使用首选/默认市场配置；body JSON 解析失败推荐 400（或保留 417） | header 优先于 body；或保留 JSON 解析失败 417；或更严格拒绝未知字段 | 决定旧 HTTP 客户端兼容测试与状态码映射表；旧客户端必须补齐元数据（规格强制） | 否 |
| `DEC-05` | `OpenEngine(path)` 兼容默认配置 | 保留 `OpenEngine(path)` 作为显式默认配置包装（`DEC-01` 默认 binding + `ledger.DefaultMaxIdempotencyEntries`）；新增 `OpenEngineWithConfig(path, EngineConfig)` 为规范入口，要求显式非空 `Markets` 与 `MaxIdempotencyEntries>=1`；不提供 nil/0 回退 | 移除 `OpenEngine(path)`，只保留显式配置入口（破坏兼容更大） | 决定公开 API 兼容面与 Genesis 配置可审计性 | 否 |
| `DEC-06` | 是否允许 fail-stop 后 `SaveSnapshot` 保存最后已发布状态 | 允许：只读捕获 published Candidate，不影响 fail-stop 语义（不清理 fail 错误、不恢复写命令）；若 WAL 可能已写未发布，保存旧 published 状态是安全的，重启由 WAL Replay 补齐 | fail-stop 后 `SaveSnapshot` 返回确定性 error（需定义错误） | 仅影响快照运维与测试；**仅适用于 `SaveSnapshot`，不适用于 `GetBook` 查询语义**（见 `INT-DR-MINOR-08`） | 否 |
| `DEC-07` | 分阶段实施授权方式 | 按 §3.4 P1→P6 分阶段分别授权/独立审查/验收；每阶段完成后更新证据 | 一次性授权全部 P1～P6，但仍须独立审查与阶段验收 | 决定后续任务拆分与风险暴露 | 是（每个实施阶段均需用户明确实施授权） |
| `DEC-08` | 新增源文件白名单扩展 | 批准 `matching/management_planner.go`、`engine/management.go`、`engine/recovery.go` 及对应 `_test.go`（命名遵循 `a.go→a_test.go`）；批准 `wal/append_expected_test.go` 迁移与 `ledger/market.go` 最小修改（`INT-DR-MAJOR-01/02`） | 不批准新文件，将逻辑并入规格 §8 原有文件（可审查性较差） | 影响实现组织与审查粒度；本 V2 全部新增/修改文件见 §3.5 | 是 |
| `DEC-09` | FZ 证据的 Commit 字段在未提交状态下如何记录 | 若用户未授权 Commit，证据表记录 `HEAD` + 工作区 diff 指纹（如 `git diff --binary \| sha256sum`）并明确标 `Commit=UNVERIFIED_DUE_TO_NO_COMMIT`；不得伪造 Commit；若授权 Commit 后，在提交后补充 Commit SHA 并复跑基线 | 暂不产出 FZ 验收记录直到授权 Commit（阻塞验收） | 满足规格 §7.3 证据字段要求且不伪造 | 否（记录方式）；Commit 本身另需授权 |
| `DEC-10`（新，替代 `DEC-UNKNOWN`） | `SIMULATED_CREDIT` 系统清算账户选择规则 | 筛选 `state.Accounts` 中 `Type=SYSTEM && Status=ACTIVE` 的全部账户；不存在 → 返回确定性错误（matching 包新增 sentinel `ErrNoActiveSystemAccount`，`errors.Is` 可判定，不写 WAL、不改变状态）；存在多个 → 取 `AccountID` 最小者，确定性且不受 map 迭代顺序影响；错误信息记录不存在/筛选条件；不新增 Genesis 配置字段 | 多个时拒绝并要求唯一 SYSTEM 账户；允许运维配置固定 `ClearingAccountID`（需在 Engine/Genesis 配置新增字段并修改规格与快照配置哈希，另行授权） | 系统清算账户选择是 `SIMULATED_CREDIT` 确定性核心；影响 Planner/Apply/Reference/固定向量；无系统账户时明确拒绝 | 否（采用最小 AccountID 规则）；若选 Genesis 固定配置则需规格变更与另行授权 |
| `DEC-11`（新） | `CancelOrderArgs.OrderID` 公共类型与 HTTP 解析 | 统一为 `uint64`（与 `wal`/`ledger`/`matching` 内部类型及 CANCEL RequestHash `orderId` u64be 一致）；Engine 校验 `OrderID>=1`、0 为命令级拒绝；HTTP `DELETE /order/:id` 用 `strconv.ParseUint(param,10,64)` 严格解析，拒绝空/正负号/小数点/指数/非数字/溢出/0；旧 `not-a-number` 仍 400 `{"msg":"order not found"}`；重复撤单不同 Key 仍 400 `order not found`，同 Key/Hash 幂等重放原 200 | 保留 `int64`，显式拒绝 `<=0` 并检查 `<= math.MaxInt64`（兼容旧调用方更大，但需额外边界证明并映射 CANCEL Hash 编码） | 决定公开 API 破坏面、HTTP 边界与迁移测试；`uint64` 最符合单一 schema 与规格 §4.2 编码 | 否（设计修订内明确）；属于公开 API 变更纳入 §8.1 |

**DEC 状态统一标注**：`pending user approval`。本 V2 未替用户作出批准；后续任何实施开始前须将用户决定记录到独立决策记录文件（由后续授权任务创建/更新，本任务不修改既有文档）。

### 3.4 分阶段实施顺序与任务拆分（供授权，不授予授权）

| 阶段 | 任务 ID 建议（Maintainer 分配） | 范围与交付 | 依赖 | 可独立验收标准 |
|---|---|---|---|---|
| P0 | 设计审查与决策 | N-D1-V2（本文）→ N-D2-V2 独立审查 → 用户对 `DEC-01`～`DEC-11` 决定并记录 | 本文 | 无未关闭 MAJOR；DEC 决策记录完成 |
| P1 | `PE-S36-INT-P1` 管理与资金 Planner | `matching/management_planner.go`（新）+ `matching/management_planner_test.go`（新）；`ledger/market.go` 新增 `ValidAssetID` 薄封装 + `ledger/market_test.go` 导出测试；7 类命令确定性 GLOBAL Batch、`ManagementResult`、`AccountVersionChanges`、`RequestHash`/Cursors/`CreatedAt>=0` 校验、SYSTEM 账户选择规则；不接触 Engine/HTTP | P0（`DEC-08`、`DEC-10` 决定） | 纯函数测试、状态不变、Apply 与 Planner 输出逐字段一致、无生产调用方回退；`ValidAssetID` 与既有 `validAssetID` 用例一致 |
| P2 | `PE-S36-INT-P2` Engine 核心迁移与严格恢复 | `engine/engine.go`、`execution.go`、`management.go`（新）、`persistence.go`、`recovery.go`（新）、`snapshot.go`（最小 SaveSnapshot/注入层）；`ledger` 最小只读/恢复辅助（如 `DEC-05` 需要）；对应 `engine/*_test.go` 重写；旧 Engine 测试迁移第一步 | P1 + P0 决定 | 单写者 10 类命令、Lookup/Replay、提交协议、严格启动恢复、管理 API、`OrderID uint64`；无旧 domain 在线状态；FZ-10/FZ-02/03/04/05/06/07/08/09/11 的 Engine 相关用例可运行 |
| P3 | `PE-S36-INT-P3` Snapshot 生命周期与 Close 语义 | `engine/snapshot.go`、`engine/engine.go`（`lifecycleMu`/`closing`/Close 顺序）；`engine/snapshot_test.go`、`engine/recovery_test.go`（快照/恢复交互）；`ledger/snapshot.go` 仅允许经批准的 `DEC-03` sentinel 与包内注入点 | P2 | 生命周期状态机、Close 等待进行中 Snapshot、等待中 Save 返回 closed、多 Save 线性化、空状态拒绝、CXS3 保存/加载、故障注入/清理；Engine 注入层与 ledger 注入层分别验证 |
| P4 | `PE-S36-INT-P4` HTTP/Server 适配 | `main.go`、`server.go`、`main_test.go`、`server_test.go`；合并/重写 `main_stage2_3_2_test.go`；新契约、UseNumber、严格 uint64 解析、400 前置、响应兼容、启动/关闭分阶段断言 | P2、P3 | HTTP 新契约与兼容边界、无幂等预检、响应丢失重试、关闭顺序、启动失败分阶段无副作用口径通过 |
| P5 | `PE-S36-INT-P5` 旧路径退场与测试收口 | 若 `DEC-02` 选移除：`wal/wal.go`、`wal/codec.go`、`wal/open_strict.go`（仅注释/导出边界调整）、`wal/wal_test.go`、`wal/append_expected_test.go`、`wal/codec_test.go`、`wal/open_strict_test.go`；`engine` 旧 CXSN 测试文件退役/合并；`domain` 旧代码仅保留且不在线引用 | P2、P4 | FZ-01 旧在线路径不可达；无旧 `Open`/`Append(domain.EventBatch)`/`CXSN` 可达；旧格式仍识别拒绝且字节不变；全量测试 PASS |
| P6 | `PE-S36-INT-P6` FZ-01～FZ-11 最终验收与证据 | 各包目标测试集中总检、SIGKILL 子进程、故障注入分级、固定种子 Reference、race/vet/基线命令；证据记录（按 `DEC-09`，不修改既有 docs 除非授权） | P1～P5 | §10 验收标准逐项满足；未覆盖项如实标注 |

说明：FZ 目标测试随相关阶段落位（FZ-01 codec 在 P5 收口；FZ-10 WAL 并发在 P5/`wal/append_expected_test.go`，Engine 部分在 P2/P3；FZ-06/07 在 P1/P2）；P6 负责最终逐项复跑与证据矩阵，不允许以整体 `go test ./...` 替代逐项映射。

### 3.5 文件范围白名单、禁止列表与测试迁移

#### A. 未来实施允许修改/新增/删除的生产文件（扩展项须经用户批准，`DEC-08`）

| 文件 | 动作 | 阶段 | 内容 |
|---|---|---|---|
| `matching/management_planner.go` | 新增 | P1 | 7 类非订单 Planner 与共享校验（§4）；调用 `ledger.ValidAssetID` |
| `engine/engine.go` | 修改 | P2/P3 | `*ledger.StateStore` 状态、`EngineConfig`、10 类 Command 类型/Args/Reply、`CancelOrderArgs.OrderID` 改 `uint64`（`DEC-11`）、`lifecycleMu`/`closing`、Close/Save 协调、查询快照、`saveSnapshotFn` 字段 |
| `engine/execution.go` | 重写 | P2 | 单写者命令处理、幂等 Lookup/Replay、提交协议、order 命令调用 Planner、错误映射；删除旧 domain event builders/hash/attach |
| `engine/management.go` | 新增 | P2 | 7 类管理命令参数构造、调用管理 Planner、结果/回复转换 |
| `engine/persistence.go` | 重写 | P2 | `OpenEngineWithConfig`/`OpenEngine`、WAL handle 仅 strict API、启动恢复调用、fail-stop、ephemeral cleanup |
| `engine/recovery.go` | 新增 | P2 | 严格恢复编排（`OpenStrict` + SnapshotValidator 捕获 + 同实例持锁 `ReadAllRecords` 校验 S 边界/前缀/增量 S+1 + Full/Incremental 测试辅助） |
| `engine/snapshot.go` | 重写 | P2/P3 | CXS3 `SaveSnapshot`（`lifecycleMu`/`closing`）、`saveSnapshotFn` 注入字段默认 `ledger.SaveSnapshotFile`、`SnapshotPathForWAL`/`Engine.SnapshotPath`；删除旧 CXSN 编解码 |
| `main.go` | 修改 | P4 | 新 Engine 配置/实例精度、UseNumber、严格 `ParseUint`、400 前置、响应兼容、启动关闭 |
| `server.go` | 修改 | P4 | 启动（移除提前 `os.MkdirAll`）、关闭顺序、路由保持 |
| `wal/wal.go` | 修改 | P5 | `AppendExpected`/`NextSequence`/`ReadAllRecords`/`Close` 最终语义确认；按 `DEC-02` 移除旧 `Open`/`Append`/`ReadAll`/`ReadFrom`/`Scan`/`scanFile` 截断路径（或隔离） |
| `wal/codec.go` | 修改 | P5（按 `DEC-02`） | 移除/隔离旧 `encodePayload`/`decodePayload` 旧 domain Codec；保留 strict Codec、`ValidClientOrderID`、`looksLikeLegacyDomainPayload` 只读识别；**不改动**既有包内 `validAssetID` 语义（`wal/codec.go:2465`） |
| `wal/open_strict.go` | 修改（有限） | P5 | 仅清理过渡注释/旧入口互斥注释；不改严格状态机、错误分类、`SnapshotValidator` 签名 |
| `ledger/market.go` | 修改（最小，**关闭 `INT-DR-MAJOR-01`**） | P1 | 新增导出只读辅助 `func ValidAssetID(value string) bool { return validAssetID(value) }` 并补文档注释；委托 `ledger/state.go:396` 既有实现，不改变现有行为；不修改 Genesis/ConfigHash 逻辑 |
| `ledger/snapshot.go` | 修改（最小，需 `DEC-03` 批准） | P3 | 增加 `ErrSnapshotDirSyncUncertain` 包装；增加包内文件阶段故障注入点（`snapshotCreateTemp`/`snapshotWrite`/`snapshotSyncFile`/`snapshotCloseFile`/`snapshotRename`/`snapshotSyncDir`/`snapshotRemove` 包内变量或等价 ops 结构，默认真实实现）；`LoadSnapshotFile` 可加 `os.Stat` 大小预检查（不改错误语义）；不改变 CXS3 DTO/校验语义 |
| `ledger/idempotency.go` / `ledger/state.go` | 修改（最小，需批准，仅当需要） | P2 | 仅当需要：导出只读 `LookupIdempotency` 或恢复辅助；不得改变持久化字段/Clone 语义/校验规则；**V2 不再要求为 `ValidAssetID` 改 `ledger/state.go`** |
| `wal/schema.go` | 不改（除非列出并批准） | — | 当前 schema 已满足规格；若需变更即停止并报告 |
| `ledger/apply.go`、`ledger/order.go`、`ledger/batch_validation.go`、`ledger/cursor.go`、`ledger/journal.go`、`ledger/reservation.go`、`ledger/settlement.go`、`ledger/orderbook.go` | 原则上不改 | — | 整改基线不得回退；若发现必须修复的缺陷须单独报告并获扩围批准（`ledger/order.go`/`settlement.go`/`orderbook.go` 的校验逻辑已存在，仅测试文件按 §3.5B 补验收用例） |

#### B. 测试文件白名单与旧测试迁移策略（必须遵守 `a.go→a_test.go` 命名，不得新增 `*_extra_test.go`）

| 测试文件 | 动作 | 说明 |
|---|---|---|
| `ledger/market_test.go` | 修改（最小） | 新增 `TestValidAssetIDExported`（或等价名称）验证 `ledger.ValidAssetID` 正反例与长度/字符集边界（与 `ledger/state_test.go:182` 既有内部用例一致并补充边界）；不改弱既有测试 |
| `wal/append_expected_test.go` | **修改（新增白名单，关闭 `INT-DR-MAJOR-02`）** | 全部 9 处 `openWAL` 迁移为 strict helper（见 §7.5、§9.4）；保留 6 个既有 AppendExpected/NextSequence 正向与失败测试（语义改为 strict WAL）；新增 FZ-10 目标测试 `TestStage36FZ10AppendExpectedConcurrentSingleWinner`（可与既有并发测试并存或由其承担同名目标并保留原断言语义，不删除有效覆盖）；故障注入（`w.writeFn`/`w.syncFn`）保持包内字段，不并行 |
| `wal/wal_test.go` | 重写/迁移 | 仅 strict WAL 行为；新增/保留 `openStrictWALForTest(t, path)` helper 调用 `OpenStrict(path)`；若 `DEC-02` 移除旧 `Open`，删除旧 `.lock`/旧格式截断测试与 `openWAL`/`appendBatch` 旧 helper；保留旧格式拒绝测试（旧 fixture 由测试代码构造） |
| `wal/open_strict_test.go` | 修改 | 保留整改成果全部严格测试；`TestOpenStrictRejectsLegacyOpenLock`/`TestLegacyOpenRejectsOpenStrictLock` 按 `DEC-02` 改为仅旧格式 fixture 拒绝/移除（隔离分支可保留）；补空文件/锁/目录不变/旧入口不可达/双扫描后读一致断言 |
| `wal/codec_test.go` | 修改 | FZ-01/FZ-03 strict codec、标识符限制、Result Union、10 命令 RequestHash 矩阵；删除/迁移旧 domain codec 测试；保留 `TestValidAssetID`（包内严格 Codec 校验） |
| `ledger/idempotency_test.go` | 修改 | RequestHash 10 命令独立复算；永久保留/无过期/容量语义辅助测试 |
| `ledger/batch_validation_test.go` | 修改 | FZ-03/04/05 与结果/Scope/Key/容量校验 |
| `ledger/apply_test.go`、`ledger/order_test.go`、`ledger/reservation_test.go`、`ledger/journal_test.go`、`ledger/state_test.go` | 修改（最小） | FZ-06/07/08/09/11 目标用例；`ledger/order_test.go` 增加 `PlacementSeq`/`LastPlacementSeq` 不变量测试（§9.3）；保持已整改旧载体拒绝测试；不弱化既有断言 |
| `ledger/settlement_test.go`、`ledger/orderbook_test.go` | 修改（最小，**关闭 `INT-DR-MINOR-05`**） | 增加 SettlementGroup/Trade/TradeSettlement 交叉一致性、Orderbook 与 Orders 交叉一致性正反例；保留既有基线断言 |
| `ledger/snapshot_test.go` | 修改 | CXS3 配置 fail-closed、边界/游标、全 DTO 边界、ledger 内部文件阶段故障注入（`DEC-03`：临时创建/写/fsync/close/rename/目录 fsync/清理）、重放/对比辅助；不承载 Engine 生命周期锁断言 |
| `matching/planner_test.go` | 保持 + 适配 | 现有订单 Planner 测试保持；不 reset Hash；为 Engine 集成提供夹具 |
| `matching/management_planner_test.go` | 新增 | P1 管理与资金 Planner 全量正反例（含 `CreatedAt<0`、`ValidAssetID` 边界、SYSTEM 账户无/多/冻结选择） |
| `engine/engine_test.go` | 重写 | 新 Engine 并发/关闭/查询快照/生命周期 API 测试；引用关闭语义（GetBook）测试 |
| `engine/execution_test.go` | 重写 | 提交协议、幂等运行时、fail-stop、候选不可变、FZ-10 的 `TestStage36FZ10FailedAppendNoPublish`/`TestStage36FZ10PublishSameCandidate`、查询命令并发 |
| `engine/management_test.go` | 新增 | 10 类 CommandType 内部 API/Reply/ManagementResult/幂等重放/CancelOrderArgs.OrderID 边界 |
| `engine/persistence_test.go` | 重写 | OpenEngine 配置、严格 WAL 启动、锁/损坏/回放失败、重启、`ValidAssetID`/OrderID 无关 |
| `engine/recovery_test.go` | 新增 | Snapshot+Incremental vs Full Replay（含 PlacementSeq/Orderbook/Settlement/Index 深相等）、S 边界/前缀缺口/增量 S+1、旧数据拒绝、SIGKILL 子进程、模型测试载体、双扫描持锁/失败关闭 |
| `engine/snapshot_test.go` | 重写 | CXS3 SaveSnapshot、空状态拒绝、生命周期线性化、Engine 侧 `saveSnapshotFn` 阻塞/失败注入、Close 并发；**不保留旧 `Close must not wait` 断言** |
| `engine/snapshot_stage236c_c9_test.go` | 重写/退役 | 旧 Close 语义已被规格 §6.2 取代；有效并发断言迁移到 `engine/snapshot_test.go` 后删除该旧断言文件或改名并入（不得保留旧断言） |
| `engine/snapshot_stage236c_test.go`、`engine/snapshot_stage236c_matrix_test.go`、`engine/stage2_3_2_test.go`、`engine/state_assert_test.go` | 退役/合并迁移 | 旧 CXSN/domain/C9 语义测试；仅迁移仍适用断言到规范命名文件后移除 |
| `engine/crash_helper_unix_test.go`、`engine/crash_helper_stage236c_unix_test.go`、`engine/crash_helper_other_test.go` | 重写/合并 | 旧 domain/CXSN 崩溃断言不适用；新 SIGKILL 子进程辅助放入 `engine/recovery_test.go`（必要时平台构建约束文件，不得以 `_extra_test.go` 命名） |
| `main_test.go`、`server_test.go` | 重写/修改 | 新 HTTP 契约、兼容错误结构、严格 `ParseUint`、启动关闭、分阶段无副作用断言、strict WAL 读取 helper |
| `main_stage2_3_2_test.go` | 合并/退役 | 内容合并进 `main_test.go` 并适配新契约 |
| `domain/*_test.go` | 不改 | `domain` 包不在 Stage 3.6 在线路径；若未来决定删除 domain 旧代码需另行授权 |

#### C. 明确禁止修改/回退的文件（`MAJOR-08` 与范围外）

`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/orderbook.go`、`orderbook/orderbook_test.go`（保持已删除状态，不恢复）、`README.md`、既有 `docs/STAGE3_6_IMPLEMENTATION_SPEC.md`、`docs/STAGE3_6_RETROSPECTIVE_DESIGN.md`、`docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md`、`docs/STAGE3_6_DESIGN_REVIEW.md`、`docs/STAGE3_6_REMEDIATION_*`、`docs/ARCHITECTURE_DECISIONS.md`、`docs/STAGE3_EVENT_SCHEMA.md`、`docs/STAGE3_TEST_PLAN.md`、`docs/IMPLEMENTATION_STATUS.md`、`docs/STAGE3_ARCHITECTURE.md`、`docs/STAGE3_APPLY_DESIGN.md`、本目录既有 `V1`/N-D2/决策记录（后续状态/验收记录由独立授权任务允许）；`domain/*`（除未来单独授权）。

---

## 4. 具体设计 A：管理/模拟入账/资金模式确定性 Planner

### 4.1 设计目标与公共契约

7 类非订单命令：`CREATE_ACCOUNT`、`CHANGE_ACCOUNT_STATUS`、`CREATE_ASSET`、`CHANGE_ASSET_STATUS`、`SIMULATED_CREDIT`、`PREPARE_FUNDS_MODE`、`ACTIVATE_FUNDS_TRADING`，全部生成 GLOBAL Batch（`Scope=GLOBAL, market=""`），遵循规格 §5.1/§4.1/§4.2 与 Schema §4～§7。

公共类型（复用既有 `matching.CommandMeta`，`matching/planner.go:23-30`；新增管理 Planner 不修改其字段）：

- `CommandMeta{ClientID, IdempotencyKey, Scope, RequestID, RequestHash, AccountID}`：
  - Engine 在单写者循环内 Lookup 之后构造；`Scope` 必须等于该命令的 `wal.CommandType`；`ClientID`/`IdempotencyKey`/`RequestID` 必须满足 `ledger.ValidVisibleASCII` 长度上限（64/128/128）；
  - `AccountID` 语义：仅对 `CREATE_ACCOUNT`、`CHANGE_ACCOUNT_STATUS`、`SIMULATED_CREDIT` 为必填 `>=1`；对 `CREATE_ASSET`、`CHANGE_ASSET_STATUS`、`PREPARE_FUNDS_MODE`、`ACTIVATE_FUNDS_TRADING` 必须为 `0`（管理校验函数显式断言）；
  - `RequestHash` 必须非零，且必须等于用 `ledger.*RequestHash` 复算值；Planner 拒绝零 Hash（`ErrInvalidCommandMeta`）和不匹配（`ErrRequestHashMismatch`），不得自动填充；`RequestHash` 规范编码中 `CreatedAt` 不参与（与规格 §4.2 字段列表一致）。
- 所有输入结构包含 `Meta CommandMeta`、`WALSequence`、`CommandSequence`、`FirstEventSequence`、`CreatedAt int64`；模拟入账额外包含 `FirstCreditID`、`FirstJournalID`。Planner 先调用 `validateBaseCursorInputs(state, WALSequence, CommandSequence, FirstEventSequence)`（`matching/planner.go:118-138`，失败包装 `ErrCursorMismatch`），并校验对应 ID 等于 `state.Cursors.Next*ID`。
- **公共时间校验（关闭 `INT-DR-MINOR-03`）**：所有 7 类 Planner 在任何业务前置前显式校验 `CreatedAt >= 0`；`CreatedAt < 0` 返回确定性错误（包装 `ErrInvalidCommandMeta` 或专用输入错误，沿用订单 Planner `matching/planner.go:213,936` 的 `CreatedAt < 0` 拒绝风格），不得生成 Batch/事件、不得调用 `ledger.ApplyBatch`（与 `ledger/apply.go:344,407`、`ledger/batch_validation.go:18` 的 `CreatedAt < 0` 拒绝一致）；`CreatedAt == 0` 合法（与既有订单 Planner/Apply 一致）；`CreatedAt int64` 仅作等值写入事件/幂等结果，不参与算术运算，无溢出路径；JSON/Go 解析层面超出 int64 的输入由 HTTP/Engine 解析阶段拒绝。`CreatedAt` 来自命令时点输入，Replay 原样保留。
- **资产 ID 校验单一来源（关闭 `INT-DR-MAJOR-01`）**：在 `ledger/market.go` 新增并导出：
  ```go
  // ValidAssetID reports whether value is a canonical asset identifier:
  // length 1..32 bytes using only A-Z, 0-9, '_', '-', '.'.
  func ValidAssetID(value string) bool { return validAssetID(value) }
  ```
  委托 `ledger/state.go:396` 既有 `validAssetID`（不复制规则、不改行为）。`PlanCreateAsset`、`PlanChangeAssetStatus`、`PlanSimulatedCredit`、`PREPARE`/`ACTIVATE` 不涉及 AssetID 的按各自字段；凡输入含 `AssetID` 的 Planner 在公共校验内调用 `ledger.ValidAssetID`，失败返回确定性错误（`ErrInvalidCommandMeta` 或 `ErrInvalidAssetID` 包装，`errors.Is` 可判定），不返回 Batch/不修改状态。`matching/management_planner_test.go` 直接测试 `ledger.ValidAssetID` 正反例边界（空、33 字节、小写、`/`、空格、非 ASCII）并验证 Planner 拒绝与 `ledger.ApplyBatch` 一致。`wal/codec.go:2465` 的包内 `validAssetID` 为既有严格 Codec 基线，保留不变（包依赖方向不允许 `wal` 导入 `ledger`）；不新增其他规则副本。
- Planner 不修改 `state`、不访问 WAL/文件/时钟/随机数；`OriginalResponseSummary` 固定 `{200,"OK",""}`；`ExpiresAt` 必须 nil；`RetentionPolicy=permanent`。
- Batch 统一构造：
  - `WALSequence`、`CommandSequence`、`CommandType`、`RequestID`、`IdempotencyKey: &key`（非 nil）、`CreatedAt`、`IdempotencyResult`（含完整字段）、`AccountVersionChanges`（非 nil；无账户变化时 `[]wal.AccountVersionChange{}`）。
  - 单个事件（模拟入账 2 个事件）：`Event.Type == Envelope.EventType == 对应 EventType`；`EventSequence` 连续；`Scope=GLOBAL`、`Market=""`、`Timestamp=CreatedAt`；`Event.Type`/payload 严格匹配。
  - `IdempotencyResult`：`ClientID/Key/Scope/RequestHash` 来自 Meta；`ExecutionStatus=SUCCEEDED`；`OriginalResponseSummary` 固定；`ResultKind` 按 CommandType 映射；`ManagementResult` 只包含该分支字段（非适用字段 nil）；`WALSequence/CommandSequence/EventSequenceStart/EventSequenceEnd/CreatedAt` 与 Batch 一致；`OrderID=nil`、`MatchesSummary=nil`。
- 错误语义：`ErrInvalidCommandMeta`（元数据/Scope/Hash 零值/非法字段）、`ErrRequestHashMismatch`、`ErrCursorMismatch`、`ErrNoActiveSystemAccount`（`SIMULATED_CREDIT` 无可用 SYSTEM+ACTIVE 账户，新增 matching sentinel）、以及确定性业务错误（如 `ledger.ErrAccountExists`/`ErrAccountNotFound`/`ErrAssetExists`/`ErrAssetNotFound`/`ErrInvalidTransition`/`ErrInvalidBatch`，包装为可 `errors.Is` 判定）。Planner 失败不返回 Batch、不写 WAL、不持久化 Index；Engine 映射为命令级拒绝（不 fail-stop）。

### 4.2 7 类 Planner 逐项字段与规则

| CommandType（Scope） | Planner API / 输入 | EventType / Payload 字段（GLOBAL, market=""） | 前置校验（只读） | IdempotencyResult / ManagementResult | AccountVersionChanges / Cursor |
|---|---|---|---|---|---|
| `CREATE_ACCOUNT` | `PlanCreateAccount(state, CreateAccountInput{Meta, WALSequence, CommandSequence, FirstEventSequence, CreatedAt, AccountID, AccountType})` | `AccountCreated{accountId=AccountID, accountType, status:"ACTIVE", createdAt=CreatedAt}` | `CreatedAt>=0`（公共）；`AccountID>=1`；`AccountType∈{USER,SYSTEM}`；`state.Accounts[AccountID]` 不存在；Meta.AccountID==AccountID；Hash=`CreateAccountRequestHash` | ResultKind `ACCOUNT_CREATED`；ManagementResult `{accountId, accountType}` | `AccountVersionChanges=[]`；不消耗 Next*ID |
| `CHANGE_ACCOUNT_STATUS` | `PlanChangeAccountStatus(... AccountID, ExpectedStatus, NewStatus, Reason, Actor)` | `AccountStatusChanged{accountId, expectedStatus, newStatus, reason, actor}` | `CreatedAt>=0`；账户存在；`state.Accounts[id].Status == ExpectedStatus`；`ExpectedStatus/NewStatus∈{ACTIVE,FROZEN}` 且不同；`Reason != ""`；`Actor∈{CLIENT,SYSTEM}`；Meta.AccountID==AccountID；Hash=`ChangeAccountStatusRequestHash` | ResultKind `ACCOUNT_STATUS_CHANGED`；ManagementResult `{accountId, previousStatus=ExpectedStatus, newStatus}` | `AccountVersionChanges=[{AccountID, account.Sequence, account.Sequence+1}]`，检查 `Sequence != MaxUint64`（Apply 校验精确集合/升序）；不消耗 Next*ID |
| `CREATE_ASSET` | `PlanCreateAsset(... AssetID, Scale)` | `AssetCreated{assetId, scale, status:"ACTIVE", createdAt=CreatedAt}` | `CreatedAt>=0`；`ledger.ValidAssetID(AssetID)`（1..32、`A-Z0-9_.-`，单一来源）；`Scale<=18`；资产不存在；Meta.AccountID==0；Hash=`CreateAssetRequestHash` | ResultKind `ASSET_CREATED`；ManagementResult `{assetId, scale}` | `AccountVersionChanges=[]`；不消耗 Next*ID |
| `CHANGE_ASSET_STATUS` | `PlanChangeAssetStatus(... AssetID, ExpectedStatus, NewStatus, Reason)` | `AssetStatusChanged{assetId, expectedStatus, newStatus, reason}` | `CreatedAt>=0`；`ledger.ValidAssetID(AssetID)`；资产存在；当前状态==ExpectedStatus；状态∈{ACTIVE,DISABLED} 且不同；`Reason != ""`；Meta.AccountID==0；Hash=`ChangeAssetStatusRequestHash` | ResultKind `ASSET_STATUS_CHANGED`；ManagementResult `{assetId, previousStatus=ExpectedStatus, newStatus}` | `AccountVersionChanges=[]`；不消耗 Next*ID |
| `PREPARE_FUNDS_MODE` | `PlanPrepareFundsMode(... Reason, Actor)` | `FundsModePrepared{controlVersion=state.Control.ControlVersion+1, expectedPreviousFlags={false,false}, newFlags={true,false}, configHash=state.Control.ConfigHash, reason, actor}` | `CreatedAt>=0`；`state.Control.FundsModeEnabled==false && FundsTradingEnabled==false`；`ControlVersion != MaxUint64`；`Reason != ""`；`Actor∈{CLIENT,SYSTEM}`；`Control.ConfigHash == ledger.MarketsConfigHash(state.Markets)`（状态不变量前置由 Engine/ValidateState 保证）；Meta.AccountID==0；Hash=`PrepareFundsModeRequestHash` | ResultKind `FUNDS_MODE_PREPARED`；ManagementResult `{controlVersion, configHash=Control.ConfigHash, fundsModeEnabled=true, fundsTradingEnabled=false}` | `AccountVersionChanges=[]`；不消耗 Next*ID |
| `ACTIVATE_FUNDS_TRADING` | `PlanActivateFundsTrading(... Reason, Actor)` | `FundsTradingActivated{controlVersion=ControlVersion+1, expectedPreviousFlags={true,false}, newFlags={true,true}, configHash=Control.ConfigHash, reason, actor}` | `CreatedAt>=0`；`FundsModeEnabled==true && FundsTradingEnabled==false`；`ControlVersion != MaxUint64`；`Reason != ""`；`Actor∈{CLIENT,SYSTEM}`；Meta.AccountID==0；Hash=`ActivateFundsTradingRequestHash` | ResultKind `FUNDS_TRADING_ACTIVATED`；ManagementResult `{controlVersion, configHash, fundsModeEnabled=true, fundsTradingEnabled=true}` | `AccountVersionChanges=[]`；不消耗 Next*ID |
| `SIMULATED_CREDIT` | `PlanSimulatedCredit(... AccountID, AssetID, Amount, FirstCreditID, FirstJournalID)` | 2 个事件：① `SimulatedCreditApplied{creditId=FirstCreditID, accountId, assetId, amount, journalId=FirstJournalID, sourceType="SIMULATED_CREDIT", sourceId=FirstCreditID, sourceOrdinal=1, requestId=Meta.RequestID}`（EventSequence=FirstEventSequence）；② `JournalPosted{journalId=FirstJournalID, sourceType="SIMULATED_CREDIT", sourceId=FirstCreditID, sourceOrdinal=1, assetId, reservationId=0, postings=[SYSTEM EXTERNAL_CLEARING Debit amount, USER USER_AVAILABLE Credit amount]}`（EventSequence=FirstEventSequence+1） | `CreatedAt>=0`；`ledger.ValidAssetID(AssetID)`；`state.Control.FundsModeEnabled==true`（Apply `applySimulatedCreditBatch` 现要求，`ledger/apply.go:174-176`）；账户存在且 `Type=USER, Status=ACTIVE`；资产存在且 `Status=ACTIVE`；`Amount>0`；`FirstCreditID==state.Cursors.NextCreditID`、`FirstJournalID==state.Cursors.NextJournalID`、均>=1 且非溢出；**SYSTEM 清算账户选择（`DEC-10` 推荐，待批准）**：遍历 `state.Accounts` 筛选 `Type=SYSTEM && Status=ACTIVE`，取 `AccountID` 最小者；一个都不存在 → 返回 `ErrNoActiveSystemAccount`（确定性拒绝，不写 WAL）；多个时严格取最小 `AccountID` 而非拒绝；Meta.AccountID==AccountID；Hash=`SimulatedCreditRequestHash`；`FirstEventSequence != MaxUint64` | ResultKind `CREDIT_APPLIED`；ManagementResult `{creditId, journalId, accountId, assetId, amount}` | 受影响账户 = `{AccountID, systemAccountID}` 按 AccountID 升序去重；`AccountVersionChanges=[{id, seq, seq+1}]`（检查 `seq != MaxUint64`；与 Apply `ledger/apply.go:270-277,518-557` 精确一致）；消耗 `CreditID=FirstCreditID`、`JournalID=FirstJournalID`（Apply 校验连续推进） |

补充约束：

- `SIMULATED_CREDIT` 的 Journal 必须严格两笔 Posting 且先 Debit 后 Credit；`validateSimulatedCreditJournal`（`ledger/journal.go:264-316`）要求 Debit 为 `SYSTEM EXTERNAL_CLEARING`、Credit 为 `USER USER_AVAILABLE` 且 `posting.AccountID == credit.AccountID`、金额相等、无零金额；Planner 输出必须满足。Journal 中 Debit AccountID 使用所选 `systemAccountID`（最小 `SYSTEM+ACTIVE`）。
- 管理事件 Apply 的 `affected` 返回：`AccountStatusChanged` 返回 `{accountID: existing sequence}`（`ledger/apply.go:360-391`），`AccountCreated`/`AssetCreated`/`AssetStatusChanged`/`Funds*` 返回空 map；因此 Planner 的 `AccountVersionChanges` 必须分别为单元素列表/空数组，不得错位或省略。
- 所有管理 Planner 均需校验 `state.Cursors.ValidateState(state)`（`validateBaseCursorInputs` 内部已做）；若状态不变量失败返回 `ErrCursorMismatch`，不得 Panic；`Plan*` 不修改 `state`，不缓存指针切片（Batch 中 Payload 新分配）。
- `SIMULATED_CREDIT` 仅要求 `state.Control.FundsModeEnabled`（与现有 Apply 一致），不要求 `FundsTradingEnabled`；`PREPARE_FUNDS_MODE` 用于 false→true；`CREATE_ACCOUNT`/`CREATE_ASSET` 无 Funds 模式前置（Apply 允许初始创建）；订单 Planner 仍要求 `FundsTradingEnabled`。
- **多 SYSTEM 账户规则（关闭 `INT-DR-MINOR-04`）**：正式编号 `DEC-10`；推荐“筛选 `SYSTEM+ACTIVE`，不存在拒绝，多个取最小 AccountID”；`AccountID` 最小值为确定性选择，遍历必须扫描全部账户（不得依赖 Go map 迭代顺序或提前 return 首个命中）；错误信息包含筛选条件（`SYSTEM+ACTIVE`）与原因；`SIMULATED_CREDIT` 的目标账户必须为 `USER+ACTIVE`，因此所选 SYSTEM 账户不会与信用目标账户重合。冻结/禁用系统账户行为：`CHANGE_ACCOUNT_STATUS` 允许 ACTIVE↔FROZEN；若所有 SYSTEM 账户被冻结则 `SIMULATED_CREDIT` 按 `ErrNoActiveSystemAccount` 确定性拒绝（不新增协议层禁止冻结规则，避免越出既有 Apply 语义）；运维/测试应保留至少一个 `SYSTEM+ACTIVE` 账户（见 `DEC-01`）。若用户要求固定清算账户 ID，须新增 Genesis/Engine 配置字段并修改规格与配置哈希，属另行授权（`UNKNOWN` 当前未定义），不得在本阶段私自加入。
- 账户/资产 ID 输入边界：`AccountID` 为 `uint64`，`>=1`，不存在负数；`Scale uint8` 由类型约束 0..255，校验 `<=18`；`Amount` 为 `int64`，校验 `>0`，不参与乘法/加法溢出（Apply 校验余额溢出）。HTTP 不暴露管理命令路由，管理输入由 Engine 内部 API 类型化传入。

### 4.3 Engine 管理命令内部 API 参数

`engine/management.go`（或并入 `execution.go`，取决于 `DEC-08`）定义：

```go
type CreateAccountArgs struct { AccountID uint64; AccountType wal.AccountType }
type ChangeAccountStatusArgs struct { AccountID uint64; ExpectedStatus, NewStatus string; Reason string; Actor wal.Actor }
type CreateAssetArgs struct { AssetID string; Scale uint8 }
type ChangeAssetStatusArgs struct { AssetID string; ExpectedStatus, NewStatus, Reason string }
type SimulatedCreditArgs struct { AccountID uint64; AssetID string; Amount int64 }
type PrepareFundsModeArgs struct { Reason string; Actor wal.Actor }
type ActivateFundsTradingArgs struct { Reason string; Actor wal.Actor }
```

`Command` 增加对应指针字段；`CommandType` 枚举新增 7 个值（见 §5.1）；管理命令不新增 HTTP 路由，仅通过 `Engine.Submit/Enqueue`。Engine 构造 `matching.CommandMeta` 时，`AccountID` 按 §4.1 规则填充，`RequestHash` 调用对应 `ledger.*RequestHash`（`RequestHashMeta{ClientID, IdempotencyKey, RequestID}`），不得由 Planner 自行计算或回填。

### 4.4 Planner 错误分类与测试要求

- 所有非法输入（含 `CreatedAt < 0`、非法 `AssetID`、无可用 SYSTEM 账户、元数据/Hash/Cursor/业务前置失败）必须返回确定性错误且不返回部分 Batch；`errors.Is` 可判定 `ErrInvalidCommandMeta`/`ErrRequestHashMismatch`/`ErrCursorMismatch`/`ErrNoActiveSystemAccount` 或对应 ledger sentinel；禁止 panic/日志代替错误。
- `matching/management_planner_test.go` 覆盖 7 类 Planner ×（合法成功、零/错配 Hash、非法元数据、Cursor 偏移/溢出、`CreatedAt=-1` 及 `0` 边界、业务前置失败、状态深比较不变、生成 Batch 通过 `ledger.ApplyBatch` 后状态与期望一致、ManagementResult 与事件逐字段一致、`AssetID` 正反例（空/`btc`/`BTC/USD`/33 字节/边界 32 字节）、`SIMULATED_CREDIT` 系统清算账户选择：无 SYSTEM、仅 USER、仅有 FROZEN SYSTEM、单个 ACTIVE SYSTEM、多个 ACTIVE SYSTEM 取最小、最小账户冻结后改取次小；多 SYSTEM 用例重复运行 ≥100 次以证不依赖 map 迭代顺序）；必须使用独立 RequestHash 复算或直接调用 `ledger.*RequestHash`（不放宽校验）。
- `ledger/market_test.go` 覆盖 `ledger.ValidAssetID` 正反例与现有 `ledger/state_test.go:182 TestValidAssetID` 保持一致；`ledger/market.go` 仅新增委托封装，不改 `validateMarketBindingStructure` 行为。

---

## 5. 具体设计 B：Engine 集成

### 5.1 Engine 状态、配置与公开类型

- 状态：`Engine.state atomic.Pointer[ledger.StateStore]`；`Engine` 仅由单写者 goroutine 修改状态（提交发布）；查询读取原子指针构造独立值；`StateSnapshot()` 返回 `*ledger.StateStore` 的 `Clone()`（深拷贝，含 Cursors/IdempotencyIndex 嵌套指针），禁止返回 `current` 或 map/slice 引用。
- 配置：

```go
type EngineConfig struct {
    Markets               []ledger.MarketBinding // 必须非空、结构合法、唯一，作为 Genesis 不可变配置
    MaxIdempotencyEntries uint64                 // 必须 >=1
}
```

  - `Validate()` 不产生文件副作用：先调用 `ledger.NewGenesisState(cfg.Markets, cfg.MaxIdempotencyEntries)` 或等价校验验证配置，再打开 WAL（避免 `OpenStrict` 创建新 WAL/目录后才发现配置非法，违反目录无副作用）。
  - `OpenEngineWithConfig(path string, cfg EngineConfig) (*Engine, error)`、`NewEngineWithConfig(cfg EngineConfig) (*Engine, error)`（临时 WAL 目录，Close 清理）为规范入口；`OpenEngine(path)`/`NewEngine()` 保留为兼容默认配置包装（使用 `DEC-01`/`DEC-05` 默认 binding 与 `ledger.DefaultMaxIdempotencyEntries`）；不再接受 `domain.MarketSpec` 作为唯一市场配置来源。
- 市场查询：

```go
func (e *Engine) MarketBindingFor(market Market) (ledger.MarketBinding, bool)
```

  - HTTP 与 Engine 内部精度解析均使用实例 `MarketBindingFor`；不得使用包级默认 `engine.MarketSpecFor` 作为全局配置。若要保留旧 `MarketSpecFor`/`domain.MarketSpec` 适配，仅作为纯值转换兼容包装，内部数据源必须是实例 `ledger.MarketBinding`；新代码优先使用 `MarketBindingFor`。
- 时间/测试注入：`Engine.now func() int64`（默认 `time.Now().UnixMilli`），单写者每命令仅取一次 `ts`；测试可通过包内配置替换（不新增导出生产 API）。`CreatedAt` 写入 Batch、Event timestamp、IdempotencyResult，并与 Replay 原样保留；业务 Hash 不包含 `CreatedAt`。
- 错误补录（与 §8.1 一致）：建议新增导出 sentinel `ErrSnapshotEmptyState = errors.New("engine: snapshot empty state")`（可同时包装 `ledger.ErrSnapshotInvalidState`）；`ErrSnapshotDirSyncUncertain` 由 `ledger` 导出并在 `Engine.SaveSnapshot` 错误链保留。

### 5.2 10 类 CommandType 与 Reply 扩展

内部 `CommandType`（engine 包）枚举对应用户输入：

| 内部 Command.Type | 对应 `wal.CommandType` | 参数结构 | 结果 |
|---|---|---|---|
| `CmdPlaceOrder`（`Place.Type==LIMIT\|MARKET`） | `PLACE_LIMIT` / `PLACE_MARKET` | `PlaceOrderArgs{Type,Bid,Market,UseFixedPoint,PriceTicks,QtyUnits,Price,Size,AccountID,ClientOrderID}` | `OrderID`/`Matches`/`OrderRejected` 错误 |
| `CmdCancelOrder` | `CANCEL` | `CancelOrderArgs{Market,OrderID uint64,AccountID uint64}`（**`DEC-11` 推荐，待批准**） | `OrderID`（被撤订单） |
| `CmdCreateAccount` | `CREATE_ACCOUNT` | `CreateAccountArgs` | `ManagementResult` |
| `CmdChangeAccountStatus` | `CHANGE_ACCOUNT_STATUS` | `ChangeAccountStatusArgs` | `ManagementResult` |
| `CmdCreateAsset` | `CREATE_ASSET` | `CreateAssetArgs` | `ManagementResult` |
| `CmdChangeAssetStatus` | `CHANGE_ASSET_STATUS` | `ChangeAssetStatusArgs` | `ManagementResult` |
| `CmdSimulatedCredit` | `SIMULATED_CREDIT` | `SimulatedCreditArgs` | `ManagementResult` |
| `CmdPrepareFundsMode` | `PREPARE_FUNDS_MODE` | `PrepareFundsModeArgs` | `ManagementResult` |
| `CmdActivateFundsTrading` | `ACTIVATE_FUNDS_TRADING` | `ActivateFundsTradingArgs` | `ManagementResult` |
| `CmdGetBook` | （查询，非 CommandType，不写 WAL/幂等/ID/游标） | `GetBookArgs{Market}` | `BookSnapshot` |

- 参数兼容与边界：
  - `PlaceOrderArgs` 增加 `AccountID uint64`（必须 `>=1`）；`CancelOrderArgs` 增加 `AccountID uint64`（必须 `>=1`），`OrderID` 按 `DEC-11` 推荐统一为 `uint64`；Engine 校验 `OrderID >= 1`，`0` 返回命令级拒绝（无 WAL/Index）。`wal`/`ledger`/`matching` 的 OrderID 均为 `uint64`，CANCEL RequestHash 的 `orderId` 按 8 字节大端 `uint64` 编码（规格 §4.2），无需负数映射。若用户选择保留 `int64` 分支，设计须补充显式 `OrderID>0 && OrderID<=math.MaxInt64` 检查、转换与测试，并在 §8.1 记录；V2 推荐 `uint64`。
  - `PlaceOrderArgs` 的 `PriceTicks`/`QtyUnits` 可使用 `domain.PriceTicks`/`domain.QtyUnits` 以保留既有调用语法，Engine 转为 `int64` 传给 `matching`；HTTP 解析必须使用 `domain.Parse*Number` + 实例 binding 转换后的 `domain.MarketSpec`，不得 float64。
- `Command` 顶层幂等字段：`IdempotencyKey`、`ClientID`、`RequestID` 对所有写命令必须非空且合法；缺失/非法为命令级拒绝，不入队执行写入（HTTP 在入队前 400；Engine 同样拒绝并返回明确错误）。`CommandMeta` 由 Engine 构造（§5.3），不得由调用方伪造 Hash。
- `Reply` 扩展（保留既有字段并对齐规格 §5.1）：

```go
type Reply struct {
    Sequence           uint64 // 兼容旧执行序号（每个非重放已执行命令递增）；不替代 CommandSequence
    Matches            []MatchedOrder // 兼容 HTTP 市场单响应（由 MatchSummary + 当前 binding 转换）
    Book               *BookSnapshot
    Err                error

    CommandSequence    uint64
    WALSequence        uint64
    EventSequenceStart uint64
    EventSequenceEnd   uint64
    OrderID            uint64
    IdempotentReplay   bool

    ManagementResult        *wal.ManagementResult // 深拷贝/只读副本；适用时返回
    OriginalResponseSummary *wal.ResponseSummary  // 原始持久化摘要；成功/OrderRejected/重放均返回
    MatchesSummary          []wal.MatchSummary     // 持久化匹配摘要副本（适用时）
}
```

  - 成功写命令：字段来自已发布 Candidate 的 `IdempotencyResult`；`OriginalResponseSummary` 为其副本；`ManagementResult` 深拷贝；`MatchesSummary` 为新切片；`Matches` 从 `MatchesSummary` 按 binding 精度转换（仅市场单用于 HTTP 兼容；限价/撤单可为空）。
  - 幂等重放：`IdempotentReplay=true`，其余字段与首次持久化结果一致；不得再次执行 Planner/Apply/WAL；不改变 `Sequence`（旧 `exec` 只在 `!IdempotentReplay` 时递增，保留）。
  - `OrderRejected`（首次与重放）：`Err = ErrInsufficientLiquidity`（`errors.Is`），同时返回 `OriginalResponseSummary{400,"REJECTED","INSUFFICIENT_LIQUIDITY"}` 与 `OrderID`；`MatchesSummary` 为空切片（不为 nil，需区分）。
  - 命令级拒绝（如余额不足、账户不存在、基金未激活、订单不可撤、幂等冲突、资源上限、`ErrNoActiveSystemAccount`、无效 `OrderID`/`CreatedAt`）：`Err` 为对应业务错误；`IdempotentReplay=false`；不写 WAL/Index；`WALSequence`/`CommandSequence` 等为零，不递增 `Sequence`。
  - **查询（GetBook）独立只读语义（关闭 `INT-DR-MINOR-08`）**：
    - `GetBook` 不写 WAL、不分配 ID、不消耗游标、不进入幂等 Index、不修改 `state`；返回独立 `BookSnapshot`（从 published `StateStore` 复制值构造，不返回 `ledger.Order`/map/slice 引用）。
    - **fail-stop（引擎未关闭）**：`GetBook` 仍只读返回最后已发布状态快照；不返回 fail-stop 错误、不修改状态/WAL；`DEC-06` 仅约束 `SaveSnapshot`，不控制查询。
    - **closing/closed**：`Enqueue/Submit` 因 `closed`/`closing` 返回 `ErrEngineClosed`（HTTP 503）；Close 开始前已入队的查询按既有 drain 语义完成或返回 `ErrEngineClosed`（测试覆盖，见 §9.3）；Close 完成后新查询返回 `ErrEngineClosed`。查询路径不得绕过关闭检查读取已清理资源。
    - 任何情况下查询内部不得触发 `failStop`、WAL 追加或 Snapshot 写入。

### 5.3 单写者命令处理与幂等运行时（`BLOCKER-02`）

所有写命令在 Engine 单写者 goroutine（`run()` 读取 `cmds` channel）中串行执行；HTTP 层不做 Lookup/去重/预检（仅做无状态格式校验与入队）。单写者处理上下文内，某写命令的完整步骤如下（顺序固定，作为验收断言）：

1. **fail-stop / closed 检查**：写命令遇 `e.Failure()!=nil` 返回持久化 fail-stop 错误；`closed`/`closing` 的入队已由 `Enqueue` 拒绝；处理期间不得修改状态。查询命令（`CmdGetBook`）不因 fail-stop 拒绝（按 §5.2 只读返回）；但同样受 `closed/closing` 入队拒绝。
2. **命令级无状态校验**：校验 `Command` 非空/类型合法、元数据字段非空长度/字符集（`ClientID` 1..64、`IdempotencyKey`/`RequestID` 1..128、`clientOrderId` 1..64，均 `0x21..0x7E`）、订单参数/市场存在/精度 tick/lot/正数/金额溢出、`AccountID>=1`、`OrderID>=1`、管理命令 `CreatedAt` 相关输入均由单写者 `now()` 生成（不接受调用方负时间）等纯输入约束；校验 Scope 与 CommandType 对应；构造 `CommandMeta`（`Scope=CommandType`、`AccountID` 按命令）并生成 `RequestHash`（调用 `ledger.*RequestHash` 按规格 §4.2 规范编码）。任一失败返回命令级拒绝（无 WAL/Index/游标变化）。
3. **单写者幂等 Lookup**：`current := e.state.Load()`；`key := ledger.IdempotencyKey{ClientID: cmd.ClientID, Scope: commandType, Key: cmd.IdempotencyKey}`；在 `current.IdempotencyIndex` 直接只读查找：
   - 命中且 `record.RequestHash == cmdMeta.RequestHash`：直接构造 `Reply` 从持久化 `record.Result` 返回（§5.2）；`IdempotentReplay=true`；**不进入 Planner/Apply/WAL**；不改变任何状态/序号；重放构建不得调用 `failStop` 除非内部数据损坏（若发现 `Result` 与 `record.RequestHash` 不一致或字段不可解释，属内部不变量错误 → fail-stop，不返回伪造结果）。
   - 命中且 `record.RequestHash != cmdMeta.RequestHash`：返回 `ErrIdempotencyConflict`（命令级拒绝，不写 WAL/Index、不 fail-stop）。Scope 属于 Key 一部分，同 `Idempotency-Key` 不同 Scope 相互独立（FZ-05）。
   - 未命中：继续。
4. **提交前置条件与序号预期**（fail-stop 边界）：
   - `current.Cursors.LastAppliedWALSequence == e.wal.LastWALSequence()` 必须成立；
   - `expected = current.Cursors.LastAppliedWALSequence + 1`（溢出检查）；读取 `wal.NextSequence()` 必须等于 `expected`；
   - 任一不满足：调用 `e.failStop(...)`，返回 `ErrEngineFailed`/包装错误，**不进入 Planner**、不写 WAL、不发布。
5. **容量准入**（命令级拒绝，不 fail-stop）：
   - 若 `uint64(len(current.IdempotencyIndex)) >= current.MaxIdempotencyEntries`，返回包装 `ledger.ErrResourceLimit` 的错误；不写 WAL、不改变状态、不进入 Planner/Apply。已存在 Key 的 Lookup 已在步骤 3 返回原结果或冲突，不受容量限制（规格 §4.2）。容量在 Candidate Apply 内仍会再次校验（纵深防御）。
6. **Planner（只读）**：基于 `current`（不可变）与 Cursors 构造只读输入：
   - 订单：`matching.PlaceInput`/`CancelInput` 填 `Meta=CommandMeta`、`WALSequence=expected`、`CommandSequence=current.Cursors.LastAppliedCommandSequence+1`、`FirstEventSequence=current.Cursors.LastAppliedEventSequence+1`、`OrderID=NextOrderID`、`ReservationID=NextReservationID`、`FirstTradeID=NextTradeID`、`FirstJournalID=NextJournalID`（按适用）、`CreatedAt=ts`；调用 `matching.PlanLimit/PlanMarket/PlanCancel`。
   - 管理/模拟入账/资金模式：填充对应 `Management*Input`（`Meta`、序列、`FirstCreditID=NextCreditID`、`FirstJournalID=NextJournalID` 按适用、业务字段、`CreatedAt=ts`）；调用 §4 Planner。
   - Planner 返回错误：命令级拒绝（映射错误语义，不写 WAL/不发布）；Planner 返回 Batch 后再做 Engine 侧契约校验（`batch.WALSequence==expected`、`CommandType==Scope`、Meta/Result 一致、事件非空、Cursor 起始符合；不满足按内部错误 fail-stop，避免非法 Batch 进入 WAL）。
7. **Candidate Apply**：`candidate, err := ledger.ApplyBatch(current, batch, expected)`；
   - 失败：命令级拒绝（若为业务校验失败，如账户/资产/余额/状态前置在 Planner 与 Apply 之间有竞争——单写者下不应发生，仍按确定性拒绝处理；若为内部不变量/克隆失败等 `ErrInvalidState`/`ErrInvalidBatch` 类意外错误，按 fail-stop 处理，避免带病运行；具体映射表见 §5.6）；**不写 WAL、不发布**，返回错误。
   - 成功：Candidate 已包含 Cursors 推进、IdempotencyIndex 新记录（`finishApply`，`ledger/batch_validation.go:423-466`），且深度独立于 `current`；确保之后不再修改 Candidate 任何字段/map/slice/嵌套指针。
8. **WAL AppendExpected**：`seq, err := e.wal.AppendExpected(expected, batch)`；
   - 任何 error（包括序号竞争、写入失败、fsync 失败/不确定、编码失败、`ErrExpectedSequenceMismatch`）：调用 `e.failStop(fmt.Errorf("wal append/fsync: %w", err))`，**不发布 Candidate**，返回 fail-stop 错误；WAL 内部 `failed` 状态保持（`wal/wal.go:267-277`）后续 `AppendExpected` 返回 `ErrUnusable`；不得把底层错误包装为业务拒绝。`AppendExpected` 失败可能已部分写入/完整写入但 fsync 不确定，启动恢复可能看到该 Batch；Engine 运行期必须 fail-stop 且不发布，重启时由 Replay 读取 WAL 中完整记录并重建（规格 §5.2）。
9. **核对返回序号**：若 `seq != expected`：调用 `failStop`，不发布 Candidate，返回 fail-stop 错误（即使 WAL 已写，绝不发布不同 Candidate）。
10. **原子发布同一 Candidate**：`e.state.Store(candidate)`（不可失败、无后续 Apply/字段修改）；构造 `Reply` 从 `candidate` 的 `IdempotencyResult` 返回（首次提交 `IdempotentReplay=false`）；递增兼容 `e.seq`（若保留）。
11. **后续命令**：fail-stop 后所有写命令在步骤 1 立即返回同一 fail-stop 错误，不修改状态/WAL；查询按 §5.2 只读快照返回；`SaveSnapshot` 按 `DEC-06` 处理；关闭后入队拒绝 `ErrEngineClosed`。

**幂等并发屏障**：单写者 goroutine 加有界 `cmds` channel 是唯一序列化点；两个并发同 Key/Hash 写命令按照 channel 入队顺序逐个执行：先到者完成步骤 1～10 并发布 Candidate（Index 随同一 Candidate 原子发布，`ledger/batch_validation.go:456-461`）；后到者必然在步骤 3 观察到已发布 Index 并重放，整个系统仅产生 1 条 WAL 与 1 次 `ApplyBatch`。禁止 HTTP 层或 `Enqueue` 之前做 Lookup；禁止在 WAL 成功后/发布后单独更新 Index。测试使用确定性屏障（包内测试钩子/信号 channel）保证两命令均先排队，不依赖 sleep/随机时序。

**永久保留与容量**：Index 无过期过滤/清理路径；`ExpiresAt` 必须 nil、`RetentionPolicy` 必须 permanent（`ledger/idempotency.go:314-388`）；容量上限在步骤 5 及 Apply 双重校验；超限时已有 Key 重放仍可返回原结果。Snapshot 全量保存/恢复 Index（`ledger/snapshot.go`）；Replay 逐 Batch 重建同一 Index。

### 5.4 提交协议与 Candidate 不可变性（`BLOCKER-01` 核心）

- **严格顺序**：`Lookup → 前置检查/容量 → Planner（只读）→ ledger.ApplyBatch（Candidate）→ wal.AppendExpected → seq==expected 核对 → atomic Store(Candidate)`。不得在 WAL 成功后执行任何可能失败的 Apply；不得用 Planner 读取的旧 expected 取消 WAL 锁内校验；不得在发布前修改 Candidate。
- **Candidate 所有权**：`ApplyBatch` 仅在 `current.Clone()` 的 `working` 上修改（`ledger/apply.go:41-81`、`finishApply` 写 Cursors/Index）；`StateStore.Clone` 深拷贝 Cursors/IdempotencyIndex 及其嵌套 `OrderID`/`MatchesSummary`/`ManagementResult`/`ExpiresAt` 指针；Engine 发布后只读；Planner/WAL Encoder/Reply/查询不得持有/修改内嵌 map/slice 引用；WAL `AppendExpected` 接收 Batch 值并用严格编码；测试验证编码前后 Candidate 序列化摘要不变。
- **查询只读快照**：`StateSnapshot()` 返回 `Clone()`；`GetBook` 从 published state 只读构造新 `BookSnapshot`/切片，不返回内部 `ledger.Order`/map/slice；`Reply.ManagementResult` 深拷贝；HTTP 只接收转换后的 DTO。测试验证获取查询快照后修改结果切片/结构不影响已发布状态、后续命令结果不变；查询语义与 `DEC-06` 无关（见 §5.2）。
- **发布后禁止配置变更**：`ledger.AddMarket` 已移除（`ledger/market.go`），Engine 不提供市场修改命令；WAL 无市场变更事件（schema 无该 EventType）；启动配置与 Genesis Markets 不可变；Snapshot 仅作启动配置校验副本，不构成第二配置源（`ValidateMarketsConfig` fail-closed）。
- **fail-stop 状态**：`Engine.failMu/failErr` 保存首个致命错误（`ErrEngineFailed`/`ErrInternalState` 包装原错误）；后续写命令返回同一错误；不得复位；`Close` 仍可执行（关闭 WAL/清理资源）；`SaveSnapshot` 按 `DEC-06` 处理（允许则保存最后 published 状态；拒绝则返回约定错误）；`GetBook` 按 §5.2 只读返回。

### 5.5 管理命令内部 API 行为

- `Engine.Submit/Enqueue` 接受 §5.2 表中 7 类新 `Command.Type` 与参数指针；nil 参数返回 `ErrInvalidCommand`（命令级）。
- 与订单命令共享同一单写者流程（Lookup/容量/前置/Planner/Apply/AppendExpected/发布/Reply），唯一区别：Planner 调用 §4 管理 Planner，Reply 的 `OrderID=0`、`ManagementResult` 深拷贝返回、`OriginalResponseSummary` 返回，`Matches` 为 nil。
- 管理命令的幂等结果持久化、重放、冲突、容量、Snapshot/Replay 与订单完全一致；`CREATE_ACCOUNT`/`CREATE_ASSET` 等命令级重复提交（不同 Key、相同业务字段）在 Planner/Apply 阶段因已存在而拒绝（命令级，不写 WAL），同 Key/Hash 重放则返回原结果（即使账户已存在也不报错，因为 Lookup 在 Planner 之前）。
- 管理命令不修改交易订单/资金（除 `SIMULATED_CREDIT` 修改 Credit/Journal/Balance 与系统/用户 Account.Sequence；`CHANGE_ACCOUNT_STATUS` 修改 Account.Status/Sequence），不消耗 Order/Trade/Reservation/Journal（除 `SIMULATED_CREDIT` 消耗 Credit/Journal，规格 §4.1）。
- 无 SYSTEM+ACTIVE 系统账户时 `SIMULATED_CREDIT` 在 Planner 阶段返回 `ErrNoActiveSystemAccount`（命令级拒绝，不写 WAL/Index）；恢复 SYSTEM 账户 ACTIVE 后同 Key 未持久化记录可重新提交（Hash 相同）并成功；已持久化成功结果仍可重放。

### 5.6 错误分类与映射总表（Engine 内部）

| 类别 | 示例 | Engine 行为 | HTTP 映射（建议，须 `DEC-04` 确认） |
|---|---|---|---|
| 元数据/输入非法 | 缺 clientId/key/requestId、非法字符/长度、非法 market/binding、tick/lot 非整、非法枚举、非法 clientOrderId、accountId=0、OrderID=0/溢出 | 命令级拒绝，无 WAL/Index | 400 `{"msg": ...}`（不泄露内部堆栈） |
| 幂等冲突 | 同 Key/Scope 不同 RequestHash | 命令级拒绝 `ErrIdempotencyConflict` | 400 `{"msg":"idempotency conflict"}`（推荐保持 400） |
| 业务拒绝 | 账户/资产不存在/非 ACTIVE、Funds 未开启、余额不足、自成交、订单不存在/不可撤、管理前置不满足、无 SYSTEM+ACTIVE 账户（`ErrNoActiveSystemAccount`） | 命令级拒绝，无 WAL/Index | 400 `{"msg": ...}` |
| 资源上限 | 新 Key 达 `MaxIdempotencyEntries` | 命令级拒绝包装 `ledger.ErrResourceLimit`，不 fail-stop | 400 `{"msg": "resource limit exceeded"}`（推荐保持 400） |
| 订单流动性拒绝 | `PLACE_MARKET` 流动性不足 → `OrderRejected` | **持久化** WAL + Index，返回 `ErrInsufficientLiquidity` + `Reply.OriginalResponseSummary` | 400 `{"msg": "insufficient liquidity"}`（保持旧结构） |
| 引擎关闭 | closing/closed 入队（含查询）、等待中未收到回复 | `ErrEngineClosed` | 503 `{"msg":"engine closed"}` |
| fail-stop/内部错误 | WAL append/fsync 失败、返回序号不一致、内部 panic、状态不变量失败、Snapshot 内部不变量异常 | `failStop` 持久错误包装 `ErrEngineFailed`/`ErrInternalState`；写命令拒绝，不发布；查询只读快照仍可用；`SaveSnapshot` 按 `DEC-06` | 500 `{"msg": ...}`（不暴露内部堆栈/状态细节） |

（注：具体 HTTP 状态码/文案最终由 `DEC-04` 确认；原则是保留既有错误响应结构 `{"msg": string}` 与 503/500/400 语义边界，规格强制元数据错误必须 400。）

### 5.7 管理/查询与 Candidate 测试断言

- Engine 内部测试需验证发布 Candidate 指针等价性：使用包内测试钩子记录 `ApplyBatch` 返回的 `candidate`，发布后 `e.state.Load() == candidate`；对发布后的 `candidate` 再序列化（例如 `ledger.EncodeSnapshotPayload`/`EncodeSnapshotRecord`）与发布前摘要一致；对 `current` 深比较确认未被修改；对查询快照修改不影响后续状态。
- 禁止测试直接修改生产状态；测试钩子默认 nil/默认函数，仅包内测试设置并在 `defer` 复位，禁止并行测试污染；Engine 的 Snapshot 注入使用 §7.4 的 `saveSnapshotFn` 字段。
- 查询语义测试（对应 `INT-DR-MINOR-08`）：fail-stop 后 `GetBook` 返回最后 published 快照、不新增 WAL、不改状态、不返回 fail-stop 错误；close 开始/完成后 `GetBook` 行为符合 `ErrEngineClosed`（含已入队查询的 drain 断言）；查询与 `DEC-06` 无绑定。

---

## 6. 具体设计 C：HTTP / main / server 契约

### 6.1 路由与外部兼容边界

- 保留且仅保留路由：`POST /order`、`DELETE /order/:id`、`GET /book/:market`（`server.go:25-29`）；不新增 HTTP 管理命令路由。
- 成功/错误响应 JSON 结构保持旧结构（`{"msg": ...}`、市场单 `{"matches":[...]}`、簿 `{totalBidVolume,totalAskVolume,asks,bids}`）；错误处理统一 `{"msg": string}`；状态码兼容边界见 §5.6/§6.3。
- 旧客户端兼容边界（规格 §5.3 强制）：所有下单/撤单必须提供 `accountId`（POST body 整数）或 `X-Account-ID`（DELETE header）、`clientOrderId`（POST）、`Idempotency-Key`、`X-Client-ID`、`X-Request-ID`（或 POST body 对应字段）；缺失/非法在入队前返回确定性 400，不写 WAL、不持久化 Index；旧客户端必须补齐。此变化属于规格强制，不视为需兼容的旧行为。
- 管理/模拟入账/资金模式/账户/资产查询无 HTTP 路由；HTTP 启动不自动创建账户/资产（`DEC-01`）。

### 6.2 请求字段与校验（使用 `json.Decoder.UseNumber`）

**POST /order**

- Body 字段：`type`（`LIMIT|MARKET`，其他保持旧 `417 {"msg":"invalid order type"}` 或按 `DEC-04` 决定）、`bid`（bool）、`market`（string）、`size`（json.Number，原始十进制按实例 MarketBinding.QtyScale/LotSize 解析）、`price`（LIMIT 必填，按 PriceScale/TickSize 解析；MARKET 可缺省/0）、`accountId`（**必须存在**，严格 JSON 整数 token，uint64>=1；拒绝小数/指数/字符串/null/负数/溢出/0；`dec.UseNumber()` 后 `strconv.ParseUint` 或严格整数解析）、`clientOrderId`（非空 string，`wal.ValidClientOrderID`）、可选 body 元数据 `idempotencyKey`/`clientId`/`requestId`（string）。
- Headers：`Idempotency-Key`、`X-Client-ID`、`X-Request-ID`；与 body 同名字段同时存在且不相同 → 400（`DEC-04` 推荐）；仅任一提供且合法即可；全部必须满足 `ledger.ValidVisibleASCII` 长度上限（key/requestId 1..128；clientId 1..64）。
- 解析错误/缺失/多余尾随 JSON token/未知字段策略：JSON 解码一次后需确认无尾随非空白 token（否则 400）；未知字段保持忽略以兼容旧客户端（或按 `DEC-04` 决定；推荐保持忽略避免非规格破坏）。缺少必填新字段/非法值一律 400 且不提交 Engine。校验顺序固定：路径/格式/必填元数据（400）→ 精度解析与市场存在（400）→ 构造 Command 入队；不执行幂等 Lookup。
- 精度解析：`binding, ok := ex.engine.MarketBindingFor(market)`；若不存在返回 400 `{"msg":"market not found"}`；用 `domain.MarketSpec{PriceScale: binding.PriceScale, QtyScale: binding.QtyScale, TickSize: domain.PriceTicks(binding.TickSize), LotSize: domain.QtyUnits(binding.LotSize)}` 调用 `domain.ParseQtyUnitsNumber/ParsePriceTicksNumber`；禁止全局默认精度、float64、`ParseFloat`、隐式舍入/溢出。
- 构造 `engine.Command{Type: CmdPlaceOrder, Place:&PlaceOrderArgs{..., AccountID, ClientOrderID, UseFixedPoint:true, PriceTicks, QtyUnits}, IdempotencyKey, ClientID, RequestID}`；HTTP 不做 Lookup/去重，提交后等待 Engine Reply。
- 响应：
  - `LIMIT` 成功/重放：200 `{"msg":"limit order placed"}`（保持旧结构）。
  - `MARKET` 成功/重放：200 `{"matches":[{"id": makerOrderID, "price": floatPrice, "size": floatSize}, ...]}`；重放使用持久化 `MatchesSummary` 按同一 binding 转换，确保与首次逐字段一致；无匹配时 `[]`（保持旧行为，非 null）。
  - `OrderRejected`/`ErrInsufficientLiquidity`：400 `{"msg":"insufficient liquidity"}`（保持旧结构；持久化摘要仍为 `INSUFFICIENT_LIQUIDITY`）。
  - 其他业务/元数据错误按 §5.6 映射；fail-stop 500；closed 503。

**DELETE /order/:id**

- 路径 `id`：按 `DEC-11` 推荐使用 `strconv.ParseUint(c.Param("id"), 10, 64)` 严格十进制解析；拒绝空、含正负号（`+`/`-`）、小数点、指数、非数字、溢出 `> MaxUint64`、`0`；解析失败统一返回 400 `{"msg":"order not found"}`（保持旧 `not-a-number` 兼容 `main_test.go:124-176`；`-1`/`0`/`18446744073709551616` 同样 400）。若 `DEC-11` 选择保留 `int64`，则用 `strconv.ParseInt` 并拒绝 `<=0`、溢出，且测试覆盖对应边界。
- 必填 headers：`X-Account-ID`（严格十进制 uint64>=1，拒绝空/正负号/非数字/溢出/0；缺失/非法 400）、`Idempotency-Key`、`X-Client-ID`、`X-Request-ID`（缺失/非法 400）。校验顺序：路径 ID 解析（失败 400 `order not found`）→ 必填 headers（失败 400 具体 msg）→ 构造 `CancelOrderArgs{Market, OrderID:id(uint64), AccountID}` 入队；不写 WAL/Index。
- `market`：使用 Exchange 配置的首选/默认市场（`DEC-04`；多市场配置下由 `EngineConfig` 的首选市场或显式 `ExchangeConfig.DefaultMarket` 决定，不得在 Handler 中全局硬编码其他市场）；若订单不属于该市场，Engine 返回订单不存在（命令级拒绝，无 WAL）。
- 成功/重放：200 `{"msg":"order cancelled"}`；错误按 §5.6；重复撤单 400 `{"msg":"order not found"}` 保持旧结构（同 Key/Hash 幂等重放返回原 200；不同 Key 第二次撤单因订单已终态返回 400；测试覆盖两者）。

**GET /book/:market**

- 路由不变；调用 `Engine` 查询命令（单写者或只读快照）返回 `BookSnapshot`；从 `MarketBindingFor` 转换价格/数量；未知市场 400 `{"msg":"market not found"}`；响应结构 `OrderbookRep` 不变（`main.go:207-267`）；订单 ID 从 uint64 安全转 int64（越界按内部错误 500，不得静默截断）。
- 查询不写 WAL、不分配 ID、不消耗游标、不进入幂等 Index；fail-stop 后查询只读返回最后 published 快照；closing/closed 时返回 503 `{"msg":"engine closed"}`（§5.2）。

### 6.3 HTTP 错误状态兼容表（`DEC-04` 待确认）

| 场景 | 旧状态/响应 | 新设计 |
|---|---|---|
| 下单/撤单缺少 `accountId`/`clientOrderId`/`X-Account-ID`/`Idempotency-Key`/`X-Client-ID`/`X-Request-ID` 或非法 | 无此校验 | **400** `{"msg":...}`（入队前；规格强制） |
| body JSON 解析失败 | 417 空 body | 400 `{"msg":"invalid request"}`（或按 `DEC-04` 保留 417；推荐 400） |
| `type` 非 LIMIT/MARKET | 417 `{"msg":"invalid order type"}` | 保持 417（兼容现有测试）或 `DEC-04` 决定 |
| size/price 精度非法/<=0/溢出 | 400/417 | 400 `{"msg":...}`（不写 WAL） |
| DELETE 路径 id 非数字/0/负数/溢出 | 旧 `ParseInt` 部分接受，最终 `order not found` 或业务错误 | 400 `{"msg":"order not found"}`（`DEC-11` 推荐严格 uint64；非法 ID 在入队前 400） |
| 未知市场 | 400 `{"msg":"market not found"}` | 保持 |
| 订单不存在/不可撤/重复撤单（不同 Key） | 400 `{"msg":"order not found"}` | 保持；同 Key/Hash 按幂等重放返回原结果 |
| 幂等冲突 | 400 `{"msg":"idempotency conflict"}` | 保持 400 同结构 |
| 内部/ fail-stop | 500 | 保持 500 同结构（不泄露内部细节；查询只读不受 fail-stop 影响） |
| Engine closed | 503 | 保持 503（含 closing/closed 的查询） |

### 6.4 main/server 启动与关闭（关闭 `INT-DR-MINOR-07`）

- `runServer`：
  1. 解析配置（`WAL_PATH` 默认不变；`EngineConfig` 来自配置/默认包装；见 `DEC-01`/`DEC-05`），先校验配置（无文件副作用：不创建目录/文件/锁）。
  2. 删除 `runServer` 中先 `os.MkdirAll` 的逻辑（`server.go:31-36`）；由 `OpenStrict` 在配置校验通过后创建缺失目录/WAL，遵守 `OpenStrict` 全新目录只读预检与清理规则。
  3. `NewExchangeWithWAL`/`NewExchangeWithConfig` → `openEngineWithConfig`；启动失败直接返回，不监听端口；已创建的临时/新 WAL 按 `OpenStrict` 语义处理（`OpenStrict` 自身失败清理/释放锁；成功后返回再失败见下）。
  4. **分阶段副作用语义（固定设计，非待决问句）**：
     - 阶段 A（配置校验失败，如空 Markets、MaxIdempotencyEntries=0、非法 binding）：在任何文件操作前返回错误；数据目录/文件无新增、无修改；不监听。
     - 阶段 B（数据目录已存在非法/旧格式/未知条目/损坏/Snapshot 校验失败）：`OpenStrict` 拒绝；不创建/删除/截断任何文件；原目录条目与 SHA-256 不变；不监听。
     - 阶段 C（全新目录 + 合法配置，`OpenStrict` 成功创建 WAL/目录之后，`net.Listen` 失败）：`ex.CloseWithError()` 关闭 Engine/WAL/释放锁并 `errors.Join` 错误；**不删除已创建 WAL/目录**（无回滚义务；与 `OpenStrict` 已成功语义一致）。若产品需要“监听失败回滚新建 WAL/目录”，须先做规格澄清与单独授权，V2 不假设、不测试该行为。
  5. 监听成功：`serveListener` 保持既有启动/关闭语义。
- `serveListener`（`server.go:59-88`）：收到停止信号先 `srv.Shutdown(ctx)`（停止接收新请求并等待活动 handler），再 `ex.CloseWithError()`；保持“HTTP 先关、Engine/WAL 后关”顺序；关闭错误与 HTTP 错误 `errors.Join`。测试验证关闭期间进行中的 HTTP 请求可完成、关闭后新请求/命令返回 503/closed、无 WAL 损坏。
- 启动后 Engine 运行期间，HTTP 层不得直接访问 `Engine.state` 或 WAL；所有写通过 `Submit`，查询通过 `CmdGetBook`。
- 测试读取 WAL 的实现方式（替换 V1 §9.4 问句）：测试在关闭 Engine/Server 后使用与生产一致的 `wal.OpenStrict(path)`；若存在 Snapshot，必须传 `wal.WithSnapshotValidator`（回调调用 `ledger.LoadSnapshotFile(snapshotPath, cfg.Markets, cfg.MaxIdempotencyEntries)`）返回校验结果；随后 `ReadAllRecords()` 读取并立即 `Close()`。封装为 `server_test.go`/`main_test.go` 的测试 helper，不引入测试专用导出 API，不调用旧 `wal.Open`/`ReadAll`。

---

## 7. 具体设计 D：Recovery / Snapshot 生命周期（`BLOCKER-03`/`BLOCKER-04`）

### 7.1 严格启动入口与恢复编排（`OpenStrict` 唯一入口；关闭 `INT-DR-INFO-02`）

`OpenEngineWithConfig(path, cfg)` 流程（唯一启动路径）：

1. **配置前置校验**：`cfg` 非空 Markets/结构合法/唯一、`MaxIdempotencyEntries>=1`（调用与 `ledger.NewGenesisState` 相同的校验，失败直接返回，不创建文件/目录；不调用 `OpenStrict`）。
2. **调用 `wal.OpenStrict(absPath, wal.WithSnapshotValidator(validator))`**（`wal/open_strict.go:73-237`）：
   - 唯一 WAL 打开入口；不得调用旧 `wal.Open`；不创建 `.lock`；目录只读预检、同 fd 锁+扫描、失败分类与无副作用语义保持 M-D5 成果。
   - `validator`（签名 `func(snapshotPath string, walLastSequence uint64) error`，**不修改**）捕获：若 Snapshot 存在，调用 `ledger.LoadSnapshotFile(snapshotPath, cfg.Markets, cfg.MaxIdempotencyEntries)`（fail-closed 配置校验 + CXS3 头部/长度/CRC/严格 DTO/不变量校验），结果存入局部 `snapshotState`；返回错误原样传播（`OpenStrict` 包装 `wal: validate snapshot: %w` 并释放锁/关闭 fd）。若 Snapshot 不存在，`snapshotState=nil`。
   - 若存在旧 `CXSN`/未知 magic/旧 WAL/目录未知条目/残尾等：由 `OpenStrict` 按既有错误分类拒绝，启动失败；原文件/目录条目/哈希保持不变，不创建/删除/截断/覆盖（ADR-022）。
   - `OpenStrict` 仅在目录预检识别到 Snapshot 时调用 validator；无 Snapshot 不调用（合法，走 Genesis+Full Replay）。
3. **WAL 记录读取与 Snapshot 边界校验（同实例持锁、双扫描说明）**：
   - **锁生命周期**：`OpenStrict` 在既有 WAL 文件上以 `O_RDWR` 打开、同 fd `flock(LOCK_EX)`，在锁内完成严格扫描与 SnapshotValidator，随后 seek 到尾部并返回 `*wal.WAL`；返回时**排他锁仍由该 `*wal.WAL` 持有**，直到 `Close()` 才释放（`wal/open_strict.go:211-237`、`wal/wal.go:382-411`）。恢复编排在 `OpenStrict` 返回后、Engine `run()` goroutine 启动前，对**同一 `*wal.WAL` 实例**调用 `records, err := w.ReadAllRecords()`（`wal/wal.go:323-341`，内部 `w.mu` + `scanStrictFile` 只读 `ReadAt` 全量扫描，不释放 OS 锁、不重开文件、不写入）。**禁止**在 `OpenStrict` 返回后关闭或重新打开 WAL（重开同路径将返回 `ErrLocked`，且破坏锁连续性）；**禁止**在两次扫描之间接受写命令（单写者尚未启动）。
   - **双扫描成本**：启动期 WAL 全量严格扫描两次（`OpenStrict` 内一次用于加锁后校验/计数；`ReadAllRecords` 一次用于取回记录做 S 边界与增量 Replay）。这是保持 M-D5 `SnapshotValidator` 最小签名不变的显式取舍；成本随 WAL 大小线性增长，属可接受启动成本；不修改现有签名、不引入额外回调参数。若未来需要单次扫描，应作为独立 API 变更经审查授权，不得在实施中擅自扩展 `SnapshotValidator`。
   - **读取失败路径**：`ReadAllRecords()` 返回错误 → 立即 `w.Close()`（释放锁/关闭 fd，错误可与主错误 `errors.Join`），清理 ephemeral 临时目录（若适用），返回包装错误（保留 `wal` 错误分类）；不修改/不截断文件；对 OpenStrict 已创建的全新 WAL 不删除（与 §6.4 阶段 C 一致），对既有 WAL 字节保持不变；不运行 Full Replay fallback；不启动 goroutine、不发布状态。
   - 校验全前缀连续：`len(records)` 与 `w.LastWALSequence()` 一致；`records[i].WALSequence == uint64(i+1)`（严格扫描已保证，显式断言用于防御与错误分类）。
   - **有 Snapshot**（`snapshotState != nil`）：
     - `S := snapshotState.Cursors.LastAppliedWALSequence`；`ledger.DecodeSnapshotPayload` 已校验 `S == snapshotWALSequence >= 1`；再断言 `S <= w.LastWALSequence()` 且 `S <= len(records)`；否则启动失败（例如 Snapshot 游标 > WAL 尾部）。
     - 必须存在 `recordS := records[S-1]`（索引对应 WALSequence S；若 `len(records) < S` 或记录缺失 → 启动失败；前缀缺口由全前缀扫描/连续断言拒绝，`1..S` 全部存在连续）。
     - 校验记录 S 与 Snapshot Cursors 边界一致：`recordS.WALSequence == S`；`recordS.Batch.CommandSequence == snapshotState.Cursors.LastAppliedCommandSequence`；`len(recordS.Batch.Events)>0`；`recordS.Batch.Events[len-1].Data.EventSequence == snapshotState.Cursors.LastAppliedEventSequence`；任一不匹配 → 启动失败，不自动修复/回退忽略 Snapshot。
     - 增量 Replay：从 `snapshotState` 开始；对 `records[S:]`（即 WALSequence 从 `S+1` 开始）：
       - 首条必须严格 `WALSequence == S+1`；逐条 `WALSequence == 上一条+1`（跳跃/重复/乱序 → 启动失败；禁止跳过或重复应用 `<=S` 的记录）；
       - 每条调用 `ledger.ApplyBatch(state, record.Batch, record.WALSequence)`（纯函数，不调用 Planner/MatchPlan/重新撮合/重新分配 ID）；错误则启动失败并关闭 WAL，状态不发布。
     - 恢复结束后断言 `state.Cursors.LastAppliedWALSequence == w.LastWALSequence()`；不满足 → 启动失败。
   - **无 Snapshot**（`snapshotState == nil`）：
     - 调用 `ledger.NewGenesisState(cfg.Markets, cfg.MaxIdempotencyEntries)` 构造 Genesis（Accounts/Assets 为空、Cursors 全 0/Next*=1、Markets/空 Orderbooks、Control.ConfigHash=MarketsConfigHash）；验证不变量（已由构造函数校验）。
     - 若 WAL 为空（`w.LastWALSequence()==0`）：直接使用 Genesis 启动（空 WAL 合法）；若 WAL 非空：从 WALSequence 1 起 Full Replay `records[0:]`：断言首条 `WALSequence==1`、逐条连续；逐条 `ledger.ApplyBatch(state, batch, batch.WALSequence)`；任一失败启动失败；结束后断言 `state.Cursors.LastAppliedWALSequence == w.LastWALSequence()`。
     - WAL 中不得出现市场创建/修改/删除事件：schema 无此类 EventType；严格解码未知 EventType 拒绝；检查每个 Batch 的 Event.Type 属于 §5 白名单（strict decode 已保证）且不存在修改 `Markets` 字段的事件。
   - **无 Snapshot 与有 Snapshot 互斥**：有 Snapshot 路径不得先做 Full Replay；无 Snapshot 路径不得加载旧数据；Snapshot 加载失败不得 fallback 到 Full Replay（规格 §6.3 禁止回退忽略 Snapshot）。
   - **正式启动不做 Full Replay 对比**：上述仅做 Snapshot+Incremental（或 Full Replay 单独路径）；`Snapshot+Incremental` vs `WAL Full Replay` 深相等比较由测试/可选验证模式执行（§9；通过包内恢复辅助/复制临时目录分别运行两路径）。
4. **启动失败处理**：任意步骤失败 → `w.Close()`（释放锁、关闭 fd；对新建 WAL 按 `OpenStrict` 已清理规则处理；对既有 WAL 不写入/不截断/不改字节）、清理 ephemeral 临时目录（若适用）、返回包装错误；不得启动 goroutine、不得接受命令、不得发布状态。启动错误分别可 `errors.Is` 识别（`wal` 错误 sentinel、`ledger` snapshot sentinel、`ErrEngineClosed` 不用于启动）。
5. **成功启动**：构造 `Engine{markets: copy of bindings, wal: w, snapshotPath: ..., state: atomic store recovered state, ...}`，起 `run()` goroutine；此时 `state.Cursors.LastAppliedWALSequence == w.LastWALSequence()` 成立，后续每批提交前再次断言（§5.3）。

### 7.2 Snapshot 边界不变量与错误语义汇总

| 检查项 | 预期 | 错误/行为 |
|---|---|---|
| `snapshotWalSequence == cursors.lastAppliedWALSequence >= 1` | 已在 `DecodeSnapshotPayload` 校验（`ledger/snapshot.go:1174`） | `ledger.ErrSnapshotInvalidState` / `ErrSnapshotInvalidPayload`；启动失败 |
| Snapshot 存在但 WAL 尾部 < S | `S > lastSeq` | 启动失败（拒绝；不截断 WAL、不修改 Snapshot） |
| WAL 缺少记录 S 或 `1..S` 前缀缺口（如 1..98,100,101 且 Snapshot@100） | 前缀扫描/显式连续性失败 | 启动失败（`wal.ErrSequenceGap`/`ErrCorruptWAL` 或恢复错误）；禁止跳过/回退 |
| 记录 S 的 `CommandSequence`/末尾 `EventSequence` 与 Snapshot Cursors 不一致 | 不匹配 | 启动失败 |
| 增量首条 WALSequence != S+1 | 不匹配 | 启动失败 |
| Snapshot Markets/ConfigHash/MaxIdempotencyEntries 与启动配置不一致 | `ValidateMarketsConfig`/上限比较 | `ErrSnapshotInvalidState`/`ErrSnapshotInvalidPayload`（配置缺失/非法 `ErrSnapshotInvalidConfig`） |
| Snapshot 文件损坏/截断/CRC/未知字段/重复 key/非法 clientOrderId/不变量失败 | 严格解码/校验 | 对应 `ledger.ErrSnapshot*`；启动失败；原文件不变 |
| 旧 `CXSN` Snapshot / 旧 `CXWL` WAL / 未知 magic/版本/类型/flags/残尾 | 严格拒绝 | `wal` 错误分类（M-D5 矩阵）；原文件与目录条目/哈希不变 |
| 目录含非白名单条目/无 WAL 有 Snapshot | 拒绝 | `ErrUnexpectedDataDirEntry`；不创建文件/锁 |
| `SnapshotWALSequence==0` 保存或加载 | 拒绝 | `SaveSnapshot` 返回确定性错误不创建文件（`ErrSnapshotEmptyState`）；加载 `ErrSnapshotInvalidState` |
| 恢复后 `Cursors.LastAppliedWALSequence != WAL.LastWALSequence()` | 不一致 | 启动失败；运行期下次写命令 fail-stop |
| 旧数据/旧目录 | 不迁移、不删除、不覆盖 | 启动失败并保留原目录/字节（ADR-022） |

### 7.3 CXS3 Snapshot 保存/加载实现边界

- 持久化函数复用 `ledger.EncodeSnapshotRecord`/`SaveSnapshotFile`/`LoadSnapshotFile`（`ledger/snapshot.go:672,2548,2601`）：
  - `SaveSnapshotFile` 流程：临时文件（同目录）→ write → fsync → close → rename → 目录 fsync；失败时清理临时文件（rename 前失败）；不改变旧 Snapshot 与在线状态。`EncodeSnapshotRecord` 校验 `snapshotWalSequence>=1`、市场非空、配置哈希、Cursor/不变量。
  - `LoadSnapshotFile` 入口 fail-closed expected 配置校验；大小上限 64 MiB payload；严格解码/不变量；旧 `CXSN` 返回 `ErrSnapshotLegacyFormat`。当前 `LoadSnapshotFile` 先 `os.ReadFile` 再检查大小（D3 `R-09` 已知残余：超大文件先占内存再拒绝）；本设计不改变字段/格式，建议在 `DEC-03` 授权修改 `ledger/snapshot.go` 时先 `os.Stat` 检查 `MaxSnapshotFileSize` 再读取（低风险加固，不改错误语义；测试覆盖超限文件先拒绝且不读入内存）。
  - **目录 fsync 失败（`DEC-03` 推荐，待批准）**：`ledger/snapshot.go` 在 rename 之后对目录 `Open/Sync/Close` 的错误包装并返回 `ErrSnapshotDirSyncUncertain`（可用 `errors.Is` 识别，保留底层 OS 错误链）；`SaveSnapshot` 返回错误且不报成功；不删除已 rename 文件、不清理旧文件；文档/测试明确“新快照是否持久化可见”为 `UNKNOWN`（取决于文件系统崩溃语义）；不宣称断电安全。失败路径不破坏已发布 Candidate、不阻塞/回滚在线提交。
  - `ledger/snapshot.go` 增加包内文件阶段故障注入点（unexported vars/struct，默认真实实现）：`snapshotCreateTemp`、`snapshotWrite`、`snapshotSyncFile`、`snapshotCloseFile`、`snapshotRename`、`snapshotSyncDir`、`snapshotRemove`；仅 `ledger` 包内测试使用，测试 `defer` 复位且不并行（见 §7.4、§9.3）。
- `engine.SnapshotPathForWAL(walPath)` 保持 `walPath + ".snapshot"`（与 `wal.OpenStrict` 白名单 `<walPath>.snapshot` 对齐；`engine/snapshot.go:46-49` 保留函数名/语义）；删除旧 `SnapshotMagic/"CXSN"` 常量和旧 `encodeSnapshotPayload`/`buildSnapshotRecord`/`loadSnapshot`/`decodeSnapshotPayload` 逻辑（由 `ledger` 取代；测试改用 `ledger` 常量或引擎包装测试辅助）。
- **Engine 侧故障注入层（关闭 `INT-DR-MINOR-06`）**：`engine/snapshot.go`/`Engine` 结构新增包内字段：
  ```go
  // saveSnapshotFn is the Engine's snapshot persistence boundary.
  // It defaults to ledger.SaveSnapshotFile and is overridden only by
  // package-internal tests (restored with defer; tests not parallel).
  saveSnapshotFn func(path string, state *ledger.StateStore) error
  ```
  构造函数初始化 `saveSnapshotFn = ledger.SaveSnapshotFile`；`SaveSnapshot` 在持 `lifecycleMu` 时读取快照状态后调用 `e.saveSnapshotFn(e.snapshotPath, state)`（若字段为 nil 返回 `ErrInternalState`，不静默回退；生产构造必设默认值）。Engine 包内测试通过替换该**实例字段**实现确定性阻塞（gate channel）或返回错误，验证 `lifecycleMu`/`closing` 线性化、Close 等待、失败保留旧 Snapshot/在线状态；测试结束后 `defer` 恢复原值，不并行调用 `t.Parallel`（如未来需并行必须每 Engine 独立实例且不共享其他可变全局状态）。`ledger.SaveSnapshotFile` 内部阶段（create/write/sync/close/rename/dir fsync/remove、`ErrSnapshotDirSyncUncertain`）由 `ledger/snapshot_test.go` 用 §7.3 的包内注入点测试；两包职责分离，不通过导出测试 API 污染生产接口。

### 7.4 Snapshot 生命周期锁、Close 与线性化（`BLOCKER-04`）

**字段与锁层级**（Engine 结构）：

- `state atomic.Pointer[ledger.StateStore]`（published immutable Candidate）
- `lifecycleMu sync.Mutex`（替代/取代旧 `snapshotMu`；不再单独使用 `snapshotMu`，除非作为内部别名且不双重锁）
- `closing atomic.Bool`（原子读取，不依赖 `mu`）
- `mu sync.RWMutex` + `closed bool`/`closeOnce`/`closeErr`（用于 Enqueue/close 状态与等待；Close 不得在持 `mu` 时等待 `done`/`lifecycleMu`）
- `done chan struct{}`（单写者循环退出信号）
- `failMu/failErr`（fail-stop）
- `wal` 接口/句柄（仅单写者提交写、Close 时关闭）
- `saveSnapshotFn func(string, *ledger.StateStore) error`（默认 `ledger.SaveSnapshotFile`；§7.3 注入层）

**锁层级与禁止反转**：

- `lifecycleMu` 为内层锁；持有 `lifecycleMu` 期间**不得**获取 Engine 命令队列/channel 发送锁、`wal.mu`、WAL 文件锁、`e.mu`、`failMu` 或其他可能阻塞单写者/Close 的锁；只读取 published 原子指针并调用 `saveSnapshotFn`（默认 `ledger.SaveSnapshotFile`，仅文件系统 I/O，不接触 Engine 锁）。
- 单写者循环（`run/execute`）永不获取 `lifecycleMu`；`SaveSnapshot` 永不等待单写者循环/命令 channel；`Cleanup`（临时文件）仅由持锁的 `SaveSnapshot` 或启动失败路径/ledger 内部负责。
- `closing` 只原子读写；`Enqueue` 通过 `mu.RLock` 检查 `closed`（并检查 `closing` 或 `closed`，保证 Close 开始后新命令/查询拒绝）；`SaveSnapshot` 入口不使用 `mu`，使用 `closing.Load()` + `lifecycleMu`。

**`SaveSnapshot` 状态机**：

1. `if e.closing.Load() { return ErrEngineClosed }`
2. `e.lifecycleMu.Lock(); defer e.lifecycleMu.Unlock()`
3. 取锁后再次检查 `if e.closing.Load() { return ErrEngineClosed }`（覆盖在锁等待期间 Close 已开始；不创建任何文件）。
4. 读取 `state := e.state.Load()`；若 `state == nil` 或 `state.Cursors.LastAppliedWALSequence < 1`（空 Genesis/尚未有 WAL 批）：返回确定性错误（`fmt.Errorf("%w: %w", ErrSnapshotEmptyState, ledger.ErrSnapshotInvalidState)` 或等价双可判定包装），不创建文件、不改旧 Snapshot。
5. 线性化点：此 `state` 是当前 published Candidate（原子指针；不可变）；`SnapshotWALSequence` 必须等于该 `state.Cursors.LastAppliedWALSequence`（同一点取得，不得读取更新的 WAL 序号配对旧状态）。
6. 调用 `e.saveSnapshotFn(e.snapshotPath, state)`（默认 `ledger.SaveSnapshotFile`；可能阻塞于文件 I/O，仍持 `lifecycleMu`；测试通过实例字段在不持其他锁的前提下阻塞/失败）；
   - 失败：返回包装错误（保留 `ledger` 错误链，含 `ErrSnapshotDirSyncUncertain`）；旧 Snapshot 保持（若失败在 rename 前）；不清理/不改变已发布 Candidate；不影响在线写命令；若为 rename 后目录 fsync 失败，返回错误且不报成功（UNKNOWN 语义，`DEC-03`）。
7. 返回成功/错误并释放 `lifecycleMu`。

**`CloseWithError`/`Close` 状态机**：

1. 由 `closeOnce.Do` 串行化（幂等）；获取 `e.mu.Lock()`，设置 `e.closed = true`，`e.closing.Store(true)`，关闭 `stop` channel，`e.mu.Unlock()`。此后 `Enqueue` 在 `mu.RLock` 下看到 `closed` 返回 `ErrEngineClosed`（写命令与查询一致）；新 `SaveSnapshot` 见 `closing=true` 立即返回 `ErrEngineClosed`。
2. 等待单写者循环退出：`<-e.done`。单写者 `run` 收到 `stop` 后按既有语义排空已入队命令（`engine/engine.go:238-252`）并执行（含已接受的查询与写命令），完成它们的提交/回复，然后退出并关闭 `done`；不在此处关闭 WAL（见步骤 4）。
3. 获取并释放 `lifecycleMu`：`e.lifecycleMu.Lock(); e.lifecycleMu.Unlock()`。若此时有 SaveSnapshot 正持锁执行，等待其完整结束（含临时文件清理或 rename/失败清理）；若已有多个 SaveSnapshot 在等锁：Close 设置 `closing=true` 后，它们获锁后复查 `closing.Load()` 返回 `ErrEngineClosed` 且不写文件（不论它们与 Close 谁先获得锁，均不会在 Close 开始后创建新文件；最多等待一个正在执行的保存）。
4. 释放 `lifecycleMu` 后关闭 WAL（`e.wal.Close()`，错误加入 `closeErr`）并执行 `cleanup`（ephemeral 临时目录删除，错误加入）；顺序保证进行中 Snapshot 不依赖 WAL、Wait/close 不会在 Snapshot 写文件期间关闭/删除底层目录。
5. 关闭完成后 `done` 已关闭、WAL fd 锁已释放；不得再开始新的 Snapshot 保存（closing 永远 true）。
6. 注意：`run()` 的 defer 不得提前关闭 WAL/cleanup；只在 `CloseWithError` 内关闭/清理（或由 `Close` 调用同一路径），确保 `BLOCKER-04` 顺序。若 `run` 因未预期 panic 退出，仍需保证 `done` 关闭与后续 Close 可完成（设计顶层 recover/统一退出）。

**线性化与多 SaveSnapshot**：

- 多个并发 `SaveSnapshot` 按取得 `lifecycleMu` 顺序串行化、依次完成；每次在持锁后读取 published 状态，因此后完成者对应更晚或相同发布状态；旧状态不可能覆盖新状态（不允许在锁外捕获状态导致乱序）。
- SaveSnapshot 不阻塞命令提交（单写者不取 `lifecycleMu`；`state.Store` 无锁）；并发测试：阻塞一次保存期间提交若干命令并发布新 Candidate，随后释放保存并启动另一次保存，断言旧保存不会覆盖新保存、最终 Snapshot 对应最新发布状态（或相等序列），Snapshots 均通过 CXS3 校验且与对应 WAL 前缀一致。
- 失败 Snapshot 不破坏旧 Snapshot/在线状态：临时文件清理；旧 Snapshot 字节不变；后续写命令正常；已发布 Candidate 不被清理或回滚。

**旧测试语义取代**：

- `engine/snapshot_stage236c_c9_test.go:294-305` 的 “Close must not wait for SaveSnapshot” 断言与规格 §6.2 冲突。重写为：**Close 必须等待进行中的 SaveSnapshot 完成（含 rename/清理）后才关闭 WAL/删除资源**；在 Close 开始前/期间排队的 SaveSnapshot 获锁后复查 `closing` 返回 `ErrEngineClosed` 且不写文件；Close 完成后 SaveSnapshot 立即返回 `ErrEngineClosed`。不得保留旧断言文件/旧语义。`TestSnapshotEmptyStateSaveAndLoad` 改为断言空状态保存被拒绝（规格 §4.1/§6.1）。

### 7.5 旧路径退场、兼容与 ADR-022（含 `INT-DR-MAJOR-02` 迁移）

按规格 §5.2/§6.3/§6.4 与 `DEC-02` 推荐执行：

1. **在线/启动路径禁用**：`engine`、`main.go`、`server.go`、`engine/snapshot.go` 不得调用 `wal.Open`、`wal.Append(domain.EventBatch)`、`wal.ReadAll`/`ReadFrom`/`Scan`、旧 `engine` CXSN 编解码、`domain.StateStore`/`domain.EventBatch`（`main` 仅可使用 `domain` 的纯 decimal 工具，或改为等价本地解析 helper，不引用旧状态/事件）。Engine WAL handle 接口限定为 `{AppendExpected, NextSequence, LastWALSequence, ReadAllRecords, Close}`；不包含旧 `Append`/旧 `ReadAll`。
2. **移除或隔离旧 API**：推荐移除生产导出 `wal.Open`、`wal.Append(domain.EventBatch)`、`wal.ReadAll`、`wal.ReadFrom`、`wal.Scan`、`wal.TailTruncatedBytes` 及旧 `scanFile` 截断实现；移除旧 `encodePayload`/`decodePayload` 及仅旧路径使用的旧 domain codec（保留 `looksLikeLegacyDomainPayload` 只读识别与严格 `decodeStrictEventBatch`）。旧 WAL 测试 fixture 必须在 `_test.go` 构造旧格式帧（含旧 `CXWL` v1 头、CRC 与旧 domain JSON 字段），用于验证 `OpenStrict` 返回 `ErrLegacyWALFormat` 且文件字节不变。若用户选择“隔离”而非移除，则旧代码必须移入不可被 `engine`/`main`/`server` 引用的内部隔离位置（例如仅测试文件/明确不复用），并满足 FZ-01 不可达静态检查；不得产生新调用方。
3. **`domain` 包**：保留既有 `domain` 包（含 `decimal.go` 解析工具与其测试）但不再被在线状态/事件/WAL/Snapshot 路径使用；不在本任务删除 `domain` 文件（除非用户另行授权）。FZ-01 静态检查仅禁止 `domain.StateStore`/`domain.EventBatch`/`domain.NewStateStore` 在非 `domain` 包生产代码中的引用，允许 `domain` 纯 decimal 工具引用。
4. **旧数据兼容（ADR-022）**：不迁移、不读取旧格式数据；启动时 `OpenStrict` 识别旧 Snapshot `CXSN`（`ErrLegacySnapshotFormat`）、未知/损坏 Snapshot（`ErrUnsupportedSnapshotFormat`）、旧 WAL payload/旧 domain 事件（`ErrLegacyWALFormat`）、不支持的 magic/version/recordType（`ErrUnsupportedWALFormat`）、损坏/残尾/序列（`ErrCorruptWAL`）、未知目录条目（`ErrUnexpectedDataDirEntry`）；拒绝前不创建任何文件/锁、不删除/截断/覆盖，测试断言目录条目列表与原文件 SHA-256 不变。全新数据目录才允许创建 WAL/后续 Snapshot；运维需显式切换到全新目录。
5. **`wal/append_expected_test.go` 迁移（`INT-DR-MAJOR-02` 明确关闭方案）**：
   - 该文件为 HEAD 已跟踪测试（`git ls-files` 可查），现有 6 个测试使用 `openWAL`（`wal/wal_test.go:23-29`）→ 旧 `wal.Open`。V2 将其明确列入 §3.5B 白名单与 §9.4 迁移清单。
   - 在 `wal/wal_test.go` 新增包内测试 helper：
     ```go
     func openStrictWALForTest(t *testing.T, path string) *WAL {
         t.Helper()
         w, err := OpenStrict(path)
         if err != nil {
             t.Fatalf("OpenStrict(%s): %v", path, err)
         }
         return w
     }
     ```
   - `wal/append_expected_test.go` 中 9 处 `openWAL(t, path)` 全部改为 `openStrictWALForTest(t, path)`；`closeWAL` 保持（内部 `w.Close()`）；`simpleStrictBatch` 生成的 `EventBatch` 已是 strict schema（来自 `wal/codec_test.go:565 strictEventBatchDTO`），可被 `OpenStrict` 严格扫描/重开；`TestAppendExpectedFailureModes` 继续使用包内字段 `w.writeFn`/`w.syncFn`（strict `WAL` 结构保留同名字段，见 `wal/wal.go:62-64`）。
   - 保留既有 6 个正向/失败/并发/NextSequence 测试覆盖；若 `DEC-02` 选移除旧 `wal.Open`，删除 `wal/wal_test.go` 的 `openWAL`/`appendBatch` 旧 helper 与旧 domain 测试（35 处调用同步迁移或随旧语义退役），并将旧格式识别测试改为纯字节 fixture；若 `DEC-02` 选隔离，`openWAL` 仅保留在隔离测试中且 `append_expected_test.go` 仍迁到 strict helper（避免新目标测试绑定旧入口）。
   - FZ-10 落位：`TestStage36FZ10AppendExpectedConcurrentSingleWinner` 写入 `wal/append_expected_test.go`（使用 strict helper/严格 WAL），Engine 侧 `TestStage36FZ10FailedAppendNoPublish`、`TestStage36FZ10PublishSameCandidate` 写入 `engine/execution_test.go`，重启 Replay 断言可放 `engine/recovery_test.go`；不得因白名单遗漏把 FZ-10 WAL 测试临时写到白名单外文件。
6. **旧 `wal.Open` 锁互斥测试迁移**：M-D5 的旧/新互斥测试（`wal/wal_test.go:1162 TestLegacyOpenLockCompatibilityWithOpenStrict`、`wal/open_strict_test.go:669 TestOpenStrictRejectsLegacyOpenLock`、`:701 TestLegacyOpenRejectsOpenStrictLock`）在旧 `Open` 移除后不再适用；迁移为：① 旧格式 WAL/Snapshot 识别拒绝且字节不变；② `OpenStrict` 并发唯一胜出/锁互斥/失败清理（保留）；③ 旧 `Open` 不存在/不可达静态断言（FZ-01）。若 `DEC-02` 选“隔离”则保留互斥测试，但不得有生产调用方。
7. **兼容影响**：旧 Stage 3.5 数据目录无法由 Stage 3.6 恢复（ADR-022）；旧 HTTP 客户端必须补齐新元数据（§6）；旧 Go 调用方 `OpenEngineWithMarketSpecs`/`PlaceOrderArgs`/`CancelOrderArgs`（`OrderID` 类型变化）/`StateSnapshot` 返回类型等需要按 §8 迁移；仓库外调用方状态 `UNKNOWN`。

### 7.6 WAL/State 一致性运行期约束

- 启动恢复后、每批提交前：`state.Cursors.LastAppliedWALSequence == wal.LastWALSequence()` 且 `expected == state.Cursors.LastAppliedWALSequence+1 == wal.NextSequence()`；不一致即 fail-stop（§5.3 步骤 4）。
- 任何组件不得绕过 Engine 直接写 WAL 或修改 `ledger.StateStore`；`wal.OpenStrict` 只由 Engine 启动路径调用；测试可直接调用 `wal`/`ledger` 低层 API 做单元/恢复构造。
- Replay 只调用 `ledger.ApplyBatch`，不调用 Planner/MatchPlan，不重新撮合、不重新分配业务 ID、不修改 Batch；同一事件 Apply 语义与 Live Commit 一致（`ledger/apply.go` 纯函数）。
- `StateStore` 不变量/静态 Cursor 不变量由 `ledger.ApplyBatch`/`NewGenesisState`/Snapshot 校验强制；Engine 不缓存派生余额/订单簿替代 ledger 状态。

---

## 8. 接口与行为变更清单

### 8.1 导出 API 变更（引擎/HTTP/WAL/Ledger/Matching）

| 包/符号 | 变更 | 兼容性/说明 |
|---|---|---|
| `ledger.ValidAssetID(value string) bool` | **新增导出**（位于 `ledger/market.go`，关闭 `INT-DR-MAJOR-01`）：委托既有 `ledger/state.go:396` 的 `validAssetID`，1..32 字节 `A-Z0-9_.-` | 只读纯函数，无行为变更；`matching` 管理 Planner 调用；`wal/codec.go` 包内既有校验保持不变，不新增规则副本；测试 `ledger/market_test.go` |
| `ledger.ErrSnapshotDirSyncUncertain` | 新增 sentinel（`DEC-03` 批准后） | `SaveSnapshotFile` 在 rename 后目录 open/sync/close 失败时返回可 `errors.Is` 错误；不删除已 rename 文件；UNKNOWN 持久化可见性 |
| `engine.Engine.state` / `StateSnapshot()` | 状态类型 `domain.StateStore` → `ledger.StateStore`；`StateSnapshot()` 返回 `*ledger.StateStore` 深拷贝 | Go API 破坏；所有旧引擎测试/调用方迁移；不暴露内部指针 |
| `engine.EngineConfig` / `OpenEngineWithConfig` / `NewEngineWithConfig` | 新增（`Markets []ledger.MarketBinding`, `MaxIdempotencyEntries uint64`）；配置校验无副作用 | 新规范入口；`DEC-05` |
| `engine.OpenEngine` / `NewEngine` / `NewEngineWithMarketSpecs` / `OpenEngineWithMarketSpecs` | 保留兼容包装（默认配置/显式配置）；旧 `domain.MarketSpec` 参数入口移除或改为显式 `EngineConfig` 包装（推荐移除旧签名，避免双配置源） | 仓库内调用方迁移；仓库外 `UNKNOWN` |
| `engine.MarketBindingFor(market)` | 新增；实例唯一市场配置查询 | HTTP 必须使用实例 binding；`MarketSpecFor` 仅可保留纯格式转换兼容 |
| `engine.CommandType` | 保留 `CmdPlaceOrder`/`CmdCancelOrder`/`CmdGetBook`，新增 7 个管理/模拟入账/资金模式常量 | 内部 API；无 HTTP 管理路由 |
| `engine.Command` / `PlaceOrderArgs` / `CancelOrderArgs` | `PlaceOrderArgs` 增 `AccountID uint64`；`CancelOrderArgs` 增 `AccountID uint64`，`OrderID` 由 `int64` 改为 `uint64`（`DEC-11` 推荐）；`Command` 新增管理参数指针字段；顶层元数据保持/强制 | Go API 变更；旧调用方须补齐/迁移；`OrderID` 边界见 §5.2/§6.2 |
| `engine.Reply` | 增 `ManagementResult *wal.ManagementResult`、`OriginalResponseSummary *wal.ResponseSummary`、`MatchesSummary []wal.MatchSummary`；保留 `Matches`/`Book`/序号字段 | 扩展；`IdempotentReplay`/`OrderID`/序号语义按 §5.2 |
| `engine` 错误 | 复用/新增 sentinel：`ErrIdempotencyConflict`（现为 `domain.ErrIdempotencyConflict` 别名，改为 engine/ledger 独立 sentinel 或保持 `errors.Is` 兼容）、`ErrResourceLimit` 包装、`ErrEngineClosed`/`ErrEngineFailed`/`ErrInternalState`、`ErrSnapshotEmptyState`（新增，见 §7.4）、`ErrSnapshotDirSyncUncertain`（`ledger`）；`ErrInvalidCommand`/`ErrMarketNotFound`/`ErrOrderNotFound`/`ErrInsufficientLiquidity` 保持 | 错误语义表 §5.6；HTTP 不泄露内部状态 |
| `engine.SaveSnapshot()` | 使用 `lifecycleMu`/`closing`；空状态确定性错误；经 `saveSnapshotFn` 默认调用 `ledger.SaveSnapshotFile`；目录 fsync 失败 UNKNOWN/错误 | 行为变更（规格 §6.2）；旧空状态保存成功测试作废 |
| `engine.Close()/CloseWithError()` | 先 closing/停止入队/drain（含查询），再等待 `lifecycleMu` 进行中 Snapshot，后关闭 WAL/cleanup | 行为变更（规格 §6.2）；旧 c9 断言作废 |
| `engine` 旧导出快照常量/函数（`SnapshotMagic`, `MaxSnapshotPayloadSize`, 旧 `loadSnapshot` 等） | 移除/替换为 `ledger` CXS3 常量与函数；保留 `SnapshotPathForWAL`/`Engine.SnapshotPath` | 旧测试迁移；外部调用方 `UNKNOWN` |
| `matching` | 新增 7 类 `Plan*` 与对应 Input、`ErrNoActiveSystemAccount`；既有 `CommandMeta`/`PlaceInput`/`CancelInput` 保持整改定稿；不删除/放宽校验 | 订单 Planner 测试保持；新 Planner 纯函数；`AssetID` 用 `ledger.ValidAssetID` |
| `ledger` | 最小增强：`ValidAssetID`（必选，关闭 MAJOR-01）；`ErrSnapshotDirSyncUncertain` + 包内 Snapshot 故障注入点（`DEC-03`）；可选 `LookupIdempotency` 只读 helper（若需要）；`LoadSnapshotFile` 先 stat 限大小 | 不改变 CXS3 DTO/严格校验/不变量/Clone/Apply 语义；`NewGenesisState`/`ValidateMarketsConfig`/`ErrSnapshotInvalidConfig` 等整改成果不变 |
| `wal` | 在线唯一入口 `OpenStrict`；`AppendExpected`/`NextSequence`/`ReadAllRecords`/`Close` 保持；旧 `Open`/`Append(domain.EventBatch)`/`ReadAll`/`ReadFrom`/`Scan` 等按 `DEC-02` 退场 | 错误分类/fail-closed 语义不变；旧测试（含 `wal/append_expected_test.go`）迁移 |
| `main.go` / `server.go` | `Exchange` 使用新 Engine；`NewExchangeWithWAL` 适配新配置（新增配置入口）；请求/响应契约按 §6；`runServer` 不再提前 `MkdirAll` | 旧客户端需补齐元数据（规格强制）；成功/错误 JSON 结构保持 |

### 8.2 错误语义变更（不可误用）

- `ErrInsufficientLiquidity`：`PLACE_MARKET` 被拒（`OrderRejected`）时首次与重放均返回；属于**已持久化业务结果**，不是 fail-stop；`Reply.OriginalResponseSummary` 保留 `{400,"REJECTED","INSUFFICIENT_LIQUIDITY"}`；HTTP 400 结构不变。
- 幂等冲突（`ErrIdempotencyConflict`）/资源上限（包装 `ErrResourceLimit`）/业务拒绝（含 `ErrNoActiveSystemAccount`、`ErrInvalidCommandMeta` 等）：不写 WAL、不持久化 Index、不 fail-stop；后续命令可继续。
- WAL append/fsync 失败、返回序号不一致、内部不变量/panic、状态/WAL 序号背离：fail-stop 持久错误，后续写命令全部同一错误；不得降级为业务拒绝；查询仍只读可用；`SaveSnapshot` 按 `DEC-06`。
- 旧 `domain.ErrIdempotencyConflict` 引用移除（若外部兼容需要可保留 alias，但设计推荐独立 engine sentinel 并测试 `errors.Is`）。
- `ledger.ErrSnapshotInvalidConfig`（fail-closed）、`wal.ErrLegacySnapshotFormat`/`ErrLegacyWALFormat`/`ErrUnsupported*`/`ErrCorruptWAL`/`ErrSnapshotValidationRequired`、`ledger.ErrLegacyReservationCarrier`、`matching.ErrInvalidCommandMeta/ErrRequestHashMismatch/ErrCursorMismatch`、`wal.ValidClientOrderID` 等整改 API 保持语义不变。
- `ErrSnapshotDirSyncUncertain`（新，`DEC-03`）：rename 后目录同步失败，返回错误不报成功；不删除已写新文件；持久化可见性 `UNKNOWN`；不是业务拒绝，不触发 Engine fail-stop（在线状态不受影响）。

### 8.3 不得违反的整改决议核对表（实施/审查检查项）

- [x] Snapshot 配置 fail-closed（无 nil/0 跳过）；- [x] `clientOrderId` 统一校验（Codec/Apply/静态/Snapshot）；- [x] `CommandMeta` 唯一元数据、零/错配 Hash 拒绝、只读 Cursors 校验；- [x] `AddMarket` 已移除、Genesis 显式配置、静态/运行时资产边界；- [x] 旧 Reservation 载体返回 `ErrLegacyReservationCarrier` 且非 `ErrInvalidIdempotency`；- [x] `OpenStrict` 错误分类/失败无副作用/无截断/锁语义/`SnapshotValidator` 持锁；- [x] `scanStrictFile` 无截断分支、Snapshot 编码确定性/解码严格；- [x] 旧路径不进入在线/启动路径。
- 未来实施不得为方便 Engine 集成恢复 `nil/0` Snapshot 配置、放宽 `CommandMeta` 校验、重新允许旧 Reservation 载体、恢复 `AddMarket`、绕过 `OpenStrict` 调旧 `wal.Open`、在 `matching` 复制 AssetID 字符集规则或把 `fail-stop` 错误包装为业务错误。

---

## 9. 测试设计（单元 / 集成 / HTTP / 子进程 / 故障注入 / 并发 / Reference）

### 9.1 测试文件命名与通用规则

- 遵循 `a.go → a_test.go`（如 `engine/management.go` → `engine/management_test.go`，`engine/recovery.go` → `engine/recovery_test.go`，`ledger/market.go` → `ledger/market_test.go`）；不得新增 `*_extra_test.go`；无对应生产文件的旧场景测试文件按 §3.5B 合并/退役。
- 每个 FZ 目标测试名必须按规格 §7.3 精确落位；测试函数必须真实断言对应验收点，不得仅检查“无错误”。
- 故障注入必须标明级别：**函数变量/包内字段级注入**（Engine `saveSnapshotFn`、ledger 包内 snapshot vars、WAL 包内 `writeFn`/`syncFn`，默认真实实现，测试 defer 复位、不并行）、**接口/fake 边界注入**（测试 WAL/文件系统接口）、**真实 syscall/OS 边界**（本设计未声称执行）、**子进程 SIGKILL**（仅进程崩溃）、**真实断电/硬件缓存丢失**（`UNKNOWN`，不可用 SIGKILL 冒充）。
- 测试串行化：涉及包内全局注入变量/钩子的测试不得 `t.Parallel()`，必须 defer 恢复；`-race` 必跑；Engine 实例字段注入仍要求测试不并行或以独立 Engine 隔离并避免任何共享可变包级状态。
- 禁止 sleep/随机时序决定并发测试通过；使用 channel/WaitGroup/gate 同步；随机模型固定 seed 并输出最小复现。
- 不删除/弱化已整改有效断言；旧领域/旧路径测试迁移时保留等价覆盖或明确记录退役理由。

### 9.2 FZ-01～FZ-11 目标测试与验收矩阵

| FZ | 目标测试名（规格 §7.3） | 建议落位文件 | 核心断言/场景 | 故障边界/注入 | 目标状态 |
|---|---|---|---|---|---|
| FZ-01 单一 schema 严格 Codec | `TestStage36FZ01StrictSchemaCodecRoundTrip`、`TestStage36FZ01OldOnlinePathUnreachable`、`TestStage36FZ01IdentifierLimitsRejected` | `wal/codec_test.go`、`wal/open_strict_test.go`（或 `engine/recovery_test.go` 静态可达性） | 19 类 payload + Batch + Envelope 严格 round-trip 与未知/缺省/null/重复/类型/枚举/宽度拒绝；标识符限制（clientId 1..64、key/idempotencyKey/requestId 1..128、clientOrderId 1..64，ASCII `0x21..0x7E`，边界 `!`/`~` 合法）；静态/编译检查旧 `wal.Open`/`Append(domain.EventBatch)`/`domain.StateStore`/`CXSN` 不在生产在线路径；旧 WAL/Snapshot 被严格入口拒绝 | 严格 Codec 拒绝路径；静态源码/可达性；旧格式识别（不修改文件） | `NOT COVERED`（实施后目标 PASS） |
| FZ-02 幂等永久保留 | `TestStage36FZ02IdempotencyRetentionPermanent`、`TestStage36FZ02IdempotencySurvivesSnapshotReplayRestart` | `engine/execution_test.go`、`engine/recovery_test.go`/`persistence_test.go` | Index 记录 `expiresAt=null`、`retentionPolicy=permanent`；Lookup 不做过期过滤；无清理路径；同 Key/Hash 重放返回原结果不增 WAL/Index；Snapshot+增量/Full Replay/重启后 Index 全量深相等并重放原结果；重复 Key 不覆盖/不复活 | 永久保留断言；Snapshot/Replay/重启路径；静态无清理入口 | `NOT COVERED` |
| FZ-03 Command/Scope | `TestStage36FZ03CommandScopeMatrix`、`TestStage36FZ03RejectUnknownCommandScope`、`TestStage36FZ03RequestHashVectors` | `ledger/batch_validation_test.go`、`ledger/idempotency_test.go`、`engine/management_test.go` | 10 类 CommandType 与 Scope/ResultKind/ManagementResult/事件集合法映射矩阵；未知 CommandType/Scope/ResultKind 拒绝；V1/V2 固定向量逐字节精确；10 命令 RequestHash 独立复算与非空 `requestId`/`clientId`/`idempotencyKey`/成对元数据 | Codec+Apply 枚举/映射校验；固定向量；独立复算参考 | `NOT COVERED` |
| FZ-04 Result Union | `TestStage36FZ04ResultUnionValidation`、`TestStage36FZ04ResultSequenceHashMatch` | `ledger/batch_validation_test.go`、`wal/codec_test.go` | 所有 ResultKind Union 字段唯一匹配；不适用字段必须缺省（`OrderID=nil`/`MatchesSummary=nil`/`ManagementResult=nil`）；ORDER 的 OrderID/MatchesSummary 与事件逐项匹配；ManagementResult 与事件 payload 逐项匹配；WAL/Command/Event 序列范围、Hash 非零、CreatedAt 匹配；非法/伪造拒绝且状态不变 | Apply 字段/Union/序号/Hash 校验；严格 Codec 解码 | `NOT COVERED` |
| FZ-05 Envelope Scope | `TestStage36FZ05EnvelopeScopeIsolation`、`TestStage36FZ05IdempotencyScopeIndependent` | `ledger/batch_validation_test.go`、`ledger/apply_test.go` | GLOBAL 事件要求 `market=""`，MARKET 事件要求市场非空且存在；管理/资金/账户事件误用 MARKET、订单事件误用 GLOBAL 拒绝；幂等 Scope 与 Envelope Scope 相互独立；同 Idempotency-Key 不同 Scope 独立记录/重放，不冲突；同 Scope 不同 Hash 冲突 | Codec+Apply Scope 校验；Key 复合身份 | `NOT COVERED` |
| FZ-06 模拟入账 | `TestStage36FZ06SimulatedCreditNoReservation`、`TestStage36FZ06RejectForgedReservationEntry` | `ledger/apply_test.go`、`matching/management_planner_test.go`、`engine/management_test.go` | 成功批次仅 Credit + Journal：Journal.ReservationID=0、SourceType=SIMULATED_CREDIT、Posting 双笔平衡、`CreditID=SourceID`、`SourceOrdinal=1`、无 Reservation/ReservationEntry；伪造含 ReservationCreated/ReservationEntry 的批次拒绝且状态不变；Planner 生成与 Apply 对齐（含 SYSTEM 清算账户选择 `DEC-10`） | Apply 资金/Reservation 校验；Planner 生成 | `NOT COVERED` |
| FZ-07 Funding CREATED | `TestStage36FZ07FundingCreatedUniqueAndBalanced`、`TestStage36FZ07RejectDuplicateMissingMisboundFunding` | `ledger/apply_test.go`、`ledger/order_test.go`、`engine/execution_test.go` | ReservationCreated 唯一派生 CREATED Entry（字段/Version=1/SourceOrdinal=1/Amount/Before/After/FundingJournalID）；Funding Journal 与 Reservation 双向闭合、借贷平衡；重复/缺失/错绑拒绝且状态不变 | Apply Reservation/Journal 校验；Engine order flow | `NOT COVERED` |
| FZ-08 零值 | `TestStage36FZ08ZeroValuePreservation`、`TestStage36FZ08RejectZeroPostingEntryMutation` | `wal/codec_test.go`、`ledger/apply_test.go`、`ledger/snapshot_test.go` | `BuyerReleasedQuote=0` 显式保留且不创建零金额 Entry/Posting；零 Posting/Entry/Mutation 拒绝；缺省/null/0 区分在严格 Codec 与 Snapshot 编解码中保持；`SellerBaseReleased=0` 固定 | 严格 Codec presence/零值；Apply 拒绝 | `NOT COVERED` |
| FZ-09 Funded Order | `TestStage36FZ09FundedOrderFieldsFrozen`、`TestStage36FZ09RejectedOrderNoFundingFacts` | `ledger/order_test.go`、`ledger/apply_test.go`、`engine/execution_test.go` | 每种 Order 事件 AccountID/ReservationID/Side/Type/Price/Size/Version/PlacementSeq 等冻结字段逐项校验；OrderRejected 仅 OrderID、无 Reservation/Journal/Entry/资金/进簿；篡改字段拒绝且状态不变 | Apply 订单/结算校验；Engine 订单执行 | `NOT COVERED` |
| FZ-10 AppendExpected | `TestStage36FZ10AppendExpectedConcurrentSingleWinner`、`TestStage36FZ10FailedAppendNoPublish`、`TestStage36FZ10PublishSameCandidate` | **`wal/append_expected_test.go`**（WAL 并发/锁内单胜者，白名单已明确）、`engine/execution_test.go`（失败不发布/同 Candidate/失败注入）、`engine/recovery_test.go`（重启 Replay/SIGKILL） | WAL 锁内同 expected 并发仅一个成功，其余 `ErrSequence*` 且不写；Engine 注入 Append/fsync 错误/返回序号不一致/序号竞争 → fail-stop、不发布、状态不变、后续写命令拒绝；成功提交发布同一 Candidate（指针/内容一致，无 WAL 成功后再 Apply）；重启后完整记录被 Replay；WAL 成功后发布前 SIGKILL 重启包含该 Batch | 并发同 expected（goroutine barrier）；函数级/接口级失败注入；子进程 SIGKILL（仅进程崩溃） | `NOT COVERED` |
| FZ-11 来源唯一键 | `TestStage36FZ11SourceTypeUniqueness`、`TestStage36FZ11EntrySourceIncludesReservationID` | `ledger/reservation_test.go`、`ledger/apply_test.go`、`ledger/journal_test.go` | Journal SourceType 与 ReservationEntry SourceType 分离校验；Journal 唯一键 `(sourceType,sourceId,sourceOrdinal)` 重复拒绝；Entry 主键 `(reservationId,eventSequence)` 与来源键 `(reservationId,sourceType,sourceId,sourceOrdinal)` 含 reservationId 隔离；不同 Reservation 同来源不误冲突、同 Reservation 重复来源拒绝；状态不变 | Apply 来源唯一键校验 | `NOT COVERED` |

**目标测试执行命令（实施后逐项执行并记录；当前未执行）**：

```bash
go test -count=1 -v ./wal/ -run 'TestStage36FZ0[1-9]|TestStage36FZ1[01]'
go test -count=1 -v ./ledger/ -run 'TestStage36FZ0[1-9]|TestStage36FZ1[01]'
go test -count=1 -v ./matching/ -run 'TestStage36FZ0[1-9]|TestStage36FZ1[01]|TestPlan'
go test -count=1 -v ./engine/ -run 'TestStage36FZ0[1-9]|TestStage36FZ1[01]|TestStage36'
go test -count=1 -v ./... -run 'TestStage36|TestHTTP|TestStage236'
```

（实际命令按测试落位选择；证据必须逐项列出 FZ 编号、测试函数名、完整命令、输出摘要、Commit/工作区指纹（`DEC-09`）、故障边界级别；不得用 `go test ./...` 整体结果替代逐项表。）

### 9.3 其他必需测试（规格 §7.2/§7.3 非 FZ 目标名）

| 测试领域 | 测试函数建议（落位） | 断言重点 |
|---|---|---|
| Engine 提交与幂等运行时 | `TestStage36IdempotencyReplayNoWAL`、`TestStage36IdempotencyConflictRejected`、`TestStage36ConcurrentSameKeySingleWAL`、`TestStage36ConcurrentSameKeyDifferentHash`、`TestStage36OrderRejectedIdempotencyPersisted`、`TestStage36CommandRejectionNotPersisted`、`TestStage36CapacityLimitAdmission`、`TestStage36FailStopAfterWALFailure`、`TestStage36ApplyBeforeWAL`、`TestStage36PublishSameCandidate`（`engine/execution_test.go`） | 单写者 Lookup 在循环内；并发同 Key 仅 1 WAL/1 Apply；冲突/业务拒绝不持久化；`OrderRejected` 持久化；容量拒绝不 fail-stop、已有 Key 重放成功；Append 失败/序号不一致 fail-stop 且不发布；Candidate 指针/内容/不可变；无 WAL 成功后 Apply |
| 管理/模拟入账/资金模式 | `TestStage36PlanManagementCommands`、`TestStage36EngineManagementCommands`、`TestStage36ManagementIdempotentReplay`、`TestStage36SimulatedCreditPlannerDeterministicSystemAccount`、`TestStage36ManagementPlanRejectsNegativeCreatedAt`、`TestStage36CreateAssetRejectsInvalidAssetID`（`matching/management_planner_test.go`、`engine/management_test.go`） | 7 类 Planner 逐字段、确定性、状态不变、RequestHash/Cursor 校验、Apply 对齐；`CreatedAt=-1` 拒绝且不返回 Batch/状态不变、`CreatedAt=0` 合法；`AssetID` 正反例与 `ledger.ValidAssetID` 一致；SYSTEM 清算账户选择：无 SYSTEM → `ErrNoActiveSystemAccount`、仅有 FROZEN SYSTEM → 拒绝、单个 ACTIVE → 选中、多个 ACTIVE → 最小 `AccountID`（重复运行验证确定性）、最小冻结后取次小；Engine 10 类 API 返回 ManagementResult/OriginalResponseSummary/深拷贝；管理批次不消耗错误 ID；Credit 消耗 CreditID/JournalID 与双账户版本 |
| Engine `CancelOrderArgs.OrderID` 边界（`DEC-11`） | `TestStage36CancelOrderIDBoundaries`（`engine/management_test.go` 或 `engine/execution_test.go`） | `OrderID=0` 命令级拒绝、无 WAL/Index；有效 `uint64` 撤单与幂等重放；同 Key/Hash 重放原 200，不同 Key 重复撤单 400；HTTP 边界见 HTTP 行 |
| Recovery / 严格启动 | `TestStage36OpenEngineFreshGenesis`、`TestStage36RecoverySnapshotIncrementalEqualsFullReplay`、`TestStage36RecoveryRejectsBoundaryMismatch`、`TestStage36RecoveryRejectsPrefixGap`、`TestStage36RecoveryRejectsIncrementalFirstGap`、`TestStage36RecoveryRejectsSnapshotConfigMismatch`、`TestStage36RecoveryRejectsLegacyDataUnchanged`、`TestStage36RecoveryEmptyWALAndSnapshot`、`TestStage36RecoveryRejectsInvalidWAL`、`TestStage36RuntimeCursorWALDivergenceFailStop`、`TestStage36RecoveryRejectsSnapshotOperatorMutation`（`engine/recovery_test.go`、`engine/persistence_test.go`） | `OpenStrict` 唯一入口；Snapshot+增量与 Full Replay 深相等（完整 StateStore/Cursors/Control/Markets/LastPlacementSeq/Orders/Trades/Settlement/Orderbooks/Index）；WAL 记录 S 边界（CommandSequence/末尾 EventSequence）、前缀缺口（1..98,100,101+Snapshot@100）、S>尾部、增量首条≠S+1、Snapshot 游标不一致、配置不匹配、旧 CXSN/CXWL/未知目录/损坏/残尾/不变量篡改均启动失败且文件/目录字节不变；空 WAL Genesis 合法；恢复后 Cursors==WAL tail；`SnapshotWALSequence==0` 保存/加载拒绝；双扫描期间锁保持、失败关闭 WAL 不重开（`INT-DR-INFO-02`：可在测试中验证 `OpenStrict` 返回后到恢复失败关闭前同路径再次 `OpenStrict` 返回 `ErrLocked`，或通过包内钩子确认锁未释放） |
| 关键不变量（关闭 `INT-DR-MINOR-05`） | `TestStage36PlacementSeqInvariant`（`ledger/order_test.go`、`engine/execution_test.go`）、`TestStage36SettlementTradeOrderbookCrossInvariant`（`ledger/settlement_test.go`、`ledger/orderbook_test.go`）、`TestStage36SnapshotReplayRecomputeConsistency`（`engine/recovery_test.go`） | `LastPlacementSeq` 仅在 Batch 含 `OrderOpened` 时递增 1（同 Batch 最多一次），`OrderOpened.placementSeq == prev+1`，无 `OrderOpened` 不变；静态 `LastPlacementSeq == max(order.PlacementSeq)`（空订单为 0）在 Genesis/Apply 后/Snapshot 加载/Replay 均校验；篡改 `PlacementSeq`/`LastPlacementSeq` 被拒绝；`Trade.Settlement != nil`、`Settlement.TradeID == Trade.TradeID == SettlementGroupID`，Buyer/Seller AccountID/ReservationID 与订单一致，Base/Quote AssetID 与 MarketBinding 一致，BaseAmount/QuoteAmount/BuyerConsumedQuote/BuyerReleasedQuote/SellerConsumedBase/SellerBaseReleased 闭合，Quote/Base Journal 存在且字段/借贷平衡/来源键匹配；Orderbook 与 Orders 交叉一致（活跃挂单集合、FIFO 顺序、价格档总量、无重复/遗漏 OrderID，`rebuildOrderbooks`/`validateOrderbooks` 反例）；Snapshot+Incremental 与 Full Replay 重算后 `LastPlacementSeq`/Orders/Trades/Settlement/Orderbooks/Cursors/Index 深相等，篡改 Snapshot/记录被拒绝（覆盖“Snapshot/Replay 重算一致性”） |
| Snapshot 生命周期/Close | `TestStage36SnapshotEmptyStateRejected`、`TestStage36SnapshotSaveCloseLinearization`、`TestStage36SnapshotCloseWaitsInProgressSave`、`TestStage36SnapshotQueuedSaveAfterCloseReturnsClosed`、`TestStage36SnapshotConcurrentSavesNewestWins`、`TestStage36SnapshotDoesNotBlockCommands`、`TestStage36SnapshotFailureKeepsOldSnapshotAndState`、`TestStage36SnapshotCloseQueuedCommandsThenWAL`（`engine/snapshot_test.go`、`engine/engine_test.go`）；`TestStage36SnapshotFaultInjection`（`ledger/snapshot_test.go`） | 空状态 Save 返回 `ErrSnapshotEmptyState`/`ledger.ErrSnapshotInvalidState` 可判定错误且不建文件；Close 等待进行中 Save 完成（用 Engine `saveSnapshotFn` gate 阻塞）；等待中 Save 获锁复查 closing 返回 `ErrEngineClosed` 且不写文件；Close 完成后 Save 返回 closed；多 Save 串行且后完成状态不早于先完成；Save 不阻塞写命令；失败不破坏旧 Snapshot/在线状态；临时文件清理；**Engine 注入**：测试替换 `e.saveSnapshotFn`（阻塞 gate/返回错误），断言持 `lifecycleMu` 期间未持 `mu`/命令锁、`defer` 恢复、不并行；**ledger 注入**：`ledger/snapshot_test.go` 用包内 `snapshotCreateTemp`/`snapshotWrite`/`snapshotSyncFile`/`snapshotCloseFile`/`snapshotRename`/`snapshotSyncDir`/`snapshotRemove` 注入各阶段失败，验证临时文件清理、rename 前旧 Snapshot 字节不变、rename 后目录 fsync 失败返回 `ErrSnapshotDirSyncUncertain` 且不报成功（UNKNOWN 语义）；Close 排空已入队命令（含查询）后等待 Snapshot 再关闭 WAL |
| 查询（GetBook）语义（关闭 `INT-DR-MINOR-08`） | `TestStage36GetBookReadOnlySnapshot`、`TestStage36GetBookAfterFailStop`、`TestStage36GetBookAfterClose`（`engine/engine_test.go`、`engine/execution_test.go`） | 查询不写 WAL/不改 Index/不消耗 Cursor/不分配 ID；从 published 状态复制独立快照，修改返回值不影响后续命令/状态；fail-stop 后查询仍返回最后 published 快照（不返回 fail-stop 错误、不写 WAL、不改状态）；closing/closed 后新查询返回 `ErrEngineClosed`（HTTP 503）；已入队查询按 Close drain 语义完成或返回 closed；查询行为不依赖 `DEC-06` |
| HTTP/Server | `TestStage36HTTPRequiredMetadataRejected`、`TestStage36HTTPPlaceAccountAndClientOrderID`、`TestStage36HTTPUseNumberPrecisionUsesInstanceBinding`、`TestStage36HTTPIdempotentReplayAndResponseLoss`、`TestStage36HTTPConflictNoWAL`、`TestStage36HTTPCancelAccountHeaderAndReplay`、`TestStage36HTTPBookSnapshot`、`TestStage36HTTPCancelOrderIDParseBoundaries`、`TestStage36ServerStartupNoSideEffects`、`TestStage36ServerShutdownOrder`、`TestStage36ServerStartupListenFailureKeepsCreatedWAL`（`main_test.go`、`server_test.go`） | 缺/非法 `accountId`/`clientOrderId`/`X-Account-ID`/`Idempotency-Key`/`X-Client-ID`/`X-Request-ID` → 400 且不写 WAL/Index；UseNumber 原十进制与实例绑定精度；响应丢失后同 Key/Hash 重试不新增 WAL/Index；同 Key 不同 Hash 拒绝；撤单账户/头/重放/重复不同 Key；DELETE 路径 id `0`/`-1`/`18446744073709551616`/`abc`/`+1`/`1.0` → 400 `order not found`（`DEC-11`）；簿响应结构/独立快照/503；**`TestStage36ServerStartupNoSideEffects` 分阶段口径**：① 非法配置 → 不创建目录/WAL/文件、不监听；② 旧格式/损坏/未知条目目录 → 文件/目录字节不变、不创建文件、不监听；③ 全新目录合法配置 + 占位监听端口使 `net.Listen` 失败 → `CloseWithError` 释放 WAL 锁、不监听、不要求删除已创建 WAL（以 `TestStage36ServerStartupListenFailureKeepsCreatedWAL` 断言 WAL 保留且可被 `OpenStrict` 读取）；关闭先 HTTP 后 Engine/WAL、进行中请求完成；测试读取 WAL 使用 §6.4/§9.4 的 strict helper |
| 子进程 SIGKILL | `TestStage36SubprocessSIGKILLAfterWALBeforePublish`、`TestStage36SubprocessSIGKILLBoundaryRestart`（`engine/recovery_test.go` + 需平台构建约束的辅助，命名规范） | 子进程在确定性边界暂停/WAL 成功后发布前被 SIGKILL；重启恢复包含已写 WAL Batch；比较 Snapshot+Incremental 与 Full Replay 深相等；仅证明进程崩溃，不称断电 |
| 固定种子模型与 Reference | `TestStage36FixedSeedModelReference`（`engine/execution_test.go` 或 `engine/recovery_test.go`；独立 Reference 在 `_test.go`） | 固定 seed 生成合法命令序列（管理/入账/订单/撤单/查询），独立 Trading/Ledger/Reservation/Idempotency Reference 重建并逐字段比较（订单/成交/簿/余额/Reservation/Journal/Cursor/Index）；SYSTEM 账户选择按 `DEC-10` 独立复算；失败输出 seed 与最小复现；不复用生产 Planner/Apply helper |
| 并发/Race | `TestStage36DeterministicConcurrencyMatrix`（`engine/engine_test.go`/`execution_test.go`） | 同步 barrier 覆盖多 Submit、查询与写、Snapshot 与命令、多 Snapshot、Save 与 Close、WAL Close、HTTP cancel 与已入队命令、同 Key 并发；使用 `go test -race -count=1 ./...` 实际执行记录 |

### 9.4 旧测试迁移/退役明细（与 §3.5B 一致）

- `wal/append_expected_test.go`（**新增白名单，关闭 `INT-DR-MAJOR-02`**）：9 处 `openWAL` 替换为 `openStrictWALForTest`（`OpenStrict`）；保留 `TestAppendExpectedWritesAndReopens`、`TestAppendExpectedSequenceAndValidation`、`TestAppendExpectedRejectsInvalidBatchBeforeWrite`、`TestAppendExpectedConcurrentSameExpectedOnlyOneSucceeds`、`TestAppendExpectedFailureModes`、`TestNextSequenceClosedAndExhausted` 的覆盖并适配 strict 语义；新增/补齐 FZ-10 目标测试 `TestStage36FZ10AppendExpectedConcurrentSingleWinner`（若既有并发测试已是同等断言，可保留原函数并新增同名目标函数或以具名适配，不删除正反覆盖；设计推荐新增目标名调用共享逻辑，保留原测试以维持既有基线可追踪）。不得修改 `strictEventBatchDTO` 使其绕过严格校验。
- `wal/wal_test.go` / `wal/open_strict_test.go` / `wal/codec_test.go`：按 `DEC-02` 删除旧 `Open`/`Append`/旧 codec 测试或改用旧格式 fixture；保留 M-D5 严格错误分类/失败清理/矩阵断言及 `ValidClientOrderID`/`TestValidAssetID`；`TestLegacyOpenLockCompatibilityWithOpenStrict`、`TestOpenStrictRejectsLegacyOpenLock`、`TestLegacyOpenRejectsOpenStrictLock` 按 §7.5 迁移/退役；不得保留 `allowTruncate` 旧入口对严格路径的误用测试；删除 `openWAL`/`appendBatch` 旧 helper（若移除旧 `Open`）。
- `engine/snapshot_stage236c_c9_test.go`：删除/重写 “Close must not wait for SaveSnapshot” 断言；其并发/Save 阻塞测试以新语义迁移到 `engine/snapshot_test.go`；旧 `loadSnapshot`/domain 断言替换为 `ledger.LoadSnapshotFile`/`ledger.StateStore` 断言。
- `engine/snapshot_stage236c_test.go` / `snapshot_stage236c_matrix_test.go` / `crash_helper_*`：旧 CXSN 头、旧 domain WAL、旧 Apply/replay 参考语义全部退役；保留的崩溃/边界场景改写为新 CXS3/严格 WAL/ledger 状态；旧 `readWALBatchesForTest` 改为 `w.ReadAllRecords()` + `record.Batch`。
- `engine/stage2_3_2_test.go` / `engine/state_assert_test.go`：domain 断言迁移为 ledger 断言（账户/资产/资金模式开通 bootstrap helper、Order/Trade/Reservation/Journal 字段）；不再依赖 `domain.StateStore`。
- `engine/persistence_test.go` / `engine/execution_test.go` / `engine/engine_test.go`：重写为 §9.3；旧 `faultWAL` 接口迁移为 strict walHandle（`AppendExpected` 等）；旧 `testWithIdem` 等 helper 补 `AccountID`/`ClientOrderID`/`RequestID` 并先通过内部管理 API bootstrap（顺序遵循 `DEC-01`：SYSTEM 账户 → USER 账户 → 资产 → `PREPARE_FUNDS_MODE` → `ACTIVATE_FUNDS_TRADING` → `SIMULATED_CREDIT`；bootstrap helper 固定使用测试约定 SYSTEM AccountID=1/USER=2 或显式参数，不作为协议强制）；保留覆盖等价业务场景。
- `main_test.go` / `main_stage2_3_2_test.go` / `server_test.go`：旧无元数据下单请求改为先断言 400 的兼容测试 + 补齐新元数据的成功路径测试；`server_test.go:53` 的旧 `w.ReadAll()` 迁移为 strict helper：关闭 Engine/Server 后调用 `wal.OpenStrict(path)`（存在 Snapshot 时传 `WithSnapshotValidator` 调用 `ledger.LoadSnapshotFile`）→ `ReadAllRecords()` → `Close()`；不保留 V1 §9.4 的“应使用独立只读打开？”问句，固定采用与生产一致的 `OpenStrict` 读取方式；测试 helper 只存在于 `_test.go`。
- 不保留任何 `*_extra_test.go`。

### 9.5 最终基线命令（实施后必须实际执行并记录）

```bash
go test ./...
go test -count=1 ./...
go test -race ./...
go test -race -count=1 ./...
go vet ./...
git diff --check
# 逐项 FZ 证据命令（§9.2）与专项测试（§9.3）；按实际测试名落位执行
```

记录要求：每条命令记录时间、环境（OS/Go 版本）、实际输出摘要、退出码；未执行/环境不可执行标 `UNKNOWN`/`NOT COVERED`；覆盖率仅观察值；FZ 逐项记录测试名/命令/输出/Commit（或 `DEC-09` 工作区指纹）/故障边界；不得以整体测试替代 FZ 逐项；不得把真实断电/硬件缓存丢失标 PASS（保持 `UNKNOWN`）。

---

## 10. 验收标准（逐项对应 BLOCKER-01～06 / 规格 §7.3 FZ / N-D2 审查条件）

> 以下均为未来实施后的验收条件；当前全部未满足（设计阶段）。每项须有真实测试/命令/文件证据；未经执行不得标 PASS。

### 10.1 BLOCKER 验收

- **`BLOCKER-01`（Engine/HTTP/Recovery 迁移）**
  - Engine 在线状态为 `*ledger.StateStore`；所有写命令经单写者 Planner→`ledger.ApplyBatch`→`wal.AppendExpected`→序号核对→原子发布同一 Candidate；查询只读快照；无旧 `domain.StateStore`/旧 `domain.EventBatch`/旧 `wal.Open`/旧 `Append`/CXSN 在线路径（静态/编译/测试证明）。
  - **管理 Planner API 与时间校验**：`matching` 7 类非订单 Planner 调用 `ledger.ValidAssetID`（`ledger/market.go` 导出并白名单批准）、全部校验 `CreatedAt>=0`、`SIMULATED_CREDIT` 按 `DEC-10` 选择 SYSTEM+ACTIVE 最小 AccountID 并在无账户时拒绝；10 类内部 Command API 可用且结果/事件/ManagementResult 一致；`CancelOrderArgs.OrderID` 按 `DEC-11` 统一 `uint64`。
  - `main.go`/`server.go` 使用新 Engine、实例 `MarketBinding` 精度、UseNumber、必填元数据 400 前置、严格 `ParseUint`、成功/错误响应结构兼容；启动/关闭顺序与分阶段副作用口径通过；HTTP 重放/冲突/丢失响应测试通过。
  - **关键不变量（`INT-DR-MINOR-05`）**：`LastPlacementSeq`/`PlacementSeq` 递增与静态不变量（`LastPlacementSeq == max(order.PlacementSeq)`）经 `TestStage36PlacementSeqInvariant` 在 Genesis/Apply/Snapshot/Replay 验证；SettlementGroup/Trade/TradeSettlement/OrderBook 交叉一致性经 `TestStage36SettlementTradeOrderbookCrossInvariant` 正反例验证；`Snapshot/Replay` 重算一致经 `TestStage36SnapshotReplayRecomputeConsistency` 与 `TestStage36RecoverySnapshotIncrementalEqualsFullReplay` 验证。
  - 证据：§9.2 FZ-01/02/03/04/05/06/07/08/09/11 相关 Engine/HTTP/Recovery 测试 + §9.3 全量专项（含不变量测试）+ `go test -race -count=1 ./...`、`go vet ./...`、`git diff --check` 实际输出。

- **`BLOCKER-02`（幂等运行时）**
  - Lookup/Same Key/Hash 重放/不同 Hash 冲突/永久保留/容量准入全部在单写者循环内实现；重放不调用 Planner/Apply/WAL、不写 WAL、不改变状态；Index 随 Candidate 原子发布且随 Snapshot/Replay 保留。
  - 并发同 Key/Hash：确定性屏障测试证明整个系统仅 1 条 WAL、1 次 Apply、后到者返回同一原结果；同 Key 不同 Hash 冲突；`OrderRejected` 持久化、命令级拒绝不持久化；`MaxIdempotencyEntries` 新 Key 准入拒绝不 fail-stop、已有 Key 重放成功。
  - 证据：FZ-02/03/04/05 + `engine/execution_test.go` 幂等并发/重放/冲突/容量测试实际输出。

- **`BLOCKER-03`（Recovery/旧路径退场）**
  - `wal.OpenStrict` 为唯一在线/启动 WAL 入口；启动严格恢复编排完成（CXS3 严格加载、WAL 全前缀连续、Snapshot 记录 S 边界 `CommandSequence`/末尾 `EventSequence`、S≤尾部、前缀缺口拒绝、增量首条严格 S+1、无 Snapshot 走 Genesis+Full Replay、恢复后 Cursors==WAL tail、双扫描期间持锁与失败关闭路径符合 §7.1）；损坏/非法/旧格式/配置不匹配/旧数据拒绝启动且原文件/目录字节不变。
  - 旧 `wal.Open`/`Append(domain.EventBatch)`/旧 Codec/旧 `scanFile` 截断/CXSN 不再被在线/启动路径调用（按 `DEC-02` 移除或隔离并满足 FZ-01 不可达）；ADR-022 无迁移/无 fallback；旧路径测试迁移完成（含 `wal/append_expected_test.go` 迁移）。
  - 证据：`engine/recovery_test.go`、`engine/persistence_test.go`、FZ-01 旧路径不可达、`wal/open_strict_test.go` 严格错误/无副作用测试、`wal/append_expected_test.go` 迁移后测试实际输出。

- **`BLOCKER-04`（Snapshot 生命周期）**
  - `lifecycleMu` + `closing` 状态机实现；SaveSnapshot 双重 closing 检查、空状态拒绝、捕获同一 published 状态、临时文件→fsync→close→rename→目录 fsync、失败清理；Engine 侧 `saveSnapshotFn` 注入层与 ledger 侧文件阶段注入点按 §7.4 分离；Close 先 closing/停止入队/drain（含查询），再等待进行中 Save（含 rename/清理），等待中 Save 获锁复查 closing 返回 closed 不写文件，最后关闭 WAL/cleanup。
  - 旧 `engine/snapshot_stage236c_c9_test.go` “Close must not wait” 断言已重写/替换；多 Save 线性化（旧不覆盖新）、Save 不阻塞命令、失败不影响在线状态/旧 Snapshot、目录 fsync 失败返回 `ErrSnapshotDirSyncUncertain` 不误报成功；CXS3 往返/边界/损坏/旧 CXSN 拒绝通过；查询在 fail-stop/closed 下行为符合 §5.2。
  - 证据：`engine/snapshot_test.go`、`engine/recovery_test.go`、`ledger/snapshot_test.go` 及 §9.3 生命周期/故障注入/查询测试实际输出。

- **`BLOCKER-05`（FZ-01～FZ-11 与最终验证）**
  - 规格 §7.3 每个 FZ 目标测试名均存在、实际执行、记录逐项证据（FZ 编号、测试函数、命令、输出摘要、Commit/`DEC-09` 指纹、故障边界）；所有目标项达到 `PASS` 或如实标 `NOT COVERED`/`UNKNOWN`（不得冒充）。
  - SIGKILL 子进程边界、固定种子独立 Reference、race、vet、diff check 均执行并记录；真实断电/硬件缓存丢失仍 `UNKNOWN`；故障注入不冒充真实 syscall/OS 故障。
  - 证据：§9.2 FZ 表逐项（含 FZ-10 白名单位置）+ §9.3 专项 + §9.5 基线命令实际输出。

- **`BLOCKER-06`（管理/模拟入账/资金模式 Planner + 10 类 Command API）**
  - 7 类非订单 Planner 全部存在、确定性、只读、GLOBAL Batch、字段/ManagementResult/AccountVersionChanges/RequestHash/Cursor/`CreatedAt>=0` 校验、与 Apply 逐项一致；`AssetID` 使用 `ledger.ValidAssetID`（无复制规则）；`SIMULATED_CREDIT` 按 `DEC-10` 无/多/冻结 SYSTEM 账户确定；Engine 内部 API 支持全部 10 类 CommandType，返回 `ManagementResult`/序号/`OriginalResponseSummary`/`IdempotentReplay`；管理命令不新增 HTTP 路由。
  - 证据：`matching/management_planner_test.go`、`ledger/market_test.go`、`engine/management_test.go`、FZ-03/04/05/06 相关测试实际输出。

### 10.2 通用验收（范围/无回退/诚实性）

- [ ] 仅修改经批准白名单文件（含 §3.5A `ledger/market.go`、§3.5B `wal/append_expected_test.go` 与 `ledger/market_test.go`/`ledger/settlement_test.go`/`ledger/orderbook_test.go`）；未触碰 `MAJOR-08` 禁止列表（`CHANGELOG.md`、`AGENTS.md`、`Makefile`、`orderbook/`、既有 docs 等保持现状）；未执行 Git Commit/Push/Reset/Checkout/Stash（除非另行授权）。
- [ ] 整改成果不回退：`MAJOR-01`～`MAJOR-07`、`MINOR-03` 全部既有测试仍 PASS；§8.3 核对表全部为真；新增导出 API/行为变更（`ledger.ValidAssetID`、`ErrSnapshotDirSyncUncertain`、`CancelOrderArgs.OrderID`、`ErrNoActiveSystemAccount` 等）均已记录并由审查/用户接受。
- [ ] 所有 N-D2 审查问题关闭结论在实施/验收证据中可复核：`INT-DR-MAJOR-01/02`、`MINOR-01`～`08`、`INFO-01/02` 对应文件/测试/命令可追溯。
- [ ] 所有未执行/无法证明项如实标 `NOT COVERED`/`UNKNOWN`；未把 `go test ./...` 整体通过替代逐项 FZ；未伪造测试输出/Commit/时间线。
- [ ] 设计/实施/验收权限分离：只有对应授权后才可改代码；最终用户验收保留。

### 10.3 N-D2 条件关闭的设计层核对

| 审查问题 | 设计关闭验证点（本文件） |
|---|---|
| `INT-DR-MAJOR-01` | §3.5A `ledger/market.go` 白名单与 `ValidAssetID` 封装；§4.1 单一来源声明；§8.1 API 清单；§9.3 `ledger/market_test.go`/`matching/management_planner_test.go` |
| `INT-DR-MAJOR-02` | §3.5B `wal/append_expected_test.go` 白名单；§7.5.5 迁移方案与 helper；§9.2 FZ-10 落位；§9.4 逐项迁移 |
| `INT-DR-MINOR-01` | §3.3 `DEC-01`（含 SYSTEM 创建顺序/账户约定）；§4.2；§9.3/§9.4 bootstrap helper |
| `INT-DR-MINOR-02` | §3.3 `DEC-11`；§5.2/§6.2/§8.1；§9.3 OrderID 边界；§9.4 迁移 |
| `INT-DR-MINOR-03` | §4.1 公共 `CreatedAt>=0`；§4.2 表；§4.4/§9.3 负时间测试 |
| `INT-DR-MINOR-04` | §3.3 `DEC-10`；§4.2 SYSTEM 规则与无协议禁令说明；§4.4/§9.3 无/多/冻结测试 |
| `INT-DR-MINOR-05` | §9.3 关键不变量测试行；§10.1 BLOCKER-01 显式条目；§3.5B 测试白名单 |
| `INT-DR-MINOR-06` | §7.3 `saveSnapshotFn` 字段；§7.4 锁层级；§9.3 Engine 注入 vs ledger 包内注入分离 |
| `INT-DR-MINOR-07` | §6.4 分阶段启动副作用；§9.3 `TestStage36ServerStartupNoSideEffects`/`TestStage36ServerStartupListenFailureKeepsCreatedWAL`；§9.4 固定 strict 读取 helper（删除问句） |
| `INT-DR-MINOR-08` | §5.2 查询语义独立条目；§5.3/§5.6/§6.2；§9.3 GetBook 测试；删除 DEC-06 误引 |
| `INT-DR-INFO-01` | §2.1 命令实际输出与折叠/展开口径 |
| `INT-DR-INFO-02` | §7.1 锁生命周期、双扫描成本、失败关闭、不重开、不改 `SnapshotValidator` 签名 |

---

## 11. 风险、未决项、UNKNOWN 与回滚/范围边界

### 11.1 主要风险与控制

| 风险 | 影响 | 控制/验证 |
|---|---|---|
| 单写者实现疏漏导致 Lookup 不在循环内/重放重复写 WAL | 重复交易/幂等失效 | 代码审查 + 同 Key 并发屏障测试 + `FZ-02`/`TestStage36ConcurrentSameKeySingleWAL`；禁止 HTTP 预检 |
| WAL 成功后才 Apply/发布不同 Candidate | 状态与 WAL 背离 | 严格顺序断言 + 失败注入不发布 + 发布同一 Candidate 指针测试 + 启动 Replay 对比 |
| `lifecycleMu`/Close 顺序错误导致死锁/关闭后写文件/旧覆盖新 | 关闭挂起/快照损坏 | 锁层级禁止反转；Close 等待进行中 Save、重排 `done`/`lifecycleMu`/WAL close；多 Save 线性化；表驱动确定性并发测试；Engine 注入层验证持锁不持其他锁 |
| `SnapshotValidator` 边界校验/双扫描锁错误（重开/提前释放） | Snapshot 与 WAL 记录 S/前缀不匹配被接受或启动锁失效 | 恢复编排同实例持锁 `ReadAllRecords` 校验 S/CommandSeq/EventSeq/首条 S+1；前缀缺口测试；不修改签名、不重开 WAL；失败关闭 |
| 旧路径移除导致旧测试/调用方编译失败或覆盖面丢失（含 `append_expected_test.go`） | 回归或构建失败 | 分阶段 P5 + §9.4 迁移；`append_expected_test.go` 已入白名单；旧格式 fixture 测试保留识别拒绝覆盖；不删弱有效断言 |
| `ledger.ValidAssetID` 导出实现漂移/越界 | Planner/Apply/Codec 校验不一致 | 仅 `ledger/market.go` 薄封装复用 `validAssetID`；不复制字符集；测试正反例；`wal/codec.go` 既有校验保持基线，不新增副本 |
| `SIMULATED_CREDIT` 系统清算账户选择不确定或全部冻结 | Planner/Apply 结果不稳定/找不到账户 | `DEC-10` 固定规则（最小 AccountID 的 SYSTEM+ACTIVE）；无系统账户 `ErrNoActiveSystemAccount`；测试多系统/无系统/冻结场景 |
| 默认市场/开通流程缺 SYSTEM 账户 | 模拟入账必失败/文档误导 | `DEC-01` 显式创建 `SYSTEM` 账户；测试 bootstrap helper；运维文档披露；不自动 bootstrap |
| `CancelOrderArgs.OrderID` 类型迁移破坏旧调用方或 HTTP 解析过宽 | 编译失败/非法路径接受 | `DEC-11` 明确 `uint64` + 严格 `ParseUint`；边界测试；§8.1 变更清单；旧调用方仓库内迁移、仓库外 `UNKNOWN` |
| 启动监听失败被误认为必须删除新建 WAL | 测试断言过宽/错误实现 | §6.4/§9.3 分阶段口径；`TestStage36ServerStartupListenFailureKeepsCreatedWAL`；如需清理另行授权 |
| 目录 fsync 失败语义不确定 | 误报保存成功/运维误判 | `DEC-03` 明确 `ErrSnapshotDirSyncUncertain`/不报成功；断电语义保持 UNKNOWN；故障注入测试 |
| 查询与 fail-stop/`DEC-06` 混淆 | 实施错误拒绝或错误触发写路径 | §5.2/§9.3 独立查询语义与测试；`DEC-06` 仅限 SaveSnapshot |
| 范围外文件被误改/误回退 | 违反 D4/MAJOR-08 | 白名单/禁止列表；实施前 `git status` 基线；逐文件 diff 审查；不得 Git reset/checkout |
| 仓库外调用方依赖旧 Go API/旧数据 | 外部破坏/无法确认 | `UNKNOWN`；记录兼容性变更清单；ADR-022 不迁移；需外部调用方自行迁移 |
| 测试故障注入级别被夸大 | 过度宣称可靠性 | 每项注明注入级别；真实断电/OS 故障保持 UNKNOWN；SIGKILL 仅进程崩溃 |
| 旧 `domain` 包保留被误认为在线路径 | 审计歧义/可达性 | FZ-01 静态检查禁止非 domain 生产代码引用 `domain.StateStore`/`EventBatch`；`domain` 仅纯 decimal 工具可用；如用户要求可另行授权删除旧 domain 代码 |

### 11.2 未决项与 `UNKNOWN`

1. **待用户批准**：§3.3 `DEC-01`～`DEC-11`（全部 `pending user approval`，含 `DEC-01` 默认市场/开通流程含 SYSTEM 账户、`DEC-02` 旧路径移除形态、`DEC-03` 目录 fsync 错误、`DEC-04` HTTP 状态/优先级、`DEC-05` 默认配置、`DEC-06` fail-stop 后保存、`DEC-07` 分阶段授权、`DEC-08` 白名单、`DEC-09` FZ Commit 证据、`DEC-10` 多 SYSTEM 账户选择、`DEC-11` `CancelOrderArgs.OrderID` 类型）。V2 未将任何一项写成已批准。
2. **`UNKNOWN`**：仓库外是否存在调用 `engine.OpenEngineWithMarketSpecs`/旧 `wal.Open`/`ledger.NewGenesisState`/`matching.Plan*`/`domain` 旧类型的外部模块；仓库内已核实，仓库外无法确认。
3. **`UNKNOWN`**：真实断电、硬件缓存丢失、OS 崩溃后的文件系统持久化语义；本设计所有 SIGKILL/故障注入不证明断电安全，保持 `UNKNOWN`。
4. **`UNKNOWN`**：网络/共享文件系统上 `flock`/inode/rename 目录 fsync 的真实语义；本地测试不能证明。
5. **`UNKNOWN`**：Stage 3.5 旧数据目录在用户环境中的实际分布与运维备份流程；ADR-022 不迁移，需运维显式切换全新目录。
6. **实现细节待 N-D2-V2/用户确认**：`ledger/snapshot.go` 是否批准 `DEC-03` 增强与包内注入点；`OpenEngine(path)` 默认包装（`DEC-05`）；`SaveSnapshot` fail-stop 策略（`DEC-06`）；是否要求 Genesis 固定清算账户 ID（`DEC-10` 可选分支，需规格扩展与另行授权）。
7. **未执行验证**：本轮 design 阶段未执行任何新实现/FZ/SIGKILL/race；当前工作区 `go test -count=1 ./...` 通过仅代表旧+低层基线，不代表 Stage 3.6 完成。
8. **工作区计数时点**：§2.1 为 V2 写入前基线；V2 创建后按说明增加 1 个未跟踪文件，未修改其他文件。

### 11.3 回滚与范围边界

- **本设计阶段**：唯一写入文件为本文件 `docs/stages/stage3/stage3-6/design/STAGE3-6_DESIGN_ENGINE_RECOVERY_INTEGRATION_V2.md`；未修改 V1、其他文档、生产/测试代码；未执行 Git 写操作。回滚仅需由用户/授权 Maintainer 移除本文件，不得由 agent 执行 `git reset/checkout/stash/clean` 或删除既有文件。
- **未来实施阶段（须另行授权）**：改动严格限制在批准的 §3.5 白名单（含 `DEC-02`/`DEC-03`/`DEC-08` 批准项）；回滚边界为各阶段白名单文件的本次 diff/新增文件，**不得**以 Git 全局 reset/checkout 回滚既有未提交 WIP 或范围外文件；因工作区含大量既有未提交改动，必须按文件/补丁审核回退。若实施需要范围外文件修改、规格变更或旧数据迁移，应停止并报告用户，不得自行扩围。
- **范围边界不变**：`MAJOR-08` 范围外文件保持现状；不迁移旧数据；不承诺真实断电；不修改既有规格/状态文档（除后续授权任务）；不 Commit/Push/部署。

---

## 12. 交付声明与章节索引

- 本文件为 `PE-S36-INT-002` Rev 1 的 `N-D1-V2` 唯一交付物；Supersedes `PE-S36-INT-001` Rev 1（V1 原件保持不变）；未修改任何生产/测试代码、V1 或其他文档；未执行任何 Git 写操作。
- 本文件尚未经 N-D2-V2 独立审查，且**不授予实施授权**；实现、测试、验收、状态更新、Commit、Push、合并、部署均须按流程另行获得明确授权；现有未提交 WIP 与整改成果保持原状。
- 待决事项集中在 §3.3（`DEC-01`～`DEC-11`，全部 pending user approval）；N-D2 审查问题关闭索引见 §0.2；冲突/解释点见 §2.5；风险/UNKNOWN 见 §11。
- 章节索引：§0 修订记录与审查条件关闭索引 → §1 目标/非目标 → §2 现状与差距 → §3 范围/待决提案/阶段/文件白名单 → §4 管理 Planner → §5 Engine 集成 → §6 HTTP → §7 Recovery/Snapshot 生命周期 → §8 接口变更 → §9 测试设计 → §10 验收标准 → §11 风险/待决/UNKNOWN/回滚。
- **本设计不改变**：`.project-execution/stages/2026-12-22_stage3-6-recovery-integration/design/STAGE3-6_DESIGN_IMPLEMENTATION_SPEC_V1.md` 的权威性；`MAJOR-01`～`MAJOR-07`/`MINOR-03` 已审查整改决议；`MAJOR-08` 范围外文件现状；FZ 当前 `NOT COVERED` 与真实断电 `UNKNOWN` 状态；V1 原件内容。
