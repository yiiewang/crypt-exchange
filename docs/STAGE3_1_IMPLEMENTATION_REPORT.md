# STAGE3_1_IMPLEMENTATION_REPORT.md — Stage 3.1 实施报告与验收证据

> 文档类型：实施报告 + `MAINTAINER REVIEW (NOT INDEPENDENT)` 证据复核。  
> 日期：2026-12-18。  
> 分支 / HEAD：`stage3-design` / `8f9a23e`（改动均为本地未提交工作区）。  
> 结论口径：**Stage 3.1 协议基础设施已按方案 A 实现（取消 V1 兼容/迁移，保留当前 V1 运行代码），工作区测试 PASS；用户最终验收尚未给出；Commit / Push / 合并 / 部署均未授权、未执行。**

## 1. 范围与边界

本报告对应 `docs/STAGE3_1_IMPLEMENTATION_SPEC.md` §4 / §6 / §7 与 `docs/STAGE3_EVENT_SCHEMA.md` 的 2026-12-18 方案 A 修订，交付 V2 EventBatch/Envelope DTO、严格 Codec、V1/V2 Codec 隔离、WAL `NextSequence` / `AppendExpected` / `AppendExpectedV2` / `Record` 读路径及专项测试。

明确未实施：`engine/execution.go` 的 `commitBatch` 未切换，`domain/*` 未修改，`engine/snapshot.go`、`main.go`、`server.go` 未修改；不包含 V2 Apply、Account/Asset/Balance、Journal/Ledger、Reservation、Funded Order/Settlement、V2 Snapshot、Migration Scanner、Generation/CURRENT/Marker/Manifest。

```mermaid
flowchart LR
    D[六份 Stage 3 设计文档] --> S[STAGE3_1_IMPLEMENTATION_SPEC §4/§6/§7]
    S --> W[wal/schema_v2.go + codec_v2.go + wal.go]
    W --> T[53 个 wal 顶层测试]
    T --> V[go test / race / vet PASS]
    V --> U[用户最终验收待定]
```

## 2. 文件清单与状态

| 文件 | 动作 | 内容 |
| --- | --- | --- |
| `wal/schema_v2.go` | 新增 | `V2EventBatch`、`V2Event`、`V2EventEnvelope`、`V2IdempotencyResult`、`V2ManagementResult`、`AccountVersionChange`、`Record` 与 19 种 payload Go DTO |
| `wal/codec_v2.go` | 新增 | 版本分发、Token 级严格 JSON 解析、重复 key/未知字段/严格整数、封闭 enum、payload/ResultKind/presence 校验、V2 encode/decode |
| `wal/wal.go` | 修改 | 新增 `NextSequence`、`AppendExpected`（V1）、`AppendExpectedV2`、`ScanRecords`、`ReadAllRecords`、`Record` 版本化读路径与三个导出错误；`Open` 接入版本分发；保留 V1 Accessor 语义 |
| `wal/codec_v2_test.go` | 新增 | V2 严格解码、19 种 EventType round-trip 与拒绝矩阵、ResultKind、`LEGACY` 拒绝、版本分发 |
| `wal/codec_v2_compat_test.go` | 新增 | 10 个在线命令统一幂等对/非空 `requestId`、`MIGRATION_IMPORT` 已删除拒绝、幂等结果字段拒绝 |
| `wal/schema_v2_test.go` | 新增 | V2 DTO JSON key/标签形状、管理结果无 `orderId`/`matchesSummary`、`expiresAt:null` |
| `wal/append_expected_test.go` | 新增 | `AppendExpected*` 写入重开、V1/V2 混写拒绝、V1 accessor 语义、`ScanRecords` 不截断、并发竞争、写/短写/fsync 失败注入、`NextSequence` 边界 |

## 3. 关键接口与调用顺序

```mermaid
sequenceDiagram
    participant C as Caller
    participant W as wal.WAL
    participant E as V2 Codec
    participant F as OS File
    C->>W: NextSequence()
    W-->>C: lastSeq+1（观察值，不预留）
    C->>W: AppendExpectedV2(expected, batch)
    W->>W: 锁内检查 closed/failed、expected==lastSeq+1、batch.WALSequence==expected
    W->>E: encodePayloadV2(batch)（结构/payload 强类型校验）
    E-->>W: payload bytes
    W->>F: writeAll + syncFn (fsync)
    W-->>C: 实际 WALSequence
```

