package main

import (
	"flag"
	"fmt"
	"log"
	"practice3/gateway"
	"practice3/pki"
)

func main() {
	anonymous := flag.Bool("no-cert", false, "test without client certificate")
	message := flag.String("message", "CRITICAL_ERROR: Database connection timeout on node-04", "incident text")
	flag.Parse()
	cfg, err := pki.Config("certs", false, *anonymous)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Connecting to secure gateway...")
	reply, err := gateway.Submit("127.0.0.1:8443", *message, cfg)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Sent:", *message)
	fmt.Println(reply)
}
