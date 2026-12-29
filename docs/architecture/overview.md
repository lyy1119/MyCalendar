# 系统架构与源码索引

[开发指南](../../DEVELOPMENT.md) · [部署与发布](deployment.md) · [维护规范](../development/coding-standards.md)

## 运行边界（2026-12-28）

[入口](../../cmd/mycalendar/main.go) 加载配置、打开 SQLite、执行迁移并装配 HTTP 服务。进程收到退出信号后关闭 HTTP 服务和数据库。浏览器维护当前视图、筛选和编辑草稿，Go 判定业务规则，SQLite 保存日程、提醒和分类。服务无内置登录，访问控制由部署侧提供。

| 任务 | 实现 | 核对位置 |
| --- | --- | --- |
| 环境变量、时区与监听 | [config](../../internal/config/config.go) | [配置测试](../../internal/config/config_test.go) |
| 页面、导航和 API | [App](../../web/src/App.tsx)、[地址解析](../../web/src/paths.ts)、[请求](../../web/src/api.ts) | [浏览器验证](../../web/e2e/verify.mjs) |
| 前端嵌入和深链接 | [webui](../../internal/webui/webui.go) | [静态服务测试](../../internal/webui/webui_test.go) |
| HTTP 路由、参数、错误 | [api](../../internal/api/api.go)、[query](../../internal/api/query.go) | [接口测试](../../internal/api/api_test.go) |
| 日期窗口与日程规则 | [calendar](../../internal/calendar/range.go)、[service](../../internal/service/service.go) | [窗口测试](../../internal/calendar/range_test.go)、[业务测试](../../internal/service/service_test.go) |
| 分类、提醒 | [分类](../../internal/service/categories.go)、[提醒](../../internal/service/reminders.go) | [分类测试](../../internal/api/categories_test.go)、[提醒测试](../../internal/api/reminders_test.go) |
| 存储与数据库格式 | [store](../../internal/store/store.go)、[迁移](../../internal/store/migrate.go) | [存储测试](../../internal/store/store_test.go)、[迁移测试](../../internal/store/migrate_test.go) |

## 接口和数据约定（2026-12-28）

- 服务端提供 /help、/healthz 和 /api/v1 下的资源。前端使用 Unix 秒与 YYYY-MM-DD 日期，并携带浏览器的 IANA 时区。详见[接口概览](api.md)。
- 定时日程按区间相交查询，全天日程按日期定位。取消与进入回收站使用不同字段。永久删除会级联移除提醒。详见[设计决策](calendar.md)。
- 数据格式由 meta 表记录，迁移在事务中运行。升级与回退前请阅读[版本与数据迁移](migrations.md)。

Go 根据通过来源策略和路径校验的 `X-Forwarded-Prefix` 生成入口 HTML 中的 `app-base` 和静态资源地址。前端统一从该标记解析应用内路径，没有可用前缀时，按 Go 收到的路径深度生成相对地址，浏览器保留外部挂载目录。

[界面与字段映射](frontend.md) · [容器部署](docker.md)

## 项目结构

```
cmd/mycalendar/          程序入口：配置加载、优雅退出、HTTP 服务装配
web/                     前端源码（React + TypeScript + FullCalendar）
  ├── src/paths.ts       挂载目录、页面路径与 API 地址
  ├── src/api.ts         API 客户端（时间一律 Unix 秒，附带浏览器时区）
  ├── src/eventMapping.ts API / FullCalendar / 编辑弹窗三方的字段互转
  ├── src/time.ts        时区与本地时间字符串工具
  ├── src/components/    日历面板、编辑弹窗、侧栏（含分类显示列表）、分类页面
  └── e2e/               可选的浏览器端验证
internal/webui/          内嵌并托管前端产物（webui_embedded 构建标签）
internal/api/            HTTP 层：路由、中间件、请求解析、错误映射
  ├── api.go             服务器装配、中间件（恢复/日志/CORS）、响应与错误信封
  ├── query.go           查询参数解析（tz、range/date、from/to、过滤、分页）
  ├── events.go          日程各接口的处理器（含取消、回收站、永久删除）
  ├── categories.go      分类各接口的处理器
  └── help.go            /help 文档的数据结构与 Markdown 渲染
internal/service/        领域层：校验与规范化（"字段该如何理解"都在这里）
  └── categories.go      分类的名称/颜色规范化、display 的默认值，以及默认分类的规则
internal/store/          SQLite 持久化：增删改查、区间查询
  ├── categories.go      分类表的读写；删分类时把其下日程移回 0
  └── migrate.go         数据库格式版本与按主版本迁移的步骤表（改大版本时改这里）
internal/calendar/       时区相关的日历窗口计算（日/周/月/自定义）
internal/model/          与表结构一一对应的类型（Category 含 display），以及 Optional / EventView
internal/config/         环境变量配置
internal/apperr/         错误分类（校验错误、参数错误、未找到）
```

数据表（在需求给定的基础上，只增加了分类相关的内容与索引）：

- `events`：`id, title, notes, start_at, end_at, is_all_day, event_date, is_task, is_completed, location, created_at, updated_at, category_id, canceled, deleted`
- `reminders`：`id, event_id, remind_at, created_at`
- `categories`：`id, name, color, display`（`color` 存 `#rrggbb` 文本；`display` 为 1/0，表示侧栏是否显示；`0` 默认，其余自增，id 不会为负）

索引：`events(start_at)`、`events(end_at)`、`events(event_date)`、`events(is_all_day, is_task, is_completed)`、`events(category_id)`、`events(deleted)`、`reminders(event_id)`、`reminders(remind_at)`。

`location` 与 `category_id` 是给 `events` 后加的列：`ALTER TABLE` 只能往表尾追加，所以 `currentSchema` 里也把它们放在最后，否则"全新库"和"迁移来的库"列顺序不同（有一条测试专门比对两者的列集合与顺序）。`categories.display` 不需要这样处理——它是在 1→2 这一步**还没发布**时直接写进建表语句的（`categories` 表本来就是这一步新建的）。

数据库格式版本记在 `meta` 表的 `format_version` 上（`v1.0.0` 之前用的是 `PRAGMA user_version`，现在那个值只是历史遗留，不再读取）。迁移在启动时自动进行，每一步一个事务、与版本号同时提交，因此中途中断只会重来而不会留下半迁移的库。重复启动幂等；若数据库来自更新的版本会拒绝启动。规则与改法见[版本与数据迁移](migrations.md)。

SQLite 连接使用 WAL 日志模式、`busy_timeout=5000`，并为每个连接启用外键约束（`foreign_keys` 是连接级设置，因此写在 DSN 里以确保连接池中每个连接都生效）——这是"永久移除日程"时能级联清理提醒的前提（"删除"只设置 deleted 标志，不删行，所以不涉及级联）。
