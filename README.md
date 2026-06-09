# Skills 使用指南

本仓库包含三个面向 Go 系统开发的 Claude Code Skills，覆盖 eBPF 程序开发、Go 后台服务和 Go API 客户端三个核心场景。

---

## 目录

- [什么是 Claude Code Skill](#什么是-claude-code-skill)
- [安装方式](#安装方式)
- [Skill 一览](#skill-一览)
  - [ebpf-dev — eBPF 程序开发](#1-ebpf-dev--ebpf-程序开发)
  - [golang-service — Go 后台服务开发](#2-golang-service--go-后台服务开发)
  - [api-client — Go API 客户端开发](#3-api-client--go-api-客户端开发)
- [触发原理详解](#触发原理详解)
- [使用示例集](#使用示例集)
- [Cursor 兼容说明](#cursor-兼容说明)

---

## 什么是 Claude Code Skill

Claude Code Skill 是存放在 `~/.claude/skills/<name>/SKILL.md` 的 Markdown 文件。
当你在对话中提问时，Claude Code 会自动检测 SKILL.md frontmatter 中的 `description` 字段里的触发关键词（trigger phrases），**自动加载对应 Skill 的全部上下文**，让 Claude 以该领域专家身份回答，无需每次手动指定。

```
触发流程：
用户提问 → Claude 扫描所有 SKILL.md description → 关键词匹配 → 加载 Skill 内容 → 专家模式回答
```

---

## 安装方式

### 方式一：直接复制（推荐）

```bash
# 克隆本仓库
git clone https://github.com/your/my_skills.git
cd my_skills

# 安装全部三个 skill
mkdir -p ~/.claude/skills/ebpf-dev
mkdir -p ~/.claude/skills/golang-service
mkdir -p ~/.claude/skills/api-client

cp skills/ebpf-dev/SKILL.md     ~/.claude/skills/ebpf-dev/SKILL.md
cp skills/golang-service/SKILL.md ~/.claude/skills/golang-service/SKILL.md
cp skills/api-client/SKILL.md   ~/.claude/skills/api-client/SKILL.md
```

### 方式二：符号链接（便于更新）

```bash
ln -s $(pwd)/skills/ebpf-dev/SKILL.md     ~/.claude/skills/ebpf-dev/SKILL.md
ln -s $(pwd)/skills/golang-service/SKILL.md ~/.claude/skills/golang-service/SKILL.md
ln -s $(pwd)/skills/api-client/SKILL.md   ~/.claude/skills/api-client/SKILL.md
```

### 验证安装

```bash
ls ~/.claude/skills/
# ebpf-dev  golang-service  api-client

# 在 Claude Code 中验证
claude
> /skills list    # 查看已加载的 skills
```

---

## Skill 一览

### 1. `ebpf-dev` — eBPF 程序开发

**定位**：eBPF 内核态（C）+ 用户态（Go/cilium-ebpf）完整开发专家

**核心能力**：

| 能力 | 覆盖内容 |
|------|---------|
| 程序类型 | kprobe / tracepoint / raw_tp / fentry / XDP / TC / LSM / uprobe / cgroup |
| 可移植性 | BTF + CO-RE，兼容 5.4 ~ 6.x |
| 用户态库 | cilium/ebpf + bpf2go 工具链 |
| Map 类型 | ringbuf / perf / hash / LRU hash / array / percpu |
| 调试工具 | bpftool / verifier log / dmesg |

**触发关键词**（任意一个均可）：

```
ebpf  bpf  cilium/ebpf  libbpf  kprobe  tracepoint  uprobe
XDP  TC hook  LSM hook  ring buffer  perf buffer  BTF  CO-RE
vmlinux.h  bpf2go  eBPF map  monitor syscall  intercept network
trace kernel function  write an ebpf  ebpf program for
container security probe  kernel tracing
```

**典型提问示例**：

```
# 自动触发（无需 /ebpf-dev）
❯ 帮我写一个 eBPF 程序，监控所有 execve 系统调用，用 ring buffer 输出进程信息

❯ 用 cilium/ebpf 写一个 XDP 防火墙，根据 IP 黑名单丢包

❯ 如何用 fentry hook 追踪 tcp_connect，兼容 5.10 内核？

❯ 写一个基于 LSM hook 的文件访问审计程序

❯ bpf2go 如何配置 CO-RE，保证 5.4 和 6.1 都能运行？
```

---

### 2. `golang-service` — Go 后台服务开发

**定位**：Go 生产级后台服务设计与实现专家，遵循 Effective Go + 云原生规范

**核心能力**：

| 能力 | 覆盖内容 |
|------|---------|
| 项目结构 | cmd / internal / pkg 标准布局 |
| 编码规范 | Effective Go、命名、错误处理、并发模式 |
| 可观测性 | slog 结构化日志 / Prometheus / OpenTelemetry |
| 配置管理 | viper + 环境变量覆盖（12-Factor） |
| 优雅启停 | signal.NotifyContext + errgroup |
| 容器化 | 多阶段 Dockerfile + distroless + K8s Deployment |
| 测试 | 表驱动 / mock interface / testify |

**触发关键词**：

```
go service  golang backend  go daemon  go grpc  go http server
go microservice  containerize go  go dockerfile  go kubernetes
go k8s  go deployment  effective go  go project structure
go clean architecture  go middleware  go graceful shutdown
go config  go metrics  go tracing  go observability
gin  fiber  echo  grpc server  background worker  job scheduler
```

**典型提问示例**：

```
❯ 帮我写一个 Go gRPC 服务，包含完整的项目结构和优雅关闭

❯ Go 服务如何集成 Prometheus 指标和 OpenTelemetry 链路追踪？

❯ 写一个符合 Effective Go 规范的配置加载模块，支持 env 覆盖

❯ 如何为 Go 服务写 Dockerfile？要求最小镜像 + 多阶段构建

❯ Go 服务在 K8s 中如何实现真正的优雅关闭（preStop + terminationGracePeriod）？

❯ Go 并发中 goroutine 泄漏的常见场景和解决方案？
```

---

### 3. `api-client` — Go API 客户端开发

**定位**：Go 生产级 API 客户端 SDK 设计专家，覆盖 REST / gRPC 双场景

**核心能力**：

| 能力 | 覆盖内容 |
|------|---------|
| 连接管理 | http.Transport 连接池配置 |
| 重试策略 | 指数退避 + Full Jitter + Retry-After 支持 |
| 认证 | Bearer Token / HMAC 签名 / OAuth2 自动刷新 / mTLS |
| 限流 | 客户端 Token Bucket（golang.org/x/time/rate） |
| 可观测 | logging transport / OTel trace inject |
| 分页 | 泛型 PageIterator（cursor / page-number） |
| gRPC | Dial 连接复用 / 重试拦截器 / OTel 拦截器 |
| 测试 | httptest.Server mock / 重试行为验证 |

**触发关键词**：

```
api client  http client wrapper  sdk client  grpc client
retry logic  circuit breaker  rate limit client  oauth2 client
api authentication  request signing  paginated api
client interceptor  go sdk  third-party api  client with retry
exponential backoff  client timeout  connection pool
api mock testing  call an API
```

**典型提问示例**：

```
❯ 帮我写一个 Go HTTP 客户端，支持指数退避重试和限流

❯ 如何封装一个带 HMAC 签名认证的 API 客户端？

❯ 写一个通用分页迭代器，支持 cursor 翻页，用 Go 泛型实现

❯ Go gRPC 客户端如何配置重试拦截器？支持 503/504 自动重试

❯ 如何用 httptest.Server 测试 API 客户端的重试逻辑？

❯ OAuth2 Token 自动刷新在 Go http.Client 中如何实现？
```

---

## 触发原理详解

### 自动触发（Claude Code）

Claude Code 在每次对话开始时会扫描 `~/.claude/skills/*/SKILL.md` 的 frontmatter：

```yaml
---
name: ebpf-dev
description: >-
  ... TRIGGER when: user mentions ebpf, bpf, kprobe ...
  DO NOT TRIGGER for: pure Go networking without eBPF ...
---
```

**匹配逻辑**：
1. 将用户输入与 `description` 中 `TRIGGER when:` 后的关键词做语义匹配
2. 命中后将整个 SKILL.md 内容注入系统 prompt
3. `DO NOT TRIGGER for:` 用于消歧，避免错误触发

**优先级规则**：
- 多个 Skill 同时匹配时，Claude 会合并使用（如同时开发 eBPF + Go 服务）
- `DO NOT TRIGGER` 中明确排除的场景优先级更高

### 手动调用（Claude Code）

即使未自动触发，也可以用斜杠命令强制激活：

```bash
/ebpf-dev 帮我写一个 kprobe 监控网络连接
/golang-service 帮我重构这个服务的错误处理
/api-client 帮我为这个 REST API 写 Go SDK
```

### 在 Cursor 中使用

将 SKILL.md 内容作为 `.cursorrules` 或 Cursor Rules（Project Rules）使用：

```bash
# 在项目根目录创建 .cursorrules（选择对应场景）
cp ~/.claude/skills/ebpf-dev/SKILL.md .cursorrules

# 或者使用 Cursor 的 Project Rules（推荐）
mkdir -p .cursor/rules
cp ~/.claude/skills/ebpf-dev/SKILL.md .cursor/rules/ebpf-dev.mdc
cp ~/.claude/skills/golang-service/SKILL.md .cursor/rules/golang-service.mdc
cp ~/.claude/skills/api-client/SKILL.md .cursor/rules/api-client.mdc
```

在 Cursor 中，Rules 会持续注入到所有对话上下文中，无需手动触发。

---

## 使用示例集

### 场景 A：从零创建 eBPF 进程监控项目

```
你：帮我用 cilium/ebpf 创建一个完整的进程监控项目，
    监控 execve 调用，输出 pid/ppid/comm/filename，
    要求兼容 5.8+ 内核，用 ring buffer

Claude（自动触发 ebpf-dev）：
→ 输出完整的 .bpf.c（内核态）
→ 输出 loader.go（用户态加载、attach、ringbuf 读取）
→ 输出 main.go（优雅退出）
→ 输出 Makefile（generate + build）
→ 说明内核要求与测试方法
```

### 场景 B：Go 微服务脚手架

```
你：帮我创建一个 Go HTTP 微服务脚手架，
    包含 Prometheus 指标、slog 日志、优雅关闭、健康检查，
    并给出 Dockerfile 和 K8s Deployment

Claude（自动触发 golang-service）：
→ 输出标准目录结构
→ 输出 main.go（优雅启停）
→ 输出 metrics 中间件
→ 输出 Dockerfile（多阶段 distroless）
→ 输出 k8s/deployment.yaml（含 preStop + probe）
```

### 场景 C：第三方 API SDK 封装

```
你：帮我封装一个调用 GitHub API 的 Go 客户端，
    支持 Bearer Token 认证、限流（60 req/min）、
    自动重试 5xx、分页列出所有 repos

Claude（自动触发 api-client）：
→ 输出 Client 结构体 + Option 模式
→ 输出 bearerTransport 认证
→ 输出 Retrier（指数退避 + Retry-After 支持）
→ 输出限流配置（rate.NewLimiter）
→ 输出分页迭代器（PageIterator[Repo]）
→ 输出 httptest mock 测试
```

---

## 版本与更新

| Skill | 版本 | 最后更新 | 适用范围 |
|-------|------|---------|---------|
| ebpf-dev | v1.0 | 2026-04 | cilium/ebpf v0.15+, kernel 5.4-6.x |
| golang-service | v1.0 | 2026-04 | Go 1.21+, K8s 1.28+ |
| api-client | v1.0 | 2026-04 | Go 1.21+ (泛型), gRPC v1.60+ |
