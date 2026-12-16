package core

import (
	"strings"
	"testing"
)

func TestArtifactCollaborationAPI(t *testing.T) {
	ws, h := testWeb(t)
	a := ws.app
	art := a.createArtifact("週報", "csv", "項目,數量\n完成,3\n進行,2", "architect", "", "", "", "")
	a.store.Save()
	rec := webReq(h, "POST", "/api/artifacts/edit", `{"id":"`+art.ID+`","content":"項目,數量\n完成,4\n進行,1"}`, testWebToken)
	if rec.Code != 200 || art.CurrentVersion != 2 {
		t.Fatalf("edit code=%d version=%d body=%s", rec.Code, art.CurrentVersion, rec.Body)
	}
	rec = webReq(h, "POST", "/api/artifacts/comment", `{"id":"`+art.ID+`","body":"請補風險段落"}`, testWebToken)
	if rec.Code != 200 || len(art.Comments) != 1 {
		t.Fatalf("comment code=%d comments=%d", rec.Code, len(art.Comments))
	}
	rec = webReq(h, "GET", "/api/artifacts/"+art.ID+"/download?format=print", "", testWebToken)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "@media print") {
		t.Fatalf("print export code=%d", rec.Code)
	}
	if detectArtifactKind("a,b\n1,2", "") != "csv" || detectArtifactKind(`{"a":1}`, "") != "json" {
		t.Fatal("csv/json kind detection")
	}
}

func TestDesignPhase2Assets(t *testing.T) {
	for _, want := range []string{"function icon(", "hydrateIcons", "artRender", "galThumb", "artifactEdit", "artifactComment"} {
		if !strings.Contains(webHTML, want) {
			t.Fatalf("webHTML missing %q", want)
		}
	}
	if strings.Contains(webHTML, `\\`) {
		t.Fatal("double backslash in composed webHTML")
	}
	if paletteByName("deep-sea").accent != "#22d3ee" {
		t.Fatal("palette registry")
	}
	if len(webCSS) == 0 || len(webJS) == 0 || len(webTemplate) == 0 {
		t.Fatal("embed assets empty")
	}
}
