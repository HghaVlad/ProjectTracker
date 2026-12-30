package api

import (
	_ "embed"
	"net/http"

	"github.com/go-chi/chi/v5"
	swagger "github.com/swaggo/files/v2"
)

//go:embed openapi.yaml
var spec []byte

func RegisterDocs(router chi.Router) {
	router.Get("/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		w.Write(spec)
	})
	router.Get("/docs", http.RedirectHandler("/docs/", http.StatusMovedPermanently).ServeHTTP)
	router.Get("/docs/*", http.StripPrefix("/docs/", http.FileServerFS(swagger.FS)).ServeHTTP)
	router.Get("/docs/swagger-initializer.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		w.Write([]byte(`SwaggerUIBundle({url: "/openapi.yaml", dom_id: "#swagger-ui", validatorUrl: null});`))
	})
}
