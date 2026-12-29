# Docker 部署

[使用与安装](../../README.md) · [开发指南](../../DEVELOPMENT.md) · [架构索引](../architecture/overview.md)

三阶段构建：Node 编译前端 → 前端产物 `go:embed` 进 Go 二进制 → **只把二进制放进 `scratch`**。最终镜像里没有 shell、没有包管理器、没有 libc、没有 `time/tzdata` 之外的任何时区文件。

```bash
# 构建
docker build -t mycalendar .

# 运行（数据放在命名卷里，重建容器不丢）
docker run -d --name mycalendar -p 127.0.0.1:8080:8080 -v mycalendar-data:/data mycalendar

# 或者直接用 CI 发布的镜像（不用本地编译，也不会卡在 go mod download）
docker run -d --name mycalendar -p 127.0.0.1:8080:8080 -v mycalendar-data:/data \
  ghcr.io/lyy1119/mycalendar:latest

# 或者用 compose：先从模板复制一份，见下
cp docker-compose.yml.template docker-compose.yml
docker compose up -d --build
```

打开 <http://127.0.0.1:8080/>。

### 用 compose 部署

仓库里只版本化**模板** `docker-compose.yml.template`，真正的 `docker-compose.yml` 在 `.gitignore` 里。所以先复制一份再改：

```bash
cp docker-compose.yml.template docker-compose.yml
${EDITOR:-vi} docker-compose.yml   # 按需改宿主目录、时区、版本号

make deploy        # 先拉取 CI 发布的镜像，拉不到就本地构建
docker compose logs -f              # 看启动日志，确认生效的地址/数据库/时区
```

**默认是从 ghcr 拉取已发布的镜像**（`pull_policy: missing`：本地有就用本地的，没有就拉）。拉取需要能访问 ghcr 并具备该包的读取权限；拿不到就走 `make deploy` 的本地构建分支，不影响使用。

**「拉取失败就本地构建」这件事 Compose 自己做不到。** 它的 `pull_policy` 只有 `always` / `never` / `missing` / `build` 四个值，没有「先拉、拉不到再构建」；直接 `docker compose up` 在拉取失败时就是报错退出——这正是你遇到的那个现象。所以这一步放在了 `make deploy` 里：

```bash
docker compose pull --quiet && docker compose up -d   # 拉到了就用镜像
# 否则
docker compose up -d --build                          # 拉不到就本地编译
```

模板里的 `build:` 段是为此保留的。如果你不想碰 registry，把 `pull_policy` 改成 `build` 即可完全本地构建；想每次都去 registry 确认最新，改成 `always`。

**为什么是模板而不是直接给一份 `docker-compose.yml`**：部署相关的改动（数据库放哪个宿主目录、时区、版本号、端口）都是本机的事，不该进版本库，也不该在每次 `git pull` 时冲突。把模板入库、把实际文件忽略掉，`git pull` 就永远不用管它。

模板里几处常用的改动点都写了注释：

| 想改什么 | 改模板里的哪一段 |
|---|---|
| 数据库落到宿主机目录 | `volumes:` 里换成绑定挂载那一行（见下一节） |
| 端口 | `ports:` |
| 时区 | `MYCAL_TZ`（镜像默认已是 `Asia/Shanghai`） |
| 版本号 | `build.args.VERSION`，或构建时传 `BUILD_VERSION=`（见后） |
| 跨域来源 | `MYCAL_CORS_ORIGINS`，默认 `*`；本服务无鉴权，谨慎放宽 |

`.gitignore` 忽略 `docker-compose.yml` 还有个附带好处：万一你把宿主路径、内网地址甚至口令写进了 `environment:`，也不会被 `git add` 带上去。

### 镜像发布（CI）

[构建工作流](../../.github/workflows/build.yml) 在 main 推送、面向 main 的 PR 和手动分支运行时执行检查、构建和归档。可在 Actions 下载四个平台的程序包、Web Dist 和双架构 OCI 归档。最近三次构建共用保留名额，每份产物最多保留 14 天，Release 附件不受影响。

仅推送指向 main 历史的 `vX.Y.Z` 标签时发布。发布前将同名版本说明放在 `docs/release-notes/`。CI 拼接安装说明，生成 SHA256SUMS.txt，发布四个程序包、双架构 OCI 归档和 GitHub Release，并将 linux/amd64 和 linux/arm64 双架构镜像推送到 GHCR，保留版本号、latest 和短 SHA 标签。详见[发布与回退](deployment.md)。

