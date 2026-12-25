# STAGE3-9_ANALYSIS_FAULT_INJECTION_VALIDATION.md — 真实故障注入验证可行性与评估

> Deliverable ID：`FI-01` · Stage ID：`stage3-9` · 版本：V2 · 日期：2026-12-24
> 类型：`ANALYSIS` · Status：`SUBMITTED`
> 目的：评估把现有「函数/接口级故障注入 + 子进程 SIGKILL」推进到「syscall 级 / 块设备级 / VM 级断电」验证的可行性、方案与证据边界；本评估不修改代码、不执行故障注入实验。

## 首屏摘要（面向人）

- **一句话结论**：本机**可以用 `strace` 做 syscall 级故障注入**（strace 5.18 已装，支持 `inject`），**可以用 `dmsetup` + loop 设备做 dm-flakey/dm-error 块设备级故障注入**（root、满权限、loop 0-7 可用、ext4）；**VM 级断电验证已具备条件**：已安装 `qemu-kvm 6.2`（`/usr/libexec/qemu-kvm`，无 `/dev/kvm`，使用 TCG），并用宿主内核 + 最小 Go initramfs 完成实验。
- **当前状态**：只读评估完成；未执行任何注入实验，未修改代码或配置。
- **需要你做什么**：确认是否进入实施（建议先做 Tier 1 syscall 注入与 Tier 2 dm-flakey 只读/写入错误实验；VM 级断电实验需你确认是否装 qemu 或提供独立 VM）。
- **关键要点**：
  1. 现有测试已覆盖：函数/字段级注入（`applyFn`、`saveSnapshotFn`、注入 WAL、`eng.now`）、**子进程 `SIGKILL`**（`engine/crash_helper_unix_test.go`，仅证明进程崩溃）、严格格式/损坏拒绝。
  2. 缺口：真实 syscall 返回错误（`fsync`/`write`/`rename`/`fdatasync`/`fallocate` 的 `EIO`/`ENOSPC`）、短写/部分写、块设备 I/O 错误/丢弃写、真实断电/掉电与硬件写缓存丢失（仍应为 `UNKNOWN`）。
  3. 三条递进路径：Tier 1 `strace -f -e inject=...`（最低成本、无特权要求）；Tier 2 loop + dm-flakey/dm-error（中等成本、需要 root，**仅限独立 loop 设备，不要碰宿主磁盘**）；Tier 3 VM 级断电（高成本，需额外环境）。
  4. 无论做到哪一级：**不能**把结果表述为真实断电/硬件缓存丢失的证明；仍保留 `UNKNOWN` 边界。

## 1. 现状（已有验证能力）

| 类别 | 现有证据 | 边界 |
|---|---|---|
| 函数/接口注入 | `engine/execution_test.go` 的 `applyFn`/`instrumentedWAL`；`engine/snapshot.go` 的 `saveSnapshotFn`；`engine/engine.go` 的 `eng.now` | 只证明特定调用路径的错误处理，不证明 syscall/落盘语义 |
| WAL 严格打开/损坏拒绝 | `wal/open_strict_test.go`、`wal/wal_test.go`（残尾不截断、旧格式拒绝、损坏拒绝） | 人工构造文件，不是真实 I/O 故障 |
| 进程崩溃恢复 | `engine/crash_helper_unix_test.go` 子进程 `SIGKILL` 后重开恢复 | **仅进程崩溃**；不是 OS 崩溃、掉电或缓存丢失 |
| Snapshot 原子保存 | 临时文件+fsync+rename+目录 fsync；失败清理测试 | 真实目录 fsync/掉电持久性未证明（`UNKNOWN`） |

## 2. 环境可行性（实测只读检查）

