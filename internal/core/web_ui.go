package core

import (
	_ "embed"
	"strings"
)

// Embedded web UI assets (zh-TW default, IME-safe). No external assets.
// Design phase 2: html/css/js live as real files under assets/ and are
// composed once at init; regression tests still assert on webHTML
// (no double backslash, jsa() for dynamic onclick args).

//go:embed assets/web.html
var webTemplate string

//go:embed assets/web.css
var webCSS string

//go:embed assets/web.js
var webJS string

// Prebuilt assistant-ui chat bundle (v0.27, MIT). Built on a dev
// machine from web-src/ and committed; install never runs npm and
// nothing loads from a CDN (company offline constraint).
//
//go:embed assets/chat.bundle.js
var chatBundleJS string

//go:embed assets/chat.css
var chatCSS string

const chatHTML = "<!DOCTYPE html><html lang=\"zh-TW\"><head><meta charset=\"utf-8\">" +
	"<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\">" +
	"<title>HerdingCats</title><link rel=\"stylesheet\" href=\"assets/chat.css?token=__HC_TOKEN__\"></head>" +
	"<body><div id=\"root\">載入中…</div>" +
	"<script>window.addEventListener('error',function(){var r=document.getElementById('root');" +
	"if(r&&!r.dataset.mounted){r.innerHTML='新版對話介面載入失敗，<a href=\"/?ui=old\">改用舊版介面</a>';}});</script>" +
	"<script src=\"assets/chat.js?token=__HC_TOKEN__\"></script></body></html>"

var webHTML = strings.NewReplacer(
	"/*__HC_CSS__*/", webCSS,
	"/*__HC_JS__*/", webJS,
).Replace(webTemplate)
