package gateway

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"strings"
	"time"
)

const Ack = "[SERVER]: ALERT RECEIVED AND VERIFIED"

type Notify func(string, string, string) error

func Handle(conn *tls.Conn, notify Notify) {
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(15 * time.Second))
	if err := conn.Handshake(); err != nil {
		log.Printf("Access rejected: %v", err)
		return
	}
	scanner := bufio.NewScanner(io.LimitReader(conn, 8193))
	scanner.Buffer(make([]byte, 1024), 8193)
	if !scanner.Scan() {
		log.Printf("No alert received: %v", scanner.Err())
		return
	}
	alert := strings.TrimSpace(scanner.Text())
	if alert == "" || len(alert) > 8192 {
		fmt.Fprintln(conn, "[SERVER]: INVALID ALERT")
		return
	}
	log.Printf("Verified alert: %s", alert)
	if notify != nil {
		body := fmt.Sprintf("Incident: %s\nRegistered at: %s", alert, time.Now().Format(time.RFC3339))
		if err := notify("duty-engineer@internal.net", "Gateway incident alert", body); err != nil {
			log.Printf("SMTP failed: %v", err)
			fmt.Fprintln(conn, "[SERVER]: SMTP FAILED")
			return
		}
		log.Print("Notification accepted by SMTP")
	}
	fmt.Fprintln(conn, Ack)
}