| 检查项 | 实测结果 | 结论 |
|---|---|---|
| 用户/权限 | uid=0；`CapEff=000000ffffffffff`（满权限） | 可挂载/创建 loop 与 device-mapper |
| 系统/内核 | TencentOS 3.2，Linux 5.4.241 x86_64（当前为虚拟机环境） | 支持 dm-flakey/dm-error/loop/ext4 |
| 工具 | `strace 5.18`（支持 `-e inject=...:error=...`）、`dmsetup`、`losetup`、`blockdev`、`mke2fs` | Tier 1/2 工具就绪 |
| loop 设备 | `/dev/loop0`～`loop7` 存在；`/sys/block` 可见 | Tier 2 可用（需独占空闲 loop 并清理） |
| 文件系统 | `/`、`/data` 均为 ext4（LVM `vg1-lv1`） | 实验须用独立 loop 文件，**禁止**在 `/`、`/data` 上做破坏性实验 |
| 虚拟化 | 无 `/dev/kvm`；有 `docker` 26.1.3；2026-12-24 已安装 `qemu-kvm 6.2`（`/usr/libexec/qemu-kvm`），宿主内核 `ext4`/`virtio_blk`/`virtio_pci` 为 builtin | Tier 3 可用 QEMU TCG + 宿主 vmlinuz + 最小 Go initramfs 执行 |
| Go | go1.24.13 | 可用 `go test`/`go build` 在注入环境下运行 |

## 3. 分层验证方案

### Tier 1 — syscall 级故障注入（`strace`，推荐先做）

- **方式**：对已编译二进制做黑盒 HTTP 流程 + `strace -f -e inject=<syscall>:error=<errno>[:when=N]`；或对 `go test` 特定测试做同样注入（注意 Go runtime 自身 syscall 噪声，优先针对二进制/限定 `when` 次数）。
- **建议注入点与场景**：
  1. `fsync`/`fdatasync` 返回 `EIO`：下单/撤单/管理命令在 WAL 落盘阶段失败 → 期望 fail-stop、不发布 Candidate、后续写拒绝、只读查询返回最后已发布快照；重启后从有效 WAL 前缀恢复。
  2. `write` 返回 `EIO` 或短写（`retval=k` 小于期望长度）：验证短写处理与残帧拒绝（`OpenStrict` 不截断残尾）。
  3. `rename` 返回 `EIO`/`EXDEV`：Snapshot 原子保存失败 → 旧 Snapshot 保留；启动恢复仍可加载旧 Snapshot + WAL 增量。
  4. `fsync`（目录）返回 `EIO`：Snapshot 保存返回错误且不误报成功，临时文件清理符合设计。
  5. `ENOSPC`：小容量 loop 文件系统上执行写入/fsync，验证错误向上传播与 fail-stop，不静默吞错。
- **优点**：成本低、可重复、无需特权改动；能真实走 Go 调用栈与 syscall 返回路径。
- **局限**：`strace` 在 syscall 入口/返回处注入错误，**不模拟**掉电/丢缓存/乱序落盘；对 `fsync` 成功后的持久性无证明；`strace` 会显著拖慢性能并可能影响并发时序（子进程注入需逐场景设计）。

### Tier 2 — 块设备级故障注入（`dmsetup` loop + dm-flakey/dm-error）

- **准备**：用临时文件 + `losetup` 分配空闲 loop 设备，`mke2fs` 建独立 ext4，挂载到临时目录，仅 `WAL_PATH` 指向该目录；实验后卸载并 `losetup -d` + 删除镜像（不触碰宿主 `/data`、`/`）。
- **目标设备**：`dm-flakey`（`error_writes`、`drop_writes`、`corrupt_bio`、按时间窗口 up/down）与 `dm-error`。
- **建议场景**：
  1. 写入阶段 `error_writes`：下单单条命令触发块 I/O 错误 → fail-stop + 重启恢复行为。
  2. `drop_writes` 后强制关闭再重启：丢失尾部写入，验证 `OpenStrict` 严格检测与拒绝（或按 WAL 语义证明可恢复前缀），不静默截断。
  3. `corrupt_bio` 注入单帧数据损坏：验证 CRC/严格 Codec 拒绝（`ErrCorruptWAL`/`ErrCorruptSnapshot`），不静默回退空状态。
  4. 临时 up/down 窗口模拟设备抖动：并发写入与 fail-stop 行为。
- **优点**：真实块设备 I/O 错误路径与内核 flush/失败语义；可覆盖目录元数据、部分写、丢弃写。
- **局限/风险**：需要 root 与设备映射操作，**有宿主风险**（必须白名单只操作独立 loop+dm 设备并清理）；仍不模拟掉电/写缓存丢失；dm-flakey 语义依赖内核版本，需逐项验证。

### Tier 3 — VM 级断电/崩溃（需额外环境）

