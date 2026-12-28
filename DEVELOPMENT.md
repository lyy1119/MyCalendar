# MyCalendar 开发指南

部署、备份和首次运行见 [README](README.md)。本文仅作开发入口与导航，专题存于 docs。

## 项目地图

| 开发任务 | 先读 |
| --- | --- |
| 模块、依赖方向、运行时边界、数据流 | [系统架构与源码索引](docs/architecture/overview.md) |
| 构建、发布、部署与恢复 | [发布与部署](docs/architecture/deployment.md) |
| 抽象、职责、依赖决策 | [设计原则](docs/development/principles.md) |
| 文件组织、测试、提交 | [源码组织与维护](docs/development/coding-standards.md) |
| 本地开发与验证 | [构建和依赖](docs/development/build.md) · [测试](docs/development/testing.md) |
| 界面、接口与业务规则 | [前端](docs/architecture/frontend.md) · [API](docs/architecture/api.md) · [日程设计](docs/architecture/calendar.md) |
| 容器部署与数据库升级 | [Docker](docs/architecture/docker.md) · [迁移](docs/architecture/migrations.md) |
| Agent 工作方式 | [AGENTS](AGENTS.md) |

## 从源码运行

使用 go.mod 指定的 Go 工具链、Node.js 24 和 Python 3.10+。在仓库根目录运行：

```sh
go mod download
make build
MYCAL_ADDR=127.0.0.1:8080 MYCAL_DB=./dev.db MYCAL_TZ=Asia/Shanghai ./mycalendar
```

开发时可用 `MYCAL_DB=./dev.db make dev` 启动 Go 和 Vite。前端开发端口 5173，代理 API、帮助及健康检查到 8080。只运行后端可用 `go run ./cmd/mycalendar`。生产库用 MYCAL_DB 指向独立数据目录，其他变量见 [README](README.md#配置项)。

## 验证与发布

先运行 `make web-install`，再运行 `make check` 与 `make test-embed`。可选[浏览器测试](web/e2e/README.md)会修改和删除数据，只能对隔离的临时库运行。

- 修复缺陷前尽量复现，补上能在旧实现失败的回归用例。
- 记录验证条件、结果和未覆盖边界；接口和存储改动核对兼容性。
- 修改运行行为同步 README；结构与数据流变化同步专题，按节标注最近核实日期，只更新核对过的部分。

发行规则见[发布与部署](docs/architecture/deployment.md)。新版本先添加 `docs/release-notes/vX.Y.Z.md`，随代码合入 main；仅在明确要求发布时打标签。

## 已知边界

不提供账号认证，提醒只存储不推送。数据库仅支持逐个主版本升级，参见[升级说明](docs/architecture/migrations.md)。
