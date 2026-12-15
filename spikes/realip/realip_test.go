package realip

import (
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	cases := []struct {
		name, remote, xRealIP, cfIP, want string
	}{
		{"经 nginx 转发，取 X-Real-IP", "127.0.0.1:51234", "203.0.113.7", "", "203.0.113.7"},
		{"经 nginx 转发（IPv6 回环）", "[::1]:51234", "2001:db8::7", "", "2001:db8::7"},
		{"绕过 nginx 直连并伪造 X-Real-IP，忽略伪造值", "198.51.100.9:40000", "1.1.1.1", "", "198.51.100.9"},
		{"绕过 nginx 直连并伪造 CF-Connecting-IP，忽略", "198.51.100.9:40000", "", "1.1.1.1", "198.51.100.9"},
		{"nginx 传来非法值，退回对端地址", "127.0.0.1:51234", "not-an-ip", "", "127.0.0.1"},
		{"本机请求没带头（如定时任务回环调用）", "127.0.0.1:51234", "", "", "127.0.0.1"},
	}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.remote
		if c.xRealIP != "" {
			r.Header.Set("X-Real-IP", c.xRealIP)
		}
		if c.cfIP != "" {
			r.Header.Set("CF-Connecting-IP", c.cfIP)
		}
		if got := ClientIP(r); got != c.want {
			t.Errorf("%s：得到 %s，期望 %s", c.name, got, c.want)
		}
	}
}
