# STAGE3-10_DECISION_RECORD_HTTP_STDLIB_MIGRATION — HTTP 依赖整改方案选择与授权（HTTP-01）

> Deliverable ID：`HTTP-01` · Stage ID：`stage3-10` · 版本：V1 · 日期：2026-12-24
> 类型：`DECISION_RECORD` · Status：`ACCEPTED`

## 首屏摘要（面向人）

- **一句话结论**：用户 2026-12-24 选择「移除 echo，改用标准库 `net/http`」，并授权直接进入设计与实施。
- **当前状态**：方案已选定并实施完成，待独立审查与用户验收；未提交。
- **需要你做什么**：查看结果并确认验收/提交。
- **关键要点**：替代 echo v3 的 3 个路由与 JSON 响应行为；消除全部 19 项依赖漏洞告警的根因；运行时零第三方依赖。
- **未决问题 / 风险**：GitHub Dependabot 告警的清除需推送后由 GitHub 重新扫描确认（当前保持待确认）。

## 决策内容

- 决策依据：会话中 AskUserQuestion 用户选择「移除 echo，改用标准库 (Recommended)」；随后指令「进入『移除 echo / 迁移 v4』的设计与实施」。
- 范围：`server.go`/`main.go`/`main_test.go`/`server_test.go`/`go.mod`/`go.sum`；不改变 Engine/Ledger/WAL 协议与业务行为。
- 授权：设计与实施由用户同轮明确授权（非 STRICT 下逐门审批）；Commit/Push 未授权。

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 新建方案选择与授权记录 | 用户 2026-12-24 选择移除 echo 并授权设计与实施 | Stage 3.10 状态 | 用户明确选择与授权 |
