package util

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

// defaultUpdateMirrors 是 GitHub Releases 下载受限时的备用加速前缀。
// 通过镜像获取的更新包同样会由 MyGo 使用应用内置公钥强制验签。
var defaultUpdateMirrors = []string{
	"https://gh-proxy.com/",
	"https://ghproxy.net/",
	"https://gh.llkk.cc/",
}

// NewUpdateHTTPClient 为 MyGo 内置更新器创建带重试与镜像回退的 HTTP 客户端。
// 设置环境变量 ZCOMPOSE_UPDATE_MIRRORS 可覆盖镜像列表（逗号分隔；设为空字符串则只走直连）。
func NewUpdateHTTPClient() *http.Client {
	mirrors := updateMirrorList()
	base := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   4 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          16,
		TLSHandshakeTimeout:   6 * time.Second,
		ResponseHeaderTimeout: 6 * time.Second,
		IdleConnTimeout:       60 * time.Second,
	}
	return &http.Client{Transport: &updateTransport{base: base, mirrors: mirrors}}
}

func updateMirrorList() []string {
	if raw, ok := os.LookupEnv("ZCOMPOSE_UPDATE_MIRRORS"); ok {
		var out []string
		for _, item := range strings.Split(raw, ",") {
			m := strings.TrimSpace(item)
			if m != "" {
				if !strings.HasSuffix(m, "/") {
					m += "/"
				}
				out = append(out, m)
			}
		}
		return out
	}
	return append([]string(nil), defaultUpdateMirrors...)
}

type updateTransport struct {
	base    http.RoundTripper
	mirrors []string
	rotate  atomic.Uint32
}

func (t *updateTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	u := req.URL
	if len(t.mirrors) == 0 || u == nil || u.Scheme != "https" || u.Host != "github.com" ||
		!strings.Contains(u.Path, "/releases/") {
		return t.base.RoundTrip(req)
	}
	// 候选顺序轮换：若上一次在 GitHub 直连后的 CDN 跳转被限制，
	// 下一次 MyGo 重试会直接从备用镜像开始，避免反复撞同一个失败节点。
	candidates := make([]string, 0, 1+len(t.mirrors))
	candidates = append(candidates, u.String())
	for _, m := range t.mirrors {
		candidates = append(candidates, m+u.String())
	}
	start := int((t.rotate.Add(1) - 1) % uint32(len(candidates)))
	var lastErr error
	for i := 0; i < len(candidates); i++ {
		raw := candidates[(start+i)%len(candidates)]
		parsed, err := url.Parse(raw)
		if err != nil {
			lastErr = err
			continue
		}
		clone := req.Clone(req.Context())
		clone.URL = parsed
		clone.Host = parsed.Host
		resp, err := t.base.RoundTrip(clone)
		if err != nil {
			lastErr = err
			if req.Context().Err() != nil {
				return nil, req.Context().Err()
			}
			continue
		}
		if isUpdateRetryStatus(resp.StatusCode) {
			resp.Body.Close()
			lastErr = fmt.Errorf("GET %s: %s", raw, resp.Status)
			continue
		}
		return resp, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no update download source available")
	}
	return nil, lastErr
}

func isUpdateRetryStatus(code int) bool {
	return code == http.StatusForbidden || code == http.StatusRequestTimeout ||
		code == http.StatusTooManyRequests || code >= 500
}
