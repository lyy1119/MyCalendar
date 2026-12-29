# MyCalendar

MyCalendar 是面向个人和内网的自托管日历。一个可执行文件包含网页和 SQLite 驱动，数据保存在本地。

> **服务没有内置登录。** 能访问服务的人都可以读写和删除日程。下面的示例只监听本机，对外开放前请配置带身份验证的反向代理。

[快速开始](#快速开始) · [配置项](#配置项) · [反向代理](#反向代理) · [升级与备份](#升级与备份) · [文档](#文档)

## 功能

- 在日、4 天和周视图中查看日程。全天日程固定在顶部，跨天日程会出现在覆盖的每一天。
- 点击日程编辑详情，勾选任务完成状态。通过侧栏齿轮管理分类、颜色和显示范围。
- 取消的日程留在日历中并显示删除线。删除的日程进入回收站，可恢复或永久删除。
- 可通过 HTTP API 查询和修改日程。提醒仅保存设置，不发送通知。暂不支持重复日程和跨多天的全天日程。

## 快速开始

以下两种方式任选其一。启动后打开 [日历](http://127.0.0.1:8080/)，或访问 [健康检查](http://127.0.0.1:8080/healthz) 确认服务可用。

### 直接运行

从 [Releases](https://github.com/lyy1119/MyCalendar/releases) 下载适合系统和 CPU 的压缩包。Linux 和 Windows 均提供 amd64 与 arm64 版本。解压后在程序所在目录运行，无需另装前端。

**Linux**

```sh
MYCAL_ADDR=127.0.0.1:8080 MYCAL_TZ=Asia/Shanghai ./mycalendar
```

**Windows PowerShell**

```powershell
$env:MYCAL_ADDR = "127.0.0.1:8080"
$env:MYCAL_TZ = "Asia/Shanghai"
.\mycalendar.exe
```

默认在当前工作目录创建 `mycalendar.db`。长期运行时，建议将 `MYCAL_DB` 指向独立数据目录中的文件。

### Docker

镜像支持 Linux amd64 和 arm64。Actions 的 `docker-multiarch-<版本>` 和 Release 的 `mycalendar.oci.tar` 均包含两个架构。用命名卷保存数据，重建容器时复用同一个卷。

```sh
docker run -d --name mycalendar \
  -p 127.0.0.1:8080:8080 \
  -e MYCAL_TZ=Asia/Shanghai \
  -v mycalendar-data:/data \
  ghcr.io/lyy1119/mycalendar:latest
```

[Docker 部署指南](docs/architecture/docker.md) 包含 Compose、宿主机目录挂载、权限和构建故障排查。

## 配置项

以下为直接运行程序时的环境变量默认值。容器的[内置默认值](docs/architecture/docker.md#镜像内置的默认值)有所不同。

| 变量 | 默认值 | 说明 |
|---|---|---|
| `MYCAL_ADDR` | `:8080` | HTTP 监听地址。内网自用建议 `127.0.0.1:8080` 或明确的网卡地址。 |
| `MYCAL_DB` | `mycalendar.db` | SQLite 文件路径。**首次运行会自动创建数据库文件；若其所在目录不存在，也会自动创建**（目录权限 `0750`）。路径中不能包含 `?` 或 `#`（会与 DSN 语法冲突，启动时明确报错）。 |
| `MYCAL_TZ` | `Local` | 服务默认时区（IANA 名称，如 `Asia/Shanghai`）。请求可用 `tz` 参数覆盖。 |
| `MYCAL_WEEK_START` | `monday` | `range=week` 的起始日，`monday` 或 `sunday`。**只影响 API**：前端自己按 `from`/`to` 取数，日历固定以周一为一周之首，所以改这个变量不会把界面变成周日开头。 |
| `MYCAL_CORS_ORIGINS` | `*` | 允许的跨域来源，逗号分隔；`*` 表示任意来源。 |
| `MYCAL_LOG_LEVEL` | `info` | `debug` / `info` / `warn` / `error`。 |
| `MYCAL_TRUSTED_PROXIES` | `*` | 默认接受所有来源的合法前缀。可指定 IP 或 CIDR，多个值用逗号分隔。显式留空禁用该请求头。 |
| `MYCAL_TRUST_PROXY` | `false` | 预留开关，不控制挂载前缀。 |

启动日志会显示数据库的绝对路径。首次运行自动创建目录和数据库。临时验证可使用 `MYCAL_DB=:memory:`，退出后数据消失。

## 反向代理

直接访问根目录无需设置。子路径入口建议保留末尾斜杠，以便代理前缀未生效时仍可加载相对资源。通过 AuthDock 挂载到 `/app/calendar/` 时，将子域名留空，路径填写 `app/calendar`。AuthDock 剥离前缀并设置 `X-Forwarded-Prefix: /app/calendar`。默认接受任意来源的合法挂载前缀，可通过 `MYCAL_TRUSTED_PROXIES` 限制来源，详见[部署说明](docs/architecture/deployment.md)。

## 升级与备份

**只能逐个主版本升级。** 先停止服务，备份数据库及同目录下存在的 `-wal`、`-shm` 文件，再替换程序或镜像。启动后核对历史日程。回退时使用原程序和对应备份。

升级前请阅读[版本与数据迁移](docs/architecture/migrations.md)和[部署与恢复](docs/architecture/deployment.md)。

## 文档

| 需求 | 入口 |
| --- | --- |
| 使用日历、管理分类和切换外观 | [界面与交互](docs/architecture/frontend.md) |
| 接入其他工具 | [API 与请求示例](docs/architecture/api.md) · [本机接口说明](http://127.0.0.1:8080/help) |
| 从源码构建或参与开发 | [开发指南](DEVELOPMENT.md) · [开发环境](docs/development/build.md) · [测试](docs/development/testing.md) |
| 了解服务内部实现 | [架构与源码索引](docs/architecture/overview.md) · [日程与分类设计](docs/architecture/calendar.md) |
