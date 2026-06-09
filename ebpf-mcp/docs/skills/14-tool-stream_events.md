# Tool：stream_events（事件流）

实现：`internal/tools/stream_events.go` → `internal/ebpf/StreamEvents(...)`

## 1. 语义

从 perfbuf/ringbuf 收集事件。该 tool 被注册为 streaming tool（`types.Tool.Stream`），但在 MCP handler 层会把 emit 的事件**收集并聚合**为一次性返回的 JSON 文本（见 `internal/tools/mcp_bridge.go` 的 `handleStreamingTool`）。

因此：对调用方而言，它更像“持续一段时间后返回一个 events 数组”，而不是持续推送 chunk。

## 2. 输入参数（实现内联 schema）

- `source`（object，必填）
  - 允许以下任一字段存在：`program_id` / `link_id` / `map_id`
  - `type`：`ringbuf|perfbuf`（默认 ringbuf）
- `duration`（秒，默认 5，1-300）
- `duration_ms`（毫秒，优先于 duration）
- `max_events`（默认 100，上限 10000）
- `format`：`json|raw|base64`（默认 json）
- `filters`（object，可选）：`event_types/target_pids/min_timestamp/max_events`

## 3. 调用示例

```json
{
  "jsonrpc": "2.0",
  "id": 9,
  "method": "tools/call",
  "params": {
    "name": "stream_events",
    "arguments": {
      "source": {
        "program_id": 133,
        "link_id": 7
      },
      "duration": 5,
      "format": "json",
      "filters": {
        "max_events": 10,
        "event_types": ["kprobe"]
      }
    }
  }
}
```

## 4. 输出

聚合输出通常包含：

- `success`
- `tool_version`
- `events[]`
- `stats`
- `complete`

> 注意：`internal/tools/mcp_bridge.go` 中存在基于 `{"type":"event"}` / `{"type":"status"}` / `{"complete":true}` 的特殊处理逻辑；具体 emit 数据结构以 `internal/ebpf` 的实现为准。

