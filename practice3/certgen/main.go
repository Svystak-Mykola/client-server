package main

import (
	"fmt"
	"log"
	"practice3/pki"
)

func main() {
	if err := pki.Generate("certs"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("PKI ready: ca, server and client certificates and keys created in certs/")
}
