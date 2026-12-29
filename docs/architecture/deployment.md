# 构建、发布与部署

[开发指南](../../DEVELOPMENT.md) · [Docker 部署](docker.md) · [CI 工作流](../../.github/workflows/build.yml)

```mermaid
flowchart TD
  Ref["main / PR / 手动分支 / v* 标签"] --> Guard["检查引用与计算版本"]
  Guard --> Test["测试"]
  Test --> Build["平台构建"]
  Guard --> Web["Web Dist"]
  Web --> Build
  Build --> OCI["验证双架构 OCI 镜像"]
  OCI --> Art
  Build --> Art["归档 Actions 产物"]
  Art --> Tag{"合法标签 push?"}
  Tag -->|否| End["仅保留产物"]
  Tag -->|是| Release["生成发布说明、校验和与 Release"]
  Release --> Image["GHCR linux/amd64 + linux/arm64"]
```

## 产物与发布（2026-12-28）

普通构建使用规范化的分支名或 PR 引用和短 SHA。发布只接受 push 到 main 历史提交的 `vX.Y.Z` 标签。可执行文件和镜像版本沿用去掉 v 的数字版本，Go 通过 `-X main.version` 注入。

- Node 24 运行 npm ci、可选测试、TypeScript 和 Vite。输出目录为 `internal/webui/dist`。四个构建任务下载同一次 Web Dist 并以 `webui_embedded` 标签编译 `./cmd/mycalendar`。
- Linux 和 Windows 各有 amd64 与 arm64 两个包。Linux tar.gz 内为权限 0755 的 mycalendar，Windows ZIP 内为 mycalendar.exe。下载单个系统包即可运行。
- 发布任务读取 `docs/release-notes/vX.Y.Z.md` 和安装模板，未写版本说明时会警告。发布四个程序包、mycalendar.oci.tar 及 SHA256SUMS.txt。Dockerfile 的 packaged 阶段复用两个 Linux 程序包，校验镜像索引后上传 docker-multiarch 产物，发布时直接将同一镜像的全部架构复制至 GHCR。仅发布任务有 contents 和 packages 写权限。无自动生产部署。

## 代理部署与恢复（2026-12-28）

同一构建可直连或挂载在 `/app/calendar`。代理需将该路径及子路径转发给同一 Go 服务，剥离前缀并覆盖客户端传入的 `X-Forwarded-Prefix`，值为 `/app/calendar`。根目录代理应删除此头。保留查询参数和业务请求头。合法前缀生效时入口有无尾斜杠均可。

未设置 `MYCAL_TRUSTED_PROXIES` 或设为 `*` 时，接受任意来源的合法前缀，仅用于生成页面和资源地址，不用于认证。面向不受信任客户端的入口代理应覆盖或删除客户端提供的前缀，避免页面加载错误的同源资源。可设置逗号分隔的 IP 或 CIDR 白名单，只检查直连地址。例如 AuthDock → Caddy → MyCalendar 时，填写 MyCalendar 看到的 Caddy 地址。显式空值禁用该头。

前缀最多 256 字节，使用斜杠分隔，每段只允许英文字母、数字、点、下划线、波浪号和连字符，不能使用单独的点或双点。缺失、重复、非法或来源不可信时，忽略该头并根据上游路径层级生成相对地址。此时请使用带尾斜杠的入口，例如 `/app/calendar/`。Go 只在返回入口 HTML 时写入应用目录和资源地址。单独托管 Web Dist 时需由静态服务器完成同样的替换才能支持任意深层链接。

检查挂载目录下的 healthz、分类、回收站和浏览器前进后退。

程序读取 [MYCAL 配置](../../README.md#配置项)。容器数据目录为 /data。更新前停止服务并备份 SQLite 文件及其 WAL、SHM 文件。更换程序后核对健康检查和日程数据。回退时停止新程序，保留当前数据副本，再恢复原程序和匹配的备份。数据库格式变化先查阅[迁移规则](migrations.md)。

## 构建产物清理

Actions 按构建批次保留最近 3 次产物（含本次），所有分支、标签和 PR 共用名额。单份产物最长保留 14 天，Release 附件不受影响。 `cleanup.yml` 在构建开始和结束时分别检查，按启动时间排序，只删除 `build.yml` 已结束批次的旧产物。并行构建期间可能暂时超过 3 批。

### 跨主机 Docker 排查

旧版 Compose 可能仍指定回环地址或旧白名单。要使用新默认值，在原服务的 `environment` 下改为 `MYCAL_TRUSTED_PROXIES: "*"`，或删除该配置并确保容器内没有此变量。更新镜像后保留数据卷，运行 `docker compose up -d --force-recreate mycalendar`。

用 `docker inspect mycalendar --format '{{range .Config.Env}}{{println .}}{{end}}' | grep '^MYCAL_TRUSTED_PROXIES='` 核实容器内配置。在浏览器打开 `/app/calendar/`，查看入口响应。前缀生效时 app-base 是 `/app/calendar/`，相对模式下是 `./`。两种模式都应从 `/app/calendar/assets/` 加载脚本和样式。
