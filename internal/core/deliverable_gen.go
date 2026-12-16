package core

// Deliverable generation quality (v0.25): structured input ->
// report (Markdown/HTML), slides (PPTX), spreadsheet (XLSX/CSV).
// PPTX/XLSX are real OOXML packages built with stdlib archive/zip +
// hand-written XML (no external deps). All user text is XML/HTML
// escaped. Generated files are stored under home/deliverables/ and
// registered as artifacts (preview text + downloadable file).

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type DeliverableSection struct {
	Heading string     `json:"heading"`
	Body    string     `json:"body,omitempty"`
	Bullets []string   `json:"bullets,omitempty"`
	Table   [][]string `json:"table,omitempty"`
}

type DeliverableSlide struct {
	Title   string   `json:"title"`
	Bullets []string `json:"bullets,omitempty"`
	Notes   string   `json:"notes,omitempty"`
}

type DeliverableInput struct {
	Title     string               `json:"title"`
	Subtitle  string               `json:"subtitle,omitempty"`
	Sections  []DeliverableSection `json:"sections,omitempty"`
	Slides    []DeliverableSlide   `json:"slides,omitempty"`
	Table     [][]string           `json:"table,omitempty"`
	SheetName string               `json:"sheet_name,omitempty"`
}

// deliverableTemplate returns a starter skeleton per kind (CLI
// `deliverable templates`, and used when --input is omitted).
func deliverableTemplate(kind, title string) DeliverableInput {
	if title == "" {
		title = "未命名交付物"
	}
	switch kind {
	case "slides":
		return DeliverableInput{Title: title, Subtitle: "副標題（可改）", Slides: []DeliverableSlide{
			{Title: "重點一", Bullets: []string{"第一個要點", "第二個要點"}},
			{Title: "下一步", Bullets: []string{"待辦事項", "負責人與期限"}},
		}}
	case "sheet":
		return DeliverableInput{Title: title, SheetName: "資料", Table: [][]string{
			{"項目", "數值", "備註"}, {"範例", "123", "可改成你的資料"},
		}}
	default: // report
		return DeliverableInput{Title: title, Sections: []DeliverableSection{
			{Heading: "摘要", Body: "一句話結論寫在這裡。"},
			{Heading: "細節", Bullets: []string{"重點一", "重點二"}},
			{Heading: "下一步", Bullets: []string{"待辦事項"}},
		}}
	}
}

// normalize fills cross-kind views: sections<->slides, table from the
// first section table, so any structured input exports to any format.
func (in *DeliverableInput) normalize() {
	if strings.TrimSpace(in.Title) == "" {
		in.Title = "未命名交付物"
	}
	if len(in.Slides) == 0 && len(in.Sections) > 0 {
		for _, s := range in.Sections {
			bullets := append([]string{}, s.Bullets...)
			if s.Body != "" {
				for _, line := range strings.Split(s.Body, "\n") {
					if line = strings.TrimSpace(line); line != "" {
						bullets = append(bullets, line)
					}
				}
			}
			for _, row := range s.Table {
				bullets = append(bullets, strings.Join(row, " ｜ "))
			}
			in.Slides = append(in.Slides, DeliverableSlide{Title: s.Heading, Bullets: bullets})
		}
	}
	if len(in.Sections) == 0 && len(in.Slides) > 0 {
		for _, sl := range in.Slides {
			in.Sections = append(in.Sections, DeliverableSection{Heading: sl.Title, Bullets: sl.Bullets})
		}
	}
	if len(in.Table) == 0 {
		for _, s := range in.Sections {
			if len(s.Table) > 0 {
				in.Table = s.Table
				break
			}
		}
	}
	if len(in.Table) == 0 && len(in.Sections) > 0 {
		in.Table = [][]string{{"章節", "內容"}}
		for _, s := range in.Sections {
			body := s.Body
			if len(s.Bullets) > 0 {
				if body != "" {
					body += "\n"
				}
				body += strings.Join(s.Bullets, "\n")
			}
			in.Table = append(in.Table, []string{s.Heading, body})
		}
	}
	if len(in.Sections) == 0 && len(in.Table) > 0 {
		in.Sections = []DeliverableSection{{Heading: in.Title, Table: in.Table}}
	}
	if len(in.Slides) == 0 {
		in.Slides = []DeliverableSlide{{Title: in.Title, Bullets: []string{in.Subtitle}}}
	}
}

