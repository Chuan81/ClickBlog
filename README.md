# ClickBlog

从 [FirstGinProj](https://github.com/Chuan81/FirstGinProj) 演进的 Go 博客。沿用 Gin、GORM、用户、文章和汇率接口，保留提交顺序与合并关系。迁入时匿名化提交邮箱并移除历史数据库配置，提交哈希随之变化。

React + TypeScript 前端参考 [StyleKit 极简扁平风](https://www.stylekit.top/zh/styles/minimalist-flat)。支持分类检索、归档、Markdown 写作和预览、本地草稿、作者编辑与删除、登录点赞与取消。

## 本地运行

准备 Go 1.26+ 和 Node.js 24。在仓库根目录使用 PowerShell 执行下列命令。

```powershell
npm.cmd --prefix web ci
npm.cmd --prefix web run build
$env:SEED_DEMO = "1"
go run .
```

打开 http://127.0.0.1:8080 。第一次可注册自己的账号。省略 SEED_DEMO 即可从空站开始。前端开发时另开终端执行 `npm.cmd --prefix web run dev`，Vite 将 /api 代理到 8080。

| 环境变量 | 用途 |
| --- | --- |
| ADDR | 默认 127.0.0.1:8080 |
| SQLITE_PATH | 默认 clickblog.db |
| MYSQL_DSN | 设置后改用 MySQL，请使用 utf8mb4 和 parseTime=true |
| JWT_SECRET | 至少 32 字节。省略时启动生成随机密钥，重启后需重新登录 |
| SEED_DEMO | 设为 1 时向空文章表写入七篇示例文章 |

## 从旧版升级

先备份 MySQL，使用副本验证启动迁移。旧版 config/config.yml 改为环境变量。旧用户沿用 bcrypt 密码，需重新登录。旧文章缺少作者，默认可读，核实归属后再给 articles.author 填入用户名。旧 Redis 点赞计数没有用户归属，不会自动转成新点赞记录。仓库迁移不包含线上数据库。

- POST /api/auth/register 和 /api/auth/login 返回 username 与原始 token。客户端使用 Authorization Bearer 认证。
- GET /api/articles 与 GET /api/articles/:id 开放阅读。登录后可 POST 新文章，作者可 PUT 或 DELETE 单篇文章。
- GET /api/articles/:id/like 查询点赞，登录后 POST 切换状态。
- 保留 /api/exchangeRates 的公开 GET 与登录 POST。

当前允许注册用户发文。正式开放前请确定注册和发布权限，配置 HTTPS、稳定的随机密钥、请求限速和数据库备份。

## 验证

```sh
go test ./...
go vet ./...
npm --prefix web run build
```

感谢 [InkkaPlum](https://github.com/Slumhee) 的 [Gin + GORM 入门教程](https://github.com/Slumhee/Web003Gin-01_gingormtutorials)。
