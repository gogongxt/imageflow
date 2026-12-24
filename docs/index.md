# 一个人管理，一条直链分享

ImgRoost 是面向个人网站、博客和笔记的开源图床。程序、图片和索引各自独立，更新镜像不用换掉图库。仅管理员或持有上传令牌的工具可以上传，图片直链公开可读。

![上传图片](upload.png)

## 先在空目录试用

在带 Docker Compose v2 的 Linux 主机上执行。端口默认只绑定回环；首次设置会显示一次性恢复码及 TOTP 密钥，请离线保存。

```sh
mkdir imgroost && cd imgroost
curl -fLO https://github.com/gogongxt/imgroost/releases/download/v0.1.0/compose.yaml
sudo install -d -m 700 -o 10001 -g 10001 data
docker compose run --rm imgroost setup
docker compose up -d --wait
```

打开 `http://127.0.0.1:61022`。也可以在 [Releases](https://github.com/gogongxt/imgroost/releases) 下载对应架构的 Docker 包，先用 `docker load -i 文件名` 导入。

## 正式使用前

- [配置 HTTPS 和独立图片域名，设置令牌并验证备份](operations.md)
- [从 EasyImages 迁移旧图，保留相对路径](migration.md)
- [安全边界与私密问题报告](https://github.com/gogongxt/imgroost/security/policy)

![登录到 ImgRoost](login.png)
