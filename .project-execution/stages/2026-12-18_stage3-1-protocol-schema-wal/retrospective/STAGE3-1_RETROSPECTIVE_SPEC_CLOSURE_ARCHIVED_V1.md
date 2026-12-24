# STAGE3-1_RETROSPECTIVE_SPEC_CLOSURE_ARCHIVED_V1.md — 历史规格闭合记录归档

> 文档状态：**历史归档，不是现行设计契约**。
> 归档日期：2026-12-18。
> 现行口径：Stage 3 已按用户决定收敛为单一 schema 目标态，无版本概念、无旧数据兼容、无数据迁移。现行规格见 `.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/design/STAGE3-1_DESIGN_IMPLEMENTATION_SPEC_V1.md`。

## 1. 归档原因

本报告原记录 D-01～D-10 差异闭合，内容围绕历史版本化协议、旧数据转换和迁移边界。随着用户明确取消版本兼容与迁移目标，这些闭合项不再作为现行实施依据。

## 2. 仍然有效的裁定原则

以下原则在单一 schema 目标态下继续有效：

- 命令、Scope 和 ResultKind 必须使用封闭白名单；
- `requestId` 必须非空；
- 幂等元数据必须成对出现并永久保留；
- `managementResult` 必须与 `resultKind` 唯一匹配；
- 严格 Codec 必须区分缺省、`null`、空字符串、空数组和数值 `0`；
- 字段、类型、枚举与 presence 以 `.project-execution/stages/2026-12-17_stage3-account-ledger-architecture/design/STAGE3_DESIGN_EVENT_SCHEMA_V1.md` 为唯一规范来源。

## 3. 已废止的历史闭合项

与旧数据兼容、版本分派、历史订单迁移、离线导入命令、历史序列映射、只读扫描和迁移发布相关的裁定全部废止，不得恢复为实施要求。相关历史内容仅作为决策记录保留，不进入实施、测试或验收矩阵。

## 4. 当前使用方式

本文件仅用于解释历史规格演化。现行 Stage 3.1 范围、接口和测试口径以 `.project-execution/stages/2026-12-18_stage3-1-protocol-schema-wal/design/STAGE3-1_DESIGN_IMPLEMENTATION_SPEC_V1.md` 为准；实际完成状态以 `.project-execution/stages/2026-12-22_stage3-6-recovery-integration/discovery/STAGE3-6_DISCOVERY_LEGACY_IMPLEMENTATION_STATUS_V1.md` 为准。
