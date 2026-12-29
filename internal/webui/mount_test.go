package webui

import (
	"net/http/httptest"
	"net/url"
	"os"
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
		{"192.0.2.8:123", nil, "./"},
		{"192.0.2.9:123", []string{"/unexpected"}, "./"},
		{"192.0.2.8:123", []string{"/a", "/b"}, "./"},
		{"192.0.2.8:123", []string{"/x/../y"}, "./"},
		{"192.0.2.8:123", []string{"//other.example"}, "./"},
		{"192.0.2.8:123", []string{"/%2e%2e"}, "./"},
		{"192.0.2.8:123", []string{`/x"><script>`}, "./"},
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
			want := tc.base
			if want == "./" && strings.HasPrefix(url, "/settings/") {
				want = "../../"
			}
			if w.Code != 200 || w.Body.String() != strings.ReplaceAll(page, "./", want) || !strings.Contains(w.Header().Get("Vary"), "X-Forwarded-Prefix") {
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

func TestCrossHostAssetResolution(t *testing.T) {
	t.Setenv("MYCAL_TRUSTED_PROXIES", "192.0.2.8")
	for _, mount := range []string{"", "/app/calendar"} {
		for _, route := range []string{"/", "/categories", "/trash", "/settings/account/edit", "/settings/account/"} {
			req := httptest.NewRequest("GET", route, nil)
			req.RemoteAddr = "192.0.2.9:123"
			req.Header.Set("X-Forwarded-Prefix", "/ignored")
			public, err := url.Parse("https://example.org" + mount + route)
			if err != nil {
				t.Fatal(err)
			}
			for _, resource := range []string{"assets/main.js", "assets/main.css", "api/v1/events", "categories"} {
				got, err := public.Parse(appBase(req) + resource)
				if err != nil || got.Path != mount+"/"+resource {
					t.Fatalf("from %s got %v (%v)", public, got, err)
				}
			}
		}
	}
}

func TestMountPrefixPolicy(t *testing.T) {
	const key = "MYCAL_TRUSTED_PROXIES"
	// Setenv restores the original environment after testing an unset key.
	t.Setenv(key, "")
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.0.2.50:443"
	req.Header.Set("X-Forwarded-For", "192.0.2.8")
	check := func(prefix, want string) {
		t.Helper()
		req.Header.Set("X-Forwarded-Prefix", prefix)
		if got := appBase(req); got != want {
			t.Fatalf("prefix %q: got %q, want %q", prefix, got, want)
		}
	}
	check("/app/calendar", "/app/calendar/")
	for _, bad := range []string{"//other.host", "/x/../y", "/x%2fy", "https://other.host", "/a?b", "/" + strings.Repeat("a", 256)} {
		check(bad, "./")
	}
	for _, tc := range []struct{ policy, want string }{
		{"*", "/app/calendar/"}, {"", "./"}, {"192.0.2.8", "./"}, {"invalid", "./"}, {"192.0.2.0/24", "/app/calendar/"},
	} {
		t.Setenv(key, tc.policy)
		check("/app/calendar", tc.want)
	}
}
