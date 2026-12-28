# HTTP API

[使用与安装](../../README.md) · [开发指南](../../DEVELOPMENT.md) · [架构索引](../architecture/overview.md)

## API 概览

完整且详尽的文档在运行时的 **`GET /help`**——那里是与实现同步的唯一权威版本（测试会校验文档列出的接口真实存在、以及文档中的限额与代码常量一致）。下表只是索引。

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/` | 日历前端（单页应用，兜底任何非 API 路径） |
| GET | `/api` | 服务信息与接口索引（JSON，供程序/agent 使用） |
| GET | `/help` | 完整 API 文档（JSON；`Accept: text/plain` 返回 Markdown） |
| GET | `/healthz` | 存活与数据库健康检查 |
| POST | `/api/v1/events` | 新建日程 |
| GET | `/api/v1/events` | 按日/周/月或自定义区间查询 |
| GET | `/api/v1/events/{id}` | 查询单个日程（含提醒） |
| PATCH | `/api/v1/events/{id}` | 部分更新 |
| POST | `/api/v1/events/{id}/cancel` | 取消事项：仍在日历上，划掉显示；`PATCH {"canceled":false}` 撤销 |
| DELETE | `/api/v1/events/{id}` | 移到回收站（`deleted=1`）：离开所有列表，行还在，可 `PATCH {"deleted":false}` 恢复 |
| POST | `/api/v1/events/{id}/delete_forever` | 真正删行（连提醒一起删）；**只允许回收站里的日程**，否则 409 `not_in_trash` |
| GET | `/api/v1/reminders` | 查询提醒（可按 `event_id` 与时间窗过滤——客户端轮询"该提醒了"用它）。**已取消日程的提醒默认不返回**，要查用 `include_canceled=true`；**回收站里日程的提醒任何参数都不返回** |
| POST | `/api/v1/reminders` | 给已存在的日程添加提醒 |
| GET | `/api/v1/reminders/{id}` | 查询单个提醒 |
| PATCH | `/api/v1/reminders/{id}` | 修改提醒时间 |
| DELETE | `/api/v1/reminders/{id}` | 删除单个提醒（不动日程） |
| GET | `/api/v1/categories` | 列出全部分类（含内置的 `0 默认`） |
| POST | `/api/v1/categories` | 新建分类，id 自增且从 1 开始 |
| GET | `/api/v1/categories/{id}` | 查询单个分类 |
| PATCH | `/api/v1/categories/{id}` | 改分类的名称、颜色或显示开关 |
| DELETE | `/api/v1/categories/{id}` | 删除分类，其下的日程移回「默认」（0）；`0` 返回 409 |

日程字段包含 `title`、`notes`、`location`（地点）、起止时间、`is_all_day`、`is_task`、`is_completed`、`canceled`、`deleted`、`category_id` 与 `reminders`；分类字段是 `id`、`name`、`color`（`#rrggbb`）与 `display`（侧栏是否显示，存库的展示偏好，不是权限）；约定：日历日期为 `YYYY-MM-DD` 字符串；所有区间**左闭右开** `[start, end)`；请求体中出现**未定义字段会直接报错**（避免拼写错误被静默忽略）；错误统一为 `{"error":{"code":...,"message":...,"details":[...]}}`。

时间戳的**输入**有三种等价写法，**存储**始终是 UTC 基准的 Unix 秒，不会因为你用哪种写法而改变：

| 写法 | 例子 | 含义 |
|---|---|---|
| Unix 秒 | `1773205200` | 绝对瞬时 |
| 带偏移的 RFC3339 | `"2026-03-11T13:00:00+08:00"` | 绝对瞬时，与 `tz` 无关 |
| 不带偏移的本地时间 | `"2026-03-11T13:00"` | **按本次请求的 `tz` 解释** |

响应里除了 `start_at`/`end_at`（Unix 秒）之外，还给出 `start_at_local`/`end_at_local`（同一瞬时在本次请求 `tz` 下渲染的 RFC3339）。`from`/`to` 查询参数接受同样的三种写法。

列表接口的过滤参数：`category_id`（只看某个分类，0 是默认分类、不会为负）、`deleted=true|false`（`true` 只列回收站、`false` 只列正常日程、省略则隐藏回收站）、`canceled`（只看已取消/未取消）、`is_task`、`is_completed`、`q` 配合 `q_field=title|location|notes|date`（默认标题；`date` 时 `q` 必须是 `YYYY-MM-DD`）、`limit`/`offset`。`display` **不参与服务端过滤**——它是给人看的偏好，前端据此隐藏某些分类。

