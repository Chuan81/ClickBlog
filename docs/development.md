# 开发与验证

## 代码结构

- `main.go` 启动 HTTP 服务并处理退出信号。配置从进程环境读取，直接运行 Go 时不会自动加载 .env。
- `config/` 连接数据库、自动迁移、校验站主并按需填充示例文章。`models/` 定义用户、文章、点赞和汇率记录。
- `router/` 注册公开、登录与站主路由。`middlewares/` 解析令牌并校验站主。`controllers/` 处理请求、生成 HTML 与 XML、校验图片及查询汇率。
- `web/src/` 包含 React 页面、编辑器、正文渲染和汇率组件。生产模式由 Gin 同源提供 Vite 构建产物。
- `scripts/` 实现容器备份和恢复。`demo/` 单独管理浏览器演示依赖。

## 日常开发

按 [README](../README.md) 构建并运行后端。另开终端执行 `npm --prefix web run dev`。Vite 代理 API、上传和 RSS 请求到 8080。检查网页源代码、爬虫和站点地图时请使用 Go 服务的地址。

```sh
go test ./...
go vet ./...
npm --prefix web ci
npm --prefix web run build
python -B scripts/backup_test.py
```

备份测试需要 Python 3.11+。使用临时数据，不连接运行中的站点。容器验证交给 [GitHub Actions](https://github.com/Chuan81/ClickBlog/actions/workflows/ci.yml)。其中 container 作业检查构建、非特权身份、健康状态、自动快照、停机恢复和重启。只有文档与演示变更时可手动触发。

## 录制演示

本机安装 Edge，保持 19361 端口空闲，先构建前端。在根目录运行以下命令。

```sh
npm --prefix demo ci
npm --prefix demo run record
```

脚本启动独立的 Go 进程，使用临时 SQLite、上传目录和随机站主密码。可用环境变量 BROWSER_CHANNEL=chrome 改用已安装的 Chrome。它会覆盖 docs/demo 中的四段 GIF，同时验证草稿隔离、发布、标签检索、评论审核、浏览统计、图片预览、RSS、站点地图与 375 像素页面宽度。汇率步骤需联网访问香港金管局，录制时不使用生产密钥。

## 搜索实现

当前实现先按文章可见性与分类查询数据库，再在 Go 内存中按 Unicode 子串匹配和排序。SQLite 与 MySQL 共用该路径。计算量随正文总长度与关键词数量增加。面向大规模站点时，建议引入分页、全文索引和请求限速。

## 提交约定

从 main 创建 feature 分支，每项改动单独提交。合并使用 `git merge --no-ff`。先在 GitHub 邮箱设置中确认自己的 noreply 地址并设置仓库级 user.email。提交后用 `git log -1 --format="%ae %ce"` 同时检查作者和提交者邮箱。
