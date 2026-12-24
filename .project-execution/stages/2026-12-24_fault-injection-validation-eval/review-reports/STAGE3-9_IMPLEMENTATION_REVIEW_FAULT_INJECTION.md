# STAGE3-9_IMPLEMENTATION_REVIEW_FAULT_INJECTION.md — Stage 3.9 故障注入验证独立实施审查报告

> **文档性质：INDEPENDENT IMPLEMENTATION REVIEW（独立只读审查）**
>
> - **Task**：Stage 3.9 故障注入验证（Tier 1 syscall 注入、Tier 2 loop+dm-flakey）独立复审（未参与本次实施与测试）。
> - **独立审查主体 / 方式**：独立 Reviewer agent 编写。该 agent **未参与** Stage 3.9 的分析/实施/测试，也未参与前序故障注入相关实现；以只读方式核对代码、脚本、文档与 Git 状态，并独立实际重跑 Tier 1 与 Tier 2 脚本；**仅创建本报告文件**，未修改任何其他仓库文件，未执行任何 Git 写操作。
> - **审查对象**（当前工作区未提交）：
>   - 验证资产：`scripts/fault/harness/main.go`、`scripts/fault/tier1_syscall_faults.sh`、`scripts/fault/tier2_dm_flakey.sh`
>   - 阶段文档：`.project-execution/stages/2026-12-24_fault-injection-validation-eval/` 下 `MANIFEST.md`、`analysis/STAGE3-9_ANALYSIS_FAULT_INJECTION_VALIDATION.md`、`implementation-reports/STAGE3-9_IMPLEMENTATION_REPORT_FAULT_INJECTION.md`、`test-reports/STAGE3-9_TEST_REPORT_FAULT_INJECTION.md`
>   - 随附改动：`.project-execution/project-management/STAGES.md`、`CHANGELOG.md`
> - **审查日期**：2026-12-24（环境时钟 `2026-12-24T10:33:41Z`）。
> - **版本**：V2（2026-12-24 增量复审，见文末「## 增量复审（补强：T2-3 与 Tier 3）」；V1 首次审查内容完整保留）。
> - **范围与限制**：实际重跑了两个验证脚本（Tier 1 安全；Tier 2 以 root 操作脚本自建临时 loop/dm 设备，已确认清理）；另以隔离临时 loop/dm 做只读小实验核对 `corrupt_bio_byte` 报错原因；未修改生产代码/测试/既有报告/台账；未执行 Commit/Push/Reset/Checkout/Stash/Clean 等 Git 写操作。V2 增量复审实际重跑 Tier 1/Tier 2/Tier 3 三个脚本（环境时钟 `2026-12-24T10:50:17Z`～`10:50:40Z`），仅原地追加本报告，未执行任何 Git 写操作。

---

## 首屏摘要（面向人）

- **一句话结论**：Tier 1（4 场景/12 断言）与 Tier 2（2 场景/6 断言）实测结果与报告描述**完全一致**，关键观察（T1-1 重启 `orders_before=1`、T2-1 严格打开拒绝、T2-2 `drop_writes` 丢失已确认写入、T2-3 `corrupt_bio_byte` 标 `NOT COVERED`）均复现；证明边界诚实、生产代码零改动、执行后无环境残留。结论：**`CONDITIONAL PASS`**（核心验证结论 PASS；0 BLOCKING，发现 1 项应在提交/复用前修复的 Tier 2 清理 trap 路径缺陷，以及 4 项 NON-BLOCKING 文档/措辞/断言严谨性问题）。
- **状态**：`CONDITIONAL PASS`（条件见 §6；不构成用户验收，不授权 Commit/Push）。
- **用户需要做什么**：知悉结论与问题；决定是否要求修复 NEW-01（Tier 2 trap 清理路径）及 NEW-02～05；是否 Commit/Push 由你另行授权。
- **关键要点**：
  1. 实际重跑 `./scripts/fault/tier1_syscall_faults.sh`：退出码 0，`PASS` 断言 12 项，`Tier 1: ALL PASS`；T1-1 恢复 JSON 为 `orders_before=1, orders_after=1, last_applied=12, open_err=""`，与测试报告 T1-1 描述一致。
  2. 实际重跑 `./scripts/fault/tier2_dm_flakey.sh`：退出码 0，`PASS` 断言 6 项，`Tier 2: ALL PASS`；T2-1 恢复为 `open_err="engine: open WAL: wal: unsupported WAL format: offset 15068: wal: invalid magic: \"\\x00\\x00\\x00\\x00\""`；T2-2 下单返回 `action_err=""、orders_after=2、last_applied=13`，重挂后恢复 `orders_before=0、last_applied=11`。执行前后 `dmsetup ls` 仅宿主原有 `vg1-lv1`、`losetup -a` 空、无 `fi-t` 挂载与 `/tmp/fi-t*` 残留。
  3. **主要风险（NON-BLOCKING 但建议提交前修复，NEW-01）**：`tier2_dm_flakey.sh` 的 `cleanup()` trap 卸载的是未使用的 `$MNT`（`$WORK/mnt`），而 `setup_env()` 实际挂载在 `$WORK/env/mnt`（`tier2_dm_flakey.sh:12,15,19,62,69,75`）。正常路径由 `teardown_env()` 正确卸载，实测无残留；但异常退出（如挂载后 `set_table` 失败触发 `set -e`）时 trap 无法卸载实际挂载点，可能导致 dm/loop 清理失败与残余。
  4. 证明边界：文档未将 strace 注入或 dm-flakey 注入表述为真实断电/硬件写缓存丢失；真实物理断电、硬件写缓存丢失、OS 崩溃、真实 syscall 故障时序保持 `UNKNOWN`，T2-3 保持 `NOT COVERED`。仅测试报告首屏“已验证”措辞出现“真实 syscall 错误”（NEW-03，建议改为“strace 注入的 syscall 返回错误”）。
  5. 规范与范围：生产代码与既有测试零改动（`git diff --name-only -- '*.go' ':!*_test.go'` 与 `*_test.go` 均空）；`go vet ./...`、`go test ./... -count=1` 通过；`MANIFEST.md` 首屏/变更记录/文件命名基本合规，但 FI-02/FI-03 产物详情缺少 4 个 V2 元数据字段、哈希表未登记同阶段台账改动（NEW-04）。

---

## 1. 独立性声明

- 本次审查由未参与 Stage 3.9 故障注入评估、实施、测试与报告编写的独立 Reviewer agent 完成。
- 全部结论基于只读核对仓库文件/Git 状态，以及独立重跑验证脚本与隔离实验的实际命令输出；未以实施/测试报告自述作为证据。
- 未修改任何被审查脚本、文档、生产代码或既有测试；唯一写入为创建本报告文件（及其 `review-reports/` 目录）；未执行任何 Git 写操作。
- 重跑 Tier 1/Tier 2 产生的临时编译产物、`/tmp/fi-t1-*`、`/tmp/fi-t2-*` 均由脚本清理；审查者的 `corrupt_bio_byte` 隔离实验使用 `/tmp/fi-review-*` 并在 trap 中清理；结束时已复核无残留（见 §3 命令 #11、§4.5）。

