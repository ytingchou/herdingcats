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

var webHTML = strings.NewReplacer(
	"/*__HC_CSS__*/", webCSS,
	"/*__HC_JS__*/", webJS,
).Replace(webTemplate)
