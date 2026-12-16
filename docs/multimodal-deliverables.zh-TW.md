# 多模態與交付物品質（v0.25.0）

## 圖片：視覺能力誠實標示

- 上傳／Ctrl+V 貼上／拖放圖片後，附件小卡顯示縮圖＋能力 badge：
  **👁️ 視覺模型**、**📎 僅路徑（模型不支援看圖）**、
  **📎 僅路徑（視覺能力未知）**，設定 OCR 時再加 **+ OCR**。
- 判讀來源只有一個：`pi --list-models` 輸出的 `images` 欄位
  （見 `docs/integration-contracts.md`），對照目前選定的模型。
  查不到欄位或模型不在清單裡＝未知，不猜。
- 沒有已驗證的 Pi 旗標/RPC 欄位可以夾帶圖片 bytes，所以圖片仍以
  **本機路徑**交給 Bot，並在 prompt 明確指示：支援看圖就實際開啟
  看；不支援或未知就老實說看不到，不要猜測內容。
- 圖片 metadata 用 Go 標準函式庫讀取：PNG/JPEG/GIF 的尺寸與格式、
  檔案大小。WebP/BMP/SVG 標準函式庫讀不出尺寸，會明說未知。

### OCR hook（外部工具，選配）

HerdingCats 不內建 OCR 引擎。設定環境變數後才會執行：

```
HERDINGCATS_OCR_CMD="/path/to/my-ocr --lang chi_tra+eng"
```

契約：指令以空白切分（不經 shell），**檔案路徑自動附加為最後一個
參數**，檔案 bytes 同時餵到 stdin，stdout 視為辨識文字（上限
256KB、逾時 120 秒）。例如 tesseract 需要一支包裝腳本把
`tesseract "$1" stdout -l chi_tra+eng` 包起來再指過來。未設定時 prompt
會明說「OCR 未設定，沒有做文字辨識」，Bot 不得假裝讀過圖中文字。
OCR 輸出在 prompt 中標示為「外部工具輸出、可能有誤」。

## 語音輸入（瀏覽器）

- 首頁與對話 composer 有 **🎤 語音輸入** 按鈕，使用瀏覽器
  `SpeechRecognition`（`zh-TW`、interim 結果即時進輸入框），再按
  一次停止。
- 音訊不經 HerdingCats 上傳；辨識由瀏覽器自己的服務處理
  （Chrome 可能經 Google 服務，離線/公司網路可能不可用）。
- Firefox 等不支援 `SpeechRecognition` 的瀏覽器會顯示誠實的
  不支援訊息，建議改用 Chrome/Edge 或打字。

## 音訊附件與轉文字 hook

- 可附加 wav/mp3/m4a/ogg/flac/webm/aac。WAV 長度用標準函式庫解析
  RIFF 表頭；其他格式長度明說無法解析。
- 轉文字同樣是外部工具 hook：

```
HERDINGCATS_TRANSCRIBE_CMD="/path/to/my-transcribe --lang zh"
```

契約同 OCR：路徑附加為最後參數、bytes 餵 stdin、stdout 是逐字稿。
未設定時 badge 顯示「🎙️ 音訊（未設定轉文字）」，prompt 明說無法
轉出逐字稿、Bot 不要猜測內容。設定後 badge 為「🎙️ 音訊（可轉文字）」，
逐字稿標示為外部工具輸出、可能有誤。

查詢目前能力：`GET /api/multimodal/capability`（vision/model/
ocr_configured/transcribe_configured）。

## 交付物產生（report / slides / sheet）

結構化輸入（JSON 或 Markdown）→ 真檔案，存入成果庫可預覽/下載：

| kind | 預設格式 | 其他格式 |
| --- | --- | --- |
| report 報告 | Markdown | HTML（排版好的單檔） |
| slides 簡報 | PPTX | Markdown 大綱 |
| sheet 試算表 | XLSX | CSV（UTF-8 BOM、公式注入防護） |

PPTX/XLSX 是真的 OOXML 封裝（標準函式庫 `archive/zip`＋XML，
零外部相依）：PPTX 含封面＋內容頁（16:9、標題/條列、主題色），
XLSX 含表頭樣式、欄寬、凍結首列、數字儲存格型別；所有文字都做
XML/HTML escape，公式外觀的文字在 XLSX 是 inlineStr、CSV 加前綴，
不會被當公式執行。已知限制：PPTX 講者備註（notes）保存在成果
預覽文字中，未寫入 pptx 的 notesSlide。

### CLI

```
herdingcats deliverable templates                 # 三種 kind 的 JSON 範本
herdingcats deliverable create --kind slides --title "週報" --input deck.json
herdingcats deliverable create --kind report --title "報告" --input notes.md --format html --out report.html
herdingcats deliverable create --kind sheet  --title "名單" --input data.json --format csv
herdingcats deliverable export <artifact-id> --format pptx --out deck.pptx
```

`--input` 可省略（用範本骨架）。JSON 欄位：`title`、`subtitle`、
`sections[{heading,body,bullets,table}]`、`slides[{title,bullets,notes}]`、
`table[[...]]`、`sheet_name`。Markdown 輸入：`#` 標題、`##` 章節、
`-` 條列、`| 表格 |`。章節/投影片/表格會互相推導，任何輸入都能
匯出任何格式。

### Web API 與 UI

- `POST /api/deliverable/create` `{kind,title,format,input|markdown}`
- `POST /api/artifacts/export` `{id,format}` — 成果庫每份成果有
  PPTX/XLSX/HTML/Markdown/CSV 匯出按鈕，匯出存成新成果。
- `GET /api/artifacts/<id>/download` — 產生的檔案直接下載；
  `?format=pptx|xlsx|csv|md|html` 即時產生該格式。

產生的檔案存在 `~/.herdingcats/deliverables/`，成果版本記錄
檔名與 media type；預覽顯示頁數/列欄數與內容大綱。