- **前置条件**：安装 qemu（TCG，无 KVM 会慢）或使用独立云 VM；VM 内挂载独立磁盘，程序以 `WAL_PATH` 写入该盘。
- **方式**：在写入/fsync/snapshot 窗口强制关电（VM 强制 kill / hypervisor 断电）、`echo 1 > /proc/sysrq-trigger`（仅 VM 内）、冷启动后验证恢复；配合 `cache=none`/direct I/O 与关闭宿主缓存写出。可选 fio + fsstress 并发写做 checkpoint/崩溃循环。
- **仍不证明**：真实物理硬件电源丢失与磁盘写缓存丢失（除非有受控的硬件/虚拟化缓存故障模型）；因此**结论只能表述为「VM 强制断电/冷启动恢复」**，硬件语义继续 `UNKNOWN`。
- **成本**：需安装 qemu 或外部 VM、镜像构建与脚本，实验时间较长（TCG 更慢）；`/dev/kvm` 不存在。

## 4. 建议落地顺序与产出

1. **先做 Tier 1**：新增独立验证脚本/集成测试资产（需设计+授权，不改变生产逻辑），将场景 1-5 映射到 HTTP/命令级用例；报告记录命令、注入方式、崩溃前后状态、恢复结果与边界。
2. **再做 Tier 2（推荐）**：写可回滚的 dm-flakey 脚本（临时 loop + dm 设备 + cleanup trap），只操作独立设备；至少覆盖写入错误、drop_writes、corrupt_bio 三类。
3. **Tier 3 已实施（2026-12-24 用户授权补强）**：安装 `qemu-kvm`，使用 `/boot/vmlinuz-$(uname -r)` + 最小 Go PID 1 initramfs + virtio ext4 临时盘，运行 `scripts/fault/tier3_vm_powercut.sh`（`SIGKILL` QEMU 模拟 VM 强制断电）。仍不证明真实硬件断电/磁盘写缓存丢失，相关语义保持 `UNKNOWN`。
4. **T2-3 corrupt_bio_byte 参数格式已核实**：该 feature 的计数参数 `#feature args` 需包含 feature 名称本身（`5 corrupt_bio_byte <Nth_byte> <r|w> <value> <flags>`，`Nth_byte` 从 1 开始）；已据此实现 T2-3。
4. **文档同步**：结果回写 `STAGE3-9` 测试报告、`IMPLEMENTATION_STATUS.md` 与 `CHANGELOG.md`；保持「真实断电/硬件缓存丢失 `UNKNOWN`」不变。

## 5. 未决问题 / 风险

- 是否允许在宿主机（当前满权限 VM）上操作 loop/dm 设备（需限定临时文件、清理、失败恢复步骤）。
- 是否安装 qemu（无 KVM，仅 TCG）或使用外部 VM 做 Tier 3。
- 验证资产放哪里：建议独立脚本 + 集成测试（新增文件需单独设计与授权，不影响现有单测与生产代码）。
- `strace` 对 Go 多线程程序注入时序会改变调度，场景需以确定性控制（先空载/单请求）并记录限制。

## 6. 结论

- **可行且推荐**：Tier 1（syscall 注入）与 Tier 2（loop + dm-flakey）在本机具备工具与权限条件，能以较低成本补强当前仅函数级注入+SIGKILL 的验证缺口。
- **Tier 3 已实施（2026-12-24）**：已安装 `qemu-kvm 6.2` 并用 TCG + 宿主内建 `ext4`/`virtio_blk`/`virtio_pci` 完成 QEMU `SIGKILL` 强制断电实验；仍不证明真实物理断电/硬件写缓存丢失（保持 `UNKNOWN`）。
- 下一步建议：先取得你对 Tier 1/2 实施范围、loop/dm 操作与是否使用 strace 的确认，再进入设计与实施。

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 新建故障注入可行性与验证评估 | 用户 2026-12-24 选择「故障注入验证评估」 | 只读评估文档，无代码改动 | 待用户确认实施范围 |

| V2 | 2026-12-24 | 补充 T2-3 `corrupt_bio_byte` 参数格式结论（计数含 feature 名 =5）与 Tier 3 已安装 qemu-kvm/TCG 并实施的记录；更新环境表与建议落地顺序 | 用户 2026-12-24 授权可选补强（corrupt_bio_byte、断言收紧、Tier 3、NEW-05） | 评估文档结论与边界；未改代码 | 待复审与用户验收 |
