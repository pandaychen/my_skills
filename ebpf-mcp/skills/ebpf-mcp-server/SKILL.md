# Skill: ebpf-mcp-server（启动、鉴权、发现）

## 适用场景（TRIGGER）

- 需要把 `ebpf-mcp` 以 MCP server 方式跑起来（stdio/http）
- 需要配置 Bearer token 鉴权与 MCP metadata discovery
- 需要为 Cursor/Claude CLI/MCP Inspector 提供接入说明

## 关键约束

- HTTP 模式需要 `Authorization: Bearer <token>`
- MCP endpoint 实际是 `POST /mcp`（见 `cmd/ebpf-mcp/main.go`）

## 启动方式

### stdio（默认）

- 使用 `-t stdio`（或不传 `-t`）

### http（推荐集成）

- `-t http -port 8080`
- token：环境变量 `MCP_AUTH_TOKEN`，或让 server 自动生成并在启动日志打印

## 发现（metadata）

- `GET /.well-known/mcp/metadata.json`
  - 返回 `entrypoint_url`（应指向 `http://localhost:<port>/mcp`）

## 常见问题

- **401 Unauthorized**：缺失或错误的 `Authorization: Bearer ...`
- **entrypoint_url 不对**：检查静态 metadata 与运行时 metadata 是否一致（参考 `docs/skills/30-schema-and-contracts.md`）

