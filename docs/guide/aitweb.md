# aitweb

本机在线工具服务。只在回环地址上提供浏览器页面和 JSON API。

发布的二进制是 `aitweb`。工具箱插件命令是 `web`（`ait web …`）。

## 构建

```bash
make build   # → bin/aitweb
./bin/aitweb --help
```

## 用法

```text
aitweb [command]
aitweb serve [--listen addr]
aitweb version
```

无参数时打印帮助，不会自动 `serve`。`version` / `-V` 在进入 Cobra 前处理。

默认监听 `127.0.0.1:8765`。`--listen` 只接受 `127.0.0.1:<port>` 或 `[::1]:<port>`。`localhost`、`0.0.0.0`、`::`、局域网地址或缺端口都会拒绝启动。

启动成功后按实际 bind 地址打印 URL：IPv4 为 `http://127.0.0.1:<port>`，IPv6 为 `http://[::1]:<port>`。

## 页面与 API

浏览器打开 `http://127.0.0.1:8765`。页面左侧按 Kind 列出已注册工具，可按标题或 ID 过滤；右侧是当前工具的工作区。工具页按 Spec 生成表单，并用 `fetch` 发送 `Content-Type: application/json`。切换工具时左侧导航保持不动。

| 路径 | 作用 |
|------|------|
| `GET /` | 共用壳；右侧提示从左侧选择工具 |
| `GET /tools/{id}` | 共用壳；右侧为该工具的 schema 驱动表单 |
| `GET /api/v1/tools` | 已注册工具及 Spec |
| `GET /api/v1/tools/{id}` | 单个 Spec |
| `POST /api/v1/tools/{id}/run` | 执行工具 |
| `GET /healthz` | 存活检查，正文 `ok` |

内置工具：

- `time.convert`：在 Unix 秒、Unix 毫秒、RFC3339 与 `2006-01-02 15:04:05` 之间转换。`from=auto` 时，去掉可选负号后的 10 位纯数字按 Unix 秒，13 位按 Unix 毫秒。无时区的日期时间按请求里的 `timezone` 解释，未传则按 `Local`。
- `json.format`：把 JSON 文本格式化为 `pretty` 或 `minify`。
- `codec.base64`：对文本做标准 Base64 编码或解码。
- `hash.sha256`：计算文本的 SHA-256 十六进制摘要。

## 访问控制

服务只绑回环地址。所有路由校验 `Host`（去掉端口后只能是 `127.0.0.1`、`::1` 或 `localhost`）。若请求带 `Origin`，必须是回环 `http` 源；`https` 与 `null` 拒绝。`POST .../run` 只接受 `application/json`（允许 `charset`）。不返回 CORS 许可头。首期没有 token 或登录。

Agent Loop 不会自动执行 `web`。`web serve` 是常驻 HTTP 服务，不在 Agent 工具箱执行白名单中。
