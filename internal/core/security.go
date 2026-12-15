package core

// Shared security helpers (audit batch B): SSRF-safe fetching, path
// containment, zip limits, and small rate limiting. Stdlib only.

import (
	"context"
	"crypto/subtle"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ---------- path containment ----------

// containedJoin joins elems under root and guarantees the result stays
// inside root, including through symlinks for the parts that exist.
func containedJoin(root string, elems ...string) (string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	// Resolve symlinks in the nearest existing ancestor so a root under
	// a symlinked path (e.g. macOS /tmp, a linked workspace) compares
	// consistently with resolved candidates, even if root itself does
	// not exist yet.
	absRoot = resolveNearestAncestor(absRoot)
	parts := append([]string{absRoot}, elems...)
	cand := filepath.Join(parts...)
	rel, err := filepath.Rel(absRoot, cand)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("路徑超出允許範圍：%s", strings.Join(elems, "/"))
	}
	// If the candidate (or its nearest existing ancestor) is a symlink
	// pointing outside root, refuse.
	check := cand
	for {
		if _, err := os.Lstat(check); err == nil {
			break
		}
		parent := filepath.Dir(check)
		if parent == check {
			break
		}
		check = parent
	}
	// Only an existing component at/below root can be a symlink escape;
	// an ancestor above a not-yet-existing root is already accounted
	// for by resolveNearestAncestor(absRoot).
	if crel, err := filepath.Rel(absRoot, check); err == nil &&
		crel != ".." && !strings.HasPrefix(crel, ".."+string(os.PathSeparator)) {
		if resolved, err := filepath.EvalSymlinks(check); err == nil {
			rrel, err := filepath.Rel(absRoot, resolved)
			if err != nil || rrel == ".." || strings.HasPrefix(rrel, ".."+string(os.PathSeparator)) {
				return "", fmt.Errorf("路徑經 symlink 超出允許範圍：%s", strings.Join(elems, "/"))
			}
		}
	}
	return cand, nil
}

// resolveNearestAncestor resolves symlinks in the nearest existing
// ancestor of path and re-appends the non-existing remainder.
func resolveNearestAncestor(path string) string {
	check := path
	var rest []string
	for {
		if resolved, err := filepath.EvalSymlinks(check); err == nil {
			parts := append([]string{resolved}, rest...)
			return filepath.Join(parts...)
		}
		parent := filepath.Dir(check)
		if parent == check {
			return path
		}
		rest = append([]string{filepath.Base(check)}, rest...)
		check = parent
	}
}

// ---------- SSRF guard ----------

var metadataHosts = map[string]bool{
	"metadata.google.internal": true,
	"metadata":                 true,
	"instance-data":            true,
}

var metadataIPs = map[string]bool{
	"169.254.169.254": true, "100.100.100.200": true,
	"fd00:ec2::254": true, "169.254.170.2": true,
}

// ipIsBlocked reports whether dialing ip is forbidden by default:
// loopback, private, link-local, multicast, unspecified, CGNAT and
// cloud-metadata addresses.
func ipIsBlocked(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if metadataIPs[ip.String()] {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		// 100.64.0.0/10 CGNAT, 192.0.0.0/24, 198.18.0.0/15 benchmarking,
		// 240.0.0.0/4 reserved.
		switch {
		case v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127:
			return true
		case v4[0] == 192 && v4[1] == 0 && v4[2] == 0:
			return true
		case v4[0] == 198 && (v4[1] == 18 || v4[1] == 19):
			return true
		case v4[0] >= 240:
			return true
		}
	}
	return false
}

// privateHostAllowlist parses HERDINGCATS_ALLOW_PRIVATE_HOSTS plus any
// explicit per-call entries ("host" or "host:port", comma separated).
func privateHostAllowlist(extra []string) map[string]bool {
	out := map[string]bool{}
	add := func(s string) {
		for _, h := range strings.Split(s, ",") {
			h = strings.ToLower(strings.TrimSpace(h))
			if h != "" {
				out[h] = true
			}
		}
	}
	add(os.Getenv("HERDINGCATS_ALLOW_PRIVATE_HOSTS"))
	for _, e := range extra {
		add(e)
	}
	return out
}

func hostAllowlisted(allow map[string]bool, hostport string) bool {
	hostport = strings.ToLower(hostport)
	if allow[hostport] {
		return true
	}
	host, _, err := net.SplitHostPort(hostport)
	if err == nil && allow[strings.ToLower(host)] {
		return true
	}
	return allow[strings.ToLower(hostport)]
}

// ssrfPolicy decides per-host whether private addresses may be dialed.
// Private dialing requires BOTH an explicit allowlist entry for that
// exact host AND explicit user confirmation for this import.
type ssrfPolicy struct {
	allowPrivate map[string]bool
	confirmed    bool
	// lookup is injectable for tests.
	lookup func(ctx context.Context, host string) ([]net.IP, error)
}

func defaultLookup(ctx context.Context, host string) ([]net.IP, error) {
	if ip := net.ParseIP(host); ip != nil {
		return []net.IP{ip}, nil
	}
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	ips := make([]net.IP, 0, len(addrs))
	for _, a := range addrs {
		ips = append(ips, a.IP)
	}
	return ips, nil
}

