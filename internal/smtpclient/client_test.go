package smtpclient_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"smpt_ftp/internal/mailmsg"
	"smpt_ftp/internal/smtpclient"
	"smpt_ftp/internal/testserver"
)

func TestSendMessage(t *testing.T) {
	server, err := testserver.StartSMTP()
	if err != nil {
		t.Fatal(err)
	}

	defer server.Close()

	client, err := smtpclient.Dial(server.Addr())
	if err != nil {
		t.Fatal(err)
	}

	defer client.Close()

	if _, err := client.Hello("client.local"); err != nil {
		t.Fatalf("hello: %v", err)
	}

	if _, err := client.Mail("sender@example.com"); err != nil {
		t.Fatalf("mail: %v", err)
	}

	if _, err := client.Rcpt("receiver@example.com"); err != nil {
		t.Fatalf("rcpt: %v", err)
	}

	if _, err := client.Data(); err != nil {
		t.Fatalf("data: %v", err)
	}

	message := mailmsg.Message{
		From:    "sender@example.com",
		To:      []string{"receiver@example.com"},
		Subject: "Test message",
		Body:    "Hello!\n.leading dot line\nBye.",
		Date:    time.Date(2026, time.December, 3, 12, 0, 0, 0, time.UTC),
	}

	if _, err := client.WriteMessage(message.Bytes()); err != nil {
		t.Fatalf("write message: %v", err)
	}

	if _, err := client.Quit(); err != nil {
		t.Fatalf("quit: %v", err)
	}

	messages := server.Messages()
	if len(messages) != 1 {
		t.Fatalf("server received %d messages, want 1", len(messages))
	}

	text := string(messages[0])

	wants := []string{
		"From: sender@example.com\r\n",
		"Subject: Test message\r\n",
		"Hello!\r\n",
		"\r\n.leading dot line\r\n",
		"Bye.\r\n",
	}

	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("message does not contain %q:\n%s", want, text)
		}
	}
}

func TestDataBeforeMailIsRejected(t *testing.T) {
	server, err := testserver.StartSMTP()
	if err != nil {
		t.Fatal(err)
	}

	defer server.Close()

	client, err := smtpclient.Dial(server.Addr())
	if err != nil {
		t.Fatal(err)
	}

	defer client.Close()

	if _, err := client.Hello("client.local"); err != nil {
		t.Fatalf("hello: %v", err)
	}

	_, err = client.Data()

	var replyErr *smtpclient.ReplyError
	if !errors.As(err, &replyErr) {
		t.Fatalf("data before mail returned %v, want ReplyError", err)
	}

	if replyErr.Reply.Code != 503 {
		t.Errorf("reply code = %d, want 503", replyErr.Reply.Code)
	}
}

func TestRejectedSender(t *testing.T) {
	server, err := testserver.StartSMTP(testserver.SMTPOptions{RejectSender: "bad@example.com"})
	if err != nil {
		t.Fatal(err)
	}

	defer server.Close()

	client, err := smtpclient.Dial(server.Addr())
	if err != nil {
		t.Fatal(err)
	}

	defer client.Close()

	if _, err := client.Hello("client.local"); err != nil {
		t.Fatalf("hello: %v", err)
	}

	_, err = client.Mail("bad@example.com")

	var replyErr *smtpclient.ReplyError
	if !errors.As(err, &replyErr) {
		t.Fatalf("rejected sender returned %v, want ReplyError", err)
	}

	if replyErr.Reply.Code != 553 {
		t.Errorf("reply code = %d, want 553", replyErr.Reply.Code)
	}
}

func TestRejectedRecipient(t *testing.T) {
	server, err := testserver.StartSMTP(testserver.SMTPOptions{RejectRecipient: "unknown@example.com"})
	if err != nil {
		t.Fatal(err)
	}

	defer server.Close()

	client, err := smtpclient.Dial(server.Addr())
	if err != nil {
		t.Fatal(err)
	}

	defer client.Close()

	if _, err := client.Hello("client.local"); err != nil {
		t.Fatalf("hello: %v", err)
	}

	if _, err := client.Mail("sender@example.com"); err != nil {
		t.Fatalf("mail: %v", err)
	}

	_, err = client.Rcpt("unknown@example.com")

	var replyErr *smtpclient.ReplyError
	if !errors.As(err, &replyErr) {
		t.Fatalf("rejected recipient returned %v, want ReplyError", err)
	}

	if replyErr.Reply.Code != 550 {
		t.Errorf("reply code = %d, want 550", replyErr.Reply.Code)
	}
}

func TestCommandAfterQuitFails(t *testing.T) {
	server, err := testserver.StartSMTP()
	if err != nil {
		t.Fatal(err)
	}

	defer server.Close()

	client, err := smtpclient.Dial(server.Addr())
	if err != nil {
		t.Fatal(err)
	}

	defer client.Close()

	if _, err := client.Quit(); err != nil {
		t.Fatalf("quit: %v", err)
	}

	if _, err := client.Hello("client.local"); err == nil {
		t.Fatal("command after QUIT succeeded, want an error")
	}
}