---

## 2. 输入编号与 SHA-256

| 编号 | 输入文件 / 对象 | 独立核实 SHA-256 / 值 |
|---|---|---|
| IN-01 | `scripts/fault/harness/main.go` | `b0953a108cdb6b142804c45fa169eadfff220eda90f08f186982a8d895081850` |
| IN-02 | `scripts/fault/tier1_syscall_faults.sh` | `c089d93ccceb87350c29de583031f7901c51c0bae5bfb123c8176319582061d3` |
| IN-03 | `scripts/fault/tier2_dm_flakey.sh` | `76cfc528e3e0d77e86f41eb3cd8db521b0817d90a930e8f686206a8df7209eac` |
| IN-04 | `.project-execution/stages/2026-12-24_fault-injection-validation-eval/MANIFEST.md` | `98276403b1775091525ee0f2b2e2cebda5e5c377e3bfa9a7f7cc04b8873dc107` |
| IN-05 | `.project-execution/stages/2026-12-24_fault-injection-validation-eval/analysis/STAGE3-9_ANALYSIS_FAULT_INJECTION_VALIDATION.md`（FI-01） | `75c1470410a05cb2966685ac2e3d19a1772b512a86d7f55583cd3012d73d005c` |
| IN-06 | `.project-execution/stages/2026-12-24_fault-injection-validation-eval/implementation-reports/STAGE3-9_IMPLEMENTATION_REPORT_FAULT_INJECTION.md`（FI-02） | `535f33fe477158ae09dad7ca20804291b54b260651c63e56d6116ce42dd6bdbe` |
| IN-07 | `.project-execution/stages/2026-12-24_fault-injection-validation-eval/test-reports/STAGE3-9_TEST_REPORT_FAULT_INJECTION.md`（FI-03） | `7e3b64951bd28d21c3f89daa59c950c759e266ba37c7160ae49d991be6db4ca7` |
| IN-08 | `.project-execution/project-management/STAGES.md` | `72ddd31d39429e7efde7647d00c9e7dbd21e88c5f5a6719e0060127d573e0416` |
| IN-09 | `CHANGELOG.md` | `cdc6a89ae76db7149860b3024157838c2686080d76170f6452ee05061ef9c17f` |
| IN-10 | 分支 / HEAD | `stage3-design` / `bb5113b62f99f7100102f01bf09ee13b2f0ef31b` |

> IN-01～IN-03 的 SHA-256 与 `MANIFEST.md:103-105`「验证资产哈希（2026-12-24）」表逐项一致。
> 审查前工作区（`git status --short --untracked-files=all`）：`M STAGES.md`、`M CHANGELOG.md`，外加 `??` 的 `scripts/fault/` 3 个文件与 Stage 3.9 阶段文件；无已暂存改动。

---

## 3. 实际执行的命令与结果摘要

| # | 命令（均在 `/data/workspace/crypt-exchange`，除特别说明） | 退出码 | 实际结果 |
|---|---|---|---|
| 1 | `git status --short --untracked-files=all` | 0 | 仅 2 个 `M`（`STAGES.md`、`CHANGELOG.md`）+ Stage 3.9 与 `scripts/fault/` 未跟踪文件；无其他改动 |
| 2 | `git diff --name-only -- '*.go' ':!*_test.go'`；`git diff --name-only -- '*_test.go'` | 0 | 均无输出（生产代码、既有测试零改动） |
| 3 | `sha256sum` 上述 9 个输入文件 | 0 | 与 §2 表一致；验证资产哈希与 MANIFEST 表一致 |
| 4 | `./scripts/fault/tier1_syscall_faults.sh` | 0 | **实际重跑**。输出 12 条 `PASS:`，结尾 `Tier 1: ALL PASS`；T1-1 recover：`{"orders_before":1,"orders_after":1,"last_applied":12,"open_err":"",...}`；T1-2/T1-3/T1-4 对应断言均 PASS |
| 5 | `dmsetup ls; losetup -a; mount \| grep fi-t`（Tier 2 前） | 0 | `dmsetup ls` 仅 `vg1-lv1 (251:0)`；`losetup -a` 空；无 `fi-t` 挂载 |
| 6 | `./scripts/fault/tier2_dm_flakey.sh`（root） | 0 | **实际重跑**。输出 6 条 `PASS:`，结尾 `Tier 2: ALL PASS`；T2-1 recover：`orders_before=0, orders_after=0, last_applied=0, open_err="engine: open WAL: wal: unsupported WAL format: offset 15068: wal: invalid magic: \"\\x00\\x00\\x00\\x00\""`；T2-2 order：`action_err="", orders_after=2, last_applied=13`；T2-2 recover：`open_err="", orders_before=0, last_applied=11` |
| 7 | `dmsetup ls; losetup -a; mount \| grep fi-t; ls -d /tmp/fi-t*`（Tier 2 后） | 0 | 仅 `vg1-lv1 (251:0)`；`losetup -a` 空；无 `fi-t` 挂载；`/tmp/fi-t*` 不存在（清理有效） |
| 8 | `go vet ./...`；`go test ./... -count=1` | 0 / 0 | `vet` 无输出；所有包 PASS（root/domain/engine/ledger/matching/wal；新增 `scripts/fault/harness` 报 `[no test files]`） |
| 9 | `dmesg \| grep -iE 'flakey\|corrupt_bio'`（只读） | 0 | 存在多条 `device-mapper: table: 251:1: flakey: Feature corrupt_bio_byte requires parameters`（与实现/测试报告所述报错一致）；另有 T2-1 期间隔离 `dm-1` 的 `Buffer I/O error`（预期注入结果） |
| 10 | `strings dm-flakey.ko`（解压后只读检查，临时文件已删）与隔离 `/tmp/fi-review-*` loop/dm 上尝试 `corrupt_bio_byte` 表（`... 1 corrupt_bio_byte` 及带 `100 w 1 0`、`100 r 1 0`、5/6 参数变体），trap 清理 | 0 | 模块字符串包含 `corrupt_bio_byte %u %c %u %u`、`Invalid corrupt bio direction (r or w)`、`Invalid corrupt value... (0-255)`、`Invalid corrupt bio flags mask` 等；所有尝试仍报 `Invalid argument` 且 dmesg 为 `Feature corrupt_bio_byte requires parameters`；实验设备已清理（见 #11） |
| 11 | 结束时环境残留核对：`dmsetup ls; losetup -a; mount \| grep fi-t; ls -d /tmp/fi-t* /tmp/fi-review-*` | 0 | 仅 `vg1-lv1 (251:0)`；`losetup -a` 空；无 `fi-t` 挂载；无 `/tmp/fi-t*`、`/tmp/fi-review-*` 残留 |

