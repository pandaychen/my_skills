# Skill: ebpf-mcp-tools-stream（stream_events）

## 适用场景（TRIGGER）

- 需要从 ringbuf/perfbuf 收集 eBPF 事件并在一个时间窗口内返回
- 需要设置采样窗口（duration/duration_ms）与事件上限（max_events）

## 关键语义

- `stream_events` 在实现中是 streaming tool（`Tool.Stream`）
- MCP handler 会把 emit 的 events 收集起来，最终以一个 JSON 文本返回（不是持续 chunk 推送）

## 调用模板

```json
{
  "jsonrpc": "2.0",
  "id": 9,
  "method": "tools/call",
  "params": {
    "name": "stream_events",
    "arguments": {
      "source": {"map_id": 45, "type": "ringbuf"},
      "duration_ms": 5000,
      "max_events": 100,
      "format": "json"
    }
  }
}
```

## 常见问题

- **返回 events 为空**：需要确保 program/attach 已成功，且确实有事件写入 buffer。
- **duration 太大/事件太多**：注意 `max_events` 与 `duration(_ms)` 上限，避免一次返回过大。

