# BASELINE.md — 项目基线总索引

> 文档类型：项目级正式基线登记与当前基线指针。
> 新建日期：2026-12-24。

## 1. 当前正式基线指针

- **Current Baseline ID**：`BL-STAGE3-6-INTEGRATION-2026-12-24`
- **Stage**：Stage 3.6 Recovery / Integration（`crypt-exchange`）
- **Freeze Time**：2026-12-24（用户最终验收后）
- **Base Commit**：`dde668f5dc97990a0eec374cf320f4d44f5cf556`（Stage 3.5 提交）
- **Baseline Commit**：`62de503`（Stage 3.6 主提交，已推送 `origin/stage3-design`，2026-12-24）
- **Baseline Record**：`docs/stages/stage3/stage3-6/baseline/STAGE3-6_BASELINE_INTEGRATION_V1.md`
- **Status**：`BASELINED`（Stage 3.6 最终验收通过并记录基线；真实断电等未证明事项保持 `UNKNOWN`）

## 2. 基线条目

| Baseline ID | Stage | Freeze Time | 纳入产物 / 路径 / 版本 | 验收 / 授权依据 | 基线文件位置 | 状态 |
|---|---|---|---|---|---|---|
| `BL-STAGE3-6-INTEGRATION-2026-12-24` | Stage 3.6 Recovery / Integration（含流程偏离整改 M-D1～M-D5、剩余集成 N-D1/V2～N-D2/V2、P1～P6） | 2026-12-24 | 设计要求（`docs/STAGE3_6_IMPLEMENTATION_SPEC.md` 等）；整改/设计/实施/测试/审查报告（`docs/STAGE3_6_*`、`docs/stages/stage3/stage3-6/**`）；生产代码与测试（`wal/*`、`ledger/*`、`matching/*`、`engine/*`、`main.go`、`server.go` 及 `*_test.go`）；Manifest（`docs/STAGE3_6_RETROSPECTIVE_MANIFEST.md`） | 用户 2026-12-24 最终验收 P5+P6，并单独授权基线记录/Commit/Push：`DR-STAGE3-6-FINAL-2026-12-24`（`docs/stages/stage3/stage3-6/decisions/STAGE3-6_DECISION_RECORD_FINAL_ACCEPTANCE_BASELINE_COMMIT_PUSH_V1.md`） | `docs/stages/stage3/stage3-6/baseline/STAGE3-6_BASELINE_INTEGRATION_V1.md` | `BASELINED` |

## 3. 历史基线与说明

- Stage 0～Stage 3.5 的历史验收记录与提交保留在原提交历史及 legacy 文档中（`docs/IMPLEMENTATION_STATUS.md`、`docs/STAGE2_*`、`docs/STAGE3_*` 历史报告），本次不迁移/不改写历史文档。
- 已冻结产物后续变更必须保留历史版本追溯关系（新版本递增、Supersedes/Superseded By）并重新走审查/验收流程。
- Commit/Push 已按用户单独授权执行；部署仍 `NOT_GRANTED`。
