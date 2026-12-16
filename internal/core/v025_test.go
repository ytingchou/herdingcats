package core

// v0.25 multimodal + deliverable quality tests.

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func zipParts(t *testing.T, data []byte) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("not a valid zip: %v", err)
	}
	out := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		rc.Close()
		out[f.Name] = string(b)
	}
	return out
}

func TestV025PPTXValidityAndEscaping(t *testing.T) {
	in := DeliverableInput{Title: "週報 <script>&\"x\"", Subtitle: "副標", Slides: []DeliverableSlide{
		{Title: "進度 <b>", Bullets: []string{"完成 A & B", "風險：<延遲>"}},
		{Title: "下一步", Bullets: []string{"出貨"}},
	}}
	data, ext, _, err := generateExport(in, "pptx")
	if err != nil || ext != "pptx" {
		t.Fatalf("pptx gen: %v %s", err, ext)
	}
	parts := zipParts(t, data)
	for _, want := range []string{"[Content_Types].xml", "_rels/.rels", "ppt/presentation.xml",
		"ppt/slides/slide1.xml", "ppt/slides/slide2.xml", "ppt/slides/slide3.xml",
		"ppt/slideMasters/slideMaster1.xml", "ppt/slideLayouts/slideLayout1.xml", "ppt/theme/theme1.xml"} {
		if _, ok := parts[want]; !ok {
			t.Errorf("pptx missing part %s", want)
		}
	}
	slide2 := parts["ppt/slides/slide2.xml"]
	if !strings.Contains(slide2, "完成 A &amp; B") || strings.Contains(slide2, "<延遲>") {
		t.Errorf("slide text not escaped: %s", slide2)
	}
	if strings.Contains(parts["ppt/slides/slide1.xml"], "<script>") {
		t.Error("cover title not escaped")
	}
}

func TestV025XLSXValidityAndEscaping(t *testing.T) {
	in := DeliverableInput{Title: "名單", Table: [][]string{
		{"姓名", "分數", "備註"},
		{"<小明>", "95.5", "=SUM(A1:A2)"},
		{"小華", "88", "a & b"},
	}}
	data, _, _, err := generateExport(in, "xlsx")
	if err != nil {
		t.Fatal(err)
	}
	parts := zipParts(t, data)
	sheet := parts["xl/worksheets/sheet1.xml"]
	if sheet == "" || parts["xl/workbook.xml"] == "" || parts["xl/styles.xml"] == "" {
		t.Fatalf("xlsx parts missing: %v", parts)
	}
	if !strings.Contains(sheet, "&lt;小明&gt;") || !strings.Contains(sheet, "<v>95.5</v>") {
		t.Errorf("sheet content wrong: %s", sheet)
	}
	// Formula-looking text stays inlineStr, never a <f> formula.
	if strings.Contains(sheet, "<f>") || !strings.Contains(sheet, "=SUM(A1:A2)") {
		t.Errorf("formula cell must be inert text: %s", sheet)
	}
	csvData, _, _, _ := generateExport(in, "csv")
	if !strings.Contains(string(csvData), "'=SUM") {
		t.Errorf("csv formula injection not neutralized: %s", csvData)
	}
}

func writeTestPNG(t *testing.T, dir string) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	path := filepath.Join(dir, "pic.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()
	return path
}

