# Skill: ebpf-mcp-tools-load-attach（load_program/attach_program）

## 适用场景（TRIGGER）

- 需要把 `.o`（ELF）加载到内核并获取 `program_id`
- 需要把 program attach 到 kprobe/tracepoint/xdp/cgroup

## 前置条件

- 通常需要 root 或相应 capability（取决于内核与系统配置）
- 建议先调用 `info` 确认 BTF/环境信息

## load_program

### 文件加载（推荐）

```json
{
  "jsonrpc": "2.0",
  "id": 4,
  "method": "tools/call",
  "params": {
    "name": "load_program",
    "arguments": {
      "source": {"type": "file", "path": "/tmp/kprobe_test.o"},
      "program_type": "KPROBE"
    }
  }
}
```

### base64（verify-only）

```json
{
  "jsonrpc": "2.0",
  "id": 8,
  "method": "tools/call",
  "params": {
    "name": "load_program",
    "arguments": {
      "source": {"type": "data", "blob": "<base64_elf>"},
      "program_type": "KPROBE",
      "constraints": {"verify_only": true}
    }
  }
}
```

## attach_program

### legacy 扁平字段（当前实现支持）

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

### 结构化 attachment（若实现已对齐 docs/schema.json）

```json
{
  "jsonrpc": "2.0",
  "id": 5,
  "method": "tools/call",
  "params": {
    "name": "attach_program",
    "arguments": {
      "program_id": 133,
      "attachment": {
        "type": "kprobe",
        "params": {
          "function": "sys_execve",
          "retprobe": false,
          "offset": 0
        }
      }
    }
  }
}
```

