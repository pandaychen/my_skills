# 运行 ebpf-mcp Server（stdio/http）与鉴权

## 1. 运行模式

入口：`cmd/ebpf-mcp/main.go`

- **stdio**：适用于 CLI/本地集成（默认）
- **http**：适用于 Cursor/Claude CLI/MCP Inspector

## 2. HTTP 模式端点

当以 `-t http` 启动时：

- **MCP endpoint**：`POST /mcp`
- **metadata discovery**：`GET /.well-known/mcp/metadata.json`

> 注意：仓库里 `cmd/ebpf-mcp/static/mcp/metadata.json`（静态文件）与运行时 metadata 可能存在不一致；以运行时 `/mcp` 为准，具体见 `30-schema-and-contracts.md`。

## 3. 鉴权（Bearer token）

HTTP 模式会启用 Bearer token 中间件：

- 若设置了环境变量 `MCP_AUTH_TOKEN`，则使用该 token
- 否则 server 会启动时自动生成 token 并打印

客户端请求必须携带：

- Header：`Authorization: Bearer <token>`

## 4. Session 与协议版本（参考测试脚本）

仓库提供了 `scripts/test-ebpf-mcp-server.sh`，其中体现了常用的 MCP headers：

- `Mcp-Protocol-Version: 2025-03-26`
- `Mcp-Session-Id: <initialize 后返回的 session id>`

不同 MCP client 可能自动处理这些 header；脚本更多用于端到端自测。

