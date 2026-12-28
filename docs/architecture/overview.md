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

- 服务端提供 /help、/healthz 和 /api/v1 下的资源。前端使用 Unix 秒与 YYYY-MM-DD 日期，并携带浏览器的 IANA 时区。详见[接口概览](../../README.md#api-概览)。
- 定时日程按区间相交查询，全天日程按日期定位。取消与进入回收站使用不同字段。永久删除会级联移除提醒。详见[设计决策](../../README.md#核心设计决策)。
- 数据格式由 meta 表记录，迁移在事务中运行。升级与回退前请阅读[版本与数据迁移](../../README.md#版本与数据迁移)。

Go 根据可信代理提供的 `X-Forwarded-Prefix` 生成入口 HTML 中的 `app-base` 和静态资源地址。前端统一从该标记解析应用内路径，避免从当前页面层级推断挂载点。
