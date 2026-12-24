# STAGE3-9_TEST_REPORT_FAULT_INJECTION.md — 故障注入验证测试报告（FI-03）

> Deliverable ID：`FI-03` · Stage ID：`stage3-9` · 版本：V3 · 日期：2026-12-24
> 类型：`TEST_REPORT` · Status：`SUBMITTED`

## 首屏摘要（面向人）

- **一句话结论**：Tier 1（4 场景）、Tier 2（3 场景，含 T2-3 `corrupt_bio_byte`）与 Tier 3（QEMU TCG VM 强制断电，2 场景）全部按预期通过；验证了 strace 注入的 syscall 返回错误（EIO）与块设备写错误/丢写下 fail-stop、快照原子性与严格恢复行为，同时如实记录了两项证明边界：fsync EIO 后重启可能重放已写入的完整帧；drop_writes 下已返回成功的写入可能静默丢失（干净前缀）。
- **当前状态**：Tier 1/Tier 2 已实际执行 PASS；未提交。
- **需要你做什么**：查看证据与边界；确认复审/验收。
- **关键要点**：
  1. T1-1 fsync EIO：fail-stop、不发布、后续写拒绝；重启恢复见 1 条订单（完整帧已被写入），属于合法前缀，不构成数据损坏。
  2. T1-2/3/4：Snapshot 临时文件 fsync EIO（无文件残留）、目录 fsync EIO（报告可见性不确定）、rename EIO（旧快照字节不变，恢复用旧快照+WAL）。
  3. T2-1 error_writes：fail-stop；恢复时严格打开拒绝尾部零字节（`unsupported WAL format ... invalid magic`），fail-closed 不静默回退。
  4. T2-2 drop_writes：写入路径返回成功（orders=2, lastApplied=13），卸载重挂后恢复为旧前缀（orders=0, lastApplied=11），演示设备层丢写不可被 fsync 保护；不是应用 bug，真实硬件缓存丢失仍 `UNKNOWN`。
  5. T2-3 `corrupt_bio_byte`：已核实参数计数（含 feature 名=5）并注入写方向字节翻转，写路径返回成功、重启严格打开检测 CRC mismatch（`corrupt WAL`）拒绝。
  6. Tier 3 QEMU TCG VM 强制断电（`SIGKILL` QEMU，`cache=writeback`）：已确认提交（COMMIT）全部持久、恢复后可继续写并再次断电仍持久；首个提交窗口断电恢复为合法前缀 0/1 条订单；真实物理断电/硬件缓存丢失仍 `UNKNOWN`。
- **未决问题 / 风险**：Tier 2 依赖 root 与内核 dm-flakey 语义；strace 注入索引按线程计数，脚本通过“setup 与目标动作分进程”规避多线程歧义。

## 环境

- 仓库：`/data/workspace/crypt-exchange`（分支 `stage3-design`，补强基线提交 `0464cfb` + 未提交补强工作区）
- 系统：`Linux 5.4.241-1-tlinux4-0017.12 x86_64`（TencentOS Server 3.2，当前为虚拟机）
- 工具：`go1.24.13`、`strace 5.18`、`dmsetup 1.02.181`（driver 4.41.0；flakey v1.5.0 可用）、`losetup`、`mkfs.ext4`
- 命令：`./scripts/fault/tier1_syscall_faults.sh`、`./scripts/fault/tier2_dm_flakey.sh`、`./scripts/fault/tier3_vm_powercut.sh`（均退出码 0）

## Tier 1 场景与结果（strace 注入）

