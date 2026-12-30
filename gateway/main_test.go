package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.RequestURI != "/api/v1/stream/play/abc/a%20b?x=1" || r.Header.Get("Range") != "bytes=1-2" ||
			r.Header.Get("Authorization") != "Bearer test" || r.Header.Get("Cookie") != "web_auth_access_token=test" ||
			r.Header.Get("X-Trim-Userid") != "" {
			t.Error("path or header mismatch")
		}
		w.Header().Set("Set-Cookie", "other=bad")
		w.WriteHeader(http.StatusPartialContent)
		w.Write([]byte("ok"))
	}))
	defer upstream.Close()
	h := gateway(upstream.Listener.Addr().String())
	for _, tc := range []struct {
		path, admin string
		status      int
	}{
		{prefix + "/", "", 403},
		{prefix + "/api/v1/tasks/summary", "false", 403},
		{prefix + "x/", "true", 404},
		{prefix + "/api/v1/stream/play/abc/a%20b?x=1", "true", 206},
	} {
		r := httptest.NewRequest("GET", tc.path, nil)
		r.Header.Set("X-Trim-Isadmin", tc.admin)
		r.Header.Set("X-Trim-Userid", "1000")
		r.Header.Set("Range", "bytes=1-2")
		r.Header.Set("Authorization", "Bearer test")
		r.Header.Set("Cookie", "nas=private; web_auth_access_token=test")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status || w.Header().Get("Set-Cookie") != "" || (tc.status == 206 && w.Body.String() != "ok") {
			t.Errorf("%s: %d %s", tc.path, w.Code, w.Body.String())
		}
	}
}
