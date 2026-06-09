# Skill: ebpf-mcp-tools-readonly（info/inspect_state/trace_errors）

## 适用场景（TRIGGER）

- 想先探测 eBPF 环境是否可用（内核、BTF 等）
- 想列出当前 eBPF 状态（演示/联调）
- 想运行最小 tracing 示例（演示/联调）

## 可用工具

- `info`：只读环境探测
- `inspect_state`：只读状态枚举（当前实现为 mock 输出）
- `trace_errors`：只读 tracing 演示

## 调用模板（MCP tools/call）

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "info",
    "arguments": {}
  }
}
```

## 注意事项

- `inspect_state` 目前返回演示数据，不应作为生产级真实观测结果。

