// Linux only. fnOS authenticates the session before forwarding to app.sock.
package main

import (
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"os"
	"strings"
	"syscall"
	"time"
)

const prefix = "/app/baidupcs"

func gateway(backend string) http.Handler {
	proxy := &httputil.ReverseProxy{
		Rewrite: func(p *httputil.ProxyRequest) {
			r := p.Out
			r.URL.Scheme = "http"
			r.URL.Host = backend
			r.Host = r.URL.Host
			// Only the app's own tokens belong on the backend.
			r.Header.Del("Cookie")
			for _, name := range []string{"web_auth_access_token", "web_auth_refresh_token"} {
				if cookie, err := p.In.Cookie(name); err == nil {
					r.AddCookie(cookie)
				}
			}
			for key := range r.Header {
				if strings.HasPrefix(strings.ToLower(key), "x-trim-") {
					r.Header.Del(key)
				}
			}
		},
		ModifyResponse: func(r *http.Response) error {
			r.Header.Del("Set-Cookie")
			r.Header.Del("Access-Control-Allow-Origin")
			if loc := r.Header.Get("Location"); strings.HasPrefix(loc, "/") {
				r.Header.Set("Location", prefix+loc)
			}
			return nil
		},
	}
	handler := http.StripPrefix(prefix, proxy)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The upstream account store and download directory are shared by all sessions.
		if r.Header.Get("X-Trim-Isadmin") != "true" || r.Header.Get("X-Trim-Userid") == "" {
			http.Error(w, "需要飞牛管理员登录", http.StatusForbidden)
			return
		}
		if r.URL.Path == prefix {
			r.URL.Path += "/"
		}
		if !strings.HasPrefix(r.URL.Path, prefix+"/") {
			http.NotFound(w, r)
			return
		}
		handler.ServeHTTP(w, r)
	})
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: baidupcs-gateway /path/to/app.sock")
	}
	path := os.Args[1]
	listener, err := net.Listen("unix", path)
	check(err)
	// The fnOS gateway worker needs to connect regardless of the NAS user's group.
	check(os.Chmod(path, 0666))
	if os.Geteuid() == 0 {
		check(syscall.Setgroups(nil))
		check(syscall.Setgid(65534))
		check(syscall.Setuid(65534))
	}
	server := http.Server{Handler: gateway("127.0.0.1:18889"), ReadHeaderTimeout: 15 * time.Second, IdleTimeout: 90 * time.Second}
	check(server.Serve(listener))
}
