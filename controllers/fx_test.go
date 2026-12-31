package controllers

import (
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type fxTransport func(*http.Request) string

func (f fxTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(f(r)))}, nil
}

func mockFX(transport fxTransport) *fxService {
	return &fxService{client: &http.Client{Transport: transport}, now: time.Now}
}

func requestFX(t *testing.T, s *fxService, key, query string, status int) fxQuote {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/quote?"+query, nil)
	s.serve(c, key)
	if w.Code != status || (key != "" && strings.Contains(w.Body.String(), key)) {
		t.Fatalf("unexpected response %d %s", w.Code, w.Body)
	}
	var q fxQuote
	if err := json.Unmarshal(w.Body.Bytes(), &q); err != nil {
		t.Fatal(err)
	}
	return q
}

const sampleHKMA = `{"result":{"records":[{"end_of_day":"2026-01-02","usd":7.8,"cny":1.1,"jpy":0.05,"eur":9,"gbp":10,"aud":5,"cad":6},{"usd":1}]}}`

func TestFXLocal(t *testing.T) {
	s := mockFX(func(*http.Request) string { t.Fatal("unexpected upstream request"); return "" })
	for _, query := range []string{"from=USD", "to=CNY", "from=BTC&to=BTC", "from=USD&to=XYZ"} {
		requestFX(t, s, "fake-key", query, 400)
	}
	if q := requestFX(t, s, "fake-key", "from=usd&to=USD", 200); q.Rate != 1 || q.Reference || q.UpdatedAt == "" {
		t.Fatal(q)
	}
}

func TestFXHKMA(t *testing.T) {
	calls := 0
	s := mockFX(func(r *http.Request) string {
		calls++
		if r.URL.String() != hkmaEndpoint || r.Method != "GET" {
			t.Fatal("unexpected HKMA request")
		}
		return sampleHKMA
	})
	for query, want := range map[string]float64{
		"from=USD&to=CNY": 7.8 / 1.1, "from=HKD&to=JPY": 20, "from=EUR&to=HKD": 9,
		"from=GBP&to=AUD": 2, "from=CAD&to=USD": 6 / 7.8,
	} {
		q := requestFX(t, s, "", query, 200)
		if !q.Reference || q.Source != "香港金融管理局" || q.UpdatedAt != "2026-01-02" || math.Abs(q.Rate-want) > 1e-10 {
			t.Fatal(q)
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
}

func TestFXJisu(t *testing.T) {
	calls := 0
	const key = "test+&key"
	s := mockFX(func(r *http.Request) string {
		calls++
		p := r.URL.Query()
		if r.Method != "GET" || r.URL.Host != "api.jisuapi.com" || r.URL.Path != "/exchange/convert" || p.Get("appkey") != key || p.Get("from") != "USD" || p.Get("to") != "CNY" || p.Get("amount") != "1" {
			t.Fatal("unexpected Jisu request")
		}
		return `{"status":0,"result":{"rate":"7.123","updatetime":"2026-01-01 10:00:00"}}`
	})
	now := time.Now()
	s.now = func() time.Time { return now }
	for _, want := range []int{1, 1, 2} {
		q := requestFX(t, s, key, "from=USD&to=CNY", 200)
		if q.Reference || q.Rate != 7.123 || q.Source != "极速数据" || q.UpdatedAt != "2026-01-01 10:00:00" || calls != want {
			t.Fatal(q, calls)
		}
		now = now.Add(31 * time.Minute)
	}
}

func TestFXFallbackAndQuota(t *testing.T) {
	calls := 0
	s := mockFX(func(r *http.Request) string {
		if r.URL.String() == hkmaEndpoint {
			return sampleHKMA
		}
		calls++
		return `{"status":101,"msg":"fake-key","result":{"rate":"1","updatetime":"invalid"}}`
	})
	now := time.Date(2026, 1, 1, 15, 59, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	for i := 0; i < jisuDailyLimit-1; i++ {
		if !s.reserve(now) {
			t.Fatal(i)
		}
	}
	for _, query := range []string{"from=USD&to=CNY", "from=USD&to=CNY", "from=CNY&to=USD"} {
		if !requestFX(t, s, "fake-key", query, 200).Reference {
			t.Fatal(query)
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
	now = now.Add(time.Minute)
	requestFX(t, s, "fake-key", "from=CNY&to=USD", 200)
	if calls != 2 {
		t.Fatal(calls)
	}
}

func TestFXBadData(t *testing.T) {
	for _, body := range []string{"invalid", `{"result":{"records":[]}}`, `{"result":{"records":[{"end_of_day":"2026-01-02","usd":7.8,"cny":0}]}}`} {
		s := mockFX(func(r *http.Request) string {
			if r.URL.String() == hkmaEndpoint {
				return body
			}
			return `{"status":"0","result":{"rate":"0","updatetime":"2026-01-02"}}`
		})
		requestFX(t, s, "fake-key", "from=USD&to=CNY", 502)
	}
}
