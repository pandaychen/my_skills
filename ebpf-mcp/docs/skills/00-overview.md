# ebpf-mcp Skills 总览

本文档把 `ebpf-mcp` 项目整理为可复用的 “skills”，面向两类读者：

- **使用者（AI/人）**：如何通过 MCP 调用工具（tools）与提示词（prompts）。
- **维护者**：工具注册方式、输入输出契约（schema）、与实现不一致点如何对齐。

## 1. 项目能力边界

`ebpf-mcp` 是一个 Go 实现的 **MCP Server**，对外暴露一组结构化 tools，用于 eBPF 相关的：

- `info`：系统/内核信息探测（只读）
- `load_program`：加载 eBPF object（写操作）
- `attach_program`：把 program attach 到 hook（写操作）
- `inspect_state`：枚举当前状态（只读，当前实现为 mock/演示输出）
- `stream_events`：从 ringbuf/perfbuf 采集事件（流式工具，当前实现聚合为一次性返回）
- `trace_errors`：最小化 trace 示例（只读/演示）

Prompts 目前只有：

- `show_system_info`：内部调用 tool `info`

## 2. 入口与接入方式

### 2.1 MCP（推荐）

Server 入口见 `cmd/ebpf-mcp/main.go`：

- **stdio 模式**：`-t stdio`（默认）
- **HTTP 模式**：`-t http`，对外提供：
  - `GET /.well-known/mcp/metadata.json`
  - `POST /mcp`
  - Bearer token 鉴权（环境变量 `MCP_AUTH_TOKEN` 或自动生成）

### 2.2 自研 JSON-RPC（遗留/并存）

`internal/core/handler.go` 实现了 `initialize`、`tools/list`、`tools/call`、`prompts/list`、`prompts/get` 的 HTTP handler，但当前 `cmd/ebpf-mcp/main.go` **未挂载**该 handler（默认 HTTP 路由是 `mcp-go` 的 `/mcp`）。

## 3. Tool/Prompt 注册机制（维护视角）

- Tools：`internal/tools/*.go` 中 `init()` 调用 `tools.RegisterTool(types.Tool{...})` 注册到 registry；再由 `internal/tools/mcp_bridge.go` 统一桥接到 `mcp-go` 的 `AddTool`。
- Prompts：`internal/prompts/*.go` 中 `init()` 注册到 registry；再由 `internal/prompts/mcp_bridge.go` 桥接到 `AddPrompt`。

## 4. Schema（输入输出契约）

- **实现内联 schema**：每个 tool 的 `types.Tool.InputSchema/OutputSchema`（以实现为准）。
- **规范集合**：`docs/schema.json`（更像“目标契约”，与实现存在不一致，详见 `30-schema-and-contracts.md`）。

## 5. 安全与运行前置

eBPF 操作通常需要 root 或 CAP（取决于内核版本与配置）。文档中的示例默认在具备相应权限的环境执行。

## 6. 推荐阅读顺序

1. `01-server-run-and-auth.md`
2. `10-tool-info.md`
3. `11-tool-load_program.md` + `12-tool-attach_program.md`
4. `14-tool-stream_events.md`
5. `30-schema-and-contracts.md`