// parseDeliverableMarkdown: # title, ## sections, - bullets, | tables |.
func parseDeliverableMarkdown(title, md string) DeliverableInput {
	in := DeliverableInput{Title: title}
	var cur *DeliverableSection
	flush := func() {
		if cur != nil {
			cur.Body = strings.TrimSpace(cur.Body)
			in.Sections = append(in.Sections, *cur)
			cur = nil
		}
	}
	for _, raw := range strings.Split(md, "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case strings.HasPrefix(line, "# ") && in.Title == title && len(in.Sections) == 0 && cur == nil:
			if t := strings.TrimSpace(line[2:]); t != "" && (title == "" || strings.HasPrefix(md, "#")) {
				in.Title = t
			}
		case strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "### "):
			flush()
			cur = &DeliverableSection{Heading: strings.TrimSpace(strings.TrimLeft(line, "# "))}
		case strings.HasPrefix(line, "|") && strings.HasSuffix(line, "|"):
			cells := splitTableRow(line)
			if isTableSeparator(cells) {
				continue
			}
			if cur == nil {
				cur = &DeliverableSection{Heading: in.Title}
			}
			cur.Table = append(cur.Table, cells)
		case strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* "):
			if cur == nil {
				cur = &DeliverableSection{Heading: "重點"}
			}
			cur.Bullets = append(cur.Bullets, strings.TrimSpace(line[2:]))
		case line == "" || strings.HasPrefix(line, "```"):
			// skip
		default:
			if cur == nil {
				cur = &DeliverableSection{Heading: "內容"}
			}
			if cur.Body != "" {
				cur.Body += "\n"
			}
			cur.Body += line
		}
	}
	flush()
	in.normalize()
	return in
}

func splitTableRow(line string) []string {
	parts := strings.Split(strings.Trim(line, "|"), "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func isTableSeparator(cells []string) bool {
	for _, c := range cells {
		c = strings.Trim(c, ":- ")
		if c != "" {
			return false
		}
	}
	return len(cells) > 0
}

func parseDeliverableInput(data []byte, title string) (DeliverableInput, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var in DeliverableInput
		if err := json.Unmarshal(trimmed, &in); err != nil {
			return in, fmt.Errorf("input JSON 解析失敗：%v", err)
		}
		if title != "" {
			in.Title = title
		}
		in.normalize()
		return in, nil
	}
	return parseDeliverableMarkdown(title, string(data)), nil
}

// ---------- generators ----------

func xmlEsc(s string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(s))
	return b.String()
}

func (in DeliverableInput) markdown() string {
	var b strings.Builder
	b.WriteString("# " + in.Title + "\n")
	if in.Subtitle != "" {
		b.WriteString("\n" + in.Subtitle + "\n")
	}
	for _, s := range in.Sections {
		b.WriteString("\n## " + s.Heading + "\n")
		if s.Body != "" {
			b.WriteString("\n" + s.Body + "\n")
		}
		for _, bullet := range s.Bullets {
			b.WriteString("- " + bullet + "\n")
		}
		if len(s.Table) > 0 {
			b.WriteString("\n" + mdTable(s.Table))
		}
	}
	return b.String()
}

func mdTable(table [][]string) string {
	var b strings.Builder
	for i, row := range table {
		b.WriteString("| " + strings.Join(row, " | ") + " |\n")
		if i == 0 {
			b.WriteString("|" + strings.Repeat(" --- |", len(row)) + "\n")
		}
	}
	return b.String()
}

func (in DeliverableInput) htmlReport() string {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html><html lang=\"zh-TW\"><head><meta charset=\"utf-8\">" +
		"<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><title>" + html.EscapeString(in.Title) + "</title>" +
		"<style>body{font-family:-apple-system,'PingFang TC','Microsoft JhengHei',sans-serif;max-width:860px;margin:40px auto;padding:0 24px;line-height:1.75;color:#1d1d1f}" +
		"h1{font-size:30px;border-bottom:3px solid #f5a623;padding-bottom:10px}h2{font-size:21px;margin-top:32px}" +
		".subtitle{color:#666}table{border-collapse:collapse;width:100%;margin:14px 0}th,td{border:1px solid #ddd;padding:8px 10px;text-align:left}" +
		"th{background:#fff4e0}footer{margin-top:48px;color:#999;font-size:13px;border-top:1px solid #eee;padding-top:12px}" +
		"@media print{body{margin:0}}</style></head><body>")
	b.WriteString("<h1>" + html.EscapeString(in.Title) + "</h1>")
	if in.Subtitle != "" {
		b.WriteString("<p class=\"subtitle\">" + html.EscapeString(in.Subtitle) + "</p>")
	}
	for _, s := range in.Sections {
		b.WriteString("<h2>" + html.EscapeString(s.Heading) + "</h2>")
		for _, para := range strings.Split(s.Body, "\n") {
			if strings.TrimSpace(para) != "" {
				b.WriteString("<p>" + html.EscapeString(para) + "</p>")
			}
		}
		if len(s.Bullets) > 0 {
			b.WriteString("<ul>")
			for _, bullet := range s.Bullets {
				b.WriteString("<li>" + html.EscapeString(bullet) + "</li>")
			}
			b.WriteString("</ul>")
		}
		if len(s.Table) > 0 {
			b.WriteString("<table>")
			for i, row := range s.Table {
				b.WriteString("<tr>")
				for _, cell := range row {
					if i == 0 {
						b.WriteString("<th>" + html.EscapeString(cell) + "</th>")
					} else {
						b.WriteString("<td>" + html.EscapeString(cell) + "</td>")
					}
				}
				b.WriteString("</tr>")
			}
			b.WriteString("</table>")
		}
	}
	b.WriteString("<footer>由 HerdingCats 產生 · " + time.Now().Format("2006-01-02") + "</footer></body></html>")
	return b.String()
}

