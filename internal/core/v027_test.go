package core

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// v0.27: assistant-ui chat is the default page, bundle assets are
// token-gated and embedded, classic UI stays as ?ui=old fallback.
func TestAssistantUIChatDefaultAndFallback(t *testing.T) {
	ws := &webServer{token: testWebToken}
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		ws.page(rec, httptest.NewRequest("GET", path, nil))
		return rec
	}
	rec := get("/?token=" + testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "assets/chat.js") {
		t.Fatalf("default page should be assistant-ui chat: %d", rec.Code)
	}
	rec = get("/?ui=old&token=" + testWebToken)
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "assets/chat.js") {
		t.Fatalf("?ui=old should serve classic UI: %d", rec.Code)
	}
	if rec = get("/assets/chat.js"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("bundle without token: %d", rec.Code)
	}
	rec = get("/assets/chat.js?token=" + testWebToken)
	if rec.Code != 200 || len(rec.Body.Bytes()) < 100000 {
		t.Fatalf("bundle too small/missing: %d %d bytes", rec.Code, rec.Body.Len())
	}
	if strings.Contains(chatBundleJS, "cdn.") || strings.Contains(chatHTML, "http://") {
		t.Fatal("chat UI must not load from a CDN (offline constraint)")
	}
}