// checkURL validates scheme/userinfo/metadata and resolves the host,
// refusing blocked addresses unless allowlisted+confirmed. Returns a
// typed error so callers can offer the confirm+allowlist flow.
type ssrfBlockedError struct {
	Host    string
	Private bool // true when confirm+allowlist could permit it
	Msg     string
}

func (e *ssrfBlockedError) Error() string { return e.Msg }

func (p *ssrfPolicy) checkURL(ctx context.Context, raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return fmt.Errorf("網址不合法：%s", raw)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("只允許 http/https 網址：%s", u.Scheme)
	}
	if u.User != nil {
		return fmt.Errorf("網址裡不要放帳號密碼（會外洩到 log/歷史）")
	}
	host := strings.ToLower(u.Hostname())
	if metadataHosts[host] {
		return &ssrfBlockedError{Host: host, Msg: "拒絕雲端 metadata 網址：" + host}
	}
	lookup := p.lookup
	if lookup == nil {
		lookup = defaultLookup
	}
	ips, err := lookup(ctx, host)
	if err != nil {
		return fmt.Errorf("解析主機 %s 失敗：%v", host, err)
	}
	if len(ips) == 0 {
		return fmt.Errorf("主機 %s 沒有解析到任何位址", host)
	}
	for _, ip := range ips {
		if metadataIPs[ip.String()] {
			return &ssrfBlockedError{Host: host, Msg: "拒絕雲端 metadata 位址：" + host}
		}
		if ipIsBlocked(ip) {
			if p.confirmed && hostAllowlisted(p.allowPrivate, u.Host) {
				continue
			}
			return &ssrfBlockedError{Host: u.Host, Private: true,
				Msg: fmt.Sprintf("拒絕連向私有/內部位址 %s（%s）。若這是公司私有 GitLab/Azure，請明確確認並把主機加入 allowlist 後再匯入", u.Host, ip)}
		}
	}
	return nil
}

// httpClient returns a client whose dialer re-resolves and re-validates
// every connection (initial + each redirect target), then dials the
// validated IP directly, closing the DNS-rebinding TOCTOU window.
// Proxies are disabled so they cannot bypass validation.
func (p *ssrfPolicy) httpClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	lookup := p.lookup
	if lookup == nil {
		lookup = defaultLookup
	}
	tr := &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			if metadataHosts[strings.ToLower(host)] {
				return nil, fmt.Errorf("拒絕雲端 metadata 網址：%s", host)
			}
			ips, err := lookup(ctx, host)
			if err != nil {
				return nil, err
			}
			var lastErr error
			for _, ip := range ips {
				if metadataIPs[ip.String()] {
					return nil, fmt.Errorf("拒絕雲端 metadata 位址：%s", host)
				}
				if ipIsBlocked(ip) && !(p.confirmed && hostAllowlisted(p.allowPrivate, addr)) {
					return nil, &ssrfBlockedError{Host: addr, Private: true,
						Msg: fmt.Sprintf("拒絕連向私有/內部位址 %s（%s）", addr, ip)}
				}
				conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			if lastErr == nil {
				lastErr = fmt.Errorf("主機 %s 沒有可用位址", host)
			}
			return nil, lastErr
		},
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: timeout,
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("重新導向太多次（上限 5）")
			}
			// Re-validate every redirect target before following it.
			return p.checkURL(req.Context(), req.URL.String())
		},
	}
}

// ---------- zip limits ----------

const (
	maxZipFiles      = 200
	maxZipFileBytes  = 8 << 20
	maxZipTotalBytes = 32 << 20
	maxUploadBytes   = 20 << 20
	maxRequestBody   = 1 << 20
)

// readZipEntryLimited reads one zip entry enforcing per-file and
// remaining-total caps (declared sizes are not trusted).
func readZipEntryLimited(rc io.Reader, remaining *int64) ([]byte, error) {
	limit := int64(maxZipFileBytes)
	if *remaining < limit {
		limit = *remaining
	}
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("zip 內容超過大小上限（單檔 %dMB / 總量 %dMB）",
			maxZipFileBytes>>20, maxZipTotalBytes>>20)
	}
	*remaining -= int64(len(data))
	return data, nil
}

// ---------- rate limiting (mod bridge actions) ----------

type rateLimiter struct {
	mu     sync.Mutex
	events map[string][]time.Time
	limit  int
	window time.Duration
	now    func() time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{events: map[string][]time.Time{}, limit: limit, window: window, now: time.Now}
}

// allow records one event for key and reports whether it is within limit.
func (r *rateLimiter) allow(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	cutoff := now.Add(-r.window)
	kept := r.events[key][:0]
	for _, t := range r.events[key] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= r.limit {
		r.events[key] = kept
		return false
	}
	r.events[key] = append(kept, now)
	return true
}

// ---------- constant-time token compare ----------

func tokenEqual(got, want string) bool {
	if want == "" || len(got) != len(want) {
		// Still do a compare to avoid trivial length timing differences
		// mattering in practice; length itself is not secret.
		subtle.ConstantTimeCompare([]byte(got), []byte(got))
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

// validCSSColor is the single color gate for imported/shared data.
func validCSSColor(s string) bool { return colorRe.MatchString(s) }

func sanitizeCSSColor(s, fallback string) string {
	if validCSSColor(s) {
		return s
	}
	return fallback
}

func splitCSVFlag(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	return []string{v}
}