func writeTestWAV(t *testing.T, dir string) string {
	t.Helper()
	// 8000 Hz mono 16-bit, 1 second of silence.
	var buf bytes.Buffer
	data := make([]byte, 16000)
	buf.WriteString("RIFF")
	binary.Write(&buf, binary.LittleEndian, uint32(36+len(data)))
	buf.WriteString("WAVEfmt ")
	binary.Write(&buf, binary.LittleEndian, uint32(16))
	binary.Write(&buf, binary.LittleEndian, uint16(1))     // PCM
	binary.Write(&buf, binary.LittleEndian, uint16(1))     // mono
	binary.Write(&buf, binary.LittleEndian, uint32(8000))  // rate
	binary.Write(&buf, binary.LittleEndian, uint32(16000)) // byte rate
	binary.Write(&buf, binary.LittleEndian, uint16(2))
	binary.Write(&buf, binary.LittleEndian, uint16(16))
	buf.WriteString("data")
	binary.Write(&buf, binary.LittleEndian, uint32(len(data)))
	buf.Write(data)
	path := filepath.Join(dir, "voice.wav")
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestV025ImageAudioMetadataAndHonestDegrade(t *testing.T) {
	t.Setenv(envOCRCommand, "")
	t.Setenv(envTranscribeCommand, "")
	dir := t.TempDir()
	pngPath := writeTestPNG(t, dir)
	meta := describeAttachment(pngPath, "unknown")
	if meta.Kind != "image" || meta.Width != 3 || meta.Height != 2 || meta.Format != "png" {
		t.Fatalf("image meta wrong: %+v", meta)
	}
	if !strings.Contains(meta.Badge, "僅路徑") {
		t.Errorf("unknown vision badge must say path-only: %s", meta.Badge)
	}
	if got := describeAttachment(pngPath, "vision").Badge; !strings.Contains(got, "視覺模型") {
		t.Errorf("vision badge: %s", got)
	}
	wavPath := writeTestWAV(t, dir)
	am := describeAttachment(wavPath, "unknown")
	if am.Kind != "audio" || am.DurationSec < 0.99 || am.DurationSec > 1.01 {
		t.Fatalf("wav meta wrong: %+v", am)
	}
	note := attachmentNote([]string{pngPath, wavPath})
	for _, want := range []string{"視覺能力未知", "OCR 未設定", "語音轉文字未設定", "不要猜"} {
		if !strings.Contains(note, want) {
			t.Errorf("degrade note missing %q:\n%s", want, note)
		}
	}
}

func TestV025VisionFromListModels(t *testing.T) {
	out := "provider model context reasoning images\n" +
		"anthropic claude-x 200k yes yes\n" +
		"openai gpt-y 128k no no\n" +
		"local tiny 8k maybe ???\n"
	models, partial := parseListModels(out)
	if partial || len(models) != 3 {
		t.Fatalf("parse: %v partial=%v", models, partial)
	}
	byID := map[string]string{}
	for _, m := range models {
		byID[m.ID] = m.Images
	}
	if byID["claude-x"] != "yes" || byID["gpt-y"] != "no" || byID["tiny"] != "" {
		t.Fatalf("images column wrong: %v", byID)
	}
	a, _ := testApp(t)
	a.store.State.PiDetection = &PiDetection{Models: models}
	a.store.State.ExistingPi = &ExistingPiSelection{Provider: "anthropic", Model: "claude-x"}
	if state, _ := a.visionState(); state != "vision" {
		t.Errorf("visionState=%s want vision", state)
	}
	a.store.State.ExistingPi = &ExistingPiSelection{Provider: "openai", Model: "gpt-y"}
	if state, _ := a.visionState(); state != "no-vision" {
		t.Errorf("visionState=%s want no-vision", state)
	}
	a.store.State.ExistingPi = &ExistingPiSelection{Provider: "local", Model: "tiny"}
	if state, _ := a.visionState(); state != "unknown" {
		t.Errorf("visionState=%s want unknown", state)
	}
}

func TestV025TranscribeAndOCRHooks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake hook script is POSIX sh")
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "fake-hook.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\ncat >/dev/null\necho \"hook-output:$1\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv(envTranscribeCommand, script)
	t.Setenv(envOCRCommand, script)
	wavPath := writeTestWAV(t, dir)
	pngPath := writeTestPNG(t, dir)
	note := attachmentNote([]string{wavPath, pngPath})
	if !strings.Contains(note, "外部語音轉文字工具輸出") || !strings.Contains(note, "hook-output:"+wavPath) {
		t.Errorf("transcribe hook not used:\n%s", note)
	}
	if !strings.Contains(note, "外部 OCR 工具輸出") || !strings.Contains(note, "hook-output:"+pngPath) {
		t.Errorf("ocr hook not used:\n%s", note)
	}
	if badge := describeAttachment(wavPath, "unknown").Badge; !strings.Contains(badge, "可轉文字") {
		t.Errorf("audio badge with hook: %s", badge)
	}
}