**未执行/未声称**：未执行 Tier 3 VM 断电实验；真实物理断电、硬件写缓存丢失、OS 崩溃语义保持 `UNKNOWN`；未修改任何被审查文件；未执行任何 Git 写操作。

---

## 4. 逐项核验表

### 4.1 文档与实测一致性

| 核验项 | 结论 | 独立核实证据 |
|---|---|---|
| Tier 1 4 场景结果 | **一致** | 实跑命令 #4：12 项断言全 PASS、退出 0、`Tier 1: ALL PASS`；与测试报告 `:30-35` 和实现报告 `:36`「4/4 场景 PASS（12 项断言）」一致 |
| T1-1 重启 `orders=1` | **一致** | 实跑 recover JSON：`orders_before=1, orders_after=1, last_applied=12`；测试报告 `:30` 描述完全一致；脚本断言允许 `(0,1)`（`tier1_syscall_faults.sh:50`），本次实际值为 1 |
| T1-2/T1-3/T1-4 | **一致** | 实跑断言逐项 PASS：T1-2 无 snapshot/无临时残留；T1-3 `snapshot_saved=false` 且报 `directory sync failed ... uncertain`、snapshot 文件存在；T1-4 rename EIO、旧 snapshot 字节不变、恢复 orders=2；与测试报告 `:31-33` 一致 |
| Tier 2 2 场景结果 | **一致** | 实跑命令 #6：6 项断言全 PASS、退出 0、`Tier 2: ALL PASS`；与测试报告 `:47` 一致 |
| T2-1 严格打开拒绝 | **一致** | 实跑 recover 输出 `open_err="engine: open WAL: wal: unsupported WAL format: offset 15068: wal: invalid magic: \"\\x00\\x00\\x00\\x00\""`，与测试报告 `:43` 完全一致；未静默回退/截断 |
| T2-2 `drop_writes` 丢失 acknowledged 写入 | **一致** | 实跑 order：`action_err="", orders_after=2, last_applied=13`；重挂后 recover：`open_err="", orders_before=0, last_applied=11`；与测试报告 `:44` 一致（写入路径返回成功、设备层丢写回到旧前缀） |
| T2-3 `corrupt_bio_byte` NOT COVERED | **标注正确** | 测试报告 `:45`、实现报告 `:42`、MANIFEST `:6,96` 均标 `NOT COVERED`，未冒充 PASS；但原因表述与可复现性存在 NON-BLOCKING 问题（见 NEW-02）：T2-3 未写入脚本、无留存日志，且 dmesg/模块字符串显示内核识别该 feature 并提示 `requires parameters`，不能据此断言“内核不支持” |
| 验证资产哈希 | **一致** | 命令 #3：3 个文件 SHA-256 与 MANIFEST `:103-105` 完全一致 |

### 4.2 安全性与清理

| 核验项 | 结论 | 独立核实证据 |
|---|---|---|
| 仅操作独立临时 loop/dm 设备 | **合规** | `tier2_dm_flakey.sh:8-15,61-71` 在 `/tmp/fi-t2-*` 创建 128MiB 镜像、`losetup -f --show` 选空闲 loop、创建独立 dm `fi-t2-$$`、仅挂载 `$WORK/env/mnt`；不触碰 `/`、`/data` 或宿主已有 `vg1-lv1` |
| 正常路径卸载/移除/detach | **合规** | `teardown_env()`（`:73-82`）按 `umount → dmsetup suspend/remove → losetup -d → rm` 清理；实跑命令 #7 与结束核对命令 #11 均确认无 dm/loop/mount/tmp 残留 |
| 脚本失败时 trap 有效性 | **存在缺陷（NEW-01）** | `cleanup()`（`:17-25`）卸载的是 `$MNT`（`:12` 定义为 `$WORK/mnt`，实际从未挂载），而 `setup_env()` 挂载点为 `$WORK/env/mnt`（`:62,69`）。若在挂载后、`teardown_env()` 前因 `set -e` 异常退出（如 `set_table` 失败），trap 无法卸载真实挂载点，后续 `dmsetup remove`/`losetup -d` 可能失败且 `rm -rf "$WORK"` 会遍历挂载目录。属隔离设备范围内的健壮性/残留风险，不影响宿主已有文件系统，正常路径未触发 |
| 宿主影响风险 | **低** | 脚本只使用自建 loop/dm；未发现对宿主 `/`、`/data`、既有 LVM 的写操作；唯一需修复的是上述失败路径 trap（NEW-01） |

### 4.3 证明边界诚实性

| 核验项 | 结论 | 独立核实证据 |
|---|---|---|
| 不将注入表述为真实断电/硬件缓存丢失 | **总体诚实** | FI-01 `:16,51,63,69` 明确 strace 注入不模拟掉电/缓存丢失、dm-flakey 仍不模拟掉电；FI-02 `:15,43`；FI-03 `:15,51-55` 将真实物理断电/硬件写缓存丢失/OS 崩溃列为“未证明（保持 UNKNOWN）”；未发现冒充 |
| `UNKNOWN` / `NOT COVERED` 标注 | **正确** | 真实断电/硬件缓存丢失/OS 崩溃/真实 syscall 故障时序均为 `UNKNOWN`；T2-3 为 `NOT COVERED`；T2-2 明确说明“写入成功但丢写不是应用 bug，硬件持久性仍 UNKNOWN” |
| strace 措辞精确性 | **小瑕疵（NEW-03）** | FI-03 `:8`「验证了真实 syscall 错误…」措辞易被读作真实内核 syscall 故障，但 `:52` 已正确限定“strace 注入只覆盖被选中调用的错误返回”；建议首屏改为“strace 注入的 syscall 返回错误（EIO）”，以符合 AGENTS.md §8「模拟错误不能冒充真实 syscall/OS 故障」 |

### 4.4 范围与规范

| 核验项 | 结论 | 独立核实证据 |
|---|---|---|
| 生产代码零改动 | **合规** | 命令 #2：`git diff --name-only -- '*.go' ':!*_test.go'` 无输出；新增仅为 `scripts/fault/` 验证资产 |
| 既有测试语义未改变 | **合规** | 命令 #2：`git diff --name-only -- '*_test.go'` 无输出；未新增/修改/删除测试；`go test ./... -count=1` 全 PASS、`go vet ./...` 通过 |
| 验证资产作用与文档相符 | **基本一致** | `harness/main.go` 提供 `setup/order/place/snapshot-only/snapshot/recover` 驱动与 JSON 摘要；`tier1_syscall_faults.sh` 4 场景；`tier2_dm_flakey.sh` 2 场景（T2-3 未落脚本，见 NEW-02） |
| MANIFEST 首屏摘要/变更记录/文件命名 | **基本合规** | 阶段目录 `2026-12-24_fault-injection-validation-eval` 符合 `YYYY-MM-DD_<topic-slug>`；三份文档命名 `STAGE3-9_<TYPE>_FAULT_INJECTION.md` 与既有 `STAGE3-8_..._MINOR_REMEDIATION.md` 风格一致；MANIFEST 有首屏摘要、V1/V2 变更记录、FI-01～03 登记 |
| MANIFEST V2 字段 / 哈希完整性 | **存在缺失（NEW-04）** | FI-01 详情字段齐全（`:32-55`），但 FI-02（`:57-76`）与 FI-03（`:78-97`）缺少 `Supersedes`、`Superseded By`、`Created At`、`Updated At`；哈希表仅列 3 个验证资产，未列同阶段修改的 `STAGES.md`/`CHANGELOG.md` 及阶段文档；`IMPLEMENTATION_STATUS.md` 未记录 Stage 3.9 实施结果（FI-01 §4.4 建议项尚未回写，可能待验收；属观察项） |
| 其他文档小瑕疵 | **观察** | `STAGES.md` 首屏“一句话结论”写 13 个目录，但下一行“当前状态：11 个阶段目录”未同步（历史遗留行，非本次新增改动）；`STAGES.md:33` 阶段状态与阶段文档一致（待复审与验收） |

