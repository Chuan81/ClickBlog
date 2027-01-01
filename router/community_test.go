package router_test

import (
	"fmt"
	"testing"
)

func TestCommunityLifecycle(t *testing.T) {
	a := newTestAPI(t)
	owner := a.auth("login", "alice")
	reader := a.auth("register", "reader")
	fields := draft("文章检索", "技术")
	fields["tags"] = []string{" Go ", "go", "开发"}
	fields["content"] = "隐藏在正文里的关键字"
	item := a.result("POST", articles, owner, fields)
	path := fmt.Sprintf("%s/%.0f", articles, item["id"])
	var rows []object
	query := articles + "?q=Go+关键字&tag=开发&category=技术"
	a.request("GET", query, "", nil, &rows, 200)
	if len(rows) != 1 || len(rows[0]["tags"].([]any)) != 2 {
		t.Fatalf("tag filter: %v", rows)
	}
	comments := path + "/comments"
	queue := "/api/manage/comments"
	stats := "/api/manage/stats"
	msg := object{"content": "很有帮助", "author": "alice", "status": "approved"}
	a.reject("POST", comments, "", msg, 401)
	a.reject("GET", queue, reader, nil, 403)
	a.reject("GET", stats, reader, nil, 403)
	a.reject("GET", stats, "", nil, 401)
	a.request("POST", path+"/view", "", nil, nil, 204)
	report := a.result("GET", stats, owner, nil)
	checkFields(t, report, object{"total": float64(1)})
	if len(report["daily"].([]any)) != 7 || len(report["top"].([]any)) != 1 {
		t.Fatal(report)
	}
	a.request("POST", comments, reader, msg, nil, 200, 201, 202)
	a.request("GET", comments, "", nil, &rows, 200)
	if len(rows) != 0 {
		t.Fatal("pending comment leaked")
	}
	a.request("GET", queue, owner, nil, &rows, 200)
	if len(rows) != 1 {
		t.Fatal(rows)
	}
	checkFields(t, rows[0], object{"author": "reader", "status": "pending"})
	review := fmt.Sprintf("%s/%.0f", queue, rows[0]["id"])
	approve := object{"status": "approved"}
	a.reject("PUT", review, reader, approve, 403)
	a.reject("DELETE", review, reader, nil, 403)
	a.request("PUT", review, owner, approve, nil, 200, 204)
	a.request("GET", comments, "", nil, &rows, 200)
	if len(rows) != 1 {
		t.Fatal(rows)
	}
	fields["status"] = "draft"
	a.request("PUT", path, owner, fields, nil, 200)
	a.request("GET", query, "", nil, &rows, 200)
	if len(rows) != 0 {
		t.Fatal("draft in search")
	}
	a.request("GET", comments, "", nil, nil, 404)
	a.request("POST", comments, reader, msg, nil, 404)
	a.request("POST", path+"/view", "", nil, nil, 404)
	fields["status"] = "published"
	a.request("PUT", path, owner, fields, nil, 200)
	a.request("PUT", review, owner, object{"status": "rejected"}, nil, 200, 204)
	a.request("GET", comments, "", nil, &rows, 200)
	if len(rows) != 0 {
		t.Fatal("rejected comment leaked")
	}
	a.request("DELETE", review, owner, nil, nil, 200, 204)
}
