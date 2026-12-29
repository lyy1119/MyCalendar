package webui

import (
	"net/http"
	"net/netip"
	"os"
	"path"
	"regexp"
	"strings"
	"time"
)

// This policy applies only to URL generation, never to client identity.
// An explicit allowlist checks the TCP peer, not X-Forwarded-For.
func allowsMountPrefix(peer string) bool {
	list, set := os.LookupEnv("MYCAL_TRUSTED_PROXIES")
	if !set || strings.TrimSpace(list) == "*" {
		return true
	}
	addr, err := netip.ParseAddrPort(peer)
	if err != nil {
		return false
	}
	ip := addr.Addr().Unmap()
	for entry := range strings.SplitSeq(list, ",") {
		entry = strings.TrimSpace(entry)
		if p, err := netip.ParsePrefix(entry); err == nil && p.Contains(ip) {
			return true
		}
		if a, err := netip.ParseAddr(entry); err == nil && a.Unmap() == ip {
			return true
		}
	}
	return false
}

// Only literal, unreserved URL segments are accepted in HTML attributes.
var mountPath = regexp.MustCompile(`^/[a-zA-Z0-9._~-]+(/[a-zA-Z0-9._~-]+)*$`)

// Relative URLs follow the browser's public path even when a proxy has
// stripped the mount. Only count directories visible to the upstream.
// Never interpolate an untrusted header or request path into the HTML.
func relativeBase(r *http.Request) string {
	depth := strings.Count(strings.TrimPrefix(r.URL.EscapedPath(), "/"), "/")
	if depth == 0 {
		return "./"
	}
	return strings.Repeat("../", depth)
}

func appBase(r *http.Request) string {
	values := r.Header.Values("X-Forwarded-Prefix")
	if len(values) != 1 || !allowsMountPrefix(r.RemoteAddr) {
		return relativeBase(r)
	}
	prefix := strings.TrimSuffix(values[0], "/")
	if len(prefix) > 256 || !mountPath.MatchString(prefix) || path.Clean(prefix) != prefix {
		return relativeBase(r)
	}
	return prefix + "/"
}

// Rewrite only the relative attributes emitted by Vite, before the browser
// can preload scripts and styles. Never modify the shared static files.
func writeIndex(w http.ResponseWriter, r *http.Request, data []byte) {
	base := appBase(r)
	html := strings.NewReplacer(
		`name="app-base" content="./"`, `name="app-base" content="`+base+`"`,
		` src="./`, ` src="`+base,
		` href="./`, ` href="`+base,
	).Replace(string(data))
	w.Header().Add("Vary", "X-Forwarded-Prefix")
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, "index.html", time.Time{}, strings.NewReader(html))
}
