# boos-helper Go backend

用于接收扩展采集的职位数据，存储到 PostgreSQL，并提供查询、向量相似度查询和 MCP 服务。

## 1. 环境变量

- `DATABASE_URL`（必填）
- `HTTP_ADDR`（可选，默认 `:8080`）

## 2. 初始化数据库

```bash
psql "$DATABASE_URL" -f migrations/001_init.sql
```

> 需要安装 `pgvector` 扩展（本迁移会执行 `CREATE EXTENSION IF NOT EXISTS vector`）。

## 3. 启动 HTTP API

```bash
go run ./cmd/api
```

### API

- `POST /api/v1/jobs/batch`：批量写入/更新职位。
- `GET /api/v1/jobs?q=&city=&brand=&limit=&offset=`：结构化查询。
- `POST /api/v1/jobs/embedding`：写入某职位 embedding。
- `POST /api/v1/jobs/similar`：向量相似度查询。

## 4. 启动 MCP（stdio JSON-RPC）

```bash
go run ./cmd/mcp
```

支持方法：

- `initialize`
- `tools/list`
- `tools/call`
  - `query_jobs`
  - `similar_jobs`

请求示例（单行 JSON）：

```json
{"jsonrpc":"2.0","id":1,"method":"initialize"}
```

```json
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"query_jobs","arguments":{"q":"前端","limit":5}}}
```
