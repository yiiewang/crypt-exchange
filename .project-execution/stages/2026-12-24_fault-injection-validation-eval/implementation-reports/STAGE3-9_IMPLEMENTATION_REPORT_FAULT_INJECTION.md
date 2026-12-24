# STAGE3-9_IMPLEMENTATION_REPORT_FAULT_INJECTION.md — 故障注入验证实施报告（FI-02）

> Deliverable ID：`FI-02` · Stage ID：`stage3-9` · 版本：V1 · 日期：2026-12-24
> 类型：`IMPLEMENTATION_REPORT` · Status：`SUBMITTED`

## 首屏摘要（面向人）

- **一句话结论**：按用户确认实施 Tier 1（`strace` syscall 注入）与 Tier 2（loop+dm-flakey 块设备注入）验证资产：新增 3 个脚本/harness 文件，运行结果全部 PASS（Tier 2 `corrupt_bio_byte` 因本机内核解析限制未执行，标 NOT COVERED）。
- **当前状态**：脚本已运行通过；未修改生产代码；未提交。
- **需要你做什么**：查看结果；确认是否独立复审与提交。
- **关键要点**：
  1. 新增 `scripts/fault/harness/main.go`（最小 Engine 驱动：setup/order/snapshot-only/recover 场景，输出 JSON 摘要）。
  2. 新增 `scripts/fault/tier1_syscall_faults.sh`（4 个场景，`strace 5.18 -e inject`）。
  3. 新增 `scripts/fault/tier2_dm_flakey.sh`（2 个场景，独立 loop+dm-flakey+ext4，带 cleanup trap）。
  4. 只读评估残留项无变化：真实断电/硬件缓存丢失仍为 `UNKNOWN`。
- **未决问题 / 风险**：Tier 2 需 root 且操作临时 loop/dm 设备（脚本自带清理，已确认执行后无残留）；`corrupt_bio_byte` 本机内核 reload 报参数错误，未覆盖。

## 范围与约束

- 不修改生产代码与既有测试语义；新增文件仅验证资产。
- Tier 1/Tier 2 脚本使用独立临时目录与设备（`/tmp` 下临时目录；loop 设备由脚本创建并 detach），不操作 `/`、`/data` 上已有文件系统。
- 输出证据来自实际运行（见 FI-03 测试报告与命令输出）。

## 新增验证资产

| 文件 | 作用 |
|---|---|
| `scripts/fault/harness/main.go` | 最小 Engine 驱动 CLI（`setup`/`order`/`place`/`snapshot-only`/`snapshot`/`recover`），支持 waitFile 以配合块设备故障切换；JSON 输出结果 |
| `scripts/fault/tier1_syscall_faults.sh` | Tier 1：`strace -f -e trace=fsync -e inject=fsync:error=EIO:when=N` 与 `renameat` 注入；4 场景 T1-1～T1-4 |
| `scripts/fault/tier2_dm_flakey.sh` | Tier 2：临时 128MiB 镜像 + loop + dm-flakey（`error_writes`/`drop_writes`）+ ext4 + 临时挂载点；场景 T2-1、T2-2；cleanup trap 卸载/移除设备/detach loop |

## 验证执行（实际命令与结果摘要）

详见 `STAGE3-9_TEST_REPORT_FAULT_INJECTION.md`（FI-03）。核心结果：

- Tier 1：4/4 场景 PASS（PASS 12 项断言）；Tier 1 脚本退出码 0。
- Tier 2：2/2 场景 PASS；Tier 2 脚本退出码 0；执行后 `dmsetup ls` 仅剩宿主原有 `vg1-lv1`，`losetup -a` 无残留，`mount | grep fi-t` 无残留，`/tmp/fi-t2-*` 无残留。
- 环境：`strace 5.18`、`dmsetup 1.02.181`、driver 4.41.0（flakey v1.5.0 可用）。

## 未执行 / 未覆盖

- `dm-flakey corrupt_bio_byte`：本机内核 `dmsetup reload` 返回 `Invalid argument`，`dmesg` 提示 `flakey: Feature corrupt_bio_byte requires parameters`，未执行该场景（NOT COVERED）；既有手工损坏文件测试仍覆盖 WAL/Snapshot 拒绝路径。
- Tier 3 VM 级断电/真实硬件缓存丢失：未授安装 qemu/外部 VM，保持 `UNKNOWN`（见 FI-01）。
- 审查/验收/Commit/Push 未执行。

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 新建实施报告；登记新增验证资产与执行结果摘要 | 用户 2026-12-24 确认实施 Tier 1/Tier 2 故障注入验证 | 新增验证脚本与 harness；生产代码零改动 | 待独立复审与用户验收 |
