package static

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/labstack/echo/v4"
)

// Files is populated for release builds after the frontend build output is copied here.
//
//go:embed all:frontend_dist
var Files embed.FS

func NewSPAHandler() echo.HandlerFunc {
	root, err := fs.Sub(Files, "frontend_dist")
	if err != nil {
		return func(c echo.Context) error {
			return echo.NewHTTPError(http.StatusInternalServerError, "frontend assets are not available")
		}
	}

	handler := spaHandler{
		root:       root,
		fileServer: http.FileServer(http.FS(root)),
	}
	return echo.WrapHandler(handler)
}

type spaHandler struct {
	root       fs.FS
	fileServer http.Handler
}

func (h spaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}

	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name == "." || name == "" {
		name = "index.html"
	}

	info, err := fs.Stat(h.root, name)
	if err == nil && !info.IsDir() {
		h.fileServer.ServeHTTP(w, r)
		return
	}

	if path.Ext(name) != "" {
		http.NotFound(w, r)
		return
	}

	index, err := fs.ReadFile(h.root, "index.html")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(index)
}
