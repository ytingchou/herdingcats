// Package templates embeds the 12 built-in Bot templates and 6 Bot Groups.
package templates

import "embed"

//go:embed bots groups
var FS embed.FS
