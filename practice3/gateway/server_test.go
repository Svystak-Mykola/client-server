package gateway

import (
	"crypto/tls"
	"practice3/pki"
	"strings"
	"testing"
)

func TestGateway(t *testing.T) {
	dir := t.TempDir()
	if err := pki.Generate(dir); err != nil {
		t.Fatal(err)
	}
	server, err := pki.Config(dir, true, false)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := tls.Listen("tcp", "127.0.0.1:0", server)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	received := make(chan string, 2)
	go func() {
		for {
			c, e := listener.Accept()
			if e != nil {
				return
			}
			go Handle(c.(*tls.Conn), func(to, subject, body string) error { received <- to + " " + body; return nil })
		}
	}()
	trusted, err := pki.Config(dir, false, false)
	if err != nil {
		t.Fatal(err)
	}
	reply, err := Submit(listener.Addr().String(), "Test incident", trusted)
	if err != nil || reply != Ack {
		t.Fatalf("reply=%q err=%v", reply, err)
	}
	if body := <-received; !strings.Contains(body, "Test incident") || !strings.Contains(body, "Registered at:") {
		t.Fatal(body)
	}
	anonymous, err := pki.Config(dir, false, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Submit(listener.Addr().String(), "Unauthorized", anonymous); err == nil {
		t.Fatal("anonymous client accepted")
	}
	select {
	case <-received:
		t.Fatal("unexpected notification")
	default:
	}
}
