package swagger

import (
	_ "embed"
	"net/http"
)

//go:embed swagger_ui.html
var swaggerHTML []byte

//go:embed openapi.json
var openapiJSON []byte

func UI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(swaggerHTML)
}

func Spec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(openapiJSON)
}
