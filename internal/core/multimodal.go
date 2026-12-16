package core

// Multimodal attachments (v0.25): images + audio with honest capability
// handling. Pi integration contract (docs/integration-contracts.md):
// `pi --list-models` lists provider/model/context/reasoning/images.
// That "images" column is the ONLY verified vision signal we have, so
// it drives the badge/note. There is no verified Pi flag/RPC field for
// attaching image bytes, so images are still passed by path with an
// explicit instruction — never an invented flag, never fake vision.
//
// OCR / transcription are external-tool hooks only:
//   HERDINGCATS_OCR_CMD / HERDINGCATS_TRANSCRIBE_CMD
// Contract: the command is split on spaces (no shell), the file path is
// appended as the last argument, the file bytes are also fed on stdin,
// and stdout is taken as the extracted text (capped, 120s timeout).
// Unset = honestly unavailable; HerdingCats bundles no OCR/ASR engine.

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	envOCRCommand        = "HERDINGCATS_OCR_CMD"
	envTranscribeCommand = "HERDINGCATS_TRANSCRIBE_CMD"
	hookTimeout          = 120 * time.Second
	hookMaxOutput        = 256 << 10
)

// visionState: "vision" | "no-vision" | "unknown".
// Derived from the cached Pi detection (images column) matched against
// the currently selected model. No match / no column = unknown.
func (a *app) visionState() (state, model string) {
	if a == nil || a.store == nil || a.store.State == nil {
		return "unknown", ""
	}
	st := a.store.State
	provider, id := "", ""
	if sel := st.ExistingPi; sel != nil && sel.Configured() {
		provider, id = sel.Provider, sel.Model
		if sel.UsePiDefault && st.PiDetection != nil {
			provider, id = st.PiDetection.DefaultProvider, st.PiDetection.DefaultModel
		}
	}
	if id == "" && st.LiteLLM != nil && st.LiteLLM.Model != "" {
		provider, id = "litellm", st.LiteLLM.Model
	}
	if id == "" {
		return "unknown", ""
	}
	model = id
	if provider != "" {
		model = provider + "/" + id
	}
	if st.PiDetection == nil {
		return "unknown", model
	}
	for _, m := range st.PiDetection.Models {
		if m.ID != id || (provider != "" && m.Provider != provider) {
			continue
		}
		switch m.Images {
		case "yes":
			return "vision", model
		case "no":
			return "no-vision", model
		default:
			return "unknown", model
		}
	}
	return "unknown", model
}

func hookConfigured(env string) bool { return strings.TrimSpace(os.Getenv(env)) != "" }

// runHookCommand executes a configured OCR/transcribe command per the
// contract above. Returns trimmed stdout text.
func runHookCommand(env, path string) (string, error) {
	raw := strings.TrimSpace(os.Getenv(env))
	if raw == "" {
		return "", fmt.Errorf("%s 未設定", env)
	}
	fields := strings.Fields(raw)
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), hookTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, fields[0], append(fields[1:], path)...)
	cmd.Stdin = bytes.NewReader(data)
	var out bytes.Buffer
	cmd.Stdout = &hookWriter{w: &out, n: hookMaxOutput}
	var errBuf bytes.Buffer
	cmd.Stderr = &hookWriter{w: &errBuf, n: 4096}
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s 執行失敗：%v %s", env, err, strings.TrimSpace(errBuf.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

type hookWriter struct {
	w io.Writer
	n int64
}

func (l *hookWriter) Write(p []byte) (int, error) {
	if l.n <= 0 {
		return len(p), nil
	}
	if int64(len(p)) > l.n {
		_, err := l.w.Write(p[:l.n])
		l.n = 0
		return len(p), err
	}
	l.n -= int64(len(p))
	return l.w.Write(p)
}

