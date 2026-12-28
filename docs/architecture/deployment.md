# 构建、发布与部署

[开发指南](../../DEVELOPMENT.md) · [CI 工作流](../../.github/workflows/build.yml)

```mermaid
flowchart TD
  Ref["main / PR / 手动分支 / v* 标签"] --> Guard["检查引用与计算版本"]
  Guard --> Test["测试"]
  Test --> Build["平台构建"]
  Guard --> Web["Web Dist"]
  Web --> Build
  Build --> Art["归档 Actions 产物"]
  Art --> Tag{"合法标签 push?"}
  Tag -->|否| End["仅保留产物"]
  Tag -->|是| Release["生成发布说明、校验和与 Release"]
  Release --> Image["GHCR linux/amd64"]
```

## 产物与发布（2026-12-28）

普通构建使用规范化的分支名或 PR 引用和短 SHA。发布只接受 push 到 main 历史提交的 `vX.Y.Z` 标签。可执行文件和镜像版本沿用去掉 v 的数字版本，Go 通过 `-X main.version` 注入。

- Node 24 运行 npm ci、可选测试、TypeScript 和 Vite。输出目录为 `internal/webui/dist`。四个构建任务下载同一次 Web Dist 并以 `webui_embedded` 标签编译 `./cmd/mycalendar`。
- Linux 和 Windows 各有 amd64 与 arm64 两个包。Linux tar.gz 内为权限 0755 的 mycalendar，Windows ZIP 内为 mycalendar.exe。下载单个系统包即可运行。
- 发布任务读取 `docs/release-notes/vX.Y.Z.md` 和安装模板，未写版本说明时会警告。发布四个归档及 SHA256SUMS.txt，并使用现有 Dockerfile 从同一提交构建 GHCR 镜像。仅发布任务有 contents 和 packages 写权限。无自动生产部署。

## 代理部署与恢复（2026-12-28）

直接运行时访问根目录。若由代理挂载到 `/app/calendar/`，入口使用末尾斜杠，代理将该前缀下所有路径转发到同一 Go 服务，并移除前缀。浏览器按当前目录解析 Vite 资源。页面启动后固定 URL 基址，切换视图时复用。用 `/app/calendar/healthz` 检查服务，再测试分类、回收站和浏览器前进后退。

程序读取 [MYCAL 配置](../../README.md#配置项)。容器数据目录为 /data。更新前停止服务并备份 SQLite 文件及其 WAL、SHM 文件。更换程序后核对健康检查和日程数据。回退时停止新程序，保留当前数据副本，再恢复原程序和匹配的备份。数据库格式变化先查阅[迁移规则](../../README.md#版本与数据迁移)。

## 构建产物清理

Actions 按构建批次保留最近 3 次产物（含本次），所有分支、标签和 PR 共用名额。单份产物最长保留 14 天，Release 附件不受影响。 `cleanup.yml` 在构建开始和结束时分别检查，按启动时间排序，只删除 `build.yml` 已结束批次的旧产物。并行构建期间可能暂时超过 3 批。
