package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Msg struct {
	Message string `json:"message"`
}

type StoredMsg struct {
	ID      int    `json:"id"`
	Message string `json:"message"`
}

var (
	mu    sync.Mutex
	store = map[int]Msg{}
	seq   = 1
)

// POST /messages -> create
// GET  /messages -> list
func messagesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodPost:
		var m Msg
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		id := seq
		seq++
		store[id] = m
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(StoredMsg{ID: id, Message: m.Message})
	case http.MethodGet:
		// list all
		mu.Lock()
		list := make([]StoredMsg, 0, len(store))
		for id, m := range store {
			list = append(list, StoredMsg{ID: id, Message: m.Message})
		}
		mu.Unlock()
		json.NewEncoder(w).Encode(list)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// GET /messages/{id} -> get
// PUT /messages/{id} -> update
func messageHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := strings.TrimPrefix(r.URL.Path, "/messages/")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodGet:
		mu.Lock()
		m, ok := store[id]
		mu.Unlock()
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(StoredMsg{ID: id, Message: m.Message})
	case http.MethodPut:
		var m Msg
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		_, ok := store[id]
		if !ok {
			mu.Unlock()
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		store[id] = m
		mu.Unlock()
		json.NewEncoder(w).Encode(StoredMsg{ID: id, Message: m.Message})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func openapiHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml")
	http.ServeFile(w, r, "openapi.yaml")
}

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
			window.ui = SwaggerUIBundle({
				url: '/openapi.yaml',
				dom_id: '#swagger-ui',
				presets: [SwaggerUIBundle.presets.apis],
				layout: 'BaseLayout'
			})
		</script>
	</body>
</html>`
	_, _ = w.Write([]byte(html))
}

func main() {
	http.HandleFunc("/messages", messagesHandler)
	http.HandleFunc("/messages/", messageHandler)
	http.HandleFunc("/docs", docsHandler)
	http.HandleFunc("/docs/", docsHandler)
	http.HandleFunc("/openapi.yaml", openapiHandler)
	log.Println("listening :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