// AttachmentMeta is what the UI badge + Bot note are built from.
// Everything here is measured locally (stdlib) or explicitly unknown.
type AttachmentMeta struct {
	Name        string  `json:"name"`
	Kind        string  `json:"kind"` // image|audio|file
	Format      string  `json:"format,omitempty"`
	Width       int     `json:"width,omitempty"`
	Height      int     `json:"height,omitempty"`
	SizeBytes   int64   `json:"size_bytes"`
	DurationSec float64 `json:"duration_sec,omitempty"`
	Vision      string  `json:"vision,omitempty"` // vision|no-vision|unknown (images)
	Badge       string  `json:"badge"`
	Note        string  `json:"note,omitempty"`
}

var imageExts = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".bmp": true, ".svg": true}
var audioExts = map[string]bool{".wav": true, ".mp3": true, ".m4a": true, ".ogg": true, ".flac": true, ".webm": true, ".aac": true}

func describeAttachment(path, vision string) AttachmentMeta {
	ext := strings.ToLower(filepath.Ext(path))
	m := AttachmentMeta{Name: filepath.Base(path), Kind: "file", Format: strings.TrimPrefix(ext, ".")}
	if fi, err := os.Stat(path); err == nil {
		m.SizeBytes = fi.Size()
	}
	switch {
	case imageExts[ext]:
		m.Kind = "image"
		m.Vision = vision
		if f, err := os.Open(path); err == nil {
			cfg, format, derr := image.DecodeConfig(f)
			f.Close()
			if derr == nil {
				m.Width, m.Height, m.Format = cfg.Width, cfg.Height, format
			} else {
				m.Note = "無法用標準函式庫讀出尺寸（webp/bmp/svg 等格式），只知道副檔名"
			}
		}
		switch vision {
		case "vision":
			m.Badge = "👁️ 視覺模型"
		case "no-vision":
			m.Badge = "📎 僅路徑（模型不支援看圖）"
		default:
			m.Badge = "📎 僅路徑（視覺能力未知）"
		}
		if hookConfigured(envOCRCommand) {
			m.Badge += " + OCR"
		}
	case audioExts[ext]:
		m.Kind = "audio"
		if ext == ".wav" {
			if d, err := wavDuration(path); err == nil {
				m.DurationSec = d
			} else {
				m.Note = "WAV 表頭讀不出長度"
			}
		} else {
			m.Note = "此音訊格式長度無法用標準函式庫解析（只有 WAV 可）"
		}
		if hookConfigured(envTranscribeCommand) {
			m.Badge = "🎙️ 音訊（可轉文字）"
		} else {
			m.Badge = "🎙️ 音訊（未設定轉文字）"
		}
	default:
		m.Badge = "📎 檔案"
	}
	return m
}

func (m AttachmentMeta) summary() string {
	parts := []string{m.Badge}
	if m.Width > 0 {
		parts = append(parts, fmt.Sprintf("%s %d×%d", strings.ToUpper(m.Format), m.Width, m.Height))
	} else if m.Format != "" {
		parts = append(parts, strings.ToUpper(m.Format))
	}
	if m.DurationSec > 0 {
		parts = append(parts, fmt.Sprintf("約 %.1f 秒", m.DurationSec))
	}
	if m.SizeBytes > 0 {
		parts = append(parts, fmt.Sprintf("%d bytes", m.SizeBytes))
	}
	if m.Note != "" {
		parts = append(parts, m.Note)
	}
	return strings.Join(parts, "，")
}

// wavDuration parses a RIFF/WAVE header with stdlib only: duration =
// data chunk size / fmt byte rate.
func wavDuration(path string) (float64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	head := make([]byte, 12)
	if _, err := io.ReadFull(f, head); err != nil || string(head[0:4]) != "RIFF" || string(head[8:12]) != "WAVE" {
		return 0, fmt.Errorf("不是 RIFF/WAVE")
	}
	var byteRate uint32
	for {
		ch := make([]byte, 8)
		if _, err := io.ReadFull(f, ch); err != nil {
			return 0, fmt.Errorf("找不到 data chunk")
		}
		size := binary.LittleEndian.Uint32(ch[4:8])
		switch string(ch[0:4]) {
		case "fmt ":
			buf := make([]byte, size)
			if _, err := io.ReadFull(f, buf); err != nil || size < 16 {
				return 0, fmt.Errorf("fmt chunk 損壞")
			}
			byteRate = binary.LittleEndian.Uint32(buf[8:12])
		case "data":
			if byteRate == 0 {
				return 0, fmt.Errorf("缺 fmt byte rate")
			}
			return float64(size) / float64(byteRate), nil
		default:
			if _, err := f.Seek(int64(size), io.SeekCurrent); err != nil {
				return 0, err
			}
		}
		if size%2 == 1 { // RIFF chunks are word-aligned
			f.Seek(1, io.SeekCurrent)
		}
	}
}

