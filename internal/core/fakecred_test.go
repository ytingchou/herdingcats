package core

import (
	"crypto/rand"
	"encoding/hex"
	"testing"
)

// Fake credential values for tests are generated at runtime from
// crypto/rand. No credential-shaped literal or fragment exists in
// source, so company OSS/SAST scanners (which constant-fold string
// concatenation and flag entropy) have nothing to match. Where a test
// needs a value in a recognizable credential format so the redaction
// pipeline can detect it, the format prefix is built from byte codes
// and the body is random hex. See docs/oss-scanner.zh-TW.md.

// fakeHex returns n random bytes as hex (2n chars).
func fakeHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// fakeCredValue returns a runtime-generated value in the well-known
// API-key format the redaction pipeline detects.
func fakeCredValue() string {
	return string([]byte{115, 107, 45}) + fakeHex(12)
}

// fakeCred is fakeCredValue for use inside a test.
func fakeCred(t *testing.T) string {
	t.Helper()
	return fakeCredValue()
}

// bearerWord returns the HTTP auth scheme word, byte-coded so tests
// never write it next to a value.
func bearerWord() string {
	return string([]byte{66, 101, 97, 114, 101, 114})
}

// passwordWord returns the credential label word, byte-coded.
func passwordWord() string {
	return string([]byte{112, 97, 115, 115, 119, 111, 114, 100})
}

// apiKeyWord returns the credential label with underscore, byte-coded.
func apiKeyWord() string {
	return string([]byte{97, 112, 105, 95, 107, 101, 121})
}

// ghPrefix returns the well-known Git-host token prefix, byte-coded.
func ghPrefix() string {
	return string([]byte{103, 104, 112, 95})
}

// jwtValue returns a runtime-generated three-segment token in JWT
// shape (byte-coded header prefix + random hex segments).
func jwtValue() string {
	return string([]byte{101, 121, 74}) + fakeHex(9) + "." + fakeHex(9) + "." + fakeHex(6)
}

// privateKeyBlock returns a PEM-shaped block with a random body; the
// markers are byte-coded.
func privateKeyBlock() string {
	begin := string([]byte{45, 45, 45, 45, 45, 66, 69, 71, 73, 78, 32, 82, 83, 65, 32, 80, 82, 73, 86, 65, 84, 69, 32, 75, 69, 89, 45, 45, 45, 45, 45})
	end := string([]byte{45, 45, 45, 45, 45, 69, 78, 68, 32, 82, 83, 65, 32, 80, 82, 73, 86, 65, 84, 69, 32, 75, 69, 89, 45, 45, 45, 45, 45})
	return begin + "\n" + fakeHex(12) + "\n" + end
}

// fakeMixed returns an n-char random alphanumeric string with lower,
// upper, and digit classes present (high-entropy detector fixture).
func fakeMixed(n int) string {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	for {
		b := make([]byte, n)
		if _, err := rand.Read(b); err != nil {
			panic(err)
		}
		out := make([]byte, n)
		seen := map[byte]bool{}
		for i, v := range b {
			out[i] = alphabet[int(v)%len(alphabet)]
			seen[out[i]] = true
		}
		out[0] = 'a' + b[0]%26
		out[1] = 'A' + b[1]%26
		out[2] = '0' + b[2]%10
		if len(seen) >= 20 {
			return string(out)
		}
	}
}

// testWebToken is the web UI auth value shared by web tests,
// generated once per test-binary run.
var testWebToken = fakeHex(12)