### 4.5 环境残留核对

| 检查项 | 独立核实结果 |
|---|---|
| `dmsetup ls` | 仅 `vg1-lv1 (251:0)`（宿主原有），无 `fi-t2-*`/`fi-rev-*` 残留 |
| `losetup -a` | 空 |
| `mount \| grep fi-t` | 无输出（无 `fi-t2-*` 挂载） |
| `/tmp/fi-t*`、`/tmp/fi-review-*` | 均不存在（脚本清理与审查者隔离实验清理均生效） |

---

## 5. 问题分级

### BLOCKING

无（0 项）。

### NON-BLOCKING

#### NEW-01（NON-BLOCKING，安全/清理健壮性）：`tier2_dm_flakey.sh` 的 `cleanup()` trap 卸载路径错误
- **证据**：`scripts/fault/tier2_dm_flakey.sh:12` 定义 `MNT="$WORK/mnt"`，`:15` 创建；`:17-25` 的 `cleanup()` 在 `:19` 执行 `umount "$MNT"`。但 `setup_env()` 实际在 `:62` 创建 `$WORK/env/mnt`、`:69` 挂载到 `$WORK/env/mnt`；正确卸载发生在 `teardown_env()`（`:75`）。`cleanup()` 中 `$MNT` 指向的目录从未被挂载。
- **影响**：正常路径已由 `teardown_env()` 清理，实测无残留；但脚本启用 `set -euo pipefail`，若在挂载后、`teardown_env()` 前异常退出（如 `set_table()` 中 `dmsetup reload` 失败），EXIT trap 不会卸载 `$WORK/env/mnt`，随后 `dmsetup remove`/`losetup -d` 可能因设备忙失败，`rm -rf "$WORK"` 会进入仍挂载的目录树，可能留下挂载/dm/loop 残留。虽仅涉及自建临时设备、不影响宿主 `/` 与 `/data`，但属于 root 级设备脚本失败清理缺陷。
- **建议**：将 `cleanup()` 改为卸载 `$WORK/env/mnt`（并保留 `umount -l` 回退），或让 trap 直接调用 `teardown_env` 的安全版；删除未使用的 `$MNT` 变量；修复后可在注明的授权范围内复测失败路径。

#### NEW-02（NON-BLOCKING，文档准确性/可复现性）：T2-3 `corrupt_bio_byte` 的“内核不支持”归因不严谨且尝试未落脚本
- **证据**：`STAGE3-9_TEST_REPORT_FAULT_INJECTION.md:45` 写“本机内核不支持该用法/参数解析”，`implementation-reports/...:42` 写“本机内核 reload 报参数错误”；实测 `dmesg` 出现 `flakey: Feature corrupt_bio_byte requires parameters`，`strings` 解压的 `dm-flakey.ko` 含 `corrupt_bio_byte %u %c %u %u` 及 `Invalid corrupt bio direction (r or w)`、`Invalid corrupt value ... (0-255)`、`Invalid corrupt bio flags mask` 等解析分支；审查者在隔离 loop/dm 上用 `... 1 corrupt_bio_byte` 及带 4/5/6 参数多种常见语法尝试，均返回 `Invalid argument` 且 dmesg 同样提示 `requires parameters`。结论只能证明“本机尝试未成功加载该 feature（参数被内核拒绝）”，不足以证明“本机内核不支持参数解析/该用法”。同时 `tier2_dm_flakey.sh` 只含 T2-1/T2-2，T2-3 无脚本代码、无保存的原始命令/日志/dmesg 切片。
- **影响**：`NOT COVERED` 标注正确、未虚报 PASS，不影响诚实性边界；但原因归因可能误导后续人员认为内核无此能力，且复现证据链不完整。
- **建议**：若能确认 `dm-flakey` 正确表语法则补齐为 T2-3 实跑场景；否则将限制表述改为“尝试的 `dmsetup` 表被内核以 `Feature corrupt_bio_byte requires parameters` 拒绝，未覆盖”，并在测试报告附上可复现命令与原始报错片段，保留 `NOT COVERED`。

#### NEW-03（NON-BLOCKING，措辞精度）：测试报告“已验证：真实 syscall 错误”措辞与边界段略有张力
- **证据**：`STAGE3-9_TEST_REPORT_FAULT_INJECTION.md:8`（首屏一句话结论）写“验证了真实 syscall 错误与块设备写错误/丢写…”，而 `:52` 明确“真实 syscall 故障注入下的所有时序分支…UNKNOWN（strace 注入只覆盖被选中调用的错误返回）”。
- **影响**：不影响下表注入方式披露与边界结论，但按 AGENTS.md §8「模拟错误不能冒充真实 syscall / OS 故障」，首屏表述可更精确。
- **建议**：改为“strace 注入的 syscall 返回错误（`fsync`/`renameat` EIO）与 dm-flakey 块设备写错误/丢写”。

#### NEW-04（NON-BLOCKING，MANIFEST/文档规范完整度）：FI-02/FI-03 详情缺字段、哈希表未覆盖同阶段台账
- **证据**：`MANIFEST.md:57-76`（FI-02）与 `:78-97`（FI-03）相比 FI-01（`:32-55`）缺少 `Supersedes`、`Superseded By`、`Created At`、`Updated At` 四个 V2 字段；`MANIFEST.md:99-105` 哈希表仅列 3 个验证资产，未登记同阶段修改的 `.project-execution/project-management/STAGES.md`、`CHANGELOG.md` 以及阶段文档自身（对比 Stage 3.8 MANIFEST `:83-97` 登记了索引与报告哈希）。此外 FI-01 `:77` 建议回写 `IMPLEMENTATION_STATUS.md`，实查该文件未包含 Stage 3.9 实施结果（仅旧有通用描述）。
- **影响**：不阻断验证结论，但阶段审计指纹与字段完整性不足；`IMPLEMENTATION_STATUS.md` 未回写可能属“待验收后同步”，需在验收前明确。
- **建议**：补齐 FI-02/FI-03 四个字段；在 MANIFEST 哈希表补登记同阶段修改文件（或注明仅在验收/提交时更新原因）；验收时同步 `IMPLEMENTATION_STATUS.md`。

