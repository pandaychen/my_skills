# Tool：inspect_state（枚举程序/地图/链接/系统状态）

实现：`internal/tools/inspect_state.go`

## 1. 语义

返回当前 eBPF 状态（programs/maps/links/system）。当前实现包含**演示/模拟数据**（例如固定 id/name），主要用于 MCP 调用链路打通与 UI/客户端联调。

## 2. 输入参数

- `fields`（string[]，可选）：`programs|maps|links|system`
  - 缺省时实现会默认为全部字段
- `filters`（object，可选）：保留字段（当前实现未使用）

## 3. 调用示例

```json
{
  "jsonrpc": "2.0",
  "id": 6,
  "method": "tools/call",
  "params": {
    "name": "inspect_state",
    "arguments": {
      "fields": ["programs", "maps", "links", "system"]
    }
  }
}
```

## 4. 输出

包含：

- `success`
- `tool_version`
- `programs[]/maps[]/links[]/system`

