package smtpclient

import (
	"bufio"
	"strings"
	"testing"
)

func TestDotStuff(t *testing.T) {
	input := "From: sender@example.com\r\n\r\nHello\r\n.hidden\r\n..two dots\r\n"
	want := "From: sender@example.com\r\n\r\nHello\r\n..hidden\r\n...two dots\r\n.\r\n"

	got := string(DotStuff([]byte(input)))

	if got != want {
		t.Errorf("DotStuff() = %q, want %q", got, want)
	}
}

func TestDotStuffNormalizesLineEndings(t *testing.T) {
	input := "line one\nline two\rline three"

	got := string(DotStuff([]byte(input)))
	want := "line one\r\nline two\r\nline three\r\n.\r\n"

	if got != want {
		t.Errorf("DotStuff() = %q, want %q", got, want)
	}
}

func TestReadReplyMultiline(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("250-localhost\r\n250-SIZE 10485760\r\n250 HELP\r\n"))

	reply, err := readReply(reader)
	if err != nil {
		t.Fatal(err)
	}

	if reply.Code != 250 {
		t.Errorf("code = %d, want 250", reply.Code)
	}

	if len(reply.Lines) != 3 {
		t.Fatalf("lines = %d, want 3", len(reply.Lines))
	}
}

func TestReadReplySingleLine(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("221 Bye\r\n"))

	reply, err := readReply(reader)
	if err != nil {
		t.Fatal(err)
	}

	if reply.Code != 221 {
		t.Errorf("code = %d, want 221", reply.Code)
	}
}
