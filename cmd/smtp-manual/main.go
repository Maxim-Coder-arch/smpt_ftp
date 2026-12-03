package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"smpt_ftp/internal/mailmsg"
	"smpt_ftp/internal/smtpclient"
)

func main() {
	addr := flag.String("addr", "localhost:1025", "SMTP server address")
	from := flag.String("from", "student@example.com", "sender address")
	to := flag.String("to", "teacher@example.com", "recipient address")
	subject := flag.String("subject", "SMTP laboratory work", "message subject")
	body := flag.String("body", "Hello! This message was sent with raw SMTP commands.", "message body")
	flag.Parse()

	if err := send(*addr, *from, *to, *subject, *body); err != nil {
		fmt.Fprintln(os.Stderr, "smtp manual:", err)
		os.Exit(1)
	}
}

func send(addr, from, to, subject, body string) error {
	client, err := smtpclient.Dial(addr, smtpclient.WithTrace(os.Stdout))
	if err != nil {
		return err
	}

	defer client.Close()

	if _, err := client.Hello("client.local"); err != nil {
		return err
	}

	if _, err := client.Mail(from); err != nil {
		return err
	}

	if _, err := client.Rcpt(to); err != nil {
		return err
	}

	if _, err := client.Data(); err != nil {
		return err
	}

	message := mailmsg.Message{
		From:    from,
		To:      []string{to},
		Subject: subject,
		Body:    body,
		Date:    time.Now(),
	}

	if _, err := client.WriteMessage(message.Bytes()); err != nil {
		return err
	}

	if _, err := client.Quit(); err != nil {
		return err
	}

	fmt.Println("message accepted by", addr)

	return nil
}
