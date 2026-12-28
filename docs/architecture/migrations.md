# 版本与数据迁移

[使用与安装](../../README.md) · [开发指南](../../DEVELOPMENT.md) · [架构索引](../architecture/overview.md)

## 版本号的含义

版本号是 `主.次.补丁`，**完全由你打的 tag 决定**（见[发布流程](deployment.md)）。CI 不递增、不猜测，推 main 执行测试和构建，不发布。

**规则：只要改动了数据库格式，就必须升主版本号。** 反过来不成立——有时候只是改了 API 也会升主版本，那种情况下**不需要写迁移**。

当前格式是 **3**（本版新增；`v2.0.0`/`v2.0.1` 是格式 2）。`FormatVersion = 3`，迁移表里第三步就是它：给 `events` 加 `canceled` 与 `deleted`，把格式 2 里靠 `category_id = -1` 表示"已删除"的日程落到默认分类并**标记为已取消**（`canceled = 1`，不是丢进回收站），然后删掉那一行 `-1 分类`。

注意这带来一个跨版本后果：**`v1.x` 的库不能直接升到本版**。格式 1 差了两个大版本，"逐个大版本"的规则会拒绝启动，必须先跑一遍 `v2.x`（它会把库升到格式 2），再升本版。

> **请跳过 `v3.0.0`，用 `v3.0.1` 或更高。** `v3.0.0` 里那条 2→3 迁移有个缺陷：它把格式 2 用作"已删除"标记的日程（`category_id = -1`）当成"进了回收站"（`deleted = 1`）处理。正确做法是把它们放回默认分类并**标记为已取消**（`canceled = 1`）——`v3.0.1` 就是这么做的。
>
> 从 `v2.x` 直接升到 `v3.0.1` 是安全的，不需要经过 `v3.0.0`。
>
> 已经用 `v3.0.0` 升过的库需要注意：格式号同样是 3，所以 `v3.0.1` **不会**自动重跑那一步，那些日程会留在回收站里。确认回收站里没有你后来自行丢进去的东西后，可以一次性修正：
>
> ```sql
> -- 先看会改到哪些行
> SELECT id, title, updated_at FROM events WHERE deleted = 1;
> -- 确认无误后再执行：把它们放回日历并标记为已取消
> UPDATE events SET canceled = 1, deleted = 0 WHERE deleted = 1;
> ```
>
> 如果回收站里混着你后来真的丢弃的日程，用 `updated_at` 或标题先区分，再只更新旧的那些。

## 升级前必读：只能逐个主版本升级

> ## ⚠️ 只能逐个大版本升级，不能跳版本
>
> 数据库只能从**上一个主版本**升级到当前主版本。例如现在要从 `v0.1.0` 升到 `v1.0.0`，直接升可以；但将来从 `v1.x` 跳到 `v3.x` **会被拒绝启动**，必须先跑一遍 `v2.x`。
>
> 原因：每一步迁移只在它紧邻的上一个版本上开发和测试过。跨版本串联执行等于把没测过的路径串起来跑，出问题就是数据问题。
>
> 被拒绝时启动会失败并明确告诉你该先跑哪个版本，**不会**动你的数据：
>
> ```
> mycalendar: database format 1 cannot be upgraded straight to 3: this project
> upgrades one major version at a time. Run the release for each intermediate
> major version, in order, before starting this one
> ```

## 迁移是怎么工作的

启动时自动进行，不需要手工执行任何命令：

1. 打开数据库，读 `meta` 表里的 `format_version`
2. 没有这个表或没有这个值 → 认为是很久以前（`v1.0.0` 之前）写的库，格式按 `0` 处理
3. 比当前版本旧 → 执行对应迁移，**每一步都在一个事务里完成，并同时更新版本号**；中途断电或被杀，下次启动会从原状态重来，不会留下半迁移的库
4. 等于当前版本 → 什么都不做（所以每次启动都会检查，重复启动是安全的）；唯一例外是内置分类 `0 默认`：它属于 API 契约而不是用户数据，万一库里没有它（迁移被打断、手工改过文件），启动时会用 `INSERT OR IGNORE` 补回，并把仍停在旧默认值的行改成当前默认值；你给它改过的名字和颜色不受影响
5. 比当前版本新 → 拒绝启动，提示你升级服务端而不是降级

数据库格式版本与当前二进制的对应关系写在 `internal/store/migrate.go` 顶部的注释里。

## 改大版本时要动的地方

迁移是按版本号排好的模块化列表，就在 `internal/store/migrate.go`：

```go
// FormatVersion 必须与发布的主版本号保持一致
const FormatVersion = 3

// migrations[i] 把格式从 i 升到 i+1
var migrations = []step{
    {from: 0, to: 1, notes: "add events.location", apply: ...},
    {from: 1, to: 2, notes: "add categories, and events.category_id", apply: ...},
    {from: 2, to: 3, notes: "canceled and deleted on events; the deleted category is retired",
        apply: func(ctx, tx) error {
            // ALTER TABLE 只能追加，所以两列排在最后；currentSchema 里顺序一致
            // 旧版用 category_id = -1 表示"已删除" → 落到默认分类 + canceled = 1
            // 然后删掉 -1 这行分类，-1 从此不再是合法 id
            return nil
        }},
}
```

上一步（格式 1 → 2）是分类那次的迁移，可以当作写迁移的模板：`categoriesSchema` 与 `seedCategories` 同时被"建全新库"和"升旧库"两条路径调用，**同一条 SQL 只写一次**，两边因此天然一致。内置分类的种子数据也走这条路径，所以老库升级后同样有 `-1` 和 `0`。

升主版本时：

1. 把 `FormatVersion` 改成新的主版本号
2. 在 `migrations` 末尾加一条 `{from: 旧, to: 新, ...}`
3. **格式真的变了** → 写 `apply`：注意 `ALTER TABLE` 只能往表尾追加列，所以 `currentSchema` 里也要把新列放在末尾，否则"全新库"和"迁移来的库"结构会不一致（有一条测试专门比对这两者，不一致会直接失败）
4. **格式没变**（只是改了 API 之类）→ `apply: nil`，并且 `notes` 要写清楚是"无格式变化"。留空是**刻意的**，不是忘了写

`apply: nil` 的步骤仍然会把版本号往前推，所以"某个主版本没有格式变化"这件事会被如实记录下来。

> 写迁移时请遵守：**永远不要修改或删除已经发布过的步骤**。那些步骤已经在别人的库里执行过了，改它只会让新旧库产生分歧。要修正就在后面追加新的步骤。
