package util

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func okResponse(body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}

func TestUpdateTransportFallsBackOnRateLimit(t *testing.T) {
	tr := &updateTransport{
		base: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host == "github.com" {
				return &http.Response{StatusCode: 429, Status: "429 Too Many Requests", Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header)}, nil
			}
			return okResponse("mirror-ok"), nil
		}),
		mirrors: []string{"https://gh-proxy.com/"},
	}
	req, _ := http.NewRequest(http.MethodGet, "https://github.com/psvmc/z-docker-compose-mygo/releases/latest/download/update-windows-amd64.json", nil)
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatalf("镜像回退失败: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("预期镜像返回 200，实际 %d", resp.StatusCode)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if string(b) != "mirror-ok" {
		t.Fatalf("镜像响应内容不符: %q", string(b))
	}
}

func TestUpdateTransportRotatesAfterFailure(t *testing.T) {
	tr := &updateTransport{
		base: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host != "ghproxy.net" {
				return nil, io.ErrUnexpectedEOF // 模拟直连与前一镜像被阻断
			}
			return okResponse("rotated-ok"), nil
		}),
		mirrors: []string{"https://gh-proxy.com/", "https://ghproxy.net/"},
	}
	raw := "https://github.com/psvmc/z-docker-compose-mygo/releases/download/v1.0.5/z-compose-1.0.5-windows-amd64.tar.gz"
	for i := 0; i < 3; i++ {
		req, _ := http.NewRequest(http.MethodGet, raw, nil)
		resp, err := tr.RoundTrip(req)
		if err != nil {
			t.Fatalf("第 %d 次尝试应轮换到可用镜像: %v", i+1, err)
		}
		resp.Body.Close()
	}
}

func TestUpdateMirrorListOverride(t *testing.T) {
	t.Setenv("ZCOMPOSE_UPDATE_MIRRORS", "https://mirror.example, https://mirror2.example/")
	got := updateMirrorList()
	if len(got) != 2 || got[0] != "https://mirror.example/" || got[1] != "https://mirror2.example/" {
		t.Fatalf("镜像列表解析错误: %v", got)
	}
	t.Setenv("ZCOMPOSE_UPDATE_MIRRORS", "")
	if got := updateMirrorList(); len(got) != 0 {
		t.Fatalf("设为空字符串应禁用镜像: %v", got)
	}
}
