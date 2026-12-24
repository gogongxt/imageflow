# 部署与运维

## 首次部署

在独立目录下载 Release 的 `compose.yaml`。先 `sudo install -d -m 700 -o 10001 -g 10001 data`，再 `docker compose run --rm imgroost setup --user admin`。建议用密码管理器生成长密码。将终端中的密钥导入 TOTP 验证器（SHA-1、6 位、30 秒），把 8 个单次恢复码与密码分开保存。校准服务器时间。若镜像仓库不可达，先按 README 导入同版本离线包。不要在受入侵后未经重建的环境中输入新的凭据。

在 `compose.yaml` 同目录创建 `.env`，例如：

```dotenv
IMGROOST_ADMIN_URL=https://manage.example.org
IMGROOST_PUBLIC_URL=https://img.example.org
IMGROOST_HOST_PORT=61022
IMGROOST_QUOTA_BYTES=10737418240
TZ=Asia/Shanghai
```

运行 `docker compose up -d --wait`。参考 [nginx.conf](https://github.com/gogongxt/imgroost/blob/main/deploy/nginx.conf) 配置宿主机 HTTPS，先替换域名、端口和证书路径。推荐只允许 VPN 或指定来源访问管理域。管理站和图片站可反代到同一个端口，**保留原始 Host**。不要把图片域 Host 改写成管理域；不要静态公开 `data`。最外层可信代理必须覆盖 `X-Real-IP`；如使用 CDN，需另行配置可信来源，仅放行 CDN 或 VPN 回源。关闭会记录请求正文及认证头的调试日志。

- URL 只允许域名和可选端口，不带路径，非回环地址必须用 HTTPS。`IMGROOST_PUBLIC_URL` 留空为单域名模式。不自动重写之前已复制出去的链接。公开图片为 `/i/<相对路径>`；不同域名时管理域不提供该路径。
- `IMGROOST_TRUSTED_PROXIES` 默认为空，只信任 TCP 对端。按实际 Docker 网关填写反代地址（可用逗号分隔 IP 或窄 CIDR），不要由示例猜测。未配置时同一代理的请求共享限额。登录和敏感口令确认共用每 5 分钟每 IP 15 次、全局 120 次内存计数，重启会清空。反代也应限制连接、请求体和频率。
- `IMGROOST_QUOTA_BYTES` 限制新上传，按已入库原文件总大小计算（含回收站，不含缓存、SQLite 和导入），`0` 不限。另在宿主机监控空间，保留处理缓存与数据库的余量。默认单进程串行转码，容器上限 768 MiB，需在目标机器注意观察大图处理峰值。
- `IMGROOST_IMAGE` 可设置为 `ghcr.io/gogongxt/imgroost@sha256:…`，摘要见对应 Release。裸机还可以设置 `IMGROOST_DATA_DIR`、`IMGROOST_PORT`、`IMGROOST_BIND`。Compose 不用改容器内端口，只改宿主端口及对应的外层配置。
- `GET /healthz` 供内部健康检查，不代表检查了所有图片。`docker compose logs --tail 100` 查看运行状态。一个目录只支持一个进程，不要启动多个副本或放在 NFS 上。

## 使用

在管理站登录后拖入或粘贴图片。支持 JPEG、PNG、WebP、GIF；单文件输入和输出最多 16 MiB、最长边 12,000、总像素 16,000,000。动图限 256 帧、总画布 64 MP，仅允许原图；APNG 不支持。JPEG 和 WebP 画质为 1–100，默认 85。PNG 不使用画质参数。缩略图是最长边 480 的 JPEG，需登录查看，分享请用原图地址。直链匿名可读；删除不能撤回第三方已缓存的副本。回收站不自动清理。

登录会话有效 12 小时；选择受信设备后该浏览器 24 小时内仍需密码，但可免输动态码。退出只结束本次会话。安全页可撤销受信设备、会话或单个上传令牌。普通密码登录不可重复使用同一 TOTP 时间步。丢失验证器时可输入单次恢复码；若需重新绑定，停服后用 `docker compose run --rm imgroost reset-admin --confirm --user admin`，会更换密码和 TOTP、撤销所有会话、受信设备、旧恢复码和 API 令牌。

## 上传 API

在「安全」创建令牌并立即保管。PicGo 自定义上传或其他 HTTP 客户端：POST 管理域的 `/api/index.php` 或 `/api/`，multipart 文件字段 `image`（或 `file`），响应取 `url`。推荐 `Authorization: Bearer`。默认不启用跨域浏览器调用。旧客户端只能发表单令牌时可设 `IMGROOST_LEGACY_FORM=1` 接受字段 `token`。旧令牌不导入；不支持远程 URL 抓取或令牌删除图片。

```sh
curl -fsS -H "Authorization: Bearer $IMGROOST_TOKEN" \
  -F 'image=@example.png' --form-string format=webp --form-string quality=85 \
  https://manage.example.org/api/index.php
```

成功响应包括 `result: "success"`、`code: 200`、`url`、`srcName` 和数字图片 `id`。只兼容上传常用字段，并非旧 API 全量替代。错误返回非 2xx 和 `error`。`format` 可为 `original`（默认）、`jpeg`、`png`、`webp`。

## 备份、恢复与升级

`data/imgroost.db` 是账号和图库索引，`images/` 和 `trash/` 保存原件，`thumbs/` 可重建。备份含身份数据和私密内容，应加密、异地保存。以下命令在部署目录执行，不要对二进制流分配 TTY。**检查命令退出状态**，不要用空文件覆盖好备份。

```sh
umask 077
docker compose stop
docker compose run --rm -T imgroost doctor && \
  docker compose run --rm -T imgroost backup > "imgroost-$(date +%Y%m%d-%H%M%S).tar.gz"
docker compose up -d --wait
```

恢复：在独立的新部署目录准备相同版本 Compose 和 `.env`，从可信备份解包到空 `data/`（不要再次 `setup`）。仅为恢复出的新目录调整属主，保持权限 0700。`doctor` 检查数据库和每个已登记文件的 SHA-256；`reindex` 重建缩略图，也会发布 `images/` 中未登记的合规原图，请先检查目录。恢复会回退身份状态，应重新绑定管理员并重发令牌，避免恢复曾撤销的凭证。用新的域名或端口验证后再切流量。

```sh
mkdir -m 700 data
tar -xzf /protected/backup.tar.gz --no-same-owner -C data
sudo chown -R 10001:10001 data
docker compose run --rm imgroost doctor
docker compose run --rm imgroost reindex
docker compose run --rm imgroost reset-admin --confirm
docker compose up -d --wait
```

升级前停服备份并验证恢复，阅读发行记录，再修改 `IMGROOST_IMAGE`，执行 `docker compose pull && docker compose up -d --wait`。若新版本更改了数据库格式，回滚时使用旧镜像和配套数据快照，不要让旧程序写新数据库。异常断电后先 `doctor`，文件系统和 SQLite 之间不提供单一原子事务。

## 发布校验

从 Release 下载 `SHA256SUMS`、`SHA256SUMS.sigstore.json` 及所需包，用 Cosign 验证工作流签名再核对校验和。镜像用同一身份执行 `cosign verify` 并以摘要而非浮动标签为准。

```sh
cosign verify-blob --bundle SHA256SUMS.sigstore.json \
  --certificate-identity https://github.com/gogongxt/imgroost/.github/workflows/ci.yml@refs/tags/v0.1.0 \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com SHA256SUMS
sha256sum --check --ignore-missing SHA256SUMS
```
