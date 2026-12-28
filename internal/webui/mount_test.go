package webui

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestMountedEntry(t *testing.T) {
	t.Setenv("MYCAL_TRUSTED_PROXIES", "192.0.2.8, 2001:db8::/64")
	const page = `<meta name="app-base" content="./"><script src="./assets/main.js"></script><link href="./theme.css">`
	h := NewSPAHandler(fstest.MapFS{"index.html": {Data: []byte(page)}})
	for _, tc := range []struct {
		peer     string
		prefixes []string
		base     string
	}{
		{"192.0.2.8:123", []string{"/app/example"}, "/app/example/"},
		{"[2001:db8::1]:123", []string{"/notes/"}, "/notes/"},
		{"192.0.2.8:123", nil, "/"},
		{"192.0.2.9:123", []string{"/unexpected"}, "/"},
		{"192.0.2.8:123", []string{"/a", "/b"}, "/"},
		{"192.0.2.8:123", []string{"/x/../y"}, "/"},
		{"192.0.2.8:123", []string{"//other.example"}, "/"},
		{"192.0.2.8:123", []string{"/%2e%2e"}, "/"},
		{"192.0.2.8:123", []string{`/x"><script>`}, "/"},
	} {
		for _, url := range []string{"/", "/index.html", "/settings/profile/edit?tab=1"} {
			req := httptest.NewRequest("GET", url, nil)
			req.RemoteAddr = tc.peer
			req.Header.Set("Accept", "text/html")
			for _, p := range tc.prefixes {
				req.Header.Add("X-Forwarded-Prefix", p)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != 200 || w.Body.String() != strings.ReplaceAll(page, "./", tc.base) || !strings.Contains(w.Header().Get("Vary"), "X-Forwarded-Prefix") {
				t.Errorf("%s %v %s: %d %s", tc.peer, tc.prefixes, url, w.Code, w.Body.String())
			}
		}
	}
	req := httptest.NewRequest("GET", "/assets/missing.js", nil)
	req.Header.Set("Accept", "text/html")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 404 {
		t.Errorf("missing asset returned %d", w.Code)
	}
}
