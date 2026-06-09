# Tool：info（系统/内核信息）

实现：`internal/tools/info.go` → `internal/ebpf/InspectSystemInfo()`

## 1. 语义

- **只读**：返回与 eBPF 相关的环境信息（内核/架构/BTF/挂载点等）
- **幂等**：同一环境重复调用应返回同类信息（可能随系统状态变化）

## 2. 输入参数

该 tool 的输入 schema 为空对象：

- arguments：`{}`

## 3. 调用示例（MCP tools/call）

请求（HTTP `/mcp`）的 `params` 形态（参考脚本）：

```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "method": "tools/call",
  "params": {
    "name": "info",
    "arguments": {}
  }
}
```

## 4. 输出

当前实现返回的结构由 `internal/ebpf/info.go` 决定；MCP 层会把结果序列化为字符串（tool result 的 `content[0].text`）。

