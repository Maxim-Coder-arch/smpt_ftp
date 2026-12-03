package mailmsg_test

import (
	"strings"
	"testing"
	"time"

	"smpt_ftp/internal/mailmsg"
)

func TestBytes(t *testing.T) {
	message := mailmsg.Message{
		From:    "sender@example.com",
		To:      []string{"receiver@example.com", "second@example.com"},
		Subject: "Test message",
		Body:    "Hello!\n\nThis is the body.\n",
		Date:    time.Date(2026, time.December, 3, 12, 30, 0, 0, time.UTC),
	}

	text := string(message.Bytes())

	wants := []string{
		"From: sender@example.com\r\n",
		"To: receiver@example.com, second@example.com\r\n",
		"Subject: Test message\r\n",
		"Date: Thu, 03 Dec 2026 12:30:00 +0000\r\n",
		"\r\n\r\nHello!\r\n\r\nThis is the body.\r\n",
	}

	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("message does not contain %q:\n%s", want, text)
		}
	}
}

func TestBytesEncodesNonASCIIHeader(t *testing.T) {
	message := mailmsg.Message{
		From:    "sender@example.com",
		To:      []string{"receiver@example.com"},
		Subject: "Проверка SMTP",
		Body:    "Привет!",
	}

	text := string(message.Bytes())

	if !strings.Contains(text, "Subject: =?UTF-8?") {
		t.Errorf("subject is not encoded:\n%s", text)
	}
}

func TestBytesNormalizesLineEndings(t *testing.T) {
	message := mailmsg.Message{
		From:    "sender@example.com",
		To:      []string{"receiver@example.com"},
		Subject: "Line endings",
		Body:    "first\r\nsecond\r\n",
	}

	text := string(message.Bytes())

	if strings.Contains(text, "\r\r\n") {
		t.Errorf("message contains broken line endings: %q", text)
	}

	if !strings.HasSuffix(text, "second\r\n") {
		t.Errorf("message does not end with a single CRLF: %q", text)
	}
}
