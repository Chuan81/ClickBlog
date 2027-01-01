# HTTP API

默认地址为 `http://127.0.0.1:8080`。请求体使用 JSON，上传接口使用 multipart。登录后将返回的原始 token 放入请求头 `Authorization: Bearer <token>`。除上传外，请求体上限为 2 MiB。

| 方法与路径 | 权限 | 行为 |
| --- | --- | --- |
| GET /healthz | 公开 | 数据库可用返回 200，否则 503 |
| GET /api/site | 公开 | 返回 registrationOpen 与当前身份的 isOwner |
| POST /api/auth/login | 公开 | 提交 username、password，返回 username、token、isOwner |
| POST /api/auth/register | 开放注册时 | 字段与登录相同，注册为普通用户 |
| GET /api/articles | 公开 | 已发布文章数组，按创建时间倒序，含正文与点赞状态 |
| GET /api/articles/:id | 公开 | 已发布文章详情 |
| GET /api/articles/:id/comments | 公开 | 仅显示已发布文章的已通过评论，新留言在前 |
| POST /api/articles/:id/comments | 登录 | 提交 content 字符串，去除首尾空白后 1 至 500 字符，返回 201 与 pending 评论 |
| GET /api/manage/comments | 站主 | 当前已发布文章下的所有评论 |
| PUT /api/manage/comments/:id | 站主 | 提交 status 字段，取 approved 或 rejected，返回更新后的评论 |
| DELETE /api/manage/comments/:id | 站主 | 永久删除评论 |
| POST /api/articles/:id/view | 公开 | 为已发布文章累加一次浏览，返回 204 |
| GET /api/manage/stats | 站主 | 返回 total、today、daily、top，见[统计说明](stats.md) |
| GET /api/manage/articles | 站主 | 包含草稿的全部文章 |
| POST /api/articles | 站主 | 创建文章，成功返回 201 |
| PUT /api/articles/:id | 站主 | 提交完整编辑字段，保留原作者 |
| DELETE /api/articles/:id | 站主 | 删除文章并清理相关点赞 |
| GET /api/articles/:id/like | 公开 | 返回 likes 和当前用户的 liked |
| POST /api/articles/:id/like | 登录 | 切换点赞，重复提交会再次切换 |
| POST /api/uploads | 站主 | 文件字段 image，成功返回 url。见[图片上传](uploads.md) |
| GET /uploads/:name | 公开 | 读取上传文件 |
| GET /api/quote?from=USD&to=CNY | 公开 | 查询每单位汇率、来源和日期。见[汇率说明](exchange.md) |
| GET /api/exchangeRates | 公开 | 读取历史手工汇率记录 |
| POST /api/exchangeRates | 站主 | 写入 fromCurrency、toCurrency、rate，不参与彩蛋报价 |

## 组合搜索

请求示例为 `GET /api/articles?q=Go+Gin&tag=Go&category=技术`。三个参数均可选。q 用空格分词，所有词都需匹配。tag 匹配单个完整标签，忽略大小写。category 精确匹配分类。响应仍为文章数组。评论审核路径中的 id 为评论编号，文章路径中的 id 为文章编号。

## 写入草稿

```json
{
  "title": "第一篇文章",
  "category": "技术",
  "tags": ["Go", "Gin"],
  "preview": "从路由开始",
  "content": "## 开始\n\n这是正文。",
  "status": "draft"
}
```

tags 是字符串数组，最多 8 个，每个最多 24 个字符。编辑时省略 tags 保留原值，传空数组清除。分类可取技术、设计、随笔。标题和正文不能为空。创建时省略 status 会直接发布。修改时省略则保留原状态。发布请将 status 设为 published。服务端返回 id、author、createdAt、likes、liked 和上述字段。

常见错误体为 `{"error":"请先登录或重新登录"}`。400 表示参数无效，401 需要重新登录，403 表示权限不足或注册关闭，404 表示文章不可见或不存在，409 表示用户名冲突，413 表示上传过大，502 表示汇率来源不可用。
