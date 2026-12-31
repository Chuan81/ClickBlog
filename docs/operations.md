# ClickBlog v0.5 运维

## 首次启动

在项目根目录使用 Docker Compose v2。需要自定义配置时，将 `.env.example` 复制为 `.env`，限制文件访问权限，不要提交。仅在首次配置时复制，以免覆盖已有设置。

- 默认地址为 http://127.0.0.1:8080 。容器监听所有接口，宿主机仅绑定回环地址。使用反向代理时，在代理端启用 HTTPS，并将 `SITE_URL` 改为外部访问地址。
- 同时设置 `OWNER_USERNAME` 和 `OWNER_PASSWORD`，应用启动时初始化站长。留空可只读运行。仅 `ALLOW_REGISTRATION=1` 开放注册，普通用户没有站长写入权限。
- `JWT_SECRET` 可设为至少 32 字节的随机值。留空时每次启动生成新值，已有登录失效。`JISU_APPKEY` 是可选的汇率服务配置。
- 修改配置后重新执行启动命令。备份服务仅接收备份参数。

```sh
docker compose up -d --build
docker compose ps
curl -fsS http://127.0.0.1:8080/healthz
docker compose logs --tail=50 backup
```

镜像以 UID/GID 10001 运行。命名卷 `data` 保存 `/data/live/clickblog.db` 和 `/data/live/uploads`，`backups` 保存 `/backups`。保持 Compose 项目名不变，以免挂载到新卷。不要执行 `docker compose down -v`，它会同时删除这两个卷。

## 备份

应用健康后，备份服务在没有快照或最近快照到期时执行。默认每 24 小时一次，保留最近 7 份。用正整数 `BACKUP_INTERVAL_HOURS` 和 `BACKUP_KEEP` 调整。手动快照也计入保留份数。失败后记录异常并在 60 秒后重试，定期核对日志、可用空间和最新快照时间。

```sh
docker compose exec backup python scripts/backup.py once
docker compose exec backup python scripts/backup.py list
```

快照目录按 UTC 时间命名，包含数据库、上传目录及 SHA-256 清单。脚本复制上传文件，使用 SQLite 在线备份接口读取已提交数据（含 WAL），复核快照前后的上传文件哈希，并执行数据库完整性检查。发现变化时放弃本次快照。检查通过后才发布并清理过期快照。数据库和文件系统没有共同事务，批量改图或升级前可停服后执行以下命令获取静止快照。

```sh
docker compose stop backup app
docker compose run --rm --no-deps backup python scripts/backup.py once
docker compose up -d
```

仅适用于此 Compose 的 SQLite 和本地上传目录。快照不含环境配置。请单独保管配置，并将已完成的整份快照加密复制到异机，定期在隔离环境演练恢复。同机命名卷无法防范整机故障。哈希用于检查损坏，仅恢复来源可信的快照。

## 恢复与回滚

1. 暂停外部写入，停止两个服务。确认数据卷有容纳完整快照的额外空间。列出快照，记下完整目录名。
2. 将命令中的 `快照名` 替换为列表中的一项。恢复脚本要求独占应用锁和备份锁，在数据卷临时目录校验文件及 SQLite 完整性。通过后整体替换 `live`，旧数据库、WAL 和上传文件一起保留在输出的 `previous-…` 目录。
3. 仅在恢复成功后启动应用，核对健康状态、文章、草稿和图片。确认无误后再启动定时备份并恢复流量。

```sh
docker compose stop backup app
docker compose run --rm --no-deps backup python scripts/backup.py list
docker compose run --rm --no-deps backup python scripts/restore.py --confirm 快照名
```

```sh
docker compose up -d app
curl -fsS http://127.0.0.1:8080/healthz
# 人工检查内容通过后执行
docker compose up -d backup
```

如需回滚，将 `原目录名` 替换为恢复时输出的 `previous-…` 目录名，不含路径。若断电导致 `live` 缺失，应用会拒绝启动，先列出数据目录再选择正确的原目录。回滚后重复上述启动和验证步骤。旧目录不参与备份轮转，确认另有可用副本后再人工清理。

```sh
docker compose stop backup app
docker compose run --rm --no-deps backup ls -la /data
docker compose run --rm --no-deps backup python scripts/restore.py --rollback 原目录名
```

本地可用 Python 3.11 及以上版本运行 `python -B scripts/backup_test.py`。演练仅创建临时数据库和图片，不访问生产卷。
