# ClickBlog

[![CI](https://github.com/Chuan81/ClickBlog/actions/workflows/ci.yml/badge.svg)](https://github.com/Chuan81/ClickBlog/actions/workflows/ci.yml) · [版本记录](CHANGELOG.md) · [部署与恢复](docs/operations.md) · [接口手册](docs/api.md)

ClickBlog 从我的第一个 Go 练习项目 [FirstGinProj](https://github.com/Chuan81/FirstGinProj) 演进而来。保留 Gin、GORM、文章与点赞功能，也给当年写的汇率接口留了个彩蛋。React + TypeScript 界面参考 [StyleKit 极简扁平风](https://www.stylekit.top/zh/styles/minimalist-flat)。

![ClickBlog 的分类、搜索、阅读与归档演示](docs/demo/read.gif)

## 本地试读

准备 Go 1.26+、Node.js 24。在仓库根目录打开 PowerShell 7。

```powershell
npm.cmd --prefix web ci
npm.cmd --prefix web run build
$env:SEED_DEMO = "1"
go run .
```

打开 [首页](http://127.0.0.1:8080)。初次启动使用 SQLite，示例开关只向空表写入七篇文章。想从空白站点开始，请在首次启动前省略示例开关。

## 写第一篇文章

默认关闭注册。停止上面的进程，在同一终端设置站主账号并重新启动。密码输入时隐藏，环境变量会保留在当前终端进程中。

```powershell
$env:OWNER_USERNAME = "Chuan81"
$env:OWNER_PASSWORD = Read-Host "站主密码，8 至 72 字节" -MaskInput
go run .
```

登录后打开「写文章」，填写标题和 Markdown 正文。选择「保存草稿」后，在「管理」中继续编辑，确认预览后发布。已有账号必须使用原密码。详见[账号与权限](docs/accounts.md)。

![从本地写作到保存草稿、预览和发布](docs/demo/publish.gif)

## 文档导航

| 目标 | 入口 |
| --- | --- |
| 搜索、写作、撤回、管理草稿 | [使用指南](docs/guide.md) · [图片上传](docs/uploads.md) |
| 从 FirstGinProj 或早期 ClickBlog 升级 | [迁移清单](docs/migration.md) |
| 调试接口与页面 | [HTTP API](docs/api.md) · [SEO、RSS 与站点地图](docs/discovery.md) |
| 运行服务、备份、恢复与回滚 | [运维手册](docs/operations.md) · [配置示例](.env.example) |
| 理解结构、运行测试与重录 GIF | [开发指南](docs/development.md) |
| 寻找最早的功能 | [汇率来源与额度](docs/exchange.md) |

<details>
<summary>彩蛋在「关于」页，点击 FirstGinProj</summary>

![查询、修改金额、互换币种](docs/demo/exchange.gif)

</details>

## 来历

沿用旧项目的提交脉络。迁入时对 Git 邮箱做了匿名化处理，并剔除历史数据库配置，提交哈希随之变化。感谢 [InkkaPlum](https://github.com/Slumhee) 的 [Gin + GORM 入门教程](https://github.com/Slumhee/Web003Gin-01_gingormtutorials)。
