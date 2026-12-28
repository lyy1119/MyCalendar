# 开发环境与源码构建

[使用与安装](../../README.md) · [开发指南](../../DEVELOPMENT.md) · [架构索引](../architecture/overview.md)

## 快速开始

```bash
# 构建前端 + 后端，产出内嵌了界面的单个二进制
make build

# 只构建后端（不需要 Node 工具链，但不含界面）
# make build-backend

# 运行（默认监听 :8080，数据库为当前目录下的 mycalendar.db）
./mycalendar

# 指定时区与地址
MYCAL_TZ=Asia/Shanghai MYCAL_ADDR=127.0.0.1:8080 MYCAL_DB=/var/lib/mycalendar/data.db ./mycalendar
```

打开 <http://127.0.0.1:8080/> 即是日历界面。前后端分离开发时用 `make dev`：后端在 :8080，Vite 开发服务器在 :5173 并把 `/api`、`/help`、`/healthz` 代理到后端，改前端代码即时热更新。

## 前端构建与内嵌

```bash
make web-install   # cd web && npm ci
make web           # 类型检查 + 打包到 internal/webui/dist
make build         # 上面两步 + go build -tags webui_embedded
```

`webui_embedded` 是构建标签：不带该标签时 `internal/webui` 仍能编译，只是访问 `/` 会返回一页说明（告诉你如何构建前端），因此**没有 Node 环境也能 `go build` 和 `go test`**。构建产物不入库，`.gitignore` 已忽略 `internal/webui/dist/`。

## 开发与运行环境版本

下表是**实际用于开发与验证**的版本。为避免依赖漂移导致的问题，建议保持一致；`go.mod` 中 `go` 指令声明的是最低要求（`1.26.0`），等于或高于它的工具链均可构建。

| 项目 | 版本 | 说明 |
|---|---|---|
| 操作系统 | Debian GNU/Linux 12 (bookworm) | 开发环境 |
| 架构 | linux/amd64 (x86_64) | |
| **Go 工具链** | **go1.27.2** | 官方稳定版；`go.mod` 最低要求 `go 1.26.0` |
| **SQLite 驱动** | **modernc.org/sqlite v1.60.1** | 纯 Go 实现，**无需 CGO** |
| SQLite 引擎版本 | 3.53.4 | 由上述驱动内嵌，运行时可用 `select sqlite_version()` 查看 |
| CGO | 不需要（`CGO_ENABLED=0` 可正常构建运行） | 便于交叉编译到内网目标机 |
| HTTP 框架 | 标准库 `net/http` | 使用 Go 1.22+ 的 `ServeMux` 方法 + 通配符路由，无第三方路由依赖 |
| 时区数据库 | 内嵌 `time/tzdata` | 部署机不需要安装 tzdata |
| 测试 | 标准库 `testing` + `net/http/httptest` | 无第三方断言库 |
| **Node.js** | **v24.20.0** | 仅构建前端时需要；后端不受影响 |
| **npm** | **11.19.0** | 仓库内含 `package-lock.json`，请用 `npm ci` |
| **React** | **19.3.0** | 前端框架 |
| **FullCalendar** | **6.1.21** | 日历组件（core / react / timegrid / daygrid / interaction，版本必须一致） |
| **Vite** | **8.3.4** | 前端构建工具 |
| **TypeScript** | **5.9.3** | 类型检查 |
| 浏览器验证（可选） | Playwright + Chromium | 仅 `web/e2e` 使用，不参与常规构建 |

### 依赖清单

直接依赖只有一个（`go.mod` 中其余均为其间接依赖）：

```
github.com/lyy1119/MyCalendar
└── modernc.org/sqlite v1.60.1   (直接依赖)
    ├── modernc.org/libc v1.77.1
    ├── modernc.org/mathutil v1.7.1
    ├── modernc.org/memory v1.12.1
    ├── github.com/dustin/go-humanize v1.0.1
    ├── github.com/google/uuid v1.6.0
    ├── github.com/mattn/go-isatty v0.0.24
    ├── github.com/ncruces/go-strftime v1.0.0
    ├── github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec
    └── golang.org/x/sys v0.48.0
```

**为什么选 `modernc.org/sqlite` 而不是 `mattn/go-sqlite3`**：两者都是成熟社区库，但前者是纯 Go 实现，不需要 CGO 与 gcc，交叉编译到不同架构的内网目标机时无需准备 C 交叉工具链，产物是单个静态可执行文件。代价是构建时间略长、二进制体积略大，对个人日历场景没有实际影响。

## 后续开发方向

以下为待评估事项，未纳入发布计划。

- 提醒的实际调度与推送（当前只存不发）。
- WebSocket / SSE 推送变更，供客户端实时刷新。
- 重复日程（需要在表上增加 recurrence 规则字段）。
- 跨多天的全天事件（需要为全天引入结束日期字段）。
- 拖拽改期（当前刻意关闭，编辑统一走弹窗）。
- 分类排序与拖拽调整顺序（现在按 id 升序）。
- 多分类/标签（当前刻意保持"一个日程一个分类"）。
