package controllers

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func mediaRouter(t *testing.T) *gin.Engine {
	t.Helper()
	t.Setenv("UPLOAD_DIR", filepath.Join(t.TempDir(), "images"))
	r := gin.New()
	r.POST("/api/uploads", func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 6<<20)
	}, UploadImage)
	r.GET("/uploads/:name", ServeImage)
	return r
}

func postImage(t *testing.T, r http.Handler, field string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile(field, "original.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/api/uploads", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestMediaRoundTrip(t *testing.T) {
	r := mediaRouter(t)
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	var jpg, p, g bytes.Buffer
	if err := jpeg.Encode(&jpg, img, nil); err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(&p, img); err != nil {
		t.Fatal(err)
	}
	if err := gif.Encode(&g, img, nil); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, tc := range []struct {
		data      []byte
		ext, mime string
	}{
		{jpg.Bytes(), ".jpg", "image/jpeg"},
		{p.Bytes(), ".png", "image/png"},
		{g.Bytes(), ".gif", "image/gif"},
		{g.Bytes(), ".gif", "image/gif"},
		{append(p.Bytes(), make([]byte, (5<<20)-p.Len())...), ".png", "image/png"},
	} {
		res := postImage(t, r, "image", tc.data)
		var out struct {
			URL string `json:"url"`
		}
		if res.Code != 201 || json.Unmarshal(res.Body.Bytes(), &out) != nil {
			t.Fatalf("upload %d %s", res.Code, res.Body)
		}
		if seen[out.URL] || !strings.HasPrefix(out.URL, "/uploads/") || !strings.HasSuffix(out.URL, tc.ext) || len(out.URL) != len("/uploads/")+32+len(tc.ext) {
			t.Fatalf("unexpected URL %q", out.URL)
		}
		seen[out.URL] = true
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", out.URL, nil))
		if w.Code != 200 || w.Header().Get("Content-Type") != tc.mime || w.Header().Get("X-Content-Type-Options") != "nosniff" || !bytes.Equal(tc.data, w.Body.Bytes()) {
			t.Errorf("GET %s: %d %v", out.URL, w.Code, w.Header())
		}
	}
}

func TestMediaRejectedUploads(t *testing.T) {
	r := mediaRouter(t)
	var buf bytes.Buffer
	if err := gif.Encode(&buf, image.NewGray(image.Rect(0, 0, 1, 1)), nil); err != nil {
		t.Fatal(err)
	}
	canvas := func(w, h uint16) []byte {
		data := bytes.Clone(buf.Bytes())
		binary.LittleEndian.PutUint16(data[6:], w)
		binary.LittleEndian.PutUint16(data[8:], h)
		return data
	}
	for _, tc := range []struct {
		name, field string
		data        []byte
		status      int
	}{
		{"missing", "file", buf.Bytes(), 400},
		{"empty", "image", nil, 400},
		{"svg", "image", []byte("<svg/>"), 400},
		{"truncated", "image", buf.Bytes()[:buf.Len()-6], 400},
		{"width", "image", canvas(8193, 1), 400},
		{"height", "image", canvas(1, 8193), 400},
		{"pixels", "image", canvas(4000, 4001), 400},
		{"file limit", "image", make([]byte, (5<<20)+1), 413},
		{"request limit", "image", make([]byte, 6<<20), 413},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := postImage(t, r, tc.field, tc.data)
			if w.Code != tc.status {
				t.Errorf("got %d %s", w.Code, w.Body)
			}
		})
	}
	if _, err := os.Stat(uploadDir()); !os.IsNotExist(err) {
		t.Fatal("unexpected upload directory")
	}
}

func TestServeImageNames(t *testing.T) {
	r := mediaRouter(t)
	if err := os.Mkdir(uploadDir(), 0700); err != nil {
		t.Fatal(err)
	}
	id := strings.Repeat("a", 32)
	for _, name := range []string{"private.png", id + ".html", id + ".gif.png"} {
		if err := os.WriteFile(filepath.Join(uploadDir(), name), []byte("private"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(uploadDir(), id+".png"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"private.png", id + ".html", id + ".gif.png", id + ".png", id + ".jpg", "..%5Cprivate.png"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/uploads/"+name, nil))
		if w.Code != 404 {
			t.Errorf("%s: got %d", name, w.Code)
		}
	}
}
