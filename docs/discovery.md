# 公开页面与订阅

部署时将 `SITE_URL` 设为访客访问博客的地址，例如 `https://blog.example.com`。服务使用协议、主机和端口生成规范链接、RSS 链接和站点地图，忽略路径、查询参数和片段。未配置时使用 `http://127.0.0.1:8080`。站点按域名根路径部署。

## 公开 GET 路由

| 路径 | 处理函数 | 返回内容 |
| --- | --- | --- |
| `/` | `controllers.Page` | 最近 20 篇已发布文章的链接与摘要 |
| `/archive` | `controllers.Page` | 全部已发布文章的链接与摘要 |
| `/about` | `controllers.Page` | 博客简介 |
| `/posts/:id` | `controllers.Page` | 标题、作者、日期与正文。无效编号、未发布、已删除和不存在的文章均返回 HTTP 404 |
| `/rss.xml` | `controllers.RSS` | RSS 2.0，按创建时间倒序列出最近 20 篇已发布文章 |
| `/sitemap.xml` | `controllers.Sitemap` | 首页、归档、关于和所有已发布文章的绝对地址，文章附带更新时间 |
| `/robots.txt` | `controllers.Robots` | 站点地图地址，并提示爬虫跳过 API、管理和编辑页面 |

文章查询依赖数据库中的 `articles.status` 列，仅展示 `published` 记录。爬虫规则只提供抓取建议，管理接口仍需独立鉴权。

## 首屏与验证

从项目根目录启动服务。服务读取 `web/dist/index.html`，保留构建生成的脚本和样式，在页面头部写入标题、描述、规范链接、Open Graph 信息和 RSS 入口。文章描述优先使用摘要，留空时使用正文，最多保留 160 个字符并标记省略。

React 启动前，`<div id="root">` 内已有可抓取的文本。正文中的 Markdown 以转义后的纯文本显示，React 接管后再排版。未构建前端时，处理函数可返回只含静态内容的简版页面。

运行 `go test -mod=readonly ./controllers -run Discovery` 可验证公开内容过滤、页面转义、规范链接和订阅输出。部署后可在浏览器中查看已发布文章的网页源代码，确认正文和规范链接存在，再访问草稿地址检查 HTTP 404。
