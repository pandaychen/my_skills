# Prompts

Prompts 在本项目中是“工具调用配方”的一种封装，便于 MCP client 直接获取可执行的消息结构。

## 1. show_system_info

实现：`internal/prompts/show_system_info.go`

- Prompt ID：`show_system_info`
- 行为：内部调用 tool `info`，并把输出作为 prompt result 返回

## 2. 如何扩展 prompts

新增一个 prompt 的典型方式：

1. 在 `internal/prompts/` 下新增 `xxx.go`
2. 在 `init()` 中 `RegisterPrompt(types.Prompt{...})`
3. 确保 `cmd/ebpf-mcp/main.go` 已调用 `prompts.RegisterAllWithMCP(mcpServer)`（已存在）