func (in DeliverableInput) csvBytes() []byte {
	var buf bytes.Buffer
	buf.WriteString("\ufeff") // Excel zh-TW friendly
	w := csv.NewWriter(&buf)
	for _, row := range in.Table {
		safe := make([]string, len(row))
		for i, cell := range row {
			safe[i] = csvSafeCell(cell)
		}
		w.Write(safe)
	}
	w.Flush()
	return buf.Bytes()
}

// csvSafeCell neutralizes spreadsheet formula injection in CSV.
func csvSafeCell(cell string) string {
	if cell != "" && strings.ContainsRune("=+-@\t\r", rune(cell[0])) {
		return "'" + cell
	}
	return cell
}

func zipPackage(parts map[string]string) ([]byte, error) {
	names := make([]string, 0, len(parts))
	for n := range parts {
		names = append(names, n)
	}
	sort.Strings(names)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range names {
		hdr := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Now()}
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(parts[name])); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

const xmlDecl = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"

func corePropsXML(title string) string {
	return xmlDecl + `<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>` +
		xmlEsc(title) + `</dc:title><dc:creator>HerdingCats</dc:creator></cp:coreProperties>`
}

// generateExport renders one format: pptx|xlsx|html|md|csv.
func generateExport(in DeliverableInput, format string) (data []byte, ext, media string, err error) {
	in.normalize()
	switch strings.ToLower(format) {
	case "pptx":
		data, err = in.pptxBytes()
		return data, "pptx", "application/vnd.openxmlformats-officedocument.presentationml.presentation", err
	case "xlsx":
		data, err = in.xlsxBytes()
		return data, "xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", err
	case "html":
		return []byte(in.htmlReport()), "html", "text/html; charset=utf-8", nil
	case "csv":
		return in.csvBytes(), "csv", "text/csv; charset=utf-8", nil
	case "md", "markdown", "":
		return []byte(in.markdown()), "md", "text/markdown; charset=utf-8", nil
	}
	return nil, "", "", fmt.Errorf("不支援的格式 %q（可用 pptx/xlsx/html/md/csv）", format)
}

// generateDeliverable maps kind+format to a default format per kind.
func generateDeliverable(kind, format string, in DeliverableInput) ([]byte, string, string, string, error) {
	if format == "" {
		switch kind {
		case "slides":
			format = "pptx"
		case "sheet":
			format = "xlsx"
		default:
			format = "md"
		}
	}
	data, ext, media, err := generateExport(in, format)
	if err != nil {
		return nil, "", "", "", err
	}
	artifactKind := map[string]string{"pptx": "slides", "xlsx": "sheet", "csv": "csv", "html": "html", "md": "report"}[ext]
	return data, ext, media, artifactKind, nil
}

func (in DeliverableInput) previewText(ext string) string {
	in.normalize()
	var b strings.Builder
	b.WriteString("# " + in.Title + "\n\n")
	switch ext {
	case "pptx":
		b.WriteString(fmt.Sprintf("📽️ 簡報檔（.pptx，共 %d 頁含封面）。下載後用 PowerPoint / LibreOffice 開啟。\n", len(in.Slides)+1))
		for i, sl := range in.Slides {
			b.WriteString(fmt.Sprintf("\n## 第 %d 頁：%s\n", i+2, sl.Title))
			for _, bullet := range sl.Bullets {
				b.WriteString("- " + bullet + "\n")
			}
			if sl.Notes != "" {
				b.WriteString("\n（講者備註保存在這份預覽，pptx 內未寫入 notes）：" + sl.Notes + "\n")
			}
		}
	case "xlsx", "csv":
		rows, cols := len(in.Table), 0
		if rows > 0 {
			cols = len(in.Table[0])
		}
		b.WriteString(fmt.Sprintf("🧮 試算表（.%s，%d 列 × %d 欄）。下載後用 Excel / LibreOffice 開啟。\n\n", ext, rows, cols))
		b.WriteString(mdTable(in.Table))
	default:
		return in.markdown()
	}
	return b.String()
}

