// Package frontend carries the built page. InkFoundry and its setup program show the same one.
package frontend

import "embed"

// Page is what the page's build wrote.
//
//go:embed all:dist
var Page embed.FS
