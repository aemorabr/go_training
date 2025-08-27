package main

import (
	"log"
	"net/http"

	"github.com/example/go_training/12_api_docker/handlers"
	"github.com/example/go_training/12_api_docker/store"
)

func docsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	const html = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>API Docs</title>
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@4/swagger-ui.css" />
  </head>
  <body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@4/swagger-ui-bundle.js"></script>
    <script>
      window.ui = SwaggerUIBundle({ url: '/openapi.yaml', dom_id: '#swagger-ui', presets: [SwaggerUIBundle.presets.apis], layout: 'BaseLayout' })
    </script>
  </body>
</html>`
	_, _ = w.Write([]byte(html))
}

func main() {
	s := store.New()
	h := handlers.New(s)
	http.HandleFunc("/messages", h.Messages)
	http.HandleFunc("/messages/", h.Message)
	http.HandleFunc("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "openapi.yaml") })
	http.HandleFunc("/docs", docsHandler)
	http.HandleFunc("/docs/", docsHandler)
	log.Println("listening :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