#### NEW-05（NON-BLOCKING，断言严谨性）：Tier 2 断言为宽窗口/分支可判 PASS，建议复核收紧
- **证据**：`tier2_dm_flakey.sh:101` T2-1 接受 `orders_before in (0,1)` 或任意含 `corrupt/unsupported/truncated/invalid` 的 `open_err`；`:126` T2-2 接受 `orders_before in (0,1,2)` 或多种关键词报错；`:133-136` 挂载失败分支直接 `pass`。本次实跑 T2-1、T2-2 实际值与测试报告完全一致且符合预期，未观察到误判 PASS；但作为回归门禁时窗口偏宽，极端异常也可能落入“PASS”。
- **影响**：当前证据有效，但长期用作自动验证门禁时灵敏度不足。
- **建议**：如需长期纳入门禁，建议针对已确认的确定行为收紧断言（例如 T2-1 明确断言 `open_err` 含 `unsupported WAL format` 与 `invalid magic`；T2-2 明确断言恢复 `open_err == ""` 且 `orders_before == 0`、`last_applied == 11`；挂载失败单独标 `UNKNOWN` 或 `FAIL` 而非 `PASS`）。

---

## 6. 结论

**主结论：`CONDITIONAL PASS`**

- **核心验证结论：PASS**（0 BLOCKING）。Tier 1 4 场景/12 断言与 Tier 2 2 场景/6 断言均实际重跑通过，与报告关键观察逐项一致；T1-1 重启 `orders=1`、T2-1 严格打开拒绝、T2-2 `drop_writes` 丢失已确认写入、T2-3 `NOT COVERED` 均已独立复核。生产代码与既有测试零改动，`go vet`/`go test` 通过，证明边界未夸大为真实断电/硬件缓存丢失，执行后无宿主环境残留。
- **条件（建议在 Commit/长期复用该验证资产前完成）**：
  1. 修复 **NEW-01**：`tier2_dm_flakey.sh` 的 `cleanup()` trap 改为卸载实际挂载点 `$WORK/env/mnt`（或复用 `teardown_env`），消除异常退出时的设备/挂载残留风险；
  2. 修正 **NEW-02**：更正 T2-3 `corrupt_bio_byte` 的限制归因表述并留存可复现命令/报错（保留 `NOT COVERED`），或确认正确语法后补为实跑场景；
  3. 修正 **NEW-03/NEW-04**（措辞与 MANIFEST 字段/哈希完整度）；**NEW-05** 为门禁化前的建议加固项。
- **统计**：0 BLOCKING、5 NON-BLOCKING（NEW-01～05）。无测试造假、无结果与报告不一致、无生产代码改动、无范围越权、无 Git 写操作、无环境残留。
- **不能误读**：本结论不构成用户验收/阶段验收，不授权 Commit/Push/合并/部署；真实物理断电、硬件写缓存丢失、OS 崩溃、真实 syscall 故障全部时序仍为 `UNKNOWN`；T2-3 仍为 `NOT COVERED`；Tier 3 未执行。

---

## 增量复审（补强：T2-3 与 Tier 3）

> **审查时间**：2026-12-24（环境时钟 `2026-12-24T10:50:17Z`～`2026-12-24T10:51:28Z`）。
> **审查范围**：当前工作区未提交的补强（T2-3 `corrupt_bio_byte`、Tier 2 断言收紧、Tier 3 `vminit` + `tier3_vm_powercut.sh`、四份文档 V2/V3/V4 更新）。V1 已提交于 `0464cfb`，本次增量位于其上。

### A.1 独立性声明（增量）

- 本次增量复审仍由未参与 Stage 3.9 分析/实施/测试及本次补强实施的独立 Reviewer agent 完成；补强实现者未参与本复审结论形成。
- 全部结论来自只读核对仓库文件/Git 状态与独立实际重跑三个脚本（Tier 1、Tier 2、Tier 3）及清理检查；未以实施/测试报告自述作为证据。
- 仅原地修改本审查报告一个文件；未修改任何脚本、文档、生产代码或测试；未执行任何 Git 写操作（无 add/commit/push/reset/checkout/stash/clean）。
- 重跑产生的 `/tmp/fi-t1-*`、`/tmp/fi-t2-*`、`/tmp/fi-t3-*` 均由脚本清理；未触碰他人既有文件。

### A.2 输入编号与 SHA-256（增量复审时点，追加本报告前）

| 编号 | 输入文件 / 对象 | 独立核实 SHA-256 / 值 |
|---|---|---|
| IN-11 | `scripts/fault/harness/main.go`（未变） | `b0953a108cdb6b142804c45fa169eadfff220eda90f08f186982a8d895081850` |
| IN-12 | `scripts/fault/tier1_syscall_faults.sh`（未变） | `c089d93ccceb87350c29de583031f7901c51c0bae5bfb123c8176319582061d3` |
| IN-13 | `scripts/fault/tier2_dm_flakey.sh`（补强后） | `ea3588b6ae69b1a5bc64b0833819d073dcd778f4aca26ad418d42121d5e39e2f` |
| IN-14 | `scripts/fault/vminit/main.go`（新增） | `499a472eb3898e5d9848d317f7532cc88a7600a77a3b9f10a2c1d38d126a1073` |
| IN-15 | `scripts/fault/tier3_vm_powercut.sh`（新增） | `069680dcf445f203f2ca928cc60196af15c326f680ad925f25ba302fb1dc6f05` |
| IN-16 | `.project-execution/stages/2026-12-24_fault-injection-validation-eval/MANIFEST.md`（V4） | `52476e33fb78ca117c727ac618380daefbe3638715076f758a8f4fed01ce58e0` |
| IN-17 | `analysis/STAGE3-9_ANALYSIS_FAULT_INJECTION_VALIDATION.md`（V2） | `a85a74e8280fc9299b53c6a961ad27a33364eedc72f3b377975ecbc6ae33e4d2` |
| IN-18 | `implementation-reports/STAGE3-9_IMPLEMENTATION_REPORT_FAULT_INJECTION.md`（V2） | `788bdec8522749dc58d20b55ff460590c3c2ef3230066ce4476cdc8a7ea3fd7f` |
| IN-19 | `test-reports/STAGE3-9_TEST_REPORT_FAULT_INJECTION.md`（V3） | `b6fc253c00295d73da702abcf46308d3e86a45f2f832ef133aa7d858b781780a` |
| IN-20 | 本审查报告（追加前 V1） | `d84d1c75b23c96858e3ad27268ea6ca459aa02c6af6cce1c09fbf79583ad4f64` |
| IN-21 | `CHANGELOG.md` / `STAGES.md` / `IMPLEMENTATION_STATUS.md` | `cdc6a89ae76db7149860b3024157838c2686080d76170f6452ee05061ef9c17f` / `f441f49c91a9cd0329d7583aa5850d896b4bdd9e9464710e6097efb8c808bed4` / `811f8d14d3639bef97c1afd8e41104d47922d10b0890779837a702057c6262a0` |
| IN-22 | 分支 / HEAD / 工作区 | `stage3-design` / `0464cfb5752de9bdb033e541b2fc065f7fda239c`；`M`：4 份阶段文档 + `scripts/fault/tier2_dm_flakey.sh`；`??`：`scripts/fault/tier3_vm_powercut.sh`、`scripts/fault/vminit/main.go` |

