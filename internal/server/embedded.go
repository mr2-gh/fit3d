package server

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed dist/*
var fsDist embed.FS

// GetStaticFileServer は埋め込まれた静的ファイルを配信する http.Handler を返します。
func GetStaticFileServer() (http.Handler, error) {
	subFS, err := fs.Sub(fsDist, "dist")
	if err != nil {
		return nil, err
	}
	return http.FileServer(http.FS(subFS)), nil
}
