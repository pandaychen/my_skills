# Tool：attach_program（Attach 到 hook）

实现：`internal/tools/attach_program.go` → `internal/ebpf/AttachProgram(...)`

## 1. 语义

把已加载的 eBPF program attach 到一个内核 hook（例如 kprobe/tracepoint/xdp/cgroup）。

## 2. 输入参数（当前实现：legacy 扁平参数）

当前 `internal/tools/attach_program.go` 解析的是**扁平参数**：

- `program_id`（int，必填）
- `attach_type`（string，必填）：`xdp|kprobe|kretprobe|tracepoint|cgroup`
- `target`（string，可选）：接口名/函数名/tracepoint 名称/cgroup 路径等（取决于 attach_type）
- `pin_path`（string，可选）：pin link 的路径
- `options`（object，可选）：额外参数（例如 flags/priority）

## 3. 调用示例：kprobe(sys_execve)

```json
{
  "jsonrpc": "2.0",
  "id": 5,
  "method": "tools/call",
  "params": {
    "name": "attach_program",
    "arguments": {
      "program_id": 133,
      "attach_type": "kprobe",
      "target": "sys_execve"
    }
  }
}
```

## 4. 输出

成功时（以实现返回为准）：

- `success`
- `tool_version`
- `link_id`（可能存在）
- `pin_path`（可能存在）
- `message`

失败时：

- 可能返回 `success=false` + `message`
- 也可能直接返回 error（当前实现会在解析失败时返回 error）

## 5. 与 `docs/schema.json` 的差异

`docs/schema.json` 中的 `attach_program_input` 采用 `attachment.oneOf` 的结构化参数（xdp/tracepoint/kprobe 分支）。当前实现为扁平参数；对齐策略见 `30-schema-and-contracts.md`。

