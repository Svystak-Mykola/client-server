package email

import (
	"fmt"
	"net/smtp"
	"strings"
	"time"
)

func Send(address, to, subject, body string) error {
	if strings.ContainsAny(to+subject, "\r\n") {
		return fmt.Errorf("invalid mail header")
	}
	from := "alerts@internal.net"
	message := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n", from, to, subject, time.Now().Format(time.RFC1123Z), strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\n", "\r\n"))
	return smtp.SendMail(address, nil, from, []string{to}, []byte(message))
}