| 场景 | 注入 | 实际结果 | 判定 |
|---|---|---|---|
| T1-1 WAL append fsync EIO | `strace -f -e trace=fsync -e inject=fsync:error=EIO:when=1`（setup 后独立进程执行 `order`） | `action_err=engine fail-stop: internal state error: wal append/fsync: wal: fsync failed: sync .../wal.log: input/output error`；后续写同错；`orders_after=0`、`lastApplied=11`；重启 `recover`：`open_err=""`、`orders_before=1`、`lastApplied=12` | PASS（fail-stop；重启恢复合法前缀 1） |
| T1-2 Snapshot 临时文件 fsync EIO | `fsync:error=EIO:when=1`（`snapshot-only`） | `action_err=engine: save snapshot: ledger snapshot: sync temp: ... input/output error`；无 `wal.log.snapshot`；无临时文件残留 | PASS |
| T1-3 Snapshot 目录 fsync EIO | `fsync:error=EIO:when=2` | `action_err=... directory sync failed; persisted snapshot visibility uncertain: ... fsync dir: ... input/output error`；`snapshot_saved=false`；snapshot 文件存在 | PASS（如实返回不确定） |
| T1-4 Snapshot rename EIO | `renameat:error=EIO` | `action_err=... rename: ... input/output error`；旧 snapshot SHA-256 不变；`recover` 加载旧 snapshot+WAL 成功（orders=2） | PASS |

脚本断言共 12 项全部 `PASS:`，结束输出 `Tier 1: ALL PASS`。

## Tier 2 场景与结果（loop + dm-flakey + ext4）

环境准备：脚本在 `/tmp/fi-t2-*` 创建 128MiB 镜像、空闲 loop 设备、dm-flakey 设备（`0 262144 flakey $LOOP 0 1000 0` 正常），`mkfs.ext4` 后挂载，WAL 位于挂载内 `data/wal.log`。

| 场景 | dm-flakey 表 | 实际结果 | 判定 |
|---|---|---|---|
| T2-1 error_writes | `0 262144 flakey $LOOP 0 0 1000 1 error_writes`（down 期间写失败） | 下单 `action_err=... fail-stop ... fsync failed: ... input/output error`；后续写同错；`orders_after=0`、`lastApplied=11`；恢复表为正常并重挂后 `recover`：`open_err=engine: open WAL: wal: unsupported WAL format: offset 15068: wal: invalid magic: "\x00\x00\x00\x00"`（严格打开拒绝，无静默回退/截断） | PASS（fail-stop + fail-closed） |
| T2-2 drop_writes | `0 262144 flakey $LOOP 0 0 1000 1 drop_writes`（down 期间写丢弃） | `order` 返回成功：`action_err=""`、`orders_after=2`、`lastApplied=13`；在 drop 状态下卸载，恢复表正常并重挂后 `recover`：`open_err=""`、`orders_before=0`、`lastApplied=11`（已确认写入静默丢失，回到干净旧前缀） | PASS（观测结果符合丢写语义；非应用缺陷） |
| T2-3 corrupt_bio_byte | `0 262144 flakey $LOOP 0 0 1000 5 corrupt_bio_byte 2781 w 255 0` | 写路径返回成功（`orders_after=2`）；恢复表正常并重挂后 `recover`：`open_err=engine: open WAL: wal: corrupt WAL: wal: crc32 mismatch: offset 17374 walSeq 13 got 0xc2c1160b want 0x6385bd82`（严格打开拒绝，无静默回退；got/want 十六进制值随注入字节与 CRC 计算变化，为本次示例值，不变量为 `corrupt WAL` + `crc32 mismatch` + offset/walSeq） | PASS（fail-closed CRC 检测） |

脚本断言全部 `PASS:`（T2-1/T2-2/T2-3），结束输出 `Tier 2: ALL PASS`。执行后清理检查：`dmsetup ls` 仅 `vg1-lv1`；`losetup -a` 空；无 `fi-t2` 挂载或目录残留。

## Tier 3 场景与结果（QEMU TCG VM 强制断电）

环境准备：`qemu-kvm 6.2`（`/usr/libexec/qemu-kvm`，QEMU TCG，无 `/dev/kvm`），宿主内核 `/boot/vmlinuz-5.4.241-1-tlinux4-0017.12`（`ext4`/`virtio_blk`/`virtio_pci` builtin），最小静态 Go initramfs（`scripts/fault/vminit/main.go`），128MiB virtio 盘（ext4，`cache=writeback`）。VM 运行模式 `work` 启动后 bootstrap 11 条记录并逐条提交限价单，串口输出 `BEGIN n` / `COMMIT n orders=.. lastSeq=..`；`recover` 模式恢复并继续提交一条订单输出 `RECOVER` / `CONTINUE_OK`。断电方式：宿主对 QEMU 进程执行 `SIGKILL` 后冷启动新 VM。

