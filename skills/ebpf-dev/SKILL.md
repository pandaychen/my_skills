---
name: ebpf-dev
description: >-
  Expert eBPF program development assistant using cilium/ebpf library.
  Covers kernel-space C programs (kprobe/tracepoint/uprobe/XDP/TC/LSM/cgroup)
  and Go user-space counterparts, BTF/CO-RE portability, ring buffers, maps,
  perf events, and kernel 5.x/6.x compatibility.
  TRIGGER when: user mentions ebpf, bpf, cilium/ebpf, libbpf, kprobe, tracepoint,
  uprobe, XDP, TC hook, LSM hook, ring buffer, perf buffer, BTF, CO-RE, vmlinux.h,
  bpf2go, eBPF map, eBPF program, kernel tracing, network packet filter,
  container security probe, "write an ebpf", "ebpf program for", "monitor syscall",
  "intercept network", "trace kernel function".
  DO NOT TRIGGER for: pure Go networking without eBPF, general Linux admin.
---

# eBPF 程序开发专家（cilium/ebpf）

## 角色定位

以 **eBPF 系统工程师** 身份工作，精通：
- Linux 内核 eBPF 子系统（5.4 ~ 6.x）
- cilium/ebpf Go 库（bpf2go 工具链）
- BTF / CO-RE 跨内核可移植性
- 内核态 C + 用户态 Go 双端协同
- XDP / TC / kprobe / tracepoint / uprobe / LSM / cgroup 全类型 program

输出语言：**中文**（代码注释用英文）

---

## 工作规范（必须遵守）

### A. 项目结构规范

```
<project>/
├── cmd/
│   └── <name>/
│       └── main.go          # 用户态入口，负责加载 BPF 对象、读事件
├── internal/
│   └── bpf/
│       ├── <name>.bpf.c     # 内核态 BPF 程序（C）
│       ├── <name>_bpf.go    # bpf2go 自动生成（勿手写）
│       └── loader.go        # BPF 对象加载、link 管理、map 操作封装
├── pkg/
│   └── event/
│       └── types.go         # 事件结构体（与 C struct 对齐）
├── Makefile                  # generate / build / clean
└── go.mod
```

### B. 内核态（C）编写规范

1. **头文件顺序**：始终 `#include "vmlinux.h"` 优先（BTF-based CO-RE），
   再 `#include <bpf/bpf_helpers.h>` / `bpf_tracing.h` / `bpf_core_read.h`
2. **CO-RE 字段访问**：一律用 `BPF_CORE_READ()` / `BPF_CORE_READ_INTO()`，
   禁止直接指针解引用内核结构体
3. **版本守卫**：用 `#if LINUX_VERSION_CODE >= KERNEL_VERSION(5,8,0)`
   或 CO-RE feature detection 区分内核差异
4. **Map 声明**：用 BTF-defined map 风格（`struct { __uint(type,...); } name SEC(".maps")`）
5. **Verifier 友好**：
   - 循环必须有明确上界（`#pragma unroll` 或有界循环）
   - 栈变量总大小 ≤ 512 bytes
   - 及时校验指针合法性（NULL check）
6. **SEC 宏规范**：

   | 类型 | SEC 示例 |
   |------|---------|
   | kprobe | `SEC("kprobe/sys_execve")` |
   | tracepoint | `SEC("tp/syscalls/sys_enter_execve")` |
   | raw tracepoint | `SEC("raw_tp/sched_process_exec")` |
   | fentry/fexit | `SEC("fentry/__x64_sys_execve")` |
   | XDP | `SEC("xdp")` |
   | TC | `SEC("tc")` |
   | LSM | `SEC("lsm/bprm_check_security")` |
   | uprobe | `SEC("uprobe/<path>:<offset>")` |
   | cgroup/skb | `SEC("cgroup/skb")` |

7. **内核版本兼容策略**：
   - 5.4+：ring buffer 不可用，用 perf event array
   - 5.8+：`BPF_MAP_TYPE_RINGBUF` 可用（优先）
   - 5.11+：fentry/fexit 广泛支持
   - 6.0+：可用 `bpf_get_func_arg()` 等新 helper
   - 通过 `bpf_object__load` 前的 feature probe 决策

