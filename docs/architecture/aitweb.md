# aitweb 实现说明

## 包分层

```text
cmd/web/main.go
  → internal/web（包名 aiweb：Run、ExecuteWriters、help）
       → internal/web/serve
       → internal/web/server
       → internal/web/tools（RegisterAll）
       → internal/web/tool
       → internal/web/aitrun
       → internal/web/syscmd
       → internal/web/outcap
       → internal/web/ui
       → helpdoc / errhint / aitplugin / toolname
```

插件命令名是 `web`（`toolname.Web`）。二进制名是 `aitweb`（`toolname.AITWeb`）。官方发现使用内嵌 manifest：`internal/pkg/aitplugin/manifests/aitweb/plugin.json`。

`internal/web` 及其子包可以导入 `internal/pkg/*`，不得导入 `internal/ssh`、`internal/img`、`internal/log`、`internal/host`、`internal/ait`。外部 AiT 工具一律经插件发现执行。共享常量在叶子包 `internal/web/webconst`，避免 `server` / `serve` 反向导入 `aiweb`。

## 路由

| argv | 路由 |
|------|------|
| 空 / `-h` / `--help` / `help` | `WriteRootHelp` |
| `-V` / `--version` / `version` | `version.Version()`（进入 Cobra 之前） |
| `ait-plugin-manifest` | 内嵌 manifest JSON |
| `serve` | Cobra 命令，无 OCP registry |
| 其他 | errhint + Try |

`serve` 启动时调用 `tools.RegisterAll`，并 `aitplugin.Discover` 一次。之后新装的插件要重启服务才可见。`aitweb` 不得调用 `pluginbin.SetRunner`。

## 在线工具

每个工具实现 `tool.Tool`：`Spec` 与 `Run`。`Kind` 只能是 `builtin`、`external_ait` 或 `external_sys`。重复 ID 或非法 Kind 注册失败。HTTP 路由按 ID 查找，不按工具名 `switch`。

新增工具：

1. 内置：`internal/web/tools/builtin/<id>/`
2. 外部 AiT：`internal/web/tools/external/ait/<id>/`，并改 `aitrun` 白名单
3. 外部非 AiT：`internal/web/tools/external/sys/<id>/`，并改 `syscmd` 白名单
4. 在 `tools.RegisterAll` 登记
5. 补该工具测试

当前注册 `time.convert`、`json.format`、`codec.base64`、`hash.sha256`。`aitrun` 与 `syscmd` 产品白名单为空。两者都传入空 stdin，并用 `internal/web/outcap` 截断超过上限的 stdout/stderr。`aitrun` 把目标插件名写入 `AIT_PLUGIN_CMD`。

`GET /` 与 `GET /tools/{id}` 返回同一份壳页面。左侧导航读取 `/api/v1/tools`，右侧按路径显示欢迎说明或 schema 表单。

## HTTP

回环 bind 校验只在 `server/listen.go`。请求 `Host` / `Origin` 校验只在 `server/guard.go`。页面失败返回 HTML；`/api/` 失败返回 `{"error":"..."}`。收到中断后 Shutdown。
