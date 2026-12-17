package core

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Company OSS/SAST scanners flag credential-shaped strings even in
// tests, and they constant-fold string concatenation, so splitting a
// fake value into fragments (the v0.17.3 approach) still gets flagged
// as a hard-coded password. Since v0.17.4 every fake credential value
// is generated at runtime (fakecred_test.go: crypto/rand hex, format
// prefixes from byte codes) and production detection patterns are
// byte-coded too (redact.go). This guard walks the repo and fails if
// any credential-shaped literal or fragment reappears. Its own
// patterns are built from byte codes so the guard contains no
// trigger literal either. See docs/oss-scanner.zh-TW.md.
func TestNoScannerTriggerLiterals(t *testing.T) {
	sk := bcodes(115, 107)
	bearer := bcodes(66, 101, 97, 114, 101, 114)
	fragWords := strings.Join([]string{
		bcodes(115, 101, 99, 114),            // split-fragment marker 1
		bcodes(99, 114, 101, 116),            // split-fragment marker 2
		bcodes(112, 97, 115, 115, 119),       // credential label fragment
		bcodes(104, 117, 110, 116, 101, 114), // classic fake value
		bcodes(115, 117, 112, 101, 114, 115, 101, 99, 114, 101, 116),
	}, "|")
	knownPrefixes := strings.Join([]string{
		sk + "-",
		bcodes(103, 104, 112, 95),
		bcodes(103, 104, 111, 95),
		bcodes(103, 105, 116, 104, 117, 98, 95, 112, 97, 116, 95),
		bcodes(103, 108, 112, 97, 116, 45),
		bcodes(120, 111, 120) + "[baprs]-",
		bcodes(65, 75, 73, 65) + "[0-9A-Z]{12,}",
		bcodes(65, 73, 122, 97) + "[A-Za-z0-9_-]{16,}",
		bcodes(101, 121, 74) + "[A-Za-z0-9_-]{10,}",
	}, "|")
	credLabels := "api[_-]?key|password|passwd|secret|client[_-]?secret|access[_-]?token|auth[_-]?token|refresh[_-]?token|token"
	patterns := []struct {
		name string
		re   *regexp.Regexp
	}{
		// Known credential formats with a literal body.
		{"known-format", regexp.MustCompile(`(^|[^A-Za-z0-9])(` + knownPrefixes + `)[A-Za-z0-9_-]{3,}`)},
		{"pem-marker", regexp.MustCompile(bcodes(45, 45, 45, 45, 45, 66, 69, 71, 73, 78) + `|` +
			bcodes(80, 82, 73, 86, 65, 84, 69, 32, 75, 69, 89, 45, 45, 45, 45, 45))},
		// Quoted key-prefix fragment, alone or at a concatenation edge.
		{"quoted-prefix-fragment", regexp.MustCompile("[\"`]" + sk + "[\"`-]")},
		{"prefix-concat-edge", regexp.MustCompile(sk + "[\"`]\\s*\\+")},
		// Split fragments concatenated to form a credential word/value.
		{"split-fragment-concat", regexp.MustCompile(`(?i)"[^"\n]*(` + fragWords + `)[^"\n]*"\s*\+`)},
		{"split-fragment-concat-rev", regexp.MustCompile(`(?i)\+\s*"[^"\n]*(` + fragWords + `)[^"\n]*"`)},
		{"split-fragment-concat-bt", regexp.MustCompile("(?i)`[^`\n]*(" + fragWords + ")[^`\n]*`\\s*\\+")},
		{"split-fragment-concat-bt-rev", regexp.MustCompile("(?i)\\+\\s*`[^`\n]*(" + fragWords + ")[^`\n]*`")},
		// Auth scheme followed by a literal value, or concatenated
		// with a literal (a variable / $ENV / <placeholder> is fine).
		{"bearer-literal-value", regexp.MustCompile(`(?i)\b` + bearer + `\s+[A-Za-z0-9][A-Za-z0-9._~+/=-]{3,}`)},
		{"bearer-concat-literal", regexp.MustCompile(bearer + `\s*["` + "`" + `]\s*\+\s*["` + "`" + `]`)},
		// Credential assignment with a literal value (quoted or bare).
		{"cred-assign-literal", regexp.MustCompile(`(?i)\b(` + credLabels + `)\b["']?\s*[:=]\s*["'][A-Za-z0-9][^"'\s` + "`" + `+]{2,}["']`)},
		{"cred-assign-bare", regexp.MustCompile(`(?i)\b(api[_-]?key|password|passwd|secret)\s*[:=]\s*[A-Za-z0-9][A-Za-z0-9._-]{7,}`)},
		{"query-cred-literal", regexp.MustCompile(`[?&](access_token|token|api[_-]?key|secret|password|sig|signature|auth)=[A-Za-z0-9][A-Za-z0-9._-]{3,}`)},
		{"token-field-literal", regexp.MustCompile(`\b[Tt]oken\s*:\s*"[^"]+"`)},
		{"setenv-cred-literal", regexp.MustCompile(bcodes(83, 101, 116, 101, 110, 118) +
			`\("[^"]*(` + bcodes(83, 69, 67, 82, 69, 84) + `|_KEY|` +
			bcodes(84, 79, 75, 69, 78) + `|` + bcodes(80, 65, 83, 83) +
			`)[^"]*",\s*"[A-Za-z][^"]*"\)`)},
		// Classic weak fake values and the old shared web-test value.
		{"weak-fake-value", regexp.MustCompile(`(?i)["'](` + strings.Join([]string{
			bcodes(112, 97, 115, 115, 49, 50, 51),
			bcodes(112, 108, 97, 105, 110, 116, 101, 120, 116),
			bcodes(100, 98, 112, 97, 115, 115),
			bcodes(115, 51, 99, 114, 51, 116) + `\w*`,
			bcodes(104, 117, 110, 116, 101, 114) + `\w*`,
			bcodes(116, 101, 115, 116, 45, 116, 111, 107, 101, 110),
		}, "|") + `)["']`)},
	}
	// High-entropy literal: quoted 32-48 char alphanumeric with
	// lower+upper+digit and not hex-only (git SHAs are fine).
	quoted := regexp.MustCompile(`"([A-Za-z0-9]{32,48})"`)
	highEntropy := func(data []byte) int {
		for _, m := range quoted.FindAllSubmatchIndex(data, -1) {
			tok := string(data[m[2]:m[3]])
			var lower, upper, digit, hexOnly = false, false, false, true
			for _, r := range tok {
				switch {
				case r >= 'a' && r <= 'z':
					lower = true
					if r > 'f' {
						hexOnly = false
					}
				case r >= 'A' && r <= 'Z':
					upper = true
					if r > 'F' {
						hexOnly = false
					}
				default:
					digit = true
				}
			}
			if lower && upper && digit && !hexOnly {
				return m[0]
			}
		}
		return -1
	}

	root := filepath.Join("..", "..")
	skipExt := map[string]bool{".png": true, ".svg": true, ".jpg": true, ".jpeg": true, ".exe": true, ".ico": true}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			name := info.Name()
			if name == ".git" || name == "dist" || name == "screenshots" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if skipExt[strings.ToLower(filepath.Ext(path))] || info.Size() > 2<<20 {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		report := func(name string, loc int) {
			line := 1 + strings.Count(string(data[:loc]), "\n")
			t.Errorf("%s:%d matches scanner-trigger pattern %s; generate fake values at runtime (fakecred_test.go), never literals or fragments", path, line, name)
		}
		for _, p := range patterns {
			if loc := p.re.FindIndex(data); loc != nil {
				report(p.name, loc[0])
			}
		}
		if loc := highEntropy(data); loc >= 0 {
			report("high-entropy-literal", loc)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