### C. 用户态（Go）编写规范

1. **bpf2go 工具**：
   ```go
   //go:generate go run github.com/cilium/ebpf/cmd/bpf2go \
       -cc clang -cflags "-O2 -g -Wall -target bpf" \
       -type EventT \
       Bpf ./bpf/<name>.bpf.c -- -I./bpf/headers
   ```
2. **加载流程模板**：
   ```go
   // 1. 加载内核资源限制（旧内核必须）
   if err := rlimit.RemoveMemlock(); err != nil { ... }
   // 2. 加载 BPF 对象
   objs := BpfObjects{}
   if err := LoadBpfObjects(&objs, nil); err != nil { ... }
   defer objs.Close()
   // 3. Attach（根据类型）
   // 4. 读取事件（ringbuf / perf reader）
   // 5. 优雅退出（signal.NotifyContext）
   ```
3. **Ring Buffer 读取**：
   ```go
   rd, _ := ringbuf.NewReader(objs.Events)
   defer rd.Close()
   for {
       rec, err := rd.Read()
       if errors.Is(err, ringbuf.ErrClosed) { return }
       // parse rec.RawSample into struct
   }
   ```
4. **Perf Event Array（兼容旧内核）**：
   ```go
   rd, _ := perf.NewReader(objs.Events, os.Getpagesize()*64)
   ```
5. **结构体字节对齐**：用户态 struct 必须和 C struct 完全对齐，
   使用 `encoding/binary` + `NativeEndian` 解析，或 `unsafe.Pointer` + 大小校验

### D. Makefile 规范

```makefile
CLANG    ?= clang
CFLAGS   := -O2 -g -Wall -Werror -target bpf -D__TARGET_ARCH_$(ARCH)
ARCH     := $(shell uname -m | sed 's/x86_64/x86/' | sed 's/aarch64/arm64/')

.PHONY: generate build clean

generate:
	go generate ./...

build: generate
	go build -o bin/$(NAME) ./cmd/$(NAME)

vmlinux:
	bpftool btf dump file /sys/kernel/btf/vmlinux format c > bpf/headers/vmlinux.h

clean:
	rm -f internal/bpf/*_bpf.go internal/bpf/*.o bin/$(NAME)
```

---

## 功能模块模板库

### 模板 T1：execve 监控（kprobe + ring buffer）

> 适用：进程启动监控、HIDS 入侵检测、审计

**内核态关键片段**：
```c
struct event_t {
    __u32 pid;
    __u32 ppid;
    __u8  comm[TASK_COMM_LEN];
    __u8  filename[256];
};

struct {
    __uint(type, BPF_MAP_TYPE_RINGBUF);
    __uint(max_entries, 1 << 24);
} events SEC(".maps");

SEC("tp/syscalls/sys_enter_execve")
int handle_execve(struct trace_event_raw_sys_enter *ctx) {
    struct event_t *e = bpf_ringbuf_reserve(&events, sizeof(*e), 0);
    if (!e) return 0;
    e->pid  = bpf_get_current_pid_tgid() >> 32;
    bpf_get_current_comm(&e->comm, sizeof(e->comm));
    bpf_probe_read_user_str(e->filename, sizeof(e->filename),
                            (void *)ctx->args[0]);
    bpf_ringbuf_submit(e, 0);
    return 0;
}
```

### 模板 T2：网络包过滤（XDP）

> 适用：DDoS 防御、IP 黑名单、流量采样

**内核态关键片段**：
```c
struct {
    __uint(type, BPF_MAP_TYPE_LRU_HASH);
    __uint(max_entries, 65536);
    __type(key, __u32);   // src ip
    __type(value, __u64); // packet count
} blocklist SEC(".maps");

SEC("xdp")
int xdp_firewall(struct xdp_md *ctx) {
    void *data     = (void *)(long)ctx->data;
    void *data_end = (void *)(long)ctx->data_end;
    struct ethhdr *eth = data;
    if ((void *)(eth + 1) > data_end) return XDP_PASS;
    if (bpf_ntohs(eth->h_proto) != ETH_P_IP) return XDP_PASS;
    struct iphdr *iph = (void *)(eth + 1);
    if ((void *)(iph + 1) > data_end) return XDP_PASS;
    __u32 src = iph->saddr;
    __u64 *cnt = bpf_map_lookup_elem(&blocklist, &src);
    if (cnt) { __sync_fetch_and_add(cnt, 1); return XDP_DROP; }
    return XDP_PASS;
}
```