> 独立复核 MANIFEST `:136-149` 全部 12 行哈希当前均匹配（含 IN-20 追加前 V1 哈希）。本报告追加后 IN-20 哈希变化，MANIFEST 中 FI-04 的行需由 Maintainer 同步更新（见 NEW-06）。
> 环境确认：`rpm -q qemu-kvm` = `qemu-kvm-6.2.0-53.module+el8.10.0+1033+e05a6a08.6.x86_64`；QEMU emulator version 6.2.0；`/usr/libexec/qemu-kvm` 存在可执行；宿主内核 `5.4.241-1-tlinux4-0017.12`，`/boot/vmlinuz-$(uname -r)` 存在；`bash -n` 检查 Tier 2/Tier 3 语法通过；Tier 2/Tier 3 具可执行位。

### A.3 实际执行的命令与结果（增量）

| # | 命令（`/data/workspace/crypt-exchange`） | 退出码 | 实际结果 |
|---|---|---|---|
| 1 | 基线：`dmsetup ls; losetup -a; mount \| grep fi-t; ls -d /tmp/fi-*; pgrep -af '^/usr/libexec/qemu-kvm'` | 0 | `dmsetup ls` 仅 `vg1-lv1 (251:0)`；`losetup -a` 空；无 `fi-t` 挂载；无 qemu 进程；**发现既有残留 `/tmp/fi-vminit`（4.8MB 静态 ELF，mtime 2026-12-24 18:43 +0800，早于本次重跑，见 NEW-08）** |
| 2 | `./scripts/fault/tier1_syscall_faults.sh` | 0 | **实际重跑**：12 项 `PASS:`，`Tier 1: ALL PASS`；T1-1 recover：`orders_before=1, orders_after=1, last_applied=12, open_err=""`；与 V1 及 FI-03 一致；执行后无 `/tmp/fi-t1-*` |
| 3 | `./scripts/fault/tier2_dm_flakey.sh`（root） | 0 | **实际重跑**：8 项 `PASS:`，`Tier 2: ALL PASS`。T2-1 recover：`open_err="engine: open WAL: wal: unsupported WAL format: offset 15068: wal: invalid magic: \"\\x00\\x00\\x00\\x00\""`, `orders_before=0`；T2-2 order：`action_err="", orders_after=2, last_applied=13`，recover：`open_err="", orders_before=0, last_applied=11`；T2-3 order 断言成功（写路径返回成功 `action_err="", orders_after=2`），recover：`open_err="engine: open WAL: wal: corrupt WAL: wal: crc32 mismatch: offset 17374 walSeq 13 got 0x397f97b9 want 0x983b3c30"`。**T2-3 关键不变量（写成功→恢复 `open_err` 为 `corrupt WAL`/`crc32 mismatch`，offset 17374 walSeq 13）与 FI-03 `:46` 一致；仅 got/want 十六进制值与报告记录不同（0x397f97b9/0x983b3c30 vs 0xc2c1160b/0x6385bd82），脚本断言不依赖固定 hex，判 PASS 合理（见 NEW-09 观察）** |
| 4 | Tier 2 后：`dmsetup ls; losetup -a; mount \| grep fi-t; ls -ld /tmp/fi-t*` | 0 | 仅 `vg1-lv1 (251:0)`；`losetup -a` 空；无 `fi-t` 挂载；无 `/tmp/fi-t*` 残留；`/tmp/fi-vminit` 仍在（非 Tier 2 生成） |
| 5 | `time ./scripts/fault/tier3_vm_powercut.sh`（root） | 0 | **实际重跑**（23.2s）：`PASS` 4 项，`Tier 3: ALL PASS`。T3-1：`power-cut after ack=5 (max BEGIN=5)`；`RECOVER open_err="" orders=5 lastSeq=16`；`CONTINUE_OK=1 orders=6 lastSeq=17`；再次断电冷启动 `RECOVER open_err="" orders=6 lastSeq=17`；T3-2：`BEGIN 1` 后断电，恢复 `RECOVER open_err="" orders=0 lastSeq=11`。与 FI-03 `:56-57` 语义一致（报告记录 T3-1 `max BEGIN=6`，本次为 5；均为轮询竞态下的合法观测，脚本用 ack/begin 区间与 `lastSeq=11+orders` 校验） |
| 6 | Tier 3 后：`pgrep -af '^/usr/libexec/qemu-kvm'; ls -ld /tmp/fi-t*; dmsetup ls; losetup -a; mount \| grep fi-t` | 0 | 无 qemu 进程残留；无 `/tmp/fi-t*`；仅 `vg1-lv1`；`losetup -a` 空；无 `fi-t` 挂载 |
| 7 | `git diff --name-only -- '*.go' ':!*_test.go'`；`git diff HEAD --name-only -- '*.go' ':!*_test.go'`；`git diff HEAD --name-only -- '*_test.go'` | 0 | 三者均空：工作区与 HEAD 生产代码、既有测试零改动；`bb5113b..HEAD` 仅含 V1 阶段文档/台账与 `scripts/fault/` 3 资产，无生产代码 |
| 8 | MANIFEST 哈希表逐行复核（Python `hashlib`）；`rpm -q qemu-kvm`；`bash -n` Tier 2/Tier 3 | 0 | 12 行哈希全部 `OK`；qemu-kvm 6.2.0 已安装；脚本语法通过 |

**未执行/未声称**：未做真实物理断电、未做 `cache=none` 或宿主写缓存清空、未做硬件缓存丢失测试；这些语义继续 `UNKNOWN`。未修改任何被审查文件（本报告除外）；未执行任何 Git 写操作。

### A.4 旧问题逐项关闭表（V1 NEW-01～05）

