# ImgRoost

[使用文档](https://gogongxt.github.io/imgroost/) · [版本下载](https://github.com/gogongxt/imgroost/releases) · [私密安全报告](https://github.com/gogongxt/imgroost/security/advisories/new)

一个人管理、公开外链的自托管图床。一个 Go 程序、一份 SQLite 索引、一个普通图片目录。不依赖 PHP、外部数据库或 CDN。

![ImgRoost 上传界面](docs/upload.png)

- 拖拽、粘贴和批量上传，复制直链或 Markdown；可按次转 JPEG / PNG / WebP。
- 图库按日期分组，支持月份筛选、分页、键盘预览、回收和恢复。
- CLI 初始化；密码 + TOTP、一次性恢复码、可选 24 小时受信设备、会话撤销和只上传的 API 令牌。
- 可分别配置管理域名和图片域名。支持 EasyImages 目录迁移，保留相对路径和原文件字节。

**这是公开图床，不是私密相册。** 知道直链的人可以读取图片。原图保留元数据（含 GPS），公开前请自行确认。0.1 是首个验证版本，建议先在新目录试用，不要把生产图库当作可写数据卷。

## Docker 快速体验

在全新的 Linux 目录中，使用 Docker Compose v2。镜像支持 Linux amd64 和 arm64。首次初始化会在终端显示 TOTP 密钥与恢复码，请用验证器手动添加并离线保管，不要发到聊天或日志。

```sh
mkdir imgroost && cd imgroost
curl -fLO https://github.com/gogongxt/imgroost/releases/download/v0.1.0/compose.yaml
sudo install -d -m 700 -o 10001 -g 10001 data
docker compose run --rm imgroost setup
docker compose up -d --wait
```

默认用户名 `admin`，密码由你设置。仅监听宿主机 `127.0.0.1:61022`。在远端服务器试用时，用 `ssh -N -L 61022:127.0.0.1:61022 user@server` 转发，再打开 **http://127.0.0.1:61022**（Host 必须匹配）。试用时生成的链接指向回环地址。**正式上传前**先配置 HTTPS 域名，见[部署、备份与恢复](docs/operations.md)。

如果不能从 GHCR 拉取，在 [Releases](https://github.com/gogongxt/imgroost/releases) 下载对应架构的 `imgroost-docker-ARCH.tar.gz`、`compose.yaml` 和 `SHA256SUMS`。以下为 x86-64 示例，在初始化前执行：

```sh
sha256sum --check --ignore-missing SHA256SUMS
docker load -i imgroost-docker-amd64.tar.gz
```

`imgroost-linux-ARCH.tar.gz` 是独立 CLI，不是 Docker 镜像。支持 `setup`、`serve`、`version`、`doctor`、`backup`、`migrate easyimage`、`reindex`、`reset-admin`；默认数据目录 `./data`，默认监听 `127.0.0.1:8080`。维护命令与服务使用互斥锁。

## 接入与维护

- [部署与运维、配置、令牌 API、备份与升级](docs/operations.md) · [Nginx 示例](deploy/nginx.conf)
- [从 EasyImages 迁移](docs/migration.md) · [安全边界与私密报告](SECURITY.md) · [发行记录](CHANGELOG.md)
- [登录界面](docs/login.png) · [源代码及版本](https://github.com/gogongxt/imgroost/tags)

## 从源码构建

使用 Linux、Go 1.26 最新补丁、Make。`web/app.js` 已提交，只编译服务端不需要 Node.js。

```sh
make test
make build                         # dist/amd64/imgroost
make release VERSION=dev           # 两个架构 + 第三方许可
make image VERSION=dev ARCH=amd64  # 本机需要 Docker BuildKit
```

修改 UI 时需要 Node.js 24 和 npm：`npm ci --ignore-scripts`、`npm run build`、`npx playwright-core install chromium --only-shell`、`npm test`（先 `make build`）。CI 还会检查编译后的 JS 一致性、数据迁移和恢复、竞态、真实浏览器与 Compose 沙箱。正式 Git 标签经验证后构建 GHCR 镜像、签名、离线包及 GitHub Release。

## License

[AGPL-3.0-or-later](LICENSE). Your images remain yours. ImgRoost is an independent implementation, not an official release of [EasyImages](https://github.com/icret/EasyImages2.0). Third-party notices are generated from the dependencies and bundled with each release.
