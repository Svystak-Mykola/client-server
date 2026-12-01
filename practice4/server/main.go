package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"practice4/internal/handler"
	"practice4/internal/repository"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP address")
	flag.Parse()
	log.SetFlags(0)
	repo := repository.New()
	router := handler.New(repo)
	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Device Registry API")
	fmt.Println("Storage: in-memory (RWMutex)")
	fmt.Printf("Listening on http://%s/api/v1/devices\n", listener.Addr())
	srv := &http.Server{Handler: router, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	log.Fatal(srv.Serve(listener))
}
