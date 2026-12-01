package main

import (
	"crypto/tls"
	"flag"
	"log"
	"practice3/email"
	"practice3/gateway"
	"practice3/pki"
)

func main() {
	enabled := flag.Bool("email", true, "send SMTP notifications")
	flag.Parse()
	cfg, err := pki.Config("certs", true, false)
	if err != nil {
		log.Fatal(err)
	}
	listener, err := tls.Listen("tcp", "127.0.0.1:8443", cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	var notify gateway.Notify
	if *enabled {
		notify = func(to, subject, body string) error { return email.Send("127.0.0.1:1025", to, subject, body) }
	}
	log.Printf("Gateway listening on 127.0.0.1:8443 | TLS 1.3 | SMTP: %t", *enabled)
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go gateway.Handle(conn.(*tls.Conn), notify)
	}
}
