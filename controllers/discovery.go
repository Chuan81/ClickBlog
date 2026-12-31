package controllers

import (
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Chuan81/ClickBlog/global"
	"github.com/Chuan81/ClickBlog/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const blogDescription = "ClickBlog 的技术文章、设计笔记与随笔。"

func discoveryURL() string {
	u, err := url.Parse(strings.TrimSpace(os.Getenv("SITE_URL")))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return "http://127.0.0.1:8080"
	}
	return u.Scheme + "://" + u.Host
}

func discoveryArticles() *gorm.DB {
	return global.Db.Model(&models.Article{}).Where("status = ?", "published").Order("created_at DESC, id DESC")
}

func postPath(id uint) string { return fmt.Sprintf("/posts/%d", id) }

func postSummary(a models.Article) string {
	s := strings.TrimSpace(a.Preview)
	if s == "" {
		s = a.Content
	}
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > 160 {
		return string(r[:160]) + "…"
	}
	return string(r)
}

type publicPage struct {
	Title, Description, Canonical, Type string
	Post                                *models.Article
	Articles                            []models.Article
}

var discoveryTemplate = template.Must(template.New("page").Parse(`
{{define "head"}}<title>{{.Title}}</title>
<meta name="description" content="{{.Description}}">
<link rel="canonical" href="{{.Canonical}}">
<link rel="alternate" type="application/rss+xml" title="ClickBlog" href="/rss.xml">
<meta property="og:type" content="{{.Type}}">
<meta property="og:title" content="{{.Title}}">
<meta property="og:description" content="{{.Description}}">
<meta property="og:url" content="{{.Canonical}}">{{end}}
{{define "body"}}<nav><a href="/">首页</a> <a href="/archive">归档</a> <a href="/about">关于</a> <a href="/rss.xml">订阅</a></nav>
<main>{{with .Post}}<article><h1>{{.Title}}</h1><p>{{.Author}} · {{.CreatedAt.Format "2006-01-02"}}</p>
<div style="white-space:pre-wrap">{{.Content}}</div></article>
{{else}}<h1>{{.Title}}</h1><p>{{.Description}}</p>
{{range .Articles}}<article><h2><a href="/posts/{{.ID}}">{{.Title}}</a></h2><p>{{.Preview}}</p></article>{{end}}{{end}}</main>{{end}}`))

var indexTitle = regexp.MustCompile(`(?is)<title>.*?</title>`)

func renderDiscoveryPage(page publicPage) (string, error) {
	var head, body strings.Builder
	if err := discoveryTemplate.ExecuteTemplate(&head, "head", page); err != nil {
		return "", err
	}
	if err := discoveryTemplate.ExecuteTemplate(&body, "body", page); err != nil {
		return "", err
	}

	data, err := os.ReadFile("web/dist/index.html")
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	return injectDiscoveryHTML(string(data), head.String(), body.String()), nil
}

func injectDiscoveryHTML(index, head, body string) string {
	const root = `<div id="root">`

	if !strings.Contains(index, root) || !strings.Contains(index, "</head>") {
		index = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"></head><body><div id="root"></div></body></html>`
	}
	index = indexTitle.ReplaceAllString(index, "")
	index = strings.Replace(index, "</head>", head+"</head>", 1)
	return strings.Replace(index, root, root+body, 1)
}

func Page(c *gin.Context) {
	path := c.Request.URL.Path
	page := publicPage{Title: "ClickBlog", Description: blogDescription, Type: "website"}
	var err error
	switch path {
	case "/", "/archive":
		query := discoveryArticles().Select("id", "title", "preview")
		if path == "/" {
			query = query.Limit(20)
		} else {
			page.Title = "文章归档 · ClickBlog"
		}
		err = query.Find(&page.Articles).Error
	case "/about":
		page.Title = "关于 · ClickBlog"
	default:
		id, parseErr := strconv.ParseUint(c.Param("id"), 10, min(63, strconv.IntSize))
		if parseErr != nil || id == 0 {
			c.String(http.StatusNotFound, "文章不存在")
			return
		}
		var a models.Article
		err = discoveryArticles().Take(&a, id).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.String(http.StatusNotFound, "文章不存在")
			return
		}
		path = postPath(a.ID)
		page.Post, page.Type = &a, "article"
		page.Title, page.Description = a.Title+" · ClickBlog", postSummary(a)
	}
	if err != nil {
		c.String(http.StatusInternalServerError, "文章读取失败")
		return
	}
	page.Canonical = discoveryURL() + path
	result, err := renderDiscoveryPage(page)
	if err != nil {
		c.String(http.StatusInternalServerError, "页面生成失败")
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(result))
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	Date        string `xml:"pubDate"`
}

type rssFeed struct {
	XMLName     xml.Name  `xml:"rss"`
	Version     string    `xml:"version,attr"`
	Title       string    `xml:"channel>title"`
	Link        string    `xml:"channel>link"`
	Description string    `xml:"channel>description"`
	Items       []rssItem `xml:"channel>item"`
}

func discoveryXML(c *gin.Context, media string, document any) {
	data, err := xml.Marshal(document)
	if err != nil {
		c.String(http.StatusInternalServerError, "生成 XML 失败")
		return
	}
	c.Data(http.StatusOK, media+"; charset=utf-8", append([]byte(xml.Header), data...))
}

func RSS(c *gin.Context) {
	var posts []models.Article
	if err := discoveryArticles().Limit(20).Find(&posts).Error; err != nil {
		c.String(http.StatusInternalServerError, "文章读取失败")
		return
	}
	base := discoveryURL()
	feed := rssFeed{Version: "2.0", Title: "ClickBlog", Link: base + "/", Description: blogDescription}
	for _, a := range posts {
		link := base + postPath(a.ID)
		feed.Items = append(feed.Items, rssItem{Title: a.Title, Link: link, GUID: link,
			Description: html.EscapeString(postSummary(a)), Date: a.CreatedAt.UTC().Format(time.RFC1123Z)})
	}
	discoveryXML(c, "application/rss+xml", feed)
}

type sitemapEntry struct {
	Location string `xml:"loc"`
	Modified string `xml:"lastmod,omitempty"`
}
type sitemapDocument struct {
	XMLName   xml.Name       `xml:"urlset"`
	Namespace string         `xml:"xmlns,attr"`
	URLs      []sitemapEntry `xml:"url"`
}

func Sitemap(c *gin.Context) {
	var posts []models.Article
	if err := discoveryArticles().Select("id", "updated_at").Find(&posts).Error; err != nil {
		c.String(http.StatusInternalServerError, "文章读取失败")
		return
	}
	base := discoveryURL()
	doc := sitemapDocument{Namespace: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, path := range []string{"/", "/archive", "/about"} {
		doc.URLs = append(doc.URLs, sitemapEntry{Location: base + path})
	}
	for _, a := range posts {
		doc.URLs = append(doc.URLs, sitemapEntry{Location: base + postPath(a.ID), Modified: a.UpdatedAt.UTC().Format(time.RFC3339)})
	}
	discoveryXML(c, "application/xml", doc)
}

func Robots(c *gin.Context) {
	c.String(http.StatusOK, "User-agent: *\nAllow: /\nDisallow: /api/\nDisallow: /manage\nDisallow: /write\nDisallow: /edit/\nSitemap: %s/sitemap.xml\n", discoveryURL())
}