提醒列表对两种状态的处理不一样，因为它们的含义不同：

- **已取消**：这件事不会发生了，提醒本来就是噪音，所以默认不返回；`include_canceled=true` 可以取回（给那些想显示全部东西的客户端）。取消状态本身不影响提醒的存在，取消再撤销后提醒会重新出现。
- **回收站**：日程已经离开日历、正在等删除，`/api/v1/reminders` **任何参数都不会返回**它的提醒——没有"打开"的开关。

`/api/v1/reminders/{id}` 仍然按 id 返回单条提醒（取不取消都一样），与"日程本身仍可按 id 读到"保持一致。

路由分工：`/` 归前端（任何非 `/api` 开头的路径都会返回前端外壳，这样前端路由刷新不会 404），`/api/*` 归机器，未知的 `/api/*` 路径仍然返回 JSON 404 而不会被前端吞掉。JSON 版的接口索引位于 `/api`（原先在 `/`，前端接管根路径后迁移）。

## 请求示例

查看文档：

```bash
# JSON 版（供程序解析）
curl -s http://127.0.0.1:8080/help

# Markdown 版（供人阅读）
curl -s -H 'Accept: text/plain' http://127.0.0.1:8080/help
```

最小示例：

```bash
# 新建日程
curl -s -X POST 'http://127.0.0.1:8080/api/v1/events?tz=Asia/Shanghai' \
  -H 'Content-Type: application/json' \
  -d '{"title":"牙医","start_at":1773205200,"end_at":1773208800}'

# 查今天
curl -s 'http://127.0.0.1:8080/api/v1/events?tz=Asia/Shanghai'

# 查某一天
curl -s 'http://127.0.0.1:8080/api/v1/events?range=day&date=2026-03-11&tz=Asia/Shanghai'

# 查某一周 / 某一月
curl -s 'http://127.0.0.1:8080/api/v1/events?range=week&date=2026-03-11&tz=Asia/Shanghai'
curl -s 'http://127.0.0.1:8080/api/v1/events?range=month&date=2026-03-11&tz=Asia/Shanghai'

# 修改：把日程标记为"任务"并置为已完成
# （is_completed 只对 is_task=true 的日程有意义，否则服务端会把它规范化为 false）
curl -s -X PATCH 'http://127.0.0.1:8080/api/v1/events/1' \
  -H 'Content-Type: application/json' -d '{"is_task":true,"is_completed":true}'

# 取消：仍在日历上，只是划掉
curl -s -X POST -o /dev/null -w '%{http_code}\n' 'http://127.0.0.1:8080/api/v1/events/1/cancel'

# 移到回收站：离开所有列表，行还在
curl -s -X DELETE -o /dev/null -w '%{http_code}\n' 'http://127.0.0.1:8080/api/v1/events/1'

# 从回收站恢复
curl -s -X PATCH 'http://127.0.0.1:8080/api/v1/events/1' \
  -H 'Content-Type: application/json' -d '{"deleted":false}'

# 永久删除：只对回收站里的日程有效（先 DELETE 再这条）
curl -s -X POST -o /dev/null -w '%{http_code}\n' 'http://127.0.0.1:8080/api/v1/events/1/delete_forever'

# 新建分类，把日程放进去
curl -s -X POST 'http://127.0.0.1:8080/api/v1/categories' \
  -H 'Content-Type: application/json' -d '{"name":"工作","color":"#1a73e8"}'
curl -s -X PATCH 'http://127.0.0.1:8080/api/v1/events/1' \
  -H 'Content-Type: application/json' -d '{"category_id":1}'

# 侧栏里不显示这个分类（display 存库；不影响数据，只是不画）
curl -s -X PATCH 'http://127.0.0.1:8080/api/v1/categories/1' \
  -H 'Content-Type: application/json' -d '{"display":false}'

# 列出回收站
curl -s 'http://127.0.0.1:8080/api/v1/events?range=week&tz=Asia/Shanghai&deleted=true'

# 只列某个分类
curl -s 'http://127.0.0.1:8080/api/v1/events?range=month&tz=Asia/Shanghai&category_id=1'
```
