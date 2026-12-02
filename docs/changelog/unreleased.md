# 未发布

## ait

- 【Changed】裸 `ait`（以及剥离 `--ai-experimental` 后无剩余 argv）打开工具箱 shell（`ait>`），与 `ait shell` 相同。Agent Loop 仅经 `ait agent` 进入。顶层自由文本（例如 `ait list files`）以及不带 `agent` 的前导 `--plain` 返回未知命令提示，并带 `Try: ait agent`。

## aitvid

- 【Added】官方插件 `aitvid`（`vid`）：目录/文件视频 OCR 检索、可选 VLM、`deps --install`、命中关键帧落盘（JPEG + 侧车 + 烧录）。
- 【Changed】`search`/`frames` 目录发现默认不限视频数量（`--max-videos` 默认 0）；仅显式 `N>0` 时超限报错。大目录请酌情加大 `--timeout`。

## aitkeep

- 【Added】`aitkeep serve` 按 `keepalive.yaml` 监管进程，`GET /ping` 的响应正文是 `pong`。

## aihost

- 【Added】`aithost users`：当前会话、成功登录与失败登录（`--kind session|login|failed|all`；`--user` / `--since` / `--limit` / `--json`）。共享库 `internal/pkg/hostlogin`。读 btmp/Security 常需提权；不打印口令。
- 【Added】`aithost users --clear`：仅 Linux 截断已存在的 classic wtmp/btmp（须显式 `--kind login|failed|all`；`--force`；禁 session；macOS unsupported；不做 wtmpdb）。
- 【Added】`aithost net --conn` 列出连接。表上有 PROTO、STATE、LOCAL、REMOTE、PID、PROCESS、AGE 和 CREATED。