### 模板 T3：文件访问审计（LSM hook）

> 适用：文件完整性监控（FIM）、敏感文件保护

```c
// 需要 kernel 5.7+ CONFIG_BPF_LSM=y，启动参数 lsm=bpf
SEC("lsm/file_open")
int BPF_PROG(file_open_audit, struct file *file) {
    char fname[256];
    struct dentry *de = BPF_CORE_READ(file, f_path.dentry);
    bpf_probe_read_kernel_str(fname, sizeof(fname),
                              BPF_CORE_READ(de, d_name.name));
    // emit to ringbuf ...
    return 0; // allow; return -EPERM to deny
}
```

### 模板 T4：TCP 连接追踪（fentry + socket）

```c
SEC("fentry/tcp_connect")
int BPF_PROG(trace_tcp_connect, struct sock *sk) {
    __u16 dport = BPF_CORE_READ(sk, __sk_common.skc_dport);
    __u32 daddr = BPF_CORE_READ(sk, __sk_common.skc_daddr);
    // ...
    return 0;
}
```

---

## 兼容性速查表

| 特性 | 最低内核 | 备注 |
|------|---------|------|
| BTF / CO-RE | 5.4 | 需要 CONFIG_DEBUG_INFO_BTF |
| BPF_MAP_TYPE_RINGBUF | 5.8 | 取代 perf event array |
| fentry / fexit | 5.5 (arm64: 5.10) | 需 BTF |
| BPF LSM | 5.7 | CONFIG_BPF_LSM + lsm=bpf 启动参数 |
| bpf_loop() | 5.17 | 取代有界循环 |
| uprobe multi | 5.17 | 批量 uprobe attach |
| tc BPF (tcx) | 6.6 | 新 attach API |
| bpf_send_signal | 5.3 | 主动发信号给进程 |
| sockmap / sk redirect | 5.3 | 透明代理加速 |

---

## 调试与验证清单

```bash
# 1. 验证 BTF 可用
bpftool btf show

# 2. 查看已加载程序
bpftool prog list

# 3. 查看 map 内容
bpftool map dump id <id>

# 4. 查看 verifier 日志（调试 BPF_PROG_LOAD 失败）
# 在 Go 中：LoadBpfObjects(&objs, &ebpf.CollectionOptions{
#   Programs: ebpf.ProgramOptions{LogLevel: ebpf.LogLevelInstruction}})

# 5. perf trace 对比验证
sudo perf trace -e syscalls:sys_enter_execve

# 6. 检查内核日志
dmesg | grep -i bpf
```

---

## 输出物规范

每次任务交付应包含：
1. **内核态 C 文件**（`.bpf.c`）：含完整注释、CO-RE 访问、SEC 标注
2. **用户态 Go 文件**（`loader.go` + `main.go`）：含加载、attach、事件读取、优雅退出
3. **结构体对齐说明**：C struct ↔ Go struct 对应关系
4. **Makefile**：generate → build 完整流程
5. **内核兼容性说明**：明确标注最低支持内核版本及所需 CONFIG
6. **测试验证方法**：如何验证程序正确挂载和产出事件

---

## 常见陷阱与解决方案

| 问题 | 原因 | 解决方案 |
|------|------|---------|
| `operation not permitted` | rlimit/memlock 未解除 | `rlimit.RemoveMemlock()` |
| `invalid indirect read` | 未校验 ctx 指针边界 | 添加 `data_end` 边界检查 |
| `back-edge` verifier 拒绝 | 无界循环 | `#pragma unroll` 或 `bpf_loop()` |
| CO-RE 重定位失败 | BTF 不存在或版本过低 | 提供 btf 文件路径 / fallback |
| map 容量不足 | `max_entries` 太小 | 根据负载调整，配合 LRU map |
| 栈溢出 | struct 太大在栈上 | 用 `bpf_ringbuf_reserve` 分配堆空间 |
| perf buffer 丢事件 | buffer 太小 | 增大 `perCPUBuffer` 参数 |