// ---------- artifact storage ----------

func sanitizeFileName(name string) string {
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '_'
		}
		return r
	}, strings.TrimSpace(name))
	if name == "" {
		name = "deliverable"
	}
	return truncateRunes(name, 60)
}

// createDeliverableArtifact stores generated bytes as a file under
// home/deliverables/ and registers a versioned artifact whose Content
// is the human-readable preview.
func (a *app) createDeliverableArtifact(in DeliverableInput, kind, format, note string) (*Artifact, error) {
	in.normalize()
	data, ext, media, artifactKind, err := generateDeliverable(kind, format, in)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(a.store.Home, "deliverables")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	fileName := sanitizeFileName(in.Title) + "." + ext
	rel := newToken()[:8] + "-" + fileName
	if err := os.WriteFile(filepath.Join(dir, rel), data, 0o600); err != nil {
		return nil, err
	}
	preview := in.previewText(ext)
	if ext == "md" || ext == "html" || ext == "csv" {
		preview = string(data) // text formats preview as themselves
	}
	art := a.createArtifact(in.Title, artifactKind, preview, "", "", "", "", note)
	if v := art.current(); v != nil {
		v.FileName, v.FileRel, v.MediaType = fileName, rel, media
	}
	a.store.Audit("deliverable.create", art.ID+" kind="+kind+" format="+ext)
	return art, nil
}

// inputFromArtifact converts an existing artifact to structured input.
func inputFromArtifact(art *Artifact) DeliverableInput {
	v := art.current()
	content := ""
	if v != nil {
		content = v.Content
	}
	if art.Kind == "csv" || art.Kind == "sheet" {
		r := csv.NewReader(strings.NewReader(strings.TrimPrefix(content, "\ufeff")))
		r.FieldsPerRecord = -1
		if rows, err := r.ReadAll(); err == nil && len(rows) > 0 {
			in := DeliverableInput{Title: art.Title, Table: rows}
			in.normalize()
			return in
		}
	}
	return parseDeliverableMarkdown(art.Title, content)
}

func (a *app) exportArtifact(art *Artifact, format string) (*Artifact, error) {
	in := inputFromArtifact(art)
	return a.createDeliverableArtifact(in, "", format, "由成果 "+art.ID+" 匯出 "+format)
}

// deliverableFileBytes reads a stored generated file, confined to
// home/deliverables (no traversal via crafted state).
func (a *app) deliverableFileBytes(rel string) ([]byte, error) {
	dir := filepath.Join(a.store.Home, "deliverables")
	dest, err := containedJoin(dir, filepath.Base(rel))
	if err != nil {
		return nil, err
	}
	return os.ReadFile(dest)
}

// ---------- Web API ----------

