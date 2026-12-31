package controllers

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	jisuEndpoint   = "https://api.jisuapi.com/exchange/convert"
	hkmaEndpoint   = "https://api.hkma.gov.hk/public/market-data-and-statistics/monthly-statistical-bulletin/er-ir/er-eeri-daily?pagesize=2&sortby=end_of_day&sortorder=desc"
	jisuDailyLimit = 90
)

type fxQuote struct {
	Rate      float64 `json:"rate"`
	Source    string  `json:"source"`
	UpdatedAt string  `json:"updatedAt"`
	Reference bool    `json:"reference"`
}

type fxPair struct {
	sync.Mutex
	quote  fxQuote
	expiry time.Time
}

type fxService struct {
	client *http.Client
	now    func() time.Time
	pairs  sync.Map // 仅存白名单内的有序货币对

	quotaMu  sync.Mutex
	day      string
	attempts int

	hkmaMu       sync.Mutex
	record       map[string]json.RawMessage
	recordExpiry time.Time
}

var quotes = &fxService{
	now: time.Now,
	client: &http.Client{
		Timeout:       3 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	},
}

func Quote(c *gin.Context) {
	quotes.serve(c, strings.TrimSpace(os.Getenv("JISU_APPKEY")))
}

func fxCurrency(s string) bool {
	switch s {
	case "CNY", "USD", "HKD", "EUR", "JPY", "GBP", "AUD", "CAD":
		return true
	}
	return false
}

func (s *fxService) serve(c *gin.Context, key string) {
	from, to := strings.ToUpper(c.Query("from")), strings.ToUpper(c.Query("to"))
	if !fxCurrency(from) || !fxCurrency(to) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供有效的源币种和目标币种"})
		return
	}
	if from == to {
		c.JSON(http.StatusOK, fxQuote{Rate: 1, Source: "同币种", UpdatedAt: s.now().UTC().Format(time.RFC3339)})
		return
	}
	ctx := c.Request.Context()
	if key != "" {
		if q, ok := s.jisu(ctx, key, from, to); ok {
			c.JSON(http.StatusOK, q)
			return
		}
	}
	if q, ok := s.hkma(ctx, from, to); ok {
		c.JSON(http.StatusOK, q)
		return
	}
	c.JSON(http.StatusBadGateway, gin.H{"error": "暂时无法获取汇率，请稍后重试"})
}

// 按北京时间计数，失败请求也占用额度。
func (s *fxService) reserve(now time.Time) bool {
	s.quotaMu.Lock()
	defer s.quotaMu.Unlock()
	day := now.UTC().Add(8 * time.Hour).Format(time.DateOnly)
	if day != s.day {
		s.day, s.attempts = day, 0
	}
	if s.attempts >= jisuDailyLimit {
		return false
	}
	s.attempts++
	return true
}

func (s *fxService) jisu(ctx context.Context, key, from, to string) (fxQuote, bool) {
	value, _ := s.pairs.LoadOrStore(from+to, &fxPair{})
	pair := value.(*fxPair)
	pair.Lock()
	defer pair.Unlock()
	now := s.now()
	if now.Before(pair.expiry) {
		return pair.quote, pair.quote.Rate > 0
	}
	if ctx.Err() != nil || !s.reserve(now) {
		return fxQuote{}, false
	}

	params := url.Values{"appkey": {key}, "from": {from}, "to": {to}, "amount": {"1"}}
	var response struct {
		Status json.Number `json:"status"`
		Result struct {
			Rate      json.Number `json:"rate"`
			UpdatedAt string      `json:"updatetime"`
		} `json:"result"`
	}
	ok := s.fetch(ctx, jisuEndpoint+"?"+params.Encode(), &response)
	rate, _ := response.Result.Rate.Float64()
	updated := strings.TrimSpace(response.Result.UpdatedAt)
	if !ok || response.Status.String() != "0" || !validRate(rate) || updated == "" {
		pair.quote = fxQuote{}
		if ctx.Err() == nil {
			pair.expiry = now.Add(10 * time.Minute)
		}
		return fxQuote{}, false
	}
	pair.quote = fxQuote{Rate: rate, Source: "极速数据", UpdatedAt: updated}
	pair.expiry = now.Add(time.Hour)
	return pair.quote, true
}

func (s *fxService) hkma(ctx context.Context, from, to string) (fxQuote, bool) {
	s.hkmaMu.Lock()
	defer s.hkmaMu.Unlock()
	now := s.now()
	if !now.Before(s.recordExpiry) {
		var response struct {
			Result struct {
				Records []map[string]json.RawMessage `json:"records"`
			} `json:"result"`
		}
		if !s.fetch(ctx, hkmaEndpoint, &response) || len(response.Result.Records) == 0 {
			if ctx.Err() == nil {
				s.record = nil
				s.recordExpiry = now.Add(30 * time.Second)
			}
			return fxQuote{}, false
		}
		s.record = response.Result.Records[0]
		s.recordExpiry = now.Add(6 * time.Hour)
	}
	var date string
	if json.Unmarshal(s.record["end_of_day"], &date) != nil || date == "" {
		s.retryHKMA(now)
		return fxQuote{}, false
	}
	hkd := func(currency string) float64 {
		if currency == "HKD" {
			return 1
		}
		var unit float64
		if json.Unmarshal(s.record[strings.ToLower(currency)], &unit) != nil || !validRate(unit) {
			return 0
		}
		return unit
	}
	rate := hkd(from) / hkd(to)
	if !validRate(rate) {
		s.retryHKMA(now)
		return fxQuote{}, false
	}
	return fxQuote{Rate: rate, Source: "香港金融管理局", UpdatedAt: date, Reference: true}, true
}

func (s *fxService) retryHKMA(now time.Time) {
	if retry := now.Add(30 * time.Second); retry.Before(s.recordExpiry) {
		s.recordExpiry = retry
	}
}

func validRate(rate float64) bool {
	return rate > 0 && !math.IsInf(rate, 0)
}

// 请求错误可能包含带密钥的完整地址，禁止记录或转发。
func (s *fxService) fetch(ctx context.Context, endpoint string, out any) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return false
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return err == nil && json.Unmarshal(body, out) == nil
}
