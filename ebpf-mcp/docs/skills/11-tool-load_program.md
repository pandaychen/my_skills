# Tool：load_program（加载 eBPF object）

实现：`internal/tools/load_program.go` → `internal/ebpf/LoadProgram(...)`

## 1. 语义

加载 `.o`（ELF）到内核，返回 program/map 的元信息。支持：

- `source.type = file`：从本地路径加载
- `source.type = data`：从 base64 blob 加载
- `source.type = url`：当前 `internal/tools/load_program.go` 会把 `url` 视作“文件路径”并转换为 `file`（实际下载/读取能力以 `internal/ebpf` 实现为准）

> 风险提示：当前工具在输入缺失时会“补默认值”（例如默认 `/tmp/kprobe.o`、默认 `KPROBE`）。这对安全/可预期性不友好，建议在调用侧始终显式给齐必填字段。

## 2. 输入参数（实现内联 schema）

- `source`（object）
  - `type`：`file|data|url`
  - `path`：当 `type=file` 必填
  - `blob`：当 `type=data` 必填（base64）
  - `url`：当 `type=url` 必填（实现会转成 file path）
  - `checksum`：可选，格式 `sha256:<64hex>`
- `program_type`：`XDP|KPROBE|TRACEPOINT|CGROUP_SKB`
- `section`：可选
- `btf_path`：可选
- `constraints`：可选
  - `max_instructions`（int）
  - `allowed_helpers`（string[]）
  - `verify_only`（bool）

## 3. 调用示例：从文件加载

```json
{
  "jsonrpc": "2.0",
  "id": 4,
  "method": "tools/call",
  "params": {
    "name": "load_program",
    "arguments": {
      "source": {
        "type": "file",
        "path": "/tmp/kprobe_test.o"
      },
      "program_type": "KPROBE"
    }
  }
}
```

## 4. 调用示例：base64（verify-only）

```json
{
  "jsonrpc": "2.0",
  "id": 8,
  "method": "tools/call",
  "params": {
    "name": "load_program",
    "arguments": {
      "source": {
        "type": "data",
        "blob": "<base64_elf>"
      },
      "program_type": "KPROBE",
      "constraints": {
        "verify_only": true
      }
    }
  }
}
```

## 5. 输出

成功时通常包含（字段以实际 `internal/ebpf` 返回为准）：

- `success`
- `tool_version`
- `program_id`
- `maps[]`（map id/fd/type 等）
- `verifier_log`（可选）

失败时可能返回 `success=false` + `ErrorMessage`（当前实现倾向返回结构化结果但不抛出 error，以避免 MCP handler panic）。

