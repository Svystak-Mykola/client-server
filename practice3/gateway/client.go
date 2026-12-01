package gateway

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"net"
	"strings"
	"time"
)

func Submit(address, message string, cfg *tls.Config) (string, error) {
	if strings.ContainsAny(message, "\r\n") || len(message) > 8192 {
		return "", fmt.Errorf("invalid alert")
	}
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}, "tcp", address, cfg)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(15 * time.Second))
	if _, err = fmt.Fprintln(conn, message); err != nil {
		return "", err
	}
	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return "", err
	}
	line = strings.TrimSpace(line)
	if line != Ack {
		return line, fmt.Errorf("gateway returned: %s", line)
	}
	return line, nil
}
