# ebpf-mcp 技术对话记录

> 日期：2026-04-28  
> 会话主题：将 ebpf-mcp 项目整理为通用 skills（文档集 + 可复用 skills），并对齐 schema/metadata  
> 参与方：用户 + GPT-5.2（Cursor Agent）

---

## 会话概要

本次会话目标是通读 `ebpf-mcp` 仓库并把它沉淀为“通用 skills”。实现上我先盘点了 MCP server 的入口、tools/prompts 的注册方式与实际输入输出形态，然后生成两套产物：`docs/skills/` 的团队文档集与 `skills/*/SKILL.md` 的可复用技能集合。最后我修正了静态 metadata 的 entrypoint 路径，并让 `attach_program` 同时兼容结构化 `attachment` 与 legacy 扁平字段，同时更新 `docs/schema.json` 允许两种输入形态。

## 使用的工具/Skills

- 使用的关键工具：文件阅读、代码检索、补丁写入、Go lint 诊断
- 参考的内置规范：保存 QA 记录规范（按 `transcript/` 落盘）

---

## 详细对话记录

### Q1: 读取项目并整理为 skills

**用户提问：**
> 你是一个 ebpf、golang、skills、ai 专家，请仔细阅读这个项目，并把这个项目整理为 skills；整理思路要给出思考过程；如果有疑问先提问。

**分析过程：**

- 先读仓库根目录与 README，确认这是一个 Go 实现的 MCP server（`cmd/ebpf-mcp/main.go`），核心能力是 `info/load_program/attach_program/inspect_state/stream_events/trace_errors`。
- 盘点 tools/prompts 的注册桥：
  - tools：`internal/tools/tools.go`（registry）+ `internal/tools/mcp_bridge.go`（桥接到 mcp-go `AddTool`）
  - prompts：`internal/prompts/prompts.go`（registry）+ `internal/prompts/mcp_bridge.go`（桥接到 `AddPrompt`）
- 识别两套并行接入路径：
  - 推荐的 MCP `/mcp`（main.go 使用 `NewStreamableHTTPServer`）
  - 遗留的自研 JSON-RPC handler（`internal/core/handler.go`）更偏 `/rpc`，但 main.go 未挂载
- 为避免产物形态跑偏，向用户确认：
  - “通用 skills”最终希望同时输出 **文档集** 与 **可复用 skills**（用户选择 both）
  - QA 落盘位置严格为 `<repo>/transcript/`

**结论/输出：**

生成了两套 skills 产物，并对齐不一致点（详见“生成的产物清单”）。

---

### Q2: 发现并修正 schema/metadata 不一致

**用户提问：**
> Implement the plan as specified.

**分析过程：**

- 静态 metadata：`cmd/ebpf-mcp/static/mcp/metadata.json` 的 `entrypoint_url` 指向 `/rpc`，但实际 HTTP MCP endpoint 是 `/mcp`。
- `attach_program`：`docs/schema.json` 采用结构化 `attachment.oneOf`，但实现 `internal/tools/attach_program.go` 解析 legacy 扁平字段 `attach_type/target/...`。
- 采取“兼容优先”的策略：
  - 实现侧优先解析 `attachment`，否则回退 legacy
  - schema 侧允许 `oneOf`：`attachment` 或 legacy `attach_type`

**结论/输出：**

- 修正 `metadata.json`：`entrypoint_url` → `/mcp`
- 修正 `attach_program`：支持结构化 `attachment` + legacy 扁平字段
- 更新 `docs/schema.json`：`attach_program_input` 允许两种输入形态

---

## 生成的产物清单

| # | 文件名 | 类型 | 说明 |
|---|--------|------|------|
| 1 | `docs/skills/00-overview.md` | 文档 | Skills 总览、能力边界、接入方式 |
| 2 | `docs/skills/01-server-run-and-auth.md` | 文档 | server 运行与鉴权说明 |
| 3 | `docs/skills/10-tool-info.md` | 文档 | `info` 调用与语义 |
| 4 | `docs/skills/11-tool-load_program.md` | 文档 | `load_program` 调用与约束 |
| 5 | `docs/skills/12-tool-attach_program.md` | 文档 | `attach_program`（legacy）说明与差异 |
| 6 | `docs/skills/13-tool-inspect_state.md` | 文档 | `inspect_state`（mock）说明 |
| 7 | `docs/skills/14-tool-stream_events.md` | 文档 | `stream_events` streaming 聚合语义 |
| 8 | `docs/skills/15-tool-trace_errors.md` | 文档 | `trace_errors` 说明 |
| 9 | `docs/skills/20-prompts.md` | 文档 | prompts 清单与扩展方式 |
| 10 | `docs/skills/30-schema-and-contracts.md` | 文档 | schema/契约对齐策略与不一致清单 |
| 11 | `skills/ebpf-mcp-server/SKILL.md` | skills | 启动/鉴权/发现 |
| 12 | `skills/ebpf-mcp-tools-readonly/SKILL.md` | skills | 只读工具组合 |
| 13 | `skills/ebpf-mcp-tools-load-attach/SKILL.md` | skills | load+attach 组合（含 attachment 示例） |
| 14 | `skills/ebpf-mcp-tools-stream/SKILL.md` | skills | stream 工具语义与模板 |
| 15 | `skills/ebpf-mcp-prompt-recipes/SKILL.md` | skills | prompt recipes 与 chaining |

## 后续待办

- [ ] 若要彻底收敛 `/rpc` 与 `/mcp` 两套路径，建议明确“以 MCP `/mcp` 为唯一入口”或将 `/rpc` 显式挂载并在文档中说明用途。
- [ ] `inspect_state` 当前为 mock/演示输出；若用于真实观测，需要补齐真实枚举逻辑并进一步细化 schema。