// attachmentNoteFor builds the prompt suffix for uploaded files.
// Images: path + explicit instruction + measured metadata; OCR text
// only when a hook is configured and succeeds. Audio: transcript only
// via hook, otherwise an explicit "cannot hear it, do not invent".
func (a *app) attachmentNoteFor(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	vision, model := a.visionState()
	var b strings.Builder
	b.WriteString("\n\n[附件檔案，請讀取這些路徑作為上下文]\n")
	for _, p := range paths {
		meta := describeAttachment(p, vision)
		b.WriteString(p + "（" + meta.summary() + "）\n")
		switch meta.Kind {
		case "image":
			switch vision {
			case "vision":
				b.WriteString("  這是圖片，目前模型（" + model + "）在 Pi 模型清單標示支援看圖（images=yes）。請開啟這個路徑實際看圖後再回答；若你的工具實際上讀不到圖片，老實告訴使用者，不要猜測內容。\n")
			case "no-vision":
				b.WriteString("  這是圖片，但目前模型（" + model + "）在 Pi 模型清單標示不支援看圖（images=no），你看不到圖片內容。不要猜測；請老實告訴使用者，並建議換視覺模型或用文字描述。\n")
			default:
				b.WriteString("  這是圖片，但目前模型的視覺能力未知（Pi 模型清單沒有 images 標示或查不到此模型）。若你實際能開啟並看見這張圖就看；看不到圖片就老實告訴使用者你看不到圖片內容，不要猜。\n")
			}
			if hookConfigured(envOCRCommand) {
				if text, err := runHookCommand(envOCRCommand, p); err == nil && text != "" {
					b.WriteString("  [外部 OCR 工具輸出，僅供參考、可能有誤]\n" + text + "\n")
				} else if err != nil {
					b.WriteString("  OCR 工具執行失敗（" + err.Error() + "），未取得圖片文字。\n")
				} else {
					b.WriteString("  OCR 工具沒有輸出文字（圖片可能沒有文字）。\n")
				}
			} else {
				b.WriteString("  OCR 未設定（環境變數 " + envOCRCommand + "），HerdingCats 沒有做文字辨識，不要假裝讀過圖中文字。\n")
			}
		case "audio":
			if hookConfigured(envTranscribeCommand) {
				if text, err := runHookCommand(envTranscribeCommand, p); err == nil && text != "" {
					b.WriteString("  [外部語音轉文字工具輸出，僅供參考、可能有誤]\n" + text + "\n")
				} else if err != nil {
					b.WriteString("  語音轉文字工具執行失敗（" + err.Error() + "），未取得逐字稿；不要猜測音訊內容。\n")
				} else {
					b.WriteString("  語音轉文字工具沒有輸出（可能沒有語音內容）。\n")
				}
			} else {
				b.WriteString("  這是音訊檔，但語音轉文字未設定（環境變數 " + envTranscribeCommand + "），HerdingCats 無法轉出逐字稿，你也聽不到內容。不要猜測；請老實告訴使用者，並說明設定轉文字工具或改用瀏覽器語音輸入。\n")
			}
		}
	}
	return b.String()
}

// attachmentNote keeps the pre-v0.25 signature for callers without an
// app (capability unknown, hooks still honored via env).
func attachmentNote(paths []string) string {
	return (&app{}).attachmentNoteFor(paths)
}
