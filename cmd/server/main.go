package main

import (
	"agent-template/internal/bootstrap"
	"agent-template/internal/config"
	"log"
	"net/http"
)

func main() {
	cfg, e := config.LoadFromEnvOrFile()
	if e != nil {
		log.Fatal(e)
	}
	app, e := bootstrap.New(cfg)
	if e != nil {
		log.Fatal(e)
	}
	mux := http.NewServeMux()
	mux.Handle("/api/v1/chat", app.ChatHandler)
	mux.Handle("/api/v1/chat/stream", app.StreamHandler)
	mux.Handle("/api/v1/files/upload", app.FileHandler)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		_, _ = w.Write([]byte("ok"))
	})
	log.Printf("agent-template started at %s", cfg.Server.Addr)
	log.Fatal(http.ListenAndServe(cfg.Server.Addr, mux))
}
