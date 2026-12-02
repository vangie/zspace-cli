# Changelog

本文件记录每个已发布版本。GitHub Release 的说明从对应版本的这一节生成，不使用提交标题自动拼出来的列表。

版本号遵循语义化版本。`0.1.x` 仍可能调整命令参数。

## [0.1.5] - 2026-12-03

### 改进

- `docker create` 的 `--volume`、`--env`、`--publish` 可以重复传参，写法与 docker 一致。之前重复传只保留最后一个；值里带逗号也不再被拆开。注意：不再支持逗号分隔的写法。
- `docker load` 和 `docker create --volume` 可以直接写文件接口路径（如 `/sata1/my/data/...`），自动换算成宿主机路径 `/tmp/zfsv3/sata1/<账号编号>/data/...`。已经是宿主机路径的原样保留。账号编号取自客户端登录信息里的 `mountHomeDir`。

### 修复

- TCP 代理探测改为请求 `/_ping`，必须返回 `OK` 才算可达。之前只做 TCP 连接，在 Surge 等透明代理下会误判为可达，导致 `docker ps` 等命令返回代理的 HTML 错误页。现在不可达时会回退到极空间自己的接口。

## [0.1.4] - 2026-11-28

### 新增

- `zspace docker-proxy` — Docker TCP 代理管理（独立于 `zspace docker`，不与标准 Docker 命令冲突）：
  - `zspace docker-proxy setup --yes` — 在 NAS 上启动 `nas-docker-proxy` 容器（2 MB scratch 镜像），绑定 host 网络 12376 端口，启动后自动验证端口可达再返回
  - `zspace docker-proxy teardown --yes` — 停止并删除代理容器
  - `zspace docker-proxy status` — 查看代理容器状态和端口可达性
- `zspace docker logs <容器> [--tail N]` — 读取容器日志，走 `/zdocker/container_logs`，代理可达时自动升级为标准 `docker logs`
- `zspace docker inspect <容器>` — 完整容器 inspect，走 `/zdocker/container_info`
- `zspace docker exec / cp / run / commit / tag / build / stats / top / rename / restart / stop / start / rm` — 代理可达时全部透传给本地 `docker` CLI（`DOCKER_HOST` 自动注入），不可达时 restart/stop/start/rm 自动降级到 zdocker，其余给出明确提示

### 改进

- TCP 代理地址优先级：`--nas-ip` 参数 → `ZS_NAS_IP` 环境变量 → 默认 `192.168.0.72`
- `docker-proxy setup` 启动后等待端口真正可达（最多 10 秒），不再立即返回导致下一条命令失败
- 代理探测超时从 1 秒提高到 2 秒，减少慢速局域网的误判

## [0.1.3] - 2026-10-22

### 修复

- Cloudflare DDNS 不再要求 `--access-id`。极空间页面上这个字段是可选的 ZONE ID，`--access-key` 才是 API Token。只填 Token 时，`zspace ddns add --provider cloudflare` 和 MCP 的 `zspace_ddns_add` 会被拒绝。阿里云和腾讯云的密钥 ID 仍然必填。

## [0.1.2] - 2026-10-22

### 新增

- `zspace docker proxy` 和 `zspace docker proxy-set`。可以查看并修改 Docker 引擎的 HTTP/HTTPS 代理。保存后等待引擎恢复，并核对 `HttpProxy`。
- `zspace docker create` 支持 `--publish`、`--volume`、`--env`、`--network`、`--restart`。
- `zspace docker load` 从 NAS 上的 tar 导入镜像。

## [0.1.1] - 2026-10-22

### 新增

- 极影视和极音乐的只读命令。
- `zspace ddns` 的查看、新增、更新、删除和刷新。列表不输出密钥。

### 修复

- 参数错误在连接 NAS 之前返回，不再先报登录失败。
- Homebrew 配方同时安装 `zspace` 和 `zspace-mcp`。

## [0.1.0] - 2026-10-22

### 新增

- 首个公开版本。覆盖文件、存储、回收站、百度网盘、夸克网盘、下载器、相册，以及 Docker 和 Compose。
- `zspace-mcp` stdio 服务。默认只注册读工具。

[0.1.3]: https://github.com/vangie/zspace-cli/releases/tag/v0.1.3
[0.1.2]: https://github.com/vangie/zspace-cli/releases/tag/v0.1.2
[0.1.1]: https://github.com/vangie/zspace-cli/releases/tag/v0.1.1
[0.1.0]: https://github.com/vangie/zspace-cli/releases/tag/v0.1.0
