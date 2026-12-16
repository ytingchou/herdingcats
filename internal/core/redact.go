package core

import (
	"regexp"
	"strings"
)

// Redaction for logs/audit/API display. Covers key=value assignments,
// known token formats, auth headers, URL credentials/query secrets,
// emails, home paths, and JWTs. The share sanitizer (share.go) is the
// stricter pipeline for exported content; this is the always-on floor
// for anything written to state/audit/logs.
var redactPatterns = []struct {
	re   *regexp.Regexp
	repl string
}{
	{regexp.MustCompile(`-----BE` + `GIN [A-Z ]*PRIV` + `ATE KEY-----[\s\S]*?-----EN` + `D [A-Z ]*PRIV` + `ATE KEY-----`), "[REDACTED]"},
	{regexp.MustCompile(`(?im)^(\s*(?:Authorization|Proxy-Authorization|X-Api-Key|Api-Key|Cookie|Set-Cookie)\s*:\s*)\S.*$`), "${1}[REDACTED]"},
	{regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+/=-]{8,}`), "Bearer [REDACTED]"},
	{regexp.MustCompile(`(?i)\b(api[_-]?key|access[_-]?token|auth[_-]?token|refresh[_-]?token|id[_-]?token|password|passwd|pwd|secret|client[_-]?secret|private[_-]?key|credential|token|session|cookie)\b(\s*[:=]\s*)("[^"]*"|'[^']*'|[^\s,;]+)`), "${1}${2}[REDACTED]"},
	{regexp.MustCompile(`\b(sk-[A-Za-z0-9_-]{8,}|ghp_[A-Za-z0-9]{8,}|gho_[A-Za-z0-9]{8,}|github_pat_[A-Za-z0-9_]{8,}|glpat-[A-Za-z0-9_-]{8,}|xox[baprs]-[A-Za-z0-9-]{8,}|AKIA[0-9A-Z]{16}|AIza[A-Za-z0-9_-]{20,}|hf_[A-Za-z0-9]{20,}|npm_[A-Za-z0-9]{20,}|eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{5,})\b`), "[REDACTED]"},
	{regexp.MustCompile(`(?i)\b(https?://)[^/\s:@]+:[^/\s@]+@`), "${1}[REDACTED]@"},
	{regexp.MustCompile(`(?i)([?&](?:api[_-]?key|access[_-]?token|auth[_-]?token|token|key|secret|password|signature|sig)=)[^&\s"'<>]+`), "${1}[REDACTED]"},
	{regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`), "[REDACTED]"},
	{regexp.MustCompile(`(/(?:home|Users)/)[^/\s:'"\[]+`), "${1}[REDACTED]"},
	{regexp.MustCompile(`(?i)([A-Za-z]:\\Users\\)[^\\\s:'"\[]+`), "${1}[REDACTED]"},
}

// Redact removes credential-looking substrings from logs and reports.
func Redact(s string) string {
	for _, p := range redactPatterns {
		s = p.re.ReplaceAllString(s, p.repl)
	}
	return s
}

// redactURLForDisplay strips userinfo and secret query params from a URL
// before it is shown in UI/CLI/audit. Non-URL strings pass through Redact.
func redactURLForDisplay(raw string) string {
	s := strings.TrimSpace(raw)
	if !strings.Contains(s, "://") {
		return Redact(s)
	}
	// Keep scheme + host + path shape; drop userinfo entirely and mask
	// secret-looking query values via Redact.
	if i := strings.Index(s, "://"); i >= 0 {
		rest := s[i+3:]
		if at := strings.LastIndex(rest, "@"); at >= 0 {
			if slash := strings.Index(rest, "/"); slash < 0 || at < slash {
				s = s[:i+3] + "[REDACTED]@" + rest[at+1:]
			}
		}
	}
	return Redact(s)
}

// redactArgForDisplay masks one CLI/command argument that looks secret:
// --flag=value with a secret flag name, bearer/key formats, URL creds.
func redactArgForDisplay(arg string) string {
	if k, v, ok := strings.Cut(arg, "="); ok && credKeyRe.MatchString(k) && v != "" &&
		!strings.HasPrefix(v, "$") {
		return k + "=[REDACTED]"
	}
	return redactURLForDisplay(arg)
}
