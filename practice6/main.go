package main

import (
	"log"
	"net/http"
	"practice6/internal/hub"
	"practice6/internal/metrics"
)

func main() {
	log.SetFlags(log.LstdFlags)
	h := hub.New()
	go h.Run()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/metrics/stream", metrics.Stream)
	mux.HandleFunc("GET /api/v1/ws", h.Connect)
	mux.Handle("/", http.FileServer(http.Dir("web")))
	log.Println("=== Сервіс реального часу (SSE & WebSockets Gateway) ===")
	log.Println("[СЕРВЕР] Диспетчер WebSocket Hub запущено")
	log.Println("[СЕРВЕР] HTTP-слухач: http://localhost:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}