### 构建时连不上网

`docker compose up -d --build` 时报这种错：

```
failed to solve: process "/bin/sh -c go mod download" did not complete successfully: exit code: 1
```

**这是网络问题，不是 Dockerfile 的问题。** 而且这行本身没用——真正的原因（DNS 解析失败、TLS 报错、连接超时）在它上面的几行里。先看完整输出：

```bash
docker compose build --no-cache --progress=plain 2>&1 | grep -B 20 "go mod download"
```

两种常见原因，症状一样：

**一、`proxy.golang.org` 在你的网络里不通**（国内最常见）。Go 默认的模块代理是 `proxy.golang.org`，被墙时会直接失败。改用镜像：

```bash
docker compose build --build-arg GOPROXY=https://goproxy.cn,direct
# 或直接 docker build：
docker build --build-arg GOPROXY=https://goproxy.cn,direct -t mycalendar .
```

模板里 `build.args.GOPROXY` 已经默认写成 `https://goproxy.cn,direct`，所以**从模板复制出来的 compose 不用额外做什么**；想回到官方代理就设 `GOPROXY=`。镜像代理同时代理校验和数据库（sumdb），所以 `GOSUMDB` 不用动。

**二、宿主机要走代理才能上网，但构建容器没有代理。** 这时宿主能通、容器不通，表现完全一样。把代理导出到 shell 即可，模板会转发：

```bash
export HTTPS_PROXY=http://10.0.0.1:8080
docker compose up -d --build
```

（`HTTP_PROXY` / `HTTPS_PROXY` / `NO_PROXY` 三个都已接到 Dockerfile 的构建参数上；它们只作用于构建阶段，**不会进最终镜像**——最终阶段是 scratch，不继承任何环境变量。）

先自查一下网络：

```bash
docker run --rm golang:1.27-alpine sh -c \
  "apk add --no-cache curl >/dev/null && curl -sS -o /dev/null -w '%{http_code}\n' https://proxy.golang.org/"
# 000 或超时 = 不通；200 = 通
```

**想彻底摆脱构建期网络**：在本地 `go mod vendor` 并把 `vendor/` 提交进仓库，再给 Dockerfile 的构建加上 `-mod=vendor`。代价是仓库里多出一份依赖源码，好处是构建完全离线。目前没这么做。

### 镜像内置的默认值

以下默认值都写在 Dockerfile 里，可用 `-e` 或 compose 的 `environment:` 覆盖：

| 变量 | 镜像默认值 | 说明 |
|---|---|---|
| `MYCAL_ADDR` | `:8080` | |
| `MYCAL_DB` | `/data/mycalendar.db` | `/data` 由服务在首次启动时自行创建，所以挂一个空卷即可 |
| `MYCAL_TZ` | `Asia/Shanghai` | **scratch 镜像里没有 `/etc/localtime`**，不显式指定就会是 UTC，所以这里给了一个默认值 |
| `MYCAL_WEEK_START` | `monday` | |
| `MYCAL_LOG_LEVEL` | `info` | |

### 数据库放到宿主机

镜像里数据库固定在 `/data/mycalendar.db`（`MYCAL_DB` 的镜像默认值）。要把它落到宿主机，映射的是**目录 `/data`**，不是那个 `.db` 文件：

```bash
# 方式一：命名卷（compose 默认）。数据在 /var/lib/docker/volumes/<项目名>_mycalendar-data 下，
# 由 Docker 管理，容器重建不丢，但平时不方便直接看到、拷贝。
docker run -d --name mycalendar -p 127.0.0.1:8080:8080 \
  -v mycalendar-data:/data mycalendar

# 方式二：绑定挂载到宿主机目录（想直接看到文件就用这个）
mkdir -p /srv/mycalendar
docker run -d --name mycalendar -p 127.0.0.1:8080:8080 \
  -v /srv/mycalendar:/data mycalendar
# 之后数据库就在 /srv/mycalendar/mycalendar.db

# SELinux 的宿主机（RHEL / Fedora / CentOS）要加 :Z，否则容器没有写权限
docker run -d --name mycalendar -p 127.0.0.1:8080:8080 \
  -v /srv/mycalendar:/data:Z mycalendar
```

用 compose 的话改你复制出来的 `docker-compose.yml` 里的 `volumes:` 即可，模板里两种写法都写好了，取消其中一行：

