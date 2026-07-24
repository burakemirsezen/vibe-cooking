package app

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	webassets "github.com/burakemirsezen/vibe-cooking/web"
)

type frontendHandler struct {
	files fs.FS
}

func newFrontendHandler() http.Handler {
	files, err := fs.Sub(webassets.Files, "dist")
	if err != nil {
		panic(err)
	}
	return frontendHandler{files: files}
}

func (handler frontendHandler) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		http.NotFound(response, request)
		return
	}
	requestedPath := strings.TrimPrefix(path.Clean(request.URL.Path), "/")
	if requestedPath != "." && requestedPath != "" {
		if info, err := fs.Stat(handler.files, requestedPath); err == nil && !info.IsDir() {
			if contentType := mime.TypeByExtension(path.Ext(requestedPath)); contentType != "" {
				response.Header().Set("Content-Type", contentType)
			}
			response.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			http.FileServer(http.FS(handler.files)).ServeHTTP(response, request)
			return
		}
		if path.Ext(requestedPath) != "" {
			http.NotFound(response, request)
			return
		}
	}
	index, err := fs.ReadFile(handler.files, "index.html")
	if err != nil {
		http.Error(response, "frontend has not been built; run npm run build", http.StatusServiceUnavailable)
		return
	}
	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	response.Header().Set("Cache-Control", "no-cache")
	_, _ = response.Write(index)
}