| 旧编号 | 原问题 | 增量核实证据 | 状态 |
|---|---|---|---|
| NEW-01 | `tier2_dm_flakey.sh` cleanup trap 卸载错误路径 | `tier2_dm_flakey.sh:12` 已将 `MNT` 改为 `$WORK/env/mnt`（与 `setup_env` `:72` 实际挂载点一致）；`cleanup()` `:17-24` 卸载 `$MNT` 并带 `umount -l` 回退，随后 remove/dm detach/rm；实跑正常路径无残留 | **CLOSED** |
| NEW-02 | T2-3 `corrupt_bio_byte` 归因不严谨且未落脚本 | `tier2_dm_flakey.sh:60-62` 以 `5 corrupt_bio_byte 2781 w 255 0` 落脚本并新增 T2-3（`:130-146`）；实跑写成功、恢复 `corrupt WAL ... crc32 mismatch` 严格拒绝；FI-03 V3 `:46` 已改为实测结果与正确参数说明 | **CLOSED** |
| NEW-03 | 测试报告“真实 syscall 错误”措辞 | FI-03 V3 `:8` 首屏已改为“strace 注入的 syscall 返回错误（EIO）”（首屏部分关闭）；但 `:65` 结论仍写“已验证：真实 syscall 返回错误（`fsync`/`renameat`）”，与 `:66` 边界表述仍有张力 | **PARTIALLY CLOSED**（残留见 NEW-07） |
| NEW-04 | MANIFEST FI-02/FI-03 缺 4 字段、哈希表未覆盖同阶段台账 | MANIFEST V4 FI-02/FI-03 已补 `Supersedes`/`Superseded By`/`Created At`/`Updated At`（`:77-81`、`:102-106`）；哈希表已覆盖 5 资产、台账与阶段文档/审查报告（12 行全部匹配）。但部分字段内容过时（如 FI-03 Notes 仍写 T2-3 NOT COVERED、FI-02 Notes 未列 vminit/tier3、FI-04 仍 V1） | **字段完整性 CLOSED；内容陈旧见 NEW-06/NEW-07** |
| NEW-05 | Tier 2 断言窗口偏宽/挂载失败自动 PASS | `tier2_dm_flakey.sh:100-107` T2-1 改为必须含 `unsupported wal format`/`corrupt wal`/`truncated` 且 `orders_before==0`；`:117` T2-2 精确断言 `order` `orders=2/lastApplied=13`；`:126` 精确断言恢复 `open_err==""`、`orders_before==0`、`last_applied==11`；`:121-123`、`:139-140` 挂载失败改为 `fail`；日志与输出无失败。残留仅 T2-1 仍接受 `truncated` 关键词（仍属严格拒绝，非宽窗口） | **CLOSED** |

### A.5 安全性与清理（增量）

| 核验项 | 结论 | 证据 |
|---|---|---|
| Tier 2 trap 与清理 | **合规** | `cleanup()` 现卸载真实挂载点；`teardown_env()` `:76-85` 顺序 umount→remove→detach→rm；实跑后无 dm/loop/mount/`/tmp/fi-t2-*` 残留 |
| Tier 3 不触碰宿主文件系统/块设备 | **合规** | 仅用 `$WORK=/tmp/fi-t3-XXXXXX` 内 img/initrd/日志与 `go build` 产物；未挂载任何宿主目录；QEMU `-drive file=$IMG,if=virtio` 仅指向临时镜像；VM 内 `/dev/vda` 由 init 挂载；无宿主 LVM/loop/dm 操作 |
| Tier 3 QEMU 进程清理 | **合规** | `cleanup()` `:15-20` 仅 `kill -9 "$VM_PID"` + `wait`，非 pkill；每条启动路径均有 `power_cut`；实跑后 `pgrep -af '^/usr/libexec/qemu-kvm'` 无输出 |
| 临时目录清理 | **合规（脚本）** | 实跑后无 `/tmp/fi-t3-*`、无 `/tmp/fi-t2-*`、无 `/tmp/fi-t1-*`；但发现**审查前已存在** `/tmp/fi-vminit`（4.8MB 静态 ELF，早于本次运行），非脚本生成，见 NEW-08 |
| 脚本语法与边界 | **基本合规** | `bash -n` 通过；Tier 3 工具预检缺 `python3`（后续断言使用），`:40-42` 存在冗余重复 mkfs 代码（见 NEW-09，非阻断） |

### A.6 证明边界诚实性（增量）

- **Tier 3 边界表述诚实**：FI-03 `:52-57` 明示 `QEMU SIGKILL + cache=writeback`、宿主页缓存仍在；`:61` 明确“不证明物理电源丢失、硬件写缓存丢失或真实内核崩溃”；FI-02 `:46` 同样说明 `cache=writeback`、宿主页缓存仍在、物理断电/硬件缓存丢失保持 `UNKNOWN`；FI-01 `:76` 与 MANIFEST `:8` 维持 `UNKNOWN`。未发现把 QEMU 进程 `SIGKILL` 表述为真实物理断电/硬件缓存丢失。
- **语义保持**：真实物理断电、硬件写缓存丢失、OS 崩溃、真实 syscall 全时序仍为 `UNKNOWN`；T2-3 已从 `NOT COVERED` 转为有脚本、有实测的命令/日志证据（但仅证明列出的注入场景）。
- **残留措辞**：FI-03 `:65` 仍写“真实 syscall 返回错误”，建议与 `:66` 对齐为“strace 注入的 syscall 返回错误”（NEW-07）；FI-03 `:17` “已确认提交全部持久”处于同一句括号内已限定 `SIGKILL+writeback` 且 `:61` 有边界说明，可接受但建议改为“在 QEMU SIGKILL 下保留”。

### A.7 新问题分级

#### BLOCKING

无（0 项）。

#### NON-BLOCKING

**NEW-06（NON-BLOCKING，MANIFEST 字段内容陈旧/自相矛盾）**
- **证据**：MANIFEST V4 虽已升版并更新部分字段，但 FI-03 `:101` Blockers/Notes 仍写“T2-3 corrupt_bio_byte 参数解析失败，NOT COVERED”，与 FI-03 V3 `:46` 及实跑 PASS 矛盾；FI-02 `:76` Notes 仅列 3 个 V1 资产，未列 `vminit`/`tier3_vm_powercut.sh`；FI-01 `:49,55` Review Reference “待独立复审”、Notes“Tier 3 需安装 qemu 或外部 VM”已过时；FI-04 `:29,122,131` 仍为 Version `V1`/Notes 未反映增量复审；首屏 `:8` “无独立复审”与已有 FI-04 不一致；本报告追加 V2 后 `:149` 的 FI-04 哈希将不再匹配。
- **影响**：不影响实测证据，但阶段台账存在自相矛盾的审计描述，验收/提交前应同步。
- **建议**：更新 FI-03 Notes 为 T2-3 PASS；FI-02 Notes 补列新资产；FI-01/FI-04 更新 Review Reference/Version/Notes；在本次追加后重算 FI-04 哈希并更新 `:29,122,131,149`。

**NEW-07（NON-BLOCKING，其他阶段文档计数/版本/措辞未同步）**
- **证据**：
  - FI-03 测试报告 V3 `:8` 首屏仍写“Tier 2（2 场景）”且未提 Tier 3；`:22` 仓库 HEAD 写 `bb5113b`（实际 `0464cfb`）；`:25` 命令仅列 Tier 1/Tier 2（缺 `tier3_vm_powercut.sh`）；`:65` 结论仍写“真实 syscall 返回错误”且未覆盖 T2-3/Tier 3。
  - FI-02 实施报告 V2 `:15` 关键要点仍写 `tier2_dm_flakey.sh`“2 个场景”（实际 3 场景）。
  - FI-01 分析文档 V2 头部 `:3` 仍标“版本：V1”；`:10-11` 当前状态/需要你做什么仍为“未执行任何注入实验/VM 级断电需确认是否装 qemu”；§4 `:77-78` 出现两个编号“4.”；§6 `:90-91` 结论仍称 Tier 3“暂不可行/需安装 qemu”。
  - 同阶段台账 `CHANGELOG.md:8` 仍为 Tier 2 “2 场景”；`STAGES.md:33` 仍为“Tier 1/Tier 2…待用户验收”；`IMPLEMENTATION_STATUS.md:36` 仍写“2 场景”“`corrupt_bio_byte` 未覆盖”。