func TestV025DeliverableCreateExportAPI(t *testing.T) {
	a, _ := testApp(t)
	ws := &webServer{app: a, token: testWebToken}
	srv := httptest.NewServer(ws.handler())
	defer srv.Close()
	do := func(method, path, body string) (int, map[string]any) {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		req.Header.Set("X-HC-Token", testWebToken)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}
	code, cap := do("GET", "/api/multimodal/capability", "")
	if code != 200 || cap["vision"] != "unknown" {
		t.Fatalf("capability code=%d %v", code, cap)
	}
	code, r := do("POST", "/api/deliverable/create",
		`{"kind":"slides","title":"測試簡報","input":{"title":"測試簡報","slides":[{"title":"第一頁","bullets":["重點"]}]}}`)
	if code != 200 || r["artifact_id"] == nil || r["kind"] != "slides" {
		t.Fatalf("create slides code=%d %v", code, r)
	}
	slidesID := r["artifact_id"].(string)
	// Download serves the stored pptx file.
	req, _ := http.NewRequest("GET", srv.URL+"/api/artifacts/"+slidesID+"/download", nil)
	req.Header.Set("X-HC-Token", testWebToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Content-Disposition"), ".pptx") {
		t.Fatalf("download pptx status=%d disp=%s", resp.StatusCode, resp.Header.Get("Content-Disposition"))
	}
	if parts := zipParts(t, data); parts["ppt/slides/slide2.xml"] == "" {
		t.Error("downloaded pptx missing slide2")
	}
	// Export an existing markdown artifact to xlsx (table extraction).
	a.mu.Lock()
	art := a.createArtifact("數據報告", "report", "# 數據報告\n\n## 表格\n\n| 項目 | 值 |\n| --- | --- |\n| 甲 | 10 |\n| 乙 | 20 |\n", "", "", "", "", "")
	a.store.Save()
	a.mu.Unlock()
	code, r = do("POST", "/api/artifacts/export", `{"id":"`+art.ID+`","format":"xlsx"}`)
	if code != 200 || r["kind"] != "sheet" {
		t.Fatalf("export xlsx code=%d %v", code, r)
	}
	a.mu.Lock()
	exported := a.findArtifact(r["artifact_id"].(string))
	a.mu.Unlock()
	if exported == nil || exported.current().FileRel == "" {
		t.Fatal("exported artifact has no stored file")
	}
	raw, err := a.deliverableFileBytes(exported.current().FileRel)
	if err != nil {
		t.Fatal(err)
	}
	if sheet := zipParts(t, raw)["xl/worksheets/sheet1.xml"]; !strings.Contains(sheet, "甲") {
		t.Errorf("exported sheet missing table data: %s", sheet)
	}
	// CLI create from markdown input file.
	mdPath := filepath.Join(t.TempDir(), "in.md")
	os.WriteFile(mdPath, []byte("# CLI 報告\n\n## 摘要\n\n- 重點一\n"), 0o600)
	if err := a.cmdDeliverable([]string{"create", "--kind", "report", "--format", "html", "--input", mdPath}); err != nil {
		t.Fatalf("cli deliverable: %v", err)
	}
}

func TestV025WebUIVoiceAndBadges(t *testing.T) {
	for _, want := range []string{"SpeechRecognition", "zh-TW", "toggleVoice", "capBadge",
		"exportArtifact", "🎤 語音輸入", "不支援語音輸入", "視覺模型"} {
		if !strings.Contains(webHTML, want) {
			t.Errorf("web UI missing %q", want)
		}
	}
	if strings.Contains(webHTML, "\\\\") {
		t.Error("double backslash in web UI")
	}
}
