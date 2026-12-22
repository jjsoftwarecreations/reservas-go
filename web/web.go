// Package web incluye la página dentro del ejecutable: se reparte un solo archivo.
package web

import (
	"embed"
	"io/fs"
)

//go:embed index.html
var archivos embed.FS

func Archivos() fs.FS { return archivos }
