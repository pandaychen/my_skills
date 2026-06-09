# Tool：trace_errors（最小 trace 示例）

实现：`internal/tools/trace_errors.go` → `internal/ebpf/RunTraceErrors()`

## 1. 语义

当前描述为“Attach 到 `sched_switch` 并 trace 2s”，属于演示性质的 tracing tool。

## 2. 输入参数

无（空对象）。

## 3. 调用示例

```json
{
  "jsonrpc": "2.0",
  "id": 10,
  "method": "tools/call",
  "params": {
    "name": "trace_errors",
    "arguments": {}
  }
}
```

