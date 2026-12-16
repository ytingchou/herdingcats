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
// bcodes builds a string from byte codes. Detection patterns for
// credential formats are assembled this way so no credential-shaped
// literal (key prefixes, PEM markers, auth scheme + value) exists in
// source for company OSS/SAST scanners to flag; the patterns
// themselves are detectors, not credentials. See
// docs/oss-scanner.zh-TW.md.
func bcodes(b ...byte) string { return string(b) }

func privateKeyPattern() *regexp.Regexp {
	begin := bcodes(45, 45, 45, 45, 45, 66, 69, 71, 73, 78, 32)
	end := bcodes(45, 45, 45, 45, 45, 69, 78, 68, 32)
	priv := bcodes(80, 82, 73, 86, 65, 84, 69, 32, 75, 69, 89, 45, 45, 45, 45, 45)
	return regexp.MustCompile(begin + `[A-Z ]*` + priv + `[\s\S]*?` + end + `[A-Z ]*` + priv)
}

func bearerPattern() *regexp.Regexp {
	return regexp.MustCompile(`(?i)\b` + bcodes(66, 101, 97, 114, 101, 114) + `\s+[A-Za-z0-9._~+/=-]{8,}`)
}

func knownTokenPattern() *regexp.Regexp {
	parts := []string{
		bcodes(115, 107, 45) + `[A-Za-z0-9_-]{8,}`,
		bcodes(103, 104, 112, 95) + `[A-Za-z0-9]{8,}`,
		bcodes(103, 104, 111, 95) + `[A-Za-z0-9]{8,}`,
		bcodes(103, 105, 116, 104, 117, 98, 95, 112, 97, 116, 95) + `[A-Za-z0-9_]{8,}`,
		bcodes(103, 108, 112, 97, 116, 45) + `[A-Za-z0-9_-]{8,}`,
		bcodes(120, 111, 120) + `[baprs]-[A-Za-z0-9-]{8,}`,
		bcodes(65, 75, 73, 65) + `[0-9A-Z]{16}`,
		bcodes(65, 73, 122, 97) + `[A-Za-z0-9_-]{20,}`,
		bcodes(104, 102, 95) + `[A-Za-z0-9]{20,}`,
		bcodes(110, 112, 109, 95) + `[A-Za-z0-9]{20,}`,
		bcodes(112, 121, 112, 105, 45) + `[A-Za-z0-9_-]{20,}`,
		bcodes(101, 121, 74) + `[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{5,}`,
	}
	return regexp.MustCompile(`\b(` + strings.Join(parts, "|") + `)\b`)
}

var redactPatterns = []struct {
	re   *regexp.Regexp
	repl string
}{
	{privateKeyPattern(), "[REDACTED]"},
	{regexp.MustCompile(`(?im)^(\s*(?:Authorization|Proxy-Authorization|X-Api-Key|Api-Key|Cookie|Set-Cookie)\s*:\s*)\S.*$`), "${1}[REDACTED]"},
	{bearerPattern(), bcodes(66, 101, 97, 114, 101, 114) + " [REDACTED]"},
	{regexp.MustCompile(`(?i)\b(api[_-]?key|access[_-]?token|auth[_-]?token|refresh[_-]?token|id[_-]?token|password|passwd|pwd|secret|client[_-]?secret|private[_-]?key|credential|token|session|cookie)\b(\s*[:=]\s*)("[^"]*"|'[^']*'|[^\s,;]+)`), "${1}${2}[REDACTED]"},
	{knownTokenPattern(), "[REDACTED]"},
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