- **影响**：核心证据与边界结论不受影响，但多份文档内部计数/版本/状态互相矛盾，降低读者对证据链的信任。
- **建议**：统一为 Tier 2 3 场景 + Tier 3 2 场景、更新版本号/HEAD/命令/措辞与台账；同步后重算 MANIFEST 哈希。

**NEW-08（NON-BLOCKING，环境残留）**
- **证据**：审查开始基线即存在 `/tmp/fi-vminit`（`-rwxr-xr-x root root 4832043`，静态链接 ELF，mtime `2026-12-24 18:43:50 +0800`，早于本次脚本运行约 6 分钟），脚本 `tier3_vm_powercut.sh` 构建到 `$WORK/vminit` 并在退出时 `rm -rf "$WORK"`，不是脚本产生的 `/tmp/fi-t3-*` 残留；推测为实施阶段手工构建遗留。
- **影响**：仅 4.8MB 临时文件，不影响宿主运行；但表明手工验证阶段未彻底清理临时产物。
- **建议**：删除 `/tmp/fi-vminit`；所有临时构建物放 `$WORK` 并用 trap 清理。

**NEW-09（NON-BLOCKING/NIT，Tier 3 脚本整洁性与观察项）**
- **证据**：`tier3_vm_powercut.sh:40-42` 在 `rm -f "$IMG"` 前先调用一次 `mkfs.ext4 ... "$IMG" 128M` 及 fallback，随后又无条件 `rm -f; truncate; mkfs.ext4`，前两行属冗余死代码；工具预检 `:25-27` 未包含后续断言依赖的 `python3`；T3-1/T3-2 以 50ms 轮询串口日志触发 `SIGKILL`，断电点存在竞态（本次 T3-1 `max BEGIN=5`，测试报告为 `6`；脚本通过动态记录 ack/begin 与区间断言处理，输出可复现性略弱）；T2-3 报告中 got/want 十六进制值每次运行不同（本次 `0x397f97b9/0x983b3c30` vs 报告 `0xc2c1160b/0x6385bd82`），建议文档说明该值非固定、仅错误类别/offset/walSeq 为稳定不变量；T3-2 断言仅接受 `open_err==""` 且 orders∈{0,1}，若未来在首帧写中途断电出现严格打开拒绝（fail-closed），脚本会判 FAIL 而非记录合法拒绝（实际本次未触发）。
- **影响**：均不改变本次 PASS 证据与边界；属可维护性/可复现性改进。
- **建议**：删除 `:40-41` 冗余；工具预检加 `python3`；文档注明竞态与 CRC 值变化；如需覆盖中间态可将 T3-2 的 fail-closed 分支显式纳入并标注。

### A.8 增量结论

**主结论：`CONDITIONAL PASS`（核心验证 PASS；0 BLOCKING）**

- **核心验证 PASS**：实际重跑 Tier 1（4 场景/12 断言）、Tier 2（3 场景/8 断言，含 T2-3 `corrupt_bio_byte`）、Tier 3（2 场景/4 断言）全部退出码 0 并 `ALL PASS`；T2-3 写路径成功、恢复严格打开报 `corrupt WAL`/`crc32 mismatch`（offset 17374 walSeq 13），与测试报告语义一致；Tier 3 在 QEMU `SIGKILL` + `cache=writeback` 下验证了已确认提交保留、恢复后可写并再次断电持久、首提交窗口合法前缀；脚本清理后无 dm/loop/mount/qemu/`/tmp/fi-t*` 残留；生产代码与既有测试零改动；Tier 3 边界表述诚实，物理断电/硬件缓存丢失继续 `UNKNOWN`。
- **旧问题**：NEW-01、NEW-02、NEW-05 **已关闭**；NEW-03 部分关闭（首屏已改，结论残留）；NEW-04 字段完整性/哈希覆盖已关闭（内容陈旧转为 NEW-06/07）。
- **条件（均为文档/清理类，不影响实测结论，建议验收/提交前完成）**：
  1. 同步 NEW-06/NEW-07 的陈旧字段、计数、版本、HEAD、措辞及 `CHANGELOG`/`STAGES`/`IMPLEMENTATION_STATUS`，并在本次审查报告追加后更新 MANIFEST 中 FI-04 版本与哈希；
  2. 清理 NEW-08 的 `/tmp/fi-vminit`，可选处理 NEW-09 NIT。
- **统计**：0 BLOCKING；旧 5 项中 3 项关闭、1 项部分关闭、1 项字段关闭内容转新；新增 4 项 NON-BLOCKING（NEW-06～09，其中 NEW-09 为 NIT 级）。
- **不能误读**：本结论不构成用户验收/阶段验收，不授权 Commit/Push/合并/部署；Tier 3 仅为 QEMU TCG VM 进程 `SIGKILL` + `cache=writeback` 的强制断电，不等于真实物理断电/硬件写缓存丢失/真实内核崩溃，相关语义保持 `UNKNOWN`。

---

## 变更记录

| 版本 | 日期 | 改了什么 | 为什么改 | 影响范围 | 审查/批准状态 |
|---|---|---|---|---|---|
| V1 | 2026-12-24 | 新建 Stage 3.9 独立实施审查报告：实跑核验 Tier 1/Tier 2、核对 T1-1/T2-1/T2-2/T2-3 关键观察、安全清理与证明边界、范围规范；记录 5 项 NON-BLOCKING 发现（含 NEW-01 trap 清理路径缺陷）并给出 CONDITIONAL PASS 结论 | 流程要求对 Stage 3.9 故障注入验证做独立只读复审 | 本审查报告文件 | 独立 Reviewer 出具；待用户知悉与决定整改/验收 |
| V2 | 2026-12-24 | 原地追加「增量复审（补强：T2-3 与 Tier 3）」：独立重跑 Tier 1/Tier 2/Tier 3、核对 T2-3 与 Tier 3 结果/边界/清理/生产代码零改动；记录旧问题 NEW-01/02/05 关闭、NEW-03 部分关闭、NEW-04 转 NEW-06/07；新增 NEW-06～09；结论 CONDITIONAL PASS | 用户 2026-12-24 授权可选补强后要求对 T2-3、Tier 2 断言收紧、Tier 3 与文档更新做独立增量复审 | 仅本审查报告文件（未改其他文件） | 独立 Reviewer 出具；待主会话/用户同步陈旧文档并决定验收 |
