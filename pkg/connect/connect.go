package connect

import (
	"net/http"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

var client = &http.Client{
	Transport: &http.Transport{
		DisableKeepAlives: true,
	},
	Timeout: time.Second * 3,
}

// Get 发送请求判断 URL 是否可访问
// 说明：
// 1) 优先 HEAD，失败时降级 GET
// 2) 2xx/3xx 均视为有效（很多站点会重定向）
func Get(rawURL string) bool {
	headReq, _ := http.NewRequest(http.MethodHead, rawURL, nil)
	headReq.Header.Set("User-Agent", "shortener-validator/1.0")

	resp, err := client.Do(headReq)
	if err == nil {
		defer resp.Body.Close()
		return resp.StatusCode >= 200 && resp.StatusCode < 400
	}

	getReq, _ := http.NewRequest(http.MethodGet, rawURL, nil)
	getReq.Header.Set("User-Agent", "shortener-validator/1.0")
	resp, err = client.Do(getReq)
	if err != nil {
		logx.Errorw("util client request error", logx.LogField{Key: "err", Value: err.Error()})
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 400
}
