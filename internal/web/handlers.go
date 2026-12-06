package web

import (
	_ "embed"
	"log"
	"net/http"
)

var (
	//go:embed index.html
	indexPageContent []byte
)

func OkHandler(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte("OK\n"))
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if _, err := w.Write(indexPageContent); err != nil {
		log.Printf("Failed to write response: %v", err)
	}
}
