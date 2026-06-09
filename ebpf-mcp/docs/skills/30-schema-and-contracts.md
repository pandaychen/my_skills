# Schema 与契约对齐（实现 vs docs/schema.json）

本项目同时存在两份“schema 信息源”：

- **实现内联 schema**：各 tool 在 `internal/tools/*.go` 的 `InputSchema/OutputSchema`
- **规范集合**：`docs/schema.json`（draft 2020-12），更完整、更结构化

当前它们存在不一致点，本页给出清单与对齐策略。

## 1. metadata entrypoint 不一致

- 静态文件：`cmd/ebpf-mcp/static/mcp/metadata.json` 中 `entrypoint_url` 曾指向 `/rpc`
- 运行时：`cmd/ebpf-mcp/main.go` 暴露的是 `/mcp`

**对齐策略**：以运行时 `/mcp` 为准，修正静态 metadata。

## 2. attach_program 输入结构不一致（重点）

### 2.1 docs/schema.json（更结构化）

`attach_program_input` 使用：

- `program_id`
- `attachment.oneOf`：`xdp|tracepoint|kprobe` 分支，每个分支都有 `params` 对象

### 2.2 当前实现（legacy 扁平字段）

`internal/tools/attach_program.go` 当前解析：

- `program_id`
- `attach_type`
- `target`
- `pin_path`
- `options`

### 2.3 对齐策略

为兼容历史调用与更结构化的 schema，推荐：

- **实现同时支持两种输入形态**（优先解析 `attachment`，否则回退 legacy）
- `docs/schema.json` 允许 `oneOf`：结构化 `attachment` 或 legacy 扁平字段

## 3. inspect_state/system 字段细节

`internal/tools/inspect_state.go` 当前返回演示数据（例如固定 id/name、`kernel_version` 用 `runtime.GOARCH` 代替），与 `docs/schema.json` 的“真实系统信息”语义存在差距。

**对齐策略**：文档中明确“当前为 mock/演示”，未来替换为真实枚举实现后再对齐 schema 细节。

