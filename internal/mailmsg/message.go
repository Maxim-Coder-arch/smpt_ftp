package mailmsg

import (
	"fmt"
	"mime"
	"strings"
	"time"
	"unicode"
)

type Message struct {
	From    string
	To      []string
	Subject string
	Body    string
	Date    time.Time
}

func (m Message) Bytes() []byte {
	var builder strings.Builder

	fmt.Fprintf(&builder, "From: %s\r\n", m.From)
	fmt.Fprintf(&builder, "To: %s\r\n", strings.Join(m.To, ", "))
	fmt.Fprintf(&builder, "Subject: %s\r\n", encodeHeader(m.Subject))
	fmt.Fprintf(&builder, "Date: %s\r\n", m.date().Format(time.RFC1123Z))
	builder.WriteString("MIME-Version: 1.0\r\n")
	builder.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	builder.WriteString("Content-Transfer-Encoding: 8bit\r\n")
	builder.WriteString("\r\n")
	builder.WriteString(normalizeBody(m.Body))

	return []byte(builder.String())
}

func (m Message) date() time.Time {
	if m.Date.IsZero() {
		return time.Now()
	}

	return m.Date
}

func encodeHeader(value string) string {
	for _, r := range value {
		if r > unicode.MaxASCII {
			return mime.QEncoding.Encode("UTF-8", value)
		}
	}

	return value
}

func normalizeBody(body string) string {
	text := strings.ReplaceAll(body, "\r\n", "\n")
	text = strings.TrimRight(text, "\n")
	text = strings.ReplaceAll(text, "\n", "\r\n")

	return text + "\r\n"
}