```yaml
    volumes:
      # - mycalendar-data:/data      # 命名卷（默认）
      - /srv/mycalendar:/data        # 绑定挂载
```

**为什么必须映射目录、不能只映射 `mycalendar.db` 这个文件**：SQLite 用的是 WAL 模式，会在数据库旁边额外维护 `mycalendar.db-wal` 与 `mycalendar.db-shm`。只把 `.db` 单文件挂进去，这两个伴生文件仍然写在容器内部，容器一重建就没了——**已经提交但还在 WAL 里的数据会一起丢**；数据库与其 WAL 分处不同文件系统本身也是隐患。所以宿主机目录里看到三个文件是正常的：

```
/srv/mycalendar/mycalendar.db
/srv/mycalendar/mycalendar.db-wal
/srv/mycalendar/mycalendar.db-shm
```

几点注意：

- 容器以 root 运行（`/data` 需要在首次启动时创建），所以宿主机上生成的这些文件属主是 `root:root`。要用普通用户读写，需自行 `chown`，或预先建好目录并放宽权限。
- 目录不存在时 Docker 会自动创建（属主 root），但建议先手动 `mkdir`，免得权限出乎意料。
- **备份要在容器停止后做，且三个文件一起拷。** 热拷贝一个正在写的 WAL 数据库可能拿到撕裂状态；想在线备份用 `sqlite3 mycalendar.db ".backup backup.db"`。
- 迁移到新机器：整个目录拷过去、路径保持一致即可。
- 想改容器内的文件名可以覆盖 `MYCAL_DB=/data/cal.db`，但通常没必要；改宿主机侧位置请改上面的 `-v`。

### `BUILD_VERSION` 是什么

`docker-compose.yml.template`（即你复制出来的 `docker-compose.yml`）里的 `VERSION: ${BUILD_VERSION:-compose}` 是一个**构建参数**，不是运行时配置：

```
docker-compose.yml 的 BUILD_VERSION
  → Dockerfile 的 ARG VERSION（默认 docker）
    → go build -ldflags "-X main.version=..."
      → 二进制里的 version 字符串
```

它只影响启动日志以及 `/healthz`、`/api`、`/help` 报告的版本号，用来确认线上跑的是哪一次构建。**程序本身从不读取这个名字的环境变量**——运行时真正会读的只有 `MYCAL_ADDR`、`MYCAL_DB`、`MYCAL_TZ`、`MYCAL_WEEK_START`、`MYCAL_CORS_ORIGINS`、`MYCAL_LOG_LEVEL`、`MYCAL_TRUST_PROXY` 这七个。

```bash
# 先确保已经复制过模板（见「用 compose 部署」）
BUILD_VERSION=1.2.3 docker compose up -d --build
curl -s http://127.0.0.1:8080/healthz   # version 字段即 1.2.3

# 不想每次传，也可以改 docker-compose.yml 里的 build.args.VERSION
```

不传则退回 `compose`（compose 构建）或 `docker`（直接 `docker build`）；本地 `make build` 是 `dev`。

> 这里原本叫 `MYCAL_VERSION`，看着和运行时那组 `MYCAL_*` 像一家人，实际是构建期变量，容易误以为要写进 `environment:`。已改名。

几个刻意的取舍：

- **`CGO_ENABLED=0`**：scratch 里没有 libc，动态链接的二进制会因为找不到 ELF 解释器而直接启动失败。纯 Go 的 SQLite 驱动让这一点成为可能。
- **`time/tzdata` 内嵌**：scratch 里没有 `/usr/share/zoneinfo`，具名时区（`Asia/Shanghai` 这类）全靠二进制内嵌的那份数据解析。
- **不声明 `VOLUME`**：那样每次 `docker run` 都会新建一个匿名卷，容器一重建日历就"消失"。改为要求在命令里显式 `-v`。
- **不在镜像里做健康检查**：scratch 没有 shell 也没有 curl，`HEALTHCHECK` 无从写起；请从宿主机探测 `curl -fsS http://127.0.0.1:8080/healthz`。
- **以 root 运行**：`/data` 需要在首次启动时创建，非 root 用户对根目录没有写权限。若你在意这一点，可预先创建好具名卷并改用 `--user`。

`.dockerignore` 会把 `node_modules`、构建产物、本地数据库和文档排除在构建上下文之外——数据库里是真实日程，绝不能被拷进镜像。
