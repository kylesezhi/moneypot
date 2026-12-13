// Package web embeds the built Svelte SPA so the Go binary can serve it
// without any external files.
package web

import (
	"embed"
	"io/fs"
)

// content holds everything under dist/, including dotfiles such as .gitkeep.
//
//go:embed all:dist
var content embed.FS

// Dist is the built SPA rooted at the dist directory. It is a placeholder in a
// fresh checkout until `mise run web:build` runs, but it always exists so the
// Go binary compiles.
var Dist fs.FS

func init() {
	sub, err := fs.Sub(content, "dist")
	if err != nil {
		panic("web: embed dist: " + err.Error())
	}
	Dist = sub
}