// deliverableAPI: POST deliverable/create, POST artifacts/export,
// GET multimodal/capability. Token auth enforced by ws.api dispatch.
func (ws *webServer) deliverableAPI(w http.ResponseWriter, r *http.Request, path string) {
	a := ws.app
	switch {
	case path == "multimodal/capability" && r.Method == "GET":
		a.mu.Lock()
		vision, model := a.visionState()
		a.mu.Unlock()
		writeJSON(w, 200, map[string]any{
			"vision": vision, "model": model,
			"ocr_configured":        hookConfigured(envOCRCommand),
			"transcribe_configured": hookConfigured(envTranscribeCommand),
			"note":                  "視覺能力來自 Pi --list-models 的 images 欄位；查不到就是未知，不猜。OCR/轉文字需設定外部工具環境變數。",
		})
	case path == "deliverable/create" && r.Method == "POST":
		var body struct {
			Kind     string          `json:"kind"` // report|slides|sheet
			Title    string          `json:"title"`
			Format   string          `json:"format"`
			Input    json.RawMessage `json:"input"`    // structured object
			Markdown string          `json:"markdown"` // or markdown text
		}
		decodeBody(r, &body)
		var in DeliverableInput
		var err error
		switch {
		case len(body.Input) > 0:
			in, err = parseDeliverableInput(body.Input, body.Title)
		case body.Markdown != "":
			in = parseDeliverableMarkdown(body.Title, body.Markdown)
		default:
			in = deliverableTemplate(body.Kind, body.Title)
		}
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		a.mu.Lock()
		art, cerr := a.createDeliverableArtifact(in, body.Kind, body.Format, "deliverable create（"+body.Kind+"）")
		if cerr == nil {
			a.store.Save()
		}
		a.mu.Unlock()
		if cerr != nil {
			writeJSON(w, 400, map[string]any{"error": cerr.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "artifact_id": art.ID, "title": art.Title, "kind": art.Kind})
	case path == "artifacts/export" && r.Method == "POST":
		var body struct {
			ID     string `json:"id"`
			Format string `json:"format"`
		}
		decodeBody(r, &body)
		a.mu.Lock()
		art := a.findArtifact(body.ID)
		var out *Artifact
		var err error
		if art != nil {
			out, err = a.exportArtifact(art, body.Format)
			if err == nil {
				a.store.Save()
			}
		}
		a.mu.Unlock()
		if art == nil {
			writeJSON(w, 404, map[string]any{"error": "找不到這份成果"})
			return
		}
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "artifact_id": out.ID, "title": out.Title, "kind": out.Kind,
			"message": "已匯出成新成果，點下載取得檔案"})
	default:
		writeJSON(w, 404, map[string]any{"error": "找不到這個功能"})
	}
}

// ---------- CLI ----------

func (a *app) cmdDeliverable(args []string) error {
	if len(args) == 0 {
		return usageErr("deliverable create --kind report|slides|sheet --title \"...\" [--input file.json|file.md] [--format pptx|xlsx|html|md|csv] [--out path] | deliverable export <artifact-id> --format pptx|xlsx|html|md|csv [--out path] | deliverable templates")
	}
	pos, flags := parseArgs(args[1:])
	switch args[0] {
	case "templates":
		for _, kind := range []string{"report", "slides", "sheet"} {
			data, _ := json.MarshalIndent(deliverableTemplate(kind, "範例標題"), "", "  ")
			a.printf("## %s\n%s", kind, data)
		}
		return nil
	case "create":
		kind := flags["kind"]
		if kind != "report" && kind != "slides" && kind != "sheet" {
			return usageErr("deliverable create --kind report|slides|sheet --title \"...\" [--input file.json|file.md]")
		}
		var in DeliverableInput
		if flags["input"] != "" {
			data, err := os.ReadFile(flags["input"])
			if err != nil {
				return err
			}
			parsed, err := parseDeliverableInput(data, flags["title"])
			if err != nil {
				return err
			}
			in = parsed
		} else {
			in = deliverableTemplate(kind, flags["title"])
		}
		art, err := a.createDeliverableArtifact(in, kind, flags["format"], "CLI deliverable create")
		if err != nil {
			return err
		}
		a.store.Save()
		return a.reportDeliverable(art, flags["out"])
	case "export":
		if len(pos) < 1 || flags["format"] == "" {
			return usageErr("deliverable export <artifact-id> --format pptx|xlsx|html|md|csv [--out path]")
		}
		art := a.findArtifact(pos[0])
		if art == nil {
			return fmt.Errorf("找不到成果 %s（artifact list 看清單）", pos[0])
		}
		out, err := a.exportArtifact(art, flags["format"])
		if err != nil {
			return err
		}
		a.store.Save()
		return a.reportDeliverable(out, flags["out"])
	}
	return usageErr("deliverable create|export|templates")
}

func (a *app) reportDeliverable(art *Artifact, outPath string) error {
	v := art.current()
	stored := ""
	if v != nil && v.FileRel != "" {
		stored = filepath.Join(a.store.Home, "deliverables", v.FileRel)
	}
	if outPath != "" && stored != "" {
		data, err := os.ReadFile(stored)
		if err != nil {
			return err
		}
		if err := os.WriteFile(outPath, data, 0o644); err != nil {
			return err
		}
	}
	if a.json {
		a.printJSON(map[string]any{"artifact_id": art.ID, "title": art.Title, "kind": art.Kind,
			"file_name": v.FileName, "stored_path": stored, "out": outPath})
		return nil
	}
	a.printf("📦 已產生交付物並存入成果庫：%s %s [%s]", art.ID, art.Title, artifactKinds[art.Kind])
	if stored != "" {
		a.printf("檔案：%s（成果庫可預覽/下載）", stored)
	}
	if outPath != "" {
		a.printf("另存：%s", outPath)
	}
	return nil
}
