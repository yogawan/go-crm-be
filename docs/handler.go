package docs

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed index.html openapi.yaml introduction.md app.js app.css
var embeddedFiles embed.FS

// RegisterRoutes mendaftarkan seluruh endpoint dokumentasi Scalar pada http.ServeMux.
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /docs", serveIndex)
	mux.HandleFunc("GET /docs/", serveIndex)
	mux.HandleFunc("GET /docs/openapi.yaml", serveEmbeddedFile("openapi.yaml", "application/yaml; charset=utf-8"))
	mux.HandleFunc("GET /docs/introduction.md", serveEmbeddedFile("introduction.md", "text/markdown; charset=utf-8"))
	mux.HandleFunc("GET /docs/app.js", serveEmbeddedFile("app.js", "application/javascript; charset=utf-8"))
	mux.HandleFunc("GET /docs/app.css", serveEmbeddedFile("app.css", "text/css; charset=utf-8"))
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/docs" && r.URL.Path != "/docs/" {
		http.NotFound(w, r)
		return
	}
	serveEmbeddedFile("index.html", "text/html; charset=utf-8")(w, r)
}

func serveEmbeddedFile(filename, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := fs.ReadFile(embeddedFiles, filename)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}
