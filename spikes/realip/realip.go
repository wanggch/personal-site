// Package realip 是技术预研原型（一次性代码）：S-02 取访客真实 IP。
//
// 链路：访客 → Cloudflare → nginx（real_ip 模块按 CF-Connecting-IP 还原 $remote_addr）
// → 本程序（只监听 127.0.0.1）。nginx 用 proxy_set_header X-Real-IP $remote_addr 传过来。
// 规则：只有直接连接方是本机回环地址时，才信任 X-Real-IP；否则用 TCP 连接的对端地址。
package realip

import (
	"net"
	"net/http"
	"strings"
)

func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer := net.ParseIP(host)
	if peer != nil && peer.IsLoopback() {
		if v := strings.TrimSpace(r.Header.Get("X-Real-IP")); net.ParseIP(v) != nil {
			return v
		}
	}
	return host
}
