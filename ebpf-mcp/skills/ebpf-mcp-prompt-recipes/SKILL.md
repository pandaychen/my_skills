# Skill: ebpf-mcp-prompt-recipes（prompts + tool chaining 配方）

## 适用场景（TRIGGER）

- 需要把常见操作固化为 prompt 配方（先 info → 再 load → attach → stream）
- 需要复用仓库现有 prompt（`show_system_info`）或扩展 prompts

## 已有 Prompt

- `show_system_info`：封装了 `info`

## 推荐配方

### 配方：环境探测 + kprobe 加载 + attach + 采样

1. `info`：确认内核/BTF/挂载点
2. `load_program`：从 `/tmp/kprobe_test.o` 加载并拿到 `program_id`
3. `attach_program`：`attach_type=kprobe`，`target=sys_execve`
4. `stream_events`：duration 5s，max_events 10

> 参考端到端脚本：`scripts/test-ebpf-mcp-server.sh`

## 如何新增 Prompt（维护者）

1. 新增 `internal/prompts/<name>.go`
2. 在 `init()` 里 `RegisterPrompt(types.Prompt{...})`
3. 通过 `tools.CallTool("<tool>", ...)` 复用 tool 输出