`AppendExpected` 只接受 `domain.EventBatch`（schemaVersion=1），`AppendExpectedV2` 只接受 `V2EventBatch`（schemaVersion=2），不会互相兜底。方案 A 下 V1 与 V2 不混写：V1 API 只能写空或纯 V1 WAL，`AppendExpectedV2` 只能写空或纯 V2 WAL；跨 schema 追加返回 `ErrBatchSchemaMismatch`。

## 4. 按 FZ 子项的证据（MAINTAINER REVIEW，非独立）

| FZ 子项 | 状态 | 证据（本轮真实执行） |
| --- | --- | --- |
| FZ-01 V1 兼容 | **方案 A 取消** | 不再要求 V1 golden；当前 V1 回归测试保留为 Stage 2 运行基线 |
| FZ-02a 幂等结构 | **PASS** | `TestV2IdempotencyResultMatrix`、`TestV2IdempotencyResultFieldRejections`、`TestV2ResultDTOBranchJSONShape` |
| FZ-03a V2 Scope/Command | **PASS** | `TestV2AllOnlineCommandsRejectEmptyRequestIDAndMissingIdempotency`、`TestV2ManagementCommandsRequireIdempotencyAndRequestID`、`TestV2CommandResultMappingRejections` |
| FZ-04a Result Union | **PASS** | `TestV2IdempotencyResultMatrix`（8 ResultKind）、`TestV2IdempotencyResultFieldRejections`、`TestV2DuplicateKeyInManagementAndHash` |
| FZ-05a Envelope Scope | **PASS** | `TestV2EnvelopeAndIdentityRules`（GLOBAL/MARKET、missing market、unknown scope）、`TestV2AllEventPayloadsRoundTrip` |
| FZ-10a AppendExpected | **PASS** | `TestAppendExpectedConcurrentSameExpectedOnlyOneSucceeds`、`TestV1AppendExpectedSequenceSchemaAndConcurrency`、`TestAppendExpectedV2FailureModes`、`TestV2AppendExpectedWritesAndReopens` |
| Stage 2 回归 | **PASS** | `go test -count=1 ./...` 5 个包 |

范围外（保持 `NOT COVERED`，不得声称 PASS）：FZ-02b、FZ-03b、FZ-04b、FZ-05b、FZ-06、FZ-07、FZ-08、FZ-09、FZ-10b、FZ-11。方案 A 已取消除 V1 兼容与 Migration 相关项目（原 FZ-01、FZ-12 及迁移历史子项）。

OS 崩溃 / 真实断电 / 硬件写缓存丢失保持 **UNKNOWN**；SIGKILL 只证明进程崩溃。

## 5. 本轮真实执行结果

| 命令 | 结果 | 备注 |
| --- | --- | --- |
| `go test ./...` | **PASS** | 5 个包 |
| `go test -count=1 ./...` | **PASS** | 5 个包全部实际执行 |
| `go test -race ./...` | **PASS** | 5 个包 |
| `go vet ./...` | **PASS** | 无输出，退出码 0 |
| `git diff --check` | **PASS** | 无输出 |
| `go test -count=1 -v -run '^Test' ./wal` | **PASS** | 53 个顶层测试 PASS，0 FAIL |

环境：`go1.24.13 linux/amd64`；分支 `stage3-design`；HEAD `8f9a23e`；改动均在本地未提交工作区。

## 6. 已知限制与风险

| 风险 / 限制 | 处理与状态 |
| --- | --- |
| 工作区未 Commit，D-07 未关闭 | 不称为不可变实施基线；Commit 需用户明确授权 |
| 无外部独立审查者 | 本报告为 `MAINTAINER REVIEW (NOT INDEPENDENT)`，不替代用户最终验收 |
| V2 在线业务语义未实现 | `commitBatch`、V2 Apply、资金/账务/Reservation/Settlement 明确留待 3.1b/3.2+ |
| OS 崩溃 / 真实断电 | `UNKNOWN`，无真实断电证据 |
| 方案 A 取消旧数据兼容 | V1 golden、`LEGACY`、`MIGRATION_IMPORT`、V1 兼容命令例外、混合 WAL 追加及 V1→V2 Migration 已从协议、实现与测试中删除；当前 V1 代码保留 |

## 7. 结论

**[MAINTAINER REVIEW (NOT INDEPENDENT)]** Stage 3.1 规格 §4/§6/§7 按方案 A 修订后的实现与专项测试已形成；本轮四条基线命令及 wal 专项 53 个顶层测试全部 PASS。范围外项目、OS 崩溃与真实断电保持 `NOT COVERED` / `UNKNOWN`。最终验收权归用户，Commit / Push / 合并 / 部署仍需单独明确授权。
