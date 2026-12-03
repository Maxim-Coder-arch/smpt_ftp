package main

import (
	"flag"
	"fmt"
	"net/smtp"
	"os"
	"time"

	"smpt_ftp/internal/mailmsg"
)

func main() {
	addr := flag.String("addr", "localhost:1025", "SMTP server address")
	from := flag.String("from", "student@example.com", "sender address")
	to := flag.String("to", "teacher@example.com", "recipient address")
	subject := flag.String("subject", "SMTP laboratory work", "message subject")
	body := flag.String("body", "Hello! This message was sent with the net/smtp package.", "message body")
	flag.Parse()

	if err := send(*addr, *from, *to, *subject, *body); err != nil {
		fmt.Fprintln(os.Stderr, "smtp library:", err)
		os.Exit(1)
	}
}

func send(addr, from, to, subject, body string) error {
	message := mailmsg.Message{
		From:    from,
		To:      []string{to},
		Subject: subject,
		Body:    body,
		Date:    time.Now(),
	}

	if err := smtp.SendMail(addr, nil, from, []string{to}, message.Bytes()); err != nil {
		return err
	}

	fmt.Println("message accepted by", addr)

	return nil
}