| 场景 | 断电点 | 实际结果 | 判定 |
|---|---|---|---|
| T3-1 已确认提交后的 VM 强制断电 | 等待 `COMMIT 5` 后立即 `SIGKILL` QEMU | 断电前 `ack=5 (max BEGIN=6)`；恢复 VM：`RECOVER open_err="" orders=5 lastSeq=16`；恢复后写：`CONTINUE_OK=1 orders=6 lastSeq=17`；再次断电冷启动：`RECOVER open_err="" orders=6 lastSeq=17` | PASS（已确认提交全部保留；恢复后可写并持久；合法前缀） |
| T3-2 首个提交窗口断电 | 等待 `BEGIN 1` 后立即 `SIGKILL` QEMU | 恢复 VM：`RECOVER open_err="" orders=0 lastSeq=11` | PASS（合法前缀 0/1；无损坏） |

Tier 3 脚本退出码 0，输出 `Tier 3: ALL PASS`；结束后 `pgrep -af '^/usr/libexec/qemu-kvm'` 无残留，无 `/tmp/fi-t3-*` 残留。

> 边界说明：Tier 3 使用 QEMU 进程 `SIGKILL` + `cache=writeback` 模拟 VM 强制断电，宿主页缓存仍在，**不证明**物理电源丢失、硬件写缓存丢失或真实内核崩溃；这些语义继续保持 `UNKNOWN`。

## 结论与证明边界

- **已验证**：strace 注入的 syscall 返回错误（EIO，`fsync`/`renameat`）与块设备写错误/丢放/损坏下，应用的 fail-stop、原子快照保存（临时清理/旧快照保留/目录同步不确定上报）、严格打开拒绝损坏或非预期尾部（fail-closed）、以及从旧快照+WAL 恢复的实际行为。
- **未证明（保持 UNKNOWN）**：真实物理断电、硬件写缓存丢失、OS 崩溃、真实 syscall 故障注入下的所有时序分支（strace 注入只覆盖被选中调用的错误返回）。
- **重要观察**：
  1. `fsync` 返回 `EIO` 时，已通过 `write` 进入页缓存/磁盘的完整帧在重启后仍可能被重放（T1-1 重启 orders=1）；这是可恢复前缀语义，不是静默损坏。
  2. `drop_writes` 下 `fsync` 可以返回成功但数据丢失（T2-2）；说明需要底层受控持久化设备/VM 断电实验才能推进证明，当前仍需将硬件持久性保持 `UNKNOWN`。

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 新建故障注入测试报告（Tier 1/Tier 2 实际执行结果、边界与清理核对） | 用户 2026-12-24 确认实施 Tier 1/Tier 2 验证 | 验证证据与证明边界 | 待独立复审与用户验收 |
| V2 | 2026-12-24 | 按独立复审 NEW-03/NEW-02 收窄措辞：区分「strace 注入的 syscall 返回错误」与真实 syscall 故障；`corrupt_bio_byte` 归因改为参数解析失败（待核实格式） | 独立复审 CONDITIONAL PASS（0 BLOCKING，5 NON-BLOCKING） | 本文档表述 | 待用户验收 |
| V3 | 2026-12-24 | 补强 T2-3 实际结果、Tier 3 场景与结果（T3-1/T3-2）、边界说明；Tier 2 断言收紧说明；文档状态 V3 | 用户 2026-12-24 授权可选补强（corrupt_bio_byte、断言收紧、Tier 3、NEW-05） | 测试报告证据与边界 | 待复审与用户验收 |
| V4 | 2026-12-24 | 同步首屏场景数（Tier 2 3 场景 + Tier 3 2 场景）、基线提交说明、命令清单与「strace 注入的 syscall 返回错误」措辞；T2-3 十六进制值标注为示例值 | 增量复审 NEW-03/06/07 | 文档同步 | 待用户验收 |
