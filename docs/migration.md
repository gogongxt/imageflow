# 从 EasyImages 导入

这是**复制**，不是就地升级。先在新目录初始化 ImgRoost，使用独立数据卷。旧服务可以继续读写，最后一次同步前暂停旧上传与删除。先保留离线备份。不要把曾经遭入侵的目录整体转为新站点根目录，不要执行或导入旧 PHP、配置、登录状态、日志或 Token。

1. 准备旧站 `data/i` 的干净只读快照。只保留确认可以公开的图片，检查并移出历史私有、临时或待删除目录。容器 UID 10001 需要目录遍历和文件读取权限；建议在快照上授权，不要放宽生产目录权限。
2. 将下方 `/srv/legacy-snapshot/i` 换成快照的绝对路径。挂载的是 `i` 本身，不是整个仓库，也不是 `i` 的上一级。不要把新旧目录放在彼此之内。选择足够的可用空间：一次完整副本加缩略图、索引和备份。

```sh
docker compose stop
docker compose run --rm -T -v /srv/legacy-snapshot/i:/legacy:ro imgroost \
  migrate easyimage --source /legacy --dry-run
```

3. 检查 `new/skipped/failed`。脚本、点文件、符号链接、`cache`、`recycle`、`*_auto_delete` 和非支持扩展名不导入。只接受内容与扩展名一致并符合当前限制的 JPEG、PNG、GIF、WebP。**旧 BMP、SVG、APNG、超大图和被跳过的内容不会自动兼容**。人工检查需要保留的历史链接后再导入。

```sh
docker compose run --rm -T -v /srv/legacy-snapshot/i:/legacy:ro imgroost \
  migrate easyimage --source /legacy
docker compose run --rm -T imgroost doctor
docker compose up -d --wait
```

4. 文件字节和相对路径不变；日期优先从末三级 `YYYY/MM/DD` 推断。默认直链 `/i/相对路径`，原站隐藏 `/i/` 时设置 `IMGROOST_HIDDEN_PATHS=1`，两种地址都可读取（应用保留路径除外）。自定义域名、其他前缀和 CDN 需自行保留或映射；旧动态缩略图脚本不迁移。浏览器测试旧文章、含空格和中文路径、分令牌目录、动图、随机历史链接，并比对数量和内容。只有保留原域名和相同路由，旧外链才会继续工作。
5. 再次运行会验证并跳过相同内容；同路径不同内容、回收站冲突或解码失败会记录并以非零状态退出，之前成功的记录保留。**不会同步删除**；切换前对照旧站冻结快照处理新增和已删除内容，防止重新公开已撤下的图片。新旧令牌分别管理。验证通过再切反代；保留旧站点的隔离备份以备回滚。不要让两个程序写同一目录。
