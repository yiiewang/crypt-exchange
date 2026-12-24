# STAGE3-9_IMPLEMENTATION_REPORT_FAULT_INJECTION.md — 故障注入验证实施报告（FI-02）

> Deliverable ID：`FI-02` · Stage ID：`stage3-9` · 版本：V3 · 日期：2026-12-24
> 类型：`IMPLEMENTATION_REPORT` · Status：`SUBMITTED`

## 首屏摘要（面向人）

- **一句话结论**：完成 Tier 1、Tier 2（含 `corrupt_bio_byte` 损坏注入 T2-3 与断言收紧）及 Tier 3（QEMU TCG VM 强制断电）验证；全部 PASS。
> （V2 补强：已安装 `qemu-kvm 6.2`；新增 `scripts/fault/vminit/main.go` 与 `scripts/fault/tier3_vm_powercut.sh`，Tier 2 断言收紧并新增 T2-3。）
- **当前状态**：脚本已运行通过；未修改生产代码；未提交。
- **需要你做什么**：查看结果；确认是否独立复审与提交。
- **关键要点**：
  1. 新增 `scripts/fault/harness/main.go`（最小 Engine 驱动：setup/order/snapshot-only/recover 场景，输出 JSON 摘要）。
  2. 新增 `scripts/fault/tier1_syscall_faults.sh`（4 个场景，`strace 5.18 -e inject`）。
  3. 新增 `scripts/fault/tier2_dm_flakey.sh`（2 个场景，独立 loop+dm-flakey+ext4，带 cleanup trap）。
  4. 只读评估残留项无变化：真实断电/硬件缓存丢失仍为 `UNKNOWN`。
- **未决问题 / 风险**：Tier 2/Tier 3 需 root；Tier 3 使用 QEMU TCG（无 KVM）与宿主内核/最小 initramfs，`SIGKILL` QEMU 模拟 VM 强制断电，不是真实硬件断电/缓存丢失。

## 范围与约束

- 不修改生产代码与既有测试语义；新增文件仅验证资产。
- Tier 1/Tier 2 脚本使用独立临时目录与设备（`/tmp` 下临时目录；loop 设备由脚本创建并 detach），不操作 `/`、`/data` 上已有文件系统。
- 输出证据来自实际运行（见 FI-03 测试报告与命令输出）。

## 新增验证资产

| 文件 | 作用 |
|---|---|
| `scripts/fault/harness/main.go` | 最小 Engine 驱动 CLI（`setup`/`order`/`place`/`snapshot-only`/`snapshot`/`recover`），支持 waitFile 以配合块设备故障切换；JSON 输出结果 |
| `scripts/fault/tier1_syscall_faults.sh` | Tier 1：`strace -f -e trace=fsync -e inject=fsync:error=EIO:when=N` 与 `renameat` 注入；4 场景 T1-1～T1-4 |
| `scripts/fault/tier2_dm_flakey.sh` | Tier 2：临时 128MiB 镜像 + loop + dm-flakey（`error_writes`/`drop_writes`/`corrupt_bio_byte`）+ ext4 + 临时挂载点；场景 T2-1～T2-3；cleanup trap 卸载/移除设备/detach loop |
| `scripts/fault/vminit/main.go` | Tier 3 VM PID 1：挂载 virtio ext4 盘并驱动 Engine（work/recover 模式），串口输出 `READY`/`SETUP_OK`/`BEGIN`/`COMMIT`/`RECOVER`/`CONTINUE_OK` 供宿主计时断电 |
| `scripts/fault/tier3_vm_powercut.sh` | Tier 3：编译静态 initramfs、QEMU TCG + 宿主 vmlinuz + virtio 盘；在 `COMMIT 5` 与 `BEGIN 1` 窗口 `SIGKILL` QEMU 后冷启动恢复验证（T3-1/T3-2） |

## 验证执行（实际命令与结果摘要）

详见 `STAGE3-9_TEST_REPORT_FAULT_INJECTION.md`（FI-03）。核心结果：

- Tier 1：4/4 场景 PASS（PASS 12 项断言）；Tier 1 脚本退出码 0。
- Tier 2：3/3 场景 PASS（T2-3 `corrupt_bio_byte` 已实现，恢复严格拒绝 CRC mismatch）；T2-1/T2-2 断言已收紧（NEW-05 关闭）；清理无残留。
- Tier 3：2/2 场景 PASS（T3-1 已确认提交在 QEMU `SIGKILL` 断电后全部保留且恢复后可继续写入并再次断电持久；T3-2 首个提交窗口断电恢复为合法前缀 0/1）；Tier 3 脚本退出码 0；无 QEMU/临时目录残留。
- 环境：`strace 5.18`、`dmsetup 1.02.181`、driver 4.41.0（flakey v1.5.0 可用）。

## 未执行 / 未覆盖

- 真实物理断电/硬件磁盘写缓存丢失：Tier 3 为 QEMU 进程被 `SIGKILL` 的 VM 强制断电（`cache=writeback`，宿主页缓存仍在），不能证明物理电源丢失/硬件缓存丢失，保持 `UNKNOWN`。
- 多节点/网络文件系统/非 ext4 文件系统：NOT COVERED。
- 审查/验收/Commit/Push 未执行。

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 新建实施报告；登记新增验证资产与执行结果摘要 | 用户 2026-12-24 确认实施 Tier 1/Tier 2 故障注入验证 | 新增验证脚本与 harness；生产代码零改动 | 待独立复审与用户验收 |
| V2 | 2026-12-24 | 补强：新增 T2-3 `corrupt_bio_byte`（参数计数含 feature 名=5，Nth_byte=2781 写方向翻转 WAL 帧字节）、收紧 T2-1/T2-2 断言（NEW-05）、新增 Tier 3（`scripts/fault/vminit/main.go`、`scripts/fault/tier3_vm_powercut.sh`、安装 qemu-kvm 6.2/TCG）；更新结果与边界 | 用户 2026-12-24 授权可选补强 | 验证资产与报告；生产代码零改动 | 待复审与用户验收 |
| V3 | 2026-12-24 | 同步 Tier 2 3/3 场景与 NEW-05 关闭说明 | 增量复审 NEW-06/07 | 文档同步 | 待用户验收 |
